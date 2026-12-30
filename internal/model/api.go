package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/brand"
)

type API struct {
	Base

	Name        string `gorm:"size:100;not null" json:"name"`
	Identifier  string `gorm:"size:255;not null;uniqueIndex" json:"identifier"`
	Description string `gorm:"size:255;not null;default:''" json:"description"`

	EnforceRoles bool `gorm:"not null" json:"enforce_roles"`

	// SigningAlgorithm is asymmetric, so the API verifies with published keys
	// and never holds one that signs.
	SigningAlgorithm string `gorm:"type:varchar(16);not null;check:chk_apis_signing_algorithm,signing_algorithm IN ('RS256','PS256','ES256')" json:"signing_algorithm"`

	TokenLifetime int `gorm:"not null" json:"token_lifetime"`

	AllowOfflineAccess bool `gorm:"not null" json:"allow_offline_access"`

	System string `gorm:"type:varchar(16);not null;default:'';uniqueIndex:idx_apis_system,where:system <> '';check:chk_apis_system,system IN ('','admin','my')" json:"system,omitempty"`

	Scopes []APIScope `gorm:"constraint:OnDelete:CASCADE" json:"scopes,omitempty"`
}

func (API) TableName() string {
	return "apis"
}

const (
	SystemAdminAPI = "admin"
	SystemMyAPI    = "my"
)

const (
	ScopeMyRead  = "my.read"
	ScopeMyWrite = "my.write"
)

const (
	AdminCLIClientID = "admin-cli"
	MyClientID       = "my"
)

const (
	MyCallbackPath = "/auth/callback"
	MyLogoutPath   = "/"
)

// NewMyApplication is the account app's application: a web app signing in
// with a secret, whose people see no consent page (the account is theirs)
// and whose tokens last only as long as the session that signed in.
func NewMyApplication(myURL string) Application {
	app := NewApplication(ProfileWeb)
	app.Name = "Account"
	app.Description = "The account app (my.<domain>), where people manage their own account. Made by the server; its address and secret follow IAM_MY_URL and IAM_MY_CLIENT_SECRET."
	app.ClientID = MyClientID
	app.AllowRegistration = false
	app.AssertRoles = false
	app.Scopes = []string{ScopeOpenID, ScopeProfile, ScopePhone, ScopeEmail, ScopeOfflineAccess}
	app.AccessTokenLifetime = 5 * 60
	app.FollowMyURL(myURL)
	return app
}

// FollowMyURL points the account app's redirects at myURL, saying whether
// they changed.
func (a *Application) FollowMyURL(myURL string) bool {
	redirects := []string{myURL + MyCallbackPath}
	logouts := []string{myURL + MyLogoutPath}
	if slices.Equal(a.RedirectURIs, redirects) && slices.Equal(a.PostLogoutRedirectURIs, logouts) {
		return false
	}
	a.RedirectURIs, a.PostLogoutRedirectURIs = redirects, logouts
	return true
}

// UseSecret makes secret the application's only one, saying whether it
// changed. For the account app, whose secret is configured, not issued.
func (a *Application) UseSecret(secret string, now time.Time) bool {
	if a.CheckSecret(secret, now) && a.PreviousSecretHash == "" {
		return false
	}
	sum := sha256.Sum256([]byte(secret))
	a.ClientSecretHash = hex.EncodeToString(sum[:])
	a.SecretHint = secret[len(secret)-4:]
	a.SecretCreatedAt = &now
	a.PreviousSecretHash, a.PreviousSecretExpiresAt = "", nil
	return true
}

func (a Application) IsBuiltIn() bool {
	return a.ClientID == AdminCLIClientID || a.ClientID == MyClientID
}

func (a Application) TakesNewAccounts() bool {
	return a.IsEnabled && (a.AllowRegistration || a.ClientID == MyClientID)
}

func SystemAPIs() []API {
	admin := API{
		Name:             "Admin API",
		Identifier:       brand.AdminAPIIdentifier,
		Description:      "This server's admin API, for software managing users and settings as a service.",
		System:           SystemAdminAPI,
		SigningAlgorithm: DefaultSigningAlgorithm,
	}
	for _, permission := range AdminPermissions {
		admin.Scopes = append(admin.Scopes, APIScope{
			Name:        permission.Name,
			Description: permission.Description,
			IsDefault:   true,
		})
	}

	my := API{
		Name:             "My API",
		Identifier:       brand.MyAPIIdentifier,
		Description:      "A signed-in person's own account: what the account app (my.<domain>) does.",
		System:           SystemMyAPI,
		SigningAlgorithm: DefaultSigningAlgorithm,
		Scopes: []APIScope{
			{Name: ScopeMyRead, Description: "Read the user's profile, sessions and connected applications", IsDefault: true},
			{Name: ScopeMyWrite, Description: "Change the user's profile, password and email, and end their sessions"},
		},
	}

	return []API{admin, my}
}

