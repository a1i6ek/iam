// Package adminauth signs administrators in and out of the panel, and lets each
// manage their own profile, password and sessions.
package adminauth

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/admin"
	"github.com/a1i6ek/iam/internal/http/audit"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/session"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

var (
	wrongPassword   = respond.Define(http.StatusBadRequest, "admin_wrong_password", respond.Admin)
	avatarInvalid   = respond.Define(http.StatusBadRequest, "admin_avatar_invalid", respond.Admin)
	sessionCurrent  = respond.Define(http.StatusConflict, "admin_session_current", respond.Admin)
	sessionNotFound = respond.Define(http.StatusNotFound, "admin_session_not_found", respond.Admin)
)

const targetType = "admin_user"

type Handler struct {
	auth  *auth.Service
	store *store.Store
	audit audit.Recorder
	log   *slog.Logger

	secure bool
	issuer string
}

type Deps struct {
	Admin         *auth.Service // the administrators' service
	Store         *store.Store
	Audit         audit.Recorder
	Log           *slog.Logger
	SecureCookies bool   // sets the Secure flag on the session cookie
	Issuer        string // the provider's address, where its endpoints answer
}

func New(deps Deps) *Handler {
	return &Handler{auth: deps.Admin, store: deps.Store, audit: deps.Audit, log: deps.Log, secure: deps.SecureCookies, issuer: deps.Issuer}
}

// Login checks the credentials and sets the session cookie.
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

	token, admin, state, err := h.auth.Login(c.Request.Context(), req.Username, req.Password, session.RequestOf(c))
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		// One message for every kind of failure: which usernames exist is not
		// something a sign-in page should reveal.
		respond.Fail(c, wrongCredentials)
		return
	case err != nil:
		respond.Failure(c, h.log, err, "login failed")
		return
	}

	session.Set(c, token, h.secure)

	// A right password with a second step still to go says which step; the
	// administrator is not shown until they are through it.
	if state != auth.StateSignedIn {
		c.JSON(http.StatusOK, gin.H{"next": state})
		return
	}

	h.knownBrowser(c, admin)
	c.JSON(http.StatusOK, gin.H{"admin": newAdminResponse(admin)})
}

func (h *Handler) knownBrowser(c *gin.Context, admin *model.Admin) {
	value, err := h.auth.KnownBrowser(admin)
	if err != nil {
		h.log.Error("marking a known browser failed", "error", err)
		return
	}
	session.SetAdminKnownBrowser(c, value, h.secure)
}

func (h *Handler) State(c *gin.Context) {
	token := session.Token(c)

	_, _, state, err := h.auth.Session(c.Request.Context(), token)
	if err != nil && !errors.Is(err, auth.ErrNoSession) {
		respond.Failure(c, h.log, err, "reading the session failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"state": state, "mfa_required": h.auth.MFARequired(c.Request.Context())})
}

func (h *Handler) VerifyMFA(c *gin.Context) {
	var req codeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	token := session.Token(c)

	var (
		admin *model.Admin
		next  string
		err   error
	)
	switch {
	case len(req.Passkey) > 0:
		admin, next, err = h.auth.VerifySignInWithPasskey(c.Request.Context(), token, req.Passkey, session.RequestOf(c))
	case req.Code != "" && len(req.Code) <= 32:
		admin, next, err = h.auth.VerifySignIn(c.Request.Context(), token, req.Code, session.RequestOf(c))
	default:
		respond.Fail(c, respond.InvalidBody)
		return
	}
	switch {
	case errors.Is(err, auth.ErrNoSession):
		respond.Fail(c, signInExpired)
		return
	case errors.Is(err, auth.ErrInvalidCode):
		respond.Fail(c, signInCodeWrong)
		return
	case err != nil:
		respond.Failure(c, h.log, err, "verifying a second factor failed")
		return
	}

	session.Set(c, next, h.secure)
	h.knownBrowser(c, admin)
	c.JSON(http.StatusOK, gin.H{"admin": newAdminResponse(admin)})
}

func (h *Handler) PasskeyChallenge(c *gin.Context) {
	options, err := h.auth.PasskeyChallenge(c.Request.Context(), session.Token(c))
	switch {
	case errors.Is(err, auth.ErrNoSession):
		respond.Fail(c, signInExpired)
		return
	case errors.Is(err, auth.ErrPasskeyUnknown):
		respond.Fail(c, noPasskeys)
		return
	case err != nil:
		respond.Failure(c, h.log, err, "offering a passkey sign-in failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"passkey": options})
}

// Logout revokes the session and clears the cookie.
func (h *Handler) Logout(c *gin.Context) {
	token := session.Token(c)

	if err := h.auth.Logout(c.Request.Context(), token, session.RequestOf(c)); err != nil {
		h.log.Error("logout failed", "error", err)
	}

	session.Clear(c, h.secure)

	c.JSON(http.StatusOK, gin.H{"status": "signed out"})
}

func (h *Handler) Me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"admin": newAdminResponse(session.Admin(c)),
		// Where the provider answers: the panel shows the addresses built on
		// it (an SSO connection's, a client's token endpoint) before a record
		// that would carry them exists.
		"issuer": h.issuer,
	})
}

func (h *Handler) UpdateMe(c *gin.Context) {
	var req profileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a profile failed")
		return
	}

	admin := session.Admin(c)
	profile := auth.Profile{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		AvatarURL: req.AvatarURL,
	}

	err := h.auth.UpdateProfile(c.Request.Context(), admin, profile, req.CurrentPassword, session.RequestOf(c))
	switch {
	case errors.Is(err, auth.ErrWrongPassword):
		respond.Fail(c, wrongPassword)
		return
	case errors.Is(err, store.ErrDuplicate):
		respond.Fail(c, respond.AdminEmailTaken)
		return
	case err != nil:
		respond.Failure(c, h.log, err, "updating a profile failed")
		return
	}

	h.audit.Record(c, "admin.profile_updated", targetType, admin.ID.String())

	c.JSON(http.StatusOK, gin.H{"admin": newAdminResponse(admin)})
}

