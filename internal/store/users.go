package store

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/model"
)

type UserQuery struct {
	Search   string
	Verified *bool
	Role     *uuid.UUID
	Limit    int
	Offset   int
}

// userSearch is the record as one lower-cased text, searched by one box. It
// must match idx_users_search exactly, because Postgres uses a trigram index
// only for the expression it was built on.
const userSearch = `LOWER(email || ' ' || phone || ' ' || username || ' ' || COALESCE(first_name, '') || ' ' || COALESCE(last_name, '') || ' ' || COALESCE(data::text, ''))`

func (s *Store) Users(ctx context.Context, q UserQuery) ([]model.User, int64, error) {
	query := s.db.WithContext(ctx).Model(&model.User{})

	if search := strings.TrimSpace(q.Search); search != "" {
		query = query.Where(userSearch+" LIKE ?", contains(search))
	}

	if q.Verified != nil {
		query = query.Where("is_email_verified = ?", *q.Verified)
	}

	if q.Role != nil {
		query = query.Where(
			"id IN (SELECT user_id FROM user_role_members WHERE user_role_id = ?)", *q.Role,
		)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []model.User
	err := query.
		Preload("Roles", byName).
		Order("created_at DESC").
		Limit(q.Limit).
		Offset(q.Offset).
		Find(&users).Error

	return users, total, err
}

func (s *Store) User(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	if err := s.db.WithContext(ctx).Preload("Roles", byName).First(&user, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}

	return &user, nil
}

// usernameAttempts is how many usernames CreateUser tries before giving up.
const usernameAttempts = 12

// ErrNoFreeUsername is an account no free username could be found for.
var ErrNoFreeUsername = errors.New("no free username")

// CreateUser makes a user with its roles. One given no username gets one:
// the address's (model.UsernameBase), or that with random digits after it
// where it is taken, short, or the fallback.
func (s *Store) CreateUser(ctx context.Context, user *model.User) error {
	if user.Username != "" {
		return s.insertUser(ctx, user)
	}

	base := model.UsernameBase(user.Email)
	for attempt := range usernameAttempts {
		name := model.UsernameWithDigits(base, attempt)
		if attempt == 0 && model.UsernameStandsAlone(base) {
			name = base
		}
		taken, err := s.usernameTaken(ctx, name)
		if err != nil {
			return err
		}
		if taken {
			continue
		}

		user.Username = name
		err = s.insertUser(ctx, user)
		// A duplicate is the address or number, unless the username was
		// taken meanwhile.
		if errors.Is(err, ErrDuplicate) {
			if raced, _ := s.usernameTaken(ctx, name); raced {
				continue
			}
		}
		return err
	}

	user.Username = ""
	return ErrNoFreeUsername
}

func (s *Store) insertUser(ctx context.Context, user *model.User) error {
	// The user and the rows giving its roles go together.
	return translate(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Omit("Roles.*").Create(user).Error
	}))
}

