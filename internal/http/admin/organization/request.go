package organization

const targetType = "organization"

type organizationRequest struct {
	Name         *string `json:"name"`
	Slug         *string `json:"slug"`
	SupportEmail *string `json:"support_email"`
	SupportPhone *string `json:"support_phone"`
	TermsURL     *string `json:"terms_url"`
	PrivacyURL   *string `json:"privacy_url"`
	Timezone     *string `json:"timezone"`
}

type logoRequest struct {
	Data string `json:"data"`
}
