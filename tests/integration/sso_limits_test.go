package integration

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/crypto/totp"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

// ssoFixture is the shop, with a company's provider that has signed Grace in.
type ssoFixture struct {
	*oauthFixture
	idp        *fakeOIDC
	connection string
}

func newSSOFixture(t *testing.T, extra map[string]any) *ssoFixture {
	t.Helper()

	f := &ssoFixture{oauthFixture: newOAuthFixture(t), idp: newFakeOIDC(t)}
	f.connection = oidcConnection(t, f.super, f.idp, extra)
	f.idp.signs(map[string]any{"sub": "okta|grace", "email": "grace@acme.test", "email_verified": true})

	return f
}

func (f *ssoFixture) change(t *testing.T, change map[string]any) {
	t.Helper()
	f.super.must(http.StatusOK, http.MethodPatch, "/sso-connections/"+f.connection, change, nil)
}

// toShop signs Grace in to the shop through her company, and says where her
// browser ended.
func (f *ssoFixture) toShop(t *testing.T, b *browser) (landed *url.URL, verifier string) {
	t.Helper()

	verifier, challenge := pkce(t)
	at := b.visit(f.authorizeURL(challenge, nil))
	return f.idp.ssoInto(b, "acme", page(t, at, "/login")), verifier
}

func (f *ssoFixture) tokens(t *testing.T, b *browser) tokenResult {
	t.Helper()

	landed, verifier := f.toShop(t, b)
	tokens := f.exchange(codeBack(t, landed, shopRedirect), verifier)
	if tokens.status != http.StatusOK || tokens.str("refresh_token") == "" {
		t.Fatalf("the shop's tokens = %d %v", tokens.status, tokens.body)
	}
	return tokens
}

func (f *ssoFixture) signedInAs(b *browser) bool {
	return b.account(http.MethodGet, "/me", nil, nil) == http.StatusOK
}

func TestLiveAConnectionSignsInOnlyToTheApplicationsItReaches(t *testing.T) {
	t.Parallel()

	f := newSSOFixture(t, nil)
	_, _, other := f.register(map[string]any{
		"name": "Payroll", "profile": "web", "grant_types": []string{"authorization_code"},
		"redirect_uris": []string{"https://payroll.example.com/callback"}, "scopes": []string{"openid"},
	})

	b := f.s.browser()
	tokens := f.tokens(t, b)

	f.change(t, map[string]any{"limit_applications": true, "applications": []string{other}})

	t.Run("a new sign-in is refused", func(t *testing.T) {
		landed, _ := f.toShop(t, f.s.browser())
		if landed.Query().Get("error") != "access_denied" || landed.Query().Get("code") != "" {
			t.Errorf("the shop was answered %s, want access_denied and no code", landed)
		}
	})
	t.Run("so is the session made before", func(t *testing.T) {
		_, challenge := pkce(t)
		landed := b.visit(f.authorizeURL(challenge, nil))
		if landed.Query().Get("error") != "access_denied" || landed.Query().Get("code") != "" {
			t.Errorf("the shop was answered %s, want access_denied and no code", landed)
		}
	})
	t.Run("and the tokens it was given are not renewed", func(t *testing.T) {
		if again := f.refresh(tokens.str("refresh_token")); !invalidGrant(again) {
			t.Errorf("a refresh = %d %v, want invalid_grant", again.status, again.body)
		}
	})
	t.Run("a device is not allowed either", func(t *testing.T) {
		tvID, _, _ := f.register(map[string]any{
			"name": "TV", "profile": "desktop", "scopes": []string{"openid"},
			"grant_types": []string{"urn:ietf:params:oauth:grant-type:device_code"},
		})
		started := f.token("/oauth2/device_authorization", tvID, "", url.Values{"scope": {"openid"}})
		var refused problemBody
		status := b.account(http.MethodPost, "/device", map[string]any{"user_code": started.str("user_code"), "yes": true}, &refused)
		if status != http.StatusForbidden {
			t.Errorf("allowing a device = %d %+v, want 403", status, refused)
		}
		polled := f.token("/oauth2/token", tvID, "", url.Values{
			"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}, "device_code": {started.str("device_code")},
		})
		if polled.str("error") != "access_denied" || polled.str("access_token") != "" {
			t.Errorf("the device was told %v, want access_denied", polled.body)
		}
	})
	t.Run("the person's own account stays theirs", func(t *testing.T) {
		if !f.signedInAs(b) {
			t.Error("the account pages are out of reach")
		}
	})
	t.Run("another way in is not the connection's to limit", func(t *testing.T) {
		if tokens := f.signedIn(); tokens.status != http.StatusOK {
			t.Errorf("Ada's password sign-in to the shop = %d %v", tokens.status, tokens.body)
		}
	})
	t.Run("an application named again is reached again", func(t *testing.T) {
		f.change(t, map[string]any{"applications": []string{other, f.appID}})
		f.tokens(t, f.s.browser())
	})
}

