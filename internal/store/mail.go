package store

import (
	"context"

	"github.com/a1i6ek/iam/internal/model"
)

// MailSettings is not cached: email is rare, and the row carries a sealed
// password. Until it is saved, it is the default, which sends nothing.
func (s *Store) MailSettings(ctx context.Context) (*model.MailSettings, error) {
	settings, err := readSettings(ctx, s, model.DefaultMailSettings)
	if err != nil {
		return nil, err
	}

	return &settings, nil
}

func (s *Store) SeedMailSettings(ctx context.Context, build func(*model.MailSettings) error) (bool, error) {
	return seedSettings(ctx, s, model.DefaultMailSettings, build)
}

func (s *Store) UpdateMailSettings(ctx context.Context, change func(*model.MailSettings) (bool, error)) (*model.MailSettings, error) {
	return updateSettings(ctx, s, model.DefaultMailSettings, change)
}
