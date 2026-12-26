package brand

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var brands = map[string][]string{
	"web/admin/src/lib/brand.ts": {AdminSessionCookie, HostPrefix + AdminSessionCookie},
	"web/auth/src/lib/brand.ts":  {UserSessionCookie, HostPrefix + UserSessionCookie, LanguageCookie},
	"web/my/src/lib/brand.ts":    {},
}

func TestTheSlugIsAnIdentifier(t *testing.T) {
	if !regexp.MustCompile(`^[a-z][a-z0-9]*$`).MatchString(Slug) {
		t.Errorf("Slug = %q, want lower-case letters and digits, starting with a letter", Slug)
	}
	if EnvPrefix != strings.ToUpper(Slug)+"_" {
		t.Errorf("EnvPrefix = %q, want the slug in capitals and an underscore", EnvPrefix)
	}
}

func TestTheAppsBuildTheSameNames(t *testing.T) {
	root := repoRoot(t)

	for file, cookies := range brands {
		t.Run(file, func(t *testing.T) {
			source := read(t, filepath.Join(root, filepath.FromSlash(file)))

			if !strings.Contains(source, "slug: '"+Slug+"'") {
				t.Errorf("%s has no slug: '%s', which the server has", file, Slug)
			}

			resolved := strings.ReplaceAll(source, "${BRAND.slug}", Slug)
			for _, cookie := range cookies {
				if !strings.Contains(resolved, "`"+cookie+"`") {
					t.Errorf("%s does not build %q, which the server reads back", file, cookie)
				}
			}
		})
	}
}

var logoApps = map[string]string{
	"web/admin": "src/lib/components/ui/BrandLogo.svelte",
	"web/auth":  "src/lib/components/layout/BrandLogo.svelte",
	"web/my":    "src/lib/components/layout/BrandLogo.svelte",
}

func TestTheAppsShowTheSameLogo(t *testing.T) {
	root := repoRoot(t)
	path := regexp.MustCompile(`<path[^>]*\sd="([^"]+)"`)

	assets := map[string]string{}
	for app, component := range logoApps {
		t.Run(app, func(t *testing.T) {
			for _, asset := range []string{"app-logo.svg", "favicon.svg"} {
				source := read(t, filepath.Join(root, filepath.FromSlash(app), "src/lib/assets", asset))
				if first, seen := assets[asset]; seen && first != source {
					t.Errorf("%s/src/lib/assets/%s differs from another app's", app, asset)
				}
				assets[asset] = source
			}

			outlines := path.FindAllStringSubmatch(assets["app-logo.svg"], -1)
			if len(outlines) == 0 {
				t.Fatalf("%s's app-logo.svg has no outline", app)
			}
			drawn := read(t, filepath.Join(root, filepath.FromSlash(app), filepath.FromSlash(component)))
			for index, outline := range outlines {
				if !strings.Contains(drawn, "'"+outline[1]+"'") {
					t.Errorf("%s does not draw outline %d of %s/src/lib/assets/app-logo.svg", component, index+1, app)
				}
			}
		})
	}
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
			t.Fatal("go.mod is nowhere above this package, so the apps cannot be found")
		}
		dir = parent
	}
}

func read(t *testing.T, path string) string {
	t.Helper()

	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	return string(source)
}
