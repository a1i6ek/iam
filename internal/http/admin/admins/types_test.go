package admins

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "AdminRecord", adminResponse{})
	apitypes.Match(t, apitypes.Admin, "AdminAssignment", assignmentResponse{})
	apitypes.Match(t, apitypes.Admin, "AdminPage", pageResponse{})
	apitypes.Match(t, apitypes.Admin, "Reference", reference{})
}
