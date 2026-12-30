package oauth

import (
	"context"
	"errors"
	"maps"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/crypto/jose"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

// Revoke revokes a refresh token and its family, or one access token (RFC
// 7009). An access token is a JWT an API may check on its own, so it is
// refused from then on by this server's endpoints and lives at most its
// lifetime elsewhere. An unknown token still succeeds, as the RFC requires.
func (s *Service) Revoke(ctx context.Context, client ClientAuth, token string) error {
	app, err := s.authenticate(ctx, client)
	if err != nil {
		return err
	}

	if token == "" {
		return authreq.OAuthError(authreq.ErrInvalidRequest, "token is required")
	}

	if claims, _, err := s.verifyAccessToken(ctx, token); err == nil {
		// Another client's token is left alone, and the answer does not
		// say it exists.
		if claims.ClientID != app.ClientID || claims.JTI == "" {
			return nil
		}
		return s.store.RevokeAccessToken(ctx, claims.JTI, s.now())
	}

	refresh, err := s.findRefreshToken(ctx, token)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}

	// Another client's token is left alone, and the answer does not say it
	// exists.
	if refresh.ApplicationID != app.ID {
		return nil
	}

	_, err = s.store.RevokeRefreshFamily(ctx, refresh.ID, s.now())
	return err
}

// Introspect reports whether a token is active (RFC 7662). Only confidential
// clients may ask, and only about their own tokens; any other client's token
// reads as inactive.
func (s *Service) Introspect(ctx context.Context, client ClientAuth, token string) (map[string]any, error) {
	_, answer, err := s.introspect(ctx, client, token)
	return answer, err
}

// IntrospectionJWTType is the typ of a signed introspection answer, and the
// media type a resource server asks for it with (RFC 9701).
const IntrospectionJWTType = "token-introspection+jwt"

// IntrospectAsJWT is Introspect's answer signed by this server (RFC 9701),
// for a resource server that would rather verify the answer than trust the
// connection it came over: addressed to the client that asked, under
// token_introspection.
func (s *Service) IntrospectAsJWT(ctx context.Context, client ClientAuth, token string) (string, error) {
	app, answer, err := s.introspect(ctx, client, token)
	if err != nil {
		return "", err
	}

	// What a resource server that named none expects (RFC 9701 §6).
	key, ok := s.keys.Signing(model.AlgRS256)
	if !ok {
		return "", errors.New("oauth: no signing key for " + model.AlgRS256)
	}
	return jose.Sign(key, IntrospectionJWTType, map[string]any{
		"iss":                 s.issuer,
		"aud":                 app.ClientID,
		"iat":                 s.now().Unix(),
		"token_introspection": answer,
	})
}

func (s *Service) introspect(ctx context.Context, client ClientAuth, token string) (*model.Application, map[string]any, error) {
	app, err := s.authenticate(ctx, client)
	if err != nil {
		return nil, nil, err
	}
	if !app.Confidential() {
		return nil, nil, authreq.OAuthError(authreq.ErrInvalidClient, "introspection needs a confidential client")
	}

	inactive := map[string]any{"active": false}
	if token == "" {
		return app, inactive, nil
	}

	if claims, raw, err := s.verifyAccessToken(ctx, token); err == nil {
		// Another client's token reads as inactive, unless the caller is
		// listed for an API the token is for: the answer carries the
		// subject, scope and roles, so only the API's own backend, named by
		// an administrator, may read them.
		if claims.ClientID != app.ClientID {
			listed, err := s.store.MayIntrospect(ctx, app.ID, claims.Audience)
			if err != nil {
				return nil, nil, err
			}
			if !listed {
				return app, inactive, nil
			}
		}

		// A user turned off, blocked or deleted since is no longer vouched for, as
		// userinfo and the refresh grant already say; a service token's
		// subject is the client itself.
		if claims.Subject != claims.ClientID {
			id, err := uuid.Parse(claims.Subject)
			if err != nil {
				return app, inactive, nil
			}
			user, err := s.store.User(ctx, id)
			if errors.Is(err, store.ErrNotFound) {
				return app, inactive, nil
			}
			if err != nil {
				return nil, nil, err
			}
			if !user.CanSignIn() {
				return app, inactive, nil
			}
		}

		out := map[string]any{"active": true, "token_type": TokenTypeBearer}
		maps.Copy(out, raw)
		return app, out, nil
	}

	refresh, err := s.findRefreshToken(ctx, token)
	if errors.Is(err, store.ErrNotFound) {
		return app, inactive, nil
	}
	if err != nil {
		return nil, nil, err
	}

	if refresh.ApplicationID != app.ID || !refresh.Live(model.HashSecret(token)) || !refresh.Usable(s.now()) {
		return app, inactive, nil
	}

	// A token for a user since turned off or blocked is spent, not live:
	// the refresh grant itself would refuse it, so introspection says so too.
	// Only a user who is gone or off: a database that does not answer is an
	// error the caller can retry, not every token reported dead.
	user, err := s.store.User(ctx, refresh.UserID)
	if errors.Is(err, store.ErrNotFound) {
		return app, inactive, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if !user.CanSignIn() {
		return app, inactive, nil
	}

	return app, map[string]any{
		"active":     true,
		"token_type": "refresh_token",
		"client_id":  app.ClientID,
		"sub":        refresh.UserID.String(),
		"scope":      refresh.Scope,
		"exp":        refresh.ExpiresAt.Unix(),
		"iat":        refresh.UpdatedAt.Unix(),
		"iss":        s.issuer,
	}, nil
}
