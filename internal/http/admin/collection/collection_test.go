package collection

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/http/admin/collection/bodygen"
)

func TestTheRequestBodiesAreCurrent(t *testing.T) {
	want, err := bodygen.Source("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("bodies.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("bodies.go is out of date: run go run ./internal/http/admin/collection/gen")
	}
}

func TestTheBodiesAreJSONObjects(t *testing.T) {
	if len(bodies) < 50 {
		t.Fatalf("only %d bodies found", len(bodies))
	}
	for name, body := range bodies {
		var value map[string]any
		if err := json.Unmarshal([]byte(body), &value); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func testCatalog() Catalog {
	return Catalog{
		Name:     "IAM API",
		Resource: "urn:iam:admin-api",
		Sites: []Site{
			{Name: "Auth API", Variable: "auth_url", BaseURL: "https://id.example.com", Routes: []gin.RouteInfo{
				{Method: "GET", Path: "/healthz"},
				{Method: "POST", Path: "/oauth2/token"},
				{Method: "GET", Path: "/oauth2/authorize"},
				{Method: "GET", Path: "/.well-known/openid-configuration"},
			}},
			{Name: "Admin API", Variable: "admin_url", BaseURL: "https://admin.example.com", Auth: AdminToken, Routes: []gin.RouteInfo{
				{Method: "GET", Path: "/api/v1/admin/users"},
				{Method: "POST", Path: "/api/v1/admin/users", Handler: "github.com/a1i6ek/iam/internal/http/admin/users.(*Handler).Create-fm"},
				{Method: "DELETE", Path: "/api/v1/admin/users/:id"},
				{Method: "PATCH", Path: "/api/v1/admin/unknown"},
				{Method: "GET", Path: "/api/v1/admin/../../etc/passwd"},
			}},
		},
	}
}

func TestPostmanHasEveryRoute(t *testing.T) {
	raw, err := testCatalog().Postman()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Info struct{ Schema string }
		Item []struct {
			Name string
			Auth struct{ Type string }
			Item []json.RawMessage
		}
		Variable []struct{ Key, Value string }
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc.Info.Schema, "v2.1.0") {
		t.Errorf("schema %q", doc.Info.Schema)
	}
	text := string(raw)
	for _, want := range []string{
		"POST /oauth2/token", "GET /oauth2/authorize", `"name": "GET /users"`, `"name": "DELETE /users/:id"`, `"raw": "{{admin_url}}/api/v1/admin/users/:id"`,
		"Get an admin API token", `"raw": "{{auth_url}}/oauth2/token"`, `"key": "id"`, "pm.collectionVariables.set(\\\"admin_token\\\"",
		`\"is_password_temporary\": false`, "code_challenge_method",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the collection has no %q", want)
		}
	}
	if strings.Contains(text, "/healthz") {
		t.Error("the collection has the orchestrator's health check")
	}
	if doc.Item[0].Auth.Type != "noauth" || doc.Item[1].Auth.Type != "bearer" {
		t.Errorf("auth %q, %q", doc.Item[0].Auth.Type, doc.Item[1].Auth.Type)
	}
	if !strings.Contains(text, `"raw": "{}"`) {
		t.Error("a write with no known body has no empty JSON body")
	}
}

type postmanItem struct {
	Name    string
	Item    []postmanItem
	Request *struct {
		Method string
		URL    struct{ Raw string }
	}
}

func postmanItems(t *testing.T, catalog Catalog) (items []postmanItem, variableTypes []string) {
	t.Helper()
	raw, err := catalog.Postman()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Item     []postmanItem
		Variable []struct{ Type string }
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, v := range doc.Variable {
		variableTypes = append(variableTypes, v.Type)
	}
	return doc.Item, variableTypes
}

// Postman's schema knows string, boolean, any and number: "text" is a form field's.
func TestTheVariablesHaveATypePostmanKnows(t *testing.T) {
	_, types := postmanItems(t, testCatalog())
	if len(types) == 0 {
		t.Fatal("no variables")
	}
	for _, kind := range types {
		if kind != "string" {
			t.Errorf("a variable's type is %q", kind)
		}
	}
}

func TestRequestsAreEasyToFind(t *testing.T) {
	catalog := testCatalog()
	catalog.Sites = append(catalog.Sites, Site{Name: "My API", Variable: "my_url", Flat: true, Routes: []gin.RouteInfo{
		{Method: "GET", Path: "/api/v1/my/me"},
		{Method: "PATCH", Path: "/api/v1/my/me"},
	}})
	sites, _ := postmanItems(t, catalog)

	for _, site := range sites {
		for _, item := range site.Item {
			if item.Request == nil && len(item.Item) < 2 {
				t.Errorf("%s: the folder %q holds %d request", site.Name, item.Name, len(item.Item))
			}
			if site.Name == "My API" && item.Request == nil {
				t.Errorf("a flat site has the folder %q", item.Name)
			}
			for _, inner := range item.Item {
				if inner.Request == nil || inner.Request.Method == "" || inner.Request.URL.Raw == "" {
					t.Errorf("%s: %q in %q is not a request", site.Name, inner.Name, item.Name)
				}
			}
		}
	}
}

func TestFileNamesStayInTheirFolder(t *testing.T) {
	tests := map[string]string{
		"GET /api/v1/admin/users/:id": "GET api v1 admin users id",
		"../../etc/passwd":            "etc passwd",
		"..":                          "request",
		"a\\b\x00c":                   "abc",
		"":                            "request",
	}
	for name, want := range tests {
		if got := fileName(name); got != want {
			t.Errorf("fileName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestExportAnswersInTheFormatAsked(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := New(Deps{Catalog: testCatalog})
	tests := []struct {
		query, status, contentType, file string
	}{
		{"", "200", "application/json", "IAM API.postman_collection.json"},
		{"?format=postman", "200", "application/json", "IAM API.postman_collection.json"},
		{"?format=bruno", "400", "application/problem+json", ""},
		{"?format=openapi", "400", "application/problem+json", ""},
	}
	for _, test := range tests {
		t.Run(test.query, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/api-collection"+test.query, nil)
			h.Export(c)
			if got := http.StatusText(w.Code); w.Code != map[string]int{"200": 200, "400": 400}[test.status] {
				t.Fatalf("status %s", got)
			}
			if !strings.HasPrefix(w.Header().Get("Content-Type"), test.contentType) {
				t.Errorf("content type %q", w.Header().Get("Content-Type"))
			}
			if test.file != "" && !strings.Contains(w.Header().Get("Content-Disposition"), `filename="`+test.file+`"`) {
				t.Errorf("disposition %q", w.Header().Get("Content-Disposition"))
			}
		})
	}
}
