package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/model"
)

func (s *Store) CreateRefreshToken(ctx context.Context, token *model.RefreshToken) error {
	return translate(s.db.WithContext(ctx).Omit(clause.Associations).Create(token).Error)
}

func (s *Store) RefreshToken(ctx context.Context, id uuid.UUID) (*model.RefreshToken, error) {
	var token model.RefreshToken
	if err := s.db.WithContext(ctx).First(&token, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}

	return &token, nil
}

// RotateRefreshToken puts `next`, the family with its next token, in place of
// `old`, the family as it was read: one UPDATE, held to the token read being
// live still. ErrAlreadyUsed when it is not.
func (s *Store) RotateRefreshToken(ctx context.Context, old, next *model.RefreshToken) error {
	result := s.db.WithContext(ctx).Model(&model.RefreshToken{}).
		Where("id = ? AND token_hash = ? AND revoked_at IS NULL", old.ID, old.TokenHash).
		Select("token_hash", "scope", "expires_at", "sweep_after", "replaced", "updated_at").
		Updates(next)
	if result.Error != nil {
		return translate(result.Error)
	}
	if result.RowsAffected != 1 {
		return ErrAlreadyUsed
	}

	return nil
}

// RevokeRefreshFamily revokes a family's refresh token and the access tokens
// issued with it, and says whether the family was live until now.
func (s *Store) RevokeRefreshFamily(ctx context.Context, family uuid.UUID, at time.Time) (bool, error) {
	var ended bool
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.RefreshToken{}).
			Where("id = ? AND revoked_at IS NULL", family).
			Update("revoked_at", at)
		if result.Error != nil {
			return result.Error
		}
		ended = result.RowsAffected > 0

		return revokeTokensIn(tx, at, model.RevokedFamily(family))
	})

	return ended && err == nil, err
}

// RevokeCodeGrant ends what a code's first exchange issued, once the code is
// presented again: its refresh tokens, and every access token of the user's
// grant to the application. An access token issued without a refresh token
// carries no family, so the grant is the one key that reaches it.
func (s *Store) RevokeCodeGrant(ctx context.Context, code *model.AuthorizationCode, clientID string, at time.Time) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&model.RefreshToken{}).
			Where("code_id = ? AND revoked_at IS NULL", code.ID).
			Update("revoked_at", at).Error
		if err != nil {
			return err
		}
		if err := familiesRevokedIn(tx, at, "code_id = ?", code.ID); err != nil {
			return err
		}

		return revokeTokensIn(tx, at, model.RevokedGrant(code.UserID, clientID))
	})
}

type Grant struct {
	Application model.Application
	Scopes      []string
	FirstIssued time.Time
	LastIssued  time.Time
}

func (s *Store) UserGrants(ctx context.Context, user uuid.UUID, now time.Time) ([]Grant, error) {
	var tokens []model.RefreshToken
	err := s.db.WithContext(ctx).
		Select("application_id", "scope", "authenticated_at", "updated_at").
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", user, now).
		Order("updated_at DESC").
		Find(&tokens).Error
	if err != nil {
		return nil, err
	}

	byApp := map[uuid.UUID]*Grant{}
	order := []uuid.UUID{}
	for _, token := range tokens {
		grant, seen := byApp[token.ApplicationID]
		if !seen {
			grant = &Grant{FirstIssued: token.AuthenticatedAt, LastIssued: token.UpdatedAt}
			byApp[token.ApplicationID] = grant
			order = append(order, token.ApplicationID)
		}

		grant.Scopes = append(grant.Scopes, token.Scope)
		if token.AuthenticatedAt.Before(grant.FirstIssued) {
			grant.FirstIssued = token.AuthenticatedAt
		}
	}

	if len(order) == 0 {
		return []Grant{}, nil
	}

	var apps []model.Application
	if err := s.db.WithContext(ctx).Where("id IN ?", order).Find(&apps).Error; err != nil {
		return nil, err
	}
	found := make(map[uuid.UUID]model.Application, len(apps))
	for _, app := range apps {
		found[app.ID] = app
	}

	out := make([]Grant, 0, len(order))
	for _, id := range order {
		app, ok := found[id]
		if !ok {
			continue
		}

		grant := byApp[id]
		grant.Application = app
		out = append(out, *grant)
	}

	return out, nil
}

// RevokeUserGrant takes back what a user allowed an application: its
// refresh tokens, and every access token it holds for them.
func (s *Store) RevokeUserGrant(ctx context.Context, user, application uuid.UUID, at time.Time) (int64, error) {
	var revoked int64

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.RefreshToken{}).
			Where("user_id = ? AND application_id = ? AND revoked_at IS NULL", user, application).
			Update("revoked_at", at)
		if result.Error != nil {
			return result.Error
		}
		revoked = result.RowsAffected

		var clientID string
		if err := tx.Model(&model.Application{}).Where("id = ?", application).Pluck("client_id", &clientID).Error; err != nil {
			return err
		}

		return revokeTokensIn(tx, at, model.RevokedGrant(user, clientID))
	})

	return revoked, err
}
