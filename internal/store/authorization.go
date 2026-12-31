package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/model"
)

type Audience struct {
	API        *model.API
	Authorized bool
	Allowed    []string
}

func (s *Store) AudienceFor(ctx context.Context, applicationID uuid.UUID, identifier string) (Audience, error) {
	return cached(ctx, s, cache.Grants, "audience:"+applicationID.String()+":"+identifier, func() (Audience, error) {
		return s.audienceFor(ctx, applicationID, identifier)
	})
}

func (s *Store) audienceFor(ctx context.Context, applicationID uuid.UUID, identifier string) (Audience, error) {
	api, err := s.APIByIdentifier(ctx, identifier)
	if err != nil {
		return Audience{}, err
	}

	authorized, err := exists(s.db.WithContext(ctx).Model(&model.ApplicationAPI{}).
		Where("application_id = ? AND api_id = ?", applicationID, api.ID))
	if err != nil {
		return Audience{}, err
	}

	allowed := []string{}
	err = s.db.WithContext(ctx).Model(&model.APIScope{}).
		Where("api_id = ? AND id IN (SELECT api_scope_id FROM application_api_scopes WHERE application_id = ?)", api.ID, applicationID).
		Order("name").Pluck("name", &allowed).Error
	if err != nil {
		return Audience{}, err
	}

	return Audience{API: api, Authorized: authorized, Allowed: allowed}, nil
}

func (s *Store) CreateAuthorizationRequest(ctx context.Context, req *model.AuthorizationRequest) error {
	return translate(s.db.WithContext(ctx).Omit(clause.Associations).Create(req).Error)
}

func (s *Store) AuthorizationRequestByHandle(ctx context.Context, hash string) (*model.AuthorizationRequest, error) {
	var req model.AuthorizationRequest
	err := s.db.WithContext(ctx).Preload("Application").First(&req, "handle_hash = ?", hash).Error
	if err != nil {
		return nil, translate(err)
	}

	return &req, nil
}

func (s *Store) CompleteAuthorizationRequest(ctx context.Context, req *model.AuthorizationRequest, at time.Time) error {
	result := s.db.WithContext(ctx).Model(&model.AuthorizationRequest{}).
		Where("id = ? AND completed_at IS NULL", req.ID).
		Update("completed_at", at)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrAlreadyUsed
	}

	req.CompletedAt = &at

	return nil
}

// BindAuthorizationRequest leaves a request to the session that may answer its
// pages. Who bound it is written with the session, in the one UPDATE, so
// neither is ever read with the other's last value.
func (s *Store) BindAuthorizationRequest(ctx context.Context, req *model.AuthorizationRequest, session uuid.UUID, natively bool, now time.Time) error {
	result := s.db.WithContext(ctx).Model(&model.AuthorizationRequest{}).
		Where("id = ? AND completed_at IS NULL AND expires_at > ?", req.ID, now).
		Updates(map[string]any{"session_id": session, "bound_natively": natively})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrAlreadyUsed
	}

	req.SessionID = &session
	req.BoundNatively = natively

	return nil
}

func (s *Store) CreateAuthorizationCode(ctx context.Context, code *model.AuthorizationCode) error {
	return translate(s.db.WithContext(ctx).Omit(clause.Associations).Create(code).Error)
}

func (s *Store) ClaimAuthorizationCode(ctx context.Context, hash string, application uuid.UUID, at time.Time) (*model.AuthorizationCode, error) {
	var codes []model.AuthorizationCode
	err := s.db.WithContext(ctx).Model(&codes).
		Clauses(clause.Returning{}).
		Where("code_hash = ? AND application_id = ? AND used_at IS NULL", hash, application).
		Update("used_at", at).Error
	if err != nil {
		return nil, err
	}
	if len(codes) == 1 {
		return &codes[0], nil
	}

	var used model.AuthorizationCode
	if err := s.db.WithContext(ctx).First(&used, "code_hash = ?", hash).Error; err != nil {
		return nil, translate(err)
	}

	return &used, ErrAlreadyUsed
}

func (s *Store) ConsentAsked(ctx context.Context, req *model.AuthorizationRequest) error {
	err := s.db.WithContext(ctx).Model(&model.AuthorizationRequest{}).
		Where("id = ?", req.ID).
		Update("force_consent", false).Error
	if err == nil {
		req.ForceConsent = false
	}

	return err
}

func (s *Store) CreatePushedRequest(ctx context.Context, pushed *model.PushedRequest) error {
	return s.db.WithContext(ctx).Omit(clause.Associations).Create(pushed).Error
}

func (s *Store) ClaimPushedRequest(ctx context.Context, hash string, at time.Time) (*model.PushedRequest, error) {
	var pushed model.PushedRequest
	if err := s.db.WithContext(ctx).Preload("Application").First(&pushed, "handle_hash = ?", hash).Error; err != nil {
		return nil, translate(err)
	}

	result := s.db.WithContext(ctx).Model(&model.PushedRequest{}).
		Where("id = ? AND used_at IS NULL AND expires_at > ?", pushed.ID, at).
		Update("used_at", at)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, ErrAlreadyUsed
	}

	return &pushed, nil
}