func TestLiveAConnectionsSessionsEndWhenItSays(t *testing.T) {
	t.Parallel()

	f := newSSOFixture(t, map[string]any{"session_lifetime_hours": 12})
	b := f.s.browser()
	tokens := f.tokens(t, b)

	id := currentSession(t, b)
	row := f.sessionRow(id)
	if row.EndsAt == nil || !within(*row.EndsAt, 12*time.Hour) || !within(row.ExpiresAt, 12*time.Hour) {
		t.Fatalf("the session ends %v (at the latest %v), want in twelve hours", row.ExpiresAt, row.EndsAt)
	}

	// Eleven hours on and in use, it renews, and still ends at the twelfth.
	ago := func(d time.Duration) {
		t.Helper()
		for _, table := range []string{"user_sessions", "refresh_tokens"} {
			if err := f.s.db.Exec("UPDATE "+table+" SET ends_at = ?, expires_at = ? WHERE sso_connection_id = ?",
				time.Now().Add(12*time.Hour-d), time.Now().Add(12*time.Hour-d), f.connection).Error; err != nil {
				t.Fatal(err)
			}
		}
		if err := f.s.db.Exec("UPDATE user_sessions SET created_at = ?, last_used_at = NULL WHERE id = ?", time.Now().Add(-d), id).Error; err != nil {
			t.Fatal(err)
		}
	}
	ago(11 * time.Hour)

	next := f.refresh(tokens.str("refresh_token"))
	if next.status != http.StatusOK {
		t.Fatalf("a refresh within the twelve hours = %d %v", next.status, next.body)
	}
	if row := f.sessionRow(id); row.LastUsedAt == nil || !within(row.ExpiresAt, time.Hour) {
		t.Errorf("used at the eleventh hour, the session ends %v, want at the twelfth", row.ExpiresAt)
	}
	var family model.RefreshToken
	if err := f.s.db.First(&family, "sso_connection_id = ?", f.connection).Error; err != nil {
		t.Fatal(err)
	}
	if !within(family.ExpiresAt, time.Hour) {
		t.Errorf("used at the eleventh hour, the refresh family ends %v, want at the twelfth", family.ExpiresAt)
	}

	// The end holds by itself, whatever the row's own expiry says.
	ended := "UPDATE refresh_tokens SET ends_at = now() - interval '1 minute' WHERE sso_connection_id = ?"
	if err := f.s.db.Exec(ended, f.connection).Error; err != nil {
		t.Fatal(err)
	}
	if late := f.refresh(next.str("refresh_token")); !invalidGrant(late) {
		t.Errorf("a refresh past the sign-in's end = %d %v, want invalid_grant", late.status, late.body)
	}

	ago(12*time.Hour + time.Minute)
	if f.signedInAs(b) {
		t.Error("the session outlived its twelve hours")
	}
	if late := f.refresh(next.str("refresh_token")); !invalidGrant(late) {
		t.Errorf("a refresh after the twelve hours = %d %v, want invalid_grant", late.status, late.body)
	}

	// The session swept away takes nothing off the family: it keeps its own end.
	if err := f.s.db.Exec("DELETE FROM user_sessions WHERE id = ?", id).Error; err != nil {
		t.Fatal(err)
	}
	if late := f.refresh(next.str("refresh_token")); !invalidGrant(late) {
		t.Errorf("a refresh once the session was swept = %d %v, want invalid_grant", late.status, late.body)
	}
}

