package integration

import (
	"maps"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/crypto/totp"
	"github.com/a1i6ek/iam/internal/store"
)

func oidcBody(idp *fakeOIDC, extra map[string]any) map[string]any {
	body := map[string]any{
		"protocol": "oidc", "name": "Acme", "issuer": idp.server.URL,
		"client_id": fakeClientID, "client_secret": fakeClientSecret, "is_enabled": true,
		"domains": []string{"acme.test"}, "matching": "link",
	}
	maps.Copy(body, extra)

	return body
}

func oidcConnection(t *testing.T, super *client, idp *fakeOIDC, extra map[string]any) string {
	t.Helper()

	return provedConnection(t, super, oidcBody(idp, extra))
}

// provedConnection makes a connection whose domains are proved. Whether they
// must use it can only be said once they are.
func provedConnection(t *testing.T, super *client, body map[string]any) string {
	t.Helper()

	enforce := body["enforce_domains"] == true
	delete(body, "enforce_domains")

	id := unprovedConnection(t, super, body)
	for _, domain := range body["domains"].([]string) {
		super.s.provedDomain(t, id, domain)
	}
	if enforce {
		super.must(http.StatusOK, http.MethodPatch, "/sso-connections/"+id, map[string]any{"enforce_domains": true}, nil)
	}

	return id
}

func unprovedConnection(t *testing.T, super *client, body map[string]any) string {
	t.Helper()

	var created struct {
		Connection idOnly `json:"connection"`
	}
	super.must(http.StatusCreated, http.MethodPost, "/sso-connections", body, &created)

	return created.Connection.ID
}

func (s *liveServer) provedDomain(t *testing.T, connection, domain string) {
	t.Helper()

	verification, err := s.store.SSODomainVerification(t.Context(), uuid.MustParse(connection), domain)
	if err == nil {
		_, err = s.store.CheckedSSODomain(t.Context(), verification, store.SSODomainFound, time.Now())
	}
	if err != nil {
		t.Fatalf("marking %s proved: %v", domain, err)
	}
}

func TestLiveSSOLinksOnlyThroughAProvedDomain(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	super := s.superAdmin()
	idp := newFakeOIDC(t)

	super.must(http.StatusCreated, http.MethodPost, "/users", map[string]any{
		"email": "grace@acme.test", "first_name": "Grace", "password": "grace-password-1", "confirm_password": "grace-password-1",
		"is_email_verified": true,
	}, nil)
	super.must(http.StatusCreated, http.MethodPost, "/users", map[string]any{
		"email": "lin@elsewhere.test", "first_name": "Lin", "password": "lin-password-1", "confirm_password": "lin-password-1",
		"is_email_verified": true,
	}, nil)
	id := unprovedConnection(t, super, oidcBody(idp, nil))

	cases := []struct {
		name   string
		person map[string]any
		want   string
	}{
		{"an account at a domain it has not proved", map[string]any{"sub": "okta|grace", "email": "grace@acme.test", "email_verified": true}, "sso_domain_mismatch"},
		{"a new person there", map[string]any{"sub": "okta|new", "email": "new@acme.test", "email_verified": true}, "sso_domain_mismatch"},
		{"an account at a domain it does not hold", map[string]any{"sub": "okta|lin", "email": "lin@elsewhere.test", "email_verified": true}, "sso_domain_mismatch"},
	}
	for _, c := range cases {
		idp.signs(c.person)
		b := s.browser()
		if reason, _ := idp.signInOIDC(b, "acme").failed(); reason != c.want {
			t.Errorf("%s = %q, want %s", c.name, reason, c.want)
		}
		if status := b.account(http.MethodGet, "/me", nil, nil); status == http.StatusOK {
			t.Errorf("%s signed the browser in", c.name)
		}
	}

	var made int64
	if err := s.db.Table("users").Where("email = 'new@acme.test'").Count(&made).Error; err != nil || made != 0 {
		t.Errorf("%d accounts were made at an unproved domain (%v), want none", made, err)
	}

	s.provedDomain(t, id, "acme.test")
	idp.signs(map[string]any{"sub": "okta|grace", "email": "grace@acme.test", "email_verified": true})
	b := s.browser()
	if reason, failed := idp.signInOIDC(b, "acme").failed(); failed {
		t.Fatalf("linking at a proved domain = %q", reason)
	}
	if email, _, _ := b.me(); email != "grace@acme.test" {
		t.Errorf("linked to %q, want grace@acme.test", email)
	}
}

