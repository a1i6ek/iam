package model

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var domainPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

// SSOConnection is an organisation's identity provider over OpenID Connect
// or SAML 2.0. It signs in only addresses at its Domains, each once it is proved
// in DNS (SSODomainVerification); EnforceDomains makes those people use it. Its client secret and
// signing key are sealed.
type SSOConnection struct {
	Base

	// Slug is part of the addresses given to the provider (callback, ACS,
	// metadata), so it never changes.
	Slug string `gorm:"size:64;not null;uniqueIndex" json:"slug"`

	Name      string      `gorm:"size:100;not null" json:"name"`
	Protocol  SSOProtocol `gorm:"type:varchar(8);not null;check:chk_sso_connections_protocol,protocol IN ('oidc','saml')" json:"protocol"`
	IsEnabled bool        `gorm:"not null" json:"is_enabled"`

	// Domains the connection signs people in for, lower case, each owned by one
	// connection at most. One not proved yet signs nobody in and is required
	// of nobody.
	Domains StringList `gorm:"type:jsonb;serializer:json;not null" json:"domains"`

	EnforceDomains bool `gorm:"not null" json:"enforce_domains"`

	// ShowOnLogin puts a button for the connection on the sign-in page. Off,
	// people reach it by typing an address at one of its domains.
	ShowOnLogin bool `gorm:"not null" json:"show_on_login"`

	// OpenID Connect: the issuer, whose discovery document says everything
	// else, and the client this server is registered as there.
	Issuer       string     `gorm:"size:512;not null;default:''" json:"issuer"`
	ClientID     string     `gorm:"size:255;not null;default:''" json:"client_id"`
	ClientSecret []byte     `gorm:"type:bytea" json:"-"`
	Scopes       StringList `gorm:"type:jsonb;serializer:json" json:"scopes"`
	// ClientAuth is how this server proves itself at the provider's token
	// endpoint: its client secret, or an assertion signed with the
	// connection's own key (SPKey), published at JWKSURLFor.
	ClientAuth SSOClientAuth `gorm:"type:varchar(16);not null;default:'client_secret';check:chk_sso_connections_client_auth,client_auth IN ('client_secret','private_key_jwt')" json:"client_auth"`
	// AssumeEmailVerified takes an address the provider sends without
	// email_verified as proved; off, it is refused as an unverified one is.
	// Some providers (Microsoft Entra among them) never send the claim. An
	// explicit email_verified false is refused either way.
	AssumeEmailVerified bool `gorm:"not null" json:"assume_email_verified"`

	// SAML 2.0: the provider's metadata (from MetadataURL or pasted) with its
	// entity ID, sign-in address and signing certificate.
	MetadataURL string `gorm:"size:1024;not null;default:''" json:"metadata_url"`
	Metadata    string `gorm:"type:text;not null;default:''" json:"metadata"`
	// MetadataCheckedAt is when the metadata was last read from MetadataURL,
	// and MetadataError why that failed, "" when it did not: the copy kept
	// is the last good one (SAMLMetadataRefresh).
	MetadataCheckedAt *time.Time      `json:"metadata_checked_at,omitempty"`
	MetadataError     string          `gorm:"size:512;not null;default:''" json:"metadata_error"`
	NameIDFormat      SSONameIDFormat `gorm:"type:varchar(16);not null;default:'';check:chk_sso_connections_name_id_format,name_id_format IN ('','email','persistent','unspecified')" json:"name_id_format"`
	// SignRequests signs the authentication requests sent to the provider,
	// for the providers that require it.
	SignRequests  bool   `gorm:"not null" json:"sign_requests"`
	SPKey         []byte `gorm:"type:bytea" json:"-"`
	SPCertificate string `gorm:"type:text;not null;default:''" json:"sp_certificate"`

	Matching    SSOMatching `gorm:"type:varchar(16);not null;check:chk_sso_connections_matching,matching IN ('link','deny')" json:"matching"`
	CreateUsers bool        `gorm:"not null" json:"create_users"`
	// SyncProfile rewrites the user's name from the provider on every sign-in:
	// the provider is where it is kept.
	SyncProfile bool `gorm:"not null" json:"sync_profile"`

	// The names of the claims or attributes to read. Empty is the protocol's
	// usual ones (SSOAttributeDefaults).
	EmailAttribute     string `gorm:"size:255;not null;default:''" json:"email_attribute"`
	FirstNameAttribute string `gorm:"size:255;not null;default:''" json:"first_name_attribute"`
	LastNameAttribute  string `gorm:"size:255;not null;default:''" json:"last_name_attribute"`
	GroupsAttribute    string `gorm:"size:255;not null;default:''" json:"groups_attribute"`

	RoleMappings SSORoleMappings `gorm:"type:jsonb;serializer:json;not null" json:"role_mappings"`
	// SyncRoles also takes a mapped role away from someone no longer in its
	// group. Off, mapped roles are only ever added.
	SyncRoles bool `gorm:"not null" json:"sync_roles"`

	// LimitApplications holds a sign-in through the connection to
	// Applications, and to the person's own account; off, it reaches every
	// one. A flag of its own, so an empty list never means all of them.
	LimitApplications bool        `gorm:"not null" json:"limit_applications"`
	Applications      []uuid.UUID `gorm:"type:jsonb;serializer:json;not null" json:"applications"`

	// SessionLifetimeHours is the longest a sign-in through the connection
	// lasts, however much it is used, so someone the provider no longer lets
	// in is out by then. Zero: as long as the login flow says.
	SessionLifetimeHours int `gorm:"not null;default:0" json:"session_lifetime_hours"`

	// SecondFactor is who answers for the second factor a login flow that
	// requires one asks of the people this connection signs in: this
	// server, with the account's own factor (local), or the provider, when
	// its answer shows one (provider) — falling back to the account's own
	// factor when it does not.
	SecondFactor SSOSecondFactor `gorm:"type:varchar(8);not null;default:'local';check:chk_sso_connections_second_factor,second_factor IN ('local','provider')" json:"second_factor"`
	// AcceptedAMR are the values of an OpenID Connect id_token's amr that
	// count as the provider's second factor.
	AcceptedAMR StringList `gorm:"type:jsonb;serializer:json;not null" json:"accepted_amr"`
	// MFAContexts are the SAML AuthnContextClassRef values that count as the
	// provider's second factor: SAML names no standard one.
	MFAContexts StringList `gorm:"type:jsonb;serializer:json;not null" json:"mfa_contexts"`
}

