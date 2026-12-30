// Package activity serves the activity log to the panel: the overview, the
// filtered log and its CSV export.
package activity

import (
	"encoding/csv"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/a1i6ek/iam/internal/http/query"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/session"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

const (
	dashboardEntries = 12
	topActors        = 5
	defaultDays      = 14

	defaultLimit = 50
	maxLimit     = 200

	exportLimit = 10000
	exportPage  = 500
)

var ranges = map[int]bool{7: true, 14: true, 30: true, 90: true}

type Handler struct {
	store *store.Store
	log   *slog.Logger
}

type Deps struct {
	Store *store.Store
	Log   *slog.Logger
}

func New(deps Deps) *Handler {
	return &Handler{store: deps.Store, log: deps.Log}
}

func (h *Handler) Overview(c *gin.Context) {
	ctx := c.Request.Context()

	days := query.Int(c, "days", defaultDays, 90)
	if !ranges[days] {
		days = defaultDays
	}

	var (
		numbers store.OverviewNumbers
		events  []model.AuditLog
	)

	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() (err error) {
		numbers, err = h.store.OverviewNumbers(groupCtx, time.Now(), days, topActors)
		return
	})
	group.Go(func() (err error) { events, err = h.store.AuditLog(groupCtx, dashboardEntries); return })

	if err := group.Wait(); err != nil {
		respond.Failure(c, h.log, err, "reading the overview failed")
		return
	}

	activity, err := h.describe(c, events)
	if err != nil {
		respond.Failure(c, h.log, err, "naming what the activity was about failed")
		return
	}

	c.JSON(http.StatusOK, overviewResponse{
		Days:      days,
		Counts:    numbers.Counts,
		SignIns:   numbers.SignIns,
		Previous:  numbers.Previous,
		Daily:     numbers.Daily,
		TopActors: numbers.TopActors,
		Methods:   numbers.Methods,
		Activity:  activity,
	})
}

func (h *Handler) Logs(c *gin.Context) {
	filter, err := parseFilter(c, query.Int(c, "limit", defaultLimit, maxLimit))
	if err != nil {
		respond.Failure(c, h.log, err, "reading the log filters failed")
		return
	}

	ctx := c.Request.Context()

	var (
		events []model.AuditLog
		next   *store.AuditCursor
		total  *int64
		capped bool
	)

	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() (err error) { events, next, err = h.store.AuditQuery(groupCtx, filter); return })
	if filter.Before == nil {
		group.Go(func() error {
			count, stopped, err := h.store.AuditCount(groupCtx, filter, countLimit)
			total, capped = &count, stopped
			return err
		})
	}
	if err := group.Wait(); err != nil {
		respond.Failure(c, h.log, err, "listing logs failed")
		return
	}

	described, err := h.describe(c, events)
	if err != nil {
		respond.Failure(c, h.log, err, "naming what the logs were about failed")
		return
	}

	c.JSON(http.StatusOK, logsResponse{
		Logs:   newLogResponses(events, described, func(event model.AuditLog) bool { return mayReadMetadata(c, event) }),
		Next:   formatCursor(next),
		Total:  total,
		Capped: capped,
	})
}

func mayReadMetadata(c *gin.Context, event model.AuditLog) bool {
	admin := session.Admin(c)
	if admin == nil {
		return false
	}
	if admin.IsSuperAdmin() {
		return true
	}
	if event.TargetType == "" {
		return false
	}

	// Applications and their roles are allowed per application, which only
	// the target's own row says; maySeeName is asked with the id the entry
	// names when it names one.
	name := store.TargetName{}
	if event.TargetType == "application" {
		if id, err := uuid.Parse(event.TargetID); err == nil {
			name.ApplicationID = &id
		}
	}
	if event.TargetType == "user_role" {
		return false
	}

	return maySeeName(c, event.TargetType, name)
}

func (h *Handler) Export(c *gin.Context) {
	filter, err := parseFilter(c, exportPage)
	if err != nil {
		respond.Failure(c, h.log, err, "reading the log filters failed")
		return
	}

	events, next, err := h.store.AuditQuery(c.Request.Context(), filter)
	if err != nil {
		respond.Failure(c, h.log, err, "exporting logs failed")
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition",
		`attachment; filename="activity-`+time.Now().Format("2006-01-02")+`.csv"`)

	out := csv.NewWriter(c.Writer)
	_ = out.Write([]string{"time", "actor", "action", "target_type", "target_id", "target", "detail", "ip", "user_agent"})

	for written := 0; ; {
		described, err := h.describe(c, events)
		if err != nil {
			h.log.Error("naming what the export was about failed", "error", err)
			break
		}

		for i, event := range events {
			if written == exportLimit {
				break
			}

			row := described[i]
			targetType, targetID, target := "", "", ""
			if row.Target != nil {
				targetType, targetID, target = row.Target.Type, row.Target.ID, row.Target.Name
			}

			_ = out.Write(csvSafe([]string{
				event.CreatedAt.UTC().Format(time.RFC3339), row.Actor, row.Action,
				targetType, targetID, target, row.Detail, row.IP, event.UserAgent,
			}))
			written++
		}

		out.Flush()
		if err := out.Error(); err != nil {
			h.log.Warn("the log export stopped: the client went away", "error", err)
			return
		}

		if next == nil || written == exportLimit {
			break
		}

		filter.Before = next
		if events, next, err = h.store.AuditQuery(c.Request.Context(), filter); err != nil {
			h.log.Error("exporting logs failed part way; the file is cut short", "error", err)
			break
		}
	}

	out.Flush()
}

