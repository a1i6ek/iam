package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/model"
)

const sweepInterval = time.Hour

const sweepBatch = 5000

var expiring = []any{
	&model.LogoutDelivery{},
	&model.AuthorizationRequest{},
	&model.PushedRequest{},
	&model.DeviceAuthorization{},
	&model.AuthorizationCode{},
	&model.RefreshToken{},
	&model.UserSession{},
	&model.PasswordReset{},
	&model.EmailVerification{},
	&model.LoginCode{},
	&model.PhoneCode{},
	&model.PendingSignIn{},
	&model.PasskeyLogin{},
	&model.AdminSession{},
	&model.SocialLogin{},
	&model.SSOLogin{},
	&model.SAMLAssertion{},
	&model.ClientAssertion{},
	&model.AppChallenge{},
	&model.AppAttestKey{},
	&model.TokenRevocation{},
	&model.SignInThrottle{},
}

// Sweep deletes what has expired and says how many rows went. A table that
// fails is reported and does not keep the rest from being swept.
func (s *Store) Sweep(ctx context.Context, now, auditBefore time.Time) (int64, error) {
	var removed int64
	var failures []error
	swept := func(n int64, err error) {
		removed += n
		if err != nil {
			failures = append(failures, err)
		}
	}

	for _, table := range expiring {
		if ctx.Err() != nil {
			break
		}
		// A refresh family's expiry moves at every use, so its sweep has a
		// column of its own (model.RefreshToken).
		column := "expires_at"
		if _, ok := table.(*model.RefreshToken); ok {
			column = "sweep_after"
		}
		swept(s.deleteInBatches(ctx, table, column+" < ?", now))
	}

	swept(s.DeleteDueUsers(ctx, now))

	if err := s.keepAuditMonths(ctx, auditBefore); err != nil {
		failures = append(failures, err)
	}

	return removed, errors.Join(failures...)
}

// auditMonthsAhead is how many months of the activity log are made before they
// come: as long as making them may fail before an entry lands outside them.
const auditMonthsAhead = 3

// keepAuditMonths makes the activity log's coming months, and drops those that
// ended before the time given; none for the zero time. An entry therefore goes
// with its month, up to a month after its retention.
func (s *Store) keepAuditMonths(ctx context.Context, before time.Time) error {
	db := s.db.WithContext(ctx)
	if err := db.Exec("SELECT add_audit_months(?)", auditMonthsAhead).Error; err != nil {
		return fmt.Errorf("make the activity log's months: %w", err)
	}
	if before.IsZero() {
		return nil
	}

	if err := db.Exec("SELECT drop_audit_months(?)", before).Error; err != nil {
		return fmt.Errorf("drop the activity log's old months: %w", err)
	}
	// What no month took, such as entries brought in from elsewhere.
	month := before.UTC()
	month = time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
	return translate(db.Exec("DELETE FROM audit_logs_rest WHERE created_at < ?", month).Error)
}

// deleteInBatches skips rows another server is sweeping, so two of them share
// the work and neither waits.
func (s *Store) deleteInBatches(ctx context.Context, table any, where string, arg any) (int64, error) {
	var removed int64

	for {
		batch := s.db.Model(table).
			Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Select("id").Where(where, arg).Limit(sweepBatch)

		result := s.db.WithContext(ctx).Where("id IN (?)", batch).Delete(table)
		if result.Error != nil {
			return removed, translate(result.Error)
		}

		removed += result.RowsAffected
		if result.RowsAffected < sweepBatch {
			return removed, nil
		}
	}
}

func (s *Store) KeepSwept(ctx context.Context, retention time.Duration, log *slog.Logger) {
	sweep := func() {
		now := time.Now()

		var auditBefore time.Time
		if retention > 0 {
			auditBefore = now.Add(-retention)
		}

		removed, err := s.Sweep(ctx, now, auditBefore)
		switch {
		case err != nil && ctx.Err() == nil:
			log.Error("sweeping expired records failed", "error", err, "removed", removed)
		case removed > 0:
			log.Info("swept expired records", "removed", removed)
		}
	}

	sweep()

	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sweep()
		}
	}
}
