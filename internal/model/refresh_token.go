package model

import (
	"crypto/subtle"
	"slices"
	"time"

	"github.com/google/uuid"
)

// RefreshToken is one sign-in's refresh family: a row for as long as it
// lasts, whose id is the family's, holding the hash of the one token that is
// live. A use replaces that hash in place, so a family never grows. A
// replaced token presented again ends the family (RFC 9700 4.14.2), unless
// within RefreshReuseGrace.
//
// The token itself names the row and is signed (oauth/refresh_token.go), so one
// that was replaced is told from one that was made up without keeping it.
type RefreshToken struct {
	Base

	// TokenHash is the live token's. No index has it, nor anything else a
	// use changes, or Postgres would write every index again at each use.
	TokenHash     string       `gorm:"size:64;not null"`
	ApplicationID uuid.UUID    `gorm:"type:uuid;not null;index"`
	Application   *Application `gorm:"constraint:OnDelete:CASCADE"`
	UserID        uuid.UUID    `gorm:"type:uuid;not null;index"`
	User          *User        `gorm:"constraint:OnDelete:CASCADE"`
	// The code and session a family names may be swept before it is: it
	// outlives them, and forgets them.
	CodeID *uuid.UUID         `gorm:"type:uuid;index"`
	Code   *AuthorizationCode `gorm:"constraint:OnDelete:SET NULL"`
	// SessionID is the browser session the family began in, so an ID token
	// issued on a refresh names the same sid as the first.
	SessionID *uuid.UUID   `gorm:"type:uuid;index"`
	Session   *UserSession `gorm:"constraint:OnDelete:SET NULL"`

	Scope           string     `gorm:"type:text;not null"`
	Resource        string     `gorm:"size:255;not null;default:''"`
	AuthenticatedAt time.Time  `gorm:"not null"`
	Methods         StringList `gorm:"type:jsonb;serializer:json"`

	// ExpiresAt is when the live token ends unused: its issue time and the
	// application's idle lifetime, so each use moves the family on.
	ExpiresAt time.Time `gorm:"not null"`
	// SweepAfter is ExpiresAt rounded up (Ends): the sweep's index, which most
	// uses therefore leave alone.
	SweepAfter time.Time `gorm:"not null;index"`
	RevokedAt  *time.Time

	// SSOConnectionID is the connection the sign-in came through, nil for any
	// other way in: it holds the family to the applications the connection
	// reaches, and ends it with the connection.
	SSOConnectionID *uuid.UUID     `gorm:"type:uuid;index:idx_refresh_tokens_sso_connection_id,where:sso_connection_id IS NOT NULL"`
	SSOConnection   *SSOConnection `gorm:"constraint:OnDelete:SET NULL"`
	// EndsAt is the latest the family may last, as its session's: the row
	// keeps its own, since the session may be swept before it.
	EndsAt *time.Time

	// Replaced are the tokens replaced within RefreshReuseGrace, oldest first.
	Replaced []ReplacedToken `gorm:"type:jsonb;serializer:json"`
}

func (RefreshToken) TableName() string {
	return "refresh_tokens"
}

// ReplacedToken is a token a use replaced, for a retry of that use. Next is
// the token that replaced it, sealed to the replaced one (jose.SealTo): only
// who presents that can have it opened, so the row alone gives neither away.
type ReplacedToken struct {
	Hash string    `json:"hash"`
	At   time.Time `json:"at"`
	Next []byte    `json:"next"`
}

// RefreshReuseGrace is how long a replaced refresh token is still answered,
// with the very token that replaced it, so a lost answer or two tabs do not
// look like theft. Past it, reuse revokes the family.
const RefreshReuseGrace = 30 * time.Second

// MaxReplacedTokens is how many replaced tokens a family remembers for a
// retry: more uses than this within the grace is no lost answer.
const MaxReplacedTokens = 8

// refreshSweepStep is what SweepAfter is rounded to: a family in daily use
// moves in the sweep's index once a week.
const refreshSweepStep = 7 * 24 * time.Hour

// Ends sets when the family ends unless its live token is used first, never
// later than EndsAt.
func (t *RefreshToken) Ends(at time.Time) {
	at = earlier(at, t.EndsAt)
	t.ExpiresAt = at
	t.SweepAfter = at.Truncate(refreshSweepStep).Add(refreshSweepStep)
}

// Live says the token with this hash is the family's live one, whether or not
// it has expired.
func (t RefreshToken) Live(hash string) bool {
	return t.RevokedAt == nil && sameHash(t.TokenHash, hash)
}

// ReplacedBy is the token with this hash, if a use replaced it within
// RefreshReuseGrace.
func (t RefreshToken) ReplacedBy(hash string, now time.Time) (ReplacedToken, bool) {
	at := slices.IndexFunc(t.Replaced, func(r ReplacedToken) bool {
		return sameHash(r.Hash, hash) && now.Sub(r.At) < RefreshReuseGrace
	})
	if at < 0 {
		return ReplacedToken{}, false
	}
	return t.Replaced[at], true
}

// Remember is Replaced with one more, without those past their grace.
func (t RefreshToken) Remember(replaced ReplacedToken) []ReplacedToken {
	kept := []ReplacedToken{}
	for _, r := range t.Replaced {
		if replaced.At.Sub(r.At) < RefreshReuseGrace {
			kept = append(kept, r)
		}
	}
	kept = append(kept, replaced)
	return kept[max(0, len(kept)-MaxReplacedTokens):]
}

func sameHash(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func (t RefreshToken) Usable(now time.Time) bool {
	return t.RevokedAt == nil && now.Before(t.ExpiresAt)
}
