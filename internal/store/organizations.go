package store

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/model"
)

func (s *Store) Organization(ctx context.Context) (*model.Organization, error) {
	organization, err := cached(ctx, s, cache.Organization, "settings", func() (model.Organization, error) {
		loaded, err := s.loadOrganization(ctx)
		if err != nil {
			return model.Organization{}, err
		}
		return *loaded, nil
	})
	if err != nil {
		return nil, err
	}
	return &organization, nil
}

func (s *Store) loadOrganization(ctx context.Context) (*model.Organization, error) {
	var organization model.Organization

	err := translate(s.db.WithContext(ctx).Order("created_at").First(&organization).Error)
	switch {
	case err == nil:
		return &organization, nil
	case !errors.Is(err, ErrNotFound):
		return nil, err
	}

	organization = model.DefaultOrganization()
	if err := s.db.WithContext(ctx).Create(&organization).Error; err != nil {
		return nil, translate(err)
	}

	s.forget(ctx, cache.Organization)

	return &organization, nil
}

func (s *Store) SeedOrganization(ctx context.Context, build func(*model.Organization) error) (bool, error) {
	decides, err := seedSettings(ctx, s, model.DefaultOrganization, build)
	if decides {
		s.forget(ctx, cache.Organization)
	}
	return decides, err
}

func (s *Store) UpdateOrganization(ctx context.Context, change func(*model.Organization) (bool, error)) (*model.Organization, error) {
	organization, err := updateSettings(ctx, s, model.DefaultOrganization, change)
	if err != nil {
		return nil, err
	}

	s.forget(ctx, cache.Organization)

	return organization, nil
}

func (s *Store) OrganizationLogo(ctx context.Context) (*model.OrganizationLogo, error) {
	var logo model.OrganizationLogo
	if err := s.db.WithContext(ctx).Order("created_at").First(&logo).Error; err != nil {
		return nil, translate(err)
	}

	return &logo, nil
}

func (s *Store) SetOrganizationLogo(ctx context.Context, logo model.OrganizationLogo) (*model.Organization, error) {
	organization, err := updateSettingsWith(ctx, s, model.DefaultOrganization, func(tx *gorm.DB, organization *model.Organization) (bool, error) {
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&model.OrganizationLogo{}).Error; err != nil {
			return false, err
		}
		if err := tx.Create(&logo).Error; err != nil {
			return false, err
		}

		organization.LogoVersion = logo.Version

		return true, nil
	})
	if err != nil {
		return nil, err
	}

	s.forget(ctx, cache.Organization)

	return organization, nil
}

func (s *Store) RemoveOrganizationLogo(ctx context.Context) (*model.Organization, bool, error) {
	removed := false

	organization, err := updateSettingsWith(ctx, s, model.DefaultOrganization, func(tx *gorm.DB, organization *model.Organization) (bool, error) {
		result := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&model.OrganizationLogo{})
		if result.Error != nil {
			return false, result.Error
		}

		removed = result.RowsAffected > 0 || organization.LogoVersion != ""
		organization.LogoVersion = ""

		return removed, nil
	})
	if err != nil {
		return nil, false, err
	}

	if removed {
		s.forget(ctx, cache.Organization)
	}

	return organization, removed, nil
}
