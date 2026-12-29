// Package applications manages OAuth applications: their settings, secrets and
// API access, and a preview of the tokens they would get.
package applications

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/crypto/jose"
	"github.com/a1i6ek/iam/internal/http/audit"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/session"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

type Handler struct {
	store  *store.Store
	sealer *jose.Sealer
	audit  audit.Recorder
	log    *slog.Logger

	issuer string
}

type Deps struct {
	Store  *store.Store
	Sealer *jose.Sealer
	Audit  audit.Recorder
	Log    *slog.Logger
	Issuer string // is IAM_ISSUER, which tokens name the server by
}

func New(deps Deps) *Handler {
	return &Handler{store: deps.Store, sealer: deps.Sealer, audit: deps.Audit, log: deps.Log, issuer: deps.Issuer}
}

func (h *Handler) List(c *gin.Context) {
	ctx := c.Request.Context()

	query := listQuery(c)
	query.Only = session.Reach(c, model.PermApplicationsRead)

	apps, total, err := h.store.Applications(ctx, query)
	if err != nil {
		respond.Failure(c, h.log, err, "listing applications failed")
		return
	}

	counts, err := h.store.ApplicationRoleCounts(ctx)
	if err != nil {
		respond.Failure(c, h.log, err, "counting application roles failed")
		return
	}

	c.JSON(http.StatusOK, newPageResponse(apps, counts, total, query, h.issuer))
}

func (h *Handler) Get(c *gin.Context) {
	app, ok := h.find(c, model.PermApplicationsRead)
	if !ok {
		return
	}

	c.JSON(http.StatusOK, gin.H{"application": h.withCount(c, app)})
}

const maxLogoutDeliveries = 100

func (h *Handler) LogoutDeliveries(c *gin.Context) {
	app, ok := h.find(c, model.PermApplicationsRead)
	if !ok {
		return
	}

	deliveries, err := h.store.LogoutDeliveries(c.Request.Context(), app.ID, maxLogoutDeliveries)
	if err != nil {
		respond.Failure(c, h.log, err, "listing the application's logout notices failed")
		return
	}
	c.JSON(http.StatusOK, newLogoutDeliveriesResponse(deliveries))
}

// Create registers an application. A confidential client is given its secret
// here, in the answer, and never again: only its hash is kept.
func (h *Handler) Create(c *gin.Context) {
	var req applicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	made := model.NewApplication(model.Profile(strings.TrimSpace(req.Profile)))
	app := &made
	if err := req.sealPlayKey(h.sealer, app); err != nil {
		respond.Failure(c, h.log, err, "sealing an application's Play Integrity key failed")
		return
	}
	if err := req.applyTo(app, true); err != nil {
		respond.Failure(c, h.log, err, "checking an application failed")
		return
	}

	clientID, err := model.NewClientID()
	if err != nil {
		respond.Failure(c, h.log, err, "making a client id failed")
		return
	}
	app.ClientID = clientID

	secret, err := issueIfNeeded(app)
	if err != nil {
		respond.Failure(c, h.log, err, "making a client secret failed")
		return
	}

	if err := h.store.CreateApplication(c.Request.Context(), app); err != nil {
		respond.Failure(c, h.log, err, "creating application failed")
		return
	}

	h.audit.Record(c, "application.created", targetType, app.ID.String())

	c.JSON(http.StatusCreated, newSecretResponse(h.withCount(c, app), secret))
}

func (h *Handler) Update(c *gin.Context) {
	app, ok := h.find(c, model.PermApplicationsWrite)
	if !ok {
		return
	}
	if !h.changeable(c, app) {
		return
	}

	var req applicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	if req.Profile != "" && model.Profile(req.Profile) != app.Profile {
		respond.Fail(c, profileFixed)
		return
	}

	before := *app
	if err := req.sealPlayKey(h.sealer, app); err != nil {
		respond.Failure(c, h.log, err, "sealing an application's Play Integrity key failed")
		return
	}
	if err := req.applyTo(app, false); err != nil {
		respond.Failure(c, h.log, err, "checking an application failed")
		return
	}

	secret, err := issueIfNeeded(app)
	if err != nil {
		respond.Failure(c, h.log, err, "making a client secret failed")
		return
	}

	if err := h.store.SaveApplication(c.Request.Context(), &before, app); err != nil {
		respond.Failure(c, h.log, err, "updating application failed")
		return
	}

	h.audit.Record(c, "application.updated", targetType, app.ID.String())
	// A change of credential is recorded as one: who can now authenticate as
	// the application has changed.
	if before.TokenAuthMethod != app.TokenAuthMethod {
		h.audit.RecordWith(c, "application.auth_method_changed", targetType, app.ID.String(),
			map[string]any{"from": string(before.TokenAuthMethod), "to": string(app.TokenAuthMethod)})
	}
	// Keys dropped with a switch to a secret are that switch, not a change of keys.
	if app.TokenAuthMethod == model.AuthPrivateKeyJWT && !before.SameKeys(*app) {
		h.audit.RecordWith(c, "application.keys_replaced", targetType, app.ID.String(),
			map[string]any{"keys": len(app.JWKS), "jwks_uri": app.JWKSURI != ""})
	}

	c.JSON(http.StatusOK, newSecretResponse(h.withCount(c, app), secret))
}

