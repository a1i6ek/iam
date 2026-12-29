package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/model"
)

func (s *Store) OTPSettings(ctx context.Context) (*model.OTPSettings, error) {
	settings, err := cached(ctx, s, cache.OTPSettings, "settings", func() (model.OTPSettings, error) {
		return readSettings(ctx, s, model.DefaultOTPSettings)
	})
	if err != nil {
		return nil, err
	}

	return &settings, nil
}

func (s *Store) EnsureOTPSettings(ctx context.Context) error {
	return s.forgetting(ctx, makeIfMissing(s.db.WithContext(ctx), model.DefaultOTPSettings()), cache.OTPSettings)
}

func (s *Store) UpdateOTPSettings(ctx context.Context, change func(*model.OTPSettings) (bool, error)) (*model.OTPSettings, error) {
	settings, err := updateSettings(ctx, s, model.DefaultOTPSettings, change)
	if err != nil {
		return nil, err
	}

	s.forget(ctx, cache.OTPSettings)

	return settings, nil
}

func (s *Store) CreateLoginCode(ctx context.Context, code *model.LoginCode, resend time.Duration) (bool, error) {
	created := false

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockUntilCommit(tx, "email:"+code.Email); err != nil {
			return err
		}

		recent, err := exists(tx.Model(&model.LoginCode{}).
			Where("email = ? AND sent_at > ?", code.Email, code.SentAt.Add(-resend)))
		if err != nil || recent {
			return err
		}

		created = true

		return tx.Create(code).Error
	})

	return created, translate(err)
}

func (s *Store) LoginCodeByHash(ctx context.Context, hash string) (*model.LoginCode, error) {
	var code model.LoginCode

	err := translate(s.db.WithContext(ctx).Where("handle_hash = ?", hash).First(&code).Error)
	if err != nil {
		return nil, err
	}

	return &code, nil
}

func (s *Store) RecordLoginCodeAttempt(ctx context.Context, code *model.LoginCode, max int) (int, bool, error) {
	attempts, counted, err := s.countAttempt(ctx, "login_codes", code.ID, max)
	if counted {
		code.Attempts = attempts
	}

	return code.Attempts, counted, err
}

// countAttempt counts one more try at a code before it is compared, in one
// UPDATE: nothing is counted once the code has had max or was used.
func (s *Store) countAttempt(ctx context.Context, table string, id uuid.UUID, max int) (attempts int, counted bool, err error) {
	var now []int
	err = s.db.WithContext(ctx).Raw(
		"UPDATE "+table+` SET attempts = attempts + 1
		WHERE id = ? AND used_at IS NULL AND attempts < ?
		RETURNING attempts`, id, max,
	).Scan(&now).Error
	if err != nil || len(now) == 0 {
		return 0, false, err
	}

	return now[0], true, nil
}

func (s *Store) ConsumeLoginCode(ctx context.Context, code *model.LoginCode, now time.Time) (bool, error) {
	result := s.db.WithContext(ctx).
		Model(&model.LoginCode{}).
		Where("id = ? AND used_at IS NULL", code.ID).
		Update("used_at", now)
	if result.Error != nil {
		return false, translate(result.Error)
	}

	if result.RowsAffected == 0 {
		return false, nil
	}

	code.UsedAt = &now

	return true, nil
}

func (s *Store) ResendLoginCode(ctx context.Context, code *model.LoginCode, hash string, sentAt time.Time, resend time.Duration) (bool, error) {
	sent := false

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockUntilCommit(tx, "email:"+code.Email); err != nil {
			return err
		}

		recent, err := exists(tx.Model(&model.LoginCode{}).
			Where("email = ? AND sent_at > ?", code.Email, sentAt.Add(-resend)))
		if err != nil || recent {
			return err
		}

		result := tx.Model(&model.LoginCode{}).
			Where("id = ? AND used_at IS NULL", code.ID).
			Updates(map[string]any{"code_hash": hash, "sent_at": sentAt})
		if result.Error != nil {
			return result.Error
		}
		sent = result.RowsAffected == 1

		return nil
	})
	if err != nil || !sent {
		return false, translate(err)
	}

	code.CodeHash = hash
	code.SentAt = sentAt

	return true, nil
}

func (s *Store) ProveEmail(ctx context.Context, user *model.User, at time.Time, proved model.AuditLog) error {
	var ended endedSessions

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rows []struct {
			IsEmailVerified bool
			IsPhoneVerified bool
		}
		err := tx.Raw("SELECT is_email_verified, is_phone_verified FROM users WHERE id = ? FOR UPDATE", user.ID).Scan(&rows).Error
		if err != nil || len(rows) == 0 || rows[0].IsEmailVerified {
			return err
		}

		if !rows[0].IsPhoneVerified {
			if ended, err = clearBeforeProofIn(tx, user.ID, at, proved); err != nil {
				return err
			}
		}

		err = tx.Model(&model.EmailVerification{}).
			Where("user_id = ? AND new_email = '' AND used_at IS NULL", user.ID).
			Update("used_at", at).Error
		if err != nil {
			return err
		}

		return tx.Model(&model.User{}).Where("id = ?", user.ID).UpdateColumn("is_email_verified", true).Error
	})
	if err != nil {
		return translate(err)
	}

	user.IsEmailVerified = true
	s.sessionsEnded(ctx, ended)

	return nil
}
