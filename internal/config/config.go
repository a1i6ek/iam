// Package config reads the server's settings from the environment and .env, and
// refuses ones that cannot work.
package config

import (
	"fmt"
	"log/slog"
	"net/url"
	"time"
)

type Config struct {
	// Mode is prod or dev (MODE). Development signs in with fixed codes and
	// sends none; it is refused unless every address is on this machine, so
	// it never reaches a server.
	Mode Mode

	// AuthAddr, MyAddr and AdminAddr are the three APIs' listeners: the provider
	// and the sign-in pages' API, the account API that my.<domain> calls, and
	// the admin API. Each is reached only by its own app's server: keep them on
	// an internal interface.
	AuthAddr  string
	MyAddr    string
	AdminAddr string

	// MetricsAddr serves Prometheus's /metrics, apart from the API; empty
	// serves none. Only the scraper should reach it.
	MetricsAddr string

	Issuer string

	// SignInURL is where the provider sends browsers to sign in: the auth
	// app, always the issuer's site.
	SignInURL string

	// MyURL is the account app (my.<domain>): the built-in my application's
	// redirects, and the only origin the account API takes changes from.
	MyURL string

	// MyClientSecret is the built-in my application's secret, which the my
	// app's server signs in with; empty leaves the account app unable to sign
	// anybody in.
	MyClientSecret string

	// PasskeyRPID is the WebAuthn relying party ID users' passkeys are bound to
	// (IAM_PASSKEY_RP_ID): the sign-in pages' host, or a parent domain of it so
	// other sites on that domain may use the same passkeys. It can never change
	// once anybody has a passkey.
	PasskeyRPID string

	AdminURL string

	SecureUserCookies  bool
	SecureAdminCookies bool

	KeyRotation time.Duration

	AuditRetention time.Duration

	AdminMFARequired bool

	RateLimit int

	// RequirePushedRequests refuses, for every application, an
	// authorization request not pushed first (RFC 9126 §5).
	RequirePushedRequests bool

	// LogLevel is the least severe line the server writes: debug, info, warn
	// or error.
	LogLevel slog.Level

	// TrustedProxies are the proxies whose X-Forwarded-For is believed. Empty
	// believes no one. Behind a proxy it must be set, or every request (and the
	// rate limit) counts as the proxy's.
	TrustedProxies []string

	// Ignored are the settings that are set but no longer do anything, each
	// with why, for the server to warn of.
	Ignored []string

	// SecretKey seals stored private keys and secrets. Losing it signs everyone
	// out; leaking it with the database lets anyone sign tokens.
	SecretKey string
	// OldSecretKeys are the keys before SecretKey (IAM_OLD_SECRET_KEYS): what
	// they sealed still opens until `keys reseal` seals it again under
	// SecretKey, after which they can be dropped.
	OldSecretKeys []string
	// PwnedPasswordsURL is the breached-password range API new passwords are
	// checked against, "" for no check.
	PwnedPasswordsURL string

	// Organization, Mail and Phone seed the organisation's, the mail
	// server's and the phone channels' settings, until an administrator saves
	// those in the admin panel.
	Organization Organization
	Mail         Mail
	Phone        Phone

	DB DB

	Redis Redis

	// Insecure names each plain http URL IAM_ALLOW_INSECURE_HTTP let
	// through that would otherwise have stopped the server; the server warns
	// of each as it starts. Empty without it.
	Insecure []string
}

type Mode string

const (
	Production  Mode = "prod"
	Development Mode = "dev"
)

const modeSetting = "MODE"

func (c Config) Development() bool {
	return c.Mode == Development
}

func Origin(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}

	return parsed.Scheme + "://" + parsed.Host
}

const (
	minHexSecretKeyLength  = 64
	minHexSecretKeyDigits  = 8
	minSecretKeyCharacters = 43
	minSecretKeyDistinct   = 16
)

type Organization struct {
	Name         string
	SupportEmail string
	SupportPhone string
	TermsURL     string
	PrivacyURL   string
	Timezone     string
}

func (o Organization) IsSet() bool {
	return o != Organization{}
}

type Mail struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

type Phone struct {
	TelegramToken string

	WhatsAppPhoneNumberID string
	WhatsAppToken         string
	WhatsAppTemplate      string
	WhatsAppLanguage      string

	// TelegramURL and WhatsAppURL replace the services' own addresses, for
	// tests against stand-ins; "" is the real service.
	TelegramURL string
	WhatsAppURL string
}

func (p Phone) IsSet() bool {
	return p.TelegramToken != "" || p.WhatsAppPhoneNumberID != "" || p.WhatsAppToken != "" || p.WhatsAppTemplate != ""
}

type DB struct {
	Driver string
	DSN    string
	// MigrateDSN is the schema owner's, used only to migrate; the server then
	// runs as DSN's user, which may read and write rows and nothing more.
	// Empty migrates as DSN's user.
	MigrateDSN string
	TimeZone   string
	LogQueries bool
	Migrate    bool

	MaxConns int
	// StatementTimeout and IdleInTransactionTimeout are Postgres's own
	// limits on each connection: a query, or a transaction left open, past
	// them is ended by the database rather than held for ever.
	StatementTimeout         time.Duration
	IdleInTransactionTimeout time.Duration
}

type Redis struct {
	Host      string
	Port      int
	Username  string
	Password  string
	TLS       bool
	CacheDB   int
	SessionDB int
	Prefix    string
}

func (r Redis) Enabled() bool {
	return r.Host != ""
}

func (r Redis) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}
