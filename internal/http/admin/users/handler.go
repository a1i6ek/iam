// Package users manages user accounts, their roles and their linked social
// accounts.
package users

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/http/audit"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/session"
	"github.com/a1i6ek/iam/internal/http/validate"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

type Handler struct {
	store    *store.Store
	audit    audit.Recorder
	log      *slog.Logger
	breached func(ctx context.Context, password string) bool
}

type Deps struct {
	Store    *store.Store
	Audit    audit.Recorder
	Log      *slog.Logger
	Breached func(ctx context.Context, password string) bool // says whether a password is in a known breach
}

func New(deps Deps) *Handler {
	return &Handler{store: deps.Store, audit: deps.Audit, log: deps.Log, breached: deps.Breached}
}

func (h *Handler) List(c *gin.Context) {
	ctx := c.Request.Context()
	query := listQuery(c)

	// Filtering by a role says who holds it, which is the role's scope's
	// business: a role the administrator cannot see is not found.
	if query.Role != nil {
		role, err := h.store.UserRole(ctx, *query.Role)
		if errors.Is(err, store.ErrNotFound) || err == nil && !session.SeesRole(c, *role) {
			respond.Fail(c, respond.UserRoleNotFound)
			return
		}
		if err != nil {
			respond.Failure(c, h.log, err, "loading the role to filter by failed")
			return
		}
	}

	users, total, err := h.store.Users(ctx, query)
	if err != nil {
		respond.Failure(c, h.log, err, "listing users failed")
		return
	}

	for i := range users {
		visibleRoles(c, &users[i])
	}

	if err := h.fillSocialAccounts(c, pointersTo(users)...); err != nil {
		respond.Failure(c, h.log, err, "listing the providers users sign in with failed")
		return
	}

	if err := h.fillTwoStep(c, pointersTo(users)...); err != nil {
		respond.Failure(c, h.log, err, "reading users' two-step verification failed")
		return
	}

	c.JSON(http.StatusOK, newPageResponse(users, total, query))
}

