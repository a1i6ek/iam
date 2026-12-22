// Command go-api is an API protected by IAM: it accepts only IAM's access
// tokens issued for it, reads who is calling from them and from IAM's
// userinfo, keeps each person's notes, and manages their IAM account through
// IAM's My API with a token exchanged for theirs.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

// Config is everything the API is told, from the environment (or .env).
type Config struct {
	Port         string
	Issuer       string   // IAM_ISSUER: the sign-in pages' address, as discovery names it
	Audience     string   // API_AUDIENCE: this API's identifier, registered under APIs in IAM
	MyAPIURL     string   // IAM_MY_API_URL: IAM's private My API listener (IAM_MY_ADDR)
	ClientID     string   // IAM_CLIENT_ID: this API's own machine client, for token exchange
	ClientSecret string   // IAM_CLIENT_SECRET
	CORSOrigins  []string // CORS_ORIGINS: browser apps that call this API directly
}

func configFromEnv() (Config, error) {
	c := Config{
		Port:         envOr("PORT", "8070"),
		Issuer:       os.Getenv("IAM_ISSUER"),
		Audience:     os.Getenv("API_AUDIENCE"),
		MyAPIURL:     strings.TrimRight(os.Getenv("IAM_MY_API_URL"), "/"),
		ClientID:     os.Getenv("IAM_CLIENT_ID"),
		ClientSecret: os.Getenv("IAM_CLIENT_SECRET"),
	}
	for _, origin := range strings.Split(os.Getenv("CORS_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			c.CORSOrigins = append(c.CORSOrigins, origin)
		}
	}
	var missing []string
	for name, value := range map[string]string{
		"IAM_ISSUER": c.Issuer, "API_AUDIENCE": c.Audience, "IAM_MY_API_URL": c.MyAPIURL,
		"IAM_CLIENT_ID": c.ClientID, "IAM_CLIENT_SECRET": c.ClientSecret,
	} {
		if value == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return c, errors.New("missing settings: " + strings.Join(missing, ", ") + " (see .env.example)")
	}
	return c, nil
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// newHandler wires the routes: what each needs is the scope it names.
func newHandler(cfg Config, provider *oidc.Provider, client *http.Client) http.Handler {
	auth := NewAuthenticator(provider, cfg.Audience)
	notes := NewNotes()
	account := NewAccount(cfg, provider, client)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.Handle("GET /api/me", auth.Require("", http.HandlerFunc(account.Me)))

	// Notes, each route needing its permission; deleting checks the owner too.
	mux.Handle("GET /api/notes", auth.Require("notes.read", http.HandlerFunc(notes.Mine)))
	mux.Handle("POST /api/notes", auth.Require("notes.write", http.HandlerFunc(notes.Add)))
	mux.Handle("DELETE /api/notes/{id}", auth.Require("notes.write", http.HandlerFunc(notes.Delete)))
	mux.Handle("GET /api/admin/notes", auth.Require("notes.manage", http.HandlerFunc(notes.All)))

	// The person's IAM account, through IAM's My API.
	read := func(path string) http.Handler { return auth.Require("my.read", account.Pass(http.MethodGet, path)) }
	write := func(method, path string) http.Handler { return auth.Require("my.write", account.Pass(method, path)) }
	mux.Handle("GET /api/account", read("/me"))
	mux.Handle("PATCH /api/account", write(http.MethodPatch, "/me"))
	mux.Handle("POST /api/account/password", write(http.MethodPost, "/password"))
	mux.Handle("DELETE /api/account", write(http.MethodDelete, "/me"))
	mux.Handle("DELETE /api/account/deletion", write(http.MethodDelete, "/me/deletion"))
	mux.Handle("GET /api/account/connections", read("/connections"))
	mux.Handle("GET /api/account/sessions", auth.Require("my.read", http.HandlerFunc(account.Sessions)))
	mux.Handle("DELETE /api/account/sessions/{id}", write(http.MethodDelete, "/sessions/{id}"))
	mux.Handle("GET /api/account/applications", read("/connected-applications"))
	mux.Handle("DELETE /api/account/applications/{client_id}", write(http.MethodDelete, "/connected-applications/{client_id}"))

	// Browser apps calling from another origin send the token in a header,
	// never a cookie: no credentials are allowed.
	return cors.New(cors.Options{
		AllowedOrigins: cfg.CORSOrigins,
		AllowedMethods: []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
	}).Handler(mux)
}

func main() {
	// .env is optional: the environment wins over it.
	_ = godotenv.Load()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	cfg, err := configFromEnv()
	if err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client := &http.Client{Timeout: 10 * time.Second}
	// Discovery: the keys, userinfo and token endpoints come from
	// IAM_ISSUER/.well-known/openid-configuration.
	provider, err := oidc.NewProvider(oidc.ClientContext(ctx, client), cfg.Issuer)
	if err != nil {
		log.Error("reading IAM's discovery document failed", "issuer", cfg.Issuer, "error", err)
		os.Exit(1)
	}

	server := &http.Server{
		Addr:              "127.0.0.1:" + cfg.Port,
		Handler:           newHandler(cfg, provider, client),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
	}()

	log.Info("listening", "address", "http://"+server.Addr, "audience", cfg.Audience, "issuer", cfg.Issuer)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error(err.Error())
		os.Exit(1)
	}
}