type APIScope struct {
	Base

	APIID       uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_api_scopes_api_name,priority:1" json:"api_id"`
	Name        string    `gorm:"size:128;not null;uniqueIndex:idx_api_scopes_api_name,priority:2" json:"name"`
	Description string    `gorm:"size:255;not null;default:''" json:"description"`

	// IsDefault adds the scope to every token for the API, subject to the same
	// allowance and role rules.
	IsDefault bool `gorm:"not null" json:"is_default"`
}

// Signing algorithms for access tokens. HS256 is excluded: every API would have
// to hold the signing secret.
const (
	AlgRS256 = "RS256"
	AlgPS256 = "PS256"
	AlgES256 = "ES256"
)

// DefaultSigningAlgorithm signs what nobody chose otherwise for: some forty
// times quicker than RSA, and every token is signed. RS256 is there for a
// library that takes nothing else.
const DefaultSigningAlgorithm = AlgES256

var SigningAlgorithms = []string{AlgRS256, AlgPS256, AlgES256}

const (
	minAPITokenLifetime = 60
	maxAPITokenLifetime = MaxAccessTokenLifetime
)

func (APIScope) TableName() string {
	return "api_scopes"
}

type ApplicationAPI struct {
	ApplicationID uuid.UUID    `gorm:"type:uuid;primaryKey" json:"application_id"`
	Application   *Application `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	APIID         uuid.UUID    `gorm:"type:uuid;primaryKey" json:"api_id"`
	API           *API         `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	CreatedAt     time.Time    `gorm:"not null" json:"created_at"`
}

func (ApplicationAPI) TableName() string {
	return "application_apis"
}

type ApplicationAPIScope struct {
	ApplicationID uuid.UUID    `gorm:"type:uuid;primaryKey" json:"application_id"`
	Application   *Application `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	APIScopeID    uuid.UUID    `gorm:"type:uuid;primaryKey" json:"api_scope_id"`
	APIScope      *APIScope    `gorm:"constraint:OnDelete:CASCADE" json:"-"`
}

func (ApplicationAPIScope) TableName() string {
	return "application_api_scopes"
}

type APIIntrospector struct {
	APIID         uuid.UUID    `gorm:"type:uuid;primaryKey" json:"api_id"`
	API           *API         `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	ApplicationID uuid.UUID    `gorm:"type:uuid;primaryKey;index:idx_api_introspectors_application" json:"application_id"`
	Application   *Application `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	CreatedAt     time.Time    `gorm:"not null" json:"created_at"`
}

func (APIIntrospector) TableName() string {
	return "api_introspectors"
}

var scopeNamePattern = regexp.MustCompile(`^[a-z][a-z0-9]*([:._-][a-z0-9]+)*$`)

func (a *API) AccessTokenAlgorithm() string {
	if a == nil || a.SigningAlgorithm == "" {
		return DefaultSigningAlgorithm
	}
	return a.SigningAlgorithm
}

func (a API) Validate() error {
	if strings.TrimSpace(a.Name) == "" {
		return fmt.Errorf("name is required")
	}

	if a.Identifier == "" {
		return fmt.Errorf("identifier is required")
	}
	if strings.ContainsAny(a.Identifier, " \t\r\n") {
		return fmt.Errorf("identifier must not contain spaces")
	}
	if len(a.Identifier) > 255 {
		return fmt.Errorf("identifier must be at most 255 characters")
	}
	// A client names the API as a resource (RFC 8707 §2), which is an
	// absolute URI without a fragment: https://api.example.com, or a URN.
	if parsed, err := url.Parse(a.Identifier); err != nil || !parsed.IsAbs() || parsed.Fragment != "" || strings.Contains(a.Identifier, "#") {
		return fmt.Errorf("identifier must be an absolute URI, such as https://api.example.com or urn:example:api")
	}

	if !slices.Contains(SigningAlgorithms, a.SigningAlgorithm) {
		return fmt.Errorf("signing_algorithm must be one of: %s", strings.Join(SigningAlgorithms, ", "))
	}

	if a.TokenLifetime != 0 && (a.TokenLifetime < minAPITokenLifetime || a.TokenLifetime > maxAPITokenLifetime) {
		return fmt.Errorf("token_lifetime must be between %d and %d seconds, or 0 to use the application's", minAPITokenLifetime, maxAPITokenLifetime)
	}

	seen := map[string]bool{}
	for _, scope := range a.Scopes {
		switch {
		case !scopeNamePattern.MatchString(scope.Name) || len(scope.Name) > 128:
			return fmt.Errorf("scopes: %q must be lower case words joined by : . - or _, such as orders:read", scope.Name)
		case slices.Contains(Scopes, scope.Name):
			return fmt.Errorf("scopes: %q is an OpenID Connect scope and cannot be an API scope", scope.Name)
		case seen[scope.Name]:
			return fmt.Errorf("scopes: %q is listed twice", scope.Name)
		case len(scope.Description) > 255:
			return fmt.Errorf("scopes: the description of %q must be at most 255 characters", scope.Name)
		}
		seen[scope.Name] = true
	}

	return nil
}