func (h *Handler) Get(c *gin.Context) {
	user, ok := h.find(c)
	if !ok {
		return
	}

	visibleRoles(c, user)

	if err := h.fillSocialAccounts(c, user); err != nil {
		respond.Failure(c, h.log, err, "listing the providers this user signs in with failed")
		return
	}

	if err := h.fillTwoStep(c, user); err != nil {
		respond.Failure(c, h.log, err, "reading a user's two-step verification failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *Handler) ResetTwoStep(c *gin.Context) {
	user, ok := h.find(c)
	if !ok {
		return
	}

	removed, err := h.store.ResetTwoStep(c.Request.Context(), user.ID)
	if err != nil {
		respond.Failure(c, h.log, err, "resetting two-step verification failed")
		return
	}

	h.audit.RecordWith(c, "user.two_step_reset", targetType, user.ID.String(), map[string]any{
		"email": user.Identifier(), "factors": removed,
	})

	c.Status(http.StatusNoContent)
}

func (h *Handler) fillSocialAccounts(c *gin.Context, users ...*model.User) error {
	ids := make([]uuid.UUID, 0, len(users))
	for _, user := range users {
		ids = append(ids, user.ID)
	}

	accounts, err := h.store.SocialAccountsFor(c.Request.Context(), ids)
	if err != nil {
		return err
	}

	for _, user := range users {
		user.SocialAccounts = accounts[user.ID]
	}

	return nil
}

func (h *Handler) fillTwoStep(c *gin.Context, users ...*model.User) error {
	ids := make([]uuid.UUID, 0, len(users))
	for _, user := range users {
		ids = append(ids, user.ID)
	}

	with, err := h.store.UsersWithTwoStep(c.Request.Context(), ids)
	if err != nil {
		return err
	}

	for _, user := range users {
		user.TwoStepEnabled = with[user.ID]
	}

	return nil
}

func pointersTo(users []model.User) []*model.User {
	out := make([]*model.User, len(users))
	for i := range users {
		out[i] = &users[i]
	}

	return out
}

func (h *Handler) Disconnect(c *gin.Context) {
	user, ok := h.find(c)
	if !ok {
		return
	}

	id, err := uuid.Parse(c.Param("identity"))
	if err != nil {
		respond.Fail(c, identityAbsent)
		return
	}

	identity, err := h.store.SocialIdentityByID(c.Request.Context(), id)
	switch {
	case errors.Is(err, store.ErrNotFound) || err == nil && identity.UserID != user.ID:
		respond.Fail(c, identityAbsent)
		return
	case err != nil:
		respond.Failure(c, h.log, err, "loading the connection failed")
		return
	}

	err = h.store.DeleteSocialIdentity(c.Request.Context(), identity)
	switch {
	case errors.Is(err, store.ErrOnlyWayIn):
		respond.Fail(c, onlyWayIn)
		return
	case err != nil:
		respond.Failure(c, h.log, err, "disconnecting a provider failed")
		return
	}

	h.audit.RecordWith(c, "user.identity_disconnected", targetType, user.ID.String(), map[string]any{
		"email": user.Identifier(),
	})

	c.Status(http.StatusNoContent)
}

func (h *Handler) Create(c *gin.Context) {
	var req userRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	user, err := h.build(c, &req, nil)
	if err != nil {
		respond.Failure(c, h.log, err, "checking a user failed")
		return
	}

	if err := h.store.CreateUser(c.Request.Context(), user); err != nil {
		respond.Taken(c, h.log, err, emailTaken, "creating user failed")
		return
	}

	h.audit.Record(c, "user.created", targetType, user.ID.String())

	visibleRoles(c, user)

	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *Handler) Update(c *gin.Context) {
	user, ok := h.find(c)
	if !ok {
		return
	}
	before := *user

	var req userRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	if _, err := h.build(c, &req, user); err != nil {
		respond.Failure(c, h.log, err, "checking a user failed")
		return
	}

	// A new password usually answers a takeover, and a user turned off is
	// meant to be out: either way existing sessions and refresh tokens end,
	// so turning the user on again later brings none of them back.
	deactivated := before.IsActive && !user.IsActive
	signOut := req.Password != "" || deactivated

	sessions, tokens, err := h.store.UpdateUser(c.Request.Context(), &before, user, signOut, time.Now())
	if errors.Is(err, store.ErrNotFound) {
		respond.Fail(c, respond.UserNotFound)
		return
	}
	if err != nil {
		respond.Taken(c, h.log, err, emailTaken, "updating user failed")
		return
	}

	h.audit.Record(c, "user.updated", targetType, user.ID.String())

	if signOut {
		action := "user.password_changed"
		if deactivated {
			action = "user.deactivated"
		}
		h.audit.RecordWith(c, action, targetType, user.ID.String(), map[string]any{
			"sessions": sessions, "tokens": tokens,
		})
	}

	visibleRoles(c, user)

	if err := h.fillSocialAccounts(c, user); err != nil {
		respond.Failure(c, h.log, err, "listing the providers this user signs in with failed")
		return
	}

	if err := h.fillTwoStep(c, user); err != nil {
		respond.Failure(c, h.log, err, "reading a user's two-step verification failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *Handler) Delete(c *gin.Context) {
	user, ok := h.find(c)
	if !ok {
		return
	}

	if err := h.store.DeleteUser(c.Request.Context(), user); err != nil {
		respond.Failure(c, h.log, err, "deleting user failed")
		return
	}

	h.audit.Record(c, "user.deleted", targetType, user.ID.String())

	c.Status(http.StatusNoContent)
}

func (h *Handler) build(c *gin.Context, req *userRequest, into *model.User) (*model.User, error) {
	ctx := c.Request.Context()

	if err := req.validate(into == nil); err != nil {
		return nil, err
	}

	fields, err := h.store.UserFields(ctx)
	if err != nil {
		return nil, err
	}

	self := uuid.Nil
	if into != nil {
		self = into.ID
	}

	data, err := normalize(ctx, h.store, fields, req.Data, self)
	if err != nil {
		return nil, err
	}

	// Neither an address nor a number leaves an existing account only its
	// providers to sign in through, so it needs one.
	if into != nil && req.Email == "" && req.Phone == "" {
		has, err := h.store.SignsInThroughProviders(ctx, into.ID)
		if err != nil {
			return nil, err
		}
		if !has {
			return nil, contactRequired.With()
		}
	}

	user := into
	if user == nil {
		user = &model.User{IsActive: true}
	}

	// A changed address is unverified whatever the form says, or a later social
	// or SSO link would trust an address nobody proved.
	changedEmail := into != nil && req.Email != user.Email

	user.Email = req.Email
	user.IsEmailVerified = validate.Flag(req.IsEmailVerified, user.IsEmailVerified)
	if changedEmail || user.Email == "" {
		user.IsEmailVerified = false
	}

	changedPhone := into != nil && req.Phone != user.Phone
	if req.Phone != "" {
		owner, err := h.store.UserByPhone(ctx, req.Phone)
		switch {
		case err == nil && owner.ID != self:
			return nil, phoneTaken.With()
		case err != nil && !errors.Is(err, store.ErrNotFound):
			return nil, err
		}
	}
	if req.Username != "" {
		owner, err := h.store.UserByUsername(ctx, req.Username)
		switch {
		case err == nil && owner.ID != self:
			return nil, usernameTaken.With()
		case err != nil && !errors.Is(err, store.ErrNotFound):
			return nil, err
		}
	}
	if req.Username != "" {
		user.Username = req.Username
	}
	user.Phone = req.Phone
	user.IsPhoneVerified = validate.Flag(req.IsPhoneVerified, user.IsPhoneVerified)
	if changedPhone || user.Phone == "" {
		user.IsPhoneVerified = false
	}

	if user.Email == "" && user.HasPassword {
		user.PasswordHash = ""
		user.HasPassword = false
		user.IsPasswordTemporary = false
	}
	user.FirstName = req.FirstName
	user.LastName = req.LastName
	user.IsActive = validate.Flag(req.IsActive, user.IsActive)
	user.Data = data

	if err := h.setPassword(ctx, user, req); err != nil {
		return nil, err
	}

	if into == nil {
		roles, err := h.store.DefaultUserRoles(ctx)
		if err != nil {
			return nil, err
		}

		user.Roles = roles
	}

	return user, nil
}

func (h *Handler) setPassword(ctx context.Context, user *model.User, req *userRequest) error {
	if req.Password != "" {
		// A password an administrator chooses for someone is held to the
		// same rule as one they choose themselves.
		if h.breached != nil && h.breached(ctx, req.Password) {
			return passwordBreached.Fault(nil)
		}
		err := user.SetPassword(req.Password)
		if errors.Is(err, model.ErrPasswordTooLong) {
			return passwordTooLong.Fault(nil)
		}
		if err != nil {
			return err
		}
	}

	temporary := validate.Flag(req.IsPasswordTemporary, user.IsPasswordTemporary)

	if temporary && !user.HasPassword {
		return temporaryNeedsPassword.Fault(nil)
	}

	user.IsPasswordTemporary = temporary

	return nil
}

func (h *Handler) find(c *gin.Context) (*model.User, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respond.Fail(c, respond.UserNotFound)
		return nil, false
	}

	user, err := h.store.User(c.Request.Context(), id)

	switch {
	case errors.Is(err, store.ErrNotFound):
		respond.Fail(c, respond.UserNotFound)
		return nil, false
	case err != nil:
		respond.Failure(c, h.log, err, "loading user failed")
		return nil, false
	}

	return user, true
}
