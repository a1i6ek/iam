package migrations

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"
)

// goose applies migrations by version, so a gap or a repeat would leave one
// out or run two in an order nobody chose.
func TestTheVersionsCountUpFromTheSchema(t *testing.T) {
	versions, err := Versions()
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) == 0 {
		t.Fatal("no migration is embedded")
	}
	for i, version := range versions {
		if want := int64(i + 1); version != want {
			t.Errorf("migration %d is version %d, want %d", i, version, want)
		}
	}
}

func TestANewMigrationIsTheNextNumber(t *testing.T) {
	versions, err := Versions()
	if err != nil {
		t.Fatal(err)
	}
	next := versions[len(versions)-1] + 1

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"a name in lower case", "add_widgets", false},
		{"a name with spaces", "add widgets", true},
		{"a name in capitals", "AddWidgets", true},
		{"a path", "../add_widgets", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path, err := Create(dir, tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Create(%q) wrote %s, want it refused", tt.input, path)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}

			if version, err := goose.NumericComponent(path); err != nil || version != next {
				t.Errorf("wrote %s, version %d (%v), want version %d", path, version, err, next)
			}
			if _, err := Create(dir, tt.input); err == nil {
				t.Error("a second migration of the same name was written over the first")
			}
		})
	}
}

// `make migrate-new` writes there, from the module root: a move that misses
// the constant would only show the next time somebody adds a migration.
func TestMigrationsAreWrittenWhereTheyAre(t *testing.T) {
	if _, err := os.Stat(filepath.Join("../../..", Dir, "00001_schema.sql")); err != nil {
		t.Errorf("%s is not where the migrations are: %v", Dir, err)
	}
}
