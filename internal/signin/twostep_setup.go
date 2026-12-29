package signin

import (
	"context"
	"encoding/base64"
	"errors"
	"slices"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/crypto/recovery"
	"github.com/a1i6ek/iam/internal/crypto/totp"
	"github.com/a1i6ek/iam/internal/mail"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

func (s *Service) TwoStep(ctx context.Context, session *Session) (*TwoStepStatus, error) {
	offered, err := s.twoStepOffered(ctx)
	if err != nil {
		return nil, err
	}

	factors, err := s.confirmedFactors(ctx, session.User.ID)
	if err != nil {
		return nil, err
	}

	left, err := s.store.RecoveryCodesLeft(ctx, session.User.ID)
	if err != nil {
		return nil, err
	}

	status := &TwoStepStatus{
		Offered:           offered && session.InBrowser(),
		Enabled:           len(factors) > 0,
		AsksPassword:      session.User.PasswordHash != "",
		Passkeys:          []FactorInfo{},
		RecoveryCodesLeft: left,
	}
	for _, factor := range factors {
		info := FactorInfo{ID: factor.ID.String(), Label: factor.Label, AddedAt: *factor.ConfirmedAt, LastUsedAt: factor.LastUsedAt}
		if isAuthenticator(factor) {
			status.Authenticator = &info
		} else {
			status.Passkeys = append(status.Passkeys, info)
		}
	}

	return status, nil
}

// factorOwner is whose factor is being set up, and where: on the account
// page, by a session whose password was just typed again, or while signing
// in to an application that requires one, by the waiting sign-in its httpOnly
// cookie names, whose first factor was proved minutes ago.
type factorOwner struct {
	user   *model.User
	signIn *model.PendingSignIn
}

func (o factorOwner) during() string {
	if o.signIn != nil {
		return "sign_in"
	}
	return "account"
}

func (s *Service) BeginAuthenticator(ctx context.Context, session *Session, password string, client authreq.Client) (*AuthenticatorSetup, error) {
	if err := s.provePresence(ctx, session, password, client); err != nil {
		return nil, err
	}

	factors, err := s.addingFactor(ctx, session)
	if err != nil {
		return nil, err
	}

	return s.startAuthenticator(ctx, factorOwner{user: session.User}, factors)
}

func (s *Service) ConfirmAuthenticator(ctx context.Context, session *Session, code string, client authreq.Client) ([]string, error) {
	if _, err := s.addingFactor(ctx, session); err != nil {
		return nil, err
	}

	owner := factorOwner{user: session.User}
	factor, err := s.checkAuthenticator(ctx, owner, code)
	if err != nil {
		return nil, err
	}

	return s.confirmFactor(ctx, owner, factor, client)
}

func (s *Service) BeginPasskey(ctx context.Context, session *Session, password string, client authreq.Client) (*protocol.PublicKeyCredentialCreationOptions, error) {
	if err := s.provePresence(ctx, session, password, client); err != nil {
		return nil, err
	}

	factors, err := s.addingFactor(ctx, session)
	if err != nil {
		return nil, err
	}

	return s.startPasskey(ctx, factorOwner{user: session.User}, factors)
}

func (s *Service) FinishPasskey(ctx context.Context, session *Session, label string, response []byte, client authreq.Client) ([]string, error) {
	if _, err := s.addingFactor(ctx, session); err != nil {
		return nil, err
	}

	owner := factorOwner{user: session.User}
	factor, _, err := s.checkNewPasskey(ctx, owner, label, response)
	if err != nil {
		return nil, err
	}

	return s.confirmFactor(ctx, owner, factor, client)
}

func (s *Service) startAuthenticator(ctx context.Context, owner factorOwner, factors []model.UserFactor) (*AuthenticatorSetup, error) {
	if slices.ContainsFunc(factors, isAuthenticator) {
		return nil, ErrAuthenticatorExists
	}

	seed, err := totp.NewSecret()
	if err != nil {
		return nil, err
	}
	// The id is the factor's before it is stored, so the seed is sealed to it.
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	sealed, err := s.seal(id, []byte(seed))
	if err != nil {
		return nil, err
	}

	factor := model.UserFactor{UserID: owner.user.ID, Method: model.MFAMethodTOTP, Secret: sealed}
	factor.ID = id
	if err := s.store.StartUserFactor(ctx, &factor); err != nil {
		return nil, err
	}

	organization := brand.Name
	if found, err := s.store.Organization(ctx); err == nil && found.Name != "" {
		organization = found.Name
	}

	return &AuthenticatorSetup{Secret: seed, URI: totp.URI(organization, owner.user.Identifier(), seed)}, nil
}

func (s *Service) checkAuthenticator(ctx context.Context, owner factorOwner, code string) (*model.UserFactor, error) {
	factors, err := s.store.UserFactors(ctx, owner.user.ID)
	if err != nil {
		return nil, err
	}
	index := slices.IndexFunc(factors, func(f model.UserFactor) bool {
		return f.Method == model.MFAMethodTOTP && !f.IsConfirmed()
	})
	if index < 0 {
		return nil, ErrSecondFactorExpired
	}
	factor := factors[index]

	seed, err := s.unseal(factor.ID, factor.Secret)
	if err != nil {
		return nil, err
	}

	step, ok := totp.Verify(string(seed), code, s.now(), 0)
	if !ok {
		return nil, ErrSecondFactorInvalid
	}
	used := time.Unix(step*int64(totp.Period/time.Second), 0)
	factor.LastUsedAt = &used

	return &factor, nil
}

func (s *Service) startPasskey(ctx context.Context, owner factorOwner, factors []model.UserFactor) (*protocol.PublicKeyCredentialCreationOptions, error) {
	credentials, err := s.passkeyCredentials(factors)
	if err != nil {
		return nil, err
	}
	if len(credentials) >= maxPasskeys {
		return nil, ErrPasskeyLimit
	}

	exclusions := make([]protocol.CredentialDescriptor, len(credentials))
	for i, credential := range credentials {
		exclusions[i] = credential.Descriptor()
	}

	// Every passkey may sign in on its own, which requires a discoverable
	// credential and the authenticator checking its user (PIN, biometric):
	// one made without either would be offered and then fail.
	required := true
	creation, ceremony, err := s.webauthn.BeginRegistration(passkeyUser{owner.user, credentials},
		webauthn.WithExclusions(exclusions),
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			RequireResidentKey: &required,
			UserVerification:   protocol.VerificationRequired,
		}))
	if err != nil {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	sealed, err := s.sealJSON(id, ceremony)
	if err != nil {
		return nil, err
	}

	factor := model.UserFactor{UserID: owner.user.ID, Method: model.MFAMethodWebAuthn, Secret: sealed}
	factor.ID = id
	if err := s.store.StartUserFactor(ctx, &factor); err != nil {
		return nil, err
	}

	return &creation.Response, nil
}

