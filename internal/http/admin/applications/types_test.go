package applications

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "Application", applicationResponse{})
	apitypes.Match(t, apitypes.Admin, "ApplicationWithSecret", secretResponse{})
	apitypes.Match(t, apitypes.Admin, "ApplicationPage", pageResponse{})
	apitypes.Match(t, apitypes.Admin, "APIAccess", accessAPI{})
	apitypes.Match(t, apitypes.Admin, "LogoutDelivery", logoutDelivery{})
	apitypes.Match(t, apitypes.Admin, "StarterSet", starterResponse{})
	apitypes.Match(t, apitypes.Admin, "StarterAPI", starterAPI{})
}
