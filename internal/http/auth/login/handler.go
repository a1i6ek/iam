// Package login is the API the sign-in pages call (the auth site): signing in
// and up, codes, password resets, and the steps a sign-in passes (consent,
// agreements, a device, a step-up).
package login

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/federation"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/session"
	"github.com/a1i6ek/iam/internal/http/signedin"
	"github.com/a1i6ek/iam/internal/http/validate"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/oauth"
	"github.com/a1i6ek/iam/internal/oidc"
	"github.com/a1i6ek/iam/internal/signin"
)

type Handler struct {
	authreq    *authreq.Service
	federation *federation.Service
	oauth      *oauth.Service
	oidc       *oidc.Service
	signin     *signin.Service
	log        *slog.Logger
	secure     bool
}

type Deps struct {
	Requests      *authreq.Service
	SignIn        *signin.Service
	OAuth         *oauth.Service
	OIDC          *oidc.Service
	Federation    *federation.Service
	Log           *slog.Logger
	SecureCookies bool // sets the Secure flag on the session cookie
}

func New(deps Deps) *Handler {
	return &Handler{authreq: deps.Requests, federation: deps.Federation, oauth: deps.OAuth, oidc: deps.OIDC, signin: deps.SignIn, log: deps.Log, secure: deps.SecureCookies}
}

func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a sign-in failed")
		return
	}

	result, err := h.signin.SignIn(c.Request.Context(), req.Email, req.Password, req.Request, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "signing a user in failed")
		return
	}

	h.signedIn(c, req.Request, result)
}

func (h *Handler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a registration failed")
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
	if err != nil {
		h.fail(c, err, "registering a user failed")
		return
	}

	h.signedIn(c, req.Request, result)
}

func (h *Handler) signedIn(c *gin.Context, request string, result *signin.SignInResult) {
	if result.ResetToken != "" {
		c.JSON(http.StatusOK, signedInResponse{PasswordChangeRequired: true, ResetToken: result.ResetToken})
		return
	}

	// Held for the user's second factor: the cookie names the sign-in, and
	// the second-factor page finishes it.
	if result.SecondFactorHandle != "" {
		session.SetSecondFactor(c, result.SecondFactorHandle, time.Now().Add(model.PendingSignInLifetime), h.secure)
		c.JSON(http.StatusOK, signedInResponse{SecondFactor: true})
		return
	}

	session.SetUser(c, result.Token, result.Session.Record.ExpiresAt, result.Remember, h.secure)
	session.SetKnownBrowser(c, result.KnownBrowser, h.secure)

	if request == "" {
		c.JSON(http.StatusOK, signedInResponse{RecoveryCodes: result.RecoveryCodes})
		return
	}

	location, err := h.oauth.Continue(c.Request.Context(), request, result.Session)
	if err != nil {
		h.fail(c, err, "continuing a sign-in failed")
		return
	}

	c.JSON(http.StatusOK, signedInResponse{RedirectTo: location, RecoveryCodes: result.RecoveryCodes})
}

func (h *Handler) Me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"user": newMeResponse(signedin.Session(c).User)})
}

func (h *Handler) Logout(c *gin.Context) {
	var req logoutRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			respond.Fail(c, respond.InvalidBody)
			return
		}
	}
	if err := validate.Struct(req); err != nil {
		respond.Failure(c, h.log, err, "validating a logout failed")
		return
	}

	location, signedOut, err := h.oidc.Logout(c.Request.Context(), oidc.LogoutParams{
		ClientID:              req.ClientID,
		PostLogoutRedirectURI: req.PostLogoutRedirectURI,
		State:                 req.State,
		UILocales:             req.UILocales,
		Confirmed:             true,
	}, session.UserToken(c), signedin.Client(c))
	if err != nil {
		h.log.Error("signing a user out failed", "error", err)
		signedOut = true
	}

	if signedOut {
		session.ClearUser(c, h.secure)
	}

	c.JSON(http.StatusOK, gin.H{"status": "signed out", "location": location})
}

// RequireSession requires the browser's session cookie. Only the sign-in
// pages call this API, so an application's token is refused: the steps it
// guards (consent, agreements, a device, a step-up) are the person's own, in
// their browser.
func (h *Handler) RequireSession(c *gin.Context) {
	if session.Bearer(c) != "" {
		respond.Abort(c, signedin.Problem(authreq.ErrBrowserRequired))
		return
	}

	token := session.UserToken(c)

	current, err := h.signin.SessionFor(c.Request.Context(), token)
	if err != nil {
		h.fail(c, err, "loading the user session failed")
		c.Abort()
		return
	}
	if current == nil {
		h.refuseSession(c, token)
		return
	}

	signedin.Set(c, current)
	c.Next()
}

// refuseSession answers a browser whose cookie is no session: that its user
// is blocked, when it was theirs. That is said once, and the cookie cleared,
// or a shared browser could never reach the sign-in page for anybody else.
func (h *Handler) refuseSession(c *gin.Context, token string) {
	blocked, err := h.signin.BlockedSession(c.Request.Context(), token)
	if err != nil {
		h.fail(c, err, "checking whether a session's user is blocked failed")
		c.Abort()
		return
	}
	if blocked {
		session.ClearUser(c, h.secure)
		h.fail(c, authreq.ErrAccountBlocked, "")
		c.Abort()
		return
	}

	respond.Abort(c, respond.NotSignedIn)
}

func (h *Handler) fail(c *gin.Context, err error, note string) {
	signedin.Fail(c, h.log, err, note)
}

// Setting up a second factor while signing in, for an application that
// requires one: named by the waiting sign-in's cookie alone, with the
// browser's session for a step-up. Only the person, in their own browser,
// changes how they sign in, so an application's token is refused outright.
