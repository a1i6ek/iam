// Package collection exports every route of the three APIs as a Postman or
// Bruno collection, for trying the API by hand.
package collection

import (
	"archive/zip"
	"bytes"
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
	Routes      []gin.RouteInfo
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
			if !ok {
				f = &folder{name: group, site: site}
				groups[group] = f
				root.children = append(root.children, f)
			}
			r := request{
				name:   route.Method + " " + route.Path,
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
		out = append(out, root)
	}
	return out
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

// groupOf names a route's folder: the segment after its API's prefix.
func groupOf(path string) string {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	switch {
	case len(segments) >= 4 && segments[0] == "api" && segments[1] == "v1":
		return segments[3]
	case len(segments) >= 2 && segments[0] == "oauth2" && (segments[1] == "social" || segments[1] == "sso"):
		return "oauth2 " + segments[1]
	case segments[0] == ".well-known" || segments[0] == "oauth2":
		return "oauth2"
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

	return json.MarshalIndent(kv{
		"info": kv{
			"name":   c.Name,
			"schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
		},
		"item":     items,
		"variable": pair(c.variables()),
	}, "", "  ")
}

// Bruno is a Bruno collection: its folder, zipped.
func (c Catalog) Bruno() ([]byte, error) {
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	root := fileName(c.Name) + "/"

	write := func(name, content string) error {
		w, err := archive.Create(root + name)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(content))
		return err
	}

	config, err := json.MarshalIndent(map[string]any{"version": "1", "name": c.Name, "type": "collection", "ignore": []string{"node_modules", ".git"}}, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := write("bruno.json", string(config)+"\n"); err != nil {
		return nil, err
	}

	var env strings.Builder
	env.WriteString("vars {\n")
	for _, v := range c.variables() {
		fmt.Fprintf(&env, "  %s: %s\n", v[0], v[1])
	}
	env.WriteString("}\n")
	if err := write("environments/Default.bru", env.String()); err != nil {
		return nil, err
	}

	for i, f := range c.folders() {
		dir := fileName(f.name) + "/"
		var meta strings.Builder
		fmt.Fprintf(&meta, "meta {\n  name: %s\n  seq: %d\n}\n", f.name, i+1)
		if v := bearerVariable(f.site.Auth); v != "" {
			fmt.Fprintf(&meta, "\nauth {\n  mode: bearer\n}\n\nauth:bearer {\n  token: {{%s}}\n}\n", v)
		} else {
			meta.WriteString("\nauth {\n  mode: none\n}\n")
		}
		if f.site.Description != "" {
			fmt.Fprintf(&meta, "\ndocs {\n%s\n}\n", indent(f.site.Description))
		}
		if err := write(dir+"folder.bru", meta.String()); err != nil {
			return nil, err
		}
		for j, r := range f.requests {
			if err := write(dir+fileName(r.name)+".bru", bruRequest(r, f.site, j+1)); err != nil {
				return nil, err
			}
		}
		for k, child := range f.children {
			sub := dir + fileName(child.name) + "/"
			if err := write(sub+"folder.bru", fmt.Sprintf("meta {\n  name: %s\n  seq: %d\n}\n\nauth {\n  mode: inherit\n}\n", child.name, k+len(f.requests)+1)); err != nil {
				return nil, err
			}
			for j, r := range child.requests {
				if err := write(sub+fileName(r.name)+".bru", bruRequest(r, f.site, j+1)); err != nil {
					return nil, err
				}
			}
		}
	}

	if err := archive.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func bruRequest(r request, site Site, seq int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "meta {\n  name: %s\n  type: http\n  seq: %d\n}\n\n", r.name, seq)

	bodyMode := "none"
	switch {
	case r.form != nil:
		bodyMode = "formUrlEncoded"
	case r.body != "":
		bodyMode = "json"
	}
	authMode := "inherit"
	if r.basicAuth {
		authMode = "basic"
	}
	url := "{{" + r.baseVariable(site) + "}}" + r.path
	if r.query != nil {
		var parts []string
		for _, q := range r.query {
			parts = append(parts, q[0]+"="+q[1])
		}
		url += "?" + strings.Join(parts, "&")
	}
	fmt.Fprintf(&b, "%s {\n  url: %s\n  body: %s\n  auth: %s\n}\n", strings.ToLower(r.method), url, bodyMode, authMode)

	block := func(name string, items [][2]string) {
		fmt.Fprintf(&b, "\n%s {\n", name)
		for _, item := range items {
			fmt.Fprintf(&b, "  %s: %s\n", item[0], item[1])
		}
		b.WriteString("}\n")
	}
	if r.query != nil {
		block("params:query", r.query)
	}
	var params [][2]string
	for _, segment := range strings.Split(r.path, "/") {
		if name, ok := strings.CutPrefix(segment, ":"); ok {
			params = append(params, [2]string{name, ""})
		}
	}
	if params != nil {
		block("params:path", params)
	}
	if r.basicAuth {
		block("auth:basic", [][2]string{{"username", "{{client_id}}"}, {"password", "{{client_secret}}"}})
	}
	switch bodyMode {
	case "formUrlEncoded":
		block("body:form-urlencoded", r.form)
	case "json":
		fmt.Fprintf(&b, "\nbody:json {\n%s\n}\n", indent(r.body))
	}
	if r.storeToken != "" {
		fmt.Fprintf(&b, "\nscript:post-response {\n  bru.setVar(%q, res.body.access_token);\n}\n", r.storeToken)
	}
	if r.description != "" {
		fmt.Fprintf(&b, "\ndocs {\n%s\n}\n", indent(r.description))
	}
	return b.String()
}

func indent(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = "  " + line
	}
	return strings.Join(lines, "\n")
}

// fileName makes a request's or folder's name safe as a file name in the
// archive: letters, digits, dashes and spaces only, so never a separator
// or a parent directory.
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