func (SSOConnection) TableName() string {
	return "sso_connections"
}

func (c *SSOConnection) BeforeSave(*gorm.DB) error {
	if c.SecondFactor == "" {
		c.SecondFactor = SSOSecondFactorLocal
	}
	if c.AcceptedAMR == nil {
		c.AcceptedAMR = slices.Clone(DefaultAcceptedAMR)
	}
	if c.MFAContexts == nil {
		c.MFAContexts = StringList{}
	}
	if c.Applications == nil {
		c.Applications = []uuid.UUID{}
	}
	return nil
}

// MaxSSOSessionLifetimeHours is a year, as a login flow's.
const MaxSSOSessionLifetimeHours = 365 * 24

// Reaches says whether a sign-in through the connection may go to app. The
// account pages are always one: they show only the person's own account.
func (c SSOConnection) Reaches(app *Application) bool {
	return !c.LimitApplications || app.ClientID == MyClientID || slices.Contains(c.Applications, app.ID)
}

// EndsAt is when a sign-in made now through the connection ends whatever it is
// used for, nil when the connection sets no limit of its own.
func (c SSOConnection) EndsAt(now time.Time) *time.Time {
	if c.SessionLifetimeHours <= 0 {
		return nil
	}
	ends := now.Add(time.Duration(c.SessionLifetimeHours) * time.Hour)
	return &ends
}

type SSOClientAuth string

