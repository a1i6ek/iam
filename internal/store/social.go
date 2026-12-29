package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/model"
)

func (s *Store) SocialProviders(ctx context.Context, enabledOnly bool) ([]model.SocialProvider, error) {
	query := s.db.WithContext(ctx).Order("position, created_at")
	if enabledOnly {
		query = query.Where("is_enabled = ?", true)
	}

	var providers []model.SocialProvider
	err := query.Find(&providers).Error

	return providers, err
}

type SocialButton struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// SocialButtons returns enabled providers as buttons, through the cache.
// Buttons, not providers, so sealed secrets never reach the cache.
func (s *Store) SocialButtons(ctx context.Context) ([]SocialButton, error) {
	return cached(ctx, s, cache.SocialButtons, "enabled", func() ([]SocialButton, error) {
		providers, err := s.SocialProviders(ctx, true)
		if err != nil {
			return nil, err
		}

		buttons := make([]SocialButton, 0, len(providers))
		for _, provider := range providers {
			buttons = append(buttons, SocialButton{Slug: provider.Slug, Name: provider.Name, Kind: string(provider.Kind)})
		}

		return buttons, nil
	})
}

func (s *Store) SocialProvider(ctx context.Context, id uuid.UUID) (*model.SocialProvider, error) {
	var provider model.SocialProvider
	if err := s.db.WithContext(ctx).First(&provider, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}

	return &provider, nil
}

func (s *Store) SocialProviderBySlug(ctx context.Context, slug string) (*model.SocialProvider, error) {
	var provider model.SocialProvider
	if err := s.db.WithContext(ctx).First(&provider, "slug = ?", slug).Error; err != nil {
		return nil, translate(err)
	}

	return &provider, nil
}

func (s *Store) CreateSocialProvider(ctx context.Context, provider *model.SocialProvider) error {
	if err := translate(s.db.WithContext(ctx).Create(provider).Error); err != nil {
		return err
	}

	s.forget(ctx, cache.SocialButtons)

	return nil
}

func (s *Store) SaveSocialProvider(ctx context.Context, provider *model.SocialProvider) error {
	if err := saveRow(s.db.WithContext(ctx), provider); err != nil {
		return err
	}

	s.forget(ctx, cache.SocialButtons)

	return nil
}

var ErrOnlyWayIn = errors.New("the only way an account signs in")

// stranded are the accounts that sign in through one provider alone.
const stranded = `SELECT EXISTS (SELECT 1 FROM users
	WHERE email = '' AND phone = ''
	  AND EXISTS (SELECT 1 FROM social_identities WHERE user_id = users.id AND provider_id = ?)
	  AND NOT EXISTS (SELECT 1 FROM social_identities WHERE user_id = users.id AND provider_id <> ?))`

func (s *Store) DeleteSocialProvider(ctx context.Context, provider *model.SocialProvider) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var found bool
		if err := tx.Raw(stranded, provider.ID, provider.ID).Scan(&found).Error; err != nil {
			return err
		}
		if found {
			return ErrOnlyWayIn
		}

		return tx.Delete(provider).Error
	})
	if err != nil {
		return err
	}

	s.forget(ctx, cache.SocialButtons)

	return nil
}

func (s *Store) NextSocialPosition(ctx context.Context) (int, error) {
	return s.nextPosition(ctx, &model.SocialProvider{})
}

func (s *Store) SocialIdentityCounts(ctx context.Context) (map[uuid.UUID]int64, error) {
	return s.countBy(ctx, "social_identities", "provider_id", nil)
}

func (s *Store) SocialIdentity(ctx context.Context, providerID uuid.UUID, subject string) (*model.SocialIdentity, error) {
	var identity model.SocialIdentity
	err := s.db.WithContext(ctx).
		First(&identity, "provider_id = ? AND subject = ?", providerID, subject).Error
	if err != nil {
		return nil, translate(err)
	}

	return &identity, nil
}

func (s *Store) CreateSocialIdentity(ctx context.Context, identity *model.SocialIdentity) error {
	return translate(s.db.WithContext(ctx).Create(identity).Error)
}

func (s *Store) MarkIdentityUsed(ctx context.Context, identity *model.SocialIdentity, email string, at time.Time) error {
	identity.LastLoginAt = &at
	identity.Email = email

	return translate(s.db.WithContext(ctx).
		Model(identity).
		Updates(map[string]any{"last_login_at": at, "email": email}).Error)
}

func (s *Store) DeleteSocialIdentity(ctx context.Context, identity *model.SocialIdentity) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id", "email", "phone").
			First(&user, "id = ?", identity.UserID).Error
		if err != nil {
			return translate(err)
		}

		if user.SignsInOnlyThroughProviders() {
			others, err := exists(tx.Model(&model.SocialIdentity{}).
				Where("user_id = ? AND id <> ?", identity.UserID, identity.ID))
			if err != nil {
				return err
			}
			if !others {
				return ErrOnlyWayIn
			}
		}

		return tx.Delete(identity).Error
	})
}

func (s *Store) SignsInThroughProviders(ctx context.Context, userID uuid.UUID) (bool, error) {
	return exists(s.db.WithContext(ctx).Model(&model.SocialIdentity{}).Where("user_id = ?", userID))
}

func (s *Store) CreateSocialLogin(ctx context.Context, login *model.SocialLogin) error {
	return translate(s.db.WithContext(ctx).Create(login).Error)
}

func (s *Store) TakeSocialLogin(ctx context.Context, stateHash string, now time.Time) (*model.SocialLogin, error) {
	var login model.SocialLogin

	err := s.db.WithContext(ctx).
		Clauses(clause.Returning{}).
		Where("state_hash = ? AND expires_at > ?", stateHash, now).
		Delete(&login).Error
	if err != nil {
		return nil, translate(err)
	}

	if login.ID == uuid.Nil {
		return nil, ErrNotFound
	}

	return &login, nil
}

func (s *Store) SocialAccountsFor(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID][]model.SocialAccount, error) {
	accounts := map[uuid.UUID][]model.SocialAccount{}
	if len(userIDs) == 0 {
		return accounts, nil
	}

	var rows []struct {
		ID          uuid.UUID
		UserID      uuid.UUID
		Provider    string
		Slug        string
		Kind        model.SocialKind
		Email       string
		ConnectedAt time.Time
		LastLoginAt *time.Time
	}

	err := s.db.WithContext(ctx).
		Table("social_identities AS i").
		Select(`i.id, i.user_id, p.name AS provider, p.slug, p.kind,
			i.email, i.created_at AS connected_at, i.last_login_at`).
		Joins("JOIN social_providers p ON p.id = i.provider_id").
		Where("i.user_id IN ?", userIDs).
		Order("p.position, i.created_at").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		accounts[row.UserID] = append(accounts[row.UserID], model.SocialAccount{
			ID:          row.ID,
			Provider:    row.Provider,
			Slug:        row.Slug,
			Kind:        row.Kind,
			Email:       row.Email,
			ConnectedAt: row.ConnectedAt,
			LastLoginAt: row.LastLoginAt,
		})
	}

	return accounts, nil
}

func (s *Store) SocialIdentityByID(ctx context.Context, id uuid.UUID) (*model.SocialIdentity, error) {
	var identity model.SocialIdentity
	if err := s.db.WithContext(ctx).First(&identity, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}

	return &identity, nil
}
