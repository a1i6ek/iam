package steps

type stepRequest struct {
	Request string `json:"request" validate:"required,max=64"`
	Yes     bool   `json:"yes"`
}

type deviceRequest struct {
	UserCode string `json:"user_code" validate:"required,max=16"`
	Yes      bool   `json:"yes"`
	// AcceptTerms accepts the organization's terms with the device, when
	// its application's flow asks for them.
	AcceptTerms bool `json:"accept_terms"`
}