const (
	SSOClientSecret     SSOClientAuth = "client_secret"
	SSOClientPrivateKey SSOClientAuth = "private_key_jwt"
)

var SSOClientAuths = []SSOClientAuth{SSOClientSecret, SSOClientPrivateKey}

type SSOProtocol string

const (
	SSOProtocolOIDC SSOProtocol = "oidc"
	SSOProtocolSAML SSOProtocol = "saml"
)

type SSOSecondFactor string

const (
	SSOSecondFactorLocal    SSOSecondFactor = "local"
	SSOSecondFactorProvider SSOSecondFactor = "provider"
)

// DefaultAcceptedAMR is what an OpenID Connect provider's amr has to say for
// its sign-in to count as a second factor (RFC 8176's mfa).
var DefaultAcceptedAMR = StringList{AMRMultiFactor}

const MaxSecondFactorValues = 20

func (c SSOConnection) ProvedSecondFactor(said []string) bool {
	if c.SecondFactor != SSOSecondFactorProvider {
		return false
	}
	accepted := c.AcceptedAMR
	if c.Protocol == SSOProtocolSAML {
		accepted = c.MFAContexts
	}
	return slices.ContainsFunc(said, func(value string) bool { return value != "" && slices.Contains(accepted, value) })
}

type SSOMatching string

const (
	// SSOMatchLink signs them in to that account and connects the provider to
	// it: the provider is trusted for the domain, so it is the same person.
	SSOMatchLink SSOMatching = "link"
	SSOMatchDeny SSOMatching = "deny"
)

type SSONameIDFormat string

const (
	SSONameIDEmail       SSONameIDFormat = "email"
	SSONameIDPersistent  SSONameIDFormat = "persistent"
	SSONameIDUnspecified SSONameIDFormat = "unspecified"
)

func (f SSONameIDFormat) URN() string {
	switch f {
	case SSONameIDEmail:
		return "urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress"
	case SSONameIDPersistent:
		return "urn:oasis:names:tc:SAML:2.0:nameid-format:persistent"
	default:
		return "urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified"
	}
}

type SSORoleMapping struct {
	Group  string    `json:"group"`
	RoleID uuid.UUID `json:"role_id"`
}

type SSORoleMappings []SSORoleMapping

func (m SSORoleMappings) Roles() []uuid.UUID {
	var out []uuid.UUID
	for _, mapping := range m {
		if !slices.Contains(out, mapping.RoleID) {
			out = append(out, mapping.RoleID)
		}
	}

	return out
}

func (m SSORoleMappings) For(groups []string) []uuid.UUID {
	var out []uuid.UUID
	for _, mapping := range m {
		if slices.ContainsFunc(groups, func(group string) bool { return strings.EqualFold(group, mapping.Group) }) &&
			!slices.Contains(out, mapping.RoleID) {
			out = append(out, mapping.RoleID)
		}
	}

	return out
}

var SSOAttributeDefaults = map[SSOProtocol]map[string][]string{
	SSOProtocolOIDC: {
		"email":      {"email"},
		"first_name": {"given_name"},
		"last_name":  {"family_name"},
		"groups":     {"groups"},
	},
	SSOProtocolSAML: {
		"email": {
			"email", "mail", "emailAddress", "Email",
			"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress",
			"urn:oid:0.9.2342.19200300.100.1.3",
		},
		"first_name": {
			"firstName", "givenName", "given_name", "FirstName",
			"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/givenname",
			"urn:oid:2.5.4.42",
		},
		"last_name": {
			"lastName", "surname", "sn", "family_name", "LastName",
			"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/surname",
			"urn:oid:2.5.4.4",
		},
		"groups": {
			"groups", "memberOf", "Groups",
			"http://schemas.microsoft.com/ws/2008/06/identity/claims/groups",
			"http://schemas.xmlsoap.org/claims/Group",
		},
	},
}

