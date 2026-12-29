package users

import (
	"errors"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/session"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

func (h *Handler) Roles(c *gin.Context) {
	user, ok := h.find(c)
	if !ok {
		return
	}

	apps, graph, ok := h.roleContext(c)
	if !ok {
		return
	}

	if clientID := c.Query("client_id"); clientID != "" {
		apps = slices.DeleteFunc(apps, func(app model.Application) bool { return app.ClientID != clientID })

		if len(apps) == 0 {
			respond.Fail(c, respond.ApplicationNotFound)
			return
		}
	}

	c.JSON(http.StatusOK, newRolesResponse(user, apps, graph))
}

func (h *Handler) RoleMappings(c *gin.Context) {
	user, ok := h.find(c)
	if !ok {
		return
	}

	apps, graph, ok := h.roleContext(c)
	if !ok {
		return
	}

	c.JSON(http.StatusOK, newMappingsResponse(user, apps, graph, func(role model.UserRole) bool {
		return session.SeesRole(c, role)
	}))
}

func (h *Handler) AssignRoles(c *gin.Context) {
	ctx := c.Request.Context()

	var req assignRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Roles) == 0 {
		respond.Fail(c, noRoles)
		return
	}

	user, ok := h.find(c)
	if !ok {
		return
	}

	roles, err := h.store.UserRolesByID(ctx, req.Roles)
	if errors.Is(err, store.ErrNotFound) {
		respond.Fail(c, roleUnknown)
		return
	}
	if err != nil {
		respond.Failure(c, h.log, err, "loading roles failed")
		return
	}

	for _, role := range roles {
		if !session.SeesRole(c, role) {
			respond.Fail(c, roleUnknown)
			return
		}

		if !session.AllowedScope(c, model.PermRoleAssignmentsWrite, role.ApplicationID) {
			respond.Failure(c, h.log, respond.Forbidden, "")
			return
		}
	}

	ids := make([]uuid.UUID, len(roles))
	for i, role := range roles {
		ids[i] = role.ID
	}
	if err := h.store.AddUserRoles(ctx, user.ID, ids); err != nil {
		respond.Failure(c, h.log, err, "assigning roles failed")
		return
	}

	h.audit.Record(c, "user.roles_assigned", targetType, user.ID.String())

	h.RoleMappings(c)
}

func (h *Handler) UnassignRole(c *gin.Context) {
	ctx := c.Request.Context()

	roleID, err := uuid.Parse(c.Param("role"))
	if err != nil {
		respond.Fail(c, respond.UserRoleNotFound)
		return
	}

	user, ok := h.find(c)
	if !ok {
		return
	}

	role, err := h.store.UserRole(ctx, roleID)
	switch {
	case errors.Is(err, store.ErrNotFound), err == nil && !session.SeesRole(c, *role):
		respond.Fail(c, respond.UserRoleNotFound)
		return
	case err != nil:
		respond.Failure(c, h.log, err, "loading role failed")
		return
	case !session.AllowedScope(c, model.PermRoleAssignmentsWrite, role.ApplicationID):
		respond.Failure(c, h.log, respond.Forbidden, "")
		return
	}

	if !slices.ContainsFunc(user.Roles, func(held model.UserRole) bool { return held.ID == role.ID }) {
		respond.Fail(c, roleNotHeld)
		return
	}

	if err := h.store.RemoveUserRoles(ctx, user.ID, []uuid.UUID{role.ID}); err != nil {
		respond.Failure(c, h.log, err, "unassigning role failed")
		return
	}

	h.audit.Record(c, "user.role_unassigned", targetType, user.ID.String())

	h.RoleMappings(c)
}

func (h *Handler) roleContext(c *gin.Context) ([]model.Application, model.RoleGraph, bool) {
	ctx := c.Request.Context()

	apps, _, err := h.store.Applications(ctx, store.ApplicationQuery{
		Only:  session.Reach(c, model.PermApplicationsRead),
		Limit: maxApplications,
	})
	if err != nil {
		respond.Failure(c, h.log, err, "listing applications failed")
		return nil, nil, false
	}

	graph, err := h.store.RoleGraph(ctx)
	if err != nil {
		respond.Failure(c, h.log, err, "resolving roles failed")
		return nil, nil, false
	}

	return apps, graph, true
}

func visibleRoles(c *gin.Context, user *model.User) {
	user.Roles = slices.DeleteFunc(user.Roles, func(role model.UserRole) bool {
		return !session.SeesRole(c, role)
	})
}
