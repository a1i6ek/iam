package store

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"

	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/model"
)

func (s *Store) WriteAudit(ctx context.Context, entry *model.AuditLog) error {
	entry.UserAgent = model.Truncate(entry.UserAgent, 255)
	entry.ActorEmail = model.Truncate(entry.ActorEmail, 255)
	entry.IP = model.Truncate(entry.IP, 45)

	return s.db.WithContext(ctx).Create(entry).Error
}

func (s *Store) AuditLog(ctx context.Context, limit int) ([]model.AuditLog, error) {
	events, _, err := s.AuditQuery(ctx, AuditFilter{Limit: limit})
	return events, err
}

type AuditCursor struct {
	At time.Time
	ID uuid.UUID
}

const (
	ActorAdmin  = "admin"
	ActorUser   = "user"
	ActorSystem = "system"
)

const (
	byAdmin  = "admin_id IS NOT NULL"
	byUser   = "(admin_id IS NULL AND target_type = 'user')"
	bySystem = "(admin_id IS NULL AND target_type <> 'user')"
)

type AuditFilter struct {
	Search      string
	Actions     []string
	Actor       string
	ActorTypes  []string
	TargetTypes []string
	IP          string
	From, To    time.Time
	Before      *AuditCursor
	// HideUserActors keeps a person's address out of what the search
	// matches, for an administrator who may not read users.
	HideUserActors bool
	Limit          int
}

func (s *Store) filtered(ctx context.Context, filter AuditFilter) *gorm.DB {
	query := s.db.WithContext(ctx).Model(&model.AuditLog{})

	if term := strings.TrimSpace(filter.Search); term != "" {
		// Each column is matched on its own so the trigram index over the
		// four (idx_audit_logs_search) serves every arm of the OR.
		like := "%" + likeEscaper.Replace(term) + "%"
		actor := "actor_email ILIKE @like"
		if filter.HideUserActors {
			actor = "(actor_email ILIKE @like AND NOT " + byUser + ")"
		}

		query = query.Where(
			actor+" OR action ILIKE @like OR ip ILIKE @like OR target_id ILIKE @like",
			map[string]any{"like": like},
		)
	}

	if len(filter.Actions) > 0 {
		query = query.Where("action IN ?", filter.Actions)
	}

	if filter.Actor != "" {
		query = query.Where("actor_email = ?", filter.Actor)
		if filter.HideUserActors {
			query = query.Where("NOT " + byUser)
		}
	}

	if len(filter.ActorTypes) > 0 {
		var arms []string
		for _, kind := range filter.ActorTypes {
			switch kind {
			case ActorAdmin:
				arms = append(arms, byAdmin)
			case ActorUser:
				arms = append(arms, byUser)
			case ActorSystem:
				arms = append(arms, bySystem)
			}
		}
		if len(arms) > 0 {
			query = query.Where("(" + strings.Join(arms, " OR ") + ")")
		}
	}

	if len(filter.TargetTypes) > 0 {
		query = query.Where("target_type IN ?", filter.TargetTypes)
	}

	if filter.IP != "" {
		query = query.Where("ip = ?", filter.IP)
	}

	if !filter.From.IsZero() {
		query = query.Where("created_at >= ?", filter.From)
	}
	if !filter.To.IsZero() {
		query = query.Where("created_at < ?", filter.To)
	}

	return query
}

func (s *Store) AuditQuery(ctx context.Context, filter AuditFilter) ([]model.AuditLog, *AuditCursor, error) {
	query := s.filtered(ctx, filter)

	if filter.Before != nil {
		query = query.Where("(created_at, id) < (?, ?)", filter.Before.At, filter.Before.ID)
	}

	var events []model.AuditLog
	err := query.Order("created_at DESC, id DESC").Limit(filter.Limit + 1).Find(&events).Error
	if err != nil {
		return nil, nil, err
	}

	if len(events) <= filter.Limit {
		return events, nil, nil
	}

	events = events[:filter.Limit]
	last := events[len(events)-1]

	return events, &AuditCursor{At: last.CreatedAt, ID: last.ID}, nil
}

func (s *Store) AuditCount(ctx context.Context, filter AuditFilter, limit int) (count int64, capped bool, err error) {
	sub := s.filtered(ctx, filter).Select("1").Limit(limit + 1)

	err = s.db.WithContext(ctx).Table("(?) AS matched", sub).Count(&count).Error
	if err != nil {
		return 0, false, err
	}
	if count > int64(limit) {
		return int64(limit), true, nil
	}
	return count, false, nil
}

