package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/model"
)

func (s *Store) CreateDeviceAuthorization(ctx context.Context, device *model.DeviceAuthorization) error {
	return translate(s.db.WithContext(ctx).Omit(clause.Associations).Create(device).Error)
}

func (s *Store) DeviceByCode(ctx context.Context, hash string) (*model.DeviceAuthorization, error) {
	return s.device(ctx, "device_code_hash = ?", hash)
}

func (s *Store) DeviceByUserCode(ctx context.Context, hash string, now time.Time) (*model.DeviceAuthorization, error) {
	return s.device(ctx, "user_code_hash = ? AND status = ? AND expires_at > ?", hash, model.DevicePending, now)
}

func (s *Store) device(ctx context.Context, condition string, args ...any) (*model.DeviceAuthorization, error) {
	var device model.DeviceAuthorization
	if err := s.db.WithContext(ctx).Preload("Application").Where(condition, args...).First(&device).Error; err != nil {
		return nil, translate(err)
	}

	return &device, nil
}

func (s *Store) PolledDevice(ctx context.Context, device uuid.UUID, at time.Time, slowDown bool) error {
	changes := map[string]any{"last_polled_at": at}
	if slowDown {
		changes["interval"] = gorm.Expr("interval + ?", model.DeviceInterval)
	}

	return s.db.WithContext(ctx).Model(&model.DeviceAuthorization{}).Where("id = ?", device).Updates(changes).Error
}

func (s *Store) AnswerDevice(ctx context.Context, device *model.DeviceAuthorization, approved bool, user uuid.UUID, session *model.UserSession, at time.Time) (bool, error) {
	changes := map[string]any{"status": model.DeviceDenied}
	if approved {
		// A map update skips the column's serializer, so the list is
		// written as the JSON it would have made.
		methods, err := json.Marshal(session.Methods)
		if err != nil {
			return false, err
		}
		changes = map[string]any{
			"status":           model.DeviceApproved,
			"user_id":          user,
			"session_id":       session.ID,
			"authenticated_at": session.AuthenticatedAt,
			"methods":          string(methods),
		}
	}

	result := s.db.WithContext(ctx).Model(&model.DeviceAuthorization{}).
		Where("id = ? AND status = ? AND expires_at > ?", device.ID, model.DevicePending, at).
		Updates(changes)

	return result.RowsAffected == 1, result.Error
}

func (s *Store) ClaimDevice(ctx context.Context, device uuid.UUID, at time.Time) (bool, error) {
	result := s.db.WithContext(ctx).Model(&model.DeviceAuthorization{}).
		Where("id = ? AND status = ? AND used_at IS NULL", device, model.DeviceApproved).
		Update("used_at", at)

	return result.RowsAffected == 1, result.Error
}
