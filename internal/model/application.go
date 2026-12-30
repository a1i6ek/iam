package model

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/crypto/jose"
)

// Application is an OAuth client. It follows RFC 7591 metadata and RFC 9700:
// exact redirect URI matching, no implicit or password grants, and PKCE for
// clients that cannot keep a secret. Its roles mean something only within it.
type Application struct {
	Base

	Name        string `gorm:"size:100;not null" json:"name"`
	Description string `gorm:"size:255;not null;default:''" json:"description"`
	// Profile is the kind of client, and decides what the application may use:
	// Normalize applies it and Validate refuses what it forbids, on every save.
	Profile Profile `gorm:"type:varchar(16);not null;check:chk_applications_profile,profile IN ('web','spa','native','desktop','machine')" json:"profile"`

	// LogoURL and ClientURI are shown on the sign-in pages, and on the
	// consent page when the application's login flow has that step.
	LogoURL    string `gorm:"size:512;not null;default:''" json:"logo_url"`
	WebsiteURL string `gorm:"size:512;not null;default:''" json:"website_url"`

	PrivacyURL string `gorm:"size:512;not null;default:''" json:"privacy_url"`
	TermsURL   string `gorm:"size:512;not null;default:''" json:"terms_url"`

	AllowRegistration bool `gorm:"not null" json:"allow_registration"`

	ClientID string `gorm:"size:64;uniqueIndex;not null" json:"client_id"`

	ClientSecretHash string     `gorm:"size:64;not null;default:''" json:"-"`
	SecretHint       string     `gorm:"size:8;not null;default:''" json:"secret_hint"`
	SecretCreatedAt  *time.Time `json:"secret_created_at"`
	// PreviousSecretHash is the secret a rotation replaced, kept hashed for
	// the overlap its administrator chose, so the client can be given the
	// new one before the old stops working. Empty with none.
	PreviousSecretHash      string     `gorm:"size:64;not null;default:''" json:"-"`
	PreviousSecretExpiresAt *time.Time `json:"previous_secret_expires_at"`

	TokenAuthMethod AuthMethod `gorm:"type:varchar(32);not null;check:chk_applications_token_auth_method,token_auth_method IN ('client_secret_basic','client_secret_post','private_key_jwt','none')" json:"token_auth_method"`

	// JWKS or JWKSURI holds the public keys a private_key_jwt client signs
	// its assertions with (RFC 7523 §2.2): inline, or at an address of the
	// client's, fetched through the outbound client. Exactly one is set for
	// that method, neither for any other.
	JWKS    []jose.JWK `gorm:"type:jsonb;serializer:json" json:"jwks"`
	JWKSURI string     `gorm:"size:512;not null;default:''" json:"jwks_uri"`

	GrantTypes             []string `gorm:"type:jsonb;serializer:json" json:"grant_types"`
	RedirectURIs           []string `gorm:"type:jsonb;serializer:json" json:"redirect_uris"`
	PostLogoutRedirectURIs []string `gorm:"type:jsonb;serializer:json" json:"post_logout_redirect_uris"`
	// AllowedOrigins are the origins a browser may call the provider's
	// endpoints from for it (AllowsOrigin); empty, a web or SPA application
	// allows its redirect URIs' origins.
	AllowedOrigins []string `gorm:"type:jsonb;serializer:json" json:"allowed_origins"`
	// IOSAppIDs (TEAMID.bundle.id) and AndroidApps are a mobile app's
	// builds, published from the sign-in origin (apple-app-site-association,
	// assetlinks.json) so the app may offer the sign-in pages' passkeys.
	IOSAppIDs   StringList  `gorm:"type:jsonb;serializer:json" json:"ios_app_ids"`
	AndroidApps AndroidApps `gorm:"type:jsonb;serializer:json" json:"android_apps"`
	Scopes      []string    `gorm:"type:jsonb;serializer:json" json:"scopes"`

	// BackchannelLogoutURI is told, server to server, when a session the
	// application signed someone in through ends (OpenID Connect
	// Back-Channel Logout 1.0). Empty, it is not told.
	BackchannelLogoutURI string `gorm:"size:512;not null;default:''" json:"backchannel_logout_uri"`

	// RequirePushedRequests refuses an authorization request the application
	// did not push first (RFC 9126 §6), so its parameters never travel in a
	// browser's address.
	RequirePushedRequests bool `gorm:"not null" json:"require_pushed_authorization_requests"`

	// NativeSignIn lets the application sign people in from its own screens,
	// through the native sign-in API, under its login flow: a first-party mobile
	// or desktop app only.
	NativeSignIn bool `gorm:"not null;default:false" json:"native_sign_in"`
	// AppAttestation holds a native sign-in to proof that it comes from a
	// genuine build of the app on a genuine device: App Attest against
	// IOSAppIDs, Play Integrity against AndroidApps.
	AppAttestation AttestationMode `gorm:"type:varchar(16);not null;default:'off';check:chk_applications_app_attestation,app_attestation IN ('off','monitor','required')" json:"app_attestation"`
	// AttestationAllowsDevelopment accepts development builds: App Attest's
	// development environment, and an Android build Play does not know.
	AttestationAllowsDevelopment bool `gorm:"not null;default:false" json:"attestation_allows_development"`
	// The Play Console's response encryption keys, so integrity tokens are
	// opened here: the AES key, sealed, and the public key that signs them.
	PlayIntegrityDecryptionKey   []byte        `json:"-"`
	PlayIntegrityVerificationKey string        `gorm:"size:512;not null;default:''" json:"play_integrity_verification_key"`
	PlayIntegrityDeviceVerdict   DeviceVerdict `gorm:"type:varchar(16);not null;default:'device';check:chk_applications_play_integrity_device_verdict,play_integrity_device_verdict IN ('basic','device','strong')" json:"play_integrity_device_verdict"`

	AccessTokenLifetime int `gorm:"not null" json:"access_token_lifetime"`
	IDTokenLifetime     int `gorm:"not null" json:"id_token_lifetime"`
	// RefreshTokenIdleLifetime is how long people stay signed in to the
	// application unused: an application with the refresh_token grant gets a
	// refresh token at every sign-in, and each lasts this long from its issue,
	// so a family in use goes on until it is revoked.
	RefreshTokenIdleLifetime int `gorm:"not null" json:"refresh_token_idle_lifetime"`

	// IDTokenSigningAlg signs the application's ID tokens and logout tokens
	// (id_token_signed_response_alg): DefaultSigningAlgorithm unless chosen
	// otherwise, or RS256 for one that registers itself (OpenID Connect
	// Dynamic Client Registration §2).
	IDTokenSigningAlg string `gorm:"column:id_token_signed_response_alg;type:varchar(8);not null;default:'ES256';check:chk_applications_id_token_signed_response_alg,id_token_signed_response_alg IN ('RS256','PS256','ES256')" json:"id_token_signed_response_alg"`

	AssertRoles           bool `gorm:"not null" json:"assert_roles"`
	RequireRoleAssignment bool `gorm:"not null;default:false" json:"require_role_assignment"`

	LoginFlowID *uuid.UUID `gorm:"type:uuid;index" json:"login_flow_id"`
	LoginFlow   *LoginFlow `gorm:"constraint:OnDelete:SET NULL" json:"-"`

	IsEnabled bool `gorm:"not null" json:"is_enabled"`

	// LastUsedAt is when the application last got a token, to the minute
	// (TouchApplication): what the panel shows as its last activity.
	LastUsedAt *time.Time `json:"last_used_at"`
}

