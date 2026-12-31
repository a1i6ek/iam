package oauth

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/crypto/jose"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

const IDTokenType = "JWT"

type TokenParams struct {
	Client       ClientAuth
	GrantType    string
	Code         string
	RedirectURI  string
	CodeVerifier string
	RefreshToken string
	DeviceCode   string
	Scope        string
	Resource     string

	// A token exchange's (RFC 8693 §2.1).
	SubjectToken       string
	SubjectTokenType   string
	ActorToken         string
	ActorTokenType     string
	RequestedTokenType string
	From               Caller
}

// TokenResponse is a successful token response (RFC 6749 section 5.1).
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	// IssuedTokenType is what a token exchange issued (RFC 8693 §2.2.1).
	IssuedTokenType string `json:"issued_token_type,omitempty"`
	TokenType       string `json:"token_type"`
	ExpiresIn       int64  `json:"expires_in"`
	RefreshToken    string `json:"refresh_token,omitempty"`
	IDToken         string `json:"id_token,omitempty"`
	Scope           string `json:"scope"`
}

func (s *Service) Token(ctx context.Context, p TokenParams) (*TokenResponse, error) {
	app, err := s.authenticate(ctx, p.Client)
	if err != nil {
		return nil, err
	}

	// An exchange is allowed by an administrator's rule, not by a grant on
	// the application: the rule names the API and whose tokens.
	exchanging := p.GrantType == model.GrantTokenExchange
	if !exchanging && !slices.Contains(model.GrantTypes, p.GrantType) {
		return nil, authreq.OAuthError(authreq.ErrUnsupportedGrantType, "grant_type must be one of: "+strings.Join(model.GrantTypes, ", "))
	}
	if !exchanging && !slices.Contains(app.GrantTypes, p.GrantType) {
		return nil, authreq.OAuthError(authreq.ErrUnauthorizedClient, "the application does not have the "+p.GrantType+" grant")
	}

	tokens, err := s.grant(ctx, app, p)
	if now := s.now(); err == nil && (app.LastUsedAt == nil || now.Sub(*app.LastUsedAt) >= time.Minute) {
		// Its last use is for people to read: a failure to note it is no
		// reason to refuse the tokens.
		if touchErr := s.store.TouchApplication(ctx, app.ID, now); touchErr != nil {
			s.log.WarnContext(ctx, "noting an application's use failed", "client_id", app.ClientID, "error", touchErr)
		}
	}
	return tokens, err
}

func (s *Service) grant(ctx context.Context, app *model.Application, p TokenParams) (*TokenResponse, error) {
	switch p.GrantType {
	case model.GrantAuthorizationCode:
		return s.exchangeCode(ctx, app, p)
	case model.GrantRefreshToken:
		return s.refresh(ctx, app, p)
	case model.GrantDeviceCode:
		return s.deviceToken(ctx, app, p)
	case model.GrantTokenExchange:
		return s.exchangeToken(ctx, app, p)
	default:
		return s.clientCredentials(ctx, app, p)
	}
}

func (s *Service) exchangeCode(ctx context.Context, app *model.Application, p TokenParams) (*TokenResponse, error) {
	if p.Code == "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidRequest, "code is required")
	}

	now := s.now()
	code, err := s.store.ClaimAuthorizationCode(ctx, model.HashSecret(p.Code), app.ID, now)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the authorization code is not valid")
	case errors.Is(err, store.ErrAlreadyUsed):
		// Found but not claimed: another client's code is left alone so its
		// owner can still spend it; this client's own code presented twice
		// means it leaked, so what the first exchange issued is revoked.
		if code.ApplicationID != app.ID {
			return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the authorization code was issued to another client")
		}
		if err := s.store.RevokeCodeGrant(ctx, code, app.ClientID, now); err != nil {
			return nil, err
		}
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the authorization code has already been used")
	case err != nil:
		return nil, err
	}

	switch {
	case !now.Before(code.ExpiresAt):
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the authorization code has expired")
	case p.RedirectURI != code.RedirectURI:
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "redirect_uri does not match the authorization request")
	case !app.AllowsRedirect(code.RedirectURI):
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "redirect_uri is no longer registered for this application")
	case code.CodeChallenge == "":
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the code was issued without PKCE, which every client uses now")
	case !model.VerifyPKCE(code.CodeChallenge, p.CodeVerifier):
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "code_verifier does not match the code_challenge")
	}

	user, err := s.store.User(ctx, code.UserID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the user no longer exists")
	}
	if err != nil {
		return nil, err
	}

	grant := authreq.Grant{
		App:      app,
		User:     user,
		Scopes:   strings.Fields(code.Scope),
		Audience: code.Resource,
		Nonce:    code.Nonce,
		AuthTime: code.AuthenticatedAt,
		Methods:  code.Methods,
		CodeID:   &code.ID,
		Refusal:  authreq.ErrInvalidGrant,
	}
	// The session the code came from must still be alive, or a code minted just
	// before a password reset would start a fresh refresh-token family for
	// whoever the reset shut out.
	if err := s.grantIn(ctx, &grant, code.SessionID, "the session the code was issued in has ended"); err != nil {
		return nil, err
	}

	response, err := s.issue(ctx, grant)
	if err != nil {
		return nil, err
	}

	// The tokens are already issued and the code spent, so failing here would
	// only lose them; the application is then just not told of the logout.
	if code.SessionID != nil && response.IDToken != "" {
		if err := s.store.RememberSessionApplication(ctx, *code.SessionID, app.ID); err != nil {
			s.log.Error("recording the application a session signed in failed", "error", err)
		}
	}

	return response, nil
}

