package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/model"
)

func (s *Store) SSOConnections(ctx context.Context) ([]model.SSOConnection, error) {
	var connections []model.SSOConnection
	err := s.db.WithContext(ctx).Order("name").Find(&connections).Error

	return connections, err
}

func (s *Store) SSOConnection(ctx context.Context, id uuid.UUID) (*model.SSOConnection, error) {
	var connection model.SSOConnection
	if err := s.db.WithContext(ctx).First(&connection, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}

	return &connection, nil
}

func (s *Store) SSOConnectionBySlug(ctx context.Context, slug string) (*model.SSOConnection, error) {
	var connection model.SSOConnection
	if err := s.db.WithContext(ctx).First(&connection, "slug = ?", slug).Error; err != nil {
		return nil, translate(err)
	}

	return &connection, nil
}

// provedDomain is a connection having proved the domain given: what lets it
// sign anybody in there, and be required of them.
const provedDomain = `EXISTS (SELECT 1 FROM sso_domain_verifications proof
	WHERE proof.connection_id = sso_connections.id AND proof.verified_at IS NOT NULL AND proof.domain = ?)`

const anyProvedDomain = `EXISTS (SELECT 1 FROM sso_domain_verifications proof
	WHERE proof.connection_id = sso_connections.id AND proof.verified_at IS NOT NULL)`

// SSOConnectionForEmail is the enabled connection that has proved the domain
// an address is at.
func (s *Store) SSOConnectionForEmail(ctx context.Context, email string) (*model.SSOConnection, error) {
	_, domain, ok := strings.Cut(strings.ToLower(strings.TrimSpace(email)), "@")
	if !ok || domain == "" {
		return nil, ErrNotFound
	}

	var connection model.SSOConnection
	err := s.db.WithContext(ctx).
		Where("is_enabled").
		Where(provedDomain, domain).
		First(&connection).Error
	if err != nil {
		return nil, translate(err)
	}

	return &connection, nil
}

// SSOReach is a connection with only what says which applications it reaches,
// read at every use of a sign-in made through one: no metadata, no secrets.
func (s *Store) SSOReach(ctx context.Context, id uuid.UUID) (*model.SSOConnection, error) {
	var connection model.SSOConnection
	err := s.db.WithContext(ctx).
		Select("id", "limit_applications", "applications").
		First(&connection, "id = ?", id).Error
	if err != nil {
		return nil, translate(err)
	}

	return &connection, nil
}

// SSOButtons are the enabled connections shown on the sign-in page, once they
// have a proved domain to sign people in at. Buttons, not connections, so no
// metadata or sealed secret reaches the cache.
func (s *Store) SSOButtons(ctx context.Context) ([]SSOButton, error) {
	return cached(ctx, s, cache.SSOButtons, "buttons", func() ([]SSOButton, error) {
		buttons := []SSOButton{}
		err := s.db.WithContext(ctx).Model(&model.SSOConnection{}).
			Select("slug", "name", "protocol").
			Where("is_enabled AND show_on_login").
			Where(anyProvedDomain).
			Order("name, id").
			Scan(&buttons).Error

		return buttons, err
	})
}

type SSOButton struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
}

func (s *Store) AnySSOConnectionEnabled(ctx context.Context) (bool, error) {
	return cached(ctx, s, cache.SSOButtons, "available", func() (bool, error) {
		return exists(s.db.WithContext(ctx).Model(&model.SSOConnection{}).
			Where("is_enabled").
			Where(anyProvedDomain))
	})
}

// SSODomainsTaken are the domains, of these, that another connection holds.
func (s *Store) SSODomainsTaken(ctx context.Context, domains []string, except uuid.UUID) ([]string, error) {
	if len(domains) == 0 {
		return nil, nil
	}

	var taken []string
	err := s.db.WithContext(ctx).Raw(`
		SELECT DISTINCT domain
		FROM sso_connections, jsonb_array_elements_text(domains) AS domain
		WHERE id <> ? AND domain IN ?
		ORDER BY domain`, except, domains).Scan(&taken).Error

	return taken, err
}

func (s *Store) CreateSSOConnection(ctx context.Context, connection *model.SSOConnection) error {
	return s.forgetting(ctx, s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := translate(tx.Create(connection).Error); err != nil {
			return err
		}

		return challengeDomainsIn(tx, connection)
	}), cache.SSOButtons)
}

