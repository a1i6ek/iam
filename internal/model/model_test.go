package model

import (
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestBeforeCreateSetsID(t *testing.T) {
	admin := &Admin{}

	if err := admin.BeforeCreate(nil); err != nil {
		t.Fatal(err)
	}

	if admin.ID == uuid.Nil {
		t.Fatal("ID is still nil after BeforeCreate")
	}
	if got := admin.ID.Version(); got != 7 {
		t.Errorf("uuid version = %d, want 7 (v7 ids sort by creation time)", got)
	}
}

func TestBeforeCreateKeepsExistingID(t *testing.T) {
	want := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	admin := &Admin{ID: want}

	if err := admin.BeforeCreate(nil); err != nil {
		t.Fatal(err)
	}

	if admin.ID != want {
		t.Errorf("ID = %s, want the id it was given (%s)", admin.ID, want)
	}
}

func TestIDsSortByCreationOrder(t *testing.T) {
	var previous string

	for i := range 50 {
		row := &Admin{}
		if err := row.BeforeCreate(nil); err != nil {
			t.Fatal(err)
		}

		if id := row.ID.String(); id <= previous && i > 0 {
			t.Fatalf("id %s does not sort after %s", id, previous)
		} else {
			previous = id
		}
	}
}

func TestAuditLogBeforeCreateSetsID(t *testing.T) {
	entry := &AuditLog{Action: "admin_users.create"}

	if err := entry.BeforeCreate(nil); err != nil {
		t.Fatal(err)
	}

	if entry.ID == uuid.Nil {
		t.Fatal("ID is still nil after BeforeCreate")
	}
}

func TestAllListsEveryModel(t *testing.T) {
	if got, want := len(All()), 58; got != want {
		t.Errorf("All() has %d models, want %d — was a new model added without listing it here?", got, want)
	}
}

func TestNoBoolDefaultsToTrue(t *testing.T) {
	for _, m := range All() {
		typ := reflect.TypeOf(m).Elem()

		for i := range typ.NumField() {
			field := typ.Field(i)
			if field.Type.Kind() != reflect.Bool {
				continue
			}

			if strings.Contains(field.Tag.Get("gorm"), "default:true") {
				t.Errorf("%s.%s has default:true, so false cannot be stored", typ.Name(), field.Name)
			}
		}
	}
}
