package main

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
)

const audience = "urn:examples:api"

// issuer is a stand-in for IAM: its discovery document, its keys, and
// tokens it signs.
type issuer struct {
	server *httptest.Server
	key    *rsa.PrivateKey
}

func newIssuer(t *testing.T) *issuer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	is := &issuer{key: key}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                is.server.URL,
			"jwks_uri":                              is.server.URL + "/.well-known/jwks.json",
			"token_endpoint":                        is.server.URL + "/oauth2/token",
			"userinfo_endpoint":                     is.server.URL + "/oauth2/userinfo",
			"authorization_endpoint":                is.server.URL + "/oauth2/authorize",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("GET /.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"}}})
	})
	mux.HandleFunc("GET /oauth2/userinfo", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"sub": "ada", "email": "ada@example.com"})
	})
	is.server = httptest.NewServer(mux)
	t.Cleanup(is.server.Close)
	return is
}

// token signs claims over the defaults: a valid access token for this API.
func (is *issuer) token(t *testing.T, typ string, claims map[string]any) string {
	t.Helper()
	all := map[string]any{
		"iss": is.server.URL, "sub": "ada", "aud": []string{audience}, "client_id": "web",
		"scope": "openid notes.read notes.write", "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	}
	for name, value := range claims {
		if value == nil {
			delete(all, name)
		} else {
			all[name] = value
		}
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: is.key, KeyID: "k1"}},
		(&jose.SignerOptions{}).WithType(jose.ContentType(typ)))
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(all)
	signed, err := signer.Sign(payload)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := signed.CompactSerialize()
	return raw
}

func newAPI(t *testing.T, is *issuer) http.Handler {
	t.Helper()
	provider, err := oidc.NewProvider(t.Context(), is.server.URL)
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{Issuer: is.server.URL, Audience: audience, MyAPIURL: "http://127.0.0.1:1", ClientID: "api", ClientSecret: "s"}
	return newHandler(cfg, provider, http.DefaultClient)
}

func call(api http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	api.ServeHTTP(recorder, request)
	return recorder
}

func TestTheAPITakesOnlyIAMsAccessTokensForIt(t *testing.T) {
	is := newIssuer(t)
	api := newAPI(t, is)
	other := newIssuer(t)

	tests := []struct {
		name  string
		token string
		want  int
	}{
		{"no token", "", http.StatusUnauthorized},
		{"not a JWT", "x.y.z", http.StatusUnauthorized},
		{"a valid access token", is.token(t, "at+jwt", nil), http.StatusOK},
		{"an ID token", is.token(t, "JWT", nil), http.StatusUnauthorized},
		{"for another API", is.token(t, "at+jwt", map[string]any{"aud": []string{"urn:other"}}), http.StatusUnauthorized},
		{"expired", is.token(t, "at+jwt", map[string]any{"exp": time.Now().Add(-time.Hour).Unix()}), http.StatusUnauthorized},
		{"from another issuer", is.token(t, "at+jwt", map[string]any{"iss": other.server.URL}), http.StatusUnauthorized},
		{"signed by another key", other.token(t, "at+jwt", map[string]any{"iss": is.server.URL}), http.StatusUnauthorized},
		{"without the scope", is.token(t, "at+jwt", map[string]any{"scope": "openid notes.write"}), http.StatusForbidden},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := call(api, http.MethodGet, "/api/notes", test.token, "").Code; got != test.want {
				t.Errorf("GET /api/notes answered %d, want %d", got, test.want)
			}
		})
	}
}

func TestEachPersonSeesOnlyTheirOwnNotes(t *testing.T) {
	is := newIssuer(t)
	api := newAPI(t, is)
	ada := is.token(t, "at+jwt", nil)
	grace := is.token(t, "at+jwt", map[string]any{"sub": "grace"})

	if got := call(api, http.MethodPost, "/api/notes", ada, `{"text":"Ada's"}`).Code; got != http.StatusCreated {
		t.Fatalf("adding a note answered %d", got)
	}
	for _, person := range []struct {
		token string
		want  int
	}{{ada, 1}, {grace, 0}} {
		var answer struct{ Notes []Note }
		_ = json.NewDecoder(call(api, http.MethodGet, "/api/notes", person.token, "").Body).Decode(&answer)
		if len(answer.Notes) != person.want {
			t.Errorf("got %d notes, want %d", len(answer.Notes), person.want)
		}
	}
}

func TestMeAnswersFromTheTokenAndUserinfo(t *testing.T) {
	is := newIssuer(t)
	var answer struct {
		Token    Caller         `json:"token"`
		Userinfo map[string]any `json:"userinfo"`
	}
	_ = json.NewDecoder(call(newAPI(t, is), http.MethodGet, "/api/me", is.token(t, "at+jwt", nil), "").Body).Decode(&answer)
	if answer.Token.Subject != "ada" || answer.Userinfo["email"] != "ada@example.com" {
		t.Errorf("got %+v", answer)
	}
}

func TestAccountCallsNeedTheMyScopes(t *testing.T) {
	is := newIssuer(t)
	api := newAPI(t, is)
	token := is.token(t, "at+jwt", map[string]any{"scope": "openid my.read"})
	if got := call(api, http.MethodPatch, "/api/account", token, `{}`).Code; got != http.StatusForbidden {
		t.Errorf("PATCH /api/account with my.read only answered %d, want 403", got)
	}
}
