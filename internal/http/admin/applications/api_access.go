package applications

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/session"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

func (h *Handler) APIAccess(c *gin.Context) {
	app, ok := h.find(c, model.PermApplicationsRead)
	if !ok {
		return
	}

	access, err := h.store.ApplicationAPIAccess(c.Request.Context(), app.ID)
	if err != nil {
		respond.Failure(c, h.log, err, "listing API access failed")
		return
	}

	c.JSON(http.StatusOK, newAccessResponse(access))
}

func (h *Handler) AuthorizeAPI(c *gin.Context) {
	ctx := c.Request.Context()

	app, ok := h.find(c, model.PermApplicationsWrite)
	if !ok {
		return
	}

	api, ok := h.findAPI(c)
	if !ok {
		return
	}

	// System API scopes are power over this server itself, so only a super
	// admin may grant them to an application.
	if api.System != "" && !session.Admin(c).IsSuperAdmin() {
		respond.Fail(c, systemAPIAccess)
		return
	}

	var req authorizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	for _, id := range req.Scopes {
		if !slices.ContainsFunc(api.Scopes, func(scope model.APIScope) bool { return scope.ID == id }) {
			respond.Fail(c, foreignScope, "api", api.Identifier)
			return
		}
	}

	if err := h.store.AuthorizeApplicationAPI(ctx, app.ID, api.ID, req.Scopes); err != nil {
		respond.Failure(c, h.log, err, "authorising the API failed")
		return
	}

	h.audit.RecordWith(c, "application.api_authorized", targetType, app.ID.String(), apiMetadata(app, api))

	h.APIAccess(c)
}

var systemAPIAccess = respond.Define(http.StatusForbidden, "system_api_access", respond.Admin)

// RevokeAPI stops the application asking for tokens for an API.
func (h *Handler) RevokeAPI(c *gin.Context) {
	app, ok := h.find(c, model.PermApplicationsWrite)
	if !ok {
		return
	}

	api, ok := h.findAPI(c)
	if !ok {
		return
	}

	// Revoking system API access is super-admin only too, so admin-cli cannot
	// be cut off by someone who could not restore it.
	if api.System != "" && !session.Admin(c).IsSuperAdmin() {
		respond.Fail(c, systemAPIAccess)
		return
	}

	if err := h.store.RevokeApplicationAPI(c.Request.Context(), app.ID, api.ID); err != nil {
		respond.Failure(c, h.log, err, "revoking the API failed")
		return
	}

	h.audit.RecordWith(c, "application.api_revoked", targetType, app.ID.String(), apiMetadata(app, api))

	h.APIAccess(c)
}

func (h *Handler) TokenPreview(c *gin.Context) {
	ctx := c.Request.Context()

	app, ok := h.find(c, model.PermApplicationsRead)
	if !ok {
		return
	}

	var req previewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	request := model.TokenRequest{
		Application: *app,
		Requested:   strings.Fields(req.Scope),
		Issuer:      h.issuer,
		Now:         time.Now(),
	}

	if req.UserID != nil {
		if !session.Admin(c).HasPermission(model.PermUsersRead) {
			respond.Failure(c, h.log, respond.Forbidden, "")
			return
		}

		user, err := h.store.User(ctx, *req.UserID)
		if errors.Is(err, store.ErrNotFound) {
			respond.Fail(c, previewUserUnknown)
			return
		}
		if err != nil {
			respond.Failure(c, h.log, err, "loading the user failed")
			return
		}

		roles, err := h.store.EffectiveRoles(ctx, user)
		if err != nil {
			respond.Failure(c, h.log, err, "resolving roles failed")
			return
		}

		request.User = user
		request.Roles = roles
	}

	if identifier := strings.TrimSpace(req.Audience); identifier != "" {
		audience, err := h.store.AudienceFor(ctx, app.ID, identifier)
		if errors.Is(err, store.ErrNotFound) {
			respond.Fail(c, previewAudienceUnknown)
			return
		}
		if err != nil {
			respond.Failure(c, h.log, err, "loading the audience failed")
			return
		}

		request.API = audience.API
		request.Authorized = audience.Authorized
		request.Allowed = audience.Allowed
	}

	c.JSON(http.StatusOK, gin.H{"preview": model.EvaluateToken(request)})
}

func apiMetadata(app *model.Application, api *model.API) map[string]any {
	return map[string]any{
		"api_id":      api.ID.String(),
		"api":         api.Identifier,
		"application": app.Name,
	}
}

func (h *Handler) findAPI(c *gin.Context) (*model.API, bool) {
	id, err := uuid.Parse(c.Param("api"))
	if err != nil {
		respond.Fail(c, respond.APINotFound)
		return nil, false
	}

	api, err := h.store.API(c.Request.Context(), id)

	switch {
	case errors.Is(err, store.ErrNotFound):
		respond.Fail(c, respond.APINotFound)
		return nil, false
	case err != nil:
		respond.Failure(c, h.log, err, "loading API failed")
		return nil, false
	}

	return api, true
}
