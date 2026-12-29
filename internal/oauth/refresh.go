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

	now := s.now()
	old, err := s.store.RefreshTokenByHash(ctx, model.HashSecret(p.RefreshToken))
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
	if old.RevokedAt != nil {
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

		if again, err = s.retried(ctx, old, now); err != nil {
			return nil, err
		}
		if again == "" {
			// A replaced token presented again: one of the two presenters is
			// not the client. The whole family goes, so the thief's copy dies
			// too.
			if err := s.store.RevokeRefreshFamily(ctx, old.FamilyID, now); err != nil {
				return nil, err
			}
			return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the refresh token has been revoked")
		}
	}

	if !now.Before(old.ExpiresAt) {
		return nil, authreq.OAuthError(authreq.ErrInvalidGrant, "the refresh token has expired")
	}
	if old.Idle(now) && again == "" {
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
		Again:    again,
		Refusal:  authreq.ErrInvalidGrant,
	})
}

func (s *Service) newRefreshToken(ctx context.Context, g authreq.Grant, scope string) (string, error) {
	now := s.now()

	token, hash, err := model.NewSecret()
	if err != nil {
		return "", err
	}

	next := &model.RefreshToken{
		TokenHash:       hash,
		ApplicationID:   g.App.ID,
		UserID:          g.User.ID,
		CodeID:          g.CodeID,
		SessionID:       g.Session,
		Scope:           scope,
		Resource:        g.Audience,
		AuthenticatedAt: g.AuthTime,
		Methods:         g.Methods,
		ExpiresAt:       lastsUntil(now, g.App),
	}
	idle := next.ExpiresAt
	next.IdleExpiresAt = &idle

	if g.Replaces == nil {
		next.FamilyID = *g.Family
		return token, s.store.CreateRefreshToken(ctx, next)
	}

	next.FamilyID = g.Replaces.FamilyID
	next.CodeID = g.Replaces.CodeID

	if next.ID, err = uuid.NewV7(); err != nil {
		return "", err
	}
	sealed, err := s.sealer.SealFor(g.Replaces.SuccessorWhere(), []byte(token))
	if err != nil {
		return "", err
	}

	err = s.store.RotateRefreshToken(ctx, g.Replaces, next, sealed, now)
	if !errors.Is(err, store.ErrAlreadyUsed) {
		return token, err
	}

	// Another request rotated it first: a retry racing the first, which gets
	// what the first got, or the same replay as above.
	current, err := s.store.RefreshToken(ctx, g.Replaces.ID)
	if err != nil {
		return "", err
	}
	again, err := s.retried(ctx, current, now)
	if err != nil || again != "" {
		return again, err
	}
	if err := s.store.RevokeRefreshFamily(ctx, g.Replaces.FamilyID, now); err != nil {
		return "", err
	}
	return "", authreq.OAuthError(authreq.ErrInvalidGrant, "the refresh token has been revoked")
}

const maxRetryHops = 8

// retried is the refresh token a replaced one is answered with when it comes
// within the grace: the token that replaced it, or, if that was itself
// replaced within the grace, its replacement, as long as one is still live.
// "" when there is none, which makes the presentation a replay.
func (s *Service) retried(ctx context.Context, replaced *model.RefreshToken, now time.Time) (string, error) {
	current := replaced
	for range maxRetryHops {
		if !current.InGrace(now) {
			// Read past its grace, a sealed copy is of no more use.
			if len(current.SuccessorSealed) > 0 {
				if err := s.store.ForgetRefreshSuccessor(ctx, current.ID); err != nil {
					return "", err
				}
			}
			return "", nil
		}

		next, err := s.store.RefreshToken(ctx, *current.SuccessorID)
		if errors.Is(err, store.ErrNotFound) {
			return "", nil
		}
		if err != nil {
			return "", err
		}

		if next.Usable(now) {
			plain, err := s.sealer.OpenFor(current.SuccessorWhere(), current.SuccessorSealed)
			if err != nil {
				return "", err
			}
			return string(plain), nil
		}
		current = next
	}

	return "", nil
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
func lastsUntil(now time.Time, app *model.Application) time.Time {
	return now.Add(time.Duration(app.RefreshTokenIdleLifetime) * time.Second)
}
