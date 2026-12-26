// Package native is the native sign-in API: a first-party mobile or desktop app
// signs people in from its own screens, under the login flow the panel gives it,
// and is handed an authorization code to exchange at the token endpoint with its
// PKCE verifier. No cookie is read or written: each call names the sign-in by
// the handle an earlier one answered.
package native

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/federation"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/signedin"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/oauth"
	"github.com/a1i6ek/iam/internal/signin"
)

type Handler struct {
	oauth      *oauth.Service
	signin     *signin.Service
	federation *federation.Service
	log        *slog.Logger
	issuer     string
}

type Deps struct {
	OAuth      *oauth.Service
	SignIn     *signin.Service
	Federation *federation.Service
	Log        *slog.Logger
	Issuer     string
}

func New(deps Deps) *Handler {
	return &Handler{oauth: deps.OAuth, signin: deps.SignIn, federation: deps.Federation, log: deps.Log, issuer: deps.Issuer}
}

func (h *Handler) NoStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.Next()
}

type oauthError struct {
	Error       string `json:"error"`
	Description string `json:"error_description,omitempty"`
}

func (h *Handler) Challenge(c *gin.Context) {
	var req challengeRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.validate() != nil {
		c.JSON(http.StatusBadRequest, oauthError{Error: authreq.ErrInvalidRequest, Description: "the body must be a JSON object with the application's client_id"})
		return
	}

	challenge, err := h.oauth.NativeChallenge(c.Request.Context(), req.ClientID)
	if failure, ok := errors.AsType[*authreq.Error](err); ok {
		c.JSON(failure.Status, oauthError{Error: failure.Code, Description: failure.Description})
		return
	}
	if err != nil {
		respond.Failure(c, h.log, err, "making an attestation challenge failed")
		return
	}

	answer := challengeResponse{Attestation: string(challenge.Mode)}
	if challenge.Challenge != "" {
		answer.Challenge, answer.ExpiresAt = challenge.Challenge, &challenge.ExpiresAt
	}
	c.JSON(http.StatusCreated, answer)
}

func (h *Handler) Start(c *gin.Context) {
	var req startRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, oauthError{Error: authreq.ErrInvalidRequest, Description: "the body must be a JSON object of the authorization request's parameters"})
		return
	}
	if err := req.validate(); err != nil {
		c.JSON(http.StatusBadRequest, oauthError{Error: authreq.ErrInvalidRequest, Description: "a parameter is too long"})
		return
	}

	ctx := c.Request.Context()
	started, err := h.oauth.StartNative(ctx, oauth.AuthorizeParams{
		ClientID:            req.ClientID,
		RedirectURI:         req.RedirectURI,
		ResponseType:        req.ResponseType,
		Scope:               req.Scope,
		State:               req.State,
		Nonce:               req.Nonce,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
		Resource:            req.Resource,
		LoginHint:           req.LoginHint,
	}, oauth.Attestation{
		Challenge:          req.Attestation.Challenge,
		AppleKeyID:         req.Attestation.AppleKeyID,
		AppleAttestation:   req.Attestation.AppleAttestation,
		AppleAssertion:     req.Attestation.AppleAssertion,
		PlayIntegrityToken: req.Attestation.PlayIntegrityToken,
	})
	if failure, ok := errors.AsType[*authreq.Error](err); ok {
		c.JSON(failure.Status, oauthError{Error: failure.Code, Description: failure.Description})
		return
	}
	if err != nil {
		respond.Failure(c, h.log, err, "starting a native sign-in failed")
		return
	}

	options, err := h.signin.LoginOptions(ctx, started.Handle)
	if err != nil {
		respond.Failure(c, h.log, err, "loading a native sign-in's options failed")
		return
	}

	buttons, err := h.federation.OfferedSocial(ctx, options)
	if err != nil {
		respond.Failure(c, h.log, err, "listing social providers failed")
		return
	}
	providers := make([]providerResponse, 0, len(buttons))
	for _, button := range buttons {
		spec, _ := model.SocialSpecFor(model.SocialKind(button.Kind))
		providers = append(providers, providerResponse{
			Slug:       button.Slug,
			Name:       button.Name,
			Kind:       button.Kind,
			AppTokens:  spec.NativeTokens(),
			BrowserURL: h.browserURL(button.Slug, started.Handle),
		})
	}

	c.JSON(http.StatusCreated, startResponse{
		Request:     started.Handle,
		ExpiresAt:   started.ExpiresAt,
		Application: authreq.NewPublicApplication(started.Application),
		Login:       options,
		Providers:   providers,
		AppNonce:    h.federation.AppNonce(started.Handle),
	})
}

// browserURL starts a provider's sign-in in the system browser, which comes
// back to the application's redirect URI with a code like any other.
func (h *Handler) browserURL(slug, request string) string {
	path := strings.Replace(authreq.PathSocialStart, ":slug", url.PathEscape(slug), 1)
	return strings.TrimRight(h.issuer, "/") + path + "?" + url.Values{"request": {request}}.Encode()
}

