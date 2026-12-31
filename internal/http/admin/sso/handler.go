// Package sso manages single sign-on connections to an organisation's own
// identity provider, over OIDC or SAML.
package sso

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/crypto/jose"
	"github.com/a1i6ek/iam/internal/federation"
	"github.com/a1i6ek/iam/internal/http/audit"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/session"
	"github.com/a1i6ek/iam/internal/http/validate"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

type Handler struct {
	store      *store.Store
	sealer     *jose.Sealer
	federation *federation.Service
	audit      audit.Recorder
	log        *slog.Logger
	issuer     string
}

type Deps struct {
	Store      *store.Store
	Sealer     *jose.Sealer
	Federation *federation.Service
	Audit      audit.Recorder
	Log        *slog.Logger
	Issuer     string // is IAM_ISSUER, which tokens name the server by
}

func New(deps Deps) *Handler {
	return &Handler{store: deps.Store, sealer: deps.Sealer, federation: deps.Federation, audit: deps.Audit, log: deps.Log, issuer: deps.Issuer}
}

func (h *Handler) List(c *gin.Context) {
	ctx := c.Request.Context()

	connections, err := h.store.SSOConnections(ctx)
	if err != nil {
		respond.Failure(c, h.log, err, "listing SSO connections failed")
		return
	}

	counts, err := h.store.SSOIdentityCounts(ctx)
	if err != nil {
		respond.Failure(c, h.log, err, "counting SSO identities failed")
		return
	}

	proofs, err := h.store.AllSSODomainVerifications(ctx)
	if err != nil {
		respond.Failure(c, h.log, err, "listing SSO connections' domains failed")
		return
	}

	out := listResponse{Connections: make([]connectionResponse, 0, len(connections))}
	for _, connection := range connections {
		out.Connections = append(out.Connections, newConnectionResponse(connection, proofs[connection.ID], counts[connection.ID], h.issuer))
	}

	c.JSON(http.StatusOK, out)
}

func (h *Handler) Get(c *gin.Context) {
	connection, ok := h.find(c)
	if !ok {
		return
	}

	h.answer(c, http.StatusOK, connection)
}

func (h *Handler) Create(c *gin.Context) {
	var req connectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	connection := &model.SSOConnection{
		CreateUsers:  true,
		SyncProfile:  true,
		NameIDFormat: model.SSONameIDEmail,
	}

	if err := req.applyTo(connection, h.sealer, true); err != nil {
		respond.Failure(c, h.log, err, "validating an SSO connection failed")
		return
	}

	if !h.fetchMetadata(c, connection, req.Metadata == nil) || !h.check(c, connection, nil) {
		return
	}

	if h.needsKey(connection) {
		if err := h.giveKey(connection); err != nil {
			respond.Failure(c, h.log, err, "making an SSO connection's key failed")
			return
		}
	}

	err := h.store.CreateSSOConnection(c.Request.Context(), connection)
	switch {
	case errors.Is(err, store.ErrSSODomainTaken):
		h.domainTaken(c, connection)
		return
	case errors.Is(err, store.ErrDuplicate):
		respond.Fail(c, slugTaken, "slug", connection.Slug)
		return
	case err != nil:
		respond.Failure(c, h.log, err, "creating an SSO connection failed")
		return
	}

	h.audit.RecordWith(c, "sso_connection.created", targetType, connection.ID.String(), map[string]any{
		"connection": connection.Name, "protocol": string(connection.Protocol),
	})

	h.answer(c, http.StatusCreated, connection)
}

func (h *Handler) Update(c *gin.Context) {
	connection, ok := h.find(c)
	if !ok {
		return
	}

	var req connectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	before := *connection
	provider := providerOf(connection)

	if err := req.applyTo(connection, h.sealer, false); err != nil {
		respond.Failure(c, h.log, err, "validating an SSO connection failed")
		return
	}

	refetch := req.Metadata == nil && connection.MetadataURL != before.MetadataURL
	if !h.fetchMetadata(c, connection, refetch) || !h.check(c, connection, &before) {
		return
	}

	if h.needsKey(connection) {
		if err := h.giveKey(connection); err != nil {
			respond.Failure(c, h.log, err, "making an SSO connection's key failed")
			return
		}
	}

	newProvider := providerOf(connection) != provider
	ended, err := h.store.SaveSSOConnection(c.Request.Context(), connection,
		store.SSOConnectionChange{NewProvider: newProvider, EndSessions: req.EndSessions}, time.Now())
	if errors.Is(err, store.ErrSSODomainTaken) {
		h.domainTaken(c, connection)
		return
	}
	if err != nil {
		respond.Failure(c, h.log, err, "updating an SSO connection failed")
		return
	}

	h.audit.RecordWith(c, "sso_connection.updated", targetType, connection.ID.String(), map[string]any{
		"connection": connection.Name, "is_enabled": connection.IsEnabled, "enforce_domains": connection.EnforceDomains,
		"new_provider": newProvider,
	})
	if req.EndSessions {
		h.audit.RecordWith(c, "sso_connection.sessions_ended", targetType, connection.ID.String(), map[string]any{
			"connection": connection.Name, "sessions": ended,
		})
	}

	h.answer(c, http.StatusOK, connection)
}

