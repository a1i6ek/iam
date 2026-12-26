package integration

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/http/session"
	"github.com/a1i6ek/iam/internal/model"
)

func (f *oauthFixture) sessionRow(id string) model.UserSession {
	f.s.t.Helper()
	var row model.UserSession
	if err := f.s.db.First(&row, "id = ?", id).Error; err != nil {
		f.s.t.Fatal(err)
	}
	return row
}

func (f *oauthFixture) setSessionTimes(id string, begun, used, ends time.Duration) {
	f.s.t.Helper()
	now := time.Now()
	err := f.s.db.Exec(`UPDATE user_sessions
		SET created_at = ?, authenticated_at = ?, last_used_at = ?, expires_at = ? WHERE id = ?`,
		now.Add(-begun), now.Add(-begun), now.Add(-used), now.Add(ends), id).Error
	if err != nil {
		f.s.t.Fatal(err)
	}
}

func (f *oauthFixture) authorizeWith(b *browser) (*url.URL, *http.Cookie) {
	f.s.t.Helper()
	_, challenge := pkce(f.s.t)
	res, err := b.http.Get(f.authorizeURL(challenge, nil))
	if err != nil {
		f.s.t.Fatal(err)
	}
	res.Body.Close()

	location, err := url.Parse(res.Header.Get("Location"))
	if err != nil {
		f.s.t.Fatal(err)
	}
	for _, cookie := range res.Cookies() {
		if strings.HasSuffix(cookie.Name, session.UserCookie) {
			return location, cookie
		}
	}
	return location, nil
}

func within(t time.Time, want time.Duration) bool {
	d := time.Until(t)
	return d > want-time.Minute && d < want+time.Minute
}

func TestLiveSessionsRenewWhileInUse(t *testing.T) {
	t.Parallel()

	sixMonths := time.Duration(model.DefaultSessionLifetimeHours) * time.Hour

	t.Run("signing an application in moves it on, and its cookie with it", func(t *testing.T) {
		t.Parallel()
		f := newOAuthFixture(t)
		laptop := f.s.browser()
		_, challenge := pkce(t)
		f.signIn(laptop, challenge)
		id := currentSession(t, laptop)

		f.setSessionTimes(id, 300*24*time.Hour, 2*time.Hour, time.Hour)

		back, cookie := f.authorizeWith(laptop)
		if !strings.HasPrefix(back.String(), shopRedirect+"?") || back.Query().Get("code") == "" {
			t.Fatalf("authorize with a session in use sent the browser to %s, want the application with a code", back)
		}
		row := f.sessionRow(id)
		if !within(row.ExpiresAt, sixMonths) || row.LastUsedAt == nil || time.Since(*row.LastUsedAt) > time.Minute {
			t.Errorf("after use the session ends %v (last used %v), want six months from now", row.ExpiresAt, row.LastUsedAt)
		}
		if cookie == nil || !cookie.HttpOnly || cookie.Value == "" ||
			time.Duration(cookie.MaxAge)*time.Second < sixMonths-time.Minute {
			t.Errorf("the renewed session's cookie = %+v, want an HttpOnly one kept six months", cookie)
		}
	})

	t.Run("used within the hour, it is not written again", func(t *testing.T) {
		t.Parallel()
		f := newOAuthFixture(t)
		laptop := f.s.browser()
		_, challenge := pkce(t)
		f.signIn(laptop, challenge)
		id := currentSession(t, laptop)
		before := f.sessionRow(id)

		if _, cookie := f.authorizeWith(laptop); cookie != nil {
			t.Errorf("a session renewed a moment ago was given a new cookie")
		}
		if after := f.sessionRow(id); !after.ExpiresAt.Equal(before.ExpiresAt) {
			t.Errorf("a session renewed a moment ago was moved from %v to %v", before.ExpiresAt, after.ExpiresAt)
		}
	})

	t.Run("unused for longer than the flow's lifetime, it signs in again", func(t *testing.T) {
		t.Parallel()
		f := newOAuthFixture(t)
		laptop := f.s.browser()
		_, challenge := pkce(t)
		f.signIn(laptop, challenge)
		id := currentSession(t, laptop)
		f.setSessionTimes(id, sixMonths+48*time.Hour, sixMonths+24*time.Hour, time.Hour)

		back, _ := f.authorizeWith(laptop)
		if !strings.HasPrefix(back.String(), testSignInURL+"/login?") {
			t.Errorf("authorize with a session unused past its lifetime sent the browser to %s, want the sign-in page", back)
		}
	})

	t.Run("an ended session is never brought back", func(t *testing.T) {
		t.Parallel()
		f := newOAuthFixture(t)
		laptop := f.s.browser()
		_, challenge := pkce(t)
		f.signIn(laptop, challenge)
		id := currentSession(t, laptop)
		f.setSessionTimes(id, 24*time.Hour, 2*time.Hour, time.Hour)
		if err := f.s.db.Exec("UPDATE user_sessions SET revoked_at = now() WHERE id = ?", id).Error; err != nil {
			t.Fatal(err)
		}

		back, _ := f.authorizeWith(laptop)
		if !strings.HasPrefix(back.String(), testSignInURL+"/login?") {
			t.Errorf("authorize with an ended session sent the browser to %s, want the sign-in page", back)
		}
		if row := f.sessionRow(id); within(row.ExpiresAt, sixMonths) {
			t.Error("an ended session was renewed")
		}
	})

	t.Run("a session from before sessions renewed keeps the end it was given", func(t *testing.T) {
		t.Parallel()
		f := newOAuthFixture(t)
		laptop := f.s.browser()
		_, challenge := pkce(t)
		f.signIn(laptop, challenge)
		id := currentSession(t, laptop)
		if err := f.s.db.Exec("UPDATE user_sessions SET renew_for = 0, last_used_at = NULL WHERE id = ?", id).Error; err != nil {
			t.Fatal(err)
		}

		f.setSessionTimes(id, 24*time.Hour, 2*time.Hour, time.Hour)
		f.authorizeWith(laptop)
		if row := f.sessionRow(id); !within(row.ExpiresAt, time.Hour) {
			t.Errorf("an old session that does not renew was moved to %v", row.ExpiresAt)
		}

		f.setSessionTimes(id, 181*24*time.Hour, time.Minute, time.Hour)
		if back, _ := f.authorizeWith(laptop); !strings.HasPrefix(back.String(), testSignInURL+"/login?") {
			t.Errorf("an old session past its lifetime sent the browser to %s, want the sign-in page", back)
		}
	})

	t.Run("an application refreshing renews the session it began in", func(t *testing.T) {
		t.Parallel()
		f := newOAuthFixture(t)
		phone := f.s.browser()
		verifier, challenge := pkce(t)
		refresh := f.exchange(f.signIn(phone, challenge).Query().Get("code"), verifier).str("refresh_token")
		id := currentSession(t, phone)
		f.setSessionTimes(id, 300*24*time.Hour, 2*time.Hour, time.Hour)

		if answer := f.refresh(refresh); answer.status != http.StatusOK {
			t.Fatalf("refreshing = %d %v", answer.status, answer.body)
		}
		if row := f.sessionRow(id); !within(row.ExpiresAt, sixMonths) {
			t.Errorf("after a refresh the session ends %v, want six months from now", row.ExpiresAt)
		}
	})

	t.Run("the account app in use renews it", func(t *testing.T) {
		t.Parallel()
		f := newOAuthFixture(t)
		laptop := f.s.browser()
		_, challenge := pkce(t)
		f.signIn(laptop, challenge)
		if status := laptop.account(http.MethodGet, "/me", nil, nil); status != http.StatusOK {
			t.Fatalf("/me = %d", status)
		}
		id := currentSession(t, laptop)
		f.setSessionTimes(id, 300*24*time.Hour, 2*time.Hour, time.Hour)

		if status := laptop.account(http.MethodGet, "/me", nil, nil); status != http.StatusOK {
			t.Fatalf("/me = %d", status)
		}
		if row := f.sessionRow(id); !within(row.ExpiresAt, sixMonths) {
			t.Errorf("after the account app's call the session ends %v, want six months from now", row.ExpiresAt)
		}
	})
}

