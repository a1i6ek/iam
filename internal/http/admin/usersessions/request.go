package usersessions

import (
	"net/http"

	"github.com/a1i6ek/iam/internal/http/respond"
)

const targetType = "user"

var sessionAbsent = respond.Define(http.StatusNotFound, "session_not_found", respond.Admin)

const (
	pageSize = 50
	pageMax  = 200
)

type listRequest struct {
	Search string `form:"search" validate:"max=255"`
	User   string `form:"user" validate:"omitempty,uuid"`
	After  string `form:"after" validate:"omitempty,uuid"`
}
