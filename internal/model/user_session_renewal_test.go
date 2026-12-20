package model

import (
	"testing"
	"time"
)

func TestASessionRenewsOnlyWhenItShould(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) *time.Time { at := now.Add(-d); return &at }
	month := 30 * 24 * 60 * 60

	tests := []struct {
		name    string
		session UserSession
		due     bool
	}{
		{
			name:    "in use, last renewed over an hour ago",
			session: UserSession{RenewFor: month, LastUsedAt: ago(2 * time.Hour), ExpiresAt: now.Add(time.Hour)},
			due:     true,
		},
		{
			name:    "renewed within the hour",
			session: UserSession{RenewFor: month, LastUsedAt: ago(10 * time.Minute), ExpiresAt: now.Add(time.Hour)},
		},
		{
			name: "never renewed, signed in over an hour ago",
			session: UserSession{Base: Base{CreatedAt: now.Add(-2 * time.Hour)}, RenewFor: month,
				AuthenticatedAt: now, ExpiresAt: now.Add(time.Hour)},
			due: true,
		},
		{
			name: "a step-up a moment ago does not count as use",
			session: UserSession{Base: Base{CreatedAt: now.Add(-2 * time.Hour)}, RenewFor: month,
				AuthenticatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour)},
			due: true,
		},
		{
			name:    "one that does not renew",
			session: UserSession{LastUsedAt: ago(2 * time.Hour), ExpiresAt: now.Add(time.Hour)},
		},
		{
			name:    "ended",
			session: UserSession{RenewFor: month, LastUsedAt: ago(2 * time.Hour), ExpiresAt: now.Add(time.Hour), RevokedAt: ago(time.Minute)},
		},
		{
			name:    "expired",
			session: UserSession{RenewFor: month, LastUsedAt: ago(2 * time.Hour), ExpiresAt: now.Add(-time.Second)},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.session.DueForRenewal(now); got != test.due {
				t.Errorf("DueForRenewal() = %v, want %v", got, test.due)
			}
		})
	}
}

func TestAFlowSaysHowLongItsSessionsRenewFor(t *testing.T) {
	flow := DefaultLoginFlow()
	if got, want := flow.SessionRenewFor(), 180*24*60*60; got != want {
		t.Errorf("the default flow renews for %d seconds, want %d", got, want)
	}
	flow.SessionLifetimeHours = 24
	if got, want := flow.SessionRenewFor(), 24*60*60; got != want {
		t.Errorf("a flow of a day renews for %d seconds, want %d", got, want)
	}
}