func (h *Handler) ChangePassword(c *gin.Context) {
	var req passwordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a password change failed")
		return
	}

	admin := session.Admin(c)

	err := h.auth.ChangePassword(c.Request.Context(), admin, session.ID(c), req.CurrentPassword, req.NewPassword, session.RequestOf(c))
	switch {
	case errors.Is(err, auth.ErrWrongPassword):
		respond.Fail(c, wrongPassword)
		return
	case errors.Is(err, auth.ErrPasswordBreached):
		respond.Fail(c, respond.AdminPasswordBreached)
		return
	case errors.Is(err, model.ErrPasswordTooLong):
		respond.Fail(c, respond.AdminPasswordTooLong)
		return
	case err != nil:
		respond.Failure(c, h.log, err, "changing a password failed")
		return
	}

	h.audit.Record(c, "admin.password_changed", targetType, admin.ID.String())

	c.JSON(http.StatusOK, gin.H{"status": "changed"})
}

func (h *Handler) Sessions(c *gin.Context) {
	sessions, err := h.store.AdminSessionsFor(c.Request.Context(), session.Admin(c).ID, 20)
	if err != nil {
		respond.Failure(c, h.log, err, "listing sessions failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"sessions": newSessionResponses(sessions, session.ID(c))})
}

func (h *Handler) EndSession(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respond.Fail(c, sessionNotFound)
		return
	}

	if id == session.ID(c) {
		respond.Fail(c, sessionCurrent)
		return
	}

	admin := session.Admin(c)
	ended, err := h.store.RevokeOwnAdminSession(c.Request.Context(), admin.ID, id, time.Now())
	if err != nil {
		respond.Failure(c, h.log, err, "ending a session failed")
		return
	}
	if !ended {
		respond.Fail(c, sessionNotFound)
		return
	}

	h.audit.Record(c, "admin.session_ended", targetType, admin.ID.String())
	c.Status(http.StatusNoContent)
}

func (h *Handler) EndOtherSessions(c *gin.Context) {
	admin := session.Admin(c)

	ended, err := h.store.RevokeOtherAdminSessionsFor(c.Request.Context(), admin.ID, session.ID(c), time.Now())
	if err != nil {
		respond.Failure(c, h.log, err, "ending the other sessions failed")
		return
	}

	if ended > 0 {
		h.audit.RecordWith(c, "admin.sessions_ended", targetType, admin.ID.String(), map[string]any{
			"count": ended,
		})
	}

	c.JSON(http.StatusOK, gin.H{"ended": ended})
}