func (c SSOConnection) Attribute(what string) []string {
	named := map[string]string{
		"email":      c.EmailAttribute,
		"first_name": c.FirstNameAttribute,
		"last_name":  c.LastNameAttribute,
		"groups":     c.GroupsAttribute,
	}[what]

	if strings.TrimSpace(named) != "" {
		return []string{strings.TrimSpace(named)}
	}

	return SSOAttributeDefaults[c.Protocol][what]
}

func (c SSOConnection) AskedScopes() []string {
	scopes := []string{"openid", "email", "profile"}
	if len(c.Scopes) > 0 {
		scopes = append([]string{"openid"}, c.Scopes...)
	}

	return slices.Compact(slices.DeleteFunc(slices.Clone(scopes), func(scope string) bool {
		return strings.TrimSpace(scope) == ""
	}))
}

func (c SSOConnection) OwnsEmail(email string) bool {
	_, domain, ok := strings.Cut(strings.ToLower(strings.TrimSpace(email)), "@")
	return ok && slices.Contains(c.Domains, domain)
}

func (c SSOConnection) CallbackURL(issuer string) string { return c.base(issuer) + "/callback" }
func (c SSOConnection) ACSURL(issuer string) string      { return c.base(issuer) + "/acs" }

const (
	SAMLMetadataRefresh      = 24 * time.Hour
	SAMLMetadataRetryFailure = time.Hour
)

func (c SSOConnection) JWKSURLFor(issuer string) string {
	return c.base(issuer) + "/jwks"
}

func (c SSOConnection) MetadataURLFor(issuer string) string {
	return c.base(issuer) + "/metadata"
}
func (c SSOConnection) EntityID(issuer string) string { return c.MetadataURLFor(issuer) }

func (c SSOConnection) base(issuer string) string {
	return strings.TrimRight(issuer, "/") + "/oauth2/sso/" + c.Slug
}

func ValidDomain(domain string) bool {
	return domainPattern.MatchString(domain)
}

func NormalizeDomain(domain string) string {
	return strings.TrimSuffix(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(domain)), "@"), ".")
}

func (c SSOConnection) Validate() error {
	switch {
	case !socialSlugPattern.MatchString(c.Slug) || len(c.Slug) > 64:
		return fmt.Errorf("slug must be lower case letters, numbers and dashes")
	case strings.TrimSpace(c.Name) == "" || len(c.Name) > 100:
		return fmt.Errorf("name is required, and at most 100 characters")
	case len(c.Domains) == 0:
		return fmt.Errorf("a connection signs in only addresses at its domains, so it needs one")
	case c.Matching != SSOMatchLink && c.Matching != SSOMatchDeny:
		return fmt.Errorf("matching must be link or deny")
	case c.LimitApplications && len(c.Applications) == 0:
		return fmt.Errorf("a connection held to some applications names at least one")
	case c.SessionLifetimeHours < 0 || c.SessionLifetimeHours > MaxSSOSessionLifetimeHours:
		return fmt.Errorf("a session lifetime is at most %d hours", MaxSSOSessionLifetimeHours)
	}

	for _, domain := range c.Domains {
		if domain != NormalizeDomain(domain) || !domainPattern.MatchString(domain) {
			return fmt.Errorf("%q is not a domain", domain)
		}
	}

	switch c.SecondFactor {
	case SSOSecondFactorLocal, SSOSecondFactorProvider:
	default:
		return fmt.Errorf("second factor must be local or provider")
	}
	for _, list := range []StringList{c.AcceptedAMR, c.MFAContexts} {
		if len(list) > MaxSecondFactorValues {
			return fmt.Errorf("at most %d accepted values", MaxSecondFactorValues)
		}
		for _, value := range list {
			if strings.TrimSpace(value) != value || value == "" || len(value) > 255 {
				return fmt.Errorf("%q is not an accepted value: no spaces around it, at most 255 characters", value)
			}
		}
	}
	if c.SecondFactor == SSOSecondFactorProvider {
		switch {
		case c.Protocol == SSOProtocolOIDC && len(c.AcceptedAMR) == 0:
			return fmt.Errorf("trusting the provider's second factor needs at least one accepted amr value")
		case c.Protocol == SSOProtocolSAML && len(c.MFAContexts) == 0:
			return fmt.Errorf("trusting the provider's second factor needs at least one authentication context, since SAML names none")
		}
	}

	for _, mapping := range c.RoleMappings {
		if strings.TrimSpace(mapping.Group) == "" || mapping.RoleID == uuid.Nil {
			return fmt.Errorf("every role mapping needs a group and a role")
		}
	}

	switch c.Protocol {
	case SSOProtocolOIDC:
		if parsed, err := url.Parse(c.Issuer); err != nil || parsed.Scheme != "https" && !IsLocalhost(parsed) || parsed.Host == "" {
			return fmt.Errorf("issuer must be an https URL")
		}
		if strings.TrimSpace(c.ClientID) == "" {
			return fmt.Errorf("client ID is required")
		}
	case SSOProtocolSAML:
		if strings.TrimSpace(c.Metadata) == "" && strings.TrimSpace(c.MetadataURL) == "" {
			return fmt.Errorf("SAML needs the identity provider's metadata, as a URL or pasted in")
		}
		switch c.NameIDFormat {
		case SSONameIDEmail, SSONameIDPersistent, SSONameIDUnspecified:
		default:
			return fmt.Errorf("name ID format must be email, persistent or unspecified")
		}
	default:
		return fmt.Errorf("protocol must be oidc or saml")
	}

	return nil
}

