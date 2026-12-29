package login

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/signedin"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/signin"
)

func (h *Handler) Start(c *gin.Context) {
	var req startRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a sign-in start failed")
		return
	}

	started, err := h.signin.StartSignIn(c.Request.Context(), signin.Start{
		Request:    req.Request,
		Identifier: req.Identifier,
		Channel:    model.PhoneChannel(req.Channel),
	}, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "starting a sign-in failed")
		return
	}

	c.JSON(http.StatusOK, started)
}

// Code checks the code emailed to an address, signing in to its account or
// making one, and answers as the sign-in itself does: a cookie, and where to
// go next.
func (h *Handler) Code(c *gin.Context) {
	var req codeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a one-time code failed")
		return
	}

	result, err := h.signin.SubmitLoginCode(c.Request.Context(), signin.CodeCompletion{
		Handle:        req.Handle,
		Code:          req.Code,
		AcceptedTerms: req.AcceptTerms,
	}, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "checking a one-time code failed")
		return
	}

	h.signedIn(c, result.Request, result)
}

func (h *Handler) ResendCode(c *gin.Context) {
	var req resendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a resend failed")
		return
	}

	challenge, err := h.signin.ResendLoginCode(c.Request.Context(), req.Handle, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "sending another one-time code failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": challenge})
}

func (h *Handler) PhoneCode(c *gin.Context) {
	var req phoneCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a phone code failed")
		return
	}

	result, err := h.signin.SubmitPhoneCode(c.Request.Context(), signin.PhoneCompletion{
		Handle:        req.Handle,
		Code:          req.Code,
		AcceptedTerms: req.AcceptTerms,
	}, signedin.Client(c))
	if err != nil {
		h.fail(c, err, "checking a phone code failed")
		return
	}

	h.signedIn(c, result.Request, result)
}

func (h *Handler) ResendPhoneCode(c *gin.Context) {
	var req phoneResendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating a phone resend failed")
		return
	}

	challenge, err := h.signin.ResendPhoneCode(c.Request.Context(), req.Handle, model.PhoneChannel(req.Channel), signedin.Client(c))
	if err != nil {
		h.fail(c, err, "sending another phone code failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"phone": challenge})
}
