package http

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/a1i6ek/iam/i18n"
	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/http/respond"
)

var clientCodes = []string{"network", "unknown", "signed_out", "csrf_failed", "method_not_allowed"}

func TestErrorCodesMatchTheCatalogs(t *testing.T) {
	defined := map[i18n.App]map[string]bool{}

	for _, problem := range respond.Problems() {
		english := ""

		for _, app := range problem.Apps {
			if defined[app] == nil {
				defined[app] = map[string]bool{}
			}
			defined[app][problem.Code] = true

			text, ok := i18n.Text(app, problem.Key())
			if !ok {
				t.Errorf("%s: %s is missing from i18n/%s/", problem.Code, problem.Key(), app)
				continue
			}

			if english != "" && text != english {
				t.Errorf("%s says %q for %s and %q for another app; one problem, one sentence",
					problem.Key(), text, app, english)
			}
			english = text
		}
	}

	for _, app := range i18n.Apps {
		for _, key := range i18n.Keys(app) {
			code, isError := strings.CutPrefix(key, "error.")
			if !isError || defined[app][code] || slices.Contains(clientCodes, code) {
				continue
			}

			t.Errorf("i18n/%s/ has %s, which the server never answers %s with", app, key, app)
		}
	}
}

func TestEveryProviderProblemIsAnswered(t *testing.T) {
	for _, refused := range authreq.Problems() {
		problem, ok := respond.Lookup(refused.Code)
		if !ok {
			t.Errorf("authreq.%s has no problem in the public API", refused.Code)
			continue
		}
		if !slices.Contains(problem.Apps, i18n.IAM) {
			t.Errorf("%s is not for the sign-in pages", refused.Code)
		}
	}
}

func TestErrorParametersAreSent(t *testing.T) {
	sent := map[string][]string{
		"rate_limited":                       {"seconds"},
		"my_scope_missing":                   {"scope"},
		"cross_origin":                       {"origin"},
		"password_too_short":                 {"min"},
		"admin_password_too_short":           {"min"},
		"admin_idle_timeout_out_of_range":    {"min", "max"},
		"language_copy_missing":              {"code"},
		"translation_too_long":               {"key", "max"},
		"sso_required":                       {"slug", "name"},
		"sso_slug_taken":                     {"slug"},
		"sso_domain_taken":                   {"domain"},
		"sso_domain_invalid":                 {"domain"},
		"sso_discovery_failed":               {"reason"},
		"sso_metadata_invalid":               {"reason"},
		"sso_role_mapping_invalid":           {"group"},
		"sso_role_forbidden":                 {"role"},
		"sso_role_excluded":                  {"role"},
		"mail_test_failed":                   {"reason"},
		"phone_test_failed":                  {"reason"},
		"mail_content_key_unknown":           {"key"},
		"cache_ttl_invalid":                  {"max"},
		"api_scope_foreign":                  {"scope"},
		"api_too_many_scopes":                {"max"},
		"api_too_many_introspectors":         {"max"},
		"api_introspector_public":            {"name"},
		"api_too_many_exchange_rules":        {"max"},
		"api_exchange_public":                {"name"},
		"api_exchange_rule_repeated":         {"name", "subject"},
		"api_exchange_rule_no_scope":         {"name"},
		"application_api_scope_foreign":      {"api"},
		"application_too_many_uris":          {"max"},
		"application_secret_overlap_invalid": {"max"},
		"social_provider_kind_invalid":       {"kinds"},
		"user_password_too_short":            {"min"},
		"admin_role_permission_unknown":      {"permission"},
		"mail_content_too_long":              {"key"},
		"user_field_built_in":                {"name"},
		"language_built_in":                  {"name"},
		"user_field_value_taken":             {"field"},
		"user_role_inherits_forbidden":       {"role"},
		"user_role_inherits_foreign":         {"role"},
		"validation.max":                     {"field", "max"},
		"validation.min":                     {"field", "min"},
		"validation.oneof":                   {"field", "values"},
		"validation.startswith":              {"field", "prefix"},
		"validation.eqfield":                 {"field", "other"},
	}

	for _, problem := range respond.Problems() {
		want := sent[problem.Code]
		if strings.HasPrefix(problem.Code, "validation.") && want == nil {
			want = []string{"field"}
		}

		for _, app := range problem.Apps {
			text, _ := i18n.Text(app, problem.Key())

			for _, match := range placeholders(text) {
				if !slices.Contains(want, match) {
					t.Errorf("%s in %s names {%s}, which the server does not send", problem.Key(), app, match)
				}
			}
		}
	}
}

func placeholders(text string) []string {
	var out []string

	for {
		start := strings.IndexByte(text, '{')
		if start < 0 {
			return out
		}
		end := strings.IndexByte(text[start:], '}')
		if end < 0 {
			return out
		}

		out = append(out, text[start+1:start+end])
		text = text[start+end+1:]
	}
}

func TestNoHandlerWritesItsOwnSentence(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") ||
			strings.HasPrefix(path, "kit/respond/") {
			return err
		}
		for i, line := range strings.Split(read(t, path), "\n") {
			if strings.Contains(line, "respond.Fault{") {
				t.Errorf("%s:%d writes its own Fault; define a problem (or respond.Invalid a model's sentence)", path, i+1)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
