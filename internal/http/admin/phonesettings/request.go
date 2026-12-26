package phonesettings

const (
	targetType = "phone"
	targetID   = "settings"
)

type settingsRequest struct {
	TelegramEnabled       *bool   `json:"telegram_enabled"`
	TelegramToken         *string `json:"telegram_token"`
	WhatsAppEnabled       *bool   `json:"whatsapp_enabled"`
	WhatsAppPhoneNumberID *string `json:"whatsapp_phone_number_id"`
	WhatsAppToken         *string `json:"whatsapp_token"`
	WhatsAppTemplate      *string `json:"whatsapp_template"`
	WhatsAppLanguage      *string `json:"whatsapp_language"`
	// WhatsAppAppSecret is the Meta app's secret, kept like the tokens.
	WhatsAppAppSecret *string `json:"whatsapp_app_secret"`
	// WhatsAppTemplateLanguages replaces the map whole; a page language with
	// "" is left out, so it gets the template language.
	WhatsAppTemplateLanguages *map[string]string `json:"whatsapp_template_languages"`
	Countries                 *[]string          `json:"countries" validate:"omitempty,max=250"`
	DefaultCountry            *string            `json:"default_country"`
	// TestNumbers replaces the list whole: numbers that sign in with the
	// fixed code and are sent nothing.
	TestNumbers *[]string `json:"test_numbers" validate:"omitempty,max=100"`
}

type testRequest struct {
	Phone   string `json:"phone"`
	Channel string `json:"channel"`
	// Language is the sign-in page's language to try: WhatsApp sends in the
	// template language set for it.
	Language string `json:"language"`

	settingsRequest
}
