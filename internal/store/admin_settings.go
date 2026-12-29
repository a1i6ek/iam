package store

import (
	"context"

	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/model"
)

func (s *Store) AdminSettings(ctx context.Context) (*model.AdminSettings, error) {
	settings, err := cached(ctx, s, cache.AdminSettings, "settings", func() (model.AdminSettings, error) {
		return readSettings(ctx, s, model.DefaultAdminSettings)
	})
	if err != nil {
		return nil, err
	}

	return &settings, nil
}

func (s *Store) EnsureAdminSettings(ctx context.Context, mfaRequired bool) error {
	settings := model.AdminSettings{RequireMFA: mfaRequired}
	return s.forgetting(ctx, makeIfMissing(s.db.WithContext(ctx), settings), cache.AdminSettings)
}

func (s *Store) UpdateAdminSettings(ctx context.Context, change func(*model.AdminSettings) (bool, error)) (*model.AdminSettings, error) {
	settings, err := updateSettings(ctx, s, model.DefaultAdminSettings, change)
	return settings, s.forgetting(ctx, err, cache.AdminSettings)
}

func (s *Store) AdminMFACounts(ctx context.Context) (total, withMFA int64, err error) {
	var counts struct{ Total, WithMFA int64 }
	err = s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) AS total,
			COUNT(*) FILTER (WHERE EXISTS (
				SELECT 1 FROM admin_factors WHERE admin_id = admins.id AND confirmed_at IS NOT NULL
			)) AS with_mfa
		FROM admins`).Scan(&counts).Error

	return counts.Total, counts.WithMFA, err
}
