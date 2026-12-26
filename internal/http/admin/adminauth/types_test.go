package adminauth

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "Admin", adminResponse{})
	apitypes.Match(t, apitypes.Admin, "AdminSession", sessionResponse{})
}
