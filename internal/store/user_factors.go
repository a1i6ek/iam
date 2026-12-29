package store

import (
	"cmp"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/model"
)

func (s *Store) UserFactors(ctx context.Context, user uuid.UUID) ([]model.UserFactor, error) {
	var factors []model.UserFactor
	err := s.db.WithContext(ctx).Where("user_id = ?", user).Order("created_at").Find(&factors).Error

	return factors, err
}

func (s *Store) HasUserFactor(ctx context.Context, user uuid.UUID) (bool, error) {
	return exists(confirmedFactors(s.db.WithContext(ctx), user))
}

func confirmedFactors(db *gorm.DB, user uuid.UUID) *gorm.DB {
	return db.Model(&model.UserFactor{}).Where("user_id = ? AND confirmed_at IS NOT NULL", user)
}

func (s *Store) StartUserFactor(ctx context.Context, factor *model.UserFactor) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Where("user_id = ? AND method = ? AND confirmed_at IS NULL", factor.UserID, factor.Method).
			Delete(&model.UserFactor{}).Error
		if err != nil {
			return err
		}

		return tx.Omit(clause.Associations).Create(factor).Error
	})
}

var ErrHasFactor = errors.New("the account already has a second factor")

// ConfirmUserFactor finishes setting a factor up: ErrHasFactor when it had to
// be the account's first and is not, ErrDuplicate for a passkey some account
// already has.
func (s *Store) ConfirmUserFactor(ctx context.Context, factor *model.UserFactor, at time.Time, onlyFirst bool) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockUntilCommit(tx, "user factors:"+factor.UserID.String()); err != nil {
			return err
		}

		if onlyFirst {
			if has, err := exists(confirmedFactors(tx, factor.UserID)); err != nil || has {
				return cmp.Or(err, ErrHasFactor)
			}
		}

		result := tx.Model(&model.UserFactor{}).
			Where("id = ? AND confirmed_at IS NULL", factor.ID).
			Updates(map[string]any{
				"secret":        factor.Secret,
				"credential_id": factor.CredentialID,
				"label":         factor.Label,
				"confirmed_at":  at,
				"last_used_at":  factor.LastUsedAt,
			})
		if result.Error != nil {
			return translate(result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrAlreadyUsed
		}

		factor.ConfirmedAt = &at

		return nil
	})
}

func (s *Store) ClaimUserFactorStep(ctx context.Context, factor uuid.UUID, at time.Time) (bool, error) {
	result := s.db.WithContext(ctx).Model(&model.UserFactor{}).
		Where("id = ? AND confirmed_at IS NOT NULL AND (last_used_at IS NULL OR last_used_at < ?)", factor, at).
		Update("last_used_at", at)

	return result.RowsAffected == 1, result.Error
}

func (s *Store) UsedPasskey(ctx context.Context, factor uuid.UUID, secret string, at time.Time) error {
	return s.db.WithContext(ctx).Model(&model.UserFactor{}).
		Where("id = ?", factor).
		Updates(map[string]any{"secret": secret, "last_used_at": at}).Error
}

func (s *Store) RemoveUserFactor(ctx context.Context, user, factor uuid.UUID) (bool, error) {
	removed := false

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Two factors removed at once would each see the other, and leave the
		// recovery codes of an account with neither.
		if err := lockUntilCommit(tx, "user factors:"+user.String()); err != nil {
			return err
		}

		result := tx.Where("id = ? AND user_id = ?", factor, user).Delete(&model.UserFactor{})
		if result.Error != nil {
			return result.Error
		}
		removed = result.RowsAffected == 1

		if left, err := exists(confirmedFactors(tx, user)); err != nil || left {
			return err
		}

		return tx.Where("user_id = ?", user).Delete(&model.UserRecoveryCode{}).Error
	})

	return removed, err
}

func (s *Store) ReplaceRecoveryCodes(ctx context.Context, user uuid.UUID, hashes []string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", user).Delete(&model.UserRecoveryCode{}).Error; err != nil {
			return err
		}

		codes := make([]model.UserRecoveryCode, len(hashes))
		for i, hash := range hashes {
			codes[i] = model.UserRecoveryCode{UserID: user, CodeHash: hash}
		}

		return tx.Omit(clause.Associations).Create(&codes).Error
	})
}

func (s *Store) ConsumeUserRecoveryCode(ctx context.Context, user uuid.UUID, hash string, at time.Time) (bool, error) {
	result := s.db.WithContext(ctx).Model(&model.UserRecoveryCode{}).
		Where("user_id = ? AND code_hash = ? AND used_at IS NULL", user, hash).
		Update("used_at", at)

	return result.RowsAffected == 1, result.Error
}

