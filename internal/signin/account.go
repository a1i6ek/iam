package signin

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/mail"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

var ErrWrongPassword = authreq.NewProblem("wrong_password")

var ErrNotYours = authreq.NewProblem("not_yours")

var ErrPasswordUnchanged = authreq.NewProblem("password_unchanged")

var ErrCurrentSession = authreq.NewProblem("current_session")

type Profile struct {
	FirstName string
	LastName  string
}

func (s *Service) UpdateProfile(ctx context.Context, session *Session, p Profile, client authreq.Client) (*model.User, error) {
	user := session.User
	user.FirstName = strings.TrimSpace(p.FirstName)
	user.LastName = strings.TrimSpace(p.LastName)

	// Only the name is written, so a reset, lock or deactivation committed
	// meanwhile is not rolled back.
	if err := s.store.SaveUserProfile(ctx, user); err != nil {
		return nil, err
	}

	s.authreq.Record(ctx, user, user.Identifier(), "user.profile_updated", client, nil)

	return user, nil
}

func (s *Service) ChangePassword(ctx context.Context, session *Session, current, next string, client authreq.Client) error {
	user := session.User
	now := s.now()

	if err := s.checkCurrentPassword(ctx, user, current, client); err != nil {
		return err
	}

	if current == next {
		return ErrPasswordUnchanged
	}
	if err := s.refuseBreached(ctx, next); err != nil {
		return err
	}

	if err := user.SetPassword(next); errors.Is(err, model.ErrPasswordTooLong) {
		return authreq.ErrPasswordTooLong
	} else if err != nil {
		return err
	}
	user.IsPasswordTemporary = false

	if err := s.store.ChangeUserPassword(ctx, user, session.Record.ID, now); err != nil {
		return err
	}

	s.authreq.Record(ctx, user, user.Identifier(), "user.password_changed_self", client, nil)

	return nil
}

// DeleteAccount sets the signed-in user's account to be deleted once
// model.AccountDeletionWait has passed. Until then it works as before and
// they can keep it (KeepAccount); then the sweep deletes it, ending its
// sessions and refresh families so its applications hear of it
// (store.DeleteDueUsers).
func (s *Service) DeleteAccount(ctx context.Context, session *Session, password string, client authreq.Client) error {
	user := session.User

	// A password, where the account has one, so a session or token alone
	// cannot ask; an account without one has the week to keep it.
	if user.PasswordHash != "" {
		if err := s.checkCurrentPassword(ctx, user, password, client); err != nil {
			return err
		}
	}

	if err := s.store.ScheduleUserDeletion(ctx, user, s.now().Add(model.AccountDeletionWait)); err != nil {
		return err
	}

	s.authreq.Record(ctx, user, user.Identifier(), "user.deletion_requested", client, map[string]any{
		"delete_after": user.DeleteAfter.UTC().Format(time.RFC3339),
	})
	s.mailDeletionRequested(ctx, user, client)

	return nil
}

// KeepAccount cancels the deletion the person asked for, while it waits.
func (s *Service) KeepAccount(ctx context.Context, session *Session, client authreq.Client) error {
	kept, err := s.store.KeepUser(ctx, session.User)
	if err != nil || !kept {
		return err
	}

	s.authreq.Record(ctx, session.User, session.User.Identifier(), "user.deletion_cancelled", client, nil)
	return nil
}

// mailDeletionRequested tells the account it will be deleted, and when: who
// asked may not be its owner, who has the week to keep it. The request is
// already kept, so a failure to send is only logged.
func (s *Service) mailDeletionRequested(ctx context.Context, user *model.User, client authreq.Client) {
	if user.Email == "" || user.DeleteAfter == nil {
		return
	}

	text := s.textIn(ctx, client.Language)
	params := map[string]any{
		"email": user.Email,
		"date":  user.DeleteAfter.UTC().Format("2006-01-02 15:04 UTC"),
		"ip":    client.IP,
	}

	sendCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	err := s.mail.Send(sendCtx, mail.Message{
		To:      user.Email,
		Subject: text.Localize("email.deletion_requested.subject", params),
		Body:    text.Localize("email.deletion_requested.body", params),
	})
	if err != nil {
		s.log.Warn("sending the deletion notice failed", "user", user.ID, "error", err)
	}
}

// checkCurrentPassword proves the person at a signed-in session knows the
// password, before a change that would hand them the account. Each guess is
// counted before comparing, like a sign-in, so a session cannot be used to
// find the password past the throttle.
func (s *Service) checkCurrentPassword(ctx context.Context, user *model.User, password string, client authreq.Client) error {
	keys := s.keysFor(user.Identifier(), client)

	allowed, err := s.reserve(ctx, keys)
	if err != nil {
		return err
	}
	if !allowed {
		s.authreq.Record(ctx, user, user.Identifier(), "user.login_blocked", client, map[string]any{"reason": "throttled"})
		return ErrWrongPassword
	}

	if ok, _ := model.VerifyPassword(user.PasswordHash, password); !ok {
		s.authreq.Record(ctx, user, user.Identifier(), "user.login_failed", client, map[string]any{"reason": "wrong current password"})
		return ErrWrongPassword
	}

	return s.succeeded(ctx, keys)
}

