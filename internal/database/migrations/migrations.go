// Package migrations is every migration, as goose SQL files numbered in the
// order they run: 00001_schema.sql makes the whole schema and its first rows,
// and each later file changes it. They are compiled into the binary, so
// nothing is read from disk at run time. One that has run anywhere is never
// edited.
package migrations

import (
	"embed"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
)

// Files holds every migration.
//
//go:embed *.sql
var Files embed.FS

// Versions are the migrations' versions, oldest first.
func Versions() ([]int64, error) {
	names, err := fs.Glob(Files, "*.sql") // sorted, and so by version
	if err != nil {
		return nil, err
	}

	versions := make([]int64, len(names))
	for i, name := range names {
		if versions[i], err = goose.NumericComponent(name); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	return versions, nil
}
