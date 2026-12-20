package model

import (
	"time"

	"github.com/google/uuid"
)

type UserSession struct {
	Base

	TokenHash       string    `gorm:"size:64;uniqueIndex;not null"`
	UserID          uuid.UUID `gorm:"type:uuid;not null;index"`
	User            *User     `gorm:"constraint:OnDelete:CASCADE"`
	AuthenticatedAt time.Time `gorm:"not null"`
	// Methods are how the sign-in proved who it was (AMRPassword, …), for the
	// amr claim of every token issued in the session.
	Methods   StringList `gorm:"type:jsonb;serializer:json"`
	ExpiresAt time.Time  `gorm:"not null;index"`
	// RememberMe is whether the cookie was kept past the browser's closing
	// (the flow's AllowRememberMe when it began), so a step-up writes its
	// new cookie the same way.
	RememberMe bool `gorm:"not null"`
	// RenewFor is how long the session lasts unused when it renews (the
	// flow's lifetime, in seconds, when the flow renews sessions; ADR 0036):
	// each use moves ExpiresAt to that long from then. Zero: it ends at
	// ExpiresAt however much it is used.
	RenewFor int `gorm:"not null;default:0"`
	// LastUsedAt is when it was last renewed; nil until it is, when its
	// sign-in (CreatedAt) is its last use. A step-up renews AuthenticatedAt,
	// never this: proving a second factor does not stretch a session.
	LastUsedAt *time.Time
	RevokedAt  *time.Time
	IP         string `gorm:"size:45;not null;default:''"`
	UserAgent  string `gorm:"size:255;not null;default:''"`
}

func (UserSession) TableName() string {
	return "user_sessions"
}

func (s UserSession) Active(now time.Time) bool {
	return s.RevokedAt == nil && now.Before(s.ExpiresAt)
}

// SessionRenewInterval is how often a session in use is renewed: often enough
// that its end is never more than this short of the whole RenewFor, rarely
// enough that a busy session is not written on every request.
const SessionRenewInterval = time.Hour

// LastUsed is when the session was last used: its last renewal, or its
// sign-in.
func (s UserSession) LastUsed() time.Time {
	if s.LastUsedAt != nil {
		return *s.LastUsedAt
	}
	return s.CreatedAt
}

// DueForRenewal says a live session that renews was last renewed at least
// SessionRenewInterval ago.
func (s UserSession) DueForRenewal(now time.Time) bool {
	return s.RenewFor > 0 && s.Active(now) && now.Sub(s.LastUsed()) >= SessionRenewInterval
}
