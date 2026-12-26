package twostep

import (
	"strings"

	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/validate"
)

const maxPasskeyResponse = 16 << 10

func (r *confirmAuthenticatorRequest) validate() error {
	r.Code = strings.ReplaceAll(strings.TrimSpace(r.Code), " ", "")
	return validate.Struct(r)
}

func (r *finishPasskeyRequest) validate() error {
	r.Label = strings.TrimSpace(r.Label)
	if len(r.Response) > maxPasskeyResponse {
		return respond.InvalidBody.With()
	}
	return validate.Struct(r)
}

func (r *presenceRequest) validate() error {
	return validate.Struct(r)
}
