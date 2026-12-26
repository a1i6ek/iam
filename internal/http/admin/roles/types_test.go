package roles

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "Role", roleResponse{})
	apitypes.Match(t, apitypes.Admin, "RolePage", pageResponse{})
}
