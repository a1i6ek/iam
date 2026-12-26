package users

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
	"github.com/a1i6ek/iam/internal/model"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "UserRecord", model.User{})
	apitypes.Match(t, apitypes.Admin, "UserPage", pageResponse{})
	apitypes.Match(t, apitypes.Admin, "RoleMapping", mappedRole{})
	apitypes.Match(t, apitypes.Admin, "UserDeletion", deletionResponse{})
}