func (Application) TableName() string {
	return "applications"
}

// NewApplication is an application of the profile with the settings it starts
// with, so making one takes a name and, for one that signs users in, where to
// send them back. A web app and a machine get a secret, a public client nothing;
// every client uses PKCE, which needs no setting. One that signs people in may
// ask for their address and their number alike: an account has either, or both.
func NewApplication(profile Profile) Application {
	app := Application{
		Profile:                    profile,
		IsEnabled:                  true,
		AssertRoles:                true,
		AllowRegistration:          profile != ProfileMachine,
		IDTokenSigningAlg:          DefaultSigningAlgorithm,
		AppAttestation:             AttestationOff,
		PlayIntegrityDeviceVerdict: VerdictDevice,
		AccessTokenLifetime:        DefaultAccessTokenLifetime,
		IDTokenLifetime:            DefaultIDTokenLifetime,
		RefreshTokenIdleLifetime:   DefaultRefreshTokenIdleLifetime,
		GrantTypes:                 []string{GrantAuthorizationCode, GrantRefreshToken},
		Scopes:                     []string{ScopeOpenID, ScopeProfile, ScopePhone, ScopeEmail},
		TokenAuthMethod:            AuthNone,
	}

	switch profile {
	case ProfileWeb:
		app.TokenAuthMethod = AuthClientSecretBasic
	case ProfileDesktop:
		app.GrantTypes = append(app.GrantTypes, GrantDeviceCode)
	case ProfileMachine:
		app.TokenAuthMethod = AuthClientSecretBasic
		app.GrantTypes = []string{GrantClientCredentials}
		app.Scopes = []string{}
		app.AccessTokenLifetime = MaxMachineTokenLifetime
	}

	app.Normalize()
	return app
}

