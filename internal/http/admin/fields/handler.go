// Package fields manages the custom profile fields users carry.
package fields

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/http/audit"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

type Handler struct {
	store *store.Store
	audit audit.Recorder
	log   *slog.Logger
}

type Deps struct {
	Store *store.Store
	Audit audit.Recorder
	Log   *slog.Logger
}

func New(deps Deps) *Handler {
	return &Handler{store: deps.Store, audit: deps.Audit, log: deps.Log}
}

func (h *Handler) List(c *gin.Context) {
	fields, err := h.store.UserFields(c.Request.Context())
	if err != nil {
		respond.Failure(c, h.log, err, "listing user fields failed")
		return
	}

	c.JSON(http.StatusOK, newListResponse(fields))
}

func (h *Handler) Create(c *gin.Context) {
	var req fieldRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	field, err := req.newField()
	if err != nil {
		respond.Failure(c, h.log, err, "validating a field failed")
		return
	}

	if field.Position, err = h.store.NextFieldPosition(c.Request.Context()); err != nil {
		respond.Failure(c, h.log, err, "placing a field failed")
		return
	}

	if err := h.store.CreateUserField(c.Request.Context(), field); err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			respond.Fail(c, nameTaken)
			return
		}

		respond.Failure(c, h.log, err, "creating user field failed")
		return
	}

	h.audit.Record(c, "user_field.created", targetType, field.Name)

	c.JSON(http.StatusCreated, gin.H{"field": newFieldResponse(*field)})
}

func (h *Handler) Update(c *gin.Context) {
	field, ok := h.find(c)
	if !ok {
		return
	}

	var req rulesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	if err := req.applyTo(field); err != nil {
		respond.Failure(c, h.log, err, "validating a field failed")
		return
	}

	if err := h.store.SaveUserField(c.Request.Context(), field); err != nil {
		respond.Failure(c, h.log, err, "updating user field failed")
		return
	}

	h.audit.Record(c, "user_field.updated", targetType, field.Name)

	c.JSON(http.StatusOK, gin.H{"field": newFieldResponse(*field)})
}

func (h *Handler) Delete(c *gin.Context) {
	field, ok := h.find(c)
	if !ok {
		return
	}

	if err := h.store.DeleteUserField(c.Request.Context(), field); err != nil {
		respond.Failure(c, h.log, err, "deleting user field failed")
		return
	}

	h.audit.Record(c, "user_field.deleted", targetType, field.Name)

	c.Status(http.StatusNoContent)
}

func (h *Handler) find(c *gin.Context) (*model.UserField, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respond.Fail(c, fieldAbsent)
		return nil, false
	}

	field, err := h.store.UserField(c.Request.Context(), id)

	switch {
	case errors.Is(err, store.ErrNotFound):
		respond.Fail(c, fieldAbsent)
		return nil, false
	case err != nil:
		respond.Failure(c, h.log, err, "loading user field failed")
		return nil, false
	}

	return field, true
}
