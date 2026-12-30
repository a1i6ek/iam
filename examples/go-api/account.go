package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// IAM's My API: the person's own account. Only a token for it is taken, and
// it listens privately (IAM_MY_ADDR), so this API, running beside IAM, calls
// it for the apps.
const myAPIIdentifier = "urn:iam:my-api"

// Account answers who is calling and passes account calls on to the My API.
type Account struct {
	cfg      Config
	provider *oidc.Provider
	client   *http.Client
}

func NewAccount(cfg Config, provider *oidc.Provider, client *http.Client) *Account {
	return &Account{cfg: cfg, provider: provider, client: client}
}

// Me is who is calling: from their token, and from IAM's userinfo, which
// takes the same token (it carries openid) and answers what its scopes allow.
func (a *Account) Me(w http.ResponseWriter, r *http.Request) {
	caller := CallerOf(r.Context())
	answer := map[string]any{"token": caller}

	ctx := oidc.ClientContext(r.Context(), a.client)
	info, err := a.provider.UserInfo(ctx, oauth2.StaticTokenSource(&oauth2.Token{AccessToken: caller.Token}))
	if err == nil {
		var claims map[string]any
		if info.Claims(&claims) == nil {
			answer["userinfo"] = claims
		}
	} else {
		answer["userinfo_error"] = err.Error()
	}
	writeJSON(w, http.StatusOK, answer)
}

// Pass calls the My API for the caller, at path with the request's {name}
// values filled in, sends their body on, and answers with what it answered.
// The My API decides what the person may do: a wrong current password, an
// account without one, a session that is not theirs.
func (a *Account) Pass(method, path string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.pass(w, r, method, fillPath(path, r))
	})
}

// fillPath puts the request's path values in, escaped: "/sessions/{id}".
func fillPath(path string, r *http.Request) string {
	for {
		start := strings.Index(path, "{")
		end := strings.Index(path, "}")
		if start < 0 || end < start {
			return path
		}
		path = path[:start] + url.PathEscape(r.PathValue(path[start+1:end])) + path[end+1:]
	}
}

func (a *Account) pass(w http.ResponseWriter, r *http.Request, method, path string) {
	var body io.Reader
	switch {
	case r.ContentLength != 0 && method != http.MethodGet:
		body = http.MaxBytesReader(w, r.Body, 64*1024)
	case method == http.MethodDelete && path == "/me":
		// An account with no password has nothing to send, but the My API
		// takes JSON here.
		body = strings.NewReader("{}")
	}
	res, ok := a.call(w, r, method, path, body)
	if !ok {
		return
	}
	defer res.Body.Close()

	if kind := res.Header.Get("Content-Type"); kind != "" {
		w.Header().Set("Content-Type", kind)
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(res.StatusCode)
	_, _ = io.Copy(w, res.Body)
}

// Sessions lists where the person is signed in, marking as current the one
// the caller's token was issued in (its sid): the My API marks one only for
// IAM's own account app. The app can then keep "sign out" off its own.
func (a *Account) Sessions(w http.ResponseWriter, r *http.Request) {
	res, ok := a.call(w, r, http.MethodGet, "/sessions", nil)
	if !ok {
		return
	}
	defer res.Body.Close()

	var answer struct {
		Sessions []map[string]any `json:"sessions"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(res.Body).Decode(&answer) != nil {
		writeJSON(w, http.StatusBadGateway, problem{Error: "my_api_failed", Detail: "the My API answered " + res.Status})
		return
	}
	sid := CallerOf(r.Context()).SessionID
	for _, session := range answer.Sessions {
		session["current"] = sid != "" && session["id"] == sid
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, answer)
}

// call sends one request to the My API for the caller, with their token
// exchanged for one for it; on a failure it has answered already.
func (a *Account) call(w http.ResponseWriter, r *http.Request, method, path string, body io.Reader) (*http.Response, bool) {
	token, err := a.exchange(r.Context(), CallerOf(r.Context()).Token)
	var refused *exchangeRefused
	switch {
	case errors.As(err, &refused) && (refused.Code == "invalid_request" || refused.Code == "invalid_grant"):
		// The caller's token passed this API's checks but IAM no longer takes
		// it: signed out, a new password, the account blocked. A 401 tells the
		// app to refresh, or sign in again.
		unauthorized(w, "invalid_token", "IAM no longer takes this access token")
		return nil, false
	case err != nil:
		writeJSON(w, http.StatusBadGateway, problem{Error: "exchange_failed", Detail: err.Error()})
		return nil, false
	}

	req, err := http.NewRequestWithContext(r.Context(), method, a.cfg.MyAPIURL+"/api/v1/my"+path, body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, problem{Error: "server_error", Detail: err.Error()})
		return nil, false
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := a.client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, problem{Error: "my_api_unreachable", Detail: err.Error()})
		return nil, false
	}
	return res, true
}

// exchangeRefused is IAM's OAuth error for an exchange it refused.
type exchangeRefused struct{ Code, Description string }

func (e *exchangeRefused) Error() string {
	return "IAM refused the exchange: " + e.Code + ": " + e.Description
}

// exchange trades the caller's token for one for the My API (RFC 8693),
// authenticated as this API's own client. IAM allows it only by a rule an
// administrator made (APIs → My API → Token exchange), and the token it
// issues holds only the scopes the caller's token held under the same names
// (my.read, my.write), acts for the same person and ends with their token.
// golang.org/x/oauth2 has no token exchange, so it is one form post.
func (a *Account) exchange(ctx context.Context, subjectToken string) (string, error) {
	var endpoints struct {
		Token string `json:"token_endpoint"`
	}
	if err := a.provider.Claims(&endpoints); err != nil {
		return "", err
	}
	form := url.Values{
		"grant_type":         {"urn:ietf:params:oauth:grant-type:token-exchange"},
		"subject_token":      {subjectToken},
		"subject_token_type": {"urn:ietf:params:oauth:token-type:access_token"},
		"resource":           {myAPIIdentifier},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoints.Token, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(url.QueryEscape(a.cfg.ClientID), url.QueryEscape(a.cfg.ClientSecret))
	res, err := a.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	var answer struct {
		AccessToken      string `json:"access_token"`
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if err := json.NewDecoder(res.Body).Decode(&answer); err != nil {
		return "", err
	}
	if res.StatusCode != http.StatusOK || answer.AccessToken == "" {
		return "", &exchangeRefused{Code: answer.Error, Description: answer.ErrorDescription}
	}
	return answer.AccessToken, nil
}
