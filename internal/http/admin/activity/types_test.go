package activity

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "ActivityTarget", targetResponse{})
	apitypes.Match(t, apitypes.Admin, "ActivityEvent", eventResponse{})
	apitypes.Match(t, apitypes.Admin, "LogEntry", logResponse{})
	apitypes.Match(t, apitypes.Admin, "LogPage", logsResponse{})
	apitypes.Match(t, apitypes.Admin, "Overview", overviewResponse{})
}