func TestLiveTheFirstSSOLinkAsksForTheAccountsSecondFactor(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	super := s.superAdmin()
	idp := newFakeOIDC(t)

	const email = "ada@acme.test"
	super.must(http.StatusCreated, http.MethodPost, "/users", map[string]any{
		"email": email, "first_name": "Ada", "password": adaPassword, "confirm_password": adaPassword,
		"is_email_verified": true,
	}, nil)
	super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+defaultFlow(t, super), map[string]any{
		"steps": []string{"identifier", "password", "totp"},
	}, nil)

	owner := s.browser()
	if status := owner.account(http.MethodPost, "/login", map[string]string{"email": email, "password": adaPassword}, nil); status != http.StatusOK {
		t.Fatalf("Ada's own sign-in = %d", status)
	}
	secret, _ := addAuthenticator(t, owner)

	oidcConnection(t, super, idp, nil)
	idp.signs(map[string]any{"sub": "okta|ada", "email": email, "email_verified": true})

	b := s.browser()
	result := idp.signInOIDC(b, "acme")
	if !strings.HasPrefix(result.landed.String(), testSignInURL+"/second-factor") {
		t.Fatalf("the first link landed at %s, want the second-factor page", result.landed)
	}
	if status := b.account(http.MethodGet, "/me", nil, nil); status == http.StatusOK {
		t.Fatal("the first link signed in before the second factor")
	}
	var links int64
	if err := s.db.Table("sso_identities").Count(&links).Error; err != nil {
		t.Fatal(err)
	}
	if links != 0 {
		t.Fatalf("%d identities were linked before the second factor", links)
	}

	if again := idp.signInOIDC(s.browser(), "acme"); !strings.HasPrefix(again.landed.String(), testSignInURL+"/second-factor") {
		t.Fatalf("a second try after an abandoned link landed at %s, want the second-factor page again", again.landed)
	}

	status, _ := answerSecondFactor(b, map[string]any{"code": codeAt(t, secret, totp.Step(time.Now()))})
	if status != http.StatusOK {
		t.Fatalf("Ada's code = %d", status)
	}
	if got, _, _ := b.me(); got != email {
		t.Fatalf("signed in as %q after the code, want %s", got, email)
	}
	if err := s.db.Table("sso_identities").Count(&links).Error; err != nil {
		t.Fatal(err)
	}
	if links != 1 {
		t.Errorf("%d identities linked after the second factor, want 1", links)
	}

	later := s.browser()
	if reason, failed := idp.signInOIDC(later, "acme").failed(); failed {
		t.Fatalf("a later sign-in through the link = %q", reason)
	}
	if got, _, _ := later.me(); got != email {
		t.Errorf("a later sign-in through the link = %q, want %s signed in at once", got, email)
	}
}

func TestLiveAWaitingLinkEndsWhenItsConnectionIsTurnedOff(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	super := s.superAdmin()
	idp := newFakeOIDC(t)

	const email = "ada@acme.test"
	super.must(http.StatusCreated, http.MethodPost, "/users", map[string]any{
		"email": email, "first_name": "Ada", "password": adaPassword, "confirm_password": adaPassword,
		"is_email_verified": true,
	}, nil)
	super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+defaultFlow(t, super), map[string]any{
		"steps": []string{"identifier", "password", "totp"},
	}, nil)

	owner := s.browser()
	if status := owner.account(http.MethodPost, "/login", map[string]string{"email": email, "password": adaPassword}, nil); status != http.StatusOK {
		t.Fatalf("Ada's own sign-in = %d", status)
	}
	secret, _ := addAuthenticator(t, owner)

	id := oidcConnection(t, super, idp, nil)
	idp.signs(map[string]any{"sub": "okta|ada", "email": email, "email_verified": true})

	b := s.browser()
	if result := idp.signInOIDC(b, "acme"); !strings.HasPrefix(result.landed.String(), testSignInURL+"/second-factor") {
		t.Fatalf("the first link landed at %s, want the second-factor page", result.landed)
	}

	if err := s.db.Exec("UPDATE sso_connections SET is_enabled = false WHERE id = ?", id).Error; err != nil {
		t.Fatal(err)
	}

	status, code := answerSecondFactor(b, map[string]any{"code": codeAt(t, secret, totp.Step(time.Now()))})
	if status != http.StatusGone || code != "second_factor_expired" {
		t.Errorf("the code after the connection was turned off = %d %s, want 410 second_factor_expired", status, code)
	}
	if got := b.account(http.MethodGet, "/me", nil, nil); got == http.StatusOK {
		t.Error("the waiting link signed in after its connection was turned off")
	}
	var links int64
	if err := s.db.Table("sso_identities").Count(&links).Error; err != nil {
		t.Fatal(err)
	}
	if links != 0 {
		t.Errorf("%d identities were linked through a connection that was turned off", links)
	}
}