func (s *Service) checkNewPasskey(ctx context.Context, owner factorOwner, label string, response []byte) (factor *model.UserFactor, proved []string, err error) {
	factors, err := s.store.UserFactors(ctx, owner.user.ID)
	if err != nil {
		return nil, nil, err
	}
	index := slices.IndexFunc(factors, func(f model.UserFactor) bool {
		return f.Method == model.MFAMethodWebAuthn && !f.IsConfirmed()
	})
	if index < 0 {
		return nil, nil, ErrSecondFactorExpired
	}
	factor = &factors[index]

	var ceremony webauthn.SessionData
	if err := s.unsealJSON(factor.ID, factor.Secret, &ceremony); err != nil {
		return nil, nil, err
	}

	parsed, err := protocol.ParseCredentialCreationResponseBytes(response)
	if err != nil {
		return nil, nil, ErrPasskeyRefused
	}

	credential, err := s.webauthn.CreateCredential(passkeyUser{user: owner.user}, ceremony, parsed)
	if err != nil {
		return nil, nil, ErrPasskeyRefused
	}

	if factor.Secret, err = s.sealJSON(factor.ID, credential); err != nil {
		return nil, nil, err
	}
	factor.CredentialID = base64.RawURLEncoding.EncodeToString(credential.ID)
	factor.Label = label

	flags := parsed.Response.AttestationObject.AuthData.Flags
	return factor, model.PasskeyAMR(flags.HasBackupEligible(), flags.HasUserVerified()), nil
}

func (s *Service) RemoveFactor(ctx context.Context, session *Session, id, password string, client authreq.Client) error {
	if err := s.provePresence(ctx, session, password, client); err != nil {
		return err
	}

	factor, err := uuid.Parse(id)
	if err != nil {
		return ErrNotYours
	}

	removed, err := s.store.RemoveUserFactor(ctx, session.User.ID, factor)
	if err != nil {
		return err
	}
	if !removed {
		return ErrNotYours
	}

	s.authreq.Record(ctx, session.User, session.User.Identifier(), "user.two_step_removed", client, nil)

	return nil
}

