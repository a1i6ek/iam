package model

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

type User struct {
	Base

	// Email and Phone are the ways the account signs in. Each is unique among
	// the accounts that have one. An account made by a social provider that
	// proved neither has none, and signs in through that provider alone
	// (SignsInOnlyThroughProviders).
	Email           string `gorm:"uniqueIndex:idx_users_email,where:email <> '';size:255;not null;default:'';check:chk_users_email_lower,email = lower(email)" json:"email"`
	IsEmailVerified bool   `gorm:"not null;default:false" json:"is_email_verified"`
	// Phone is in E.164 form (NormalizePhone), "" for none. A code sent to
	// it by Telegram or WhatsApp signs the account in.
	Phone           string `gorm:"uniqueIndex:idx_users_phone,where:phone <> '';size:20;not null;default:'';check:chk_users_phone_e164,phone = '' OR phone ~ '^\\+[1-9][0-9]{6,14}$'" json:"phone"`
	IsPhoneVerified bool   `gorm:"not null;default:false" json:"is_phone_verified"`
	// Username is a unique handle, shown and never signed in with. Every
	// account has one: store.CreateUser makes it from the address
	// (UsernameBase) where none is given.
	Username  string `gorm:"uniqueIndex:idx_users_username,where:username <> '';size:32;not null;default:'';check:chk_users_username,username ~ '^[a-z0-9][a-z0-9_.]{2,31}$'" json:"username"`
	FirstName string `gorm:"size:100;not null;default:''" json:"first_name"`
	LastName  string `gorm:"size:100;not null;default:''" json:"last_name"`
	IsActive  bool   `gorm:"not null" json:"is_active"`
	// IsBlocked freezes the account: an administrator blocked the user, who
	// cannot sign in, act or change anything until they are unblocked. Only
	// store.SetUserBlocked writes it.
	IsBlocked bool `gorm:"not null;default:false" json:"is_blocked"`

	PasswordHash string `gorm:"size:255;not null;default:''" json:"-"`
	// IsPasswordTemporary marks a password an administrator chose for the
	// user, which the user is expected to replace the next time they sign in.
	IsPasswordTemporary bool `gorm:"not null;default:false" json:"is_password_temporary"`
	// HasPassword tells the panel whether a password is set, without telling
	// it anything about the password.
	HasPassword bool `gorm:"-" json:"has_password"`

	// TwoStepEnabled tells the panel the user turned on two-step
	// verification, so an administrator can reset it for someone who lost
	// every factor.
	TwoStepEnabled bool `gorm:"-" json:"two_step_enabled"`

	// SocialAccounts are the providers this user signs in with, loaded from
	// social_identities.
	SocialAccounts []SocialAccount `gorm:"-" json:"social_accounts"`

	// DeleteAfter is when an account its person asked to delete is deleted,
	// nil for one that is kept: a week (AccountDeletionWait) in which it
	// still works and can be kept. Written only by store.ScheduleUserDeletion
	// and store.KeepUser; SaveUser omits it.
	DeleteAfter *time.Time `gorm:"index:idx_users_delete_after,where:delete_after IS NOT NULL" json:"delete_after"`

	LastLoginAt *time.Time `json:"last_login_at"`

	// AgreementsAcceptedAt is when the user last accepted the organization's
	// terms and privacy policy, on the Agreements step.
	AgreementsAcceptedAt *time.Time `json:"agreements_accepted_at"`

	Data map[string]any `gorm:"type:jsonb;serializer:json" json:"data"`

	// Roles are the roles given to this user directly. What they add up to,
	// inheritance included, is RoleGraph.Effective.
	Roles []UserRole `gorm:"many2many:user_role_members;constraint:OnDelete:CASCADE" json:"roles"`
}

func (User) TableName() string {
	return "users"
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (u *User) BeforeSave(*gorm.DB) error {
	u.Email = NormalizeEmail(u.Email)
	return nil
}

func (u User) Identifier() string {
	switch {
	case u.Email != "":
		return u.Email
	case u.Phone != "":
		return u.Phone
	case u.Username != "":
		return "@" + u.Username
	default:
		return u.ID.String()
	}
}

func (u User) SignsInOnlyThroughProviders() bool {
	return u.Email == "" && u.Phone == ""
}

func (u User) ContactProved() bool {
	switch {
	case u.Email != "":
		return u.IsEmailVerified
	case u.Phone != "":
		return u.IsPhoneVerified
	default:
		return true
	}
}

func (u *User) AfterFind(*gorm.DB) error {
	u.HasPassword = u.PasswordHash != ""
	return nil
}

func (u *User) SetPassword(password string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}

	u.PasswordHash = hash
	u.HasPassword = true

	return nil
}

func (u User) CanSignIn() bool {
	return u.Refusal() == ""
}

func (u User) Refusal() string {
	switch {
	case u.IsBlocked:
		return "blocked"
	case !u.IsActive:
		return "inactive"
	default:
		return ""
	}
}

func (u User) FullName() string {
	switch {
	case u.FirstName != "" && u.LastName != "":
		return u.FirstName + " " + u.LastName
	case u.FirstName != "":
		return u.FirstName
	case u.LastName != "":
		return u.LastName
	default:
		return u.Identifier()
	}
}

const AccountDeletionWait = 7 * 24 * time.Hour