func challengeDomainsIn(tx *gorm.DB, connection *model.SSOConnection) error {
	err := tx.Where("connection_id = ? AND domain NOT IN ?", connection.ID, append([]string{""}, connection.Domains...)).
		Delete(&model.SSODomainVerification{}).Error
	if err != nil || len(connection.Domains) == 0 {
		return err
	}

	challenges := make([]model.SSODomainVerification, len(connection.Domains))
	for i, domain := range connection.Domains {
		_, token, err := model.NewSecret()
		if err != nil {
			return err
		}
		challenges[i] = model.SSODomainVerification{ConnectionID: connection.ID, Domain: domain, Token: token}
	}

	err = tx.Omit(clause.Associations).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "connection_id"}, {Name: "domain"}}, DoNothing: true}).
		Create(&challenges).Error
	if isUniqueViolation(err) {
		return ErrSSODomainTaken
	}

	return err
}

// ErrSSODomainTaken is another connection having listed a domain first, one
// saved at the same moment included (idx_sso_domain_verifications_owner).
var ErrSSODomainTaken = errors.New("the domain is another connection's")

// AllSSODomainVerifications are every connection's, by connection.
func (s *Store) AllSSODomainVerifications(ctx context.Context) (map[uuid.UUID][]model.SSODomainVerification, error) {
	var found []model.SSODomainVerification
	if err := s.db.WithContext(ctx).Order("domain").Find(&found).Error; err != nil {
		return nil, err
	}

	out := map[uuid.UUID][]model.SSODomainVerification{}
	for _, verification := range found {
		out[verification.ConnectionID] = append(out[verification.ConnectionID], verification)
	}

	return out, nil
}

func (s *Store) SSODomainVerifications(ctx context.Context, connection uuid.UUID) ([]model.SSODomainVerification, error) {
	var found []model.SSODomainVerification
	err := s.db.WithContext(ctx).Order("domain").Where("connection_id = ?", connection).Find(&found).Error

	return found, err
}

func (s *Store) SSODomainVerification(ctx context.Context, connection uuid.UUID, domain string) (*model.SSODomainVerification, error) {
	var verification model.SSODomainVerification
	err := s.db.WithContext(ctx).First(&verification, "connection_id = ? AND domain = ?", connection, domain).Error
	if err != nil {
		return nil, translate(err)
	}

	return &verification, nil
}

// SSODomainLookup is what looking for a domain's TXT record found.
type SSODomainLookup int

const (
	// SSODomainUnanswered is DNS giving no answer, which says nothing about
	// the record.
	SSODomainUnanswered SSODomainLookup = iota
	SSODomainAbsent
	SSODomainFound
)

// CheckedSSODomain writes down a lookup: a record found proves the domain, for
// good, and one gone from a proved domain is only marked missing. It says
// whether the record went missing with this lookup.
func (s *Store) CheckedSSODomain(ctx context.Context, verification *model.SSODomainVerification, lookup SSODomainLookup, at time.Time) (bool, error) {
	next := *verification
	next.CheckedAt = &at

	switch {
	case lookup == SSODomainFound:
		next.MissingSince = nil
		if !verification.Proved() {
			next.VerifiedAt, next.Method = &at, model.SSODomainProvedByDNS
		}
	case lookup == SSODomainAbsent && verification.Proved() && verification.MissingSince == nil:
		next.MissingSince = &at
	}

	err := s.db.WithContext(ctx).Model(&model.SSODomainVerification{}).
		Where("id = ?", verification.ID).
		Select("checked_at", "missing_since", "verified_at", "method").
		Updates(&next).Error
	if !verification.Proved() && next.Proved() {
		err = s.forgetting(ctx, err, cache.SSOButtons)
	}
	if err != nil {
		return false, err
	}

	missing := verification.MissingSince == nil && next.MissingSince != nil
	*verification = next

	return missing, nil
}

// SSODomainsDue are the proved domains whose record was last looked up before
// `before`.
func (s *Store) SSODomainsDue(ctx context.Context, before time.Time) ([]model.SSODomainVerification, error) {
	var due []model.SSODomainVerification
	err := s.db.WithContext(ctx).
		Where("verified_at IS NOT NULL AND (checked_at IS NULL OR checked_at < ?)", before).
		Order("checked_at NULLS FIRST").Find(&due).Error

	return due, err
}

// ClaimDomainCheck takes one due check, so of several servers one makes it.
func (s *Store) ClaimDomainCheck(ctx context.Context, verification *model.SSODomainVerification, at time.Time) (bool, error) {
	result := s.db.WithContext(ctx).Model(&model.SSODomainVerification{}).
		Where("id = ? AND checked_at IS NOT DISTINCT FROM ?", verification.ID, verification.CheckedAt).
		UpdateColumn("checked_at", at)

	return result.RowsAffected == 1, result.Error
}

