package store

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/model"
)

func scopesByName(db *gorm.DB) *gorm.DB {
	return db.Order("name")
}

func (s *Store) APIs(ctx context.Context, search string) ([]model.API, error) {
	query := s.db.WithContext(ctx).Model(&model.API{}).Preload("Scopes", scopesByName)

	if search = strings.TrimSpace(search); search != "" {
		like := contains(search)
		query = query.Where("LOWER(name) LIKE ? OR LOWER(identifier) LIKE ? OR LOWER(description) LIKE ?", like, like, like)
	}

	var apis []model.API
	err := query.Order("LOWER(name)").Find(&apis).Error

	return apis, err
}

func (s *Store) API(ctx context.Context, id uuid.UUID) (*model.API, error) {
	var api model.API
	if err := s.db.WithContext(ctx).Preload("Scopes", scopesByName).First(&api, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}

	return &api, nil
}

// APIByIdentifier is read on every authorization that names an audience,
// and an API carries no secret, so it is cached with the grants it decides.
func (s *Store) APIByIdentifier(ctx context.Context, identifier string) (*model.API, error) {
	api, err := cached(ctx, s, cache.Grants, "api:"+identifier, func() (model.API, error) {
		var api model.API
		err := s.db.WithContext(ctx).Preload("Scopes", scopesByName).First(&api, "identifier = ?", identifier).Error
		return api, translate(err)
	})
	if err != nil {
		return nil, err
	}

	return &api, nil
}

func (s *Store) APIApplicationCounts(ctx context.Context) (map[uuid.UUID]int64, error) {
	return s.countBy(ctx, "application_apis", "api_id", nil)
}

func (s *Store) APIRoleCounts(ctx context.Context) (map[uuid.UUID]int64, error) {
	return countsOf(s.db.WithContext(ctx).
		Table("user_role_api_scopes").
		Joins("JOIN api_scopes ON api_scopes.id = user_role_api_scopes.api_scope_id").
		Select("api_scopes.api_id AS id, COUNT(DISTINCT user_role_api_scopes.user_role_id) AS count").
		Group("api_scopes.api_id"))
}

type APIApplication struct {
	Application model.Application
	Authorized  bool
	Allowed     []uuid.UUID
}

func (s *Store) APIApplications(ctx context.Context, apiID uuid.UUID, only []uuid.UUID) ([]APIApplication, error) {
	apps, err := s.applicationsAmong(ctx, only)
	if err != nil {
		return nil, err
	}

	var authorized []uuid.UUID
	if err := s.db.WithContext(ctx).Model(&model.ApplicationAPI{}).
		Where("api_id = ?", apiID).Pluck("application_id", &authorized).Error; err != nil {
		return nil, err
	}

	var rows []model.ApplicationAPIScope
	err = s.db.WithContext(ctx).
		Where("api_scope_id IN (SELECT id FROM api_scopes WHERE api_id = ?)", apiID).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	allowed := map[uuid.UUID][]uuid.UUID{}
	for _, row := range rows {
		allowed[row.ApplicationID] = append(allowed[row.ApplicationID], row.APIScopeID)
	}

	isAuthorized := setOf(authorized)
	out := make([]APIApplication, len(apps))
	for i, app := range apps {
		out[i] = APIApplication{
			Application: app,
			Authorized:  isAuthorized[app.ID],
			Allowed:     append([]uuid.UUID{}, allowed[app.ID]...),
		}
	}

	return out, nil
}

func setOf(ids []uuid.UUID) map[uuid.UUID]bool {
	set := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}

func (s *Store) APIAuditLog(ctx context.Context, apiID uuid.UUID, limit int) ([]model.AuditLog, error) {
	var events []model.AuditLog
	err := s.db.WithContext(ctx).
		// Each side of the OR matches an index (idx_audit_logs_target,
		// idx_audit_logs_api), so this stays an index read.
		Where(`(target_type = ? AND target_id = ?)
			OR metadata ->> 'api_id' = ?`,
			"api", apiID.String(), apiID.String()).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Find(&events).Error

	return events, err
}

func (s *Store) APIScopesByID(ctx context.Context, ids []uuid.UUID) ([]model.APIScope, error) {
	scopes := []model.APIScope{}
	if err := s.byID(ctx, ids, &scopes, func() int { return len(scopes) }); err != nil {
		return nil, err
	}

	return scopes, nil
}

func (s *Store) CreateAPI(ctx context.Context, api *model.API) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Create(api).Error
	})
	return s.forgetting(ctx, translate(err), cache.Grants)
}

func (s *Store) SaveAPI(ctx context.Context, api *model.API) error {
	return s.forgetting(ctx, translate(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := saveRow(tx, api); err != nil {
			return err
		}

		return saveScopes(tx, api)
	})), cache.Grants)
}

