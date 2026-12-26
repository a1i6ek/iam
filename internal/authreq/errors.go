package authreq

import (
	"net/http"

	"github.com/a1i6ek/iam/internal/model"
)

const (
	ErrInvalidRequest          = "invalid_request"
	ErrInvalidClient           = "invalid_client"
	ErrInvalidGrant            = "invalid_grant"
	ErrUnauthorizedClient      = "unauthorized_client"
	ErrUnsupportedGrantType    = "unsupported_grant_type"
	ErrUnsupportedResponseType = "unsupported_response_type"
	ErrInvalidScope            = "invalid_scope"
	ErrAccessDenied            = "access_denied"
	ErrServerError             = "server_error"
	ErrLoginRequired           = "login_required"
	ErrInvalidToken            = "invalid_token"
	ErrInsufficientScope       = "insufficient_scope"

	ErrRequestNotSupported      = "request_not_supported"
	ErrRegistrationNotSupported = "registration_not_supported"

	// RFC 8707 §2: a resource no API answers to, or more than one.
	ErrInvalidTarget = "invalid_target"
)

type Error struct {
	Code        string
	Description string
	Status      int
}

func (e *Error) Error() string {
	return e.Code + ": " + e.Description
}

func OAuthError(code, description string) *Error {
	status := http.StatusBadRequest
	switch code {
	case ErrInvalidClient, ErrInvalidToken:
		status = http.StatusUnauthorized
	case ErrInsufficientScope:
		status = http.StatusForbidden
	}

	return &Error{Code: code, Description: description, Status: status}
}

type Problem struct {
	Code string
}

func (p *Problem) Error() string {
	return p.Code
}

var problems []*Problem

func NewProblem(code string) *Problem {
	p := &Problem{Code: code}
	problems = append(problems, p)

	return p
}

func Problems() []*Problem {
	return problems
}

var (
	ErrInvalidCredentials  = NewProblem("invalid_credentials")
	ErrRequestExpired      = NewProblem("request_expired")
	ErrRegistrationClosed  = NewProblem("registration_closed")
	ErrEmailTaken          = NewProblem("email_taken")
	ErrResetInvalid        = NewProblem("reset_invalid")
	ErrTermsRequired       = NewProblem("terms_required")
	ErrDetailsRequired     = NewProblem("details_required")
	ErrPasswordTooLong     = NewProblem("password_too_long")
	ErrPasswordNotOffered  = NewProblem("password_not_offered")
	ErrEmailNotVerified    = NewProblem("email_not_verified")
	ErrVerificationInvalid = NewProblem("verification_invalid")
	ErrSignInClosed        = NewProblem("sign_in_closed")
	// ErrAccountBlocked is only for somebody who has proved whose account it
	// is (CannotSignIn): to anybody else it would say the account exists.
	ErrAccountBlocked        = NewProblem("account_blocked")
	ErrEmailChangeNotOffered = NewProblem("email_change_not_offered")

	ErrCodeInvalid      = NewProblem("code_invalid")
	ErrCodeExpired      = NewProblem("code_expired")
	ErrCodeAttemptsUsed = NewProblem("code_attempts_used")
	ErrCodeTooSoon      = NewProblem("code_too_soon")

	// ErrIdentifierInvalid is a sign-in field holding neither an address nor
	// an international number.
	ErrIdentifierInvalid = NewProblem("identifier_invalid")

	ErrEmailCodeNotOffered = NewProblem("email_code_not_offered")

	// Signing in with a code sent to a phone. None says whether a number
	// has an account: a code is sent to any number either way.
	ErrPhoneNotOffered         = NewProblem("phone_not_offered")
	ErrPhoneInvalid            = NewProblem("phone_invalid")
	ErrPhoneChannelUnavailable = NewProblem("phone_channel_unavailable")
	ErrPhoneUndeliverable      = NewProblem("phone_undeliverable")
	ErrPhoneSendFailed         = NewProblem("phone_send_failed")
	ErrPhoneThrottled          = NewProblem("phone_throttled")
	// ErrPhoneCountryNotAllowed is a number from a country the panel has
	// not let sign in.
	ErrPhoneCountryNotAllowed = NewProblem("phone_country_not_allowed")

	ErrSocialUnknown            = NewProblem("social_unknown")
	ErrSocialExpired            = NewProblem("social_expired")
	ErrSocialUpstream           = NewProblem("social_upstream")
	ErrSocialLinkRefused        = NewProblem("social_link_refused")
	ErrSocialRegistrationClosed = NewProblem("social_registration_closed")
	ErrSocialSSORequired        = NewProblem("social_sso_required")
	ErrSocialBlocked            = NewProblem("social_blocked")
	ErrSocialNotOffered         = NewProblem("social_not_offered")
)

func CannotSignIn(user *model.User, otherwise *Problem) *Problem {
	if user != nil && user.IsBlocked {
		return ErrAccountBlocked
	}
	return otherwise
}
