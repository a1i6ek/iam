package profile

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
	"github.com/a1i6ek/iam/internal/signin"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.My, "User", userResponse{})
	apitypes.Match(t, apitypes.My, "Session", signin.SessionInfo{})
	apitypes.Match(t, apitypes.My, "ProviderConnection", signin.ProviderConnection{})
}
