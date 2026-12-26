package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a1i6ek/iam/internal/brand"
)

func TestTheScriptsReadDotEnvLikeTheServer(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not installed")
	}

	lib, err := filepath.Abs(filepath.Join("..", "..", "scripts", "lib.sh"))
	if err != nil {
		t.Fatal(err)
	}

	name := env("SECRET_KEY")

	tests := []struct {
		name string
		env  string
	}{
		{"a base64 key, ending in one =", name + "=abc/def+ghi0123456789abcdefghijklmnopqrstu=\n"},
		{"a value ending in ==", name + "=abc0123456789abcdefghijklmnopqrstuvwx==\n"},
		{"an = inside the value", name + "=a=b=c\n"},
		{"double quotes", name + `="quoted value"` + "\n"},
		{"single quotes", name + "='quoted value'\n"},
		{"export in front", "export " + name + "=exported\n"},
		{"spaces around the =", name + " = spaced\n"},
		{"a comment after the value", name + "=commented # not part of it\n"},
		{"Windows line endings", name + "=crlf=\r\n"},
		{"the same name twice", name + "=first=\n" + name + "=second=\n"},
		{"an empty value", name + "=\n"},
		{"no final newline", name + "=unterminated="},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			writeEnv(t, test.env)
			dir, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}

			v, err := read()
			if err != nil {
				t.Fatal(err)
			}
			server := v.GetString(name)

			script := exec.Command(bash, "-c", `. "$1" >/dev/null && cd "$2" && load_env && printf '%s' "${`+name+`-}"`, "bash", lib, dir)
			script.Env = withoutPrefixedVariables(os.Environ())
			out, err := script.Output()
			if err != nil {
				t.Fatalf("load_env: %v", err)
			}

			if got := string(out); got != server {
				t.Errorf("load_env read %q, the server %q", got, server)
			}
		})
	}
}

func withoutPrefixedVariables(environ []string) []string {
	var kept []string
	for _, pair := range environ {
		if !strings.HasPrefix(pair, brand.EnvPrefix) {
			kept = append(kept, pair)
		}
	}
	return kept
}

func TestDotEnvLocalIsReadBeforeDotEnvProd(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not installed")
	}

	lib, err := filepath.Abs(filepath.Join("..", "..", "scripts", "lib.sh"))
	if err != nil {
		t.Fatal(err)
	}

	name := env("ISSUER")

	tests := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"only .env.prod", map[string]string{".env.prod": "docker"}, "docker"},
		{"only .env.local", map[string]string{".env.local": "local"}, "local"},
		{"both", map[string]string{".env.prod": "docker", ".env.local": "local"}, "local"},
		{"a plain .env, which nothing reads", map[string]string{".env": "stray"}, ""},
		{"neither", map[string]string{}, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clearEnv(t)
			dir := t.TempDir()
			for file, value := range test.files {
				if err := os.WriteFile(filepath.Join(dir, file), []byte(name+"="+value+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			t.Chdir(dir)

			v, err := read()
			if err != nil {
				t.Fatal(err)
			}
			if got := v.GetString(name); got != test.want {
				t.Errorf("the server read %q, want %q", got, test.want)
			}

			script := exec.Command(bash, "-c", `. "$1" >/dev/null && cd "$2" && load_env && printf '%s' "${`+name+`-}"`, "bash", lib, dir)
			script.Env = withoutPrefixedVariables(os.Environ())
			out, err := script.Output()
			if err != nil {
				t.Fatalf("load_env: %v", err)
			}
			if got := string(out); got != test.want {
				t.Errorf("load_env read %q, want %q", got, test.want)
			}
		})
	}
}