const (
	actionLogin            = "admin.login"
	actionLoginFailed      = "admin.login_failed"
	actionLoginBlocked     = "admin.login_blocked"
	actionUserLogin        = "user.login"
	actionUserLoginFailed  = "user.login_failed"
	actionUserLoginBlocked = "user.login_blocked"
)

type Counts struct {
	Users               int64 `json:"users"`
	ActiveUsers         int64 `json:"active_users"`
	NewUsers            int64 `json:"new_users"`
	Applications        int64 `json:"applications"`
	EnabledApplications int64 `json:"enabled_applications"`
	APIs                int64 `json:"apis"`
	APIScopes           int64 `json:"api_scopes"`
	UserRoles           int64 `json:"user_roles"`
	Admins              int64 `json:"admins"`
	LockedAdmins        int64 `json:"locked_admins"`
	ActiveSessions      int64 `json:"active_sessions"`
	// SignedIn counts the people with a live session, LiveSessions those
	// sessions: one person may be signed in on several browsers.
	SignedIn     int64 `json:"signed_in"`
	LiveSessions int64 `json:"live_sessions"`
	BlockedUsers int64 `json:"blocked_users"`
	// DeletingUsers are the accounts waiting out their deletion week.
	DeletingUsers int64 `json:"deleting_users"`
}

func (s *Store) Counts(ctx context.Context, now, since time.Time) (Counts, error) {
	var counts Counts

	err := s.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM users) AS users,
			(SELECT COUNT(*) FROM users WHERE is_active AND NOT is_blocked) AS active_users,
			(SELECT COUNT(*) FROM users WHERE created_at >= @since) AS new_users,
			(SELECT COUNT(*) FROM applications) AS applications,
			(SELECT COUNT(*) FROM applications WHERE is_enabled) AS enabled_applications,
			(SELECT COUNT(*) FROM apis) AS apis,
			(SELECT COUNT(*) FROM api_scopes) AS api_scopes,
			(SELECT COUNT(*) FROM user_roles) AS user_roles,
			(SELECT COUNT(*) FROM admins) AS admins,
			(SELECT COUNT(*) FROM sign_in_throttles
				WHERE key LIKE 'admin:%' AND blocked_until > @now) AS locked_admins,
			(SELECT COUNT(*) FROM admin_sessions
				WHERE revoked_at IS NULL AND expires_at > @now) AS active_sessions,
			(SELECT COUNT(DISTINCT user_id) FROM user_sessions
				WHERE revoked_at IS NULL AND expires_at > @now) AS signed_in,
			(SELECT COUNT(*) FROM user_sessions
				WHERE revoked_at IS NULL AND expires_at > @now) AS live_sessions,
			(SELECT COUNT(*) FROM users WHERE is_blocked) AS blocked_users,
			(SELECT COUNT(*) FROM users WHERE delete_after IS NOT NULL) AS deleting_users`,
		map[string]any{"now": now, "since": since},
	).Scan(&counts).Error

	return counts, err
}

type SignIns struct {
	Since     time.Time `json:"since"`
	Succeeded int64     `json:"succeeded"`
	Failed    int64     `json:"failed"`
	Blocked   int64     `json:"blocked"`
}

func (s *Store) SignInsBetween(ctx context.Context, since, until time.Time) (SignIns, error) {
	var out SignIns

	upTo := ""
	if !until.IsZero() {
		upTo = " AND created_at < @until"
	}

	err := s.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE action IN (@login, @user_login)) AS succeeded,
			COUNT(*) FILTER (WHERE action IN (@failed, @user_failed)) AS failed,
			COUNT(*) FILTER (WHERE action IN (@blocked, @user_blocked)) AS blocked
		FROM audit_logs
		WHERE created_at >= @since`+upTo+` AND action IN (
			@login, @failed, @blocked, @user_login, @user_failed, @user_blocked
		)`,
		map[string]any{
			"since": since, "until": until, "login": actionLogin, "failed": actionLoginFailed, "blocked": actionLoginBlocked,
			"user_login": actionUserLogin, "user_failed": actionUserLoginFailed, "user_blocked": actionUserLoginBlocked,
		},
	).Scan(&out).Error

	out.Since = since

	return out, err
}

type Previous struct {
	Since    time.Time `json:"since"`
	NewUsers int64     `json:"new_users"`
	SignIns  SignIns   `json:"sign_ins"`
}

type OverviewNumbers struct {
	Counts    Counts        `json:"counts"`
	SignIns   SignIns       `json:"sign_ins"`
	Previous  Previous      `json:"previous"`
	Daily     []DayCount    `json:"daily"`
	TopActors []ActorCount  `json:"top_actors"`
	Methods   SignInMethods `json:"methods"`
}

