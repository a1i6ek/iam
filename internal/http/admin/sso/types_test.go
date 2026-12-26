package sso

import (
	"testing"

	"github.com/a1i6ek/iam/internal/http/apitypes"
)

func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "SSOConnection", connectionResponse{}, "sp_certificate")
	apitypes.Match(t, apitypes.Admin, "SSOIdentityProvider", identityProvider{})
	apitypes.Match(t, apitypes.Admin, "SSOTestResult", testResponse{})
	apitypes.Match(t, apitypes.Admin, "SSODomainProof", domainProof{})
}