func (h *Handler) Password(c *gin.Context) {
	var req passwordRequest
	if !h.bind(c, &req, req.validate, "validating a native sign-in failed") || !h.started(c, req.Request) {
		return
	}

	result, err := h.signin.SignIn(c.Request.Context(), req.Email, req.Password, req.Request, signedin.Client(c))
	h.answer(c, result, err, "signing a user in natively failed")
}

func (h *Handler) Register(c *gin.Context) {
	var req registerRequest
	if !h.bind(c, &req, req.validate, "validating a native registration failed") || !h.started(c, req.Request) {
		return
	}

	result, err := h.signin.Register(c.Request.Context(), signin.Registration{
		Request:       req.Request,
		Email:         req.Email,
		Password:      req.Password,
		FirstName:     req.FirstName,
		LastName:      req.LastName,
		AcceptedTerms: req.AcceptTerms,
	}, signedin.Client(c))
	h.answer(c, result, err, "registering a user natively failed")
}

func (h *Handler) StartCode(c *gin.Context) {
	var req codeStartRequest
	if !h.bind(c, &req, req.validate, "validating a native sign-in start failed") || !h.started(c, req.Request) {
		return
	}

	started, err := h.signin.StartSignIn(c.Request.Context(), signin.Start{
		Request:    req.Request,
		Identifier: req.Identifier,
		Channel:    model.PhoneChannel(req.Channel),
	}, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "starting a native sign-in failed")
		return
	}

	c.JSON(http.StatusOK, started)
}

func (h *Handler) EmailCode(c *gin.Context) {
	var req codeRequest
	if !h.bind(c, &req, req.validate, "validating a native emailed code failed") {
		return
	}

	result, err := h.signin.SubmitLoginCode(c.Request.Context(), signin.CodeCompletion{
		Handle:        req.Handle,
		Code:          req.Code,
		AcceptedTerms: req.AcceptTerms,
	}, signedin.Client(c))
	h.answer(c, result, err, "checking a native emailed code failed")
}

func (h *Handler) ResendEmail(c *gin.Context) {
	var req resendRequest
	if !h.bind(c, &req, req.validate, "validating a native resend failed") {
		return
	}

	challenge, err := h.signin.ResendLoginCode(c.Request.Context(), req.Handle, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "sending another native emailed code failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": challenge})
}

func (h *Handler) PhoneCode(c *gin.Context) {
	var req codeRequest
	if !h.bind(c, &req, req.validate, "validating a native phone code failed") {
		return
	}

	result, err := h.signin.SubmitPhoneCode(c.Request.Context(), signin.PhoneCompletion{
		Handle:        req.Handle,
		Code:          req.Code,
		AcceptedTerms: req.AcceptTerms,
	}, signedin.Client(c))
	h.answer(c, result, err, "checking a native phone code failed")
}

