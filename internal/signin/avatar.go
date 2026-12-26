package signin

import (
	"context"
	"errors"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

func (s *Service) Avatar(ctx context.Context, session *Session) (*model.UserAvatar, error) {
	avatar, err := s.store.UserAvatar(ctx, session.User.ID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	return avatar, err
}

func (s *Service) AvatarVersion(ctx context.Context, session *Session) (string, error) {
	return s.store.UserAvatarVersion(ctx, session.User.ID)
}

func (s *Service) SetAvatar(ctx context.Context, session *Session, avatar model.UserAvatar, client authreq.Client) error {
	user := session.User
	avatar.UserID = user.ID

	if err := s.store.SetUserAvatar(ctx, &avatar); err != nil {
		return err
	}

	s.authreq.Record(ctx, user, user.Identifier(), "user.profile_updated", client, map[string]any{"fields": []string{"avatar"}})
	return nil
}

func (s *Service) RemoveAvatar(ctx context.Context, session *Session, client authreq.Client) error {
	user := session.User

	removed, err := s.store.RemoveUserAvatar(ctx, user.ID)
	if err != nil {
		return err
	}

	if removed {
		s.authreq.Record(ctx, user, user.Identifier(), "user.profile_updated", client, map[string]any{"fields": []string{"avatar"}})
	}
	return nil
}
