package integration

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Whoever starts a native sign-in holds its handle. Sent to another person as a
// link to the sign-in page, it must not hand over the code their sign-in makes.
func TestLiveTheNativeAPINeverAnswersForABrowsersSession(t *testing.T) {
	t.Parallel()

	for _, step := range []struct{ name, path string }{
		{name: "consent", path: "/consent"},
		{name: "terms", path: "/agreements"},
	} {
		for _, attackerFirst := range []bool{false, true} {
			name := step.name + ", nobody signed in before"
			if attackerFirst {
				name = step.name + ", the one who started it signed in natively first"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				f := newOAuthFixture(t)
				f.super.must(http.StatusOK, http.MethodPatch, "/organization", map[string]any{
					"terms_url": "https://example.com/terms", "privacy_url": "https://example.com/privacy",
				}, nil)
				f.withSteps("identifier", "password", step.name)
				clientID, _ := f.nativeApp(true)
				verifier, challenge := pkce(t)
				started := f.startNative(clientID, challenge)

				if attackerFirst {
					const mallory, password = "mallory@example.com", "mallory-password-1"
					f.makeUser(mallory, password, true)
					var own nativeStep
					if status := f.s.native("/password", map[string]any{
						"request": started.Request, "email": mallory, "password": password,
					}, &own); status != http.StatusOK || own.Status == "authorized" {
						t.Fatalf("signing in natively = %d %+v, want a page to answer", status, own)
					}
				}

				ada := f.s.browser()
				var held struct {
					RedirectTo string `json:"redirect_to"`
				}
				if status := ada.signInAs(adaEmail, adaPassword, started.Request, &held); status != http.StatusOK ||
					!strings.Contains(held.RedirectTo, step.path) {
					t.Fatalf("signing in with the link = %d %+v, want the %s page", status, held, step.name)
				}

				for _, path := range []string{"/consent", "/agreements"} {
					for _, yes := range []bool{true, false} {
						var got struct {
							Status string `json:"status"`
							Code   string `json:"code"`
						}
						if status := f.s.native(path, map[string]any{"request": started.Request, "yes": yes}, &got); status != http.StatusGone || got.Code != "request_expired" {
							t.Fatalf("answering %s natively for the browser's session = %d %+v, want request_expired", path, status, got)
						}
					}
				}

				// The browser that signed in still finishes it, by redirect.
				var done struct {
					RedirectTo string `json:"redirect_to"`
				}
				answer := map[string]any{"request": started.Request, "yes": true}
				if status := ada.account(http.MethodPost, step.path, answer, &done); status != http.StatusOK || !strings.HasPrefix(done.RedirectTo, nativeRedirect) {
					t.Fatalf("answering in the browser = %d %+v, want the app's redirect", status, done)
				}
				back, err := url.Parse(done.RedirectTo)
				if err != nil {
					t.Fatal(err)
				}
				tokens := f.token("/oauth2/token", clientID, "", url.Values{
					"grant_type": {"authorization_code"}, "code": {back.Query().Get("code")},
					"redirect_uri": {nativeRedirect}, "code_verifier": {verifier},
				})
				if tokens.status != http.StatusOK {
					t.Errorf("the app's own code = %d %v", tokens.status, tokens.body)
				}
			})
		}
	}
}
