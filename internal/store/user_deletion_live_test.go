package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/database/databasetest"
	"github.com/a1i6ek/iam/internal/model"
)

// An account its person asked to delete waits its week: asking again never
// puts the date off, keeping it cancels it, a save of a copy read before
// neither sets nor clears it, and the sweep deletes only the accounts whose
// week is over and that were not kept.
func TestLiveAnAccountIsDeletedOnlyOnceItsWeekIsOver(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	ctx := context.Background()
	st := New(db)
	now := time.Now().UTC().Truncate(time.Second)

	newUser := func(name string) *model.User {
		user := model.User{Email: name + "@deletion.example.com", IsActive: true, Data: map[string]any{}}
		if err := st.CreateUser(ctx, &user); err != nil {
			t.Fatal(err)
		}
		return &user
	}

	due, waiting, kept, never := newUser("due"), newUser("waiting"), newUser("kept"), newUser("never")

	// Asked for eight days ago, then again today: the first date holds.
	if err := st.ScheduleUserDeletion(ctx, due, now.Add(-24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	again := *due
	again.DeleteAfter = nil
	if err := st.ScheduleUserDeletion(ctx, &again, now.Add(model.AccountDeletionWait)); err != nil {
		t.Fatal(err)
	}
	if again.DeleteAfter == nil || !again.DeleteAfter.Equal(now.Add(-24*time.Hour)) {
		t.Errorf("asking again moved the date to %v", again.DeleteAfter)
	}

	if err := st.ScheduleUserDeletion(ctx, waiting, now.Add(model.AccountDeletionWait)); err != nil {
		t.Fatal(err)
	}

	stale, err := st.User(ctx, kept.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.ScheduleUserDeletion(ctx, kept, now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if was, err := st.KeepUser(ctx, kept); err != nil || !was {
		t.Fatalf("KeepUser = %v, %v; want a deletion cancelled", was, err)
	}
	if was, err := st.KeepUser(ctx, kept); err != nil || was {
		t.Errorf("KeepUser again = %v, %v; want nothing to cancel", was, err)
	}

	// A copy read before the request, saved after: it sets nothing.
	staleWaiting, err := st.User(ctx, waiting.ID)
	if err != nil {
		t.Fatal(err)
	}
	staleWaiting.DeleteAfter = nil
	stale.FirstName = "Saved"
	for _, copy := range []*model.User{stale, staleWaiting} {
		if err := st.SaveUser(ctx, copy); err != nil {
			t.Fatal(err)
		}
	}

	deleted, err := st.DeleteDueUsers(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 1 {
		t.Errorf("deleted %d accounts, want 1", deleted)
	}

	tests := []struct {
		name string
		user *model.User
		gone bool
	}{
		{"its week over", due, true},
		{"still in its week", waiting, false},
		{"kept", kept, false},
		{"never asked", never, false},
	}
	for _, tt := range tests {
		_, err := st.User(ctx, tt.user.ID)
		if gone := errors.Is(err, ErrNotFound); gone != tt.gone {
			t.Errorf("%s: gone = %v (%v), want %v", tt.name, gone, err, tt.gone)
		}
	}

	after, err := st.User(ctx, waiting.ID)
	if err != nil || after.DeleteAfter == nil {
		t.Errorf("a save of an earlier copy cleared the deletion: %v, %v", after, err)
	}
}
