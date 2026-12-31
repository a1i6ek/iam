package oauth

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

const RefreshAccountBlocked = "the account is blocked"

func (s *Service) refresh(ctx context.Context, app *model.Application, p TokenParams) (*TokenResponse, error) {
	if p.RefreshToken == "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidRequest, "refresh_token is required")
	}

	from := authreq.Client{IP: p.From.IP, UserAgent: p.From.UserAgent}
	now := s.now()
	old, err := s.findRefreshToken(ctx, p.RefreshToken)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the refresh token is not valid")
	case err != nil:
		return nil, err
	}

	if old.ApplicationID != app.ID {
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the refresh token was issued to another client")
	}

	var again string
	if !old.Live(model.HashSecret(p.RefreshToken)) {
		// A block ended the family: its holder has proved whose account it
		// is, so it is told why (authreq.CannotSignIn), and its app can say
		// so instead of only asking for a sign-in that will be refused.
		user, err := s.store.User(ctx, old.UserID)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return nil, err
		}
		if err == nil && user.IsBlocked {
			return nil, authreq.OAuthError(authreq.ErrInvalidGrant, RefreshAccountBlocked)
		}

		if again, err = s.retried(old, p.RefreshToken, now); err != nil {
			return nil, err
		}
		if again == "" {
			return nil, s.replayed(ctx, old, app, user, from, now)
		}
	}

	if old.EndsAt != nil && !now.Before(*old.EndsAt) {
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the sign-in has lasted as long as the organisation's single sign-on allows; sign in again")
	}
	if !now.Before(old.ExpiresAt) {
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the refresh token has expired: it was not used for too long")
	}

	// A flow that has come to require a second factor since the family began
	// ends a family that never passed one, a retry included: the person signs
	// in again, and nothing is revoked meanwhile.
	flow, err := s.store.EffectiveLoginFlow(ctx, app)
	if err != nil {
		return nil, err
	}
	if flow.RequireSecondFactor && !model.ProvedSecondFactor(old.Methods) {
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the application now requires a second factor; sign in again")
	}

	original := strings.Fields(old.Scope)
	scopes := original
	if p.Scope != "" {
		scopes = strings.Fields(p.Scope)
		for _, scope := range scopes {
			if !slices.Contains(original, scope) {
				return nil, authreq.OAuthError(authreq.ErrInvalidScope, "a refresh can only narrow the original scope; "+scope+" was not granted")
			}
		}
	}

	user, err := s.store.User(ctx, old.UserID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the user no longer exists")
	}
	if err != nil {
		return nil, err
	}

	if old.SessionID != nil && again == "" {
		if err := s.renewSession(ctx, *old.SessionID, now); err != nil {
			return nil, err
		}
	}

	return s.issue(ctx, authreq.Grant{
		App:      app,
		User:     user,
		Scopes:   scopes,
		Audience: old.Resource,
		AuthTime: old.AuthenticatedAt,
		Methods:  old.Methods,
		Session:  old.SessionID,
		Replaces: old,

		SSOConnection: old.SSOConnectionID,
		EndsAt:        old.EndsAt,

		Again:   again,
		Refusal: authreq.ErrInvalidGrant,

		Presented: p.RefreshToken,
		From:      from,
	})
}

// newRefreshToken starts a family with its first token, or gives the family
// the grant refreshes its next one.
func (s *Service) newRefreshToken(ctx context.Context, g authreq.Grant, scope string) (string, error) {
	now := s.now()

	token, err := s.mintRefreshToken(*g.Family)
	if err != nil {
		return "", err
	}

	if old := g.Replaces; old != nil {
		replaced, err := s.replacedNow(old.ID, g.Presented, token, now)
		if err != nil {
			return "", err
		}

		next := *old
		next.TokenHash, next.Scope, next.Replaced = model.HashSecret(token), scope, old.Remember(replaced)
		next.Ends(lastsUntil(now, g.App))
		return s.rotated(ctx, g, token, s.store.RotateRefreshToken(ctx, old, &next))
	}

	family := &model.RefreshToken{
		Base:            model.Base{ID: *g.Family},
		TokenHash:       model.HashSecret(token),
		ApplicationID:   g.App.ID,
		UserID:          g.User.ID,
		CodeID:          g.CodeID,
		SessionID:       g.Session,
		SSOConnectionID: g.SSOConnection,
		EndsAt:          g.EndsAt,
		Scope:           scope,
		Resource:        g.Audience,
		AuthenticatedAt: g.AuthTime,
		Methods:         g.Methods,
	}
	family.Ends(lastsUntil(now, g.App))
	return token, s.store.CreateRefreshToken(ctx, family)
}

// rotated is the token a use is answered with: the one it made or, when
// another request with the same token was first, what that one was given.
func (s *Service) rotated(ctx context.Context, g authreq.Grant, token string, err error) (string, error) {
	if !errors.Is(err, store.ErrAlreadyUsed) {
		return token, err
	}

	now := s.now()
	current, err := s.store.RefreshToken(ctx, g.Replaces.ID)
	if errors.Is(err, store.ErrNotFound) {
		return "", authreq.OAuthError(authreq.ErrInvalidGrant, "the refresh token is not valid")
	}
	if err != nil {
		return "", err
	}
	again, err := s.retried(current, g.Presented, now)
	if err != nil || again != "" {
		return again, err
	}
	return "", s.replayed(ctx, current, g.App, g.User, g.From, now)
}

// retried is what a replaced token is answered with when it comes within the
// grace: the family's live token, reached through each token that replaced
// the last. "" when there is none, which makes it a replay.
func (s *Service) retried(family *model.RefreshToken, token string, now time.Time) (string, error) {
	if !family.Usable(now) {
		return "", nil
	}

	for range model.MaxReplacedTokens {
		replaced, ok := family.ReplacedBy(model.HashSecret(token), now)
		if !ok {
			return "", nil
		}
		next, err := s.sealer.OpenHeldBy(token, replacedWhere(family.ID), replaced.Next)
		if err != nil {
			return "", err
		}
		if token = string(next); family.Live(model.HashSecret(token)) {
			return token, nil
		}
	}

	return "", nil
}

// replayed answers a replaced token presented again: one of the two that
// presented it is not the client, so the whole family goes, the thief's copy
// with it. The one that ends the family is written down.
func (s *Service) replayed(ctx context.Context, family *model.RefreshToken, app *model.Application, user *model.User, from authreq.Client, now time.Time) error {
	ended, err := s.store.RevokeRefreshFamily(ctx, family.ID, now)
	if err != nil {
		return err
	}
	if ended && user != nil {
		s.authreq.Record(ctx, user, user.Identifier(), "user.refresh_token_replayed", from, map[string]any{"application": app.Name})
	}

	return authreq.OAuthError(authreq.ErrInvalidGrant, "the refresh token has been revoked")
}

func (s *Service) renewSession(ctx context.Context, id uuid.UUID, now time.Time) error {
	record, err := s.store.UserSession(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = s.store.RenewUserSession(ctx, record, now)
	return err
}

// lastsUntil is when a refresh token issued now ends unused: the application's
// idle lifetime from now. A family has no fixed end, so one in use goes on until
// it is revoked: rotation and reuse detection still hold each token to one use.
// Only a single sign-on connection sets one (RefreshToken.EndsAt).
func lastsUntil(now time.Time, app *model.Application) time.Time {
	return now.Add(time.Duration(app.RefreshTokenIdleLifetime) * time.Second)
}
