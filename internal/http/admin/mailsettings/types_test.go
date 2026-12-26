package mailsettings

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "MailSettings", settingsResponse{})
	apitypes.Match(t, apitypes.Admin, "MailResponse", response{})
	apitypes.Match(t, apitypes.Admin, "MailLanguageContent", languageContent{})
	apitypes.Match(t, apitypes.Admin, "MailContent", contentResponse{})
}
