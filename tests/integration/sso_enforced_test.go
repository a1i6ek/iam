package integration

import (
	"net/http"
	"testing"

	"github.com/a1i6ek/iam/internal/config"
)

// A domain that signs in only through its provider does so whatever the way in:
// someone the company removed must not come back with a number or a passkey.
func TestLiveAnEnforcedDomainRefusesPhonesAndPasskeys(t *testing.T) {
	t.Parallel()

	const (
		employee, employeePhone = "ada@acme.test", "+996700000009"
		outsider, outsiderPhone = "lin@elsewhere.test", "+996700000008"
	)

	fake := newFakeChannels(t)
	f := newOAuthFixtureWith(t, func(cfg *config.Config) { cfg.Phone.TelegramURL = fake.telegramURL })
	f.super.must(http.StatusOK, http.MethodPatch, "/phone", map[string]any{
		"telegram_enabled": true, "telegram_token": fakeTelegramToken,
		"test_numbers": []string{employeePhone, outsiderPhone},
	}, nil)
	f.super.must(http.StatusOK, http.MethodPatch, "/otp", map[string]any{"resend_seconds": 0}, nil)
	f.withSteps("identifier", "password", "totp", "phone_code")
	clientID, _ := f.nativeApp(true)
	_, challenge := pkce(t)

	type person struct {
		email, phone string
		key          *virtualKey
	}
	people := []*person{{email: employee, phone: employeePhone}, {email: outsider, phone: outsiderPhone}}
	for _, p := range people {
		f.super.must(http.StatusCreated, http.MethodPost, "/users", map[string]any{
			"email": p.email, "first_name": "Test", "password": adaPassword, "confirm_password": adaPassword,
			"is_email_verified": true, "phone": p.phone, "is_phone_verified": true,
		}, nil)
		b := f.s.browser()
		if status := b.signInAs(p.email, adaPassword, "", nil); status != http.StatusOK {
			t.Fatalf("%s's first sign-in = %d", p.email, status)
		}
		p.key = addPasskey(t, b)
	}

	type call func(path string, body, out any) int
	byPhone := func(post call, p *person, request string) (int, problemBody) {
		var start struct {
			Phone struct {
				Handle string `json:"handle"`
			} `json:"phone"`
		}
		if status := post("/login/start", map[string]any{"identifier": p.phone, "request": request}, &start); status != http.StatusOK {
			t.Fatalf("asking for %s's code = %d", p.email, status)
		}
		path := "/login/phone/code"
		if request != "" {
			path = "/phone/code"
		}
		var got problemBody
		return post(path, map[string]any{"handle": start.Phone.Handle, "code": "000000"}, &got), got
	}
	byPasskey := func(post call, p *person, request string) (int, problemBody) {
		path := "/login/passkey"
		if request != "" {
			path = "/passkey"
		}
		var offer struct {
			Handle  string         `json:"handle"`
			Passkey map[string]any `json:"passkey"`
		}
		if status := post(path, map[string]any{"request": request}, &offer); status != http.StatusOK {
			t.Fatalf("offering a passkey = %d", status)
		}
		var got problemBody
		return post(path+"/finish", map[string]any{"handle": offer.Handle, "response": p.key.get(t, offer.Passkey)}, &got), got
	}

	ways := []struct {
		name string
		in   func(call, *person, string) (int, problemBody)
	}{{"phone", byPhone}, {"passkey", byPasskey}}

	// signsIn tries every way in, on the pages and on an app's own screens.
	signsIn := func(p *person, want bool) {
		t.Helper()
		for _, way := range ways {
			b := f.s.browser()
			inBrowser := func(path string, body, out any) int { return b.account(http.MethodPost, path, body, out) }

			status, got := way.in(inBrowser, p, "")
			session := b.account(http.MethodGet, "/me", nil, nil)
			nativeStatus, nativeGot := way.in(f.s.native, p, f.startNative(clientID, challenge).Request)

			if want {
				// The number is one factor, held for the passkey; the passkey is both.
				if status != http.StatusOK || nativeStatus != http.StatusOK || (session == http.StatusOK) != (way.name == "passkey") {
					t.Errorf("%s by %s = %d (session %d), natively %d %+v; want signed in", p.email, way.name, status, session, nativeStatus, nativeGot)
				}
				continue
			}
			for where, answer := range map[string]problemBody{"in a browser": got, "natively": nativeGot} {
				if answer.Code != "sso_required" || answer.Params["slug"] != "acme" {
					t.Errorf("%s by %s %s = %+v, want sso_required naming the connection", p.email, way.name, where, answer)
				}
			}
			if status != http.StatusForbidden || nativeStatus != http.StatusForbidden || session == http.StatusOK {
				t.Errorf("%s by %s = %d, natively %d, session %d; want both refused and no session", p.email, way.name, status, nativeStatus, session)
			}
		}
	}

	idp := newFakeOIDC(t)
	connection := oidcConnection(t, f.super, idp, map[string]any{"enforce_domains": false})
	signsIn(people[0], true)

	f.super.must(http.StatusOK, http.MethodPatch, "/sso-connections/"+connection, map[string]any{"enforce_domains": true}, nil)
	signsIn(people[0], false)
	signsIn(people[1], true)

	idp.signs(map[string]any{"sub": "acme|ada", "email": employee, "email_verified": true})
	b := f.s.browser()
	if reason, failed := idp.signInOIDC(b, "acme").failed(); failed {
		t.Errorf("the company's own sign-in failed: %s", reason)
	}
}