func (s *Store) OverviewNumbers(ctx context.Context, now time.Time, days, actors int) (OverviewNumbers, error) {
	field := "days:" + strconv.Itoa(days) + ":actors:" + strconv.Itoa(actors)

	return cachedFor(ctx, s, cache.Overview, field, cache.OverviewTTL, func() (OverviewNumbers, error) {
		// Whole days, as the chart draws them: from midnight of the first
		// day shown, in the database's time zone, so a number and the
		// entries the panel opens behind it count the same rows.
		var since time.Time
		err := s.db.WithContext(ctx).Raw(
			`SELECT date_trunc('day', CAST(@now AS timestamptz)) - make_interval(days => @back)`,
			map[string]any{"now": now, "back": days - 1},
		).Scan(&since).Error
		if err != nil {
			return OverviewNumbers{}, err
		}
		before := since.AddDate(0, 0, -days)

		out := OverviewNumbers{Previous: Previous{Since: before}}

		group, groupCtx := errgroup.WithContext(ctx)
		group.Go(func() (err error) { out.Counts, err = s.Counts(groupCtx, now, since); return })
		group.Go(func() (err error) { out.SignIns, err = s.SignInsBetween(groupCtx, since, time.Time{}); return })
		group.Go(func() (err error) {
			out.Previous.SignIns, err = s.SignInsBetween(groupCtx, before, since)
			return
		})
		group.Go(func() (err error) {
			out.Previous.NewUsers, err = s.newUsersBetween(groupCtx, before, since)
			return
		})
		group.Go(func() (err error) { out.Daily, err = s.DailyActivity(groupCtx, now, days); return })
		group.Go(func() (err error) { out.TopActors, err = s.TopActors(groupCtx, since, actors); return })
		group.Go(func() (err error) { out.Methods, err = s.SignInMethodsSince(groupCtx, since); return })

		return out, group.Wait()
	})
}

func (s *Store) newUsersBetween(ctx context.Context, since, until time.Time) (int64, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&model.User{}).
		Where("created_at >= ? AND created_at < ?", since, until).Count(&count).Error
	return count, err
}

type DayCount struct {
	Day    string `json:"day"`
	Events int64  `json:"events"`
	// Failures are the sign-ins refused that day, wrong passwords and
	// blocked accounts together; SignIns those let in.
	Failures int64 `json:"failures"`
	SignIns  int64 `json:"sign_ins"`
	NewUsers int64 `json:"new_users"`
}

func (s *Store) DailyActivity(ctx context.Context, now time.Time, days int) ([]DayCount, error) {
	out := []DayCount{}

	err := s.db.WithContext(ctx).Raw(`
		WITH activity AS (
			SELECT
				date_trunc('day', created_at) AS day,
				COUNT(*) AS events,
				COUNT(*) FILTER (WHERE action IN (@failed, @blocked, @user_failed, @user_blocked)) AS failures,
				COUNT(*) FILTER (WHERE action IN (@login, @user_login)) AS sign_ins
			FROM audit_logs
			WHERE created_at >= date_trunc('day', CAST(@now AS timestamptz)) - make_interval(days => @back)
				AND created_at < date_trunc('day', CAST(@now AS timestamptz)) + interval '1 day'
			GROUP BY date_trunc('day', created_at)
		), joined AS (
			SELECT date_trunc('day', created_at) AS day, COUNT(*) AS new_users
			FROM users
			WHERE created_at >= date_trunc('day', CAST(@now AS timestamptz)) - make_interval(days => @back)
				AND created_at < date_trunc('day', CAST(@now AS timestamptz)) + interval '1 day'
			GROUP BY date_trunc('day', created_at)
		)
		SELECT
			to_char(d.day, 'YYYY-MM-DD') AS day,
			COALESCE(a.events, 0) AS events,
			COALESCE(a.failures, 0) AS failures,
			COALESCE(a.sign_ins, 0) AS sign_ins,
			COALESCE(j.new_users, 0) AS new_users
		FROM generate_series(
			date_trunc('day', CAST(@now AS timestamptz)) - make_interval(days => @back),
			date_trunc('day', CAST(@now AS timestamptz)),
			interval '1 day'
		) AS d(day)
		LEFT JOIN activity a ON a.day = d.day
		LEFT JOIN joined j ON j.day = d.day
		ORDER BY d.day`,
		map[string]any{
			"now": now, "back": days - 1, "failed": actionLoginFailed, "blocked": actionLoginBlocked,
			"user_failed": actionUserLoginFailed, "user_blocked": actionUserLoginBlocked,
			"login": actionLogin, "user_login": actionUserLogin,
		},
	).Scan(&out).Error

	return out, err
}

