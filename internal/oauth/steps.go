package oauth

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/signin"
	"github.com/a1i6ek/iam/internal/store"
)

const (
	ErrConsentRequired     = "consent_required"
	ErrInteractionRequired = "interaction_required"
)

func (s *Service) stepBefore(ctx context.Context, req *model.AuthorizationRequest, user *model.User) (string, error) {
	flow, err := s.store.EffectiveLoginFlow(ctx, req.Application)
	if err != nil {
		return "", err
	}

	needed, err := s.agreementsNeeded(ctx, flow, user)
	if err != nil {
		return "", err
	}
	if needed {
		return authreq.PageAgreements, nil
	}

	if flow.Offers(model.StepConsent) && !isMyApplication(req) {
		if req.ForceConsent {
			return authreq.PageConsent, nil
		}

		consent, err := s.store.Consent(ctx, user.ID, req.ApplicationID)
		switch {
		case errors.Is(err, store.ErrNotFound):
			return authreq.PageConsent, nil
		case err != nil:
			return "", err
		case !consent.Covers(strings.Fields(req.Scope)):
			return authreq.PageConsent, nil
		}
	}

	return "", nil
}

func isMyApplication(req *model.AuthorizationRequest) bool {
	return req.Application != nil && req.Application.ClientID == model.MyClientID
}

func (s *Service) agreementsNeeded(ctx context.Context, flow *model.LoginFlow, user *model.User) (bool, error) {
	if !flow.Offers(model.StepTerms) {
		return false, nil
	}

	organization, err := s.store.Organization(ctx)
	if err != nil {
		return false, err
	}

	return !organization.AgreementsAccepted(user.AgreementsAcceptedAt), nil
}

func silentRefusal(page string) (code, description string) {
	switch page {
	case authreq.PageConsent:
		return ErrConsentRequired, "the user has not allowed this application what it asks for"
	case authreq.PageSecondFactor:
		return ErrInteractionRequired, "the application requires a second factor this session has not passed"
	default:
		return ErrInteractionRequired, "the user has to accept the terms before signing in"
	}
}

type RequestedScope struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	API         string `json:"api,omitempty"`
}

type ConsentPage struct {
	Application authreq.PublicApplication `json:"application"`
	Scopes      []RequestedScope          `json:"scopes"`
}

func (s *Service) ConsentFor(ctx context.Context, handle string, session *signin.Session) (*ConsentPage, error) {
	if !session.InBrowser() {
		return nil, authreq.ErrBrowserRequired
	}

	req, err := s.pendingFor(ctx, handle, session)
	if err != nil {
		return nil, err
	}

	return s.describeRequest(ctx, req.Application, req.Scope, req.Resource)
}

func (s *Service) describeRequest(ctx context.Context, app *model.Application, scope, audience string) (*ConsentPage, error) {
	page := &ConsentPage{Application: authreq.NewPublicApplication(app), Scopes: []RequestedScope{}}

	var api *model.API
	if audience != "" {
		found, err := s.store.APIByIdentifier(ctx, audience)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return nil, err
		}
		api = found
	}

	for _, name := range strings.Fields(scope) {
		requested := RequestedScope{Name: name}
		if api != nil && !slices.Contains(model.Scopes, name) {
			requested.API = api.Name
			if index := slices.IndexFunc(api.Scopes, func(one model.APIScope) bool { return one.Name == name }); index >= 0 {
				requested.Description = api.Scopes[index].Description
			}
		}
		page.Scopes = append(page.Scopes, requested)
	}

	return page, nil
}

func (s *Service) AnswerConsent(ctx context.Context, handle string, session *signin.Session, allow bool, client authreq.Client) (string, error) {
	if !session.InBrowser() {
		return "", authreq.ErrBrowserRequired
	}

	req, err := s.pendingFor(ctx, handle, session)
	if err != nil {
		return "", err
	}

	next, err := s.answerConsent(ctx, req, session, allow, client)
	if err != nil {
		return "", err
	}

	return s.location(req, handle, next), nil
}

func (s *Service) answerConsent(ctx context.Context, req *model.AuthorizationRequest, session *signin.Session, allow bool, client authreq.Client) (conclusion, error) {
	details := map[string]any{"application": req.Application.Name, "scope": req.Scope}

	if !allow {
		s.authreq.Record(ctx, session.User, session.User.Identifier(), "user.consent_denied", client, details)
		return s.refuse(ctx, req, "the user did not allow the application")
	}

	if err := s.store.AllowScopes(ctx, session.User.ID, req.ApplicationID, strings.Fields(req.Scope)); err != nil {
		return conclusion{}, err
	}
	if req.ForceConsent {
		if err := s.store.ConsentAsked(ctx, req); err != nil {
			return conclusion{}, err
		}
	}

	s.authreq.Record(ctx, session.User, session.User.Identifier(), "user.consent_given", client, details)

	return s.conclude(ctx, req, session.User, &session.Record, req.BoundNatively)
}

func (s *Service) AnswerAgreements(ctx context.Context, handle string, session *signin.Session, accept bool, client authreq.Client) (string, error) {
	if !session.InBrowser() {
		return "", authreq.ErrBrowserRequired
	}

	req, err := s.pendingFor(ctx, handle, session)
	if err != nil {
		return "", err
	}

	next, err := s.answerAgreements(ctx, req, session, accept, client)
	if err != nil {
		return "", err
	}

	return s.location(req, handle, next), nil
}

func (s *Service) answerAgreements(ctx context.Context, req *model.AuthorizationRequest, session *signin.Session, accept bool, client authreq.Client) (conclusion, error) {
	if !accept {
		s.authreq.Record(ctx, session.User, session.User.Identifier(), "user.agreements_declined", client, nil)
		return s.refuse(ctx, req, "the user did not accept the terms")
	}

	if err := s.store.AcceptAgreements(ctx, session.User, s.now()); err != nil {
		return conclusion{}, err
	}

	s.authreq.Record(ctx, session.User, session.User.Identifier(), "user.agreements_accepted", client, nil)

	return s.conclude(ctx, req, session.User, &session.Record, req.BoundNatively)
}

func (s *Service) pendingFor(ctx context.Context, handle string, session *signin.Session) (*model.AuthorizationRequest, error) {
	req, err := s.authreq.Pending(ctx, handle)
	if err != nil {
		return nil, err
	}
	if req.SessionID == nil || req.BoundNatively || *req.SessionID != session.Record.ID {
		return nil, authreq.ErrRequestExpired
	}

	return req, nil
}

func (s *Service) refuse(ctx context.Context, req *model.AuthorizationRequest, description string) (conclusion, error) {
	if err := s.store.CompleteAuthorizationRequest(ctx, req, s.now()); errors.Is(err, store.ErrAlreadyUsed) {
		return conclusion{}, authreq.ErrRequestExpired
	} else if err != nil {
		return conclusion{}, err
	}

	return refused(authreq.ErrAccessDenied, description), nil
}

func (s *Service) stepPage(page, handle string) string {
	return authreq.WithQuery(s.signInURL+page, url.Values{"request": {handle}})
}
