package signin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

var ErrPasskeySignInFailed = authreq.NewProblem("passkey_sign_in_failed")

type PasskeyOffer struct {
	Handle  string                                      `json:"handle"`
	Passkey *protocol.PublicKeyCredentialRequestOptions `json:"passkey"`
}

func (s *Service) BeginPasskeySignIn(ctx context.Context, request string) (*PasskeyOffer, error) {
	flow, err := s.FlowFor(ctx, request)
	if err != nil {
		return nil, err
	}
	if !flow.Offers(model.StepTOTP) {
		return nil, ErrTwoStepNotOffered
	}

	assertion, ceremony, err := s.webauthn.BeginDiscoverableLogin(
		webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(ceremony)
	if err != nil {
		return nil, err
	}

	handle, hash, err := model.NewSecret()
	if err != nil {
		return nil, err
	}

	login := model.PasskeyLogin{
		HandleHash: hash,
		Request:    request,
		Ceremony:   string(encoded),
		ExpiresAt:  s.now().Add(model.PasskeyLoginLifetime),
	}
	if err := s.store.CreatePasskeyLogin(ctx, &login); err != nil {
		return nil, err
	}

	return &PasskeyOffer{Handle: handle, Passkey: &assertion.Response}, nil
}

func (s *Service) FinishPasskeySignIn(ctx context.Context, handle string, response []byte, client authreq.Client) (*SignInResult, error) {
	now := s.now()

	login, err := s.store.ClaimPasskeyLogin(ctx, model.HashSecret(handle), now)
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrAlreadyUsed):
		return nil, authreq.ErrRequestExpired
	case err != nil:
		return nil, err
	}

	var ceremony webauthn.SessionData
	if err := json.Unmarshal([]byte(login.Ceremony), &ceremony); err != nil {
		return nil, err
	}

	parsed, err := protocol.ParseCredentialRequestResponseBytes(response)
	if err != nil {
		return nil, ErrPasskeySignInFailed
	}

	var user *model.User
	whose := func(_, userHandle []byte) (webauthn.User, error) {
		id, err := uuid.FromBytes(userHandle)
		if err != nil {
			return nil, err
		}
		found, err := s.store.User(ctx, id)
		if err != nil {
			return nil, err
		}
		factors, err := s.confirmedFactors(ctx, found.ID)
		if err != nil {
			return nil, err
		}
		credentials, err := s.passkeyCredentials(factors)
		if err != nil {
			return nil, err
		}

		user = found
		return passkeyUser{found, credentials}, nil
	}

	_, credential, err := s.webauthn.ValidatePasskeyLogin(whose, ceremony, parsed)
	if err != nil || user == nil {
		return nil, ErrPasskeySignInFailed
	}

	if credential.Authenticator.CloneWarning {
		s.log.Warn("a passkey's counter went backwards; refusing it", "user", user.ID)
		return nil, ErrPasskeySignInFailed
	}

	if !user.CanSignIn() {
		s.authreq.Record(ctx, user, user.Identifier(), "user.login_blocked", client, map[string]any{"reason": user.Refusal()})
		return nil, authreq.CannotSignIn(user, ErrPasskeySignInFailed)
	}
	if err := s.SSORequiredFor(ctx, user.Email); err != nil {
		return nil, err
	}

	factor, err := s.store.UserFactorByCredential(ctx, user.ID, base64.RawURLEncoding.EncodeToString(credential.ID))
	if err != nil {
		return nil, ErrPasskeySignInFailed
	}
	sealed, err := s.sealJSON(factor.ID, credential)
	if err != nil {
		return nil, err
	}
	if err := s.store.UsedPasskey(ctx, factor.ID, sealed, now); err != nil {
		return nil, err
	}

	flow, err := s.FlowFor(ctx, login.Request)
	if err != nil {
		return nil, err
	}
	if !flow.Offers(model.StepTOTP) {
		return nil, ErrTwoStepNotOffered
	}
	if err := s.Admit(ctx, user, flow, login.Request, client); err != nil {
		return nil, err
	}

	// The ceremony requires the person verified on the device, not only
	// the device, and the passkey is one of the account's own factors; what
	// kind of key it is, its flags say.
	methods := model.WithSecondFactor(nil, answerAMR(parsed)...)
	return s.openSession(ctx, user, flow, login.Request, methods, nil, client, "user.login")
}
