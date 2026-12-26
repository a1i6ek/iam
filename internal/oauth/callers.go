package oauth

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/signin"
	"github.com/a1i6ek/iam/internal/store"
)

var ErrTokenRefused = errors.New("oidc: the access token is not accepted by this API")

type AdminCaller struct {
	Application *model.Application
	Permissions []string
}

func (s *Service) AdminCaller(ctx context.Context, token string) (*AdminCaller, error) {
	claims, app, err := s.caller(ctx, token, brand.AdminAPIIdentifier)
	if err != nil {
		return nil, err
	}
	if claims.Subject != claims.ClientID {
		return nil, ErrTokenRefused
	}

	audience, err := s.store.AudienceFor(ctx, app.ID, brand.AdminAPIIdentifier)
	if err != nil {
		return nil, err
	}
	if !audience.Authorized {
		return nil, ErrTokenRefused
	}

	catalog := model.AdminPermissionNames()
	permissions := []string{}
	for scope := range strings.FieldsSeq(claims.Scope) {
		if slices.Contains(audience.Allowed, scope) && slices.Contains(catalog, scope) {
			permissions = append(permissions, scope)
		}
	}

	return &AdminCaller{Application: app, Permissions: permissions}, nil
}

type MyCaller struct {
	Session  *signin.Session
	ClientID string
	Scopes   []string
}

func (s *Service) MyCaller(ctx context.Context, token string) (*MyCaller, error) {
	claims, app, err := s.caller(ctx, token, brand.MyAPIIdentifier)
	if err != nil {
		return nil, err
	}

	// Access and scopes are rechecked on every call, so revoking them applies
	// at once.
	audience, err := s.store.AudienceFor(ctx, app.ID, brand.MyAPIIdentifier)
	if err != nil {
		return nil, err
	}
	if !audience.Authorized {
		return nil, ErrTokenRefused
	}

	id, err := uuid.Parse(claims.Subject)
	if err != nil || claims.Subject == claims.ClientID {
		return nil, ErrTokenRefused
	}

	user, err := s.store.User(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, ErrTokenRefused
	}
	if err != nil {
		return nil, err
	}
	// Able to sign in, and not unlocked: a token was issued to a signed-in user, and
	// the throttle on wrong passwords is on signing in (see SessionFor).
	if !user.CanSignIn() {
		return nil, ErrTokenRefused
	}

	current := &signin.Session{User: user}
	if app.ClientID == model.MyClientID {
		record, err := s.liveSession(ctx, claims.Session, user.ID)
		if err != nil {
			return nil, err
		}
		current.Record = *record
	}

	scopes := []string{}
	for scope := range strings.FieldsSeq(claims.Scope) {
		if (scope == model.ScopeMyRead || scope == model.ScopeMyWrite) && slices.Contains(audience.Allowed, scope) {
			scopes = append(scopes, scope)
		}
	}

	return &MyCaller{Session: current, ClientID: claims.ClientID, Scopes: scopes}, nil
}

func (s *Service) liveSession(ctx context.Context, sid string, user uuid.UUID) (*model.UserSession, error) {
	id, err := uuid.Parse(sid)
	if err != nil {
		return nil, ErrTokenRefused
	}

	record, err := s.store.UserSession(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, ErrTokenRefused
	}
	if err != nil {
		return nil, err
	}
	if record.UserID != user || !record.Active(s.now()) {
		return nil, ErrTokenRefused
	}
	if _, err := s.store.RenewUserSession(ctx, record, s.now()); err != nil {
		return nil, err
	}

	return record, nil
}

func (s *Service) caller(ctx context.Context, token string, audience string) (*accessClaims, *model.Application, error) {
	claims, _, err := s.verifyAccessToken(ctx, token)
	if err != nil || !slices.Contains(claims.Audience, audience) {
		return nil, nil, ErrTokenRefused
	}

	app, err := s.store.ApplicationByClientID(ctx, claims.ClientID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil, ErrTokenRefused
	}
	if err != nil {
		return nil, nil, err
	}
	if !app.IsEnabled {
		return nil, nil, ErrTokenRefused
	}

	return claims, app, nil
}
