package users

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/model"
)

func (h *Handler) Block(c *gin.Context) {
	h.setBlocked(c, true, "user.blocked")
}

func (h *Handler) Unblock(c *gin.Context) {
	h.setBlocked(c, false, "user.unblocked")
}

func (h *Handler) setBlocked(c *gin.Context, blocked bool, action string) {
	user, ok := h.find(c)
	if !ok {
		return
	}

	change, err := h.store.SetUserBlocked(c.Request.Context(), user.ID, blocked, time.Now())
	if err != nil {
		respond.Failure(c, h.log, err, "blocking or unblocking a user failed")
		return
	}

	if change.Changed {
		h.audit.RecordWith(c, action, targetType, user.ID.String(), map[string]any{
			"email": user.Identifier(), "sessions": change.Sessions, "tokens": change.Tokens,
		})
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) MarkDeleted(c *gin.Context) {
	user, ok := h.find(c)
	if !ok {
		return
	}

	now := time.Now()
	change, err := h.store.MarkUserDeleted(c.Request.Context(), user.ID, now.Add(model.AccountDeletionWait), now)
	if err != nil {
		respond.Failure(c, h.log, err, "marking a user deleted failed")
		return
	}

	marked, err := h.store.User(c.Request.Context(), user.ID)
	if err != nil {
		respond.Failure(c, h.log, err, "reading a user marked deleted failed")
		return
	}

	h.audit.RecordWith(c, "user.marked_deleted", targetType, user.ID.String(), map[string]any{
		"email": user.Identifier(), "delete_after": marked.DeleteAfter,
		"sessions": change.Sessions, "tokens": change.Tokens,
	})

	c.JSON(http.StatusOK, deletionResponse{DeleteAfter: marked.DeleteAfter, IsBlocked: marked.IsBlocked})
}

func (h *Handler) Restore(c *gin.Context) {
	user, ok := h.find(c)
	if !ok {
		return
	}

	restored, err := h.store.KeepUser(c.Request.Context(), user)
	if err != nil {
		respond.Failure(c, h.log, err, "restoring a user failed")
		return
	}
	if restored {
		h.audit.RecordWith(c, "user.restored", targetType, user.ID.String(), map[string]any{
			"email": user.Identifier(),
		})
	}

	c.JSON(http.StatusOK, deletionResponse{DeleteAfter: nil, IsBlocked: user.IsBlocked})
}
