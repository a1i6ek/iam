package usersessions

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "UserSessionRecord", sessionResponse{})
	apitypes.Match(t, apitypes.Admin, "UserSessionPage", listResponse{})
}