// MethodCount is how many people signed in one way: Method is a
// model.SignInBy… name, empty for sign-ins recorded before the way was kept;
// Provider is the social provider's slug for that way, and Name its name
// while it is still configured.
type MethodCount struct {
	Method   string `json:"method"`
	Provider string `json:"provider"`
	Name     string `json:"name"`
	SignIns  int64  `json:"sign_ins"`
}

type SignInMethods struct {
	Ways []MethodCount `json:"ways"`
	// TwoStep counts the sign-ins that met a second factor.
	TwoStep int64 `json:"two_step"`
}

func (s *Store) SignInMethodsSince(ctx context.Context, since time.Time) (SignInMethods, error) {
	out := SignInMethods{Ways: []MethodCount{}}

	err := s.db.WithContext(ctx).Raw(`
		SELECT ways.method, ways.provider, COALESCE(providers.name, '') AS name, ways.sign_ins
		FROM (
			SELECT
				COALESCE(metadata->>'method', '') AS method,
				COALESCE(metadata->>'provider', '') AS provider,
				COUNT(*) AS sign_ins
			FROM audit_logs
			WHERE created_at >= @since AND action = @user_login
			GROUP BY 1, 2
		) AS ways
		LEFT JOIN social_providers AS providers ON ways.provider <> '' AND providers.slug = ways.provider
		ORDER BY ways.sign_ins DESC, ways.method, ways.provider`,
		map[string]any{"since": since, "user_login": actionUserLogin},
	).Scan(&out.Ways).Error
	if err != nil {
		return out, err
	}

	err = s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM audit_logs
		WHERE created_at >= @since AND action = @user_login AND metadata->>'two_step' = 'true'`,
		map[string]any{"since": since, "user_login": actionUserLogin},
	).Scan(&out.TwoStep).Error

	return out, err
}

type ActorCount struct {
	Actor  string `json:"actor"`
	Events int64  `json:"events"`
}

func (s *Store) TopActors(ctx context.Context, since time.Time, limit int) ([]ActorCount, error) {
	// Empty rather than nil: a week with no changes is an empty list in the
	// JSON, which the panel can count, and not null, which it cannot.
	out := []ActorCount{}

	err := s.db.WithContext(ctx).Raw(`
		SELECT actor_email AS actor, COUNT(*) AS events
		FROM audit_logs
		WHERE created_at >= @since AND actor_email <> '' AND action NOT LIKE 'admin.log%'
			AND admin_id IS NOT NULL
		GROUP BY actor_email
		ORDER BY events DESC, actor_email
		LIMIT @limit`,
		map[string]any{"since": since, "limit": limit},
	).Scan(&out).Error

	return out, err
}

type TargetName struct {
	Name          string
	ApplicationID *uuid.UUID
}

var targetTables = map[string]struct{ table, name, application string }{
	"user":            {table: "users", name: "email"},
	"user_field":      {table: "user_fields", name: "name"},
	"user_role":       {table: "user_roles", name: "name", application: "application_id"},
	"application":     {table: "applications", name: "name", application: "id"},
	"api":             {table: "apis", name: "name"},
	"admin_user":      {table: "admins", name: "username"},
	"admin_role":      {table: "admin_roles", name: "name"},
	"login_flow":      {table: "login_flows", name: "name"},
	"language":        {table: "languages", name: "name"},
	"sso_connection":  {table: "sso_connections", name: "name"},
	"social_provider": {table: "social_providers", name: "name"},
}

func (s *Store) TargetNames(ctx context.Context, targetType string, ids []string) (map[string]TargetName, error) {
	where, ok := targetTables[targetType]
	names := map[string]TargetName{}

	valid := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if parsed, err := uuid.Parse(id); err == nil {
			valid = append(valid, parsed)
		}
	}

	if !ok || len(valid) == 0 {
		return names, nil
	}

	application := "NULL::uuid"
	if where.application != "" {
		application = where.application
	}

	var rows []struct {
		ID            uuid.UUID
		Name          string
		ApplicationID *uuid.UUID
	}

	err := s.db.WithContext(ctx).
		Table(where.table).
		Select("id, "+where.name+" AS name, "+application+" AS application_id").
		Where("id IN ?", valid).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		names[row.ID.String()] = TargetName{Name: row.Name, ApplicationID: row.ApplicationID}
	}

	return names, nil
}
