package apis

import (
	"strings"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/model"
)

const maxLogEntries = 100

const targetType = "api"

const maxScopes = 200

type apiRequest struct {
	Name        string `json:"name" validate:"required,max=100"`
	Identifier  string `json:"identifier" validate:"max=255"`
	Description string `json:"description" validate:"max=255"`
	// EnforceRoles and AllowOfflineAccess may be left out: a new API then
	// enforces roles and refuses refresh tokens; an existing one keeps them.
	EnforceRoles *bool `json:"enforce_roles"`

	// SigningAlgorithm left empty is model.DefaultSigningAlgorithm.
	// TokenLifetime is in seconds, and zero leaves it to each application.
	SigningAlgorithm   string `json:"signing_algorithm"`
	TokenLifetime      int    `json:"token_lifetime"`
	AllowOfflineAccess *bool  `json:"allow_offline_access"`

	Scopes []scopeRequest `json:"scopes" validate:"dive"`
}

type scopeRequest struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsDefault   bool      `json:"is_default"`
}

func (r *apiRequest) clean() {
	r.Name = strings.TrimSpace(r.Name)
	r.Identifier = strings.TrimSpace(r.Identifier)
	r.Description = strings.TrimSpace(r.Description)
	r.SigningAlgorithm = strings.ToUpper(strings.TrimSpace(r.SigningAlgorithm))
	if r.SigningAlgorithm == "" {
		r.SigningAlgorithm = model.DefaultSigningAlgorithm
	}

	for i := range r.Scopes {
		r.Scopes[i].Name = strings.ToLower(strings.TrimSpace(r.Scopes[i].Name))
		r.Scopes[i].Description = strings.TrimSpace(r.Scopes[i].Description)
	}
}

const maxExchangeRules = 50

// exchangeRulesRequest is every rule letting an application exchange
// another's tokens for the API's (RFC 8693); one left out no longer may.
type exchangeRulesRequest struct {
	Rules []exchangeRuleRequest `json:"rules"`
}

type exchangeRuleRequest struct {
	ApplicationID        uuid.UUID `json:"application_id"`
	SubjectApplicationID uuid.UUID `json:"subject_application_id"`
	Scopes               []string  `json:"scopes"`
}

const maxIntrospectors = 50

type introspectorsRequest struct {
	ApplicationIDs []uuid.UUID `json:"application_ids"`
}
