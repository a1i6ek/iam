package migrations

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// Dir is where migrations are written, from the module root.
const Dir = "internal/database/migrations"

var validName = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

// Create writes an empty migration in dir, numbered after the newest, and says
// where.
func Create(dir, name string) (string, error) {
	if !validName.MatchString(name) {
		return "", fmt.Errorf("name the migration in lower case with underscores (add_x), not %q", name)
	}

	versions, err := Versions()
	if err != nil {
		return "", err
	}

	path := filepath.Join(dir, fmt.Sprintf("%05d_%s.sql", versions[len(versions)-1]+1, name))
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	if _, err := file.WriteString(template); err != nil {
		_ = file.Close()
		return "", err
	}
	return path, file.Close()
}

const template = `-- What this changes, and why.

-- +goose Up

-- +goose Down
-- What is lost.
`
