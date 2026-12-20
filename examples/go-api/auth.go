package main

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
)

// Caller is who sent a request, from their access token.
type Caller struct {
	Subject  string   `json:"sub"`
	ClientID string   `json:"client_id"`
	Scopes   []string `json:"scopes"`
	Token    string   `json:"-"`
}

type callerKey struct{}

// CallerOf is the caller Require let through.
func CallerOf(ctx context.Context) Caller {
	caller, _ := ctx.Value(callerKey{}).(Caller)
	return caller
}

// Authenticator checks IAM's access tokens (RFC 9068) for this API.
type Authenticator struct {
	verifier *oidc.IDTokenVerifier
}

// NewAuthenticator verifies with go-oidc: the signature by IAM's published
// keys (refetched for a key it does not know), iss exactly the issuer, aud
// holding this API's identifier, and exp; only RS256, never none.
func NewAuthenticator(provider *oidc.Provider, audience string) *Authenticator {
	return &Authenticator{verifier: provider.Verifier(&oidc.Config{
		ClientID:             audience,
		SupportedSigningAlgs: []string{oidc.RS256},
	})}
}

// Require lets a request through with a valid access token for this API
// holding scope ("" for any): 401 without one, 403 without the scope.
func (a *Authenticator) Require(scope string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || raw == "" {
			unauthorized(w, "invalid_request", "send an access token as Authorization: Bearer")
			return
		}
		// An access token is typed at+jwt; an ID token (typ JWT) is never one.
		if !isAccessToken(raw) {
			unauthorized(w, "invalid_token", "not an access token")
			return
		}
		token, err := a.verifier.Verify(r.Context(), raw)
		if err != nil {
			unauthorized(w, "invalid_token", "the access token is invalid or has expired")
			return
		}
		var claims struct {
			ClientID string `json:"client_id"`
			Scope    string `json:"scope"`
		}
		if err := token.Claims(&claims); err != nil {
			unauthorized(w, "invalid_token", "the access token's claims are unreadable")
			return
		}
		caller := Caller{Subject: token.Subject, ClientID: claims.ClientID, Scopes: strings.Fields(claims.Scope), Token: raw}
		if scope != "" && !slices.Contains(caller.Scopes, scope) {
			w.Header().Set("WWW-Authenticate", `Bearer error="insufficient_scope", scope="`+scope+`"`)
			writeJSON(w, http.StatusForbidden, problem{Error: "insufficient_scope", Detail: "this needs the " + scope + " scope"})
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), callerKey{}, caller)))
	})
}

func isAccessToken(raw string) bool {
	signed, err := jose.ParseSigned(raw, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil || len(signed.Signatures) != 1 {
		return false
	}
	typ, _ := signed.Signatures[0].Protected.ExtraHeaders[jose.HeaderType].(string)
	return strings.EqualFold(typ, "at+jwt")
}

type problem struct {
	Error  string `json:"error"`
	Detail string `json:"detail"`
}

func unauthorized(w http.ResponseWriter, code, detail string) {
	w.Header().Set("WWW-Authenticate", `Bearer error="`+code+`"`)
	writeJSON(w, http.StatusUnauthorized, problem{Error: code, Detail: detail})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
