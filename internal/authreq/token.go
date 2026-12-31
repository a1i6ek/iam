package authreq

import (
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/model"
)

type Grant struct {
	App      *model.Application
	User     *model.User
	Scopes   []string
	Audience string
	Nonce    string
	AuthTime time.Time
	Methods  []string
	Session  *uuid.UUID
	// SSOConnection is the single sign-on connection the person came in
	// through, nil for any other way, and EndsAt the latest the sign-in may
	// last because of it.
	SSOConnection *uuid.UUID
	EndsAt        *time.Time

	CodeID   *uuid.UUID
	Replaces *model.RefreshToken
	// Presented is the refresh token itself that was presented for them, and
	// From who presented it.
	Presented string
	From      Client
	// again is the refresh token a retry within the grace is given back:
	// the one that already replaced `replaces`.
	Again   string
	Refusal string

	// family is the refresh family the tokens belong to: the replaced
	// token's, or a new one when this grant starts one; nil for none.
	Family *uuid.UUID
}
