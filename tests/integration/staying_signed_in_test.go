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

// sessionRow is the user's one session in a browser, read from the database.
func (f *oauthFixture) sessionRow(id string) model.UserSession {
	f.s.t.Helper()
	var row model.UserSession
	if err := f.s.db.First(&row, "id = ?", id).Error; err != nil {
		f.s.t.Fatal(err)
	}
	return row
}

// setSessionTimes makes a session look as if it began begun ago, was last used
// used ago, and ends in ends: the clock moved on without waiting for it.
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

// authorizeWith sends the browser to the authorization endpoint once,
// returning where it is sent and the session cookie it is given, if any.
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

// A session under a flow that renews ends only once unused for the flow's
// lifetime (six months, a fresh installation's): each use moves it on, and
// its cookie with it, however long ago it began. ADR 0036.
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

		// Signed in three hundred days ago, past any fixed lifetime the flow
		// allows, and used two hours ago.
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

	t.Run("a flow that does not renew keeps the end it gave", func(t *testing.T) {
		t.Parallel()
		f := newOAuthFixture(t)
		var flows struct {
			Flows []struct {
				ID        string `json:"id"`
				IsDefault bool   `json:"is_default"`
			} `json:"flows"`
		}
		f.super.must(http.StatusOK, http.MethodGet, "/login-flows", nil, &flows)
		for _, flow := range flows.Flows {
			if flow.IsDefault {
				f.super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+flow.ID, map[string]any{
					"renew_sessions": false, "session_lifetime_hours": 24 * 14,
				}, nil)
			}
		}

		laptop := f.s.browser()
		_, challenge := pkce(t)
		f.signIn(laptop, challenge)
		id := currentSession(t, laptop)
		if row := f.sessionRow(id); row.RenewFor != 0 || !within(row.ExpiresAt, 14*24*time.Hour) {
			t.Fatalf("a session of a flow that does not renew: renews for %d, ends %v; want 0 and two weeks", row.RenewFor, row.ExpiresAt)
		}

		f.setSessionTimes(id, 24*time.Hour, 2*time.Hour, time.Hour)
		f.authorizeWith(laptop)
		if row := f.sessionRow(id); !within(row.ExpiresAt, time.Hour) {
			t.Errorf("a session that does not renew was moved to %v", row.ExpiresAt)
		}

		// Its lifetime runs from its sign-in, however recently it was used.
		f.setSessionTimes(id, 15*24*time.Hour, time.Minute, time.Hour)
		if back, _ := f.authorizeWith(laptop); !strings.HasPrefix(back.String(), testSignInURL+"/login?") {
			t.Errorf("a fixed session past its lifetime sent the browser to %s, want the sign-in page", back)
		}
	})

	t.Run("an application refreshing renews the session it began in", func(t *testing.T) {
		t.Parallel()
		f := newOAuthFixture(t)
		f.s.changeApplication(f.clientID, func(app *model.Application) { app.KeepSignedIn = true })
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

// "Sign out of all other devices" ends every other browser at once, with
// the access and refresh tokens issued in each, and keeps this one. Only the
// person in their own browser may: another application's token is refused.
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

	// Another application allowed my.write is the person through that
	// application only: it may not sign them out everywhere.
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
