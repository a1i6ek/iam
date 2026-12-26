package login

import "encoding/json"

type loginRequest struct {
	Request  string `json:"request" validate:"max=64"`
	Email    string `json:"email" validate:"required,max=255"`
	Password string `json:"password" validate:"required,max=128"`
}

type registerRequest struct {
	Request     string `json:"request" validate:"max=64"`
	Email       string `json:"email" validate:"required,email,max=255"`
	Password    string `json:"password" validate:"required,max=128"`
	FirstName   string `json:"first_name" validate:"max=100"`
	LastName    string `json:"last_name" validate:"max=100"`
	AcceptTerms bool   `json:"accept_terms"`
}

type startRequest struct {
	Request    string `json:"request" validate:"max=64"`
	Identifier string `json:"identifier" validate:"required,max=255"`
	Channel    string `json:"channel" validate:"max=16"`
}

type codeRequest struct {
	Handle      string `json:"handle" validate:"required,max=64"`
	Code        string `json:"code" validate:"required,max=16"`
	AcceptTerms bool   `json:"accept_terms"`
}

type resendRequest struct {
	Handle string `json:"handle" validate:"required,max=64"`
}

type phoneCodeRequest struct {
	Handle      string `json:"handle" validate:"required,max=64"`
	Code        string `json:"code" validate:"required,max=16"`
	AcceptTerms bool   `json:"accept_terms"`
}

type phoneResendRequest struct {
	Handle  string `json:"handle" validate:"required,max=64"`
	Channel string `json:"channel" validate:"max=16"`
}

type discoverRequest struct {
	Email string `json:"email" validate:"required,email,max=255"`
}

type forgotRequest struct {
	Request string `json:"request" validate:"max=64"`
	Email   string `json:"email" validate:"required,email,max=255"`
	// Language is the one the page was shown in, which the email is written
	// in. One that is not offered, or none, is the default.
	Language string `json:"language" validate:"max=16"`
}

type verifyRequest struct {
	Token    string `json:"token" validate:"required,max=64"`
	Password string `json:"password" validate:"max=128"`
}

type resetRequest struct {
	Token    string `json:"token" validate:"required,max=64"`
	Password string `json:"password" validate:"required,max=128"`
}

type logoutRequest struct {
	ClientID              string `json:"client_id" validate:"max=255"`
	PostLogoutRedirectURI string `json:"post_logout_redirect_uri" validate:"max=2048"`
	State                 string `json:"state" validate:"max=512"`
	UILocales             string `json:"ui_locales" validate:"max=255"`
}

type secondFactorRequest struct {
	Code    string          `json:"code" validate:"max=32"`
	Passkey json.RawMessage `json:"passkey"`
}

type passkeyStartRequest struct {
	Request string `json:"request" validate:"max=64"`
}

type passkeyFinishRequest struct {
	Handle   string          `json:"handle" validate:"required,max=64"`
	Response json.RawMessage `json:"response"`
}

type enrolAuthenticatorRequest struct {
	Code string `json:"code" validate:"required,max=16"`
}

type enrolPasskeyRequest struct {
	Label    string          `json:"label" validate:"max=100"`
	Response json.RawMessage `json:"response"`
}

type stepUpRequest struct {
	UserCode string `json:"user_code" validate:"required,max=32"`
}
