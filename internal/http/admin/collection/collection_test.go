package collection

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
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
		"POST /oauth2/token", "GET /oauth2/authorize", "GET /api/v1/admin/users", "DELETE /api/v1/admin/users/:id",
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

func TestBrunoIsAFolderOfRequests(t *testing.T) {
	raw, err := testCatalog().Bruno()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	files := map[string]string{}
	for _, f := range archive.File {
		if names[f.Name] {
			t.Errorf("%s is in the archive twice", f.Name)
		}
		names[f.Name] = true
		if path.Clean(f.Name) != f.Name || strings.Contains(f.Name, "..") || !strings.HasPrefix(f.Name, "IAM API/") {
			t.Errorf("%s leaves the collection's folder", f.Name)
		}
		r, _ := f.Open()
		var b bytes.Buffer
		_, _ = b.ReadFrom(r)
		files[f.Name] = b.String()
	}
	for _, want := range []string{"IAM API/bruno.json", "IAM API/environments/Default.bru", "IAM API/Admin API/folder.bru", "IAM API/Admin API/users/POST api v1 admin users.bru"} {
		if _, ok := files[want]; !ok {
			t.Errorf("no %s in %v", want, names)
		}
	}
	create := files["IAM API/Admin API/users/POST api v1 admin users.bru"]
	for _, want := range []string{"post {", "url: {{admin_url}}/api/v1/admin/users", "body: json", "body:json {", `"email": ""`, "auth: inherit"} {
		if !strings.Contains(create, want) {
			t.Errorf("the create request has no %q:\n%s", want, create)
		}
	}
	token := files["IAM API/Admin API/Get an admin API token.bru"]
	for _, want := range []string{"auth: basic", "auth:basic {", "grant_type: client_credentials", "resource: urn:iam:admin-api", `bru.setVar("admin_token"`} {
		if !strings.Contains(token, want) {
			t.Errorf("the token request has no %q:\n%s", want, token)
		}
	}
	if !strings.Contains(token, "url: {{auth_url}}/oauth2/token") {
		t.Error("the token request is not sent to the issuer")
	}
	if !strings.Contains(files["IAM API/Admin API/folder.bru"], "token: {{admin_token}}") {
		t.Error("the admin folder does not send the admin token")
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
		{"?format=bruno", "200", "application/zip", "IAM API bruno.zip"},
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
