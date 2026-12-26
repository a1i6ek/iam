package phonesettings

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "PhoneSettings", settingsResponse{})
	apitypes.Match(t, apitypes.Admin, "PhoneResponse", response{})
}
