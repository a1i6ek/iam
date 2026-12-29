package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/a1i6ek/iam/internal/model"
)

// PhoneSettings is not cached, like the mail settings: it carries sealed
// tokens.
func (s *Store) PhoneSettings(ctx context.Context) (*model.PhoneSettings, error) {
	settings, err := readSettings(ctx, s, model.DefaultPhoneSettings)
	if err != nil {
		return nil, err
	}

	return &settings, nil
}

func (s *Store) SeedPhoneSettings(ctx context.Context, build func(*model.PhoneSettings) error) (bool, error) {
	return seedSettings(ctx, s, model.DefaultPhoneSettings, build)
}

func (s *Store) UpdatePhoneSettings(ctx context.Context, change func(*model.PhoneSettings) (bool, error)) (*model.PhoneSettings, error) {
	return updateSettings(ctx, s, model.DefaultPhoneSettings, change)
}

func (s *Store) RecordWhatsAppReport(ctx context.Context, at time.Time, failure string) error {
	columns := map[string]any{"whatsapp_reported_at": at}
	if failure != "" {
		columns["whatsapp_failure"] = firstRunes(failure, 512)
		columns["whatsapp_failed_at"] = at
	}

	return s.db.WithContext(ctx).Session(&gorm.Session{AllowGlobalUpdate: true}).
		Model(&model.PhoneSettings{}).UpdateColumns(columns).Error
}

func firstRunes(text string, n int) string {
	runes := []rune(text)
	if len(runes) <= n {
		return text
	}
	return string(runes[:n])
}

func (s *Store) UserByPhone(ctx context.Context, phone string) (*model.User, error) {
	if phone == "" {
		return nil, ErrNotFound
	}

	var user model.User
	err := s.db.WithContext(ctx).Preload("Roles", byName).First(&user, "phone = ?", phone).Error
	if err != nil {
		return nil, translate(err)
	}

	return &user, nil
}

func (s *Store) UserByUsername(ctx context.Context, username string) (*model.User, error) {
	if username == "" {
		return nil, ErrNotFound
	}

	var user model.User
	err := s.db.WithContext(ctx).First(&user, "username = ?", username).Error
	if err != nil {
		return nil, translate(err)
	}

	return &user, nil
}

func (s *Store) CreatePhoneCode(ctx context.Context, code *model.PhoneCode, resend time.Duration) (bool, error) {
	created := false

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockUntilCommit(tx, "phone:"+code.Phone); err != nil {
			return err
		}

		recent, err := exists(tx.Model(&model.PhoneCode{}).
			Where("phone = ? AND sent_at > ?", code.Phone, code.SentAt.Add(-resend)))
		if err != nil || recent {
			return err
		}

		created = true

		return tx.Create(code).Error
	})

	return created, translate(err)
}

func (s *Store) PhoneCodeByHash(ctx context.Context, hash string) (*model.PhoneCode, error) {
	var code model.PhoneCode

	err := translate(s.db.WithContext(ctx).Where("handle_hash = ?", hash).First(&code).Error)
	if err != nil {
		return nil, err
	}

	return &code, nil
}

func (s *Store) RecordPhoneCodeAttempt(ctx context.Context, code *model.PhoneCode, max int) (int, bool, error) {
	attempts, counted, err := s.countAttempt(ctx, "phone_codes", code.ID, max)
	if counted {
		code.Attempts = attempts
	}

	return code.Attempts, counted, err
}

func (s *Store) ConsumePhoneCode(ctx context.Context, code *model.PhoneCode, now time.Time) (bool, error) {
	result := s.db.WithContext(ctx).
		Model(&model.PhoneCode{}).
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

func (s *Store) ResendPhoneCode(ctx context.Context, code *model.PhoneCode, hash string, channel model.PhoneChannel, sentAt time.Time, resend time.Duration) (bool, error) {
	sent := false

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockUntilCommit(tx, "phone:"+code.Phone); err != nil {
			return err
		}

		recent, err := exists(tx.Model(&model.PhoneCode{}).
			Where("phone = ? AND sent_at > ?", code.Phone, sentAt.Add(-resend)))
		if err != nil || recent {
			return err
		}

		result := tx.Model(&model.PhoneCode{}).
			Where("id = ? AND used_at IS NULL", code.ID).
			Updates(map[string]any{"code_hash": hash, "channel": channel, "sent_at": sentAt})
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
	code.Channel = channel
	code.SentAt = sentAt

	return true, nil
}

// DeletePhoneCode forgets a sign-in whose code was never sent.
func (s *Store) DeletePhoneCode(ctx context.Context, id uuid.UUID) error {
	return translate(s.db.WithContext(ctx).Where("id = ? AND used_at IS NULL", id).Delete(&model.PhoneCode{}).Error)
}

func (s *Store) UnsendPhoneCode(ctx context.Context, was *model.PhoneCode) error {
	return translate(s.db.WithContext(ctx).Model(&model.PhoneCode{}).
		Where("id = ? AND used_at IS NULL", was.ID).
		Updates(map[string]any{"code_hash": was.CodeHash, "channel": was.Channel, "sent_at": was.SentAt}).Error)
}

func (s *Store) ProvePhone(ctx context.Context, user *model.User, at time.Time, proved model.AuditLog) error {
	var ended endedSessions

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rows []struct {
			IsEmailVerified bool
			IsPhoneVerified bool
		}
		err := tx.Raw("SELECT is_email_verified, is_phone_verified FROM users WHERE id = ? FOR UPDATE", user.ID).Scan(&rows).Error
		if err != nil || len(rows) == 0 || rows[0].IsPhoneVerified {
			return err
		}

		if !rows[0].IsEmailVerified {
			if ended, err = clearBeforeProofIn(tx, user.ID, at, proved); err != nil {
				return err
			}
		}

		return tx.Model(&model.User{}).Where("id = ?", user.ID).UpdateColumn("is_phone_verified", true).Error
	})
	if err != nil {
		return translate(err)
	}

	user.IsPhoneVerified = true
	s.sessionsEnded(ctx, ended)

	return nil
}
