package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/a1i6ek/iam/internal/model"
)

type APIIntrospector struct {
	Application model.Application
	Listed      bool
}

func (s *Store) APIIntrospectors(ctx context.Context, apiID uuid.UUID, only []uuid.UUID) ([]APIIntrospector, error) {
	apps, err := s.applicationsAmong(ctx, only)
	if err != nil {
		return nil, err
	}

	var listed []uuid.UUID
	if err := s.db.WithContext(ctx).Model(&model.APIIntrospector{}).
		Where("api_id = ?", apiID).Pluck("application_id", &listed).Error; err != nil {
		return nil, err
	}

	isListed := setOf(listed)
	out := make([]APIIntrospector, len(apps))
	for i, app := range apps {
		out[i] = APIIntrospector{Application: app, Listed: isListed[app.ID]}
	}

	return out, nil
}

func (s *Store) SetAPIIntrospectors(ctx context.Context, apiID uuid.UUID, applications []uuid.UUID, at time.Time) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("api_id = ?", apiID).Delete(&model.APIIntrospector{}).Error; err != nil {
			return err
		}
		if len(applications) == 0 {
			return nil
		}

		rows := make([]model.APIIntrospector, len(applications))
		for i, id := range applications {
			rows[i] = model.APIIntrospector{APIID: apiID, ApplicationID: id, CreatedAt: at}
		}
		return tx.Omit("API", "Application").Create(&rows).Error
	})
}

func (s *Store) MayIntrospect(ctx context.Context, applicationID uuid.UUID, audiences []string) (bool, error) {
	if len(audiences) == 0 {
		return false, nil
	}

	return exists(s.db.WithContext(ctx).Model(&model.APIIntrospector{}).
		Joins("JOIN apis ON apis.id = api_introspectors.api_id").
		Where("api_introspectors.application_id = ? AND apis.identifier IN ?", applicationID, audiences))
}
