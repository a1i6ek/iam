package auth

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/model"
)

var ErrWrongPassword = errors.New("the current password is not right")

var ErrPasswordBreached = errors.New("the password is known from a breach")

func (s *Service) UseBreachCheck(breached func(ctx context.Context, password string) bool) {
	s.breached = breached
}

func (s *Service) PasswordBreached(ctx context.Context, password string) bool {
	return s.breached != nil && s.breached(ctx, password)
}

type Profile struct {
	FirstName string
	LastName  string
	Email     string
	AvatarURL string
}

func (s *Service) UpdateProfile(ctx context.Context, admin *model.Admin, profile Profile, currentPassword string, req Request) error {
	if err := s.withPassword(ctx, admin); err != nil {
		return err
	}

	if profile.Email != admin.Email {
		if err := s.checkPassword(ctx, admin, currentPassword, req); err != nil {
			return err
		}
	}

	admin.FirstName = profile.FirstName
	admin.LastName = profile.LastName
	admin.Email = profile.Email
	admin.Username = profile.Email
	admin.AvatarURL = profile.AvatarURL

	return s.store.SaveOwnAccount(ctx, admin)
}

func (s *Service) ChangePassword(ctx context.Context, admin *model.Admin, session uuid.UUID, current, next string, req Request) error {
	if err := s.withPassword(ctx, admin); err != nil {
		return err
	}

	if err := s.checkPassword(ctx, admin, current, req); err != nil {
		return err
	}
	if s.PasswordBreached(ctx, next) {
		return ErrPasswordBreached
	}

	if err := admin.SetPassword(next); err != nil {
		return err
	}

	return s.store.ChangeAdminPassword(ctx, admin, session, s.now())
}

func (s *Service) withPassword(ctx context.Context, admin *model.Admin) error {
	stored, err := s.store.AdminByID(ctx, admin.ID)
	if err != nil {
		return err
	}

	admin.PasswordHash = stored.PasswordHash

	return nil
}

func (s *Service) checkPassword(ctx context.Context, admin *model.Admin, password string, req Request) error {
	allowed, err := s.reserve(ctx, admin.Username, req)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrWrongPassword
	}

	if ok, _ := model.VerifyPassword(admin.PasswordHash, password); password == "" || !ok {
		return ErrWrongPassword
	}

	return s.succeeded(ctx, admin, req)
}
