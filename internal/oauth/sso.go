package oauth

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

const ssoOutOfReach = "the organisation's single sign-on does not reach this application"

// reachedThrough says whether a sign-in through a connection may go to app,
// read from the connection as it is now: narrowing it holds at the next code
// or refresh. A sign-in through none (nil) goes anywhere.
func (s *Service) reachedThrough(ctx context.Context, connection *uuid.UUID, app *model.Application) (bool, error) {
	if connection == nil {
		return true, nil
	}

	reach, err := s.store.SSOReach(ctx, *connection)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return reach.Reaches(app), nil
}