// MaxAllowedOrigins is how many origins an application may list.
const MaxAllowedOrigins = 20

const MaxClientKeys = 10

// The grants an application may use. The implicit and resource owner password
// grants are left out on purpose: RFC 9700 says not to use them.
const (
	GrantAuthorizationCode = "authorization_code"
	GrantRefreshToken      = "refresh_token"
	GrantClientCredentials = "client_credentials"
	// GrantDeviceCode is the device authorization grant (RFC 8628).
	GrantDeviceCode = "urn:ietf:params:oauth:grant-type:device_code"
)

var GrantTypes = []string{GrantAuthorizationCode, GrantRefreshToken, GrantClientCredentials, GrantDeviceCode}

const (
	ScopeOpenID        = "openid"
	ScopeProfile       = "profile"
	ScopeEmail         = "email"
	ScopePhone         = "phone"
	ScopeOfflineAccess = "offline_access"
	ScopeRoles         = "roles"
)

var Scopes = []string{ScopeOpenID, ScopeProfile, ScopePhone, ScopeEmail, ScopeOfflineAccess, ScopeRoles}

const (
	// DefaultAccessTokenLifetime is short: an API checks an access token on
	// its own, so a revoked one is only refused by this server's endpoints
	// until it expires.
	DefaultAccessTokenLifetime = 10 * 60
	DefaultIDTokenLifetime     = 60 * 60
	// DefaultRefreshTokenIdleLifetime is how long an application may go
	// unopened before its person signs in again: six months, as Telegram
	// ends a session unused for that long.
	DefaultRefreshTokenIdleLifetime = 180 * 24 * 60 * 60
)

const MaxAccessTokenLifetime = 60 * 60

const (
	minTokenLifetime            = 60
	maxAccessTokenLifetime      = MaxAccessTokenLifetime
	maxIDTokenLifetime          = 24 * 60 * 60
	maxRefreshTokenIdleLifetime = 365 * 24 * 60 * 60
)

func (a Application) ResponseTypes() []string {
	if slices.Contains(a.GrantTypes, GrantAuthorizationCode) {
		return []string{"code"}
	}

	return []string{}
}

func (a Application) SignsUsersIn() bool {
	return slices.Contains(a.GrantTypes, GrantAuthorizationCode) || slices.Contains(a.GrantTypes, GrantDeviceCode)
}

// HasSecret says the application authenticates with a client secret.
func (a Application) HasSecret() bool {
	return a.TokenAuthMethod == AuthClientSecretBasic || a.TokenAuthMethod == AuthClientSecretPost
}

// Confidential says whether the application proves who it is at the token
// endpoint: a secret, a signed assertion or a certificate. A public one
// cannot, so whatever it is allowed is allowed to anyone holding its id.
func (a Application) Confidential() bool {
	return a.TokenAuthMethod != AuthNone
}

