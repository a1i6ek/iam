package login

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/session"
	"github.com/a1i6ek/iam/internal/http/signedin"
	"github.com/a1i6ek/iam/internal/http/validate"
)

// ForgotPassword sends a reset link. It answers the same whether or not the
// address has an account.
func (h *Handler) ForgotPassword(c *gin.Context) {
	var req forgotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a password reset request failed")
		return
	}

	if err := h.signin.ForgotPassword(c.Request.Context(), req.Email, req.Request, req.Language, signedin.Client(c)); err != nil {
		h.fail(c, err, "starting a password reset failed")
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"status": "sent"})
}

func (h *Handler) CheckReset(c *gin.Context) {
	err := h.signin.CheckReset(c.Request.Context(), c.Query("token"))
	if err != nil && !errors.Is(err, authreq.ErrResetInvalid) {
		h.fail(c, err, "checking a reset link failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"valid": err == nil})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req resetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a password reset failed")
		return
	}

	if err := h.signin.ResetPassword(c.Request.Context(), req.Token, req.Password, signedin.Client(c)); err != nil {
		h.fail(c, err, "resetting a password failed")
		return
	}

	session.ClearUser(c, h.secure)

	c.JSON(http.StatusOK, gin.H{"status": "reset"})
}

func (h *Handler) VerifyEmail(c *gin.Context) {
	var req verifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := validate.Struct(req); err != nil {
		respond.Failure(c, h.log, err, "validating an email verification failed")
		return
	}

	current, err := h.signin.SessionFor(c.Request.Context(), session.UserToken(c))
	if err != nil {
		h.fail(c, err, "loading the user session failed")
		return
	}

	if err := h.signin.VerifyEmail(c.Request.Context(), req.Token, req.Password, current, signedin.Client(c)); err != nil {
		h.fail(c, err, "verifying an email failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "verified"})
}
