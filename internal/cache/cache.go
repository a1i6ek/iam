// Package cache is Redis, as two databases: "cache" for what every page reads
// (languages, the organisation, flows, sign-in buttons) and "sessions" for
// what decides access (administrators, clients, grants, rate limits).
// Sessions themselves are always read from Postgres.
//
// Each group has a version, <prefix>cache:<group>:version, and each entry,
// <prefix>cache:<group>:entry:<entry>, begins with the version it was read
// under: one of another version is a miss. A write forgets a group by giving
// it a new version. A nil or unreachable cache is a miss, never an error.
package cache

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/config"
)

const (
	CacheDatabase   = "cache"
	SessionDatabase = "sessions"
)

const (
	Languages     = "languages"
	Organization  = "organization"
	LoginFlows    = "login_flows"
	SocialButtons = "social_buttons"
	SSOButtons    = "sso_buttons"
	OTPSettings   = "otp_settings"

	Admins        = "admins"
	Clients       = "clients"
	AdminSettings = "admin_settings"
	Grants        = "grants"

	// Overview is the panel's dashboard numbers, kept for OverviewTTL and
	// never forgotten by a write: every request writes to the log they
	// count, so they are allowed to be that old instead.
	Overview = "overview"
)

const OverviewTTL = 30 * time.Second

var Groups = map[string][]string{
	CacheDatabase:   {Languages, Organization, LoginFlows, SocialButtons, SSOButtons, OTPSettings, Overview},
	SessionDatabase: {Admins, Clients, AdminSettings, Grants},
}

type Redis struct {
	Cache    *Cache
	Sessions *Cache
}

func (r *Redis) CacheDB() *Cache {
	if r == nil {
		return nil
	}
	return r.Cache
}

func (r *Redis) SessionDB() *Cache {
	if r == nil {
		return nil
	}
	return r.Sessions
}

func (r *Redis) Databases() []*Cache {
	if r == nil || r.Cache == nil {
		return nil
	}
	return []*Cache{r.Cache, r.Sessions}
}

func (r *Redis) Close() error {
	if r == nil {
		return nil
	}

	return errors.Join(r.Cache.Close(), r.Sessions.Close())
}

const settleRetryInterval = 30 * time.Second

func (r *Redis) KeepSettling(ctx context.Context) {
	if r == nil {
		return
	}

	ticker := time.NewTicker(settleRetryInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for _, c := range r.Databases() {
				if c.hasPending() && c.available() {
					c.settle(ctx)
				}
			}
		}
	}
}

// ForgetEverything is called as the server starts: the database may have been
// restored or made anew since Redis was filled from it.
func (r *Redis) ForgetEverything(ctx context.Context) {
	for _, c := range r.Databases() {
		c.Forget(ctx, Groups[c.name]...)
	}
}

type Cache struct {
	client *redis.Client
	prefix string
	name   string
	number int
	log    *slog.Logger

	mu      sync.Mutex
	down    bool
	retryAt time.Time

	// pending is what a write could not forget because Redis did not answer,
	// each group with the number of the last write that missed it.
	// Until it is delivered this process neither reads nor writes the database,
	// so an outage during a save cannot leave the old value served.
	pending map[string]uint64
	missed  uint64
}

func Open(ctx context.Context, cfg config.Redis, log *slog.Logger) (*Redis, error) {
	if !cfg.Enabled() {
		return nil, nil
	}

	cacheDB, err := open(ctx, cfg, CacheDatabase, cfg.CacheDB, log)
	if err != nil {
		return nil, err
	}

	sessionDB, err := open(ctx, cfg, SessionDatabase, cfg.SessionDB, log)
	if err != nil {
		_ = cacheDB.Close()
		return nil, err
	}

	redis.SetLogger(quiet{log: log})

	return &Redis{Cache: cacheDB, Sessions: sessionDB}, nil
}

func open(ctx context.Context, cfg config.Redis, name string, number int, log *slog.Logger) (*Cache, error) {
	options := &redis.Options{
		Addr:       cfg.Addr(),
		ClientName: brand.Slug + "-" + name,
		Username:   cfg.Username,
		Password:   cfg.Password,
		DB:         number,
		// A cache slower than the database is useless, so it fails fast and
		// cools down instead of retrying per request.
		DialTimeout:           time.Second,
		DialerRetries:         1,
		MaxRetries:            1,
		ReadTimeout:           500 * time.Millisecond,
		WriteTimeout:          500 * time.Millisecond,
		ContextTimeoutEnabled: true,
	}
	if cfg.TLS {
		options.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, ServerName: cfg.Host}
	}
	client := redis.NewClient(options)

	ping, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := client.Ping(ping).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("redis at %s (%s database %d) did not answer: %w; start it, or leave IAM_REDIS_HOST empty to run without it",
			cfg.Addr(), name, number, err)
	}

	return &Cache{
		client: client, prefix: cfg.Prefix, name: name, number: number,
		log: log.With("redis", name), pending: map[string]uint64{},
	}, nil
}

func (c *Cache) Name() string {
	if c == nil {
		return ""
	}
	return c.name
}

func (c *Cache) Number() int {
	if c == nil {
		return 0
	}
	return c.number
}

func (c *Cache) Close() error {
	if c == nil {
		return nil
	}

	return c.client.Close()
}

func (c *Cache) key(parts ...string) string {
	return c.prefix + strings.Join(parts, ":")
}
