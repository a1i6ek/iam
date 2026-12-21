package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/a1i6ek/iam/internal/model"
)

// What a user could still finish a sign-in or change their account with:
// emailed links and codes, and sign-ins waiting for a second factor.
var unfinishedStatements = []string{
	"UPDATE password_resets SET used_at = @at WHERE user_id = @user AND used_at IS NULL",
	"UPDATE email_verifications SET used_at = @at WHERE user_id = @user AND used_at IS NULL",
	"UPDATE login_codes SET used_at = @at WHERE email = (SELECT email FROM users WHERE id = @user) AND used_at IS NULL",
	"DELETE FROM pending_sign_ins WHERE user_id = @user",
}

// UserBlockChange is what blocking or unblocking a user did.
type UserBlockChange struct {
	// Changed is false when they already were, and then nothing was done.
	Changed  bool
	Sessions int64
	Tokens   int64
}

// SetUserBlocked blocks or unblocks a user, and is the only thing that writes
// is_blocked (SaveUser leaves it alone). Blocking ends all they have in the
// same transaction: sessions, tokens, devices, links, codes and unfinished
// sign-ins. Unblocking ends it all again, because a request that read the
// user just before the block may have written something just after it, which
// was refused only for as long as the block lasted.
func (s *Store) SetUserBlocked(ctx context.Context, user uuid.UUID, blocked bool, at time.Time) (UserBlockChange, error) {
	var change UserBlockChange
	var ended endedSessions

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		change, ended, err = setBlockedIn(tx, user, blocked, at)
		return err
	})
	if err != nil {
		return UserBlockChange{}, translate(err)
	}

	s.sessionsEnded(ctx, ended)

	return change, nil
}

// MarkUserDeleted is an administrator's deletion: the account is blocked, as
// SetUserBlocked blocks it, and deleted once deleteAfter has passed (by the
// sweep, DeleteDueUsers), both in one transaction. A date already set holds.
// Restoring it (KeepUser) leaves the block for an administrator to lift. It
// reports ErrNotFound for no such user.
func (s *Store) MarkUserDeleted(ctx context.Context, user uuid.UUID, deleteAfter, at time.Time) (UserBlockChange, error) {
	var change UserBlockChange
	var ended endedSessions

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		marked := tx.Model(&model.User{}).Where("id = ?", user).
			Update("delete_after", gorm.Expr("COALESCE(delete_after, ?)", deleteAfter))
		if marked.Error != nil {
			return marked.Error
		}
		if marked.RowsAffected == 0 {
			return ErrNotFound
		}

		var err error
		change, ended, err = setBlockedIn(tx, user, true, at)
		return err
	})
	if err != nil {
		return UserBlockChange{}, translate(err)
	}

	s.sessionsEnded(ctx, ended)

	return change, nil
}

// setBlockedIn writes the block within tx, and ends all the user has when it
// changes.
func setBlockedIn(tx *gorm.DB, user uuid.UUID, blocked bool, at time.Time) (UserBlockChange, endedSessions, error) {
	var change UserBlockChange

	result := tx.Model(&model.User{}).
		Where("id = ? AND is_blocked <> ?", user, blocked).
		Update("is_blocked", blocked)
	if result.Error != nil || result.RowsAffected == 0 {
		return change, endedSessions{}, result.Error
	}
	change.Changed = true

	ended, tokens, err := signOutUserIn(tx, user, at)
	if err != nil {
		return change, endedSessions{}, err
	}
	change.Tokens = tokens
	change.Sessions = int64(len(ended.sessions))

	for _, statement := range unfinishedStatements {
		if err := tx.Exec(statement, map[string]any{"at": at, "user": user}).Error; err != nil {
			return change, endedSessions{}, err
		}
	}
	return change, ended, nil
}
