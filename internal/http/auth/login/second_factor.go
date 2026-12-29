package login

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/session"
	"github.com/a1i6ek/iam/internal/http/signedin"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/signin"
)

// SecondFactor is what the second-factor page offers for the sign-in the
// browser's cookie names.
func (h *Handler) SecondFactor(c *gin.Context) {
	challenge, err := h.signin.SecondFactorFor(c.Request.Context(), session.SecondFactor(c))
	if err != nil {
		h.fail(c, err, "loading a second-factor challenge failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"second_factor": challenge})
}

// SubmitSecondFactor finishes a waiting sign-in, and answers as the sign-in
// itself does: a cookie, and where to go next.
func (h *Handler) SubmitSecondFactor(c *gin.Context) {
	var req secondFactorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a second factor failed")
		return
	}

	ctx := c.Request.Context()
	current, err := h.signin.SessionFor(ctx, session.UserToken(c))
	if err != nil {
		h.fail(c, err, "loading the user session failed")
		return
	}

	result, err := h.signin.SubmitSecondFactor(ctx, session.SecondFactor(c), current, signin.SecondFactorAnswer{
		Code:    req.Code,
		Passkey: req.Passkey,
	}, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "checking a second factor failed")
		return
	}

	session.ClearSecondFactor(c, h.secure)
	h.signedIn(c, result.Request, result)
}

func (h *Handler) BeginEnrolAuthenticator(c *gin.Context) {
	current, ok := h.waitingBrowser(c)
	if !ok {
		return
	}

	setup, err := h.signin.BeginEnrolAuthenticator(c.Request.Context(), session.SecondFactor(c), current, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "starting an authenticator while signing in failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"authenticator": setup})
}

func (h *Handler) EnrolAuthenticator(c *gin.Context) {
	var req enrolAuthenticatorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating an authenticator code failed")
		return
	}

	current, ok := h.waitingBrowser(c)
	if !ok {
		return
	}

	result, err := h.signin.EnrolAuthenticator(c.Request.Context(), session.SecondFactor(c), current, req.Code, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "setting up an authenticator while signing in failed")
		return
	}

	session.ClearSecondFactor(c, h.secure)
	h.signedIn(c, result.Request, result)
}

func (h *Handler) BeginEnrolPasskey(c *gin.Context) {
	current, ok := h.waitingBrowser(c)
	if !ok {
		return
	}

	options, err := h.signin.BeginEnrolPasskey(c.Request.Context(), session.SecondFactor(c), current, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "starting a passkey while signing in failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"passkey": options})
}

func (h *Handler) EnrolPasskey(c *gin.Context) {
	var req enrolPasskeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a passkey failed")
		return
	}

	current, ok := h.waitingBrowser(c)
	if !ok {
		return
	}

	result, err := h.signin.EnrolPasskey(c.Request.Context(), session.SecondFactor(c), current, req.Label, req.Response, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "adding a passkey while signing in failed")
		return
	}

	session.ClearSecondFactor(c, h.secure)
	h.signedIn(c, result.Request, result)
}

// LeaveSecondFactor gives up the waiting sign-in the browser's cookie names
// ("Not now"), and answers where to go: the application, told access_denied,
// or the account page.
func (h *Handler) LeaveSecondFactor(c *gin.Context) {
	current, ok := h.waitingBrowser(c)
	if !ok {
		return
	}

	location, err := h.signin.LeaveSignIn(c.Request.Context(), session.SecondFactor(c), current, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "leaving a sign-in failed")
		return
	}

	session.ClearSecondFactor(c, h.secure)
	c.JSON(http.StatusOK, signedInResponse{RedirectTo: location})
}

// StepUp starts a step-up of the signed-in session for the application a
// device asks for: the cookie names it, and the second-factor page finishes
// it. Nothing is started when the session already meets the flow.
func (h *Handler) StepUp(c *gin.Context) {
	var req stepUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a step-up failed")
		return
	}

	handle, err := h.oauth.StepUpForDevice(c.Request.Context(), req.UserCode, signedin.Session(c), signedin.Client(c))
	if err != nil {
		h.fail(c, err, "starting a step-up failed")
		return
	}
	if handle == "" {
		c.JSON(http.StatusOK, signedInResponse{})
		return
	}

	session.SetSecondFactor(c, handle, time.Now().Add(model.PendingSignInLifetime), h.secure)
	c.JSON(http.StatusOK, signedInResponse{SecondFactor: true})
}

// waitingBrowser refuses a call carrying an application's token, and loads
// the session the browser's cookie names, nil for none.
func (h *Handler) waitingBrowser(c *gin.Context) (*signin.Session, bool) {
	if session.Bearer(c) != "" {
		respond.Fail(c, signedin.Problem(authreq.ErrBrowserRequired))
		return nil, false
	}

	current, err := h.signin.SessionFor(c.Request.Context(), session.UserToken(c))
	if err != nil {
		h.fail(c, err, "loading the user session failed")
		return nil, false
	}

	return current, true
}
