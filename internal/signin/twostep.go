package signin

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/crypto/recovery"
	"github.com/a1i6ek/iam/internal/crypto/totp"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

var codeAMR = []string{model.AMROneTimeCode}

const (
	MethodAuthenticator = "totp"
	MethodPasskey       = "passkey"
	MethodRecoveryCode  = "recovery_code"

	userRecoveryPurpose = "user recovery code"

	// maxPasskeys is plenty for a person's devices, and keeps the list a
	// sign-in sends small.
	maxPasskeys = 10
)

var (
	ErrSecondFactorInvalid = authreq.NewProblem("second_factor_invalid")
	ErrSecondFactorExpired = authreq.NewProblem("second_factor_expired")
	ErrTwoStepNotOffered   = authreq.NewProblem("two_step_not_offered")
	ErrAuthenticatorExists = authreq.NewProblem("authenticator_exists")
	ErrPasskeyLimit        = authreq.NewProblem("passkey_limit")
	ErrPasskeyRefused      = authreq.NewProblem("passkey_refused")
	// ErrSecondFactorRequired refuses a code for an application whose flow
	// requires a second factor the session has not passed.
	ErrSecondFactorRequired = authreq.NewProblem("second_factor_required")
)

// SecondFactorChallenge is what the second-factor page offers. The handle
// that names the sign-in is never in it: it travels in a cookie.
type SecondFactorChallenge struct {
	Methods   []string  `json:"methods"`
	ExpiresAt time.Time `json:"expires_at"`
	// StepUp is a signed-in person asked for a second factor in the session
	// they have, for an application that requires one.
	StepUp bool `json:"step_up"`
	// Application is the application the sign-in is for when no
	// authorization request names it: a device being allowed.
	Application *authreq.PublicApplication `json:"application,omitempty"`
	// Enrol is a person without a second factor signing in to an application
	// that requires one: Methods are what they may set up, and setting one up
	// finishes the sign-in.
	Enrol bool `json:"enrol"`
	// Passkey is the request for navigator.credentials.get, when the user
	// has a passkey.
	Passkey *protocol.PublicKeyCredentialRequestOptions `json:"passkey,omitempty"`
}

type SecondFactorAnswer struct {
	Code    string
	Passkey []byte
}

type TwoStepStatus struct {
	// Offered is whether factors may be added here; one already on can always
	// be removed.
	Offered bool `json:"offered"`
	Enabled bool `json:"enabled"`
	// AsksPassword is whether removing a factor asks for the password: only
	// an account that has one.
	AsksPassword      bool         `json:"asks_password"`
	Authenticator     *FactorInfo  `json:"authenticator"`
	Passkeys          []FactorInfo `json:"passkeys"`
	RecoveryCodesLeft int          `json:"recovery_codes_left"`
}

