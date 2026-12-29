package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/model"
)

func (s *Store) LoginFlows(ctx context.Context) ([]model.LoginFlow, error) {
	var flows []model.LoginFlow
	err := s.db.WithContext(ctx).Order("is_default DESC, name").Find(&flows).Error

	return flows, err
}

func (s *Store) LoginFlow(ctx context.Context, id uuid.UUID) (*model.LoginFlow, error) {
	return cached(ctx, s, cache.LoginFlows, "id:"+id.String(), func() (*model.LoginFlow, error) {
		var flow model.LoginFlow
		if err := s.db.WithContext(ctx).First(&flow, "id = ?", id).Error; err != nil {
			return nil, translate(err)
		}

		return &flow, nil
	})
}

func (s *Store) DefaultLoginFlow(ctx context.Context) (*model.LoginFlow, error) {
	flow, err := cached(ctx, s, cache.LoginFlows, "default", func() (model.LoginFlow, error) {
		loaded, err := findOrMake(s.db.WithContext(ctx).Where("is_default"), model.DefaultLoginFlow)
		if err != nil {
			return model.LoginFlow{}, err
		}
		return *loaded, nil
	})
	if err != nil {
		return nil, err
	}
	return &flow, nil
}

func (s *Store) EffectiveLoginFlow(ctx context.Context, app *model.Application) (*model.LoginFlow, error) {
	if app != nil && app.LoginFlowID != nil {
		flow, err := s.LoginFlow(ctx, *app.LoginFlowID)
		switch {
		case err == nil && flow.IsEnabled:
			return flow, nil
		case err != nil && !errors.Is(err, ErrNotFound):
			return nil, err
		}
	}

	return s.DefaultLoginFlow(ctx)
}

func (s *Store) EnabledLoginFlowOffers(ctx context.Context, step model.LoginStep) (bool, error) {
	return cached(ctx, s, cache.LoginFlows, "offers:"+string(step), func() (bool, error) {
		return exists(s.db.WithContext(ctx).Model(&model.LoginFlow{}).
			Where("is_enabled AND steps @> ?::jsonb", `["`+string(step)+`"]`))
	})
}

func (s *Store) CreateLoginFlow(ctx context.Context, flow *model.LoginFlow) error {
	return s.writeLoginFlow(ctx, flow, func(tx *gorm.DB) error { return tx.Create(flow).Error })
}

func (s *Store) SaveLoginFlow(ctx context.Context, flow *model.LoginFlow) error {
	return s.writeLoginFlow(ctx, flow, func(tx *gorm.DB) error { return saveRow(tx, flow) })
}

func (s *Store) writeLoginFlow(ctx context.Context, flow *model.LoginFlow, write func(*gorm.DB) error) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if flow.IsDefault {
			if err := demoteDefault(tx, &model.LoginFlow{}, "login flow", flow.ID); err != nil {
				return err
			}
		}
		return write(tx)
	})

	return s.forgetting(ctx, translate(err), cache.LoginFlows)
}

var ErrDefaultLoginFlow = errors.New("the default flow cannot be removed")

func (s *Store) DeleteLoginFlow(ctx context.Context, flow *model.LoginFlow) error {
	if flow.IsDefault {
		return ErrDefaultLoginFlow
	}

	// The applications that used it go back to the default (ON DELETE SET NULL).
	return s.forgetting(ctx, s.db.WithContext(ctx).Delete(flow).Error, cache.LoginFlows, cache.Clients)
}

func (s *Store) LoginFlowApplications(ctx context.Context) (map[uuid.UUID]int64, error) {
	return s.countBy(ctx, "applications", "login_flow_id", nil)
}
