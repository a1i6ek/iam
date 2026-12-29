package config

import (
	"errors"
	"io/fs"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"

	"github.com/a1i6ek/iam/internal/brand"
)

func env(setting string) string {
	return brand.EnvPrefix + setting
}

func envFile() string {
	if _, err := os.Stat(".env.local"); err == nil {
		return ".env.local"
	}
	return ".env.prod"
}

func read() (*viper.Viper, error) {
	v := viper.New()
	v.SetConfigFile(envFile())
	v.SetConfigType("env")
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	return v, nil
}

// Load reads the settings and refuses ones that cannot work.
func Load() (Config, error) {
	v, err := read()
	if err != nil {
		return Config{}, err
	}
	setDefaults(v)

	cfg := parse(v)
	if err := cfg.check(v); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func setDefaults(v *viper.Viper) {
	// The listener serves the admin API too, so it stays on loopback unless
	// an installation says otherwise; the container image overrides it.
	v.SetDefault(modeSetting, string(Production))
	v.SetDefault(env("AUTH_ADDR"), "127.0.0.1:8080")
	v.SetDefault(env("MY_ADDR"), "127.0.0.1:8081")
	v.SetDefault(env("ADMIN_ADDR"), "127.0.0.1:8082")
	v.SetDefault(env("TRUSTED_PROXIES"), "")
	v.SetDefault(env("RATE_LIMIT"), 20)
	v.SetDefault(env("LOG_LEVEL"), "info")
	v.SetDefault(env("ADMIN_MFA"), "optional")
	v.SetDefault(env("KEY_ROTATION_DAYS"), 90)
	v.SetDefault(env("AUDIT_RETENTION_DAYS"), 365)
	v.SetDefault(env("ISSUER"), "http://localhost:8080")
	v.SetDefault(env("ADMIN_URL"), "http://localhost:5175")
	v.SetDefault(env("SMTP_PORT"), 587)
	v.SetDefault(env("SMTP_FROM"), "no-reply@localhost")
	v.SetDefault(env("WHATSAPP_TEMPLATE_LANGUAGE"), "en")
	v.SetDefault(env("DB_DRIVER"), "postgres")
	v.SetDefault(env("DB_TIMEZONE"), "UTC")
	v.SetDefault(env("DB_LOG_QUERIES"), false)
	v.SetDefault(env("DB_MIGRATE"), true)
	v.SetDefault(env("DB_MAX_CONNS"), 25)
	v.SetDefault(env("DB_STATEMENT_TIMEOUT"), "15s")
	v.SetDefault(env("DB_IDLE_IN_TRANSACTION_TIMEOUT"), "60s")
	v.SetDefault(env("REDIS_PORT"), 6379)
	v.SetDefault(env("REDIS_CACHE_DB"), 0)
	v.SetDefault(env("REDIS_SESSION_DB"), 1)
	v.SetDefault(env("REDIS_PREFIX"), brand.RedisPrefix)
}

func parse(v *viper.Viper) Config {
	issuer := strings.TrimRight(v.GetString(env("ISSUER")), "/")
	// The sign-in pages are the issuer's own site: its session cookie is what
	// /oauth2/authorize reads, so they can be nowhere else.
	signInURL := issuer
	adminURL := strings.TrimRight(v.GetString(env("ADMIN_URL")), "/")
	myURL := strings.TrimRight(v.GetString(env("MY_URL")), "/")
	if myURL == "" {
		myURL = defaultMyURL(issuer)
	}

	return Config{
		Mode:                  Mode(strings.ToLower(strings.TrimSpace(v.GetString(modeSetting)))),
		AuthAddr:              strings.TrimSpace(v.GetString(env("AUTH_ADDR"))),
		MyAddr:                strings.TrimSpace(v.GetString(env("MY_ADDR"))),
		AdminAddr:             strings.TrimSpace(v.GetString(env("ADMIN_ADDR"))),
		MetricsAddr:           strings.TrimSpace(v.GetString(env("METRICS_ADDR"))),
		Issuer:                issuer,
		SignInURL:             signInURL,
		MyURL:                 myURL,
		MyClientSecret:        v.GetString(env("MY_CLIENT_SECRET")),
		PasskeyRPID:           strings.ToLower(strings.TrimSpace(v.GetString(env("PASSKEY_RP_ID")))),
		AdminURL:              adminURL,
		SecureUserCookies:     strings.HasPrefix(signInURL, "https://"),
		SecureAdminCookies:    strings.HasPrefix(adminURL, "https://"),
		AdminMFARequired:      v.GetString(env("ADMIN_MFA")) == "required",
		KeyRotation:           time.Duration(v.GetInt(env("KEY_ROTATION_DAYS"))) * 24 * time.Hour,
		AuditRetention:        time.Duration(v.GetInt(env("AUDIT_RETENTION_DAYS"))) * 24 * time.Hour,
		RateLimit:             v.GetInt(env("RATE_LIMIT")),
		RequirePushedRequests: v.GetBool(env("REQUIRE_PAR")),
		TrustedProxies:        splitList(v.GetString(env("TRUSTED_PROXIES"))),
		SecretKey:             v.GetString(env("SECRET_KEY")),
		OldSecretKeys:         splitList(v.GetString(env("OLD_SECRET_KEYS"))),
		PwnedPasswordsURL:     strings.TrimSpace(v.GetString(env("PWNED_PASSWORDS_URL"))),
		Organization: Organization{
			Name:         strings.TrimSpace(v.GetString(env("ORGANIZATION_NAME"))),
			SupportEmail: strings.TrimSpace(v.GetString(env("ORGANIZATION_SUPPORT_EMAIL"))),
			SupportPhone: strings.TrimSpace(v.GetString(env("ORGANIZATION_SUPPORT_PHONE"))),
			TermsURL:     strings.TrimSpace(v.GetString(env("ORGANIZATION_TERMS_URL"))),
			PrivacyURL:   strings.TrimSpace(v.GetString(env("ORGANIZATION_PRIVACY_URL"))),
			Timezone:     strings.TrimSpace(v.GetString(env("ORGANIZATION_TIMEZONE"))),
		},
		Mail: Mail{
			Host:     v.GetString(env("SMTP_HOST")),
			Port:     v.GetInt(env("SMTP_PORT")),
			Username: v.GetString(env("SMTP_USERNAME")),
			Password: v.GetString(env("SMTP_PASSWORD")),
			From:     v.GetString(env("SMTP_FROM")),
		},
		Phone: Phone{
			TelegramToken:         strings.TrimSpace(v.GetString(env("TELEGRAM_GATEWAY_TOKEN"))),
			TelegramURL:           strings.TrimRight(strings.TrimSpace(v.GetString(env("TELEGRAM_GATEWAY_URL"))), "/"),
			WhatsAppPhoneNumberID: strings.TrimSpace(v.GetString(env("WHATSAPP_PHONE_NUMBER_ID"))),
			WhatsAppToken:         strings.TrimSpace(v.GetString(env("WHATSAPP_ACCESS_TOKEN"))),
			WhatsAppTemplate:      strings.TrimSpace(v.GetString(env("WHATSAPP_TEMPLATE"))),
			WhatsAppLanguage:      strings.TrimSpace(v.GetString(env("WHATSAPP_TEMPLATE_LANGUAGE"))),
			WhatsAppURL:           strings.TrimRight(strings.TrimSpace(v.GetString(env("WHATSAPP_API_URL"))), "/"),
		},
		DB: DB{
			Driver:     v.GetString(env("DB_DRIVER")),
			DSN:        v.GetString(env("DB_DSN")),
			MigrateDSN: v.GetString(env("DB_MIGRATE_DSN")),
			TimeZone:   v.GetString(env("DB_TIMEZONE")),
			LogQueries: v.GetBool(env("DB_LOG_QUERIES")),
			Migrate:    v.GetBool(env("DB_MIGRATE")),
			MaxConns:   v.GetInt(env("DB_MAX_CONNS")),

			StatementTimeout:         v.GetDuration(env("DB_STATEMENT_TIMEOUT")),
			IdleInTransactionTimeout: v.GetDuration(env("DB_IDLE_IN_TRANSACTION_TIMEOUT")),
		},
		Redis: Redis{
			Host:      strings.TrimSpace(v.GetString(env("REDIS_HOST"))),
			Port:      v.GetInt(env("REDIS_PORT")),
			Username:  v.GetString(env("REDIS_USERNAME")),
			Password:  v.GetString(env("REDIS_PASSWORD")),
			TLS:       v.GetBool(env("REDIS_TLS")),
			CacheDB:   v.GetInt(env("REDIS_CACHE_DB")),
			SessionDB: v.GetInt(env("REDIS_SESSION_DB")),
			Prefix:    v.GetString(env("REDIS_PREFIX")),
		},
	}
}

func splitList(s string) []string {
	var out []string
	for part := range strings.SplitSeq(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func defaultMyURL(issuer string) string {
	parsed, err := url.Parse(issuer)
	if err != nil || !loopback(parsed.Hostname()) {
		return ""
	}
	return parsed.Scheme + "://" + net.JoinHostPort(parsed.Hostname(), "5174")
}
