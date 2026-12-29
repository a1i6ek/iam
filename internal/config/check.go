package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/spf13/viper"
	"golang.org/x/net/publicsuffix"
)

// check refuses settings that cannot work, or that would be unsafe, and
// settles the few that depend on others.
func (c *Config) check(v *viper.Viper) error {
	allowInsecure := v.GetBool(env("ALLOW_INSECURE_HTTP"))

	for _, check := range []func() error{
		func() error { return c.checkCookies(v) },
		c.checkMode,
		c.checkSecrets,
		func() error { return c.checkURLs(allowInsecure) },
		c.checkPasskeyRPID,
		func() error { return c.checkChannelURLs(allowInsecure) },
		c.checkListeners,
		func() error { return c.checkPolicies(v) },
		c.checkDatabase,
		c.checkRedis,
	} {
		if err := check(); err != nil {
			return err
		}
	}

	c.noteIgnored(v)

	return nil
}

func (c *Config) checkCookies(v *viper.Viper) error {
	if v.IsSet(env("SECURE_COOKIES")) && v.GetString(env("SECURE_COOKIES")) != "" {
		secure := v.GetBool(env("SECURE_COOKIES"))
		// It may only turn Secure on: a session cookie sent over plain http
		// from an https site is one anybody on the path can read.
		if !secure && (c.SecureUserCookies || c.SecureAdminCookies) {
			return fmt.Errorf("%s=false cannot be used while %s or %s is https: it only turns Secure on, never off",
				env("SECURE_COOKIES"), env("ISSUER"), env("ADMIN_URL"))
		}
		c.SecureUserCookies = secure
		c.SecureAdminCookies = secure
	}

	return nil
}

func (c *Config) checkMode() error {
	if c.Mode != Production && c.Mode != Development {
		return fmt.Errorf("%s must be %s or %s, got %q", modeSetting, Production, Development, c.Mode)
	}

	return nil
}

func (c *Config) checkSecrets() error {
	// No default for the secret key: a default would be the same key
	// on every installation, which is no secret at all.
	if len(c.SecretKey) < minSecretKeyLength {
		return fmt.Errorf("%s must be at least %d characters; make one with: openssl rand -base64 32", env("SECRET_KEY"), minSecretKeyLength)
	}

	// A key a person typed can be guessed against a database dump, which
	// then opens every sealed secret in it: refused always, test setup or
	// not.
	if SecretKeyLooksWeak(c.SecretKey) {
		return fmt.Errorf("%s does not look like 32 random bytes: make one with `openssl rand -base64 32`",
			env("SECRET_KEY"))
	}
	for _, old := range c.OldSecretKeys {
		if old == c.SecretKey {
			return fmt.Errorf("%s holds %s itself: list only the keys before it", env("OLD_SECRET_KEYS"), env("SECRET_KEY"))
		}
	}

	// The my app proves itself with this secret: a short one can be guessed.
	if c.MyClientSecret != "" && len(c.MyClientSecret) < minSecretKeyLength {
		return fmt.Errorf("%s must be at least %d characters; make one with: openssl rand -base64 32", env("MY_CLIENT_SECRET"), minSecretKeyLength)
	}

	return nil
}

func (c *Config) checkURLs(allowInsecure bool) error {
	urls := []struct{ name, value string }{
		{env("ISSUER"), c.Issuer},
		{env("MY_URL"), c.MyURL},
		{env("ADMIN_URL"), c.AdminURL},
	}
	for _, setting := range urls {
		name, value := setting.name, setting.value
		if value == "" && name == env("MY_URL") {
			continue
		}
		parsed, err := url.Parse(value)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("%s must be an http or https URL, got %q", name, value)
		}
		// Over http beyond this machine every password, code and session
		// crosses the network in the clear.
		if parsed.Scheme == "http" && !loopback(parsed.Hostname()) {
			if !allowInsecure {
				return fmt.Errorf("%s is %q: plain http is only for localhost; use https, or set %s=true for a test setup",
					name, value, env("ALLOW_INSECURE_HTTP"))
			}
			c.Insecure = append(c.Insecure, name+" is plain http on "+parsed.Hostname())
		}
	}

	// Fixed codes let anybody in who knows the address: only where the
	// person signing in is the one at the keyboard.
	if c.Development() {
		for _, setting := range urls {
			if setting.value == "" {
				continue
			}
			parsed, _ := url.Parse(setting.value)
			if !loopback(parsed.Hostname()) {
				return fmt.Errorf("%s=%s signs in with fixed codes, so it runs only on this machine, but %s is %q",
					modeSetting, Development, setting.name, setting.value)
			}
		}
	}

	if c.MyURL == "" {
		return errors.New(env("MY_URL") + " is not set: the account app's address, such as https://my.example.com")
	}

	return nil
}

