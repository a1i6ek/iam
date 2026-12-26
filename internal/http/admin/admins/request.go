package admins

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/http/query"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

const targetType = "admin_user"

const maxPageSize = 200

type adminRequest struct {
	Email     string `json:"email" validate:"required,email,max=255"`
	FirstName string `json:"first_name" validate:"required,max=100"`
	LastName  string `json:"last_name" validate:"max=100"`

	Status string `json:"status" validate:"required,oneof=active suspended disabled"`

	// Password is required when creating an administrator. When updating one
	// it is optional: left empty, the password they have is kept.
	Password        string `json:"password" validate:"max=128"`
	ConfirmPassword string `json:"confirm_password" validate:"eqfield=Password"`

	Assignments []assignmentRequest `json:"assignments"`
}

type assignmentRequest struct {
	RoleID        uuid.UUID  `json:"role_id"`
	ApplicationID *uuid.UUID `json:"application_id"`
}

func (r *adminRequest) clean() {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	r.FirstName = strings.TrimSpace(r.FirstName)
	r.LastName = strings.TrimSpace(r.LastName)
	r.Status = strings.TrimSpace(r.Status)
}

func listQuery(c *gin.Context) store.AdminQuery {
	q := store.AdminQuery{
		Search: c.Query("search"),
		Limit:  query.Int(c, "limit", 50, maxPageSize),
		Offset: query.Int(c, "offset", 0, query.MaxOffset),
	}

	if status := model.Status(c.Query("status")); status.Valid() {
		q.Status = status
	}

	if role, err := uuid.Parse(c.Query("role")); err == nil {
		q.Role = &role
	}

	return q
}

type securityRequest struct {
	RequireMFA         *bool `json:"require_mfa"`
	IdleTimeoutMinutes *int  `json:"idle_timeout_minutes"`
}
