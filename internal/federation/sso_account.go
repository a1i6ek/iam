package federation

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/signin"
	"github.com/a1i6ek/iam/internal/store"
)

func (s *Service) finishSSO(
	ctx context.Context,
	connection *model.SSOConnection,
	login *model.SSOLogin,
	person *signin.SSOPerson,
	client authreq.Client,
) (*SocialResult, error) {
	flow, err := s.signin.FlowFor(ctx, login.Request)
	if err != nil {
		return nil, err
	}

	result, err := s.signInThroughSSO(ctx, connection, person, flow, login.Request, client)
	if err != nil {
		return nil, s.ssoFailed(ctx, connection, client, err)
	}

	return &SocialResult{SignIn: result, Request: login.Request, Next: login.Next, Provider: connection.Name}, nil
}

func (s *Service) signInThroughSSO(
	ctx context.Context,
	connection *model.SSOConnection,
	person *signin.SSOPerson,
	flow *model.LoginFlow,
	request string,
	client authreq.Client,
) (*signin.SignInResult, error) {
	now := s.now()
	email := strings.ToLower(strings.TrimSpace(person.Email))

	if !flow.AllowSignIn {
		return nil, authreq.ErrSignInClosed
	}

	switch {
	case person.Subject == "":
		return nil, authreq.Refused(ErrSSONoEmail, "the provider named nobody: no subject")
	case email == "":
		return nil, authreq.Refused(ErrSSONoEmail, "no address in %s; the provider sent %s",
			strings.Join(connection.Attribute("email"), " or "), strings.Join(person.Sent, ", "))
	case !connection.OwnsEmail(email):
		return nil, authreq.Refused(ErrSSODomainMismatch, "%s is outside the connection's domains", email)
	}

	// Listing a domain is only a claim: until DNS proves it, the provider
	// signs nobody in there, neither an account that exists nor a new one
	// that would keep the address from its owner.
	proved, err := s.signin.SSOProvedFor(ctx, connection, email)
	if err != nil {
		return nil, err
	}
	if !proved {
		return nil, authreq.Refused(ErrSSODomainMismatch, "%s is at a domain the connection has not proved in DNS", email)
	}

	var user *model.User

	identity, err := s.store.SSOIdentity(ctx, connection.ID, person.Subject)
	switch {
	case err == nil:
		if user, err = s.store.User(ctx, identity.UserID); err != nil {
			return nil, err
		}
		if err := s.heldByAnother(ctx, connection, user.Email); err != nil {
			return nil, err
		}
		if !user.CanSignIn() {
			return nil, s.ssoBlocked(ctx, user, connection, client)
		}
		if err := s.store.MarkSSOIdentityUsed(ctx, identity, email, now); err != nil {
			return nil, err
		}
	case !errors.Is(err, store.ErrNotFound):
		return nil, err
	default:
		var existing bool
		if user, existing, err = s.ssoAccountFor(ctx, connection, person, email, client); err != nil {
			return nil, err
		}
		if !user.CanSignIn() {
			return nil, s.ssoBlocked(ctx, user, connection, client)
		}

		identity := &model.SSOIdentity{
			UserID: user.ID, ConnectionID: connection.ID, Subject: person.Subject,
			Email: email, LastLoginAt: &now,
		}

		// The provider's word that this is the account's owner is not taken
		// alone the first time: an account with a second factor of its own is
		// asked for it, and only then is the identity linked. Until it is,
		// the provider changes nothing on the account.
		if existing {
			held, err := s.holdSSOLink(ctx, user, flow, identity, request, client)
			if err != nil || held != nil {
				return held, err
			}
		}

		if err := s.signin.LinkSSOIdentity(ctx, user, connection.Name, identity, false, client); err != nil {
			return nil, err
		}
	}

	if err := s.syncFromSSO(ctx, connection, user, person, client); err != nil {
		return nil, err
	}

	result, err := s.signin.StartFederatedSession(ctx, user, flow, request, connection, person, client)
	if err != nil {
		return nil, err
	}

	s.log.Info("a user signed in through single sign-on", "connection", connection.Slug, "user", user.ID)

	return result, nil
}

// heldByAnother refuses an account whose own address is at a domain another
// connection has proved, whatever address this one's provider sent: linked
// before the domain moved there, it would otherwise still be in this one's hands.
func (s *Service) heldByAnother(ctx context.Context, connection *model.SSOConnection, email string) error {
	owner, err := s.store.SSOConnectionForEmail(ctx, email)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil
	case err != nil:
		return err
	case owner.ID == connection.ID:
		return nil
	}

	return authreq.Refused(ErrSSODomainMismatch, "%s signs in through %s", email, owner.Name)
}

