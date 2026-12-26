package mfa

import (
	"testing"

	"github.com/a1i6ek/iam/internal/admin"
	"github.com/a1i6ek/iam/internal/http/apitypes"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "MfaStatus", auth.MFAStatus{})
	apitypes.Match(t, apitypes.Admin, "MfaEnrolment", auth.Enrolment{})
	apitypes.Match(t, apitypes.Admin, "AdminPasskey", auth.Passkey{})
}
