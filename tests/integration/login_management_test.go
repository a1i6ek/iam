package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/mail"
)

func TestLiveLoginSwitchesDecideWhatIsAllowed(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	super := s.superAdmin()
	allowUnverifiedAddresses(t, super)

	flow := defaultFlow(t, super)
	change := func(body map[string]any) {
		super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+flow, body, nil)
	}

	super.must(http.StatusCreated, http.MethodPost, "/users", map[string]any{
		"email": "ada@example.com", "password": "ada-password-1", "confirm_password": "ada-password-1",
	}, nil)

	login := func(b *browser) (int, problemBody, http.Header) {
		var out problemBody
		status, header := b.accountWith(http.MethodPost, "/login", map[string]any{
			"email": "ada@example.com", "password": "ada-password-1",
		}, nil, &out)

		return status, out, header
	}

	change(map[string]any{"allow_sign_in": false})

	if status, out, _ := login(s.browser()); status != http.StatusForbidden || out.Code != "sign_in_closed" {
		t.Errorf("signing in through a closed flow = %d %+v, want sign_in_closed", status, out)
	}

	var options struct {
		Login struct {
			AllowSignIn      bool `json:"allow_sign_in"`
			AllowEmailChange bool `json:"allow_email_change"`
		} `json:"login"`
	}
	s.public("/login-options", &options)
	if options.Login.AllowSignIn {
		t.Error("the sign-in pages were told sign-ins are open while the flow is closed")
	}

	change(map[string]any{"allow_sign_in": true, "allow_email_change": true})

	s.public("/login-options", &options)
	if !options.Login.AllowSignIn || !options.Login.AllowEmailChange {
		t.Errorf("login options = %+v, want every switch on", options.Login)
	}

	for _, keep := range []bool{false, true} {
		change(map[string]any{"allow_remember_me": keep})
		status, out, header := login(s.browser())
		if status != http.StatusOK {
			t.Fatalf("signing in = %d %+v", status, out)
		}
		if kept, set := persistent(header); !set || kept != keep {
			t.Errorf("allow_remember_me %t: the cookie set %t, kept past the browser %t", keep, set, kept)
		}
	}

	remembered := s.browser()
	if status, out, _ := login(remembered); status != http.StatusOK {
		t.Fatalf("signing in = %d %+v", status, out)
	}

	// A session alone cannot move the account: a new address plus a password
	// reset would hand it to whoever holds the cookie.
	for _, attempt := range []struct {
		name string
		body map[string]string
	}{
		{"no password", map[string]string{"email": "ada.new@example.com"}},
		{"a wrong password", map[string]string{"email": "ada.new@example.com", "current_password": "not-adas-password"}},
	} {
		if status := remembered.account(http.MethodPost, "/email", attempt.body, nil); status != http.StatusBadRequest {
			t.Errorf("asking to change the address with %s = %d, want 400", attempt.name, status)
		}
	}

	if status := remembered.account(http.MethodPost, "/email", map[string]string{
		"email": "ada.new@example.com", "current_password": "ada-password-1",
	}, nil); status != http.StatusAccepted {
		t.Fatalf("asking to change the address = %d, want 202", status)
	}

	sent := s.mail.wait(t, "ada.new@example.com")
	token := tokenIn(t, sent.Body, "/verify-email")

	var before struct {
		User struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	remembered.account(http.MethodGet, "/me", nil, &before)
	if before.User.Email != "ada@example.com" {
		t.Errorf("the address moved before the link was used: %s", before.User.Email)
	}

	if status := remembered.account(http.MethodPost, "/verify-email", map[string]string{"token": token}, nil); status != http.StatusOK {
		t.Fatalf("using the link = %d, want 200", status)
	}

	var after struct {
		User struct {
			Email         string `json:"email"`
			EmailVerified bool   `json:"email_verified"`
		} `json:"user"`
	}
	remembered.account(http.MethodGet, "/me", nil, &after)
	if after.User.Email != "ada.new@example.com" || !after.User.EmailVerified {
		t.Errorf("after the link, the account is %+v, want the new address, verified", after.User)
	}

	change(map[string]any{"allow_email_change": false})

	var refused problemBody
	if status := remembered.account(http.MethodPost, "/email", map[string]string{
		"email": "ada.third@example.com", "current_password": "ada-password-1",
	}, &refused); status != http.StatusForbidden || refused.Code != "email_change_not_offered" {
		t.Errorf("changing the address where the flow forbids it = %d %+v", status, refused)
	}
}

func TestLiveVerifyEmailOnRegister(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)

	flow := defaultFlow(t, f.super)
	f.super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+flow, map[string]any{
		"verify_email_on_register": true, "require_verified_email": false,
	}, nil)
	f.super.must(http.StatusOK, http.MethodPatch, "/applications/"+f.appID, map[string]any{
		"name": "Shop", "profile": "web",
		"grant_types":        []string{"authorization_code", "refresh_token"},
		"redirect_uris":      []string{shopRedirect},
		"scopes":             []string{"openid", "profile", "email", "offline_access", "roles"},
		"allow_registration": true,
	}, nil)

	b := f.s.browser()
	_, challenge := pkce(t)
	login := b.visit(f.authorizeURL(challenge, nil))

	if status := b.account(http.MethodPost, "/register", map[string]any{
		"request":  login.Query().Get("request"),
		"email":    "grace@example.com",
		"password": "grace-password-1",
	}, nil); status != http.StatusOK {
		t.Fatalf("registering = %d, want 200", status)
	}

	if status := b.account(http.MethodGet, "/me", nil, nil); status != http.StatusOK {
		t.Error("a new account was not signed in, though the flow only confirms the address")
	}

	linkIn(t, f.s.mail.wait(t, "grace@example.com").Body, "/verify-email")
}