func (s *Service) ssoAccountFor(
	ctx context.Context,
	connection *model.SSOConnection,
	person *signin.SSOPerson,
	email string,
	client authreq.Client,
) (*model.User, bool, error) {
	user, err := s.store.UserByEmail(ctx, email)
	switch {
	case err == nil:
		if connection.Matching != model.SSOMatchLink {
			return nil, false, ErrSSOLinkRefused
		}
		// Never link to an account that has not proved its address, or whoever
		// pre-registered it would keep their password.
		if !user.IsEmailVerified {
			return nil, false, authreq.Refused(ErrSSOLinkRefused, "the account for %s never verified its address, so it is not linked", email)
		}

		return user, true, nil
	case !errors.Is(err, store.ErrNotFound):
		return nil, false, err
	}

	if !connection.CreateUsers {
		return nil, false, ErrSSONoAccount
	}

	user = &model.User{
		Email:           email,
		IsEmailVerified: true,
		FirstName:       model.Truncate(person.FirstName, 100),
		LastName:        model.Truncate(person.LastName, 100),
		IsActive:        true,
		Data:            map[string]any{},
	}

	roles, err := s.store.DefaultUserRoles(ctx)
	if err != nil {
		return nil, false, err
	}
	user.Roles = roles

	if err := s.store.CreateUser(ctx, user); errors.Is(err, store.ErrDuplicate) {
		return nil, false, ErrSSOExpired
	} else if err != nil {
		return nil, false, err
	}

	s.authreq.Record(ctx, user, user.Identifier(), "user.registered", client, map[string]any{"provider": connection.Name})

	return user, false, nil
}

func (s *Service) holdSSOLink(ctx context.Context, user *model.User, flow *model.LoginFlow, identity *model.SSOIdentity, request string, client authreq.Client) (*signin.SignInResult, error) {
	if err := s.signin.Admit(ctx, user, flow, request, client); err != nil {
		return nil, err
	}

	return s.signin.Hold(ctx, user, request, nil, &signin.SSOHeld{
		Connection: identity.ConnectionID, Email: identity.Email, LinkSubject: identity.Subject,
	})
}

func (s *Service) ssoBlocked(ctx context.Context, user *model.User, connection *model.SSOConnection, client authreq.Client) error {
	s.authreq.Record(ctx, user, user.Identifier(), "user.login_blocked", client, map[string]any{
		"reason": user.Refusal(), "connection": connection.Name,
	})
	return authreq.CannotSignIn(user, authreq.ErrInvalidCredentials)
}

func (s *Service) syncFromSSO(ctx context.Context, connection *model.SSOConnection, user *model.User, person *signin.SSOPerson, client authreq.Client) error {
	if connection.SyncProfile {
		first, last := model.Truncate(person.FirstName, 100), model.Truncate(person.LastName, 100)
		if (first != "" && first != user.FirstName) || (last != "" && last != user.LastName) {
			if first != "" {
				user.FirstName = first
			}
			if last != "" {
				user.LastName = last
			}
			if err := s.store.SaveUserProfile(ctx, user); err != nil {
				return err
			}
		}
	}

	if len(connection.RoleMappings) == 0 {
		return nil
	}

	held := make([]uuid.UUID, len(user.Roles))
	for i, role := range user.Roles {
		held[i] = role.ID
	}

	// A role kept from single sign-on is left as it is, given or not, even
	// where a mapping saved before that still names it.
	graph, err := s.store.RoleGraph(ctx)
	if err != nil {
		return err
	}
	may := func(ids []uuid.UUID) []uuid.UUID {
		return slices.DeleteFunc(ids, func(id uuid.UUID) bool { return !graph.SSOMayGive(id) })
	}
	given, mapped := may(connection.RoleMappings.For(person.Groups)), may(connection.RoleMappings.Roles())

	var add []uuid.UUID
	for _, id := range given {
		if !slices.Contains(held, id) {
			add = append(add, id)
		}
	}

	var removed []uuid.UUID
	if connection.SyncRoles {
		for _, id := range mapped {
			if slices.Contains(held, id) && !slices.Contains(given, id) {
				removed = append(removed, id)
			}
		}
	}

	if err := s.store.RemoveUserRoles(ctx, user.ID, removed); err != nil {
		return err
	}
	// A mapped role deleted since is passed over: it must not keep people out.
	if err := s.store.AddUserRoles(ctx, user.ID, add); err != nil {
		return err
	}

	if len(add) > 0 || len(removed) > 0 {
		s.authreq.Record(ctx, user, user.Identifier(), "user.roles_synced", client, map[string]any{
			"connection": connection.Name, "added": len(add), "removed": len(removed),
		})
	}

	return nil
}