func (c *Config) checkPasskeyRPID() error {
	signIn := hostOf(c.SignInURL)
	account := hostOf(c.MyURL)

	id := c.PasskeyRPID
	if id == "" {
		// One host for both is that host; two need the domain they share,
		// so a passkey made on the account works on the sign-in pages.
		id = sharedDomain(signIn, account)
		if id == "" {
			return fmt.Errorf("%s (%s) and %s (%s) share no domain a passkey can be bound to: put them under one domain, or set %s",
				env("SIGNIN_URL"), signIn, env("MY_URL"), account, env("PASSKEY_RP_ID"))
		}
		c.PasskeyRPID = id
	}

	for _, site := range []struct{ name, host string }{{env("SIGNIN_URL"), signIn}, {env("MY_URL"), account}} {
		if id != site.host && !strings.HasSuffix(site.host, "."+id) {
			return fmt.Errorf("%s is %q: it must be %s's host (%s) or a domain above it", env("PASSKEY_RP_ID"), id, site.name, site.host)
		}
	}
	if id != signIn || id != account {
		if registrable, err := publicsuffix.EffectiveTLDPlusOne(id); err != nil || !strings.HasSuffix(id, registrable) {
			return fmt.Errorf("%s is %q, a public suffix: name a domain of your own", env("PASSKEY_RP_ID"), id)
		}
	}
	return nil
}

func hostOf(raw string) string {
	parsed, _ := url.Parse(raw)
	return strings.ToLower(parsed.Hostname())
}

func sharedDomain(a, b string) string {
	if a == b {
		return a
	}
	left, right := strings.Split(a, "."), strings.Split(b, ".")
	var shared []string
	for i := 1; i <= min(len(left), len(right)); i++ {
		if left[len(left)-i] != right[len(right)-i] {
			break
		}
		shared = append([]string{left[len(left)-i]}, shared...)
	}
	domain := strings.Join(shared, ".")
	if registrable, err := publicsuffix.EffectiveTLDPlusOne(domain); domain == "" || err != nil || !strings.HasSuffix(domain, registrable) {
		return ""
	}
	return domain
}

func loopback(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (c *Config) checkChannelURLs(allowInsecure bool) error {
	// The stand-ins tests send codes to carry the channels' tokens, so plain
	// http goes no further than this machine.
	for _, setting := range []struct{ name, value string }{
		{env("TELEGRAM_GATEWAY_URL"), c.Phone.TelegramURL},
		{env("WHATSAPP_API_URL"), c.Phone.WhatsAppURL},
	} {
		if setting.value == "" {
			continue
		}
		parsed, err := url.Parse(setting.value)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("%s must be an http or https URL, got %q", setting.name, setting.value)
		}
		if parsed.Scheme == "http" && !loopback(parsed.Hostname()) && !allowInsecure {
			return fmt.Errorf("%s is %q: plain http is only for localhost", setting.name, setting.value)
		}
	}

	return nil
}

func (c *Config) checkListeners() error {
	seen := map[string]string{}
	for _, listener := range []struct{ name, addr string }{
		{env("AUTH_ADDR"), c.AuthAddr},
		{env("MY_ADDR"), c.MyAddr},
		{env("ADMIN_ADDR"), c.AdminAddr},
		{env("METRICS_ADDR"), c.MetricsAddr},
	} {
		if listener.addr == "" {
			if listener.name == env("METRICS_ADDR") {
				continue
			}
			return errors.New(listener.name + " must not be empty")
		}
		if other, taken := seen[listener.addr]; taken {
			return fmt.Errorf("%s and %s are both %q: each API needs a listener of its own", other, listener.name, listener.addr)
		}
		seen[listener.addr] = listener.name
	}
	return nil
}