func TestLiveEndingAConnectionsSessions(t *testing.T) {
	t.Parallel()

	type state struct{ grace, password, elsewhere bool }

	for _, tt := range []struct {
		name string
		do   func(t *testing.T, f *ssoFixture)
		want state
	}{
		{"turned off, and asked to", func(t *testing.T, f *ssoFixture) {
			f.change(t, map[string]any{"is_enabled": false, "end_sessions": true})
		}, state{grace: false, password: true, elsewhere: true}},
		{"turned off alone, everyone stays", func(t *testing.T, f *ssoFixture) {
			f.change(t, map[string]any{"is_enabled": false})
		}, state{grace: true, password: true, elsewhere: true}},
		{"required, and asked to: whoever at the domain came in another way too", func(t *testing.T, f *ssoFixture) {
			f.change(t, map[string]any{"enforce_domains": true, "end_sessions": true})
		}, state{grace: false, password: false, elsewhere: true}},
		{"removed", func(t *testing.T, f *ssoFixture) {
			f.super.must(http.StatusNoContent, http.MethodDelete, "/sso-connections/"+f.connection, nil, nil)
		}, state{grace: false, password: true, elsewhere: true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newSSOFixture(t, nil)
			f.makeUser("lin@acme.test", adaPassword, true)

			grace := f.s.browser()
			tokens := f.tokens(t, grace)
			password, elsewhere := f.s.browser(), f.s.browser()
			for email, b := range map[string]*browser{"lin@acme.test": password, adaEmail: elsewhere} {
				if status := b.signInAs(email, adaPassword, "", nil); status != http.StatusOK {
					t.Fatalf("signing %s in = %d", email, status)
				}
			}

			tt.do(t, f)

			if got := (state{f.signedInAs(grace), f.signedInAs(password), f.signedInAs(elsewhere)}); got != tt.want {
				t.Errorf("still signed in: %+v, want %+v", got, tt.want)
			}
			if live := f.active(tokens.str("access_token")); live != tt.want.grace {
				t.Errorf("Grace's access token is live: %v, want %v", live, tt.want.grace)
			}
			if again := f.refresh(tokens.str("refresh_token")); (again.status == http.StatusOK) != tt.want.grace {
				t.Errorf("Grace's refresh = %d %v, want it to work: %v", again.status, again.body, tt.want.grace)
			}
		})
	}
}

// A sign-in that was checked just before its connection was turned off makes no
// session after.
func TestLiveNoSessionIsMadeThroughAConnectionTurnedOff(t *testing.T) {
	t.Parallel()

	f := newSSOFixture(t, nil)
	f.tokens(t, f.s.browser())
	f.change(t, map[string]any{"is_enabled": false, "end_sessions": true})

	var identity model.SSOIdentity
	if err := f.s.db.First(&identity, "connection_id = ?", f.connection).Error; err != nil {
		t.Fatal(err)
	}
	_, hash, err := model.NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	err = f.s.store.CreateUserSession(t.Context(), &model.UserSession{
		TokenHash: hash, UserID: identity.UserID, AuthenticatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour),
		SSOConnectionID: &identity.ConnectionID,
	})
	if err == nil || !strings.Contains(err.Error(), store.ErrNotFound.Error()) {
		t.Errorf("a session through a connection that is off = %v, want refused", err)
	}
}

// What a connection holds a sign-in to holds after a wait for a second factor
// as well, and the connection is asked again once the factor is answered.
func TestLiveAConnectionIsAskedAgainAfterTheSecondFactor(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		between func(t *testing.T, f *ssoFixture)
		want    int
	}{
		{"nothing changed", func(*testing.T, *ssoFixture) {}, http.StatusOK},
		{"the connection was turned off", func(t *testing.T, f *ssoFixture) {
			f.change(t, map[string]any{"is_enabled": false})
		}, http.StatusGone},
		{"the domain was taken away", func(t *testing.T, f *ssoFixture) {
			f.change(t, map[string]any{"domains": []string{"other.test"}})
		}, http.StatusGone},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newSSOFixture(t, map[string]any{"session_lifetime_hours": 12})
			f.withSteps("identifier", "password", "totp")
			vault := f.requiringApp(t)

			b := f.s.browser()
			_, challenge := pkce(t)
			if at := f.idp.ssoInto(b, "acme", page(t, b.visit(vault.authorizeURL(challenge, nil)), "/login")); !fellBack(at) {
				t.Fatalf("the sign-in went to %s, want the second-factor page", at)
			}
			secret := startAuthenticator(t, b)
			tt.between(t, f)

			var done enrolled
			status := b.account(http.MethodPost, "/login/second-factor/authenticator/confirm",
				map[string]any{"code": codeAt(t, secret, totp.Step(time.Now()))}, &done)
			if status != tt.want {
				t.Fatalf("answering the factor = %d %s, want %d", status, done.Code, tt.want)
			}
			if tt.want != http.StatusOK {
				if f.signedInAs(b) {
					t.Error("the browser was signed in all the same")
				}
				return
			}
			row := f.sessionRow(currentSession(t, b))
			if row.SSOConnectionID == nil || row.SSOConnectionID.String() != f.connection || row.EndsAt == nil || !within(*row.EndsAt, 12*time.Hour) {
				t.Errorf("the session = connection %v, ends %v; want the connection's, for twelve hours", row.SSOConnectionID, row.EndsAt)
			}
		})
	}
}

