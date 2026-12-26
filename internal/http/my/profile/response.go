package profile

import (
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/model"
)

type userResponse struct {
	ID            uuid.UUID  `json:"id"`
	Email         string     `json:"email"`
	Username      string     `json:"username"`
	EmailVerified bool       `json:"email_verified"`
	Phone         string     `json:"phone"`
	PhoneVerified bool       `json:"phone_verified"`
	FirstName     string     `json:"first_name"`
	LastName      string     `json:"last_name"`
	CreatedAt     time.Time  `json:"created_at"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	// Avatar is the picture's version, "" for none: the picture itself is
	// at /avatar?v=<version>.
	Avatar string `json:"avatar"`
	// DeleteAfter is when the account is deleted, as its person asked; nil
	// for one that is kept.
	DeleteAfter *time.Time `json:"delete_after"`
	HasPassword bool       `json:"has_password"`
}

func newUserResponse(user *model.User, avatar string) userResponse {
	return userResponse{
		ID:            user.ID,
		Email:         user.Email,
		Username:      user.Username,
		EmailVerified: user.IsEmailVerified,
		Phone:         user.Phone,
		PhoneVerified: user.IsPhoneVerified,
		FirstName:     user.FirstName,
		LastName:      user.LastName,
		DeleteAfter:   user.DeleteAfter,
		HasPassword:   user.PasswordHash != "",
		CreatedAt:     user.CreatedAt,
		LastLoginAt:   user.LastLoginAt,
		Avatar:        avatar,
	}
}
