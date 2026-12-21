package profile

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
	"github.com/a1i6ek/iam/internal/signin"
)

// Each answer has the fields of its type in web/my's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.My, "User", userResponse{})
	apitypes.Match(t, apitypes.My, "Session", signin.SessionInfo{})
	apitypes.Match(t, apitypes.My, "ProviderConnection", signin.ProviderConnection{})
}
