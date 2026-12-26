package signin

import (
	"context"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/model"
)

func (s *Service) LinkSSOIdentity(ctx context.Context, user *model.User, connection string, identity *model.SSOIdentity, stepped bool, client authreq.Client) error {
	if err := s.store.CreateSSOIdentity(ctx, identity); err != nil {
		return err
	}

	s.authreq.Record(ctx, user, user.Identifier(), "user.identity_connected", client, map[string]any{
		"provider": connection, "second_factor": stepped,
	})

	return nil
}
