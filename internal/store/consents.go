package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/model"
)

func (s *Store) Consent(ctx context.Context, user, application uuid.UUID) (*model.Consent, error) {
	var consent model.Consent
	err := s.db.WithContext(ctx).First(&consent, "user_id = ? AND application_id = ?", user, application).Error
	if err != nil {
		return nil, translate(err)
	}

	return &consent, nil
}

// AllowScopes adds to what a user allowed an application. The row is made
// before it is locked and read, so two consents given at once both count.
func (s *Store) AllowScopes(ctx context.Context, user, application uuid.UUID, scopes []string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		fresh := model.Consent{UserID: user, ApplicationID: application, Scopes: []string{}}
		if err := makeIfMissing(tx.Omit(clause.Associations), fresh); err != nil {
			return err
		}

		var consent model.Consent
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&consent, "user_id = ? AND application_id = ?", user, application).Error
		if err != nil {
			return err
		}

		consent.Allow(scopes)

		return tx.Model(&consent).Select("scopes").Updates(&consent).Error
	})
}

// ForgetConsent removes what a user allowed an application, so the next
// sign-in asks again. It reports whether there was anything to forget.
func (s *Store) ForgetConsent(ctx context.Context, user, application uuid.UUID) (bool, error) {
	result := s.db.WithContext(ctx).
		Where("user_id = ? AND application_id = ?", user, application).
		Delete(&model.Consent{})

	return result.RowsAffected > 0, result.Error
}

func (s *Store) UserConsents(ctx context.Context, user uuid.UUID) ([]model.Consent, error) {
	var consents []model.Consent
	err := s.db.WithContext(ctx).
		Preload("Application").
		Where("user_id = ?", user).
		Order("updated_at DESC").
		Find(&consents).Error

	return consents, err
}

func (s *Store) AcceptAgreements(ctx context.Context, user *model.User, at time.Time) error {
	if err := s.db.WithContext(ctx).Model(user).Update("agreements_accepted_at", at).Error; err != nil {
		return err
	}
	user.AgreementsAcceptedAt = &at

	return nil
}