// A provider that proves a number links by it, and the account it finds may
// have an address the provider never mentioned.
func TestLiveAnEnforcedDomainRefusesAProviderThatProvedTheNumber(t *testing.T) {
	t.Parallel()

	const number = "+996555100009"

	for _, tt := range []struct {
		name   string
		claims map[string]any
	}{
		{name: "no address sent", claims: map[string]any{"sub": "tg-9", "phone_number": number, "phone_number_verified": true}},
		{name: "an address elsewhere", claims: map[string]any{
			"sub": "tg-9", "phone_number": number, "phone_number_verified": true,
			"email": "ada@elsewhere.test", "email_verified": true,
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := newLiveServer(t)
			super := s.superAdmin()
			super.must(http.StatusCreated, http.MethodPost, "/users", map[string]any{
				"email": "ada@acme.test", "is_email_verified": true, "phone": number, "is_phone_verified": true,
				"password": adaPassword, "confirm_password": adaPassword,
			}, nil)
			oidcConnection(t, super, newFakeOIDC(t), map[string]any{"enforce_domains": true})

			provider := newFakeProvider(t, tt.claims)
			b, start := provider.register(t, s, super, map[string]any{"link_verified_phones": true})
			refused(t, b, start, "social_sso_required")

			if _, count := accountOf(t, s, "tg-9"); count != 0 {
				t.Error("the provider was connected to the account anyway")
			}
			if status := b.account(http.MethodGet, "/me", nil, nil); status == http.StatusOK {
				t.Error("the browser was signed in anyway")
			}
		})
	}
}

// A domain that moves from one connection to another takes its people along: the
// first provider still knows who they were, and must not sign them in again,
// whatever address it now sends and whether or not the other is required.
func TestLiveADomainThatMovedLeavesItsFirstConnection(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	super := s.superAdmin()

	partner := newFakeOIDC(t)
	first := oidcConnection(t, super, partner, map[string]any{
		"name": "Partners", "domains": []string{"acme.test", "partner.test"},
	})
	partner.signs(map[string]any{"sub": "partner|ada", "email": "ada@acme.test", "email_verified": true})
	if reason, failed := partner.signInOIDC(s.browser(), "partners").failed(); failed {
		t.Fatalf("the partner's first sign-in failed: %s", reason)
	}

	super.must(http.StatusOK, http.MethodPatch, "/sso-connections/"+first, map[string]any{"domains": []string{"partner.test"}}, nil)
	company := newFakeOIDC(t)
	second := oidcConnection(t, super, company, nil)

	for _, enforced := range []bool{false, true} {
		super.must(http.StatusOK, http.MethodPatch, "/sso-connections/"+second, map[string]any{"enforce_domains": enforced}, nil)
		for _, email := range []string{"ada@acme.test", "ada@partner.test"} {
			partner.signs(map[string]any{"sub": "partner|ada", "email": email, "email_verified": true})
			b := s.browser()
			if reason, failed := partner.signInOIDC(b, "partners").failed(); !failed || reason != "sso_domain_mismatch" {
				t.Errorf("the partner sending %s (required: %v) ended with %q (failed %v), want sso_domain_mismatch", email, enforced, reason, failed)
			}
			if status := b.account(http.MethodGet, "/me", nil, nil); status == http.StatusOK {
				t.Errorf("the partner sending %s signed the browser in", email)
			}
		}
	}

	company.signs(map[string]any{"sub": "acme|ada", "email": "ada@acme.test", "email_verified": true})
	for range 2 {
		if reason, failed := company.signInOIDC(s.browser(), "acme").failed(); failed {
			t.Errorf("the company's own sign-in failed: %s", reason)
		}
	}
}
