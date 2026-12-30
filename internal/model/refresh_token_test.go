package model

import (
	"testing"
	"time"
)

func TestARefreshTokenIsUsableUntilItEnds(t *testing.T) {
	now := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	soon := now.Add(time.Hour)

	tests := []struct {
		name   string
		token  RefreshToken
		at     time.Time
		usable bool
	}{
		{"before it ends", RefreshToken{ExpiresAt: soon}, now, true},
		{"the moment it ends", RefreshToken{ExpiresAt: soon}, soon, false},
		{"revoked before it ends", RefreshToken{ExpiresAt: soon, RevokedAt: &now}, now, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.token.Usable(tt.at); got != tt.usable {
				t.Errorf("Usable = %v, want %v", got, tt.usable)
			}
		})
	}
}