// csvSafe prefixes cells a spreadsheet would read as a formula with a quote.
// User-Agent and email are attacker-controlled.
func csvSafe(row []string) []string {
	for i, cell := range row {
		if cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
			row[i] = "'" + cell
		}
	}

	return row
}

func (h *Handler) describe(c *gin.Context, events []model.AuditLog) ([]eventResponse, error) {
	ids := map[string][]string{}
	for _, event := range events {
		if event.TargetType != "" && event.TargetID != "" {
			ids[event.TargetType] = append(ids[event.TargetType], event.TargetID)
		}
	}

	names := map[string]map[string]store.TargetName{}
	for targetType, of := range ids {
		found, err := h.store.TargetNames(c.Request.Context(), targetType, of)
		if err != nil {
			return nil, err
		}
		names[targetType] = found
	}

	out := make([]eventResponse, 0, len(events))
	for _, event := range events {
		response := newEventResponse(event)

		if event.TargetType != "" {
			response.Target = &targetResponse{Type: event.TargetType, ID: event.TargetID}

			if name, ok := names[event.TargetType][event.TargetID]; ok && maySeeName(c, event.TargetType, name) {
				response.Target.Name = name.Name
			}
		}

		// What a user did at the sign-in pages is recorded under their own
		// address, which is only for administrators who may read users.
		if event.AdminID == nil && event.TargetType == "user" && !maySeeName(c, "user", store.TargetName{}) {
			response.Actor = "A user"
		}

		response.Detail = detail(c, event)
		out = append(out, response)
	}

	return out, nil
}

func maySeeName(c *gin.Context, targetType string, name store.TargetName) bool {
	admin := session.Admin(c)
	if admin == nil {
		return false
	}

	switch targetType {
	case "user", "user_field":
		return admin.HasPermission(model.PermUsersRead)
	case "application":
		return name.ApplicationID != nil && session.Allowed(c, model.PermApplicationsRead, *name.ApplicationID)
	case "user_role":
		return name.ApplicationID == nil || session.Allowed(c, model.PermApplicationsRead, *name.ApplicationID)
	case "api":
		return admin.HasPermission(model.PermAPIsRead)
	case "admin_user", "admin_role":
		return admin.IsSuperAdmin()
	case "organization":
		return admin.HasPermission(model.PermOrganizationRead)
	case "login_flow":
		return admin.HasPermission(model.PermLoginFlowsRead)
	case "language":
		return admin.HasPermission(model.PermLanguagesRead)
	case "sso_connection":
		return admin.HasPermission(model.PermSSORead)
	case "social_provider":
		return admin.HasPermission(model.PermSocialRead)
	default:
		return false
	}
}

func detail(c *gin.Context, event model.AuditLog) string {
	text := func(key string) string {
		value, _ := event.Metadata[key].(string)
		return value
	}

	list := func(key string) string {
		values, _ := event.Metadata[key].([]any)

		parts := make([]string, 0, len(values))
		for _, value := range values {
			if part, ok := value.(string); ok {
				parts = append(parts, part)
			}
		}

		return strings.Join(parts, ", ")
	}

	switch event.Action {
	case "admin.login_failed", "admin.login_blocked", "admin.mfa_failed", "user.login_failed", "user.login_blocked":
		return text("reason")
	case "user.refresh_token_replayed":
		return text("application")
	case "application.api_authorized", "application.api_revoked":
		if admin := session.Admin(c); admin != nil && admin.HasPermission(model.PermAPIsRead) {
			return text("api")
		}
	case "organization.updated":
		if admin := session.Admin(c); admin != nil && admin.HasPermission(model.PermOrganizationRead) {
			return list("fields")
		}
	case "sso_connection.sign_in_failed":
		if admin := session.Admin(c); admin != nil && admin.HasPermission(model.PermSSORead) {
			return text("step") + ": " + text("reason")
		}
	case "language.translated":
		if admin := session.Admin(c); admin != nil && admin.HasPermission(model.PermLanguagesRead) {
			return text("app")
		}
	}

	return ""
}
