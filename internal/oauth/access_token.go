package oauth

import (
	"context"
	"encoding/json"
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

// TokenTypeBearer is the only kind of access token this server issues: whoever
// holds it may use it until it expires or is revoked.
const TokenTypeBearer = "Bearer"

type accessClaims struct {
	Issuer   string      `json:"iss"`
	Subject  string      `json:"sub"`
	Audience []string    `json:"aud"`
	ClientID string      `json:"client_id"`
	Scope    string      `json:"scope"`
	IssuedAt json.Number `json:"iat"`
	Expiry   json.Number `json:"exp"`
	JTI      string      `json:"jti"`
	Session  string      `json:"sid"`
	Family   string      `json:"fid"`

	ExchangedFrom   []string `json:"exchanged_from"`
	SubjectClientID string   `json:"subject_client_id"`
}

func (c accessClaims) issued() (time.Time, error) {
	iat, err := c.IssuedAt.Int64()
	if err != nil {
		return time.Time{}, err
	}
	second := time.Unix(iat, 0)

	id, err := uuid.Parse(c.JTI)
	if err != nil || id.Version() != 7 {
		return second, nil
	}
	sec, nsec := id.Time().UnixTime()
	precise := time.Unix(sec, nsec)
	if precise.Before(second) || !precise.Before(second.Add(time.Second)) {
		return second, nil
	}
	return precise, nil
}

func (c accessClaims) revocationKeys() []string {
	keys := []string{model.RevokedToken(c.JTI)}
	if id, err := uuid.Parse(c.Session); err == nil {
		keys = append(keys, model.RevokedSession(id))
	}
	if id, err := uuid.Parse(c.Family); err == nil {
		keys = append(keys, model.RevokedFamily(id))
	}
	if user, err := uuid.Parse(c.Subject); err == nil && c.Subject != c.ClientID && c.Subject != c.SubjectClientID {
		keys = append(keys, model.RevokedGrant(user, c.ClientID), model.RevokedUser(user))
		if c.SubjectClientID != "" {
			keys = append(keys, model.RevokedGrant(user, c.SubjectClientID))
		}
	}
	for _, jti := range c.ExchangedFrom {
		keys = append(keys, model.RevokedToken(jti))
	}
	return keys
}

func (s *Service) verifyAccessToken(ctx context.Context, token string) (*accessClaims, map[string]any, error) {
	var raw map[string]any
	header, err := jose.Verify(token, s.keys.Lookup(ctx), &raw)
	if err != nil || header.Type != "at+jwt" {
		return nil, nil, jose.ErrInvalid
	}

	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, nil, err
	}

	var claims accessClaims
	if err := json.Unmarshal(encoded, &claims); err != nil {
		return nil, nil, jose.ErrInvalid
	}

	exp, err := claims.Expiry.Int64()
	if err != nil || claims.Issuer != s.issuer || s.now().Unix() >= exp {
		return nil, nil, jose.ErrInvalid
	}
	// A token bound to a key (cnf) was issued before DPoP was removed. Its key
	// can no longer be checked, and taking it as a bearer token would undo what
	// it promised, so it is refused until it expires.
	if _, bound := raw["cnf"]; bound {
		return nil, nil, jose.ErrInvalid
	}

	issued, err := claims.issued()
	if err != nil {
		return nil, nil, jose.ErrInvalid
	}
	revoked, err := s.store.AccessTokenRevoked(ctx, claims.revocationKeys(), issued)
	if err != nil {
		return nil, nil, err
	}
	if revoked {
		return nil, nil, jose.ErrInvalid
	}

	return &claims, raw, nil
}

func (s *Service) UserInfo(ctx context.Context, accessToken string) (map[string]any, error) {
	if accessToken == "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidToken, "an access token is required")
	}

	claims, _, err := s.verifyAccessToken(ctx, accessToken)
	if err != nil {
		return nil, authreq.OAuthError(authreq.ErrInvalidToken, "the access token is invalid or has expired")
	}

	scopes := strings.Fields(claims.Scope)
	if !slices.Contains(scopes, model.ScopeOpenID) {
		return nil, authreq.OAuthError(authreq.ErrInsufficientScope, "the access token was not granted the openid scope")
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, authreq.OAuthError(authreq.ErrInvalidToken, "the access token is not for a user")
	}

	app, err := s.store.ApplicationByClientID(ctx, claims.ClientID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, authreq.OAuthError(authreq.ErrInvalidToken, "the application no longer exists")
	}
	if err != nil {
		return nil, err
	}

	user, err := s.store.User(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, authreq.OAuthError(authreq.ErrInvalidToken, "the user no longer exists")
	}
	if err != nil {
		return nil, err
	}

	evaluated, err := s.evaluate(ctx, app, user, scopes, "")
	if err != nil {
		return nil, err
	}
	if !evaluated.Issued || evaluated.IDToken == nil {
		return nil, authreq.OAuthError(authreq.ErrInvalidToken, evaluated.Reason)
	}

	info := evaluated.IDToken
	for _, claim := range []string{"iss", "aud", "iat", "exp"} {
		delete(info, claim)
	}

	return info, nil
}

func scopeOf(claims map[string]any) string {
	scope, _ := claims["scope"].(string)
	return scope
}
