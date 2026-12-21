package integration

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// Asking to delete an account takes its password, and sets it to be deleted
// in a week, mailing its owner; until then it works, and keeping it cancels
// the deletion.
func TestLiveAnAccountAskedToBeDeletedWaitsAWeek(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	f.withSteps("identifier", "password")

	b := f.s.browser()
	if status := b.account(http.MethodPost, "/login", map[string]string{"email": adaEmail, "password": adaPassword}, nil); status != http.StatusOK {
		t.Fatalf("sign-in = %d", status)
	}
	token := b.myToken()
	if token == "" {
		t.Fatal("the account app could not sign in")
	}
	me := f.s.my + "/api/v1/my/me"

	for _, password := range []string{"", "not-the-password"} {
		if status, body := f.bearer(http.MethodDelete, me, token, map[string]any{"current_password": password}); status != http.StatusUnauthorized && status != http.StatusBadRequest && status != http.StatusForbidden || body["code"] != "wrong_password" {
			t.Errorf("deleting with %q = %d %v, want wrong_password", password, status, body)
		}
	}
	if _, body := f.bearer(http.MethodGet, me, token, nil); body["user"].(map[string]any)["delete_after"] != nil {
		t.Fatalf("a refused request set the account to be deleted: %v", body)
	}

	status, body := f.bearer(http.MethodDelete, me, token, map[string]any{"current_password": adaPassword})
	if status != http.StatusOK {
		t.Fatalf("deleting = %d %v, want 200", status, body)
	}
	when, _ := body["user"].(map[string]any)["delete_after"].(string)
	at, err := time.Parse(time.RFC3339Nano, when)
	if err != nil || at.Before(time.Now().Add(6*24*time.Hour)) || at.After(time.Now().Add(8*24*time.Hour)) {
		t.Errorf("delete_after = %q, want a week from now", when)
	}
	f.s.mail.wait(t, adaEmail)

	// Still the person's: the account works through its week.
	if status, _ := f.bearer(http.MethodGet, me, token, nil); status != http.StatusOK {
		t.Errorf("the account in its week = %d, want 200", status)
	}

	status, body = f.bearer(http.MethodDelete, me+"/deletion", token, nil)
	if status != http.StatusOK || body["user"].(map[string]any)["delete_after"] != nil {
		t.Errorf("keeping the account = %d %v, want it kept", status, body)
	}
}

// deleteDueAccounts ends the week of every account waiting to be deleted and
// runs the sweep's deletion.
func (s *liveServer) deleteDueAccounts() {
	s.t.Helper()

	if err := s.db.Exec("UPDATE users SET delete_after = now() - interval '1 second' WHERE delete_after IS NOT NULL").Error; err != nil {
		s.t.Fatal(err)
	}
	if _, err := s.store.DeleteDueUsers(context.Background(), time.Now()); err != nil {
		s.t.Fatal(err)
	}
}

// An administrator's deletion blocks the account at once and deletes it a
// week later. Marking again keeps the date; restoring cancels the deletion
// and leaves the block for an administrator to lift; one restored is never
// swept.
func TestLiveAnAdministratorMarksAUserDeleted(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	verifier, challenge := pkce(t)
	tokens := f.exchange(f.signIn(f.s.browser(), challenge).Query().Get("code"), verifier)
	refresh := tokens.str("refresh_token")
	if tokens.status != http.StatusOK || refresh == "" {
		t.Fatalf("exchange = %d %v", tokens.status, tokens.body)
	}

	type deletion struct {
		DeleteAfter *time.Time `json:"delete_after"`
		IsBlocked   bool       `json:"is_blocked"`
	}
	path := "/users/" + f.userID + "/deletion"

	var marked deletion
	f.super.must(http.StatusOK, http.MethodPut, path, nil, &marked)
	if !marked.IsBlocked || marked.DeleteAfter == nil || marked.DeleteAfter.Before(time.Now().Add(6*24*time.Hour)) {
		t.Fatalf("marked = %+v, want blocked and deleted in a week", marked)
	}
	var again deletion
	f.super.must(http.StatusOK, http.MethodPut, path, nil, &again)
	if again.DeleteAfter == nil || !again.DeleteAfter.Equal(*marked.DeleteAfter) {
		t.Errorf("marking again moved the date to %v, want %v", again.DeleteAfter, marked.DeleteAfter)
	}

	// Blocked: what they had has ended, and they cannot sign in.
	if after := f.refresh(refresh); after.str("error") != "invalid_grant" {
		t.Errorf("refresh after marking = %d %v, want invalid_grant", after.status, after.body)
	}

	var restored deletion
	f.super.must(http.StatusOK, http.MethodDelete, path, nil, &restored)
	if restored.DeleteAfter != nil || !restored.IsBlocked {
		t.Errorf("restored = %+v, want no date and still blocked", restored)
	}

	f.s.deleteDueAccounts()
	var user struct {
		User struct {
			DeleteAfter *time.Time `json:"delete_after"`
			IsBlocked   bool       `json:"is_blocked"`
		} `json:"user"`
	}
	f.super.must(http.StatusOK, http.MethodGet, "/users/"+f.userID, nil, &user)
	if user.User.DeleteAfter != nil || !user.User.IsBlocked {
		t.Errorf("after a restore and a sweep = %+v, want kept and blocked", user.User)
	}

	// Marked and left: the sweep deletes it once its week is over.
	f.super.must(http.StatusOK, http.MethodPut, path, nil, nil)
	f.s.deleteDueAccounts()
	f.super.must(http.StatusNotFound, http.MethodGet, "/users/"+f.userID, nil, nil)

	// No such user: nothing to mark.
	f.super.must(http.StatusNotFound, http.MethodPut, "/users/"+f.userID+"/deletion", nil, nil)
}
