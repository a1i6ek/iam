package adminauth

import "encoding/json"

type loginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type profileRequest struct {
	FirstName       string `json:"first_name" validate:"required,max=100"`
	LastName        string `json:"last_name" validate:"max=100"`
	Email           string `json:"email" validate:"required,email,max=255"`
	AvatarURL       string `json:"avatar_url"`
	CurrentPassword string `json:"current_password"`
}

type passwordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required"`
}

type codeRequest struct {
	Code    string          `json:"code" validate:"max=32"`
	Passkey json.RawMessage `json:"passkey"`
}