func (s *Service) NewRecoveryCodes(ctx context.Context, session *Session, password string, client authreq.Client) ([]string, error) {
	if err := s.provePresence(ctx, session, password, client); err != nil {
		return nil, err
	}

	has, err := s.store.HasUserFactor(ctx, session.User.ID)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, ErrTwoStepNotOffered
	}

	codes, err := s.replaceRecoveryCodes(ctx, session.User)
	if err != nil {
		return nil, err
	}

	s.authreq.Record(ctx, session.User, session.User.Identifier(), "user.recovery_codes_regenerated", client, nil)

	return codes, nil
}

func (s *Service) confirmFactor(ctx context.Context, owner factorOwner, factor *model.UserFactor, client authreq.Client) ([]string, error) {
	user := owner.user
	had, err := s.store.HasUserFactor(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	// Set up while signing in, it is the account's first or nothing: of two
	// sign-ins setting one up at once, only one keeps its factor.
	err = s.store.ConfirmUserFactor(ctx, factor, s.now(), owner.signIn != nil)
	switch {
	case errors.Is(err, store.ErrAlreadyUsed):
		return nil, ErrSecondFactorExpired
	case errors.Is(err, store.ErrDuplicate):
		return nil, ErrPasskeyRefused
	case errors.Is(err, store.ErrHasFactor):
		return nil, ErrTwoStepNotOffered
	case err != nil:
		return nil, err
	}

	method := MethodAuthenticator
	if factor.Method == model.MFAMethodWebAuthn {
		method = MethodPasskey
	}
	s.authreq.Record(ctx, user, user.Identifier(), "user.two_step_enabled", client, map[string]any{"method": method, "during": owner.during()})
	s.mailFactorAdded(ctx, user, method, client)

	if had {
		return nil, nil
	}

	return s.replaceRecoveryCodes(ctx, user)
}

func (s *Service) replaceRecoveryCodes(ctx context.Context, user *model.User) ([]string, error) {
	codes, hashes, err := recovery.New(s.sealer, userRecoveryPurpose)
	if err != nil {
		return nil, err
	}

	return codes, s.store.ReplaceRecoveryCodes(ctx, user.ID, hashes)
}

func (s *Service) addingFactor(ctx context.Context, session *Session) ([]model.UserFactor, error) {
	if !session.InBrowser() {
		return nil, authreq.ErrBrowserRequired
	}

	offered, err := s.twoStepOffered(ctx)
	if err != nil {
		return nil, err
	}
	if !offered {
		return nil, ErrTwoStepNotOffered
	}

	return s.confirmedFactors(ctx, session.User.ID)
}

func (s *Service) provePresence(ctx context.Context, session *Session, password string, client authreq.Client) error {
	if !session.InBrowser() {
		return authreq.ErrBrowserRequired
	}

	// An account with no password (one that signs in with another account)
	// has nothing to type: a sign-in of the last few minutes stands in.
	if session.User.PasswordHash == "" {
		if s.now().Sub(session.Record.AuthenticatedAt) > presenceWindow {
			return ErrSignInAgain
		}
		return nil
	}

	return s.checkCurrentPassword(ctx, session.User, password, client)
}

const presenceWindow = 10 * time.Minute

var ErrSignInAgain = authreq.NewProblem("sign_in_again")

func (s *Service) twoStepOffered(ctx context.Context) (bool, error) {
	flow, err := s.FlowFor(ctx, "")
	if err != nil {
		return false, err
	}
	if flow.Offers(model.StepTOTP) {
		return true, nil
	}

	return s.store.EnabledLoginFlowOffers(ctx, model.StepTOTP)
}

func (s *Service) mailFactorAdded(ctx context.Context, user *model.User, method string, client authreq.Client) {
	// An account without an address has nowhere to be told; its activity
	// log still says so.
	if user.Email == "" {
		return
	}

	text := s.textIn(ctx, client.Language)

	params := map[string]any{
		"email":  user.Email,
		"method": text.Localize("email.two_step_on."+method, nil),
		"ip":     client.IP,
	}

	sendCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	err := s.mail.Send(sendCtx, mail.Message{
		To:      user.Email,
		Subject: text.Localize("email.two_step_on.subject", params),
		Body:    text.Localize("email.two_step_on.body", params),
	})
	if err != nil {
		s.log.Warn("sending the two-step notice failed", "user", user.ID, "error", err)
	}
}
