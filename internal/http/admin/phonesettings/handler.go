// Package phonesettings manages how sign-in codes reach phones: Telegram
// Gateway and the WhatsApp Cloud API, and a test send through either.
package phonesettings

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/crypto/jose"
	"github.com/a1i6ek/iam/internal/http/audit"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/phone"
	"github.com/a1i6ek/iam/internal/store"
)

type Handler struct {
	store       *store.Store
	sealer      *jose.Sealer
	gateway     *phone.Gateway
	callbackURL string
	audit       audit.Recorder
	log         *slog.Logger
}

type Deps struct {
	Store       *store.Store
	Sealer      *jose.Sealer
	Gateway     *phone.Gateway
	CallbackURL string
	Audit       audit.Recorder
	Log         *slog.Logger
}

func New(deps Deps) *Handler {
	return &Handler{
		store:       deps.Store,
		sealer:      deps.Sealer,
		gateway:     deps.Gateway,
		callbackURL: deps.CallbackURL,
		audit:       deps.Audit,
		log:         deps.Log,
	}
}

func (h *Handler) hook() webhook {
	return webhook{callbackURL: h.callbackURL, verifyToken: phone.WebhookVerifyToken(h.sealer)}
}

func (h *Handler) Get(c *gin.Context) {
	settings, err := h.store.PhoneSettings(c.Request.Context())
	if err != nil {
		respond.Failure(c, h.log, err, "loading the phone settings failed")
		return
	}

	c.JSON(http.StatusOK, newResponse(*settings, h.hook()))
}

func (h *Handler) Update(c *gin.Context) {
	var req settingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	var changed []string
	settings, err := h.store.UpdatePhoneSettings(c.Request.Context(), func(settings *model.PhoneSettings) (bool, error) {
		var err error
		changed, err = req.applyTo(settings, h.sealer)
		return len(changed) > 0, err
	})
	if err != nil {
		respond.Failure(c, h.log, err, "updating the phone settings failed")
		return
	}

	if len(changed) > 0 {
		h.audit.RecordWith(c, "phone.settings_updated", targetType, targetID, map[string]any{"fields": changed})
	}

	c.JSON(http.StatusOK, newResponse(*settings, h.hook()))
}

const testCodeLifetime = 5 * time.Minute

func (h *Handler) Test(c *gin.Context) {
	var req testRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if req.Phone == "" {
		respond.Fail(c, testNeedsPhone)
		return
	}
	to, err := model.NormalizePhone(req.Phone)
	if err != nil {
		respond.Fail(c, testPhoneInvalid)
		return
	}
	channel := model.PhoneChannel(req.Channel)
	if !model.IsPhoneChannel(channel) {
		respond.Fail(c, testChannel)
		return
	}
	if err := req.tokensValid(); err != nil {
		respond.Failure(c, h.log, err, "checking a phone test failed")
		return
	}

	stored, err := h.store.PhoneSettings(c.Request.Context())
	if err != nil {
		respond.Failure(c, h.log, err, "loading the phone settings failed")
		return
	}

	trying := req.merged(*stored)
	trying.TelegramEnabled = channel == model.PhoneTelegram
	trying.WhatsAppEnabled = channel == model.PhoneWhatsApp
	if !complete(trying, channel, req.settingsRequest) {
		respond.Fail(c, testNotSet)
		return
	}
	// A typed token is not sealed into the settings; a stand-in lets the
	// rest of them be checked as a save would check them.
	checked := trying
	if req.TelegramToken != nil && *req.TelegramToken != "" {
		checked.TelegramToken = []byte("typed")
	}
	if req.WhatsAppToken != nil && *req.WhatsAppToken != "" {
		checked.WhatsAppToken = []byte("typed")
	}
	if err := checked.Validate(); err != nil {
		respond.Failure(c, h.log, respond.Invalid(err.Error()), "checking a phone test failed")
		return
	}

	code, _, err := model.NewOTP(6)
	if err != nil {
		respond.Failure(c, h.log, err, "making a test code failed")
		return
	}

	err = h.gateway.With(trying, &phone.Tokens{Telegram: req.TelegramToken, WhatsApp: req.WhatsAppToken}).
		Send(c.Request.Context(), channel, phone.Message{To: to, Code: code, TTL: testCodeLifetime, Language: req.Language})
	masked := model.MaskPhone(to)
	if err != nil {
		// What the service said is the point of the test, so it is given
		// back. It names the number at most, which the person typed.
		h.log.Warn("a test phone code failed", "error", err, "channel", channel)
		h.audit.RecordWith(c, "phone.test_failed", targetType, targetID, map[string]any{"to": masked, "channel": channel})
		respond.Fail(c, testFailed, "reason", reason(err))
		return
	}

	h.audit.RecordWith(c, "phone.test_sent", targetType, targetID, map[string]any{"to": masked, "channel": channel})

	c.JSON(http.StatusOK, gin.H{"sent": true, "to": masked, "channel": channel})
}

func complete(settings model.PhoneSettings, channel model.PhoneChannel, typed settingsRequest) bool {
	has := func(typed *string, stored []byte) bool {
		if typed != nil {
			return *typed != ""
		}
		return len(stored) > 0
	}

	switch channel {
	case model.PhoneTelegram:
		return has(typed.TelegramToken, settings.TelegramToken)
	case model.PhoneWhatsApp:
		return has(typed.WhatsAppToken, settings.WhatsAppToken) &&
			settings.WhatsAppPhoneNumberID != "" && settings.WhatsAppTemplate != ""
	}
	return false
}

func reason(err error) string {
	var failure *phone.Failure
	switch {
	case errors.As(err, &failure):
		return failure.Reason
	case errors.Is(err, phone.ErrUndeliverable):
		return err.Error()
	case errors.Is(err, phone.ErrUnavailable):
		return "the channel is not set up"
	}
	return "the service could not be reached"
}
