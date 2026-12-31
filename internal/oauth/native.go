package oauth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/signin"
	"github.com/a1i6ek/iam/internal/store"
)

// Native sign-in: a first-party app signs people in from its own screens. It
// starts an authorization request as /oauth2/authorize would, drives the same
// sign-in steps over JSON, and is handed the authorization code instead of being
// redirected with it; the code is exchanged at the token endpoint with the PKCE
// verifier, as any other.

var ErrNativeSignInOff = authreq.NewProblem("native_sign_in_off")

type NativeRequest struct {
	Handle      string
	Application *model.Application
	ExpiresAt   time.Time
}

func (s *Service) StartNative(ctx context.Context, p AuthorizeParams, proof Attestation) (*NativeRequest, error) {
	if p.Repeated != "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidRequest, p.Repeated+" is repeated")
	}
	if p.RequestURI != "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidRequest, "request_uri: a native sign-in sends its parameters here, not pushed first")
	}
	if problem := p.oversized(); problem != "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidRequest, problem)
	}
	if p.ResponseType == "" {
		p.ResponseType = "code"
	}

	app, err := s.nativeApplication(ctx, p.ClientID)
	if err != nil {
		return nil, err
	}

	if problem := s.redirectProblem(app, p); problem != "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidRequest, problem)
	}

	code, description, err := s.requestProblem(ctx, app, p)
	if err != nil {
		return nil, err
	}
	if code != "" {
		return nil, authreq.OAuthError(code, description)
	}

	if err := s.attestNative(ctx, app, proof); err != nil {
		return nil, err
	}

	handle, hash, err := model.NewSecret()
	if err != nil {
		return nil, err
	}

	now := s.now()
	req := &model.AuthorizationRequest{
		HandleHash:          hash,
		ApplicationID:       app.ID,
		RedirectURI:         p.RedirectURI,
		Scope:               strings.Join(strings.Fields(p.Scope), " "),
		State:               p.State,
		Nonce:               p.Nonce,
		CodeChallenge:       p.CodeChallenge,
		CodeChallengeMethod: p.CodeChallengeMethod,
		Resource:            p.Resource,
		LoginHint:           p.LoginHint,
		Native:              true,
		ExpiresAt:           now.Add(model.AuthorizationRequestLifetime),
	}

	if err := s.store.CreateAuthorizationRequest(ctx, req); err != nil {
		return nil, err
	}

	return &NativeRequest{Handle: handle, Application: app, ExpiresAt: req.ExpiresAt}, nil
}

type NativeStatus string

const (
	NativeAuthorized NativeStatus = "authorized"
	NativeAgreements NativeStatus = "agreements"
	NativeConsent    NativeStatus = "consent"
	NativeRefused    NativeStatus = "refused"
)

type NativeStep struct {
	Status NativeStatus
	Code   string
	State  string
	Issuer string

	Error            string
	ErrorDescription string

	Consent    *ConsentPage
	Agreements *Agreements
}

type Agreements struct {
	TermsURL   string
	PrivacyURL string
}

func (s *Service) NativePending(ctx context.Context, handle string) (*model.AuthorizationRequest, error) {
	req, err := s.authreq.Pending(ctx, handle)
	if err != nil {
		return nil, err
	}
	if !req.Native || !req.Application.NativeSignIn {
		return nil, ErrNativeSignInOff
	}

	return req, nil
}

func (s *Service) ContinueNative(ctx context.Context, handle string, session *signin.Session) (*NativeStep, error) {
	req, err := s.NativePending(ctx, handle)
	if err != nil {
		return nil, err
	}

	next, err := s.conclude(ctx, req, session.User, &session.Record, true)
	if err != nil {
		return nil, err
	}

	return s.nativeStep(ctx, req, next)
}

func (s *Service) AnswerNativeConsent(ctx context.Context, handle string, allow bool, client authreq.Client) (*NativeStep, error) {
	req, session, err := s.nativeBound(ctx, handle)
	if err != nil {
		return nil, err
	}

	next, err := s.answerConsent(ctx, req, session, allow, client)
	if err != nil {
		return nil, err
	}

	return s.nativeStep(ctx, req, next)
}

func (s *Service) AnswerNativeAgreements(ctx context.Context, handle string, accept bool, client authreq.Client) (*NativeStep, error) {
	req, session, err := s.nativeBound(ctx, handle)
	if err != nil {
		return nil, err
	}

	next, err := s.answerAgreements(ctx, req, session, accept, client)
	if err != nil {
		return nil, err
	}

	return s.nativeStep(ctx, req, next)
}

// nativeBound is the request and the session it waits for, for a caller with
// nothing but the handle: only a session this API made, for whoever proved
// themselves here. One a browser bound is that browser's to answer, or anyone
// could start a sign-in, have another person finish it in a browser, and take
// the code.
func (s *Service) nativeBound(ctx context.Context, handle string) (*model.AuthorizationRequest, *signin.Session, error) {
	req, err := s.NativePending(ctx, handle)
	if err != nil {
		return nil, nil, err
	}
	if req.SessionID == nil || !req.BoundNatively {
		return nil, nil, authreq.ErrRequestExpired
	}

	record, err := s.store.UserSession(ctx, *req.SessionID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, nil, authreq.ErrRequestExpired
	case err != nil:
		return nil, nil, err
	case !record.Active(s.now()):
		return nil, nil, authreq.ErrRequestExpired
	}

	user, err := s.store.User(ctx, record.UserID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, nil, authreq.ErrRequestExpired
	case err != nil:
		return nil, nil, err
	case !user.CanSignIn():
		return nil, nil, authreq.ErrRequestExpired
	}

	return req, &signin.Session{Record: *record, User: user}, nil
}

func (s *Service) nativeStep(ctx context.Context, req *model.AuthorizationRequest, next conclusion) (*NativeStep, error) {
	switch {
	case next.ErrorPage != "":
		return &NativeStep{Status: NativeRefused, Error: authreq.ErrInvalidRequest,
			ErrorDescription: "redirect_uri is no longer registered for this application"}, nil
	case next.Refused != nil:
		return &NativeStep{Status: NativeRefused, State: req.State, Issuer: s.issuer,
			Error: next.Refused.Code, ErrorDescription: next.Refused.Description}, nil
	case next.Page == authreq.PageConsent:
		page, err := s.describeRequest(ctx, req.Application, req.Scope, req.Resource)
		if err != nil {
			return nil, err
		}
		return &NativeStep{Status: NativeConsent, Consent: page}, nil
	case next.Page != "":
		organization, err := s.store.Organization(ctx)
		if err != nil {
			return nil, err
		}
		return &NativeStep{Status: NativeAgreements, Agreements: &Agreements{
			TermsURL: organization.TermsURL, PrivacyURL: organization.PrivacyURL,
		}}, nil
	}

	return &NativeStep{Status: NativeAuthorized, Code: next.Code, State: req.State, Issuer: s.issuer}, nil
}
