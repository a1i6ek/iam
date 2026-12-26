package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/model"
)

func (s *Store) UserAvatar(ctx context.Context, userID uuid.UUID) (*model.UserAvatar, error) {
	var avatar model.UserAvatar
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Take(&avatar).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &avatar, nil
}

func (s *Store) UserAvatarVersion(ctx context.Context, userID uuid.UUID) (string, error) {
	var versions []string
	err := s.db.WithContext(ctx).Model(&model.UserAvatar{}).
		Where("user_id = ?", userID).Limit(1).Pluck("version", &versions).Error
	if err != nil || len(versions) == 0 {
		return "", err
	}
	return versions[0], nil
}

func (s *Store) SetUserAvatar(ctx context.Context, avatar *model.UserAvatar) error {
	return translate(s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"content_type", "data", "version", "updated_at"}),
	}).Create(avatar).Error)
}

func (s *Store) AddUserAvatar(ctx context.Context, avatar *model.UserAvatar) error {
	return translate(s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoNothing: true,
	}).Create(avatar).Error)
}

func (s *Store) RemoveUserAvatar(ctx context.Context, userID uuid.UUID) (bool, error) {
	result := s.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&model.UserAvatar{})
	return result.RowsAffected > 0, translate(result.Error)
}