func (s *Store) usernameTaken(ctx context.Context, name string) (bool, error) {
	var taken bool
	err := s.db.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM users WHERE username = ?)`, name).Scan(&taken).Error
	return taken, err
}

// SaveUser writes everything but whether the user is blocked: a copy read
// before a block and saved after it would undo it (SetUserBlocked).
func (s *Store) SaveUser(ctx context.Context, user *model.User) error {
	return translate(s.db.WithContext(ctx).Omit(clause.Associations, "IsBlocked", "DeleteAfter").Save(user).Error)
}

// SaveUserProfile writes only the name, so a stale snapshot cannot roll back a
// reset or deactivation committed meanwhile.
func (s *Store) SaveUserProfile(ctx context.Context, user *model.User) error {
	return translate(s.db.WithContext(ctx).Model(user).Updates(map[string]any{
		"first_name": user.FirstName,
		"last_name":  user.LastName,
	}).Error)
}

// ScheduleUserDeletion sets the account to be deleted at deleteAfter. Asking
// again keeps the first date, so a repeated request never puts it off.
func (s *Store) ScheduleUserDeletion(ctx context.Context, user *model.User, deleteAfter time.Time) error {
	result := s.db.WithContext(ctx).Model(&model.User{}).
		Where("id = ? AND delete_after IS NULL", user.ID).
		Update("delete_after", deleteAfter)
	if result.Error != nil {
		return translate(result.Error)
	}
	if result.RowsAffected == 1 {
		user.DeleteAfter = &deleteAfter
		return nil
	}
	return translate(s.db.WithContext(ctx).Model(&model.User{}).Select("delete_after").
		Where("id = ?", user.ID).Scan(&user.DeleteAfter).Error)
}

// KeepUser cancels the account's deletion, reporting whether one was waiting.
func (s *Store) KeepUser(ctx context.Context, user *model.User) (bool, error) {
	result := s.db.WithContext(ctx).Model(&model.User{}).
		Where("id = ? AND delete_after IS NOT NULL", user.ID).
		Update("delete_after", nil)
	if result.Error != nil {
		return false, translate(result.Error)
	}
	user.DeleteAfter = nil
	return result.RowsAffected == 1, nil
}

// DeleteDueUsers deletes, one by one as DeleteUser does, the accounts whose
// wait ended before now, and returns how many. Each is read again in its own
// transaction, so one kept meanwhile stays.
func (s *Store) DeleteDueUsers(ctx context.Context, now time.Time) (int64, error) {
	var due []uuid.UUID
	if err := s.db.WithContext(ctx).Model(&model.User{}).
		Where("delete_after IS NOT NULL AND delete_after < ?", now).
		Limit(sweepBatch).Pluck("id", &due).Error; err != nil {
		return 0, translate(err)
	}

	var deleted int64
	for _, id := range due {
		gone, err := s.deleteUserWhere(ctx, id, "delete_after IS NOT NULL AND delete_after < ?", now)
		if err != nil {
			return deleted, err
		}
		if gone {
			deleted++
		}
	}
	return deleted, nil
}

// DeleteUser removes a user. Their sessions and refresh families are ended
// first, with their access tokens' revocations, so the applications they were
// signed in to hear of it before the record of which ones goes with the rows,
// and no token issued to them reads as live anywhere this server answers.
func (s *Store) DeleteUser(ctx context.Context, user *model.User) error {
	_, err := s.deleteUserWhere(ctx, user.ID, "TRUE")
	return err
}

// deleteUserWhere deletes the user if, with the row locked, condition still
// holds of it; reporting whether it did.
func (s *Store) deleteUserWhere(ctx context.Context, id uuid.UUID, condition string, args ...any) (bool, error) {
	var ended endedSessions
	deleted := false

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		found := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", id).Where(condition, args...).Limit(1).Find(&user)
		if found.Error != nil || found.RowsAffected == 0 {
			return found.Error
		}

		var err error
		at := time.Now()
		if ended, err = revokeUserSessionsIn(tx, at, "user_id = ?", user.ID); err != nil {
			return err
		}
		if _, err := revokeUserRefreshIn(tx, at, user.ID); err != nil {
			return err
		}

		if err := tx.Exec("DELETE FROM user_role_members WHERE user_id = ?", user.ID).Error; err != nil {
			return err
		}

		if err := tx.Delete(&user).Error; err != nil {
			return err
		}
		deleted = true
		return nil
	})
	if err == nil {
		s.sessionsEnded(ctx, ended)
	}

	return deleted, err
}

func (s *Store) FieldValueTaken(ctx context.Context, field string, value any, except uuid.UUID) (bool, error) {
	text := fmt.Sprintf("%v", value)
	if number, ok := value.(float64); ok {
		text = strconv.FormatFloat(number, 'f', -1, 64)
	}

	query := s.db.WithContext(ctx).
		Model(&model.User{}).
		Where("data ->> ? = ?", field, text)

	if except != uuid.Nil {
		query = query.Where("id <> ?", except)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}

	return count > 0, nil
}

func (s *Store) UserByEmail(ctx context.Context, email string) (*model.User, error) {
	// An account without an address has "" for one: no address finds nobody.
	if model.NormalizeEmail(email) == "" {
		return nil, ErrNotFound
	}

	var user model.User
	err := s.db.WithContext(ctx).Preload("Roles", byName).First(&user, "email = ?", model.NormalizeEmail(email)).Error
	if err != nil {
		return nil, translate(err)
	}

	return &user, nil
}

// MarkUserSignedIn records the sign-in. It writes only this column, so roles
// removed by SSO role sync during the sign-in are not written back.
func (s *Store) MarkUserSignedIn(ctx context.Context, user *model.User, at time.Time) error {
	return s.db.WithContext(ctx).Model(user).Omit(clause.Associations).Updates(map[string]any{
		"last_login_at": at,
	}).Error
}

func (s *Store) ChangeUserPassword(ctx context.Context, user *model.User, keep uuid.UUID, at time.Time) error {
	var ended endedSessions

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Model(user).Updates(map[string]any{
			"password_hash":         user.PasswordHash,
			"is_password_temporary": false,
		}).Error
		if err != nil {
			return err
		}

		if ended, err = revokeUserSessionsIn(tx, at, "user_id = ? AND id <> ?", user.ID, keep); err != nil {
			return err
		}

		if _, err := revokeUserRefreshIn(tx, at, user.ID); err != nil {
			return err
		}

		statements := []string{
			"UPDATE password_resets SET used_at = @at WHERE user_id = @user AND used_at IS NULL",
			pendingEmailChangesUsed,
		}
		for _, statement := range statements {
			if err := tx.Exec(statement, map[string]any{"at": at, "user": user.ID, "keep": keep}).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	s.sessionsEnded(ctx, ended)

	return nil
}

// UpgradeUserPasswordHash replaces a user's password hash with one made
// again from the same password, unless the password changed meanwhile.
func (s *Store) UpgradeUserPasswordHash(ctx context.Context, user uuid.UUID, was, now string) error {
	return s.db.WithContext(ctx).Model(&model.User{}).
		Where("id = ? AND password_hash = ?", user, was).
		Update("password_hash", now).Error
}
