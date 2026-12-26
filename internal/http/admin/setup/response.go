package setup

import "github.com/a1i6ek/iam/internal/model"

type statusResponse struct {
	Required bool `json:"required"`
}

type adminResponse struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

func newAdminResponse(a *model.Admin) adminResponse {
	return adminResponse{ID: a.ID.String(), Email: a.Email, FullName: a.FullName()}
}
