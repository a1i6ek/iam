package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"io"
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
	key    *ecdsa.PrivateKey
	// myAPI stands in for IAM's My API, keeping what it was sent.
	myAPI  *httptest.Server
	passed []passed
	// revoked makes IAM refuse every exchange, as for a token it revoked.
	revoked bool
}

func newIssuer(t *testing.T) *issuer {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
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
			"id_token_signing_alg_values_supported": []string{"ES256"},
		})
	})
	mux.HandleFunc("GET /.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k1", Algorithm: "ES256", Use: "sig"}}})
	})
	mux.HandleFunc("GET /oauth2/userinfo", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"sub": "ada", "email": "ada@example.com"})
	})
	// Token exchange: the API's own client trades a person's token for one
	// for the My API.
	mux.HandleFunc("POST /oauth2/token", func(w http.ResponseWriter, r *http.Request) {
		user, secret, _ := r.BasicAuth()
		if is.revoked {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_request", "error_description": "subject_token is invalid, expired or revoked"})
			return
		}
		if user != "api" || secret != "s" || r.FormValue("grant_type") != "urn:ietf:params:oauth:grant-type:token-exchange" ||
			r.FormValue("resource") != myAPIIdentifier || r.FormValue("subject_token") == "" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "exchanged", "token_type": "Bearer"})
	})
	is.server = httptest.NewServer(mux)
	t.Cleanup(is.server.Close)

	is.myAPI = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		is.passed = append(is.passed, passed{r.Method, r.URL.EscapedPath(), r.Header.Get("Authorization"), string(body)})
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v1/my/sessions" {
			_, _ = w.Write([]byte(`{"sessions":[{"id":"s1","current":false},{"id":"s2","current":false}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(is.myAPI.Close)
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
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: jose.JSONWebKey{Key: is.key, KeyID: "k1"}},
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
	cfg := Config{Issuer: is.server.URL, Audience: audience, MyAPIURL: is.myAPI.URL, ClientID: "api", ClientSecret: "s"}
	return newHandler(cfg, provider, http.DefaultClient)
}

// passed is one call the stand-in My API received.
type passed struct {
	Method, Path, Token, Body string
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

// The permissions are the token's scopes: notes.write deletes only one's own
// notes, notes.manage anyone's and lists them all.
func TestNotesPermissions(t *testing.T) {
	is := newIssuer(t)
	api := newAPI(t, is)
	ada := is.token(t, "at+jwt", nil)
	grace := is.token(t, "at+jwt", map[string]any{"sub": "grace"})
	moderator := is.token(t, "at+jwt", map[string]any{"sub": "mod", "scope": "openid notes.read notes.write notes.manage"})

	add := func(token, text string) Note {
		t.Helper()
		var note Note
		_ = json.NewDecoder(call(api, http.MethodPost, "/api/notes", token, `{"text":"`+text+`"}`).Body).Decode(&note)
		return note
	}
	first, second := add(ada, "one"), add(ada, "two")

	tests := []struct {
		name         string
		method, path string
		token        string
		want         int
	}{
		{"someone else cannot delete it", http.MethodDelete, "/api/notes/" + first.ID, grace, http.StatusForbidden},
		{"its author can", http.MethodDelete, "/api/notes/" + first.ID, ada, http.StatusNoContent},
		{"a deleted note is gone", http.MethodDelete, "/api/notes/" + first.ID, ada, http.StatusNotFound},
		{"listing everyone's needs notes.manage", http.MethodGet, "/api/admin/notes", ada, http.StatusForbidden},
		{"a moderator lists everyone's", http.MethodGet, "/api/admin/notes", moderator, http.StatusOK},
		{"a moderator deletes anyone's", http.MethodDelete, "/api/notes/" + second.ID, moderator, http.StatusNoContent},
	}
	for _, test := range tests {
		if got := call(api, test.method, test.path, test.token, "").Code; got != test.want {
			t.Errorf("%s: %s %s answered %d, want %d", test.name, test.method, test.path, got, test.want)
		}
	}
}

func TestMeAnswersFromTheTokenAndUserinfo(t *testing.T) {
	is := newIssuer(t)
	var answer struct {
		Token    Caller         `json:"token"`
		Userinfo map[string]any `json:"userinfo"`
	}
	token := is.token(t, "at+jwt", map[string]any{"global_roles": []string{"notes-user"}, "roles": []string{"editor"}})
	_ = json.NewDecoder(call(newAPI(t, is), http.MethodGet, "/api/me", token, "").Body).Decode(&answer)
	if answer.Token.Subject != "ada" || answer.Userinfo["email"] != "ada@example.com" ||
		strings.Join(answer.Token.Roles, ",") != "notes-user,editor" {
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

// Each account route reaches the My API with the exchanged token, its path
// values escaped and its body passed on.
func TestAccountCallsReachTheMyAPI(t *testing.T) {
	is := newIssuer(t)
	api := newAPI(t, is)
	token := is.token(t, "at+jwt", map[string]any{"scope": "openid my.read my.write"})

	tests := []struct {
		method, path, body string
		want               passed
	}{
		{http.MethodGet, "/api/account", "", passed{http.MethodGet, "/api/v1/my/me", "", ""}},
		{http.MethodPost, "/api/account/password", `{"current_password":"a","new_password":"b"}`,
			passed{http.MethodPost, "/api/v1/my/password", "", `{"current_password":"a","new_password":"b"}`}},
		{http.MethodDelete, "/api/account", `{"current_password":"a"}`, passed{http.MethodDelete, "/api/v1/my/me", "", `{"current_password":"a"}`}},
		// An account with no password sends nothing; the My API still takes JSON.
		{http.MethodDelete, "/api/account", "", passed{http.MethodDelete, "/api/v1/my/me", "", "{}"}},
		{http.MethodDelete, "/api/account/deletion", "", passed{http.MethodDelete, "/api/v1/my/me/deletion", "", ""}},
		{http.MethodGet, "/api/account/connections", "", passed{http.MethodGet, "/api/v1/my/connections", "", ""}},
		{http.MethodDelete, "/api/account/sessions/a%2Fb", "", passed{http.MethodDelete, "/api/v1/my/sessions/a%2Fb", "", ""}},
		{http.MethodDelete, "/api/account/applications/shop", "", passed{http.MethodDelete, "/api/v1/my/connected-applications/shop", "", ""}},
	}
	for _, test := range tests {
		is.passed = nil
		if got := call(api, test.method, test.path, token, test.body).Code; got != http.StatusOK {
			t.Errorf("%s %s answered %d", test.method, test.path, got)
			continue
		}
		test.want.Token = "Bearer exchanged"
		if len(is.passed) != 1 || is.passed[0] != test.want {
			t.Errorf("%s %s reached the My API as %+v, want %+v", test.method, test.path, is.passed, test.want)
		}
	}
}

// The My API marks a current session only for IAM's own account app: the
// API marks the one the caller's token was issued in, by its sid.
func TestTheCallersOwnSessionIsMarked(t *testing.T) {
	is := newIssuer(t)
	token := is.token(t, "at+jwt", map[string]any{"scope": "openid my.read", "sid": "s2"})
	var answer struct {
		Sessions []struct {
			ID      string `json:"id"`
			Current bool   `json:"current"`
		} `json:"sessions"`
	}
	_ = json.NewDecoder(call(newAPI(t, is), http.MethodGet, "/api/account/sessions", token, "").Body).Decode(&answer)
	if len(answer.Sessions) != 2 || answer.Sessions[0].Current || !answer.Sessions[1].Current {
		t.Errorf("got %+v, want only s2 current", answer.Sessions)
	}
}

// A token IAM revoked (signed out, a new password) still passes the API's
// own checks; IAM refuses to exchange it, and the API answers 401 so the app
// refreshes or signs in again, not 502.
func TestARevokedTokenIsUnauthorizedForTheAccount(t *testing.T) {
	is := newIssuer(t)
	is.revoked = true
	token := is.token(t, "at+jwt", map[string]any{"scope": "openid my.read"})
	recorder := call(newAPI(t, is), http.MethodGet, "/api/account", token, "")
	if recorder.Code != http.StatusUnauthorized || !strings.Contains(recorder.Header().Get("WWW-Authenticate"), "invalid_token") {
		t.Errorf("answered %d %q, want 401 invalid_token", recorder.Code, recorder.Header().Get("WWW-Authenticate"))
	}
}
