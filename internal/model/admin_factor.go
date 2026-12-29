package model

import (
	"time"

	"github.com/google/uuid"
)

type AdminFactor struct {
	Base

	AdminID uuid.UUID `gorm:"type:uuid;index;not null" json:"admin_id"`
	Admin   Admin     `gorm:"foreignKey:AdminID" json:"-"`

	Method MFAMethod `gorm:"type:varchar(32);not null;check:chk_admin_factors_method,method IN ('totp','webauthn')" json:"method"`
	Label  string    `gorm:"size:100;not null;default:''" json:"label,omitempty"`

	// Secret is sealed: the TOTP seed, or a passkey's credential. While a
	// passkey is being added it holds the ceremony instead, until the
	// browser answers.
	Secret       string `gorm:"type:text;not null" json:"-"`
	CredentialID string `gorm:"size:1364;not null;default:'';uniqueIndex:idx_admin_factors_credential_id,where:credential_id <> ''" json:"-"`

	RecoveryCodes []string `gorm:"type:jsonb;serializer:json" json:"-"`

	ConfirmedAt *time.Time `json:"confirmed_at,omitempty"`
	// LastUsedAt is the start of the last accepted TOTP step (UsedStep), so
	// that step is never accepted twice. Recovery codes leave it alone.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

func (AdminFactor) TableName() string {
	return "admin_factors"
}

func (m AdminFactor) IsConfirmed() bool {
	return m.ConfirmedAt != nil
}

func (a Admin) HasMFA() bool {
	for _, factor := range a.Factors {
		if factor.IsConfirmed() {
			return true
		}
	}
	return false
}

func (m AdminFactor) UsedStep(period time.Duration) int64 {
	if m.LastUsedAt == nil {
		return 0
	}
	return m.LastUsedAt.Unix() / int64(period/time.Second)
}
