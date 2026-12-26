package http

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/http/admin/collection"
)

func TestTheAPICollectionHasEveryRouteOfTheThreeAPIs(t *testing.T) {
	cfg := testConfig("https://id.example.com", "https://my.example.com", "https://admin.example.com")
	cfg.MyAddr = "127.0.0.1:8081"
	cfg.MyClientSecret = "my-client-secret-never-exported"
	cfg.SecretKey = "secret-key-never-exported"

	auth, my, admin := testEngine(), testMyEngine(cfg), testAdminEngine(cfg)
	catalog := apiCatalog(cfg, []collection.Site{authSite(cfg, auth.Routes()), mySite(cfg, my.Routes())}, admin.Routes())

	raw, err := catalog.Postman()
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, engine := range [][]string{routesOf(auth.Routes()), routesOf(my.Routes()), routesOf(admin.Routes())} {
		for _, route := range engine {
			if !strings.Contains(text, `"name": "`+route+`"`) {
				t.Errorf("%s is not in the collection", route)
			}
		}
	}
	for _, secret := range []string{cfg.MyClientSecret, cfg.SecretKey} {
		if strings.Contains(text, secret) {
			t.Error("the collection holds a secret from the configuration")
		}
	}

	var doc struct{ Variable []struct{ Key, Value string } }
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	urls := map[string]string{}
	for _, v := range doc.Variable {
		urls[v.Key] = v.Value
	}
	if urls["auth_url"] != "https://id.example.com" || urls["my_url"] != "http://127.0.0.1:8081" || urls["admin_url"] != "https://admin.example.com" {
		t.Errorf("base URLs %v", urls)
	}
	if urls["client_secret"] != "" || urls["admin_token"] != "" {
		t.Error("the collection ships a credential")
	}
}

func routesOf(routes gin.RoutesInfo) []string {
	var out []string
	for _, route := range routes {
		if route.Path != "/healthz" && route.Path != "/readyz" && route.Method != http.MethodHead {
			out = append(out, route.Method+" "+route.Path)
		}
	}
	return out
}

func TestTheMyAPIIsNamedByALoopbackAddress(t *testing.T) {
	tests := map[string]string{
		"127.0.0.1:8081": "127.0.0.1:8081",
		":8081":          "127.0.0.1:8081",
		"0.0.0.0:8081":   "127.0.0.1:8081",
		"[::]:8081":      "127.0.0.1:8081",
		"[::1]:8081":     "[::1]:8081",
	}
	for addr, want := range tests {
		if got := loopback(addr); got != want {
			t.Errorf("loopback(%q) = %q, want %q", addr, got, want)
		}
	}
}

func TestTheAPICollectionNeedsAnAdministratorsSession(t *testing.T) {
	r := testAdminEngine(testConfig("http://localhost:5173", "http://localhost:5174", "http://localhost:5175"))
	for _, query := range []string{"", "?format=postman"} {
		w := do(r, http.MethodGet, "/api/v1/admin/api-collection"+query, nil)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("without a session: %d", w.Code)
		}
		w = do(r, http.MethodGet, "/api/v1/admin/api-collection"+query, map[string]string{"Authorization": "Bearer not-a-session"})
		if w.Code != http.StatusUnauthorized {
			t.Errorf("with a bearer token instead of a session: %d", w.Code)
		}
	}
}
