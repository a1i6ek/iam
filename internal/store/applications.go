package store

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/model"
)

type ApplicationQuery struct {
	Search  string
	Profile model.Profile
	Enabled *bool
	Only    []uuid.UUID
	Limit   int
	Offset  int
}

func (s *Store) Applications(ctx context.Context, q ApplicationQuery) ([]model.Application, int64, error) {
	query := s.db.WithContext(ctx).Model(&model.Application{})

	if search := strings.TrimSpace(q.Search); search != "" {
		like := contains(search)
		query = query.Where(
			"LOWER(name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(client_id) LIKE ?",
			like, like, like,
		)
	}

	if q.Profile != "" {
		query = query.Where("profile = ?", q.Profile)
	}

	if q.Enabled != nil {
		query = query.Where("is_enabled = ?", *q.Enabled)
	}

	if q.Only != nil {
		if len(q.Only) == 0 {
			return []model.Application{}, 0, nil
		}
		query = query.Where("id IN ?", q.Only)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var apps []model.Application
	err := query.Order("LOWER(name), id").Limit(q.Limit).Offset(q.Offset).Find(&apps).Error

	return apps, total, err
}

// applicationsAmong are the applications in only, or every one when it is nil,
// by name.
func (s *Store) applicationsAmong(ctx context.Context, only []uuid.UUID) ([]model.Application, error) {
	query := s.db.WithContext(ctx).Order("LOWER(name), id")
	if only != nil {
		query = query.Where("id IN ?", only)
	}

	var apps []model.Application
	err := query.Find(&apps).Error

	return apps, err
}

func (s *Store) Application(ctx context.Context, id uuid.UUID) (*model.Application, error) {
	var app model.Application
	if err := s.db.WithContext(ctx).First(&app, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}

	return &app, nil
}

func (s *Store) ApplicationsByID(ctx context.Context, ids []uuid.UUID) ([]model.Application, error) {
	apps := []model.Application{}
	if err := s.byID(ctx, ids, &apps, func() int { return len(apps) }); err != nil {
		return nil, err
	}

	return apps, nil
}

func (s *Store) ApplicationRoleCounts(ctx context.Context) (map[uuid.UUID]int64, error) {
	return s.countBy(ctx, "user_roles", "application_id", nil)
}

func (s *Store) CreateApplication(ctx context.Context, app *model.Application) error {
	return translate(s.db.WithContext(ctx).Create(app).Error)
}

// SaveApplication writes what an edit changed on an application, before being
// the application as the edit read it: a secret replaced since is kept, and so
// is last_used_at, which the token endpoint writes.
func (s *Store) SaveApplication(ctx context.Context, before, app *model.Application) error {
	return s.forgetting(ctx, saveChanges(s.db.WithContext(ctx), before, app), cache.Clients, cache.Admins)
}

// DeleteApplication takes its roles, grants, sign-ins and tokens along (ON
// DELETE CASCADE). Administrators with a role scoped to it lose that role, so
// every one of them is read again.
func (s *Store) DeleteApplication(ctx context.Context, app *model.Application) error {
	return s.forgetting(ctx, s.db.WithContext(ctx).Delete(app).Error, cache.Clients, cache.Admins, cache.Grants)
}

func (s *Store) ApplicationByClientID(ctx context.Context, clientID string) (*model.Application, error) {
	kept, err := cached(ctx, s, cache.Clients, "client_id:"+clientID, func() (client, error) {
		app, err := s.applicationWithClientID(ctx, clientID)
		if err != nil {
			return client{}, err
		}
		return client{
			Application: *app, SecretHash: app.ClientSecretHash, PreviousSecretHash: app.PreviousSecretHash,
			PlayIntegrityDecryptionKey: app.PlayIntegrityDecryptionKey,
		}, nil
	})
	if err != nil {
		return nil, err
	}

	app := kept.Application
	app.ClientSecretHash = kept.SecretHash
	app.PreviousSecretHash = kept.PreviousSecretHash
	app.PlayIntegrityDecryptionKey = kept.PlayIntegrityDecryptionKey

	return &app, nil
}

func (s *Store) applicationWithClientID(ctx context.Context, clientID string) (*model.Application, error) {
	var app model.Application
	if err := s.db.WithContext(ctx).First(&app, "client_id = ?", clientID).Error; err != nil {
		return nil, translate(err)
	}
	return &app, nil
}

// client is how an application is cached, including its secret hash (a SHA-256
// of a random secret) which the model omits from JSON.
type client struct {
	Application model.Application `json:"application"`
	SecretHash  string            `json:"secret_hash"`
	// PreviousSecretHash is the replaced secret's while its overlap lasts:
	// without it a cached client would refuse the old secret early.
	PreviousSecretHash string `json:"previous_secret_hash"`
	// PlayIntegrityDecryptionKey is sealed to its row, so it opens nowhere
	// else even read from the cache.
	PlayIntegrityDecryptionKey []byte `json:"play_integrity_decryption_key"`
}

// AppAssociations are the builds of every enabled mobile app: its iOS app
// IDs and its Android packages, for the association files the sign-in
// origin publishes.
func (s *Store) AppAssociations(ctx context.Context) ([]string, model.AndroidApps, error) {
	var apps []model.Application
	err := s.db.WithContext(ctx).Select("ios_app_ids", "android_apps").
		Where("profile = ? AND is_enabled", model.ProfileNative).
		Where("ios_app_ids IS NOT NULL OR android_apps IS NOT NULL").
		Order("created_at").Find(&apps).Error
	if err != nil {
		return nil, nil, err
	}

	ios, android := []string{}, model.AndroidApps{}
	for _, app := range apps {
		ios = append(ios, app.IOSAppIDs...)
		android = append(android, app.AndroidApps...)
	}
	return ios, android, nil
}

func (s *Store) ApplicationAuditLog(ctx context.Context, applicationID uuid.UUID, limit int) ([]model.AuditLog, error) {
	var events []model.AuditLog
	err := s.db.WithContext(ctx).
		Where("target_type = ? AND target_id = ?", "application", applicationID.String()).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Find(&events).Error

	return events, err
}

const touchEvery = time.Minute

// TouchApplication records that the application just got a token, at most
// once a minute. It forgets no cache: nothing a request decides reads it.
func (s *Store) TouchApplication(ctx context.Context, applicationID uuid.UUID, now time.Time) error {
	return s.db.WithContext(ctx).Exec(
		"UPDATE applications SET last_used_at = ? WHERE id = ? AND (last_used_at IS NULL OR last_used_at < ?)",
		now, applicationID, now.Add(-touchEvery),
	).Error
}