func TestLiveAnUnprovedDomainIsNobodys(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	super := s.superAdmin()
	idp := newFakeOIDC(t)
	id := unprovedConnection(t, super, oidcBody(idp, map[string]any{"show_on_login": true}))
	super.must(http.StatusCreated, http.MethodPost, "/users", map[string]any{
		"email": "ada@acme.test", "password": adaPassword, "confirm_password": adaPassword, "is_email_verified": true,
	}, nil)

	type page struct {
		Connections []struct{ Slug string } `json:"connections"`
		Available   bool                    `json:"available"`
	}
	look := func() (out page, discovered int) {
		s.browser().account(http.MethodGet, "/sso", nil, &out)
		return out, s.browser().account(http.MethodPost, "/sso/discover", map[string]string{"email": "ada@acme.test"}, nil)
	}

	if got, discovered := look(); len(got.Connections) != 0 || got.Available || discovered != http.StatusNotFound {
		t.Errorf("the sign-in page offers %+v (discovery %d) for a connection that proved nothing", got, discovered)
	}
	var refused problemBody
	if status := super.do(http.MethodPatch, "/sso-connections/"+id, map[string]any{"enforce_domains": true}, &refused); status != http.StatusConflict || refused.Code != "sso_enforce_unproved" {
		t.Errorf("requiring SSO at an unproved domain = %d %+v, want 409 sso_enforce_unproved", status, refused)
	}

	// Even written there by hand, it is required of nobody: whoever lists a
	// company's domain must not be able to lock it out.
	if err := s.db.Exec("UPDATE sso_connections SET enforce_domains = true WHERE id = ?", id).Error; err != nil {
		t.Fatal(err)
	}
	if status := s.browser().signInAs("ada@acme.test", adaPassword, "", nil); status != http.StatusOK {
		t.Errorf("Ada's password at a domain claimed and not proved = %d, want signed in", status)
	}

	s.provedDomain(t, id, "acme.test")
	if got, discovered := look(); len(got.Connections) != 1 || !got.Available || discovered != http.StatusOK {
		t.Errorf("the sign-in page offers %+v (discovery %d) once the domain is proved, want the connection", got, discovered)
	}
	if status := s.browser().signInAs("ada@acme.test", adaPassword, "", nil); status != http.StatusForbidden {
		t.Errorf("Ada's password at a proved domain that requires SSO = %d, want 403", status)
	}
}

func TestLiveWhatAConnectionMayBeSavedWith(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	super := s.superAdmin()
	idp := newFakeOIDC(t)
	id := oidcConnection(t, super, idp, nil)
	none := "01890000-0000-7000-8000-000000000000"

	for _, tt := range []struct {
		name   string
		change map[string]any
		status int
		code   string
	}{
		{"no domain", map[string]any{"domains": []string{}}, http.StatusBadRequest, "sso_domains_required"},
		{"held to applications, none named", map[string]any{"limit_applications": true}, http.StatusBadRequest, "sso_applications_required"},
		{"an application that is not there", map[string]any{"limit_applications": true, "applications": []string{none}}, http.StatusBadRequest, "sso_application_unknown"},
		{"a role that is not there", map[string]any{"role_mappings": []map[string]string{{"group": "a", "role_id": none}}}, http.StatusBadRequest, "sso_role_unknown"},
		{"required at a new domain alone", map[string]any{"domains": []string{"new.test"}, "enforce_domains": true}, http.StatusConflict, "sso_enforce_unproved"},
		{"a lifetime below none", map[string]any{"session_lifetime_hours": -1}, http.StatusBadRequest, ""},
		{"a lifetime past a year", map[string]any{"session_lifetime_hours": 9000}, http.StatusBadRequest, ""},
	} {
		var refused problemBody
		status := super.do(http.MethodPatch, "/sso-connections/"+id, tt.change, &refused)
		if status != tt.status || tt.code != "" && refused.Code != tt.code {
			t.Errorf("%s = %d %+v, want %d %s", tt.name, status, refused, tt.status, tt.code)
		}
	}

	var refused problemBody
	if status := super.do(http.MethodPost, "/sso-connections", oidcBody(idp, map[string]any{"name": "Two", "domains": []string{"two.test"}, "enforce_domains": true}), &refused); status != http.StatusConflict || refused.Code != "sso_enforce_unproved" {
		t.Errorf("a new connection required at once = %d %+v, want 409 sso_enforce_unproved", status, refused)
	}

	// Two connections saved at once cannot both list a domain: the database
	// refuses the second even when neither saw the other.
	second := unprovedConnection(t, super, oidcBody(idp, map[string]any{"name": "Three", "domains": []string{"three.test"}}))
	err := s.db.Exec("UPDATE sso_domain_verifications SET domain = 'acme.test' WHERE connection_id = ?", second).Error
	if err == nil {
		t.Error("two connections hold acme.test")
	}
}