func (s *Store) RecoveryCodesLeft(ctx context.Context, user uuid.UUID) (int, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&model.UserRecoveryCode{}).
		Where("user_id = ? AND used_at IS NULL", user).
		Count(&count).Error

	return int(count), err
}

func (s *Store) CreatePendingSignIn(ctx context.Context, pending *model.PendingSignIn) error {
	return s.db.WithContext(ctx).Omit(clause.Associations).Create(pending).Error
}

// PendingSignInByHash is a sign-in waiting for its second factor, with its
// user; ErrNotFound if there is none.
func (s *Store) PendingSignInByHash(ctx context.Context, hash string) (*model.PendingSignIn, error) {
	var pending model.PendingSignIn
	if err := s.db.WithContext(ctx).Preload("User").First(&pending, "handle_hash = ?", hash).Error; err != nil {
		return nil, translate(err)
	}

	return &pending, nil
}

func (s *Store) ConsumePendingSignIn(ctx context.Context, pending *model.PendingSignIn, at time.Time) (bool, error) {
	result := s.db.WithContext(ctx).Model(&model.PendingSignIn{}).
		Where("id = ? AND used_at IS NULL", pending.ID).
		Update("used_at", at)
	if result.Error != nil {
		return false, result.Error
	}

	pending.UsedAt = &at

	return result.RowsAffected == 1, nil
}

func (s *Store) OfferPasskey(ctx context.Context, pending *model.PendingSignIn, ceremony string) error {
	err := s.db.WithContext(ctx).Model(&model.PendingSignIn{}).
		Where("id = ?", pending.ID).
		Update("passkey", ceremony).Error
	if err == nil {
		pending.Passkey = ceremony
	}

	return err
}

// TakePasskey spends the passkey ceremony a waiting sign-in offered, with one
// conditional UPDATE, so its challenge is answered once: "" when none is on
// offer, or another answer took it first.
func (s *Store) TakePasskey(ctx context.Context, pending uuid.UUID) (string, error) {
	var taken []string
	err := s.db.WithContext(ctx).Raw(`
		UPDATE pending_sign_ins SET passkey = ''
		FROM (SELECT id, passkey FROM pending_sign_ins WHERE id = ? FOR UPDATE) offered
		WHERE pending_sign_ins.id = offered.id AND offered.passkey <> ''
		RETURNING offered.passkey`, pending).Scan(&taken).Error
	if err != nil || len(taken) == 0 {
		return "", err
	}

	return taken[0], nil
}

func (s *Store) ResetTwoStep(ctx context.Context, user uuid.UUID) (int64, error) {
	var removed int64

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Where("user_id = ?", user).Delete(&model.UserFactor{})
		if result.Error != nil {
			return result.Error
		}
		removed = result.RowsAffected

		if err := tx.Where("user_id = ?", user).Delete(&model.UserRecoveryCode{}).Error; err != nil {
			return err
		}

		return tx.Where("user_id = ?", user).Delete(&model.PendingSignIn{}).Error
	})

	return removed, err
}

func (s *Store) UsersWithTwoStep(ctx context.Context, users []uuid.UUID) (map[uuid.UUID]bool, error) {
	var ids []uuid.UUID
	err := s.db.WithContext(ctx).Model(&model.UserFactor{}).
		Distinct("user_id").
		Where("user_id IN ? AND confirmed_at IS NOT NULL", users).
		Pluck("user_id", &ids).Error

	with := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		with[id] = true
	}

	return with, err
}

func (s *Store) CreatePasskeyLogin(ctx context.Context, login *model.PasskeyLogin) error {
	return s.db.WithContext(ctx).Create(login).Error
}

func (s *Store) ClaimPasskeyLogin(ctx context.Context, hash string, at time.Time) (*model.PasskeyLogin, error) {
	var login model.PasskeyLogin
	if err := s.db.WithContext(ctx).First(&login, "handle_hash = ?", hash).Error; err != nil {
		return nil, translate(err)
	}

	result := s.db.WithContext(ctx).Model(&model.PasskeyLogin{}).
		Where("id = ? AND used_at IS NULL AND expires_at > ?", login.ID, at).
		Update("used_at", at)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, ErrAlreadyUsed
	}

	return &login, nil
}

func (s *Store) UserFactorByCredential(ctx context.Context, user uuid.UUID, credential string) (*model.UserFactor, error) {
	var factor model.UserFactor
	err := s.db.WithContext(ctx).
		First(&factor, "user_id = ? AND credential_id = ? AND confirmed_at IS NOT NULL", user, credential).Error
	if err != nil {
		return nil, translate(err)
	}

	return &factor, nil
}
