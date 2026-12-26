// Package profile answers a signed-in person about their own account, on the
// My API: their name, address and password, where they are signed in, and
// the applications that can act for them. Signing in is the login package's.
package profile

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/signedin"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/signin"
)

var (
	avatarTooLarge  = respond.Define(http.StatusRequestEntityTooLarge, "avatar_too_large", respond.Public)
	avatarType      = respond.Define(http.StatusUnsupportedMediaType, "avatar_type", respond.Public)
	avatarDimension = respond.Define(http.StatusBadRequest, "avatar_dimensions", respond.Public)
	avatarNotFound  = respond.Define(http.StatusNotFound, "avatar_not_found", respond.Public)
)

type Handler struct {
	signin *signin.Service
	log    *slog.Logger
}

type Deps struct {
	SignIn *signin.Service
	Log    *slog.Logger
}

func New(deps Deps) *Handler {
	return &Handler{signin: deps.SignIn, log: deps.Log}
}

func (h *Handler) Me(c *gin.Context) {
	h.answerUser(c, signedin.Session(c).User)
}

func (h *Handler) answerUser(c *gin.Context, user *model.User) {
	avatar, err := h.signin.AvatarVersion(c.Request.Context(), signedin.Session(c))
	if err != nil {
		respond.Failure(c, h.log, err, "reading an avatar's version failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": newUserResponse(user, avatar)})
}

func (h *Handler) Avatar(c *gin.Context) {
	avatar, err := h.signin.Avatar(c.Request.Context(), signedin.Session(c))
	if err != nil {
		respond.Failure(c, h.log, err, "loading an avatar failed")
		return
	}
	if avatar == nil {
		respond.Fail(c, avatarNotFound)
		return
	}

	respond.Image(c, avatar.ContentType, avatar.Data, avatar.Version, true)
}

func (h *Handler) SetAvatar(c *gin.Context) {
	var req avatarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// A file far over the limit is cut off by the API's body limit before
		// it can be decoded; it is still a picture too large.
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			respond.Fail(c, avatarTooLarge)
			return
		}
		respond.Fail(c, respond.InvalidBody)
		return
	}

	avatar, err := req.avatar()
	if err != nil {
		respond.Failure(c, h.log, err, "reading an avatar failed")
		return
	}

	session := signedin.Session(c)
	if err := h.signin.SetAvatar(c.Request.Context(), session, avatar, signedin.Client(c)); err != nil {
		signedin.Fail(c, h.log, err, "saving an avatar failed")
		return
	}

	h.answerUser(c, session.User)
}

func (h *Handler) RemoveAvatar(c *gin.Context) {
	session := signedin.Session(c)
	if err := h.signin.RemoveAvatar(c.Request.Context(), session, signedin.Client(c)); err != nil {
		signedin.Fail(c, h.log, err, "removing an avatar failed")
		return
	}

	h.answerUser(c, session.User)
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

	user, err := h.signin.UpdateProfile(c.Request.Context(), signedin.Session(c), signin.Profile{
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}, signedin.Client(c))
	if err != nil {
		signedin.Fail(c, h.log, err, "updating a profile failed")
		return
	}

	h.answerUser(c, user)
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

	err := h.signin.ChangePassword(c.Request.Context(), signedin.Session(c), req.CurrentPassword, req.NewPassword, signedin.Client(c))
	if err != nil {
		signedin.Fail(c, h.log, err, "changing a password failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "changed"})
}

func (h *Handler) DeleteMe(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating an account deletion failed")
		return
	}

	session := signedin.Session(c)
	if err := h.signin.DeleteAccount(c.Request.Context(), session, req.CurrentPassword, signedin.Client(c)); err != nil {
		signedin.Fail(c, h.log, err, "asking for an account's deletion failed")
		return
	}

	h.answerUser(c, session.User)
}

func (h *Handler) KeepMe(c *gin.Context) {
	session := signedin.Session(c)
	if err := h.signin.KeepAccount(c.Request.Context(), session, signedin.Client(c)); err != nil {
		signedin.Fail(c, h.log, err, "keeping an account failed")
		return
	}

	h.answerUser(c, session.User)
}

func (h *Handler) ChangeEmail(c *gin.Context) {
	var req emailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating an address change failed")
		return
	}

	if err := h.signin.RequestEmailChange(c.Request.Context(), signedin.Session(c), req.Email, req.CurrentPassword, signedin.Client(c)); err != nil {
		signedin.Fail(c, h.log, err, "starting an address change failed")
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"status": "sent"})
}

func (h *Handler) Sessions(c *gin.Context) {
	sessions, err := h.signin.Sessions(c.Request.Context(), signedin.Session(c))
	if err != nil {
		signedin.Fail(c, h.log, err, "listing sessions failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"sessions": sessions})
}

func (h *Handler) EndSession(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respond.Fail(c, signedin.Problem(signin.ErrNotYours))
		return
	}

	if err := h.signin.EndSession(c.Request.Context(), signedin.Session(c), id, signedin.Client(c)); err != nil {
		signedin.Fail(c, h.log, err, "ending a session failed")
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) EndOtherSessions(c *gin.Context) {
	if err := h.signin.EndOtherSessions(c.Request.Context(), signedin.Session(c), signedin.Client(c)); err != nil {
		signedin.Fail(c, h.log, err, "ending the other sessions failed")
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) Connections(c *gin.Context) {
	connections, err := h.signin.ProviderConnections(c.Request.Context(), signedin.Session(c))
	if err != nil {
		signedin.Fail(c, h.log, err, "listing the providers a user signs in with failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"connections": connections})
}

func (h *Handler) Applications(c *gin.Context) {
	apps, err := h.signin.ConnectedApplications(c.Request.Context(), signedin.Session(c))
	if err != nil {
		signedin.Fail(c, h.log, err, "listing connected applications failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"applications": apps})
}

// Disconnect revokes an application's refresh tokens for the user.
func (h *Handler) Disconnect(c *gin.Context) {
	err := h.signin.DisconnectApplication(c.Request.Context(), signedin.Session(c), c.Param("client_id"), signedin.Client(c))
	if err != nil {
		signedin.Fail(c, h.log, err, "disconnecting an application failed")
		return
	}

	c.Status(http.StatusNoContent)
}
