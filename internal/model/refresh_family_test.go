package model

import (
	"strconv"
	"testing"
	"time"
)

func TestARefreshFamilyRemembersTokensForTheGraceAlone(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	replaced := func(hash string, ago time.Duration) ReplacedToken {
		return ReplacedToken{Hash: hash, At: now.Add(-ago)}
	}

	family := RefreshToken{Replaced: []ReplacedToken{replaced("old", RefreshReuseGrace), replaced("recent", RefreshReuseGrace-time.Second)}}
	for hash, want := range map[string]bool{"old": false, "recent": true, "never": false, "": false} {
		if _, ok := family.ReplacedBy(hash, now); ok != want {
			t.Errorf("ReplacedBy(%q) = %v, want %v", hash, ok, want)
		}
	}

	kept := family.Remember(replaced("now", 0))
	if len(kept) != 2 || kept[0].Hash != "recent" || kept[1].Hash != "now" {
		t.Errorf("Remember kept %+v, want the one in its grace and the new one", kept)
	}

	for i := range MaxReplacedTokens + 3 {
		family.Replaced = family.Remember(replaced(strconv.Itoa(i), 0))
	}
	if len(family.Replaced) != MaxReplacedTokens || family.Replaced[0].Hash != "3" {
		t.Errorf("many uses at once left %+v, want the newest %d", family.Replaced, MaxReplacedTokens)
	}
}

func TestOnlyTheLiveTokenIsLive(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name  string
		token RefreshToken
		hash  string
		want  bool
	}{
		{"its hash", RefreshToken{TokenHash: "a"}, "a", true},
		{"another", RefreshToken{TokenHash: "a"}, "b", false},
		{"its hash, revoked", RefreshToken{TokenHash: "a", RevokedAt: &now}, "a", false},
		{"no hash", RefreshToken{TokenHash: "a"}, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.token.Live(tt.hash); got != tt.want {
				t.Errorf("Live(%q) = %v, want %v", tt.hash, got, tt.want)
			}
		})
	}
}

func TestARefreshFamilyIsSweptAfterItEndsAndSeldomMoves(t *testing.T) {
	start := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	moves := map[time.Time]bool{}
	for hour := range 4 * 7 * 24 {
		var family RefreshToken
		family.Ends(start.Add(time.Duration(hour) * time.Hour))
		if !family.SweepAfter.After(family.ExpiresAt) || family.SweepAfter.Sub(family.ExpiresAt) > refreshSweepStep {
			t.Fatalf("one ending %v is swept after %v, want within a step of it", family.ExpiresAt, family.SweepAfter)
		}
		moves[family.SweepAfter] = true
	}
	if len(moves) > 5 {
		t.Errorf("hourly uses for four weeks moved the sweep %d times, want once a week", len(moves))
	}
}
