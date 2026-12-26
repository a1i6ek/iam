// Package signedin is what the packages answering a person about their own
// account share: the session the request is signed in with, who is calling
// as the provider sees them, and how the provider's refusals are answered.
package signedin

import (
	"errors"
	"log/slog"
	"net/http"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/federation"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/session"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/oauth"
	"github.com/a1i6ek/iam/internal/signin"
)

const sessionKey = "user_session"

var passwordTooShort = respond.Define(http.StatusBadRequest, "password_too_short", respond.Public)

func CheckPassword(password string) error {
	switch {
	case utf8.RuneCountInString(password) < model.MinUserPasswordLength:
		return passwordTooShort.With("min", model.MinUserPasswordLength)
	case utf8.RuneCountInString(password) > model.MaxPasswordLength:
		return Problem(authreq.ErrPasswordTooLong).Fault(nil)
	}

	return nil
}

func Set(c *gin.Context, session *signin.Session) {
	c.Set(sessionKey, session)
}

func Session(c *gin.Context) *signin.Session {
	value, _ := c.Get(sessionKey)
	current, _ := value.(*signin.Session)
	return current
}

func Client(c *gin.Context) authreq.Client {
	return authreq.Client{IP: c.ClientIP(), UserAgent: c.Request.UserAgent(), Language: session.Language(c), KnownBrowser: session.KnownBrowser(c)}
}

func Problem(refused *authreq.Problem) respond.Problem {
	return problems[refused.Code]
}

func Fail(c *gin.Context, log *slog.Logger, err error, note string) {
	if sso, ok := errors.AsType[*signin.SSORequired](err); ok {
		respond.Fail(c, problems[authreq.ErrSSORequired.Code], "slug", sso.Slug, "name", sso.Name)
		return
	}

	if refused, ok := errors.AsType[*authreq.Problem](err); ok {
		if problem, ok := problems[refused.Code]; ok {
			respond.Write(c, problem.Fault(nil))
			return
		}
	}

	respond.Failure(c, log, err, note)
}

var problems = func() map[string]respond.Problem {
	statuses := map[string]int{
		authreq.ErrInvalidCredentials.Code:          http.StatusUnauthorized,
		authreq.ErrRequestExpired.Code:              http.StatusGone,
		authreq.ErrResetInvalid.Code:                http.StatusGone,
		authreq.ErrRegistrationClosed.Code:          http.StatusForbidden,
		authreq.ErrEmailTaken.Code:                  http.StatusConflict,
		signin.ErrNotYours.Code:                     http.StatusNotFound,
		authreq.ErrSSORequired.Code:                 http.StatusForbidden,
		federation.ErrSSOUnknown.Code:               http.StatusNotFound,
		authreq.ErrPasswordNotOffered.Code:          http.StatusForbidden,
		authreq.ErrEmailNotVerified.Code:            http.StatusForbidden,
		authreq.ErrVerificationInvalid.Code:         http.StatusGone,
		signin.ErrVerificationPasswordRequired.Code: http.StatusForbidden,
		signin.ErrVerificationSignInRequired.Code:   http.StatusForbidden,
		authreq.ErrCodeExpired.Code:                 http.StatusGone,
		authreq.ErrCodeAttemptsUsed.Code:            http.StatusGone,
		authreq.ErrCodeTooSoon.Code:                 http.StatusTooManyRequests,
		authreq.ErrEmailCodeNotOffered.Code:         http.StatusForbidden,
		authreq.ErrPhoneNotOffered.Code:             http.StatusForbidden,
		authreq.ErrPhoneChannelUnavailable.Code:     http.StatusConflict,
		authreq.ErrPhoneUndeliverable.Code:          http.StatusUnprocessableEntity,
		authreq.ErrPhoneSendFailed.Code:             http.StatusBadGateway,
		authreq.ErrPhoneThrottled.Code:              http.StatusTooManyRequests,
		authreq.ErrPhoneCountryNotAllowed.Code:      http.StatusForbidden,
		authreq.ErrSignInClosed.Code:                http.StatusForbidden,
		authreq.ErrAccountBlocked.Code:              http.StatusForbidden,
		authreq.ErrEmailChangeNotOffered.Code:       http.StatusForbidden,
		authreq.ErrBrowserRequired.Code:             http.StatusForbidden,
		signin.ErrSecondFactorExpired.Code:          http.StatusGone,
		signin.ErrTwoStepNotOffered.Code:            http.StatusForbidden,
		signin.ErrAuthenticatorExists.Code:          http.StatusConflict,
		signin.ErrPasskeyLimit.Code:                 http.StatusConflict,
		oauth.ErrDeviceCodeInvalid.Code:             http.StatusNotFound,
		oauth.ErrDeviceRefused.Code:                 http.StatusForbidden,
		signin.ErrSignInAgain.Code:                  http.StatusForbidden,
		signin.ErrSecondFactorRequired.Code:         http.StatusForbidden,
		oauth.ErrStepUpRequired.Code:                http.StatusForbidden,
		oauth.ErrAgreementsRequired.Code:            http.StatusForbidden,
		oauth.ErrNativeSignInOff.Code:               http.StatusForbidden,
	}

	out := map[string]respond.Problem{}
	for _, refused := range authreq.Problems() {
		status, ok := statuses[refused.Code]
		if !ok {
			status = http.StatusBadRequest
		}

		out[refused.Code] = respond.Define(status, refused.Code, respond.Public)
	}

	return out
}()