func (s *Store) SSODomainProved(ctx context.Context, connection uuid.UUID, domain string) (bool, error) {
	return exists(s.db.WithContext(ctx).Model(&model.SSODomainVerification{}).
		Where("connection_id = ? AND domain = ? AND verified_at IS NOT NULL", connection, domain))
}

// SSOConnectionChange is what saving a connection does besides.
type SSOConnectionChange struct {
	// NewProvider forgets who its people were at the provider before.
	NewProvider bool
	// EndSessions signs out everyone who came in through it and, where it is
	// required of its domains, everyone at them.
	EndSessions bool
}

// SaveSSOConnection saves an edited connection, and says how many sessions it
// ended. They end in the same transaction, after the row is written: a sign-in
// finishing meanwhile holds that row (createSSOSessionIn), so it either sees
// the connection as saved or is ended here.
func (s *Store) SaveSSOConnection(ctx context.Context, connection *model.SSOConnection, change SSOConnectionChange, at time.Time) (int, error) {
	var ended endedSessions
	err := s.forgetting(ctx, s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if change.NewProvider {
			err := tx.Where("connection_id = ?", connection.ID).Delete(&model.SSOIdentity{}).Error
			if err != nil {
				return translate(err)
			}
		}

		if err := saveRow(tx, connection); err != nil {
			return err
		}
		if err := challengeDomainsIn(tx, connection); err != nil {
			return err
		}
		if !change.EndSessions {
			return nil
		}

		var err error
		ended, err = endSSOSessionsIn(tx, connection, at)
		return err
	}), cache.SSOButtons)
	if err != nil {
		return 0, err
	}
	s.sessionsEnded(ctx, ended)

	return len(ended.sessions), nil
}

// endSSOSessionsIn ends the sessions, refresh families and waiting sign-ins
// that came through a connection and, where its domains must use it, those of
// everyone with an address at one it has proved.
func endSSOSessionsIn(tx *gorm.DB, connection *model.SSOConnection, at time.Time) (endedSessions, error) {
	condition, args := "sso_connection_id = ?", []any{connection.ID}
	if connection.IsEnabled && connection.EnforceDomains {
		condition = `(sso_connection_id = ? OR user_id IN (
			SELECT users.id FROM users
			JOIN sso_domain_verifications proof ON proof.domain = split_part(users.email, '@', 2)
			WHERE users.email <> '' AND proof.connection_id = ? AND proof.verified_at IS NOT NULL))`
		args = append(args, connection.ID)
	}

	ended, err := revokeUserSessionsIn(tx, at, condition, args...)
	if err != nil {
		return ended, err
	}
	live := condition + " AND revoked_at IS NULL"
	if err := familiesRevokedIn(tx, at, live, args...); err != nil {
		return ended, err
	}
	err = tx.Model(&model.RefreshToken{}).Where(live, args...).Update("revoked_at", at).Error
	if err != nil {
		return ended, err
	}

	return ended, tx.Where(condition, args...).Delete(&model.PendingSignIn{}).Error
}

// createSSOSessionIn makes a session for a sign-in through a connection that is
// still on, holding its row until the session is there: turning it off waits,
// and then ends this one with the rest. ErrNotFound when it is off or gone.
func createSSOSessionIn(tx *gorm.DB, session *model.UserSession) error {
	var held []uuid.UUID
	err := tx.Model(&model.SSOConnection{}).
		Clauses(clause.Locking{Strength: clause.LockingStrengthShare}).
		Where("id = ? AND is_enabled", *session.SSOConnectionID).
		Pluck("id", &held).Error
	if err != nil {
		return err
	}
	if len(held) == 0 {
		return ErrNotFound
	}

	return tx.Omit(clause.Associations).Create(session).Error
}

// DeleteSSOConnection signs out everyone who came in through a connection, and
// takes its identities, domains and waiting sign-ins along (ON DELETE CASCADE).
func (s *Store) DeleteSSOConnection(ctx context.Context, connection *model.SSOConnection, at time.Time) (int, error) {
	var ended endedSessions
	err := s.forgetting(ctx, s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Off first, which holds its row against a sign-in finishing now.
		err := tx.Model(connection).UpdateColumns(map[string]any{"is_enabled": false, "enforce_domains": false}).Error
		if err != nil {
			return err
		}
		if ended, err = endSSOSessionsIn(tx, connection, at); err != nil {
			return err
		}

		return tx.Delete(connection).Error
	}), cache.SSOButtons)
	if err != nil {
		return 0, err
	}
	s.sessionsEnded(ctx, ended)

	return len(ended.sessions), nil
}

func (s *Store) SSOIdentityCounts(ctx context.Context) (map[uuid.UUID]int64, error) {
	return s.countBy(ctx, "sso_identities", "connection_id", nil)
}

