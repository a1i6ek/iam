package signin

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/model"
)

func TestProvePresenceWithoutAPassword(t *testing.T) {
	now := time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC)
	s := &Service{now: func() time.Time { return now }}

	tests := []struct {
		name    string
		session Session
		want    error
	}{
		{
			name:    "a browser that signed in just now",
			session: Session{Record: model.UserSession{Base: model.Base{ID: uuid.New()}, AuthenticatedAt: now.Add(-time.Minute)}},
		},
		{
			name:    "a browser that signed in an hour ago",
			session: Session{Record: model.UserSession{Base: model.Base{ID: uuid.New()}, AuthenticatedAt: now.Add(-time.Hour)}},
			want:    ErrSignInAgain,
		},
		{
			name: "an application's access token",
			want: authreq.ErrBrowserRequired,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			test.session.User = &model.User{}
			if err := s.provePresence(context.Background(), &test.session, "", authreq.Client{}); !errors.Is(err, test.want) {
				t.Errorf("provePresence = %v, want %v", err, test.want)
			}
		})
	}
}