func TestLiveSigningOutOfAllOtherDevices(t *testing.T) {
	t.Parallel()
	f := newOAuthFixture(t)

	laptop := f.s.browser()
	_, challenge := pkce(t)
	f.signIn(laptop, challenge)

	type device struct {
		browser         *browser
		access, refresh string
	}
	var others []device
	for range 2 {
		b := f.s.browser()
		verifier, challenge := pkce(t)
		tokens := f.exchange(f.signIn(b, challenge).Query().Get("code"), verifier)
		if tokens.str("refresh_token") == "" {
			t.Fatalf("exchange = %d %v", tokens.status, tokens.body)
		}
		others = append(others, device{b, tokens.str("access_token"), tokens.str("refresh_token")})
	}
	if n := len(sessionsOf(t, laptop)); n != 3 {
		t.Fatalf("the user has %d sessions, want 3", n)
	}

	apiID, scopes := f.systemAPI(model.SystemMyAPI)
	f.allow(f.appID, apiID, scopes, model.ScopeMyRead, model.ScopeMyWrite)
	verifier, otherChallenge := pkce(t)
	back := f.signInWith(f.s.browser(), otherChallenge, url.Values{"resource": {brand.MyAPIIdentifier}, "scope": {"openid " + model.ScopeMyWrite}})
	other := f.exchange(back.Query().Get("code"), verifier).str("access_token")
	if status, body := f.bearer(http.MethodDelete, f.s.my+"/api/v1/my/sessions", other, nil); status != http.StatusForbidden || body["code"] != "browser_session_required" {
		t.Fatalf("signing out everywhere with another application's token = %d %v, want 403 browser_session_required", status, body)
	}
	if n := len(sessionsOf(t, laptop)); n != 4 {
		t.Fatalf("a refused request ended sessions: %d left, want 4", n)
	}

	if status := laptop.account(http.MethodDelete, "/sessions", nil, nil); status != http.StatusNoContent {
		t.Fatalf("signing out of the other devices = %d", status)
	}

	listed := sessionsOf(t, laptop)
	if len(listed) != 1 || !listed[0].Current {
		t.Errorf("after signing out elsewhere the sessions are %+v, want only this one", listed)
	}
	if status := laptop.account(http.MethodGet, "/me", nil, nil); status != http.StatusOK {
		t.Errorf("this device after signing out elsewhere: /me = %d, want 200", status)
	}

	for i, d := range others {
		if status := d.browser.account(http.MethodGet, "/me", nil, nil); status != http.StatusUnauthorized {
			t.Errorf("device %d: /me = %d, want 401", i, status)
		}
		if f.active(d.access) {
			t.Errorf("device %d: its access token is still active", i)
		}
		if answer := f.refresh(d.refresh); answer.status != http.StatusBadRequest || answer.str("error") != "invalid_grant" {
			t.Errorf("device %d: refresh = %d %v, want invalid_grant", i, answer.status, answer.body)
		}
	}
}
