package mailsettings

const (
	targetType = "mail"
	targetID   = "settings"

	contentTargetType = "mail_content"
)

type settingsRequest struct {
	IsEnabled   *bool   `json:"is_enabled"`
	Host        *string `json:"host"`
	Port        *int    `json:"port"`
	Encryption  *string `json:"encryption"`
	Username    *string `json:"username"`
	Password    *string `json:"password"`
	FromAddress *string `json:"from_address"`
	FromName    *string `json:"from_name"`
	// TestAddresses replaces the list whole: addresses that sign in with
	// the fixed code and are sent nothing.
	TestAddresses *[]string `json:"test_addresses" validate:"omitempty,max=100"`
}

type testRequest struct {
	To string `json:"to"`

	settingsRequest
}

type contentRequest struct {
	Messages map[string]string `json:"messages"`
}
