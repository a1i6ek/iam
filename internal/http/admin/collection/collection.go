// Package collection exports every route of the three APIs as a Postman
// collection, for trying the API by hand.
package collection

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
)

// Auth is how the requests of a site prove who calls them.
type Auth int

const (
	NoAuth Auth = iota
	AdminToken
	MyToken
)

// Site is one API's routes and where a person reaches them.
type Site struct {
	Name        string
	Variable    string
	BaseURL     string
	Description string
	Auth        Auth
	// Flat puts every request straight in the site's folder.
	Flat   bool
	Routes []gin.RouteInfo
}

// Catalog is what the collections are made of.
type Catalog struct {
	Name     string
	Resource string
	Sites    []Site
}

type request struct {
	name, method, path string
	// variable names the base URL when it is not the folder's site's.
	variable    string
	body        string
	form        [][2]string
	query       [][2]string
	basicAuth   bool
	storeToken  string
	description string
}

type folder struct {
	name     string
	site     Site
	requests []request
	children []*folder
}

var skipped = map[string]bool{"/healthz": true, "/readyz": true}

// tokenRequest is the first request of the collection: it fetches an admin
// API token with a machine application's secret and keeps it for the rest.
func (c Catalog) tokenRequest() request {
	return request{
		name: "Get an admin API token", method: "POST", path: "/oauth2/token", variable: "auth_url",
		form: [][2]string{
			{"grant_type", "client_credentials"},
			{"resource", c.Resource},
			{"scope", "{{admin_scope}}"},
		},
		basicAuth:   true,
		storeToken:  "admin_token",
		description: "A machine application with a client secret, allowed the admin API's scopes, signs in here; the token is kept in admin_token.",
	}
}

var forms = map[string][][2]string{
	"/oauth2/token":                {{"grant_type", "authorization_code"}, {"code", ""}, {"redirect_uri", ""}, {"code_verifier", ""}},
	"/oauth2/introspect":           {{"token", "{{admin_token}}"}},
	"/oauth2/revoke":               {{"token", ""}},
	"/oauth2/par":                  {{"response_type", "code"}, {"redirect_uri", ""}, {"scope", "openid"}, {"code_challenge", ""}, {"code_challenge_method", "S256"}},
	"/oauth2/device_authorization": {{"scope", "openid"}},
}

var queries = map[string][][2]string{
	"/oauth2/authorize": {{"response_type", "code"}, {"client_id", "{{client_id}}"}, {"redirect_uri", ""}, {"scope", "openid"}, {"code_challenge", ""}, {"code_challenge_method", "S256"}, {"state", ""}},
}

func (c Catalog) folders() []*folder {
	var out []*folder
	for _, site := range c.Sites {
		root := &folder{name: site.Name, site: site}
		groups := map[string]*folder{}

		routes := slices.Clone(site.Routes)
		sort.SliceStable(routes, func(i, j int) bool {
			if routes[i].Path != routes[j].Path {
				return routes[i].Path < routes[j].Path
			}
			return methodOrder(routes[i].Method) < methodOrder(routes[j].Method)
		})

		if site.Auth == AdminToken {
			root.requests = append(root.requests, c.tokenRequest())
		}
		for _, route := range routes {
			if skipped[route.Path] || route.Method == "HEAD" {
				continue
			}
			group := groupOf(route.Path)
			f, ok := groups[group]
			if site.Flat {
				f = root
			} else if !ok {
				f = &folder{name: group, site: site}
				groups[group] = f
				root.children = append(root.children, f)
			}
			r := request{
				name:   nameOf(route),
				method: route.Method,
				path:   route.Path,
				body:   bodies[strings.TrimSuffix(route.Handler, "-fm")],
				query:  queries[route.Path],
			}
			if route.Method == "POST" {
				r.form = forms[route.Path]
				if r.form != nil {
					r.basicAuth = route.Path != "/oauth2/device_authorization"
				}
			}
			if r.form == nil && r.body == "" && writes(route.Method) {
				r.body = "{}"
			}
			f.requests = append(f.requests, r)
		}
		root.liftLone()
		out = append(out, root)
	}
	return out
}

// liftLone puts a request that would be alone in a folder beside the folders:
// Postman shows a folder's documentation when it is opened, not its requests,
// so each folder is one more place to look.
func (f *folder) liftLone() {
	f.children = slices.DeleteFunc(f.children, func(child *folder) bool {
		if len(child.requests) != 1 {
			return false
		}
		f.requests = append(f.requests, child.requests[0])
		return true
	})
}

// apiPrefixes are left out of a request's name, which Postman's sidebar cuts
// short: its folder says which API it is, and its address says the rest.
var apiPrefixes = []string{"/api/v1/admin", "/api/v1/my", "/api/v1/auth", "/api/v1/native"}

func nameOf(route gin.RouteInfo) string {
	path := route.Path
	for _, prefix := range apiPrefixes {
		if rest, ok := strings.CutPrefix(path, prefix+"/"); ok {
			path = "/" + rest
			break
		}
	}
	return route.Method + " " + path
}

func (r request) baseVariable(site Site) string {
	if r.variable != "" {
		return r.variable
	}
	return site.Variable
}

func writes(method string) bool {
	return method == "POST" || method == "PUT" || method == "PATCH"
}

func methodOrder(method string) int {
	return slices.Index([]string{"GET", "POST", "PUT", "PATCH", "DELETE"}, method)
}