func IsLocalhost(u *url.URL) bool {
	host := u.Hostname()
	return u.Scheme == "http" && (host == "localhost" || host == "127.0.0.1" || host == "::1")
}

type SSOIdentity struct {
	Base

	UserID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	ConnectionID uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex:idx_sso_identities_subject,priority:1" json:"connection_id"`
	Subject      string     `gorm:"size:512;not null;uniqueIndex:idx_sso_identities_subject,priority:2" json:"subject"`
	Email        string     `gorm:"size:255;not null;default:''" json:"email"`
	LastLoginAt  *time.Time `json:"last_login_at"`

	Connection *SSOConnection `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	User       *User          `gorm:"constraint:OnDelete:CASCADE" json:"-"`
}

func (SSOIdentity) TableName() string {
	return "sso_identities"
}

type SSOLogin struct {
	Base

	StateHash    string    `gorm:"size:64;not null;uniqueIndex" json:"-"`
	ConnectionID uuid.UUID `gorm:"type:uuid;not null;index" json:"connection_id"`

	Verifier      string `gorm:"size:128;not null;default:''" json:"-"`
	Nonce         string `gorm:"size:128;not null;default:''" json:"-"`
	SAMLRequestID string `gorm:"size:128;not null;default:''" json:"-"`

	// RelayHash names a SAML sign-in to its provider (RelayState). It is not
	// the browser's state, so the secret that binds the sign-in to this
	// browser never passes through the provider.
	RelayHash string `gorm:"size:64;not null;default:'';uniqueIndex:idx_sso_logins_relay_hash,where:relay_hash <> ''" json:"-"`
	// SAMLResponse is the provider's answer, sealed, held from its cross-site
	// POST until this browser comes back for it with its state cookie.
	SAMLResponse string `gorm:"type:text;not null;default:''" json:"-"`

	Request string `gorm:"size:64;not null;default:''" json:"-"`
	Next    string `gorm:"size:512;not null;default:''" json:"-"`

	ExpiresAt time.Time `gorm:"not null;index" json:"-"`

	Connection *SSOConnection `gorm:"constraint:OnDelete:CASCADE" json:"-"`
}

func (SSOLogin) TableName() string {
	return "sso_logins"
}

type SAMLAssertion struct {
	Base

	// Hash is the SHA-256 of the connection and the assertion's own (signed)
	// ID.
	Hash      string    `gorm:"size:64;not null;uniqueIndex" json:"-"`
	ExpiresAt time.Time `gorm:"not null;index" json:"-"`
}

func (SAMLAssertion) TableName() string {
	return "saml_assertions"
}
