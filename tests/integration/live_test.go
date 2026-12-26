package integration

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/a1i6ek/iam/internal/app/apptest"
	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/cache/cachetest"
	"github.com/a1i6ek/iam/internal/config"
	"github.com/a1i6ek/iam/internal/database/databasetest"
	"github.com/a1i6ek/iam/internal/http/services"
	"github.com/a1i6ek/iam/internal/mail"
	"github.com/a1i6ek/iam/internal/store"
)

type liveServer struct {
	t        *testing.T
	url      string
	root     string
	my       string
	admin    string
	mail     *mailbox
	store    *store.Store
	cache    *cache.Redis
	db       *gorm.DB
	cfg      config.Config
	provider *services.Provider
}

const testSignInURL = apptest.SignInURL

type mailbox struct {
	mu       sync.Mutex
	messages []mail.Message
}

func (m *mailbox) Send(_ context.Context, msg mail.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, msg)
	return nil
}

func (m *mailbox) wait(t *testing.T, to string) mail.Message {
	t.Helper()

	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		m.mu.Lock()
		for _, msg := range m.messages {
			if strings.EqualFold(msg.To, to) {
				m.mu.Unlock()
				return msg
			}
		}
		m.mu.Unlock()
	}

	t.Fatalf("no email to %s", to)
	return mail.Message{}
}

func linkIn(t *testing.T, body, page string) *url.URL {
	t.Helper()

	at := strings.Index(body, testSignInURL+page)
	if at < 0 {
		t.Fatalf("no %s link in the message:\n%s", page, body)
	}

	link, err := url.Parse(strings.Fields(body[at:])[0])
	if err != nil {
		t.Fatal(err)
	}

	return link
}

func tokenIn(t *testing.T, body, page string) string {
	t.Helper()

	token := linkIn(t, body, page).Query().Get("token")
	if token == "" {
		t.Fatalf("the %s link carries no token:\n%s", page, body)
	}

	return token
}

func newLiveServer(t *testing.T) *liveServer {
	t.Helper()
	return newLiveServerLimited(t, 0)
}

func newLiveServerLimited(t *testing.T, limit int) *liveServer {
	t.Helper()
	return newLiveServerWith(t, func(cfg *config.Config) { cfg.RateLimit = limit })
}

func newLiveServerWith(t *testing.T, change func(*config.Config)) *liveServer {
	t.Helper()

	db, cfg := databasetest.Open(t)

	return startNode(t, db, cfg, cachetest.Open(t), &mailbox{}, "", change, true)
}

func (s *liveServer) replica() *liveServer {
	s.t.Helper()
	return startNode(s.t, s.db, s.cfg.DB, s.cache, s.mail, s.cfg.Issuer, func(cfg *config.Config) {
		*cfg = s.cfg
	}, false)
}

func startNode(t *testing.T, db *gorm.DB, dbCfg config.DB, shared *cache.Redis, mailer *mailbox, issuer string, change func(*config.Config), first bool) *liveServer {
	t.Helper()

	server := apptest.Start(t, apptest.Options{
		DB: db, DBConfig: dbCfg, Cache: shared, Mailer: mailer,
		Issuer: issuer, Configure: change, Seed: first,
	})

	return &liveServer{
		t: t, url: server.Admin + "/api/v1/admin", root: server.Root, my: server.My, admin: server.Admin,
		mail: mailer, store: server.Store, cache: server.Cache, db: server.DB, cfg: server.Config,
		provider: server.Provider,
	}
}

type client struct {
	s    *liveServer
	http *http.Client
}

func (s *liveServer) client() *client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		s.t.Fatal(err)
	}

	return &client{s: s, http: &http.Client{Jar: jar}}
}

func (c *client) do(method, path string, body any, out any) int {
	c.s.t.Helper()

	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			c.s.t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}

	req, err := http.NewRequest(method, c.s.url+path, reader)
	if err != nil {
		c.s.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		c.s.t.Fatal(err)
	}
	defer res.Body.Close()

	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil && err != io.EOF {
			c.s.t.Fatalf("%s %s: decode: %v", method, path, err)
		}
	}

	return res.StatusCode
}

func (c *client) must(want int, method, path string, body any, out any) {
	c.s.t.Helper()

	var raw json.RawMessage
	status := c.do(method, path, body, &raw)
	if status != want {
		c.s.t.Fatalf("%s %s = %d %s, want %d", method, path, status, raw, want)
	}

	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			c.s.t.Fatal(err)
		}
	}
}

func (c *client) login(email, password string) int {
	return c.do(http.MethodPost, "/auth/login", map[string]string{"username": email, "password": password}, nil)
}

const superEmail, superPassword = "root@example.com", "root-password-1"

func (s *liveServer) superAdmin() *client {
	c := s.client()
	c.must(http.StatusCreated, http.MethodPost, "/setup", map[string]string{
		"email": superEmail, "password": superPassword, "first_name": "Root",
	}, nil)

	if status := c.login(superEmail, superPassword); status != http.StatusOK {
		s.t.Fatalf("super admin login = %d", status)
	}

	return c
}

type idOnly struct {
	ID string `json:"id"`
}

func (c *client) application(name string) string {
	var out struct {
		Application idOnly `json:"application"`
	}
	c.must(http.StatusCreated, http.MethodPost, "/applications", map[string]any{
		"name": name, "profile": "web",
		"grant_types":   []string{"authorization_code"},
		"redirect_uris": []string{"https://" + name + ".example.com/callback"},
		"scopes":        []string{"openid"},
	}, &out)

	return out.Application.ID
}

func (c *client) role(name, app string, inherits ...string) string {
	body := map[string]any{"name": name, "inherits": inherits}
	if app != "" {
		body["application_id"] = app
	}

	var out struct {
		Role idOnly `json:"role"`
	}
	c.must(http.StatusCreated, http.MethodPost, "/user-roles", body, &out)

	return out.Role.ID
}

func (c *client) adminRoleID(name string) string {
	var out struct {
		Roles []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"roles"`
	}
	c.must(http.StatusOK, http.MethodGet, "/admin-roles", nil, &out)

	for _, role := range out.Roles {
		if role.Name == name {
			return role.ID
		}
	}

	c.s.t.Fatalf("no admin role %q", name)
	return ""
}

func (s *liveServer) appManager(super *client, app string) *client {
	const email, password = "manager@example.com", "manager-password-1"

	super.must(http.StatusCreated, http.MethodPost, "/admins", map[string]any{
		"email": email, "first_name": "Manager", "status": "active",
		"password": password, "confirm_password": password,
		"assignments": []map[string]any{{"role_id": super.adminRoleID("app_manager"), "application_id": app}},
	}, nil)

	c := s.client()
	if status := c.login(email, password); status != http.StatusOK {
		s.t.Fatalf("app manager login = %d", status)
	}

	return c
}

func randomHex(t *testing.T, n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}

	return hex.EncodeToString(b)
}

func defaultFlow(t *testing.T, super *client) string {
	t.Helper()

	var flows struct {
		Flows []struct {
			ID        string `json:"id"`
			IsDefault bool   `json:"is_default"`
		} `json:"flows"`
	}
	super.must(http.StatusOK, http.MethodGet, "/login-flows", nil, &flows)

	for _, flow := range flows.Flows {
		if flow.IsDefault {
			return flow.ID
		}
	}

	t.Fatal("there is no default flow")

	return ""
}