type FactorInfo struct {
	ID         string     `json:"id"`
	Label      string     `json:"label"`
	AddedAt    time.Time  `json:"added_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

type AuthenticatorSetup struct {
	Secret string `json:"secret"`
	URI    string `json:"uri"`
}

func (s *Service) holdForSecondFactor(ctx context.Context, user *model.User, request string, methods []string) (*SignInResult, error) {
	return s.Hold(ctx, user, request, methods, nil)
}

// SSOHeld is the single sign-on a held sign-in came through: the connection, the
// address its provider sent and, for a first link to the account, who the
// provider says it is.
type SSOHeld struct {
	Connection  uuid.UUID
	Email       string
	LinkSubject string
}

func (s *Service) Hold(ctx context.Context, user *model.User, request string, methods []string, through *SSOHeld) (*SignInResult, error) {
	has, err := s.store.HasUserFactor(ctx, user.ID)
	if err != nil || !has {
		return nil, err
	}

	return s.keepWaiting(ctx, user, request, methods, through)
}

func (s *Service) holdForEnrolment(ctx context.Context, user *model.User, request string, methods []string, through *SSOHeld, client authreq.Client) (*SignInResult, error) {
	if !user.IsEmailVerified {
		if err := s.SendVerification(ctx, user, request, client); err != nil {
			return nil, err
		}
		s.authreq.Record(ctx, user, user.Identifier(), "user.login_blocked", client, map[string]any{"reason": "email not verified"})

		return nil, authreq.ErrEmailNotVerified
	}

	return s.keepWaiting(ctx, user, request, methods, through)
}

func (s *Service) keepWaiting(ctx context.Context, user *model.User, request string, methods []string, through *SSOHeld) (*SignInResult, error) {
	handle, hash, err := model.NewSecret()
	if err != nil {
		return nil, err
	}

	pending := model.PendingSignIn{
		HandleHash: hash,
		UserID:     user.ID,
		Request:    request,
		Methods:    methods,
		ExpiresAt:  s.now().Add(model.PendingSignInLifetime),
	}
	if through != nil {
		pending.SSOConnectionID = &through.Connection
		pending.SSOEmail = through.Email
		pending.LinkSubject = through.LinkSubject
	}
	if err := s.store.CreatePendingSignIn(ctx, &pending); err != nil {
		return nil, err
	}

	return &SignInResult{SecondFactorHandle: handle, Request: request}, nil
}

// HoldStepUp sends a signed-in browser to pass a second factor in the
// session it has, or to set one up there when the account has none, for an
// application whose flow requires one. held gets the handle for the
// browser's cookie. An account without a factor at an unproved address signs
// in again instead, which sends the verification email first.
func (s *Service) HoldStepUp(ctx context.Context, request string, session *Session, held *string) (string, error) {
	has, err := s.store.HasUserFactor(ctx, session.User.ID)
	if err != nil {
		return "", err
	}
	if !has && !session.User.IsEmailVerified {
		return authreq.WithQuery(s.signInURL+authreq.PageLogin, url.Values{"request": {request}}), nil
	}

	handle, err := s.WaitForStepUp(ctx, session, request, nil, nil)
	if err != nil {
		return "", err
	}
	*held = handle

	return authreq.WithQuery(s.signInURL+authreq.PageSecondFactor, url.Values{"request": {request}}), nil
}

func (s *Service) denyLeftDevice(ctx context.Context, pending *model.PendingSignIn, client authreq.Client) error {
	if pending.DeviceAuthorizationID == nil {
		return nil
	}

	device := &model.DeviceAuthorization{Base: model.Base{ID: *pending.DeviceAuthorizationID}}
	denied, err := s.store.AnswerDevice(ctx, device, false, pending.UserID, nil, s.now())
	if err != nil || !denied {
		return err
	}

	s.authreq.Record(ctx, pending.User, pending.User.Identifier(), "user.device_denied", client, map[string]any{"step_up": "left"})

	return nil
}

func (s *Service) WaitForStepUp(ctx context.Context, session *Session, request string, app, device *uuid.UUID) (string, error) {
	handle, hash, err := model.NewSecret()
	if err != nil {
		return "", err
	}

	pending := model.PendingSignIn{
		HandleHash:            hash,
		UserID:                session.User.ID,
		Request:               request,
		Methods:               session.Record.Methods,
		StepUpSessionID:       &session.Record.ID,
		ApplicationID:         app,
		DeviceAuthorizationID: device,
		ExpiresAt:             s.now().Add(model.PendingSignInLifetime),
	}
	if err := s.store.CreatePendingSignIn(ctx, &pending); err != nil {
		return "", err
	}

	return handle, nil
}

// LeaveSignIn gives up a waiting sign-in ("Not now") and says where the
// browser goes: back to the application with access_denied when it is for an
// authorization request, else the account page. The waiting sign-in and the
// request are each taken by one conditional UPDATE, so leaving cannot be
// repeated, nor race a second factor answered or set up at the same time.
func (s *Service) LeaveSignIn(ctx context.Context, handle string, current *Session, client authreq.Client) (string, error) {
	pending, err := s.signInFor(ctx, handle, current)
	if err != nil {
		return "", err
	}

	used, err := s.store.ConsumePendingSignIn(ctx, pending, s.now())
	if err != nil {
		return "", err
	}
	if !used {
		return "", ErrSecondFactorExpired
	}

	if pending.Request == "" {
		if err := s.denyLeftDevice(ctx, pending, client); err != nil {
			return "", err
		}
		return s.signInURL + "/", nil
	}

	req, err := s.authreq.Pending(ctx, pending.Request)
	if errors.Is(err, authreq.ErrRequestExpired) {
		return s.signInURL + "/", nil
	}
	if err != nil {
		return "", err
	}
	if err := s.store.CompleteAuthorizationRequest(ctx, req, s.now()); errors.Is(err, store.ErrAlreadyUsed) {
		return "", ErrSecondFactorExpired
	} else if err != nil {
		return "", err
	}

	s.authreq.Record(ctx, pending.User, pending.User.Identifier(), "user.second_factor_declined", client,
		map[string]any{"application": req.Application.Name})

	return s.authreq.RedirectError(req.RedirectURI, req.State, authreq.ErrAccessDenied, "the person did not continue with two-step verification"), nil
}

func (s *Service) SecondFactorFor(ctx context.Context, handle string) (*SecondFactorChallenge, error) {
	pending, err := s.waitingSignIn(ctx, handle)
	if err != nil {
		return nil, err
	}

	factors, err := s.confirmedFactors(ctx, pending.UserID)
	if err != nil {
		return nil, err
	}

	challenge := &SecondFactorChallenge{Methods: []string{}, ExpiresAt: pending.ExpiresAt, StepUp: pending.StepUpSessionID != nil}

	// With no authorization request to name it, the application is the one
	// the waiting sign-in names (a device being allowed).
	if pending.Request == "" && pending.ApplicationID != nil {
		app, err := s.store.Application(ctx, *pending.ApplicationID)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return nil, err
		}
		if app != nil && err == nil {
			public := authreq.NewPublicApplication(app)
			challenge.Application = &public
		}
	}

	if len(factors) == 0 {
		challenge.Enrol = true
		challenge.Methods = append(challenge.Methods, MethodAuthenticator, MethodPasskey)
		return challenge, nil
	}

	if slices.ContainsFunc(factors, isAuthenticator) {
		challenge.Methods = append(challenge.Methods, MethodAuthenticator)
	}

	credentials, err := s.passkeyCredentials(factors)
	if err != nil {
		return nil, err
	}
	if len(credentials) > 0 {
		assertion, ceremony, err := s.webauthn.BeginLogin(passkeyUser{pending.User, credentials},
			webauthn.WithUserVerification(protocol.VerificationPreferred))
		if err != nil {
			return nil, err
		}
		encoded, err := json.Marshal(ceremony)
		if err != nil {
			return nil, err
		}
		if err := s.store.OfferPasskey(ctx, pending, string(encoded)); err != nil {
			return nil, err
		}

		challenge.Methods = append(challenge.Methods, MethodPasskey)
		challenge.Passkey = &assertion.Response
	}

	challenge.Methods = append(challenge.Methods, MethodRecoveryCode)

	return challenge, nil
}

// SubmitSecondFactor finishes a waiting sign-in with its second factor. Every
// answer counts towards the account's throttle before it is checked, as a
// password does, so guessing codes across many sign-ins is bounded too.
// current is the session the browser's cookie names, nil for none: a step-up
// is finished only in the session it was started for.
func (s *Service) SubmitSecondFactor(ctx context.Context, handle string, current *Session, answer SecondFactorAnswer, client authreq.Client) (*SignInResult, error) {
	pending, err := s.signInFor(ctx, handle, current)
	if err != nil {
		return nil, err
	}
	stepUp := pending.StepUpSessionID != nil

	user := pending.User
	now := s.now()
	if !user.CanSignIn() {
		return nil, authreq.CannotSignIn(user, authreq.ErrInvalidCredentials)
	}

	keys := s.keysFor(user.Identifier(), client)
	allowed, err := s.reserve(ctx, keys)
	if err != nil {
		return nil, err
	}
	if !allowed {
		s.authreq.Record(ctx, user, user.Identifier(), "user.second_factor_failed", client, map[string]any{"reason": "throttled"})
		return nil, authreq.ErrInvalidCredentials
	}

	method, proved, err := s.checkSecondFactor(ctx, user, pending, answer)
	if err != nil {
		return nil, err
	}
	if method == "" {
		s.authreq.Record(ctx, user, user.Identifier(), "user.second_factor_failed", client, nil)
		return nil, ErrSecondFactorInvalid
	}

	used, err := s.store.ConsumePendingSignIn(ctx, pending, now)
	if err != nil {
		return nil, err
	}
	if !used {
		return nil, ErrSecondFactorExpired
	}

	if err := s.succeeded(ctx, keys); err != nil {
		return nil, err
	}

	flow, err := s.flowOf(ctx, pending)
	if err != nil {
		return nil, err
	}
	if err := s.Admit(ctx, user, flow, pending.Request, client); err != nil {
		return nil, err
	}

	if stepUp {
		return s.stepUp(ctx, current, pending.Request, proved, method, client)
	}

	through, err := s.heldThrough(ctx, pending)
	if err != nil {
		return nil, err
	}
	if err := s.linkHeld(ctx, user, pending, through, client); err != nil {
		return nil, err
	}

	methods := model.WithSecondFactor(pending.Methods, proved...)
	return s.openSession(ctx, user, flow, pending.Request, methods, through, client, "user.login")
}

// stepUp adds a second factor to the session the browser has, under a new
// token: a cookie seen before the factor is worth nothing after it. The
// session keeps its id, so nothing issued in it ends, and its expiry, so a
// step-up never makes it last longer. The new cookie is kept as the old one
// was: past the browser's closing only if the session's was.
func (s *Service) stepUp(ctx context.Context, current *Session, request string, proved []string, method string, client authreq.Client) (*SignInResult, error) {
	token, hash, err := model.NewSecret()
	if err != nil {
		return nil, err
	}

	record := current.Record
	stepped, err := s.store.StepUpUserSession(ctx, &record, hash, model.WithSecondFactor(record.Methods, proved...), s.now())
	if err != nil {
		return nil, err
	}
	if !stepped {
		return nil, ErrSecondFactorExpired
	}

	s.authreq.Record(ctx, current.User, current.User.Identifier(), "user.step_up", client, map[string]any{"method": method})

	return &SignInResult{Session: &Session{Record: record, User: current.User}, Token: token, Request: request, Remember: record.RememberMe}, nil
}

// signInFor is the waiting sign-in the handle names, as the browser that
// holds current may finish it. A step-up's cookie alone upgrades nothing: the
// browser must still hold the session it was for, as the same person.
func (s *Service) signInFor(ctx context.Context, handle string, current *Session) (*model.PendingSignIn, error) {
	pending, err := s.waitingSignIn(ctx, handle)
	if err != nil {
		return nil, err
	}

	if pending.StepUpSessionID != nil &&
		(current == nil || current.Record.ID != *pending.StepUpSessionID || current.User.ID != pending.UserID) {
		return nil, ErrSecondFactorExpired
	}

	return pending, nil
}

func (s *Service) waitingSignIn(ctx context.Context, handle string) (*model.PendingSignIn, error) {
	if handle == "" {
		return nil, ErrSecondFactorExpired
	}

	pending, err := s.store.PendingSignInByHash(ctx, model.HashSecret(handle))
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, ErrSecondFactorExpired
	case err != nil:
		return nil, err
	case !pending.Usable(s.now()) || pending.User == nil:
		return nil, ErrSecondFactorExpired
	}

	return pending, nil
}

func (s *Service) checkSecondFactor(ctx context.Context, user *model.User, pending *model.PendingSignIn, answer SecondFactorAnswer) (string, []string, error) {
	now := s.now()

	if len(answer.Passkey) > 0 {
		proved, err := s.checkPasskey(ctx, user, pending, answer.Passkey, now)
		if err != nil || proved == nil {
			return "", nil, err
		}
		return MethodPasskey, proved, nil
	}

	if recovery.Is(answer.Code) {
		ok, err := s.store.ConsumeUserRecoveryCode(ctx, user.ID, recovery.Hash(s.sealer, userRecoveryPurpose, answer.Code), now)
		if err != nil || !ok {
			return "", nil, err
		}
		return MethodRecoveryCode, codeAMR, nil
	}

	factors, err := s.confirmedFactors(ctx, user.ID)
	if err != nil {
		return "", nil, err
	}

	for _, factor := range factors {
		if !isAuthenticator(factor) {
			continue
		}

		seed, err := s.unseal(factor.ID, factor.Secret)
		if err != nil {
			return "", nil, err
		}

		step, ok := totp.Verify(string(seed), answer.Code, now, factor.UsedStep(totp.Period))
		if !ok {
			continue
		}

		claimed, err := s.store.ClaimUserFactorStep(ctx, factor.ID, time.Unix(step*int64(totp.Period/time.Second), 0))
		if err != nil || !claimed {
			return "", nil, err
		}
		return MethodAuthenticator, codeAMR, nil
	}

	return "", nil, nil
}

// heldThrough is the connection a held sign-in came through, nil for any other
// way in. It is asked again whether it may sign the address in: an
// administrator may have turned it off meanwhile, or taken the domain away,
// because its provider can no longer be trusted.
func (s *Service) heldThrough(ctx context.Context, pending *model.PendingSignIn) (*model.SSOConnection, error) {
	if pending.SSOConnectionID == nil {
		return nil, nil
	}

	connection, err := s.store.SSOConnection(ctx, *pending.SSOConnectionID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, ErrSecondFactorExpired
	}
	if err != nil {
		return nil, err
	}

	proved, err := s.SSOProvedFor(ctx, connection, pending.SSOEmail)
	if err != nil {
		return nil, err
	}
	if !connection.IsEnabled || !proved {
		return nil, ErrSecondFactorExpired
	}

	return connection, nil
}

func (s *Service) linkHeld(ctx context.Context, user *model.User, pending *model.PendingSignIn, connection *model.SSOConnection, client authreq.Client) error {
	if connection == nil || pending.LinkSubject == "" {
		return nil
	}

	now := s.now()
	identity := &model.SSOIdentity{
		UserID: user.ID, ConnectionID: connection.ID, Subject: pending.LinkSubject,
		Email: pending.SSOEmail, LastLoginAt: &now,
	}

	// Two waiting links racing: the first made it, which is what this one
	// would have made.
	if err := s.LinkSSOIdentity(ctx, user, connection.Name, identity, true, client); err != nil && !errors.Is(err, store.ErrDuplicate) {
		return err
	}

	return nil
}