func (h *Handler) RefreshMetadata(c *gin.Context) {
	connection, ok := h.find(c)
	if !ok {
		return
	}

	if connection.Protocol != model.SSOProtocolSAML || connection.MetadataURL == "" {
		respond.Fail(c, metadataInvalid, "reason", "this connection has no metadata address to read")
		return
	}

	provider := providerOf(connection)
	if !h.fetchMetadata(c, connection, true) {
		return
	}

	newProvider := providerOf(connection) != provider
	_, err := h.store.SaveSSOConnection(c.Request.Context(), connection, store.SSOConnectionChange{NewProvider: newProvider}, time.Now())
	if err != nil {
		respond.Failure(c, h.log, err, "saving refreshed SSO metadata failed")
		return
	}

	h.audit.RecordWith(c, "sso_connection.updated", targetType, connection.ID.String(), map[string]any{
		"connection": connection.Name, "metadata": "refreshed", "new_provider": newProvider,
	})

	h.answer(c, http.StatusOK, connection)
}

func (h *Handler) Delete(c *gin.Context) {
	connection, ok := h.find(c)
	if !ok {
		return
	}

	ended, err := h.store.DeleteSSOConnection(c.Request.Context(), connection, time.Now())
	if err != nil {
		respond.Failure(c, h.log, err, "deleting an SSO connection failed")
		return
	}

	h.audit.RecordWith(c, "sso_connection.deleted", targetType, connection.ID.String(), map[string]any{
		"connection": connection.Name, "sessions": ended,
	})

	c.Status(http.StatusNoContent)
}

func (h *Handler) Test(c *gin.Context) {
	var req testRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := validate.Struct(req); err != nil {
		respond.Failure(c, h.log, err, "validating an SSO test failed")
		return
	}

	ctx := c.Request.Context()

	if req.Protocol == string(model.SSOProtocolOIDC) {
		document, err := h.federation.Discover(ctx, req.Issuer)
		if err != nil {
			respond.Fail(c, discoveryFailed, "reason", err.Error())
			return
		}

		c.JSON(http.StatusOK, testResponse{
			Issuer:                document.Issuer,
			AuthorizationEndpoint: document.AuthorizationEndpoint,
			TokenEndpoint:         document.TokenEndpoint,
			JWKSURI:               document.JWKSURI,
			UnsupportedScopes:     unsupportedScopes(req.Scopes, document.ScopesSupported),
		})
		return
	}

	metadata := req.Metadata
	if metadata == "" && req.MetadataURL != "" {
		fetched, err := h.federation.FetchSAMLMetadata(ctx, req.MetadataURL)
		if err != nil {
			respond.Fail(c, metadataInvalid, "reason", err.Error())
			return
		}
		metadata = fetched
	}

	descriptor, err := federation.ParseSAMLMetadata([]byte(metadata))
	if err != nil {
		respond.Fail(c, metadataInvalid, "reason", err.Error())
		return
	}

	c.JSON(http.StatusOK, testResponse{IdentityProvider: describeIdentityProvider(descriptor), Metadata: metadata})
}

func (h *Handler) fetchMetadata(c *gin.Context, connection *model.SSOConnection, fetch bool) bool {
	if connection.Protocol != model.SSOProtocolSAML || connection.MetadataURL == "" || !fetch {
		return true
	}

	metadata, err := h.federation.FetchSAMLMetadata(c.Request.Context(), connection.MetadataURL)
	if err != nil {
		respond.Fail(c, metadataInvalid, "reason", err.Error())
		return false
	}
	connection.Metadata = metadata
	now := time.Now()
	connection.MetadataCheckedAt, connection.MetadataError = &now, ""

	return true
}

// check holds a connection to what is stored besides it. before is it as it
// was, nil for a new one: what it already had is not asked about again, so an
// administrator who may not give a role can still save the rest.
func (h *Handler) check(c *gin.Context, connection, before *model.SSOConnection) bool {
	if connection.Protocol == model.SSOProtocolSAML {
		if _, err := federation.ParseSAMLMetadata([]byte(connection.Metadata)); err != nil {
			respond.Fail(c, metadataInvalid, "reason", err.Error())
			return false
		}
	}
	if before == nil {
		before = &model.SSOConnection{}
	}

	err := h.checkDomains(c, connection)
	if err == nil {
		err = h.checkRoles(c, connection.RoleMappings.Roles(), before.RoleMappings.Roles())
	}
	if err == nil {
		err = h.checkApplications(c, connection.Applications, before.Applications)
	}
	if err != nil {
		respond.Failure(c, h.log, err, "checking an SSO connection failed")
		return false
	}

	return true
}