// saveScopes makes an API's scopes the ones it lists: those with an id are
// kept, the rest are new, and one it no longer lists goes, from the
// applications and roles that had it too (ON DELETE CASCADE).
func saveScopes(tx *gorm.DB, api *model.API) error {
	kept := []uuid.UUID{}
	for i := range api.Scopes {
		api.Scopes[i].APIID = api.ID
		if id := api.Scopes[i].ID; id != uuid.Nil {
			kept = append(kept, id)
		}
	}

	gone := tx.Where("api_id = ?", api.ID)
	if len(kept) > 0 {
		gone = gone.Where("id NOT IN ?", kept)
	}
	if err := gone.Delete(&model.APIScope{}).Error; err != nil || len(api.Scopes) == 0 {
		return err
	}

	// Names are unique per row, so kept scopes are renamed to their own ids
	// first to let two scopes swap names.
	if len(kept) > 0 {
		err := tx.Exec("UPDATE api_scopes SET name = id::text WHERE api_id = ? AND id IN ?", api.ID, kept).Error
		if err != nil {
			return err
		}
	}

	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "description", "is_default", "updated_at"}),
		// An id is a scope of this API or nothing: never another API's.
		Where: clause.Where{Exprs: []clause.Expression{gorm.Expr("api_scopes.api_id = EXCLUDED.api_id")}},
	}).Create(&api.Scopes).Error
}

// DeleteAPI takes its scopes along, and what was allowed of them (ON DELETE
// CASCADE).
func (s *Store) DeleteAPI(ctx context.Context, api *model.API) error {
	return s.forgetting(ctx, s.db.WithContext(ctx).Delete(api).Error, cache.Grants)
}

type APIAccess struct {
	API        model.API
	Authorized bool
	Allowed    []uuid.UUID
}

func (s *Store) ApplicationAPIAccess(ctx context.Context, applicationID uuid.UUID) ([]APIAccess, error) {
	apis, err := s.APIs(ctx, "")
	if err != nil {
		return nil, err
	}

	var authorized []uuid.UUID
	err = s.db.WithContext(ctx).Model(&model.ApplicationAPI{}).
		Where("application_id = ?", applicationID).Pluck("api_id", &authorized).Error
	if err != nil {
		return nil, err
	}

	var allowed []uuid.UUID
	err = s.db.WithContext(ctx).Model(&model.ApplicationAPIScope{}).
		Where("application_id = ?", applicationID).Pluck("api_scope_id", &allowed).Error
	if err != nil {
		return nil, err
	}

	isAuthorized, isAllowed := setOf(authorized), setOf(allowed)
	out := make([]APIAccess, len(apis))
	for i, api := range apis {
		out[i] = APIAccess{API: api, Authorized: isAuthorized[api.ID], Allowed: []uuid.UUID{}}
		for _, scope := range api.Scopes {
			if isAllowed[scope.ID] {
				out[i].Allowed = append(out[i].Allowed, scope.ID)
			}
		}
	}

	return out, nil
}

func (s *Store) AuthorizeApplicationAPI(ctx context.Context, applicationID, apiID uuid.UUID, scopes []uuid.UUID) error {
	return s.forgetting(ctx, s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		grant := model.ApplicationAPI{ApplicationID: applicationID, APIID: apiID}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&grant).Error; err != nil {
			return err
		}

		err := tx.Exec(
			"DELETE FROM application_api_scopes WHERE application_id = ? AND api_scope_id IN (SELECT id FROM api_scopes WHERE api_id = ?)",
			applicationID, apiID,
		).Error
		if err != nil {
			return err
		}

		return allowScopes(tx, applicationID, scopes)
	}), cache.Grants)
}

func (s *Store) RevokeApplicationAPI(ctx context.Context, applicationID, apiID uuid.UUID) error {
	return s.forgetting(ctx, s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Exec(
			"DELETE FROM application_api_scopes WHERE application_id = ? AND api_scope_id IN (SELECT id FROM api_scopes WHERE api_id = ?)",
			applicationID, apiID,
		).Error
		if err != nil {
			return err
		}

		return tx.Exec("DELETE FROM application_apis WHERE application_id = ? AND api_id = ?", applicationID, apiID).Error
	}), cache.Grants)
}

// CreateStarterSet makes an API and the applications that call it, each
// allowed every scope of the API, in one transaction: the panel's quick
// setup leaves all of it or none.
func (s *Store) CreateStarterSet(ctx context.Context, api *model.API, apps []*model.Application) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(api).Error; err != nil {
			return err
		}
		scopes := make([]uuid.UUID, len(api.Scopes))
		for i, scope := range api.Scopes {
			scopes[i] = scope.ID
		}

		for _, app := range apps {
			if err := tx.Create(app).Error; err != nil {
				return err
			}
			if err := tx.Create(&model.ApplicationAPI{ApplicationID: app.ID, APIID: api.ID}).Error; err != nil {
				return err
			}
			if err := allowScopes(tx, app.ID, scopes); err != nil {
				return err
			}
		}
		return nil
	})
	return s.forgetting(ctx, translate(err), cache.Clients, cache.Grants)
}

func allowScopes(tx *gorm.DB, application uuid.UUID, scopes []uuid.UUID) error {
	if len(scopes) == 0 {
		return nil
	}

	rows := make([]model.ApplicationAPIScope, len(scopes))
	for i, scope := range scopes {
		rows[i] = model.ApplicationAPIScope{ApplicationID: application, APIScopeID: scope}
	}

	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&rows).Error
}
