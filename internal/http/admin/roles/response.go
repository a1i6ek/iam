package roles

import (
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

type roleRef struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	ApplicationID *uuid.UUID `json:"application_id"`
}

func newRoleRef(role model.UserRole) roleRef {
	return roleRef{ID: role.ID, Name: role.Name, ApplicationID: role.ApplicationID}
}

type scopeRef struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	APIID uuid.UUID `json:"api_id"`
}

type roleResponse struct {
	ID uuid.UUID `json:"id"`
	// ApplicationID is the application the role belongs to, or null for a
	// global role.
	ApplicationID *uuid.UUID `json:"application_id"`
	Name          string     `json:"name"`
	Description   string     `json:"description"`
	IsDefault     bool       `json:"is_default"`
	SSOExcluded   bool       `json:"sso_excluded"`

	Inherits []roleRef `json:"inherits"`

	// InheritedRoles is every role this one includes, transitively, sorted by
	// name; roles of invisible applications are left out.
	InheritedRoles []roleRef `json:"inherited_roles"`

	APIScopes []scopeRef `json:"api_scopes"`

	UserCount int64 `json:"user_count"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type roleDetails struct {
	members map[uuid.UUID]int64
	graph   model.RoleGraph
	visible func(model.UserRole) bool
}

func newRoleResponse(role model.UserRole, details roleDetails) roleResponse {
	inherits := make([]roleRef, 0, len(role.Inherits))
	for _, inherited := range role.Inherits {
		if details.visible(inherited) {
			inherits = append(inherits, newRoleRef(inherited))
		}
	}

	included := []roleRef{}
	for _, reached := range details.graph.Effective([]uuid.UUID{role.ID}) {
		if reached.ID != role.ID && details.visible(reached) {
			included = append(included, newRoleRef(reached))
		}
	}

	scopes := make([]scopeRef, 0, len(role.APIScopes))
	for _, scope := range role.APIScopes {
		scopes = append(scopes, scopeRef{ID: scope.ID, Name: scope.Name, APIID: scope.APIID})
	}

	return roleResponse{
		APIScopes:      scopes,
		ID:             role.ID,
		ApplicationID:  role.ApplicationID,
		Name:           role.Name,
		Description:    role.Description,
		IsDefault:      role.IsDefault,
		SSOExcluded:    role.SSOExcluded,
		Inherits:       inherits,
		InheritedRoles: included,
		UserCount:      details.members[role.ID],
		CreatedAt:      role.CreatedAt,
		UpdatedAt:      role.UpdatedAt,
	}
}

type pageResponse struct {
	Roles  []roleResponse `json:"roles"`
	Total  int64          `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

func newPageResponse(roles []model.UserRole, details roleDetails, total int64, query store.RoleQuery) pageResponse {
	out := make([]roleResponse, 0, len(roles))
	for _, role := range roles {
		out = append(out, newRoleResponse(role, details))
	}

	return pageResponse{
		Roles:  out,
		Total:  total,
		Limit:  query.Limit,
		Offset: query.Offset,
	}
}