// Mapping a group to a role gives it to whoever the provider says, so it asks
// for the right to give that role, and a role kept from single sign-on is
// given by none.
func TestLiveRolesAConnectionMayNotGive(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	super := s.superAdmin()
	idp := newFakeOIDC(t)
	id := oidcConnection(t, super, idp, nil)

	staff := super.role("staff", "")
	owner := super.role("owner", "")
	lead := super.role("lead", "", owner)
	exclude := func(role, name string, inherits []string, excluded bool) {
		super.must(http.StatusOK, http.MethodPatch, "/user-roles/"+role, map[string]any{
			"name": name, "inherits": inherits, "sso_excluded": excluded,
		}, nil)
	}
	mapped := func(roles ...string) map[string]any {
		var out []map[string]string
		for _, role := range roles {
			out = append(out, map[string]string{"group": "everyone", "role_id": role})
		}
		return map[string]any{"role_mappings": out, "sync_roles": true}
	}

	t.Run("an administrator without the right to give roles maps none", func(t *testing.T) {
		var made struct {
			Role idOnly `json:"role"`
		}
		super.must(http.StatusCreated, http.MethodPost, "/admin-roles", map[string]any{
			"name": "sso_keeper", "permissions": []string{"sso.read", "sso.write"},
		}, &made)
		super.must(http.StatusCreated, http.MethodPost, "/admins", map[string]any{
			"email": "keeper@example.com", "first_name": "Keeper", "status": "active",
			"password": "keeper-password-1", "confirm_password": "keeper-password-1",
			"assignments": []map[string]any{{"role_id": made.Role.ID}},
		}, nil)
		keeper := s.client()
		if status := keeper.login("keeper@example.com", "keeper-password-1"); status != http.StatusOK {
			t.Fatalf("the keeper's sign-in = %d", status)
		}

		var refused problemBody
		if status := keeper.do(http.MethodPatch, "/sso-connections/"+id, mapped(owner), &refused); status != http.StatusForbidden || refused.Code != "sso_role_forbidden" {
			t.Errorf("mapping a role they may not give = %d %+v, want 403 sso_role_forbidden", status, refused)
		}
		super.must(http.StatusOK, http.MethodPatch, "/sso-connections/"+id, mapped(staff), nil)
		body := mapped(staff)
		body["name"] = "Acme Inc"
		keeper.must(http.StatusOK, http.MethodPatch, "/sso-connections/"+id, body, nil)
	})

	exclude(owner, "owner", nil, true)
	for _, role := range []string{owner, lead} {
		var refused problemBody
		if status := super.do(http.MethodPatch, "/sso-connections/"+id, mapped(role), &refused); status != http.StatusBadRequest || refused.Code != "sso_role_excluded" {
			t.Errorf("mapping a role kept from SSO, or one including it = %d %+v, want 400 sso_role_excluded", status, refused)
		}
	}

	exclude(owner, "owner", nil, false)
	super.must(http.StatusOK, http.MethodPatch, "/sso-connections/"+id, mapped(staff, owner, lead), nil)
	exclude(owner, "owner", nil, true)

	idp.signs(map[string]any{"sub": "okta|grace", "email": "grace@acme.test", "email_verified": true, "groups": []string{"everyone"}})
	b := s.browser()
	if reason, failed := idp.signInOIDC(b, "acme").failed(); failed {
		t.Fatalf("signing in = %s", reason)
	}
	_, _, grace := b.me()
	if got := super.roleNames(grace); !slices.Equal(got, []string{"staff"}) {
		t.Errorf("the provider gave %v, want staff alone: owner is kept from it, and lead includes owner", got)
	}

	// Given by hand, it is not the provider's to take away.
	super.must(http.StatusOK, http.MethodPost, "/users/"+grace+"/role-mappings", map[string]any{"roles": []string{owner}}, nil)
	idp.signs(map[string]any{"sub": "okta|grace", "email": "grace@acme.test", "email_verified": true, "groups": []string{}})
	if reason, failed := idp.signInOIDC(s.browser(), "acme").failed(); failed {
		t.Fatalf("signing in again = %s", reason)
	}
	if got := super.roleNames(grace); !slices.Equal(got, []string{"owner"}) {
		t.Errorf("after leaving the group Grace holds %v, want owner alone", got)
	}
}