func (c *Config) checkPolicies(v *viper.Viper) error {
	if mode := v.GetString(env("ADMIN_MFA")); mode != "required" && mode != "optional" {
		return fmt.Errorf("%s must be required or optional, got %q", env("ADMIN_MFA"), mode)
	}

	if c.KeyRotation < 0 {
		return errors.New(env("KEY_ROTATION_DAYS") + " must be zero or more")
	}

	if err := c.LogLevel.UnmarshalText([]byte(v.GetString(env("LOG_LEVEL")))); err != nil {
		return fmt.Errorf("%s must be debug, info, warn or error, got %q", env("LOG_LEVEL"), v.GetString(env("LOG_LEVEL")))
	}

	if c.RateLimit < 0 {
		return errors.New(env("RATE_LIMIT") + " must be zero or more")
	}

	if c.AuditRetention < 0 {
		return errors.New(env("AUDIT_RETENTION_DAYS") + " must be zero or more")
	}

	return nil
}

func (c *Config) checkDatabase() error {
	// No default for the DSN: it names the database and carries the password,
	// so a missing one should stop the server, not quietly connect somewhere.
	if c.DB.DSN == "" {
		return errors.New(env("DB_DSN") + " is not set")
	}

	if c.DB.MaxConns < 1 {
		return errors.New(env("DB_MAX_CONNS") + " must be one or more")
	}
	if c.DB.StatementTimeout < 0 || c.DB.IdleInTransactionTimeout < 0 {
		return fmt.Errorf("%s and %s must be zero (no limit) or more",
			env("DB_STATEMENT_TIMEOUT"), env("DB_IDLE_IN_TRANSACTION_TIMEOUT"))
	}

	return nil
}

func (c *Config) checkRedis() error {
	if c.Redis.Enabled() {
		if c.Redis.Port < 1 || c.Redis.Port > 65535 {
			return fmt.Errorf("%s must be a port number, got %d", env("REDIS_PORT"), c.Redis.Port)
		}
		if c.Redis.CacheDB < 0 || c.Redis.SessionDB < 0 {
			return fmt.Errorf("%s and %s must be zero or more", env("REDIS_CACHE_DB"), env("REDIS_SESSION_DB"))
		}
		// One database for both would let flushing the cache sign everybody
		// out, which is what keeping them apart is for.
		if c.Redis.CacheDB == c.Redis.SessionDB {
			return fmt.Errorf("%s and %s must be different databases, both are %d",
				env("REDIS_CACHE_DB"), env("REDIS_SESSION_DB"), c.Redis.CacheDB)
		}
	}

	return nil
}

func (c *Config) noteIgnored(v *viper.Viper) {
	// The single listener and the account URL before the split into three
	// listeners: someone who still sets them may think they decide something.
	for _, old := range []struct{ name, now string }{
		{env("ACCOUNT_URL"), env("ISSUER") + " (the sign-in pages) and " + env("MY_URL") + " (the account)"},
		{env("SIGNIN_URL"), env("ISSUER") + ": the sign-in pages are the issuer's site"},
		{env("ADDR"), env("AUTH_ADDR") + ", " + env("MY_ADDR") + " and " + env("ADMIN_ADDR")},
	} {
		if v.GetString(old.name) != "" {
			c.Ignored = append(c.Ignored, old.name+": replaced by "+old.now)
		}
	}
}

const minSecretKeyLength = 32

// SecretKeyLooksWeak says whether a key falls short of 32 random bytes: 64
// characters of hex (and not one digit repeated), or else 43 characters with
// 16 distinct ones, which rules out a typed phrase.
func SecretKeyLooksWeak(key string) bool {
	distinct := map[rune]struct{}{}
	hex := true
	for _, r := range key {
		distinct[r] = struct{}{}
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			hex = false
		}
	}

	if hex {
		return len(key) < minHexSecretKeyLength || len(distinct) < minHexSecretKeyDigits
	}
	return len(key) < minSecretKeyCharacters || len(distinct) < minSecretKeyDistinct
}
