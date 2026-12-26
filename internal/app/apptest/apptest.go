// Package apptest starts the whole server — its three APIs, their routes and
// permission checks, the services, the store and the migrations — on
// throwaway Postgres (and Redis, with IAM_TEST_REDIS), for the integration
// tests in tests/integration. Without IAM_TEST_DB_DSN a test that starts
// one is skipped.
package apptest

import (
	"context"
	"io"
	"log/slog"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"gorm.io/gorm"

	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/cache/cachetest"
	"github.com/a1i6ek/iam/internal/config"
	"github.com/a1i6ek/iam/internal/crypto/jose"
	"github.com/a1i6ek/iam/internal/database/databasetest"
	"github.com/a1i6ek/iam/internal/http"
	"github.com/a1i6ek/iam/internal/http/services"
	"github.com/a1i6ek/iam/internal/mail"
	"github.com/a1i6ek/iam/internal/store"
)

// SignInURL is where the provider sends browsers to sign in. Nothing is
// served there: a test reads the redirect and calls the endpoints the page
// would.
const SignInURL = "http://auth.test"

// MyURL is the account app's address, which the built-in my application
// redirects to; MyClientSecret is its secret, for a test that signs in as
// the account app.
const (
	MyURL          = "http://my.test"
	MyClientSecret = "integration-test-my-client-secret-0123456789"
)

type Options struct {
	DB        *gorm.DB
	DBConfig  config.DB
	Cache     *cache.Redis
	Mailer    mail.Sender
	Issuer    string
	Configure func(*config.Config)
	// Seed writes what a fresh installation writes before serving: only the
	// first server on a database does.
	Seed bool
}

type Server struct {
	Root   string
	My     string
	Admin  string
	DB     *gorm.DB
	Cache  *cache.Redis
	Store  *store.Store
	Config config.Config
	// Provider is the server's services, for a test that runs what a
	// worker would at once rather than waiting for it.
	Provider *services.Provider
}

func Start(t *testing.T, o Options) *Server {
	t.Helper()

	if o.DB == nil {
		o.DB, o.DBConfig = databasetest.Open(t)
		o.Cache = cachetest.Open(t)
	}
	if o.Configure == nil {
		o.Configure = func(*config.Config) {}
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	// The issuer has to be the address the server answers on, which is only
	// known once it has a listener: so the listener comes first, and the
	// handler is built to fit it.
	server := httptest.NewUnstartedServer(nil)
	root := "http://" + server.Listener.Addr().String()
	my := httptest.NewUnstartedServer(nil)
	adminServer := httptest.NewUnstartedServer(nil)
	issuer := o.Issuer
	if issuer == "" {
		issuer = root
	}

	serverCfg := config.Config{
		DB:             o.DBConfig,
		Issuer:         issuer,
		SignInURL:      SignInURL,
		MyURL:          MyURL,
		MyClientSecret: MyClientSecret,
		AdminURL:       "http://admin.test",
		SecretKey:      "integration-test-secret-key-0123456789",
	}
	o.Configure(&serverCfg)

	// With IAM_TEST_REDIS the whole server runs with its cache, under a
	// prefix of its own, so every test also proves that a write is seen by
	// the next read through the cache.
	st := store.New(o.DB).WithCache(o.Cache)
	if o.Seed {
		seed(t, st, serverCfg)
	}

	sealer, err := jose.NewSealer(serverCfg.SecretKey, serverCfg.OldSecretKeys...)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := services.New(context.Background(), serverCfg, st, sealer, o.Mailer, log)
	if err != nil {
		t.Fatal(err)
	}
	sites, err := http.New(serverCfg, st, sealer, log, provider, o.Cache)
	if err != nil {
		t.Fatal(err)
	}

	for listener, handler := range map[*httptest.Server]nethttp.Handler{server: sites.Auth, my: sites.My, adminServer: sites.Admin} {
		listener.Config.Handler = handler
		listener.Start()
		t.Cleanup(listener.Close)
	}

	// The back-channel sender, as Run starts it: notices are queued by the
	// requests and sent by this worker.
	telling, stopTelling := context.WithCancel(context.Background())
	told := make(chan struct{})
	go func() {
		defer close(told)
		provider.OIDC.KeepTelling(telling)
	}()
	t.Cleanup(func() {
		stopTelling()
		<-told
	})

	return &Server{Root: root, My: my.URL, Admin: adminServer.URL, DB: o.DB, Cache: o.Cache, Store: st, Config: serverCfg, Provider: provider}
}

func seed(t *testing.T, st *store.Store, cfg config.Config) {
	t.Helper()

	ctx := context.Background()
	if err := st.EnsureAdminSettings(ctx, cfg.AdminMFARequired); err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureSystemAPIs(ctx, store.MyApplication{URL: cfg.MyURL, Secret: cfg.MyClientSecret}); err != nil {
		t.Fatal(err)
	}
}