func (h *Handler) ResendPhone(c *gin.Context) {
	var req phoneResendRequest
	if !h.bind(c, &req, req.validate, "validating a native phone resend failed") {
		return
	}

	challenge, err := h.signin.ResendPhoneCode(c.Request.Context(), req.Handle, model.PhoneChannel(req.Channel), signedin.Client(c))
	if err != nil {
		h.fail(c, err, "sending another native phone code failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"phone": challenge})
}

func (h *Handler) BeginPasskey(c *gin.Context) {
	var req passkeyStartRequest
	if !h.bind(c, &req, req.validate, "validating a native passkey sign-in failed") || !h.started(c, req.Request) {
		return
	}

	offer, err := h.signin.BeginPasskeySignIn(c.Request.Context(), req.Request)
	if err != nil {
		h.fail(c, err, "starting a native passkey sign-in failed")
		return
	}

	c.JSON(http.StatusOK, offer)
}

func (h *Handler) FinishPasskey(c *gin.Context) {
	var req passkeyFinishRequest
	if !h.bind(c, &req, req.validate, "validating a native passkey answer failed") {
		return
	}

	result, err := h.signin.FinishPasskeySignIn(c.Request.Context(), req.Handle, req.Response, signedin.Client(c))
	h.answer(c, result, err, "checking a native passkey failed")
}

func (h *Handler) AppToken(c *gin.Context) {
	var req appTokenRequest
	if !h.bind(c, &req, req.validate, "validating a provider's app token failed") || !h.started(c, req.Request) {
		return
	}

	result, err := h.federation.SignInWithAppToken(c.Request.Context(), c.Param("slug"), federation.AppToken{
		Request:   req.Request,
		IDToken:   req.IDToken,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}, signedin.Client(c))
	h.answer(c, result, err, "signing in with a provider's app token failed")
}

func (h *Handler) SecondFactorOptions(c *gin.Context) {
	var req secondFactorRequest
	if !h.bind(c, &req, req.validate, "validating a native second factor failed") {
		return
	}

	challenge, err := h.signin.SecondFactorFor(c.Request.Context(), req.SecondFactor)
	if err != nil {
		h.fail(c, err, "loading a native second-factor challenge failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"second_factor": challenge})
}

func (h *Handler) SecondFactor(c *gin.Context) {
	var req secondFactorRequest
	if !h.bind(c, &req, req.validate, "validating a native second factor failed") {
		return
	}

	result, err := h.signin.SubmitSecondFactor(c.Request.Context(), req.SecondFactor, nil, signin.SecondFactorAnswer{
		Code:    req.Code,
		Passkey: req.Passkey,
	}, signedin.Client(c))
	h.answer(c, result, err, "checking a native second factor failed")
}

func (h *Handler) BeginAuthenticator(c *gin.Context) {
	var req secondFactorRequest
	if !h.bind(c, &req, req.validate, "validating a native authenticator failed") {
		return
	}

	setup, err := h.signin.BeginEnrolAuthenticator(c.Request.Context(), req.SecondFactor, nil, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "starting an authenticator natively failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"authenticator": setup})
}

func (h *Handler) ConfirmAuthenticator(c *gin.Context) {
	var req secondFactorRequest
	if !h.bind(c, &req, req.validate, "validating a native authenticator code failed") {
		return
	}

	result, err := h.signin.EnrolAuthenticator(c.Request.Context(), req.SecondFactor, nil, req.Code, signedin.Client(c))
	h.answer(c, result, err, "setting up an authenticator natively failed")
}

func (h *Handler) LeaveSecondFactor(c *gin.Context) {
	var req secondFactorRequest
	if !h.bind(c, &req, req.validate, "validating a native leave failed") {
		return
	}

	if _, err := h.signin.LeaveSignIn(c.Request.Context(), req.SecondFactor, nil, signedin.Client(c)); err != nil {
		h.fail(c, err, "leaving a native sign-in failed")
		return
	}

	c.JSON(http.StatusOK, stepResponse{
		Status:           string(oauth.NativeRefused),
		Error:            authreq.ErrAccessDenied,
		ErrorDescription: "the person did not continue with two-step verification",
	})
}

func (h *Handler) Agreements(c *gin.Context) {
	var req answerRequest
	if !h.bind(c, &req, req.validate, "validating a native agreements answer failed") {
		return
	}

	step, err := h.oauth.AnswerNativeAgreements(c.Request.Context(), req.Request, req.Yes, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "answering native agreements failed")
		return
	}

	c.JSON(http.StatusOK, newStepResponse(step))
}

func (h *Handler) Consent(c *gin.Context) {
	var req answerRequest
	if !h.bind(c, &req, req.validate, "validating a native consent answer failed") {
		return
	}

	step, err := h.oauth.AnswerNativeConsent(c.Request.Context(), req.Request, req.Yes, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "answering native consent failed")
		return
	}

	c.JSON(http.StatusOK, newStepResponse(step))
}

// ForgotPassword sends a reset link. It answers the same whether or not the
// address has an account.
func (h *Handler) ForgotPassword(c *gin.Context) {
	var req forgotRequest
	if !h.bind(c, &req, req.validate, "validating a native password reset failed") || !h.started(c, req.Request) {
		return
	}

	if err := h.signin.ForgotPassword(c.Request.Context(), req.Email, req.Request, req.Language, signedin.Client(c)); err != nil {
		h.fail(c, err, "starting a native password reset failed")
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"status": "sent"})
}

func (h *Handler) bind(c *gin.Context, req any, check func() error, note string) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return false
	}
	if err := check(); err != nil {
		respond.Failure(c, h.log, err, note)
		return false
	}
	return true
}

func (h *Handler) started(c *gin.Context, request string) bool {
	if _, err := h.oauth.NativePending(c.Request.Context(), request); err != nil {
		h.fail(c, err, "loading a native sign-in failed")
		return false
	}
	return true
}

func (h *Handler) answer(c *gin.Context, result *signin.SignInResult, err error, note string) {
	if err != nil {
		h.fail(c, err, note)
		return
	}

	switch {
	case result.ResetToken != "":
		c.JSON(http.StatusOK, stepResponse{Status: statusPasswordChangeRequired, ResetToken: result.ResetToken})
		return
	case result.SecondFactorHandle != "":
		c.JSON(http.StatusOK, stepResponse{Status: statusSecondFactor, SecondFactor: result.SecondFactorHandle})
		return
	}

	step, err := h.oauth.ContinueNative(c.Request.Context(), result.Request, result.Session)
	if err != nil {
		h.fail(c, err, "continuing a native sign-in failed")
		return
	}

	response := newStepResponse(step)
	response.RecoveryCodes = result.RecoveryCodes
	c.JSON(http.StatusOK, response)
}

func (h *Handler) fail(c *gin.Context, err error, note string) {
	signedin.Fail(c, h.log, err, note)
}
