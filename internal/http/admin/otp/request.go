package otp

const (
	targetType = "otp"
	targetID   = "settings"
)

type settingsRequest struct {
	CodeLength      *int `json:"code_length"`
	LifetimeMinutes *int `json:"lifetime_minutes"`
	MaxAttempts     *int `json:"max_attempts"`
	ResendSeconds   *int `json:"resend_seconds"`
}