func (s *Store) SSOIdentity(ctx context.Context, connection uuid.UUID, subject string) (*model.SSOIdentity, error) {
	var identity model.SSOIdentity
	err := s.db.WithContext(ctx).First(&identity, "connection_id = ? AND subject = ?", connection, subject).Error
	if err != nil {
		return nil, translate(err)
	}

	return &identity, nil
}

func (s *Store) CreateSSOIdentity(ctx context.Context, identity *model.SSOIdentity) error {
	return translate(s.db.WithContext(ctx).Create(identity).Error)
}

func (s *Store) MarkSSOIdentityUsed(ctx context.Context, identity *model.SSOIdentity, email string, at time.Time) error {
	return translate(s.db.WithContext(ctx).
		Model(identity).
		Updates(map[string]any{"last_login_at": at, "email": email}).Error)
}

func (s *Store) CreateSSOLogin(ctx context.Context, login *model.SSOLogin) error {
	return translate(s.db.WithContext(ctx).Create(login).Error)
}

func (s *Store) TakeSSOLogin(ctx context.Context, stateHash string, now time.Time) (*model.SSOLogin, error) {
	var login model.SSOLogin

	err := s.db.WithContext(ctx).
		Clauses(clause.Returning{}).
		Where("state_hash = ? AND expires_at > ?", stateHash, now).
		Delete(&login).Error
	if err != nil {
		return nil, translate(err)
	}

	if login.ID == uuid.Nil {
		return nil, ErrNotFound
	}

	return &login, nil
}

func (s *Store) HoldSAMLResponse(ctx context.Context, connectionID uuid.UUID, relayHash, sealed string, now time.Time) error {
	result := s.db.WithContext(ctx).
		Model(&model.SSOLogin{}).
		Where("relay_hash = ? AND relay_hash <> '' AND connection_id = ? AND expires_at > ? AND saml_response = ''",
			relayHash, connectionID, now).
		Update("saml_response", sealed)
	if result.Error != nil {
		return translate(result.Error)
	}
	if result.RowsAffected != 1 {
		return ErrNotFound
	}

	return nil
}

func (s *Store) TakeHeldSAMLLogin(ctx context.Context, stateHash string, now time.Time) (*model.SSOLogin, error) {
	var login model.SSOLogin

	err := s.db.WithContext(ctx).
		Clauses(clause.Returning{}).
		Where("state_hash = ? AND expires_at > ? AND saml_response <> ''", stateHash, now).
		Delete(&login).Error
	if err != nil {
		return nil, translate(err)
	}

	if login.ID == uuid.Nil {
		return nil, ErrNotFound
	}

	return &login, nil
}

func (s *Store) UseSAMLAssertion(ctx context.Context, hash string, expires time.Time) error {
	return translate(s.db.WithContext(ctx).Create(&model.SAMLAssertion{Hash: hash, ExpiresAt: expires}).Error)
}

func (s *Store) SAMLMetadataDue(ctx context.Context, now time.Time) ([]model.SSOConnection, error) {
	var due []model.SSOConnection
	err := s.db.WithContext(ctx).
		Where("protocol = ? AND metadata_url <> ''", model.SSOProtocolSAML).
		Where("metadata_checked_at IS NULL OR metadata_checked_at < ? OR (metadata_error <> '' AND metadata_checked_at < ?)",
			now.Add(-model.SAMLMetadataRefresh), now.Add(-model.SAMLMetadataRetryFailure)).
		Order("metadata_checked_at NULLS FIRST").Find(&due).Error
	return due, err
}

func (s *Store) ClaimMetadataCheck(ctx context.Context, connection *model.SSOConnection, now time.Time) (bool, error) {
	query := s.db.WithContext(ctx).Model(&model.SSOConnection{}).Where("id = ?", connection.ID)
	if connection.MetadataCheckedAt == nil {
		query = query.Where("metadata_checked_at IS NULL")
	} else {
		query = query.Where("metadata_checked_at = ?", *connection.MetadataCheckedAt)
	}
	result := query.UpdateColumn("metadata_checked_at", now)
	return result.RowsAffected == 1, result.Error
}

func (s *Store) MetadataRead(ctx context.Context, connection uuid.UUID, metadata, failure string, now time.Time) error {
	changes := map[string]any{"metadata_error": model.Truncate(failure, 512), "metadata_checked_at": now}
	if failure == "" {
		changes["metadata"], changes["updated_at"] = metadata, now
	}
	return s.forgetting(ctx, s.db.WithContext(ctx).Model(&model.SSOConnection{}).Where("id = ?", connection).
		UpdateColumns(changes).Error, cache.SSOButtons)
}
