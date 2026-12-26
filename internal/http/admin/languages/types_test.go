package languages

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "Language", languageResponse{})
	apitypes.Match(t, apitypes.Admin, "LanguageList", listResponse{})
	apitypes.Match(t, apitypes.Admin, "Translation", translationResponse{})
}
