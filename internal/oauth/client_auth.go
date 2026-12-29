package oauth

import (
	"context"
	"errors"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

type ClientAuth struct {
	ID        string
	Secret    string
	Assertion string
	Method    model.AuthMethod
	// Endpoint is the path the client called, which an assertion's aud may
	// name.
	Endpoint string
	// Origin is the browser's Origin header, "" from anything else: held to the
	// application's allowed origins.
	Origin string
}

func (s *Service) authenticate(ctx context.Context, auth ClientAuth) (*model.Application, error) {
	if auth.ID == "" && auth.Method == model.AuthPrivateKeyJWT {
		auth.ID = assertedClient(auth.Assertion)
	}
	if auth.ID == "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidClient, "client authentication is required")
	}

	app, err := s.store.ApplicationByClientID(ctx, auth.ID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, authreq.OAuthError(authreq.ErrInvalidClient, "unknown client")
	}
	if err != nil {
		return nil, err
	}

	registered := app.TokenAuthMethod
	switch {
	case registered == model.AuthNone && auth.Method != model.AuthNone:
		return nil, authreq.OAuthError(authreq.ErrInvalidClient, "this is a public client: send client_id alone, with no secret")
	case registered != model.AuthNone && auth.Method != registered:
		return nil, authreq.OAuthError(authreq.ErrInvalidClient, "this client authenticates with "+string(registered))
	case registered == model.AuthPrivateKeyJWT:
		if err := s.verifyAssertion(ctx, app, auth.Assertion, auth.Endpoint); err != nil {
			return nil, err
		}
	case registered != model.AuthNone && !app.CheckSecret(auth.Secret, s.now()):
		return nil, authreq.OAuthError(authreq.ErrInvalidClient, "client authentication failed")
	}

	if !app.IsEnabled {
		return nil, authreq.OAuthError(authreq.ErrUnauthorizedClient, "the application is disabled")
	}

	// Checked once the client has proved itself, so the answer says nothing
	// about a client to anyone who has not.
	if auth.Origin != "" && !app.AllowsOrigin(auth.Origin) {
		if app.Profile == model.ProfileMachine {
			return nil, authreq.OAuthError(authreq.ErrInvalidClient, "a server's credentials are never used from a browser: call the token endpoint from the server")
		}
		return nil, authreq.OAuthError(authreq.ErrInvalidClient, "this application does not take requests from "+auth.Origin+": add it to the application's allowed origins")
	}

	return app, nil
}