func (h *Handler) checkDomains(c *gin.Context, connection *model.SSOConnection) error {
	ctx := c.Request.Context()

	taken, err := h.store.SSODomainsTaken(ctx, connection.Domains, connection.ID)
	if err != nil {
		return err
	}
	if len(taken) > 0 {
		return domainTaken.With("domain", taken[0])
	}
	if !connection.EnforceDomains {
		return nil
	}

	// Required of nobody until a domain is proved, so saying it is would be
	// showing a protection that is not there.
	proofs, err := h.store.SSODomainVerifications(ctx, connection.ID)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(proofs, func(proof model.SSODomainVerification) bool {
		return proof.Proved() && slices.Contains(connection.Domains, proof.Domain)
	}) {
		return enforceUnproved.Fault(nil)
	}

	return nil
}

// checkRoles holds a newly mapped role to what giving it to a person by hand
// asks: a mapping hands it to whoever the provider puts in the group.
func (h *Handler) checkRoles(c *gin.Context, roles, before []uuid.UUID) error {
	graph, err := h.store.RoleGraph(c.Request.Context())
	if err != nil {
		return err
	}

	for _, id := range roles {
		if slices.Contains(before, id) {
			continue
		}

		role, ok := graph[id]
		switch {
		case !ok || !session.SeesRole(c, role):
			return roleUnknown.Fault(nil)
		case !session.AllowedScope(c, model.PermRoleAssignmentsWrite, role.ApplicationID):
			return roleForbidden.With("role", role.Name)
		case !graph.SSOMayGive(id):
			return roleExcluded.With("role", role.Name)
		}
	}

	return nil
}

func (h *Handler) checkApplications(c *gin.Context, applications, before []uuid.UUID) error {
	for _, id := range applications {
		if slices.Contains(before, id) {
			continue
		}
		if _, err := h.store.Application(c.Request.Context(), id); errors.Is(err, store.ErrNotFound) {
			return appUnknown.Fault(nil)
		} else if err != nil {
			return err
		}
	}

	return nil
}

func (h *Handler) domainTaken(c *gin.Context, connection *model.SSOConnection) {
	taken, err := h.store.SSODomainsTaken(c.Request.Context(), connection.Domains, connection.ID)
	if err != nil {
		respond.Failure(c, h.log, err, "checking SSO domains failed")
		return
	}
	domain := ""
	if len(taken) > 0 {
		domain = taken[0]
	}
	respond.Fail(c, domainTaken, "domain", domain)
}

func (h *Handler) needsKey(connection *model.SSOConnection) bool {
	return len(connection.SPKey) == 0 && (connection.Protocol == model.SSOProtocolSAML ||
		connection.ClientAuth == model.SSOClientPrivateKey)
}

// giveKey makes a connection's signing key and a ten-year self-signed
// certificate; it is trusted by being handed to the provider, so expiry only
// causes outages.
func (h *Handler) giveKey(connection *model.SSOConnection) error {
	key, err := jose.Generate(jose.RS256)
	if err != nil {
		return err
	}

	certificate, err := jose.SelfSigned(key, connection.EntityID(h.issuer), 10*365*24*time.Hour)
	if err != nil {
		return err
	}

	sealed, err := h.sealer.Seal(connection.SPKeyWhere(), key)
	if err != nil {
		return err
	}

	connection.SPKey, connection.SPCertificate = sealed, certificate

	return nil
}

func (h *Handler) CheckDomain(c *gin.Context) {
	connection, ok := h.find(c)
	if !ok {
		return
	}

	domain := model.NormalizeDomain(c.Param("domain"))
	verification, err := h.federation.CheckSSODomain(c.Request.Context(), connection.ID, domain)
	if errors.Is(err, federation.ErrSSODomainUnknown) {
		respond.Fail(c, domainUnknown)
		return
	}
	if err != nil {
		respond.Failure(c, h.log, err, "checking an SSO connection's domain failed")
		return
	}

	h.audit.RecordWith(c, "sso_connection.domain_checked", targetType, connection.ID.String(), map[string]any{
		"connection": connection.Name, "domain": domain, "proved": verification.Proved(),
	})

	c.JSON(http.StatusOK, domainResponse{Domain: newDomainProof(*verification)})
}

func (h *Handler) find(c *gin.Context) (*model.SSOConnection, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respond.Fail(c, connectionAbsent)
		return nil, false
	}

	connection, err := h.store.SSOConnection(c.Request.Context(), id)
	switch {
	case errors.Is(err, store.ErrNotFound):
		respond.Fail(c, connectionAbsent)
		return nil, false
	case err != nil:
		respond.Failure(c, h.log, err, "loading an SSO connection failed")
		return nil, false
	}

	return connection, true
}

func (h *Handler) answer(c *gin.Context, status int, connection *model.SSOConnection) {
	ctx := c.Request.Context()

	counts, err := h.store.SSOIdentityCounts(ctx)
	if err != nil {
		respond.Failure(c, h.log, err, "counting SSO identities failed")
		return
	}
	proofs, err := h.store.SSODomainVerifications(ctx, connection.ID)
	if err != nil {
		respond.Failure(c, h.log, err, "listing an SSO connection's domains failed")
		return
	}

	c.JSON(status, response{Connection: newConnectionResponse(*connection, proofs, counts[connection.ID], h.issuer)})
}
