// Package apitypes holds the API's answers to the types the apps read them
// with (web/<app>/src/lib/api/types.ts): a field renamed on one side and not
// the other would otherwise only show as something missing on a page. Tests
// use it; nothing else does.
package apitypes

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	Admin = "admin"
	Auth  = "auth"
	My    = "my"
)

func Match(t *testing.T, app, name string, value any, serverOnly ...string) {
	t.Helper()

	declared, err := fieldsOf(read(t, app), name)
	if err != nil {
		t.Fatalf("web/%s/src/lib/api/types.ts: %v", app, err)
	}
	sent := jsonFields(reflect.TypeOf(value))
	for _, field := range sent {
		if !slices.Contains(declared, field) && !slices.Contains(serverOnly, field) {
			t.Errorf("%s: the server sends %q, which web/%s's type does not have", name, field, app)
		}
	}
	for _, field := range declared {
		if !slices.Contains(sent, field) {
			t.Errorf("%s: web/%s's type has %q, which the server never sends", name, app, field)
		}
	}
}

func read(t *testing.T, app string) string {
	t.Helper()

	source, err := os.ReadFile(filepath.Join(repoRoot(t), "web", app, "src", "lib", "api", "types.ts"))
	if err != nil {
		t.Fatal(err)
	}
	return string(source)
}

func repoRoot(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod above the test's folder")
		}
		dir = parent
	}
}

var field = regexp.MustCompile(`(?m)^\t(\w+)\??:`)

func fieldsOf(source, name string) ([]string, error) {
	_, body, found := strings.Cut("\n"+source, "\nexport type "+name+" = {\n")
	if !found {
		return nil, fmt.Errorf("there is no object type %s", name)
	}
	body, _, found = strings.Cut(body, "\n};")
	if !found {
		return nil, fmt.Errorf("%s does not end", name)
	}

	var names []string
	for _, match := range field.FindAllStringSubmatch(body, -1) {
		names = append(names, match[1])
	}
	return names, nil
}

func jsonFields(typ reflect.Type) []string {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}

	var names []string
	for i := range typ.NumField() {
		field := typ.Field(i)
		tag, _, _ := strings.Cut(field.Tag.Get("json"), ",")

		switch {
		case tag == "-":
		case field.Anonymous && tag == "":
			names = append(names, jsonFields(field.Type)...)
		case !field.IsExported():
		case tag != "":
			names = append(names, tag)
		default:
			names = append(names, field.Name)
		}
	}

	return names
}
