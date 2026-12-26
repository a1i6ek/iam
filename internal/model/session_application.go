package model

import (
	"github.com/google/uuid"
)

type SessionApplication struct {
	Base

	SessionID     uuid.UUID    `gorm:"type:uuid;not null;uniqueIndex:idx_session_applications_pair"`
	Session       *UserSession `gorm:"constraint:OnDelete:CASCADE"`
	ApplicationID uuid.UUID    `gorm:"type:uuid;not null;uniqueIndex:idx_session_applications_pair;index"`
	Application   *Application `gorm:"constraint:OnDelete:CASCADE"`
}

func (SessionApplication) TableName() string {
	return "session_applications"
}
