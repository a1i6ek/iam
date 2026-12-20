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

// Pass calls the My API at path for the caller, with their body, and answers
// with what it answered.
func (a *Account) Pass(method, path string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.pass(w, r, method, path)
	})
}

// PassSession ends one of the person's sessions.
func (a *Account) PassSession() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.pass(w, r, http.MethodDelete, "/sessions/"+url.PathEscape(r.PathValue("id")))
	})
}

func (a *Account) pass(w http.ResponseWriter, r *http.Request, method, path string) {
	token, err := a.exchange(r.Context(), CallerOf(r.Context()).Token)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, problem{Error: "exchange_failed", Detail: err.Error()})
		return
	}

	var body io.Reader
	if method == http.MethodPatch || method == http.MethodPost {
		body = http.MaxBytesReader(w, r.Body, 64*1024)
	}
	req, err := http.NewRequestWithContext(r.Context(), method, a.cfg.MyAPIURL+"/api/v1/my"+path, body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, problem{Error: "server_error", Detail: err.Error()})
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := a.client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, problem{Error: "my_api_unreachable", Detail: err.Error()})
		return
	}
	defer res.Body.Close()

	w.Header().Set("Content-Type", res.Header.Get("Content-Type"))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(res.StatusCode)
	_, _ = io.Copy(w, res.Body)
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
		return "", errors.New("IAM refused the exchange: " + answer.Error + ": " + answer.ErrorDescription)
	}
	return answer.AccessToken, nil
}