// groupOf names a route's folder: the part of the API it belongs to at the
// issuer, else the segment after its API's prefix.
func groupOf(path string) string {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	switch {
	case strings.HasPrefix(path, "/api/v1/auth/"):
		return "Sign-in pages"
	case strings.HasPrefix(path, "/api/v1/native/"):
		return "Native sign-in"
	case len(segments) >= 4 && segments[0] == "api" && segments[1] == "v1":
		return segments[3]
	case strings.HasPrefix(path, "/oauth2/social/"), strings.HasPrefix(path, "/oauth2/sso/"):
		return "Social and SSO"
	case segments[0] == ".well-known" || segments[0] == "oauth2":
		return "OAuth 2.0 and OpenID Connect"
	}
	return segments[0]
}

func (c Catalog) variables() [][2]string {
	vars := [][2]string{}
	for _, site := range c.Sites {
		vars = append(vars, [2]string{site.Variable, site.BaseURL})
	}
	return append(vars,
		[2]string{"client_id", ""},
		[2]string{"client_secret", ""},
		[2]string{"admin_scope", "users.read"},
		[2]string{"admin_token", ""},
		[2]string{"my_token", ""},
	)
}

func bearerVariable(a Auth) string {
	switch a {
	case AdminToken:
		return "admin_token"
	case MyToken:
		return "my_token"
	}
	return ""
}

// description is what Postman shows when the collection is opened.
func (c Catalog) description() string {
	count := 0
	lines := []string{}
	for _, f := range c.folders() {
		in := len(f.requests)
		for _, child := range f.children {
			in += len(child.requests)
		}
		count += in
		lines = append(lines, fmt.Sprintf("- **%s**: %d requests at `{{%s}}`", f.name, in, f.site.Variable))
	}
	return fmt.Sprintf("%d requests, ready to send. They are in the sidebar: press the arrow beside a folder to see them.\n\n%s\n\n"+
		"For the admin API, set `client_id` and `client_secret` in this collection's variables and send \"Get an admin API token\" first.",
		count, strings.Join(lines, "\n"))
}

// Postman is a Postman collection, schema v2.1.
func (c Catalog) Postman() ([]byte, error) {
	type kv = map[string]any
	pair := func(items [][2]string) []kv {
		out := []kv{}
		for _, item := range items {
			out = append(out, kv{"key": item[0], "value": item[1], "type": "text"})
		}
		return out
	}

	var item func(f *folder, site Site) kv
	requestItem := func(r request, site Site) kv {
		base := "{{" + r.baseVariable(site) + "}}"
		path := strings.Split(strings.TrimPrefix(r.path, "/"), "/")
		url := kv{"raw": base + r.path, "host": []string{base}, "path": path}
		var params []kv
		for _, segment := range path {
			if name, ok := strings.CutPrefix(segment, ":"); ok {
				params = append(params, kv{"key": name, "value": ""})
			}
		}
		if params != nil {
			url["variable"] = params
		}
		if r.query != nil {
			url["query"] = pair(r.query)
			for _, q := range r.query {
				url["raw"] = url["raw"].(string) + map[bool]string{true: "?", false: "&"}[q == r.query[0]] + q[0] + "=" + q[1]
			}
		}
		req := kv{"method": r.method, "url": url, "header": []kv{}}
		if r.description != "" {
			req["description"] = r.description
		}
		switch {
		case r.form != nil:
			req["body"] = kv{"mode": "urlencoded", "urlencoded": pair(r.form)}
		case r.body != "":
			req["header"] = []kv{{"key": "Content-Type", "value": "application/json"}}
			req["body"] = kv{"mode": "raw", "raw": r.body, "options": kv{"raw": kv{"language": "json"}}}
		}
		if r.basicAuth {
			req["auth"] = kv{"type": "basic", "basic": []kv{
				{"key": "username", "value": "{{client_id}}", "type": "string"},
				{"key": "password", "value": "{{client_secret}}", "type": "string"},
			}}
		}
		out := kv{"name": r.name, "request": req}
		if r.storeToken != "" {
			out["event"] = []kv{{"listen": "test", "script": kv{"type": "text/javascript", "exec": []string{
				fmt.Sprintf("pm.collectionVariables.set(%q, pm.response.json().access_token);", r.storeToken),
			}}}}
		}
		return out
	}
	item = func(f *folder, site Site) kv {
		items := []kv{}
		for _, r := range f.requests {
			items = append(items, requestItem(r, site))
		}
		for _, child := range f.children {
			items = append(items, item(child, site))
		}
		return kv{"name": f.name, "item": items}
	}

	items := []kv{}
	for _, f := range c.folders() {
		folderItem := item(f, f.site)
		if f.site.Description != "" {
			folderItem["description"] = f.site.Description
		}
		if v := bearerVariable(f.site.Auth); v != "" {
			folderItem["auth"] = kv{"type": "bearer", "bearer": []kv{{"key": "token", "value": "{{" + v + "}}", "type": "string"}}}
		} else {
			folderItem["auth"] = kv{"type": "noauth"}
		}
		items = append(items, folderItem)
	}

	// A variable's type is one of the schema's own, unlike a form field's.
	variables := []kv{}
	for _, v := range c.variables() {
		variables = append(variables, kv{"key": v[0], "value": v[1], "type": "string"})
	}

	return json.MarshalIndent(kv{
		"info": kv{
			"name":        c.Name,
			"description": c.description(),
			"schema":      "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
		},
		"item":     items,
		"variable": variables,
	}, "", "  ")
}

// fileName makes a request's or folder's name safe as a file name:
// letters, digits, dashes and spaces only, so never a separator or a
// parent directory.
func fileName(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == ' ':
			b.WriteRune(r)
		case r == '/', r == '.':
			b.WriteRune(' ')
		}
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	if out == "" {
		return "request"
	}
	return out
}
