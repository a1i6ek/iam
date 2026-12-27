package brand

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	testLogo = `<svg viewBox="0 0 40 10" xmlns="http://www.w3.org/2000/svg"><g fill="#c00"><path d="M0 0H10V10H0Z"/></g>` +
		`<path fill="white" d="M2 2H8V8H2Z"/><path fill="#111" fill-rule="evenodd" d="M12 0H40V10H12Z"/></svg>`
	testIcon = `<svg viewBox="0 0 8 8" xmlns="http://www.w3.org/2000/svg"><circle cx="4" cy="4" r="4" fill="#c00"/></svg>`
)

// brandCopy is the files `make brand` writes, in a folder of their own.
func brandCopy(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}

	root, dir := repoRoot(t), t.TempDir()
	files := []string{"internal/brand/favicon.svg", "web/ui/lib/logo.ts"}
	for _, app := range logoApps {
		for _, file := range []string{"brand.ts", "assets/app-logo.svg", "assets/favicon.svg", "ui/lib/logo.ts"} {
			files = append(files, app+"/src/lib/"+file)
		}
	}
	for _, file := range files {
		to := filepath.Join(dir, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(to, []byte(read(t, filepath.Join(root, filepath.FromSlash(file)))), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func runBrand(t *testing.T, dir string, settings ...string) (string, error) {
	t.Helper()
	command := exec.Command("node", filepath.Join(repoRoot(t), "scripts/brand.mjs"))
	command.Env = append([]string{"PATH=" + os.Getenv("PATH"), "BRAND_ROOT=" + dir, "BRAND_FROM=" + dir}, settings...)
	said, err := command.CombinedOutput()
	return string(said), err
}

func contents(t *testing.T, dir string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			found[path] = read(t, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestTheAppsNameTheSameCompany(t *testing.T) {
	company := regexp.MustCompile(`(?m)^\tcompany: .+$`)
	var first string
	for _, app := range logoApps {
		line := company.FindString(read(t, filepath.Join(repoRoot(t), app, "src/lib/brand.ts")))
		if first == "" {
			first = line
		}
		if line == "" || line != first {
			t.Errorf("%s has %q, another app %q: run make brand name=…", app, line, first)
		}
	}
}

func TestMakeBrandChangesTheNameInEveryApp(t *testing.T) {
	for name, written := range map[string]string{
		"Acme":              `company: 'Acme',`,
		"  Кофе   Хауз ":    `company: 'Кофе Хауз',`,
		"Ben's":             `company: "Ben's",`,
		`Ben's "Best" \ $&`: `company: 'Ben\'s "Best" \\ $&',`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := brandCopy(t)
			if said, err := runBrand(t, dir, "BRAND_NAME="+name); err != nil {
				t.Fatal(said)
			}
			// Again over what it wrote: it must still find the line, whatever the name held.
			if said, err := runBrand(t, dir, "BRAND_NAME="+name); err != nil || !strings.Contains(said, "Nothing to change") {
				t.Errorf("a second run said %q", said)
			}
			for _, app := range logoApps {
				source := read(t, filepath.Join(dir, app, "src/lib/brand.ts"))
				if !strings.Contains(source, "\t"+written+"\n") {
					t.Errorf("%s does not hold %s", app, written)
				}
				if !strings.Contains(source, "slug: '"+Slug+"'") {
					t.Errorf("%s lost its slug", app)
				}
			}
		})
	}
}

func TestMakeBrandChangesTheLogoAndTheIcon(t *testing.T) {
	dir := brandCopy(t)
	for file, source := range map[string]string{"logo.svg": testLogo, "icon.svg": testIcon} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	said, err := runBrand(t, dir, "BRAND_LOGO=logo.svg", "BRAND_ICON=icon.svg")
	if err != nil || !strings.Contains(said, "drawn as: mark, letter, word") {
		t.Fatalf("%v: %s", err, said)
	}

	drawn := read(t, filepath.Join(dir, "web/ui/lib/logo.ts"))
	for _, want := range []string{"viewBox: '0 0 40 10'", "width: 40", "d: 'M2 2H8V8H2Z'", "evenodd: true"} {
		if !strings.Contains(drawn, want) {
			t.Errorf("logo.ts has no %s", want)
		}
	}
	for _, app := range logoApps {
		if read(t, filepath.Join(dir, app, "src/lib/ui/lib/logo.ts")) != drawn {
			t.Errorf("%s draws another logo than web/ui", app)
		}
		if !strings.Contains(read(t, filepath.Join(dir, app, "src/lib/assets/app-logo.svg")), `class="word" fill-rule="evenodd" d="M12 0H40V10H12Z"`) {
			t.Errorf("%s keeps the old app-logo.svg", app)
		}
	}
	for _, file := range []string{"internal/brand/favicon.svg", "web/my/src/lib/assets/favicon.svg"} {
		if strings.TrimSpace(read(t, filepath.Join(dir, file))) != testIcon {
			t.Errorf("%s keeps the old icon", file)
		}
	}
}

// One bad answer changes nothing, the good ones beside it included.
func TestMakeBrandRefusesWholeWhatItCannotUse(t *testing.T) {
	svg := func(inside string) string {
		return `<svg viewBox="0 0 8 8" xmlns="http://www.w3.org/2000/svg">` + inside + `</svg>`
	}
	for _, each := range []struct{ name, setting, source, why string }{
		{"an empty name", "BRAND_NAME=  ", "", "empty"},
		{"a name of two lines", "BRAND_NAME=A\nB", "", "does not print"},
		{"a long name", "BRAND_NAME=" + strings.Repeat("a", 61), "", "over 60"},
		{"no such logo", "BRAND_LOGO=none.svg", "", "there is no logo"},
		{"not an SVG", "BRAND_LOGO=it.svg", "\x89PNG", "not an SVG"},
		{"text in a logo", "BRAND_LOGO=it.svg", svg(`<text>Acme</text>`), "holds a <text>"},
		{"a moved outline", "BRAND_LOGO=it.svg", svg(`<path transform="scale(2)" d="M0 0Z"/>`), "transform"},
		{"a line in a logo", "BRAND_LOGO=it.svg", svg(`<path stroke="#000" d="M0 0Z"/>`), "strokes"},
		{"a gradient", "BRAND_LOGO=it.svg", svg(`<path fill="url(#a)" d="M0 0Z"/>`), "plain colour"},
		{"code in an outline", "BRAND_LOGO=it.svg", svg(`<path d="M0 0' + alert(1) + '"/>`), "no outline"},
		{"a script in an icon", "BRAND_ICON=it.svg", svg(`<script>alert(1)</script>`), "script"},
		{"a handler in an icon", "BRAND_ICON=it.svg", svg(`<path onclick="a()" d="M0 0Z"/>`), "script"},
		{"another site in an icon", "BRAND_ICON=it.svg", svg(`<use href="https://example.com/a.svg#a"/>`), "link"},
	} {
		t.Run(each.name, func(t *testing.T) {
			dir := brandCopy(t)
			if err := os.WriteFile(filepath.Join(dir, "it.svg"), []byte(each.source), 0o644); err != nil {
				t.Fatal(err)
			}
			before := contents(t, dir)

			settings := []string{each.setting}
			if !strings.HasPrefix(each.setting, "BRAND_NAME") {
				settings = append(settings, "BRAND_NAME=Acme")
			}
			said, err := runBrand(t, dir, settings...)
			if err == nil || !strings.Contains(said, each.why) {
				t.Errorf("said %q, want a refusal with %q", said, each.why)
			}
			for path, source := range contents(t, dir) {
				if before[path] != source {
					t.Errorf("%s was changed", path)
				}
			}
		})
	}
}