const maxLogEntries = 100

func (h *Handler) Logs(c *gin.Context) {
	app, ok := h.find(c, model.PermApplicationsRead)
	if !ok {
		return
	}

	events, err := h.store.ApplicationAuditLog(c.Request.Context(), app.ID, maxLogEntries)
	if err != nil {
		respond.Failure(c, h.log, err, "reading the application's log failed")
		return
	}

	c.JSON(http.StatusOK, newLogResponse(events))
}

func (h *Handler) Delete(c *gin.Context) {
	app, ok := h.find(c, model.PermApplicationsWrite)
	if !ok {
		return
	}

	// The server makes admin-cli and the account app's client again on its
	// next start, so deleting one would only lose its access; turning it off
	// is how to stop it.
	if app.IsBuiltIn() {
		respond.Fail(c, systemApplication)
		return
	}
	// Deleting an application the admin API trusts cuts it off as revoking
	// its access would, so it is as much a super admin's alone.
	if !h.changeable(c, app) {
		return
	}

	if err := h.store.DeleteApplication(c.Request.Context(), app); err != nil {
		respond.Failure(c, h.log, err, "deleting application failed")
		return
	}

	h.audit.Record(c, "application.deleted", targetType, app.ID.String())

	c.Status(http.StatusNoContent)
}

var systemApplication = respond.Define(http.StatusConflict, "system_application", respond.Admin)

// changeable reports whether the administrator may change this application,
// rotate its secret or delete it, answering the request when not. For an application the
// admin API trusts, its secret carries every permission a super admin granted
// it, so only a super admin may change it.
func (h *Handler) changeable(c *gin.Context, app *model.Application) bool {
	if session.Admin(c).IsSuperAdmin() {
		return true
	}

	audience, err := h.store.AudienceFor(c.Request.Context(), app.ID, brand.AdminAPIIdentifier)
	if err != nil {
		// The admin API is made at startup, so not finding it is as much a
		// fault as any other — and the safe answer to a fault is no.
		respond.Failure(c, h.log, err, "checking an application's access to the admin API failed")
		return false
	}
	if audience.Authorized {
		respond.Fail(c, systemApplicationChange)
		return false
	}

	return true
}

var systemApplicationChange = respond.Define(http.StatusForbidden, "system_application_change", respond.Admin)

func (h *Handler) withCount(c *gin.Context, app *model.Application) applicationResponse {
	counts, err := h.store.ApplicationRoleCounts(c.Request.Context())
	if err != nil {
		h.log.Error("counting application roles failed", "error", err)
	}

	return newApplicationResponse(*app, counts[app.ID], h.issuer)
}

func (h *Handler) find(c *gin.Context, permission string) (*model.Application, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respond.Fail(c, respond.ApplicationNotFound)
		return nil, false
	}

	if !session.Allowed(c, model.PermApplicationsRead, id) {
		respond.Fail(c, respond.ApplicationNotFound)
		return nil, false
	}

	if !session.Allowed(c, permission, id) {
		respond.Failure(c, h.log, respond.Forbidden, "")
		return nil, false
	}

	app, err := h.store.Application(c.Request.Context(), id)

	switch {
	case errors.Is(err, store.ErrNotFound):
		respond.Fail(c, respond.ApplicationNotFound)
		return nil, false
	case err != nil:
		respond.Failure(c, h.log, err, "loading application failed")
		return nil, false
	}

	return app, true
}

func (h *Handler) CreateStarter(c *gin.Context) {
	var req starterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	set, err := req.build()
	if err != nil {
		respond.Failure(c, h.log, err, "checking the quick setup failed")
		return
	}

	secret, err := issueIfNeeded(set.website)
	if err != nil {
		respond.Failure(c, h.log, err, "making a client secret failed")
		return
	}

	if err := h.store.CreateStarterSet(c.Request.Context(), set.api, []*model.Application{set.website, set.mobile}); err != nil {
		respond.Taken(c, h.log, err, starterAPITaken, "the quick setup failed")
		return
	}

	h.audit.Record(c, "api.created", "api", set.api.ID.String())
	for _, app := range []*model.Application{set.website, set.mobile} {
		h.audit.Record(c, "application.created", targetType, app.ID.String())
		h.audit.RecordWith(c, "application.api_authorized", targetType, app.ID.String(), apiMetadata(app, set.api))
	}

	c.JSON(http.StatusCreated, starterResponse{
		API:           starterAPI{ID: set.api.ID, Name: set.api.Name, Identifier: set.api.Identifier},
		Website:       h.withCount(c, set.website),
		Mobile:        h.withCount(c, set.mobile),
		WebsiteSecret: secret,
	})
}
