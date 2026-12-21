package usersessions

import (
	"testing"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

// TestASessionAlwaysNamesItsUser proves a session of an account with no
// address still names it, by its number or its @username, never blank.
func TestASessionAlwaysNamesItsUser(t *testing.T) {
	t.Parallel()

	id := uuid.New()

	tests := []struct {
		name     string
		session  store.ActiveSession
		expected string
	}{
		{
			name:     "an address first",
			session:  store.ActiveSession{Email: "ada@example.com", Phone: "+996555123456", Username: "ada"},
			expected: "ada@example.com",
		},
		{
			name:     "a number, with no address",
			session:  store.ActiveSession{Phone: "+996555123456", Username: "ada"},
			expected: "+996555123456",
		},
		{
			name:     "a username, with neither",
			session:  store.ActiveSession{Username: "ada"},
			expected: "@ada",
		},
		{
			name:     "the id, with nothing else",
			session:  store.ActiveSession{UserSession: model.UserSession{UserID: id}},
			expected: id.String(),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if test.session.UserID == uuid.Nil {
				test.session.UserID = id
			}
			got := newSessionResponse(test.session, nil).User.Identifier
			if got != test.expected {
				t.Fatalf("identifier = %q, want %q", got, test.expected)
			}
		})
	}
}
