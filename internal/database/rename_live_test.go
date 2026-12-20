package database_test

import (
	"io"
	"log/slog"
	"testing"

	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/database"
	"github.com/a1i6ek/iam/internal/database/databasetest"
	"github.com/a1i6ek/iam/internal/model"
	"gorm.io/gorm"
)

// An installation from before the rename holds the system APIs the server
// made and the sign-in pages' translations under the old slug; the changelog renames
// them, so the server finds them at its next start, and leaves an API an
// administrator named alone.
func TestLiveTheRenameToIAMMovesWhatTheOldSlugNamed(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	migrateDownTo(t, db, log, 4)

	theirs := model.API{Name: "Orders", Identifier: "urn:id:orders", SigningAlgorithm: model.AlgRS256}
	old := []*model.API{
		{Name: "Admin API", Identifier: "urn:id:admin-api", System: model.SystemAdminAPI, SigningAlgorithm: model.AlgRS256},
		{Name: "My API", Identifier: "urn:id:my-api", System: model.SystemMyAPI, SigningAlgorithm: model.AlgRS256},
		&theirs,
	}
	for _, api := range old {
		if err := db.Create(api).Error; err != nil {
			t.Fatal(err)
		}
	}
	var english model.Language
	if err := db.First(&english, "code = ?", "en").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Translation{LanguageID: english.ID, App: "id", Messages: map[string]string{"login.title": "Hi"}}).Error; err != nil {
		t.Fatal(err)
	}

	if err := database.Migrate(db, log); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "the admin API", got: identifierOf(t, db, model.SystemAdminAPI), want: brand.AdminAPIIdentifier},
		{name: "the My API", got: identifierOf(t, db, model.SystemMyAPI), want: brand.MyAPIIdentifier},
		{name: "an administrator's API", got: identifierByID(t, db, theirs), want: "urn:id:orders"},
		{name: "the sign-in pages' translation", got: translationApp(t, db, english), want: "iam"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("after the rename, %s is %q, want %q", tt.name, tt.got, tt.want)
		}
	}

	migrateDownTo(t, db, log, 4)
	if got := identifierOf(t, db, model.SystemMyAPI); got != "urn:id:my-api" {
		t.Errorf("after going down, the My API is %q, want urn:id:my-api", got)
	}
	if got := translationApp(t, db, english); got != "id" {
		t.Errorf("after going down, the translation is for %q, want id", got)
	}
}

func migrateDownTo(t *testing.T, db *gorm.DB, log *slog.Logger, target int64) {
	t.Helper()
	for {
		var version int64
		if err := db.Raw(`SELECT COALESCE(MAX(version_id), 0) FROM ` + database.VersionTable + ` WHERE is_applied`).Scan(&version).Error; err != nil {
			t.Fatal(err)
		}
		if version <= target {
			return
		}
		if err := database.MigrateDown(db, log); err != nil {
			t.Fatal(err)
		}
	}
}

func identifierOf(t *testing.T, db *gorm.DB, system string) string {
	t.Helper()
	var api model.API
	if err := db.First(&api, "system = ?", system).Error; err != nil {
		t.Fatal(err)
	}
	return api.Identifier
}

func identifierByID(t *testing.T, db *gorm.DB, of model.API) string {
	t.Helper()
	var api model.API
	if err := db.First(&api, "id = ?", of.ID).Error; err != nil {
		t.Fatal(err)
	}
	return api.Identifier
}

func translationApp(t *testing.T, db *gorm.DB, language model.Language) string {
	t.Helper()
	var translation model.Translation
	if err := db.First(&translation, "language_id = ?", language.ID).Error; err != nil {
		t.Fatal(err)
	}
	return translation.App
}
