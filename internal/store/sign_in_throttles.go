package store

import (
	"context"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/model"
)

// ReserveSignIn counts an attempt against every key before it is checked, or
// refuses it, counting nothing, while any of them has to wait.
func (s *Store) ReserveSignIn(ctx context.Context, keys []model.ThrottleKey, now time.Time) (bool, error) {
	if len(keys) == 0 {
		return true, nil
	}

	// In one order, so two attempts sharing keys never lock each other out.
	sorted := slices.Clone(keys)
	slices.SortFunc(sorted, func(a, b model.ThrottleKey) int { return strings.Compare(a.Key, b.Key) })
	sorted = slices.CompactFunc(sorted, func(a, b model.ThrottleKey) bool { return a.Key == b.Key })

	allowed := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		rows := make([]model.SignInThrottle, len(sorted))
		for i, key := range sorted {
			rows[i] = model.SignInThrottle{Key: key.Key, ExpiresAt: now.Add(model.ThrottleMemory)}
		}

		// One statement makes the missing rows, locks the others and reads
		// them all: an update that changes nothing still locks its row.
		if err := upsertThrottles(tx, rows, "key"); err != nil {
			return err
		}

		for i := range rows {
			if !now.Before(rows[i].ExpiresAt) {
				rows[i].Failures, rows[i].BlockedUntil = 0, nil
			}
			if rows[i].BlockedUntil != nil && now.Before(*rows[i].BlockedUntil) {
				return nil
			}
		}
		allowed = true

		for i, key := range sorted {
			row := &rows[i]
			row.Failures++
			row.ExpiresAt = now.Add(model.ThrottleMemory)
			if wait := model.ThrottleWait(row.Failures, key.Free); wait > 0 {
				until := now.Add(wait)
				row.BlockedUntil = &until
			}
		}

		return upsertThrottles(tx, rows, "failures", "blocked_until", "expires_at", "updated_at")
	})

	return allowed && err == nil, err
}

// upsertThrottles writes rows, taking only these columns for a key already
// there, and leaves in rows what the table then holds.
func upsertThrottles(tx *gorm.DB, rows []model.SignInThrottle, columns ...string) error {
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns(columns),
	}, clause.Returning{}).Create(&rows).Error
}

// ClearSignIn forgets the counts of keys an attempt has just succeeded
// against.
func (s *Store) ClearSignIn(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return s.db.WithContext(ctx).Where("key IN ?", keys).Delete(&model.SignInThrottle{}).Error
}

func (s *Store) ReturnSignIn(ctx context.Context, key model.ThrottleKey) error {
	return s.db.WithContext(ctx).Model(&model.SignInThrottle{}).
		Where("key = ? AND failures > 0", key.Key).
		Updates(map[string]any{
			"failures":      gorm.Expr("failures - 1"),
			"blocked_until": gorm.Expr("CASE WHEN failures - 1 < ? THEN NULL ELSE blocked_until END", key.Free),
		}).Error
}

// ClaimOnceEvery says whether `key` is due: true at most once every `every`,
// by one conditional upsert, so servers racing for it let one through. Kept
// with the throttles, and swept like them.
func (s *Store) ClaimOnceEvery(ctx context.Context, key string, now time.Time, every time.Duration) (bool, error) {
	until := now.Add(every)
	row := model.SignInThrottle{Key: key, BlockedUntil: &until, ExpiresAt: until}

	result := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "key"}},
		DoUpdates: clause.Assignments(map[string]any{
			"blocked_until": until,
			"expires_at":    until,
		}),
		Where: clause.Where{Exprs: []clause.Expression{
			gorm.Expr("sign_in_throttles.blocked_until IS NULL OR sign_in_throttles.blocked_until <= ?", now),
		}},
	}).Create(&row)

	return result.RowsAffected == 1, result.Error
}