func (a *Application) Normalize() {
	switch {
	case a.Profile.Public():
		a.TokenAuthMethod = AuthNone
	case a.Profile == ProfileMachine:
	case a.TokenAuthMethod == "" || a.TokenAuthMethod == AuthNone:
		a.TokenAuthMethod = AuthClientSecretBasic
	}

	if a.Profile != ProfileNative {
		a.IOSAppIDs, a.AndroidApps = nil, nil
	}
	for i := range a.IOSAppIDs {
		a.IOSAppIDs[i] = strings.TrimSpace(a.IOSAppIDs[i])
	}
	for i := range a.AndroidApps {
		a.AndroidApps[i].PackageName = strings.TrimSpace(a.AndroidApps[i].PackageName)
		for j, fingerprint := range a.AndroidApps[i].Fingerprints {
			a.AndroidApps[i].Fingerprints[j] = strings.ToUpper(strings.TrimSpace(fingerprint))
		}
	}

	if a.Profile == ProfileMachine {
		// A service signs its assertions with its key, or sends a secret. It is
		// never public, and never in a browser. One that names no way but brings
		// keys signs with them.
		if !slices.Contains(MachineAuthMethods, a.TokenAuthMethod) {
			a.TokenAuthMethod = AuthClientSecretBasic
			if len(a.JWKS) > 0 || strings.TrimSpace(a.JWKSURI) != "" {
				a.TokenAuthMethod = AuthPrivateKeyJWT
			}
		}
		a.AllowedOrigins = []string{}
		a.AllowRegistration = false
		a.GrantTypes = []string{GrantClientCredentials}
		a.RedirectURIs = []string{}
		a.PostLogoutRedirectURIs = []string{}
		a.BackchannelLogoutURI = ""
		a.Scopes = []string{}
		a.RequireRoleAssignment = false
		a.RequirePushedRequests = false
	}

	// Keys are a private_key_jwt client's alone, and a client that does not
	// authenticate with a secret keeps none: one left from before would be a
	// credential nobody uses.
	if !a.HasSecret() {
		a.ClientSecretHash, a.SecretHint, a.SecretCreatedAt = "", "", nil
		a.PreviousSecretHash, a.PreviousSecretExpiresAt = "", nil
	}
	if a.TokenAuthMethod != AuthPrivateKeyJWT {
		a.JWKS, a.JWKSURI = nil, ""
	}
	a.JWKSURI = strings.TrimSpace(a.JWKSURI)

	if a.IDTokenSigningAlg == "" {
		a.IDTokenSigningAlg = DefaultSigningAlgorithm
	}
	if a.AppAttestation == "" {
		a.AppAttestation = AttestationOff
	}
	if a.PlayIntegrityDeviceVerdict == "" {
		a.PlayIntegrityDeviceVerdict = VerdictDevice
	}
	a.PlayIntegrityVerificationKey = strings.TrimSpace(a.PlayIntegrityVerificationKey)

	a.GrantTypes = ordered(a.GrantTypes, GrantTypes)
	a.Scopes = ordered(a.Scopes, Scopes)
	a.RedirectURIs = tidyURIs(a.RedirectURIs)
	a.PostLogoutRedirectURIs = tidyURIs(a.PostLogoutRedirectURIs)
	a.AllowedOrigins = tidyOrigins(a.AllowedOrigins)
	a.BackchannelLogoutURI = strings.TrimSpace(a.BackchannelLogoutURI)
}

