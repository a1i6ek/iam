package store

import (
	"context"
	"errors"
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
		swept(s.deleteInBatches(ctx, table, "expires_at < ?", now))
	}

	swept(s.DeleteDueUsers(ctx, now))

	// KeepSwept clears these every grace; this is for a server that sweeps
	// only through here.
	_, err := s.ForgetRefreshSuccessors(ctx, now)
	swept(0, err)

	if !auditBefore.IsZero() {
		swept(s.deleteInBatches(ctx, &model.AuditLog{}, "created_at < ?", auditBefore))
	}

	return removed, errors.Join(failures...)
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

	// A replaced refresh token's sealed successor is a copy of a live token,
	// kept only for a retry within the grace, so it goes within one more.
	successors := time.NewTicker(model.RefreshReuseGrace)
	defer successors.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sweep()
		case <-successors.C:
			if _, err := s.ForgetRefreshSuccessors(ctx, time.Now()); err != nil && ctx.Err() == nil {
				log.Error("clearing sealed refresh tokens failed", "error", err)
			}
		}
	}
}
