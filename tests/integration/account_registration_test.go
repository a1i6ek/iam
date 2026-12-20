package integration

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/a1i6ek/iam/internal/app/apptest"
	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/model"
)

// The account page is where someone with no application signs up: signing in
// there goes through the built-in account app, which leaves sign-ups to the
// flow, whatever its own setting. A new address that proves its code gets an
// account when the flow takes them, and is refused when it does not.
func TestLiveTheAccountPageSignsUpUnderTheFlow(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	super := s.superAdmin()
	allowUnverifiedAddresses(t, super)
	super.must(http.StatusOK, http.MethodPatch, "/mail", map[string]any{
		"test_addresses": []string{"new@example.com", "closed@example.com"},
	}, nil)

	signUp := func(address string) (int, string) {
		t.Helper()
		b := s.browser()
		_, challenge := pkce(t)
		login := b.visit(s.root + "/oauth2/authorize?" + url.Values{
			"response_type":         {"code"},
			"client_id":             {model.MyClientID},
			"redirect_uri":          {apptest.MyURL + model.MyCallbackPath},
			"scope":                 {"openid profile " + model.ScopeMyRead + " " + model.ScopeMyWrite},
			"resource":              {brand.MyAPIIdentifier},
			"state":                 {"my-state"},
			"code_challenge":        {challenge},
			"code_challenge_method": {"S256"},
		}.Encode())
		request := login.Query().Get("request")
		if request == "" {
			t.Fatalf("the account app's sign-in went to %s, want the sign-in page", login)
		}

		var started struct {
			Code *struct {
				Handle string `json:"handle"`
			} `json:"code"`
		}
		if status := b.account(http.MethodPost, "/login/start", map[string]any{"request": request, "identifier": address}, &started); status != http.StatusOK || started.Code == nil {
			t.Fatalf("starting with %s = %d %+v, want a code", address, status, started)
		}
		var problem problemBody
		status := b.account(http.MethodPost, "/login/code", map[string]any{"request": request, "handle": started.Code.Handle, "code": "000000"}, &problem)
		return status, problem.Code
	}

	if status, code := signUp("new@example.com"); status != http.StatusOK {
		t.Errorf("a new address on the account page = %d %s, want an account", status, code)
	}

	super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+defaultFlow(t, super), map[string]any{"allow_registration": false}, nil)
	if status, code := signUp("closed@example.com"); status != http.StatusForbidden || code != "registration_closed" {
		t.Errorf("a new address under a flow without sign-ups = %d %s, want 403 registration_closed", status, code)
	}
}
