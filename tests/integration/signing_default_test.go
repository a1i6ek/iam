package integration

import (
	"net/http"
	"testing"

	"github.com/a1i6ek/iam/internal/model"
)

// ES256 is what the server signs with unless told otherwise. A client that
// registers itself is told RS256 by the standard when it names nothing, and
// its library expects just that.
func TestLiveWhatSignsUnlessToldOtherwise(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	tokens := f.signedIn()
	for _, name := range []string{"access_token", "id_token"} {
		if header, _ := f.verifyJWT(tokens.str(name)); header["alg"] != "ES256" {
			t.Errorf("the %s is signed with %v, want ES256", name, header["alg"])
		}
	}

	cliID := f.adminCLI()
	adminToken := f.adminCLITokens(cliID)
	apiID, scopes := f.systemAPI(model.SystemAdminAPI)
	f.allow(cliID, apiID, scopes, model.PermApplicationsWrite)
	for asked, want := range map[string]string{"": "RS256", "ES256": "ES256"} {
		metadata := map[string]any{"client_name": "Registered", "redirect_uris": []string{shopRedirect}}
		if asked != "" {
			metadata["id_token_signed_response_alg"] = asked
		}
		status, body := f.bearer(http.MethodPost, f.s.root+"/oauth2/register", adminToken(), metadata)
		if status != http.StatusCreated || body["id_token_signed_response_alg"] != want {
			t.Errorf("registering for %q = %d %v, want %s", asked, status, body["id_token_signed_response_alg"], want)
		}
	}
}