func (a Application) Validate() error {
	if !a.Profile.Valid() {
		return fmt.Errorf("profile must be one of: web, spa, native, desktop, machine")
	}
	if err := a.checkAppBuilds(); err != nil {
		return err
	}
	if err := a.checkAttestation(); err != nil {
		return err
	}

	if !slices.Contains(AuthMethods, a.TokenAuthMethod) {
		return fmt.Errorf("token_auth_method must be one of: client_secret_basic, client_secret_post, private_key_jwt, none")
	}

	if a.TokenAuthMethod == AuthPrivateKeyJWT {
		if err := a.checkKeys(); err != nil {
			return err
		}
	}

	if !slices.Contains(SigningAlgorithms, a.IDTokenSigningAlg) {
		return fmt.Errorf("id_token_signed_response_alg must be one of: %s", strings.Join(SigningAlgorithms, ", "))
	}

	for _, grant := range a.GrantTypes {
		if !slices.Contains(GrantTypes, grant) {
			return fmt.Errorf("grant_types: %q is not offered (implicit and password grants are not supported)", grant)
		}
	}

	for _, scope := range a.Scopes {
		if !slices.Contains(Scopes, scope) {
			return fmt.Errorf("scopes: %q is not a scope", scope)
		}
	}

	code := slices.Contains(a.GrantTypes, GrantAuthorizationCode)
	device := slices.Contains(a.GrantTypes, GrantDeviceCode)

	if a.NativeSignIn {
		switch {
		case !a.Profile.SignsInNatively():
			return fmt.Errorf("native_sign_in: only a native or desktop application signs people in from its own screens")
		case !code:
			return fmt.Errorf("native_sign_in: the native sign-in ends in an authorization code, so it needs authorization_code")
		}
	}

	switch a.Profile {
	case ProfileMachine:
	case ProfileWeb, ProfileSPA, ProfileNative, ProfileDesktop:
		if !code && !device {
			return fmt.Errorf("grant_types: a %s application signs users in, so it needs authorization_code or the device code grant", a.Profile)
		}
		if a.Profile.Public() && slices.Contains(a.GrantTypes, GrantClientCredentials) {
			return fmt.Errorf("grant_types: a public client has no secret, so it cannot use client_credentials")
		}
	}

	if slices.Contains(a.GrantTypes, GrantRefreshToken) && !code && !device {
		return fmt.Errorf("grant_types: refresh_token needs authorization_code or the device code grant")
	}

	if code && len(a.RedirectURIs) == 0 {
		return fmt.Errorf("redirect_uris: authorization_code needs at least one redirect URI")
	}

	for _, uri := range a.RedirectURIs {
		if err := a.checkRedirectURI(uri); err != nil {
			return fmt.Errorf("redirect_uris: %w", err)
		}
	}

	for _, uri := range a.PostLogoutRedirectURIs {
		if err := a.checkRedirectURI(uri); err != nil {
			return fmt.Errorf("post_logout_redirect_uris: %w", err)
		}
	}

	if len(a.AllowedOrigins) > MaxAllowedOrigins {
		return fmt.Errorf("allowed_origins: at most %d", MaxAllowedOrigins)
	}
	for _, origin := range a.AllowedOrigins {
		if err := a.checkOrigin(origin); err != nil {
			return fmt.Errorf("allowed_origins: %w", err)
		}
	}

	if a.BackchannelLogoutURI != "" {
		if err := checkLogoutURI(a.BackchannelLogoutURI); err != nil {
			return fmt.Errorf("backchannel_logout_uri: %w", err)
		}
	}

	// Plain http is fine for links, but logo_url is loaded as an image on an
	// https page, where browsers block http.
	links := []struct{ name, value string }{
		{"website_url", a.WebsiteURL},
		{"privacy_url", a.PrivacyURL},
		{"terms_url", a.TermsURL},
	}
	for _, link := range links {
		if link.value == "" {
			continue
		}
		if parsed, err := url.Parse(link.value); err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
			return fmt.Errorf("%s must be an http or https URL", link.name)
		}
	}

	if a.LogoURL != "" {
		if parsed, err := url.Parse(a.LogoURL); err != nil || parsed.Scheme != "https" || parsed.Host == "" {
			return fmt.Errorf("logo_url must be an https URL")
		}
	}

	lifetimes := []struct {
		name  string
		value int
		max   int
	}{
		{"access_token_lifetime", a.AccessTokenLifetime, a.maxAccessTokenLifetime()},
		{"id_token_lifetime", a.IDTokenLifetime, maxIDTokenLifetime},
		{"refresh_token_idle_lifetime", a.RefreshTokenIdleLifetime, maxRefreshTokenIdleLifetime},
	}
	for _, lifetime := range lifetimes {
		if lifetime.value < minTokenLifetime || lifetime.value > lifetime.max {
			return fmt.Errorf("%s must be between %d and %d seconds", lifetime.name, minTokenLifetime, lifetime.max)
		}
	}

	return nil
}

const MaxMachineTokenLifetime = 15 * 60

func (a Application) AccessLifetimeFor(api *API) int {
	lifetime := a.AccessTokenLifetime
	if api != nil && api.TokenLifetime > 0 {
		lifetime = api.TokenLifetime
	}
	return min(lifetime, a.maxAccessTokenLifetime())
}

func (a Application) maxAccessTokenLifetime() int {
	if a.Profile == ProfileMachine {
		return MaxMachineTokenLifetime
	}
	return maxAccessTokenLifetime
}

func ordered(values, catalog []string) []string {
	out := []string{}
	for _, known := range catalog {
		if slices.Contains(values, known) {
			out = append(out, known)
		}
	}

	for _, value := range values {
		if !slices.Contains(out, value) {
			out = append(out, value)
		}
	}

	return out
}
