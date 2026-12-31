package model

import (
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/brand"
)

type SSODomainVerification struct {
	Base

	ConnectionID uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:idx_sso_domain_verifications_domain,priority:1"`
	Connection   *SSOConnection `gorm:"constraint:OnDelete:CASCADE"`
	Domain       string         `gorm:"size:253;not null;uniqueIndex:idx_sso_domain_verifications_domain,priority:2;uniqueIndex:idx_sso_domain_verifications_owner"`

	// Token is the value the TXT record has to carry. It is a challenge
	// published in DNS, not a secret.
	Token string `gorm:"size:64;not null"`

	// Method is how the domain was proved: SSODomainProvedByDNS, "" while it
	// has not been.
	Method     string `gorm:"size:16;not null;default:'';check:chk_sso_domain_verifications_method,method IN ('','dns')"`
	VerifiedAt *time.Time
	CheckedAt  *time.Time
	// MissingSince is when a daily check first found the record of a proved
	// domain gone, nil while it is there. The domain stays proved: removing a
	// DNS record by mistake must not lock a company out, so an administrator
	// is told and decides.
	MissingSince *time.Time
}

// SSODomainRecheck is how often a proved domain's record is looked up again.
const SSODomainRecheck = 24 * time.Hour

func (SSODomainVerification) TableName() string {
	return "sso_domain_verifications"
}

const SSODomainProvedByDNS = "dns"

func (v SSODomainVerification) RecordName() string {
	return "_" + brand.Slug + "-challenge." + v.Domain
}

func (v SSODomainVerification) RecordValue() string {
	return brand.Slug + "-domain-verification=" + v.Token
}

func (v SSODomainVerification) Proved() bool {
	return v.VerifiedAt != nil
}
