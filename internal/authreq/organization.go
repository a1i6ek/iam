package authreq

import (
	"context"

	"github.com/a1i6ek/iam/internal/model"
)

type PublicOrganization struct {
	SupportEmail string `json:"support_email"`
	SupportPhone string `json:"support_phone"`
	TermsURL     string `json:"terms_url"`
	PrivacyURL   string `json:"privacy_url"`
	Timezone     string `json:"timezone"`
}

func publicOrganization(organization *model.Organization) PublicOrganization {
	return PublicOrganization{
		SupportEmail: organization.SupportEmail,
		SupportPhone: organization.SupportPhone,
		TermsURL:     organization.TermsURL,
		PrivacyURL:   organization.PrivacyURL,
		Timezone:     organization.Timezone,
	}
}

func (s *Service) OrganizationLogo(ctx context.Context) (*model.OrganizationLogo, error) {
	return s.store.OrganizationLogo(ctx)
}

func (s *Service) Organization(ctx context.Context) (PublicOrganization, error) {
	organization, err := s.store.Organization(ctx)
	if err != nil {
		return PublicOrganization{}, err
	}

	return publicOrganization(organization), nil
}
