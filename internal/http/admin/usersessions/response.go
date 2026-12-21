package usersessions

import (
	"strings"
	"time"

	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/signin"
	"github.com/a1i6ek/iam/internal/store"
)

type sessionUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	// Identifier names the account as the rest of the panel does: its
	// address, else its number, else its @username, so one with no address
	// is never blank.
	Identifier string `json:"identifier"`
	Name       string `json:"name"`
}

// sessionResponse is one session as the panel lists it.
type sessionResponse struct {
	ID        string      `json:"id"`
	User      sessionUser `json:"user"`
	IP        string      `json:"ip"`
	UserAgent string      `json:"user_agent"`
	// Provider is the social provider it signed in through; nil for any
	// other way in.
	Provider   *signin.SessionProvider `json:"provider"`
	SignedInAt time.Time               `json:"signed_in_at"`
	ExpiresAt  time.Time               `json:"expires_at"`
}

// listResponse is a page of sessions and a cursor, never a total.
type listResponse struct {
	Sessions []sessionResponse `json:"sessions"`
	Next     string            `json:"next,omitempty"`
}

func newSessionResponse(session store.ActiveSession, providers map[string]*signin.SessionProvider) sessionResponse {
	return sessionResponse{
		Provider: providers[model.SocialProviderOf(session.Methods)],
		ID:       session.ID.String(),
		User: sessionUser{
			ID:    session.UserID.String(),
			Email: session.Email,
			Identifier: model.User{
				Base:     model.Base{ID: session.UserID},
				Email:    session.Email,
				Phone:    session.Phone,
				Username: session.Username,
			}.Identifier(),
			Name: strings.TrimSpace(session.FirstName + " " + session.LastName),
		},
		IP:         session.IP,
		UserAgent:  session.UserAgent,
		SignedInAt: session.AuthenticatedAt,
		ExpiresAt:  session.ExpiresAt,
	}
}
