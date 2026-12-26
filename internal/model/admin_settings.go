package model

import "time"

type AdminSettings struct {
	Base

	RequireMFA bool `gorm:"not null" json:"require_mfa"`

	// IdleTimeoutMinutes ends an administrator's session that has not been
	// used for that long, well inside its absolute SessionLifetime.
	IdleTimeoutMinutes int `gorm:"not null;default:30" json:"idle_timeout_minutes"`
}

const (
	DefaultAdminIdleTimeout = 30
	MinAdminIdleTimeout     = 5
	MaxAdminIdleTimeout     = 12 * 60
)

func (AdminSettings) TableName() string {
	return "admin_settings"
}

func DefaultAdminSettings() AdminSettings {
	return AdminSettings{RequireMFA: true, IdleTimeoutMinutes: DefaultAdminIdleTimeout}
}

func (s AdminSettings) IdleTimeout() time.Duration {
	if s.IdleTimeoutMinutes <= 0 {
		return DefaultAdminIdleTimeout * time.Minute
	}
	return time.Duration(s.IdleTimeoutMinutes) * time.Minute
}