func TestLiveTheAccountPageTakesSignUpsAsTheDefaultFlowSays(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	flow := defaultFlow(t, f.super)

	f.super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+flow, map[string]any{
		"allow_registration": true, "require_verified_email": false,
	}, nil)

	b := f.s.browser()
	if status := b.account(http.MethodPost, "/register", map[string]any{
		"email": "grace@example.com", "password": "grace-password-1",
	}, nil); status != http.StatusOK {
		t.Fatalf("registering on the account page = %d, want 200", status)
	}
	if status := b.account(http.MethodGet, "/me", nil, nil); status != http.StatusOK {
		t.Error("the new account was not signed in")
	}

	f.super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+flow, map[string]any{
		"allow_registration": false,
	}, nil)

	status := f.s.browser().account(http.MethodPost, "/register", map[string]any{
		"email": "alan@example.com", "password": "alan-password-1",
	}, nil)
	if status != http.StatusForbidden {
		t.Errorf("registering with sign-ups closed = %d, want 403", status)
	}
	if status := f.s.browser().account(http.MethodPost, "/login", map[string]any{
		"email": "alan@example.com", "password": "alan-password-1",
	}, nil); status == http.StatusOK {
		t.Error("an account was made with sign-ups closed")
	}
}

func TestLiveRegisteringATakenAddressSaysNothingOfIt(t *testing.T) {
	f := newOAuthFixture(t)
	f.super.must(http.StatusOK, http.MethodPatch, "/applications/"+f.appID, map[string]any{
		"name": "Shop", "profile": "web",
		"grant_types":        []string{"authorization_code", "refresh_token"},
		"redirect_uris":      []string{shopRedirect},
		"scopes":             []string{"openid", "profile", "email", "offline_access", "roles"},
		"allow_registration": true,
	}, nil)

	_, challenge := pkce(t)
	handle := f.s.browser().visit(f.authorizeURL(challenge, nil)).Query().Get("request")

	register := func(email string) (int, string, time.Duration) {
		t.Helper()
		var body map[string]any
		start := time.Now()
		status := f.s.browser().account(http.MethodPost, "/register", map[string]any{
			"request": handle, "email": email, "password": "a-new-password-1",
		}, &body)
		took := time.Since(start)
		encoded, _ := json.Marshal(body)
		return status, string(encoded), took
	}

	freshStatus, freshBody, _ := register("grace@example.com")
	takenStatus, takenBody, _ := register(adaEmail)
	if takenStatus != freshStatus || takenBody != freshBody {
		t.Errorf("a taken address = %d %s, a new one = %d %s; want the same answer", takenStatus, takenBody, freshStatus, freshBody)
	}

	linkIn(t, f.s.mail.wait(t, "grace@example.com").Body, "/verify-email")
	notice := f.s.mail.wait(t, adaEmail)
	if !strings.Contains(notice.Body, "already has an account") || strings.Contains(notice.Body, "/verify-email") {
		t.Errorf("the owner's notice = %q, want one saying the address has an account, with no link", notice.Body)
	}

	againStatus, againBody, _ := register("grace@example.com")
	if againStatus != freshStatus || againBody != freshBody {
		t.Errorf("registering a new address again = %d %s, want %d %s", againStatus, againBody, freshStatus, freshBody)
	}

	for range 5 {
		register(adaEmail)
	}
	time.Sleep(300 * time.Millisecond)
	if sent := f.s.mail.to(adaEmail); len(sent) != 1 {
		t.Errorf("%d notices to the owner after six attempts, want 1", len(sent))
	}

	fastest := func(email func(int) string) time.Duration {
		best := time.Hour
		for i := range 12 {
			_, _, took := register(email(i))
			best = min(best, took)
		}
		return best
	}
	fresh := fastest(func(i int) string { return fmt.Sprintf("newcomer-%d@example.com", i) })
	taken := fastest(func(int) string { return adaEmail })
	if ratio := float64(max(fresh, taken)) / float64(min(fresh, taken)); ratio > 1.5 {
		t.Errorf("a new address took %v and a taken one %v, want about the same", fresh, taken)
	}

	b := f.s.browser()
	_, again := pkce(t)
	if back := f.signIn(b, again); back.Query().Get("code") == "" {
		t.Errorf("the owner signing in after the attempts went to %s", back)
	}
}

func (m *mailbox) to(address string) []mail.Message {
	m.mu.Lock()
	defer m.mu.Unlock()

	var found []mail.Message
	for _, msg := range m.messages {
		if strings.EqualFold(msg.To, address) {
			found = append(found, msg)
		}
	}
	return found
}