func (s *Service) clientCredentials(ctx context.Context, app *model.Application, p TokenParams) (*TokenResponse, error) {
	if app.TokenAuthMethod == model.AuthNone {
		return nil, authreq.OAuthError(authreq.ErrUnauthorizedClient, "a public client cannot use client_credentials")
	}
	// A service's token is for one named API (RFC 8707), never a default.
	if p.Resource == "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidTarget, "resource is required: name the API the token is for")
	}

	return s.issue(ctx, authreq.Grant{
		App:      app,
		Scopes:   strings.Fields(p.Scope),
		Audience: p.Resource,
		Refusal:  authreq.ErrUnauthorizedClient,
	})
}

// grantIn puts a grant in the session it was made in, with what a single
// sign-on connection holds that session to; ended is the refusal when the
// session is over. A grant made in none (id nil) is left as it is.
func (s *Service) grantIn(ctx context.Context, grant *authreq.Grant, id *uuid.UUID, ended string) error {
	if id == nil {
		return nil
	}

	session, err := s.store.UserSession(ctx, *id)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return authreq.OAuthError(authreq.ErrInvalidGrant, ended)
	case err != nil:
		return err
	case !session.Active(s.now()):
		return authreq.OAuthError(authreq.ErrInvalidGrant, ended)
	}

	grant.Session, grant.SSOConnection, grant.EndsAt = id, session.SSOConnectionID, session.EndsAt
	return nil
}

func (s *Service) issue(ctx context.Context, g authreq.Grant) (*TokenResponse, error) {
	reached, err := s.reachedThrough(ctx, g.SSOConnection, g.App)
	if err != nil {
		return nil, err
	}
	if !reached {
		return nil, authreq.OAuthError(g.Refusal, ssoOutOfReach)
	}

	evaluated, err := s.evaluate(ctx, g.App, g.User, g.Scopes, g.Audience)
	if err != nil {
		return nil, err
	}
	if !evaluated.Issued {
		return nil, authreq.OAuthError(g.Refusal, evaluated.Reason)
	}

	jti, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	// A refresh token is decided now, so the access token can name the family
	// it belongs to: revoking the family ends it too. An application allowed
	// the grant gets one with every sign-in, so people stay signed in.
	refreshes := g.Again != "" || g.User != nil &&
		(g.Replaces != nil || slices.Contains(g.App.GrantTypes, model.GrantRefreshToken) ||
			slices.Contains(strings.Fields(scopeOf(evaluated.AccessToken)), model.ScopeOfflineAccess))
	switch {
	case g.Replaces != nil:
		g.Family = &g.Replaces.ID
	case refreshes:
		family, err := uuid.NewV7()
		if err != nil {
			return nil, err
		}
		g.Family = &family
	}

	access := evaluated.AccessToken
	access["jti"] = jti.String()
	if g.Session != nil {
		access[claimSession] = g.Session.String()
	}
	if g.Family != nil {
		access[claimFamily] = g.Family.String()
	}
	if g.User != nil {
		access["auth_time"] = g.AuthTime.Unix()
	}

	algorithm, _ := evaluated.AccessTokenHeader["alg"].(string)
	accessKey, ok := s.keys.Signing(algorithm)
	if !ok {
		return nil, errors.New("oidc: no signing key for " + algorithm)
	}

	accessToken, err := jose.Sign(accessKey, "at+jwt", access)
	if err != nil {
		return nil, err
	}

	granted, _ := access["scope"].(string)
	iat, _ := access["iat"].(int64)
	exp, _ := access["exp"].(int64)

	response := &TokenResponse{
		AccessToken: accessToken,
		TokenType:   TokenTypeBearer,
		ExpiresIn:   exp - iat,
		Scope:       granted,
	}

	if evaluated.IDToken != nil {
		id := evaluated.IDToken
		id["auth_time"] = g.AuthTime.Unix()
		if amr := model.AMR(g.Methods); amr != nil {
			id["amr"] = amr
		}
		id["at_hash"] = jose.HalfHash(accessToken)
		id["azp"] = g.App.ClientID
		if g.Nonce != "" {
			id["nonce"] = g.Nonce
		}
		if g.Session != nil {
			id["sid"] = g.Session.String()
		}

		idKey, ok := s.keys.Signing(g.App.IDTokenSigningAlg)
		if !ok {
			return nil, errors.New("oidc: no signing key for " + g.App.IDTokenSigningAlg)
		}

		if response.IDToken, err = jose.Sign(idKey, IDTokenType, id); err != nil {
			return nil, err
		}
	}

	// A refresh always rotates, even if offline_access was narrowed away, so a
	// stolen token cannot be replayed without reaching reuse detection. Other
	// grants get a refresh token with the refresh_token grant or offline_access.
	switch {
	case g.Again != "":
		response.RefreshToken = g.Again
	case refreshes:
		token, err := s.newRefreshToken(ctx, g, granted)
		if err != nil {
			return nil, err
		}
		response.RefreshToken = token
	}

	return response, nil
}

// The claims an access token names what it was issued in by: the browser
// session, and the refresh family. Revoking either ends the token at this
// server's endpoints.
const (
	claimSession = "sid"
	claimFamily  = "fid"
)
