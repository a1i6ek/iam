package integration

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/model"
)

// An application that keeps people signed in gives a refresh token at every
// sign-in, offline_access asked or not, and its family has no absolute end:
// each use moves it on by the idle lifetime. Unused for that long, or once
// revoked, it ends like any other.
func TestLiveKeepingPeopleSignedIn(t *testing.T) {
	t.Parallel()

	withoutOffline := url.Values{"scope": {"openid profile email"}}

	t.Run("off, a sign-in without offline_access has no refresh token", func(t *testing.T) {
		t.Parallel()
		f := newOAuthFixture(t)

		verifier, challenge := pkce(t)
		tokens := f.exchange(f.signInWith(f.s.browser(), challenge, withoutOffline).Query().Get("code"), verifier)
		if got := tokens.str("refresh_token"); got != "" {
			t.Errorf("a refresh token was given without offline_access or keep_signed_in")
		}
	})

	t.Run("on, every sign-in has one, and each use moves its end on", func(t *testing.T) {
		t.Parallel()
		f := newOAuthFixture(t)
		f.s.changeApplication(f.clientID, func(app *model.Application) {
			app.KeepSignedIn = true
			app.RefreshTokenLifetime = 3600 // unused when keeping people signed in
			app.RefreshTokenIdleLifetime = 30 * 24 * 3600
		})

		verifier, challenge := pkce(t)
		first := f.exchange(f.signInWith(f.s.browser(), challenge, withoutOffline).Query().Get("code"), verifier).str("refresh_token")
		if first == "" {
			t.Fatal("keeping people signed in gave no refresh token")
		}

		row := func(token string) model.RefreshToken {
			var r model.RefreshToken
			if err := f.s.db.Where("token_hash = ?", model.HashSecret(token)).First(&r).Error; err != nil {
				t.Fatal(err)
			}
			return r
		}
		near := func(at time.Time, want time.Duration) bool {
			d := time.Until(at)
			return d > want-time.Minute && d < want+time.Minute
		}

		month := 30 * 24 * time.Hour
		start := row(first)
		if !near(start.ExpiresAt, month) || start.IdleExpiresAt == nil || !start.IdleExpiresAt.Equal(start.ExpiresAt) {
			t.Fatalf("the first token ends %v (idle %v), want a month from now, not the hour of refresh_token_lifetime", start.ExpiresAt, start.IdleExpiresAt)
		}

		// A family begun a month ago, still in use: its next token lasts a
		// month from now, where a fixed lifetime would have ended it.
		if err := f.s.db.Exec("UPDATE refresh_tokens SET expires_at = now() + interval '1 minute', idle_expires_at = now() + interval '1 minute' WHERE token_hash = ?",
			model.HashSecret(first)).Error; err != nil {
			t.Fatal(err)
		}
		second := f.refresh(first)
		if second.status != http.StatusOK {
			t.Fatalf("refreshing = %d %v", second.status, second.body)
		}
		if next := row(second.str("refresh_token")); !near(next.ExpiresAt, month) || next.FamilyID != start.FamilyID {
			t.Errorf("after a use the family ends %v, want a month from now in the same family", next.ExpiresAt)
		}

		// Unused for the idle lifetime, it ends.
		if err := f.s.db.Exec("UPDATE refresh_tokens SET expires_at = now() - interval '1 second', idle_expires_at = now() - interval '1 second' WHERE token_hash = ?",
			model.HashSecret(second.str("refresh_token"))).Error; err != nil {
			t.Fatal(err)
		}
		if late := f.refresh(second.str("refresh_token")); late.status != http.StatusBadRequest || late.str("error") != "invalid_grant" {
			t.Errorf("a token unused past its idle lifetime = %d %v, want invalid_grant", late.status, late.body)
		}
	})

	t.Run("on, a replayed token still ends the family", func(t *testing.T) {
		t.Parallel()
		f := newOAuthFixture(t)
		f.s.changeApplication(f.clientID, func(app *model.Application) { app.KeepSignedIn = true })

		verifier, challenge := pkce(t)
		first := f.exchange(f.signInWith(f.s.browser(), challenge, withoutOffline).Query().Get("code"), verifier).str("refresh_token")
		second := f.refresh(first).str("refresh_token")
		if err := f.s.db.Exec("UPDATE refresh_tokens SET revoked_at = now() - interval '1 minute' WHERE token_hash = ?",
			model.HashSecret(first)).Error; err != nil {
			t.Fatal(err)
		}
		if replay := f.refresh(first); replay.status != http.StatusBadRequest {
			t.Fatalf("a replay past the grace = %d %v", replay.status, replay.body)
		}
		if after := f.refresh(second); after.status != http.StatusBadRequest || after.str("error") != "invalid_grant" {
			t.Errorf("the family after a replay = %d %v, want invalid_grant", after.status, after.body)
		}
	})
}
