package store

import (
	"context"
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/database/databasetest"
	"github.com/a1i6ek/iam/internal/model"
)

func TestLiveSavingAUserLeavesTheirBlockAlone(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	ctx := context.Background()

	tests := []struct {
		name    string
		blocked bool
	}{
		{"a copy read before the block", true},
		{"a copy read before the unblock", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := New(db)
			user := model.User{Email: tt.name + "@example.com", IsActive: true, Data: map[string]any{}}
			if err := st.CreateUser(ctx, &user); err != nil {
				t.Fatal(err)
			}
			if !tt.blocked {
				if _, err := st.SetUserBlocked(ctx, user.ID, true, time.Now()); err != nil {
					t.Fatal(err)
				}
			}

			stale, err := st.User(ctx, user.ID)
			if err != nil {
				t.Fatal(err)
			}
			change, err := st.SetUserBlocked(ctx, user.ID, tt.blocked, time.Now())
			if err != nil || !change.Changed {
				t.Fatalf("SetUserBlocked = %+v, %v", change, err)
			}

			read := *stale
			stale.FirstName = "Saved"
			if _, _, err := st.UpdateUser(ctx, &read, stale, false, time.Now()); err != nil {
				t.Fatal(err)
			}

			after, err := st.User(ctx, user.ID)
			if err != nil {
				t.Fatal(err)
			}
			if after.IsBlocked != tt.blocked || after.FirstName != "Saved" {
				t.Errorf("after the save: blocked = %v, first name = %q; want %v, %q", after.IsBlocked, after.FirstName, tt.blocked, "Saved")
			}
		})
	}
}