// SessionInfo is one browser a user is signed in on.
type SessionInfo struct {
	ID        uuid.UUID `json:"id"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
	SignedIn  time.Time `json:"signed_in_at"`
	ExpiresAt time.Time `json:"expires_at"`
	// LastUsed is when it was last in use: renewed, or signed in.
	LastUsed time.Time `json:"last_used_at"`
	// Current marks the session the request itself carries.
	Current bool `json:"current"`
	// Provider is the social provider it signed in through; nil for any
	// other way in.
	Provider *SessionProvider `json:"provider"`
}

// SessionProvider names the social provider a session signed in through:
// as the panel names it, and its kind for its mark. One deleted since is
// named by its slug, with no kind.
type SessionProvider struct {
	Name string           `json:"name"`
	Kind model.SocialKind `json:"kind"`
}

// SessionProviders names the providers the sessions with these methods
// signed in through, by slug; it reads the providers only when one did.
func SessionProviders(ctx context.Context, providers func(context.Context) ([]model.SocialProvider, error), methods ...[]string) (map[string]*SessionProvider, error) {
	named := map[string]*SessionProvider{}
	for _, each := range methods {
		if slug := model.SocialProviderOf(each); slug != "" {
			named[slug] = &SessionProvider{Name: slug}
		}
	}
	if len(named) == 0 {
		return named, nil
	}

	all, err := providers(ctx)
	if err != nil {
		return nil, err
	}
	for _, provider := range all {
		if found, ok := named[provider.Slug]; ok {
			found.Name, found.Kind = provider.Name, provider.Kind
		}
	}
	return named, nil
}

func (s *Service) Sessions(ctx context.Context, session *Session) ([]SessionInfo, error) {
	records, err := s.store.ActiveUserSessions(ctx, session.User.ID, s.now())
	if err != nil {
		return nil, err
	}

	methods := make([][]string, 0, len(records))
	for _, record := range records {
		methods = append(methods, record.Methods)
	}
	providers, err := SessionProviders(ctx, s.allSocialProviders, methods...)
	if err != nil {
		return nil, err
	}

	out := make([]SessionInfo, 0, len(records))
	for _, record := range records {
		out = append(out, SessionInfo{
			Provider:  providers[model.SocialProviderOf(record.Methods)],
			ID:        record.ID,
			IP:        record.IP,
			UserAgent: record.UserAgent,
			SignedIn:  record.AuthenticatedAt,
			ExpiresAt: record.ExpiresAt,
			LastUsed:  record.LastUsed(),
			Current:   record.ID == session.Record.ID,
		})
	}

	return out, nil
}

// ProviderConnection is an account elsewhere that signs this one in, as its
// person sees it: the provider as the organisation names it, the address it
// gave, and when it was connected and last used.
type ProviderConnection struct {
	Provider    string           `json:"provider"`
	Kind        model.SocialKind `json:"kind"`
	Email       string           `json:"email"`
	ConnectedAt time.Time        `json:"connected_at"`
	LastLoginAt *time.Time       `json:"last_login_at"`
}

// ProviderConnections lists the social accounts the signed-in person signs
// in with, in the order the sign-in page offers their providers.
func (s *Service) ProviderConnections(ctx context.Context, session *Session) ([]ProviderConnection, error) {
	accounts, err := s.store.SocialAccountsFor(ctx, []uuid.UUID{session.User.ID})
	if err != nil {
		return nil, err
	}

	out := make([]ProviderConnection, 0, len(accounts[session.User.ID]))
	for _, account := range accounts[session.User.ID] {
		out = append(out, ProviderConnection{
			Provider:    account.Provider,
			Kind:        account.Kind,
			Email:       account.Email,
			ConnectedAt: account.ConnectedAt,
			LastLoginAt: account.LastLoginAt,
		})
	}
	return out, nil
}

func (s *Service) allSocialProviders(ctx context.Context) ([]model.SocialProvider, error) {
	return s.store.SocialProviders(ctx, false)
}

func (s *Service) EndSession(ctx context.Context, session *Session, id uuid.UUID, client authreq.Client) error {
	if id == session.Record.ID {
		return ErrCurrentSession
	}

	records, err := s.store.ActiveUserSessions(ctx, session.User.ID, s.now())
	if err != nil {
		return err
	}

	if !slices.ContainsFunc(records, func(r model.UserSession) bool { return r.ID == id }) {
		return ErrNotYours
	}

	if err := s.store.EndUserSession(ctx, id, s.now()); err != nil {
		return err
	}

	s.authreq.Record(ctx, session.User, session.User.Identifier(), "user.session_revoked", client, nil)

	return nil
}

// EndOtherSessions signs the person out everywhere but here: every other
// browser and device, and the applications on them (store.EndOtherUserSessions).
// Only from the person's own browser, which keeps its session.
func (s *Service) EndOtherSessions(ctx context.Context, session *Session, client authreq.Client) error {
	if !session.InBrowser() {
		return authreq.ErrBrowserRequired
	}

	if err := s.store.EndOtherUserSessions(ctx, session.User.ID, session.Record.ID, s.now()); err != nil {
		return err
	}

	s.authreq.Record(ctx, session.User, session.User.Identifier(), "user.other_sessions_revoked", client, nil)

	return nil
}

// ConnectedApplication is an application that can still act for the user:
// one holding a refresh token for them.
type ConnectedApplication struct {
	ClientID   string    `json:"client_id"`
	Name       string    `json:"name"`
	LogoURL    string    `json:"logo_url"`
	WebsiteURL string    `json:"website_url"`
	Scopes     []string  `json:"scopes"`
	Authorized time.Time `json:"authorized_at"`
	LastUsed   time.Time `json:"last_used_at"`
}

// ConnectedApplications are the applications that can act for the user — one
// holding a refresh token — and those the user allowed on the consent page,
// which ask nothing more of them until they are disconnected.
func (s *Service) ConnectedApplications(ctx context.Context, session *Session) ([]ConnectedApplication, error) {
	grants, err := s.store.UserGrants(ctx, session.User.ID, s.now())
	if err != nil {
		return nil, err
	}

	out := make([]ConnectedApplication, 0, len(grants))
	for _, grant := range grants {
		// The account app is the account itself, not an application acting
		// for it: it is signed out of with the session (Sessions).
		if grant.Application.ClientID == model.MyClientID {
			continue
		}
		scopes := []string{}
		for scope := range strings.FieldsSeq(strings.Join(grant.Scopes, " ")) {
			if !slices.Contains(scopes, scope) {
				scopes = append(scopes, scope)
			}
		}

		out = append(out, ConnectedApplication{
			ClientID:   grant.Application.ClientID,
			Name:       grant.Application.Name,
			LogoURL:    grant.Application.LogoURL,
			WebsiteURL: grant.Application.WebsiteURL,
			Scopes:     scopes,
			Authorized: grant.FirstIssued,
			LastUsed:   grant.LastIssued,
		})
	}

	consents, err := s.store.UserConsents(ctx, session.User.ID)
	if err != nil {
		return nil, err
	}

	for _, consent := range consents {
		if consent.Application == nil {
			continue
		}

		index := slices.IndexFunc(out, func(it ConnectedApplication) bool {
			return it.ClientID == consent.Application.ClientID
		})
		if index >= 0 {
			for _, scope := range consent.Scopes {
				if !slices.Contains(out[index].Scopes, scope) {
					out[index].Scopes = append(out[index].Scopes, scope)
				}
			}
			continue
		}

		out = append(out, ConnectedApplication{
			ClientID:   consent.Application.ClientID,
			Name:       consent.Application.Name,
			LogoURL:    consent.Application.LogoURL,
			WebsiteURL: consent.Application.WebsiteURL,
			Scopes:     slices.Clone(consent.Scopes),
			Authorized: consent.CreatedAt,
			LastUsed:   consent.UpdatedAt,
		})
	}

	return out, nil
}

func (s *Service) DisconnectApplication(ctx context.Context, session *Session, clientID string, client authreq.Client) error {
	app, err := s.store.ApplicationByClientID(ctx, clientID)
	if errors.Is(err, store.ErrNotFound) {
		return ErrNotYours
	}
	if err != nil {
		return err
	}

	revoked, err := s.store.RevokeUserGrant(ctx, session.User.ID, app.ID, s.now())
	if err != nil {
		return err
	}

	// Disconnected, it asks again before it is let back in.
	forgotten, err := s.store.ForgetConsent(ctx, session.User.ID, app.ID)
	if err != nil {
		return err
	}

	if revoked == 0 && !forgotten {
		return ErrNotYours
	}

	s.authreq.Record(ctx, session.User, session.User.Identifier(), "user.application_disconnected", client, map[string]any{"application": app.Name})

	return nil
}

// RequestEmailChange mails a link to the new address; the account moves when
// it is used. It answers the same whether or not the address is taken, and
// needs the current password from a browser session, never a token.
func (s *Service) RequestEmailChange(ctx context.Context, session *Session, email, password string, client authreq.Client) error {
	flow, err := s.FlowFor(ctx, "")
	if err != nil {
		return err
	}
	if !flow.AllowEmailChange || !session.InBrowser() {
		return authreq.ErrEmailChangeNotOffered
	}

	// An account on an SSO-only domain cannot move to another address here;
	// that plus a password reset would bypass SSO.
	if err := s.SSORequiredFor(ctx, session.User.Email); err != nil {
		return err
	}

	if err := s.checkCurrentPassword(ctx, session.User, password, client); err != nil {
		return err
	}

	email = model.NormalizeEmail(email)
	if email == "" || email == session.User.Email {
		return nil
	}

	if _, err := s.store.UserByEmail(ctx, email); err == nil {
		s.authreq.Record(ctx, session.User, email, "user.email_change_requested", client, map[string]any{"sent": false})

		return nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}

	if err := s.mailVerification(ctx, session.User, email, "", client); err != nil {
		return err
	}

	s.authreq.Record(ctx, session.User, email, "user.email_change_requested", client, map[string]any{"sent": true})

	return nil
}
