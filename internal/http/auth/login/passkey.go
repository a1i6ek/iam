package login

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/signedin"
)

func (h *Handler) BeginPasskey(c *gin.Context) {
	var req passkeyStartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a passkey sign-in failed")
		return
	}

	offer, err := h.signin.BeginPasskeySignIn(c.Request.Context(), req.Request)
	if err != nil {
		h.fail(c, err, "starting a passkey sign-in failed")
		return
	}

	c.JSON(http.StatusOK, offer)
}

// FinishPasskey signs in with the passkey's answer, and answers as a password
// sign-in does: a cookie, and where to go next.
func (h *Handler) FinishPasskey(c *gin.Context) {
	var req passkeyFinishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a passkey answer failed")
		return
	}

	result, err := h.signin.FinishPasskeySignIn(c.Request.Context(), req.Handle, req.Response, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "checking a passkey failed")
		return
	}

	h.signedIn(c, result.Request, result)
}
