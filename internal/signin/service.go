// Package signin is how users sign in and manage their own account:
// sessions, passwords, registration, resets, verification, login codes,
// second factors, passkeys and the throttle. Administrators sign in through
// admin.
package signin

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/config"
	"github.com/a1i6ek/iam/internal/crypto/jose"
	"github.com/a1i6ek/iam/internal/mail"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/outbound"
	"github.com/a1i6ek/iam/internal/passkey"
	"github.com/a1i6ek/iam/internal/phone"
	"github.com/a1i6ek/iam/internal/store"
)

type Service struct {
	store     *store.Store
	mail      mail.Sender
	phone     phone.Sender
	log       *slog.Logger
	signInURL string

	sealer   *jose.Sealer
	webauthn *webauthn.WebAuthn

	// pwnedURL is the breached-password range API, "" when the check is
	// off; breachClient reaches it, held to the outbound rules.
	pwnedURL     string
	breachClient *http.Client

	authreq *authreq.Service

	// development signs in with fixed codes, sends none and has no resend
	// wait (config.Development); the config allows it only on loopback.
	development bool

	now func() time.Time
}

func New(cfg config.Config, st *store.Store, sealer *jose.Sealer, mailer mail.Sender, log *slog.Logger, requests *authreq.Service) (*Service, error) {
	passkeys, err := passkey.RelyingParty(cfg.PasskeyRPID, cfg.SignInURL, cfg.MyURL)
	if err != nil {
		return nil, err
	}

	return &Service{
		store:        st,
		mail:         mailer,
		phone:        phoneSender(cfg, st, sealer, log),
		log:          log,
		signInURL:    cfg.SignInURL,
		sealer:       sealer,
		webauthn:     passkeys,
		pwnedURL:     cfg.PwnedPasswordsURL,
		breachClient: outbound.NewFederationClient(breachTimeout, outbound.OnLoopback(cfg.Issuer)),
		authreq:      requests,
		development:  cfg.Development(),
		now:          time.Now,
	}, nil
}

func phoneSender(cfg config.Config, st *store.Store, sealer *jose.Sealer, log *slog.Logger) phone.Sender {
	if cfg.Development() {
		return phone.Development{Store: st, Log: log}
	}
	return phone.NewGateway(st, sealer, cfg.Phone.TelegramURL, cfg.Phone.WhatsAppURL)
}

func (s *Service) newOTP(length int, test bool) (code, hash string, err error) {
	if s.development || test {
		code, hash = model.DevelopmentOTP(length)
		return code, hash, nil
	}
	return model.NewOTP(length)
}

func (s *Service) otpSettings(ctx context.Context) (*model.OTPSettings, error) {
	settings, err := s.store.OTPSettings(ctx)
	if err != nil || !s.development {
		return settings, err
	}
	relaxed := *settings
	relaxed.ResendSeconds = 0
	return &relaxed, nil
}
