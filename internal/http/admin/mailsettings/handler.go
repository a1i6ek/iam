// Package mailsettings manages how the server sends mail: the SMTP server, the
// text of each email, and a test send.
package mailsettings

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/i18n"
	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/crypto/jose"
	"github.com/a1i6ek/iam/internal/http/audit"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/mail"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

type Handler struct {
	store     *store.Store
	sealer    *jose.Sealer
	audit     audit.Recorder
	log       *slog.Logger
	signInURL string
}

type Deps struct {
	Store     *store.Store
	Sealer    *jose.Sealer
	Audit     audit.Recorder
	Log       *slog.Logger
	SignInURL string
}

func New(deps Deps) *Handler {
	return &Handler{store: deps.Store, sealer: deps.Sealer, audit: deps.Audit, log: deps.Log, signInURL: deps.SignInURL}
}

func (h *Handler) Get(c *gin.Context) {
	settings, err := h.store.MailSettings(c.Request.Context())
	if err != nil {
		respond.Failure(c, h.log, err, "loading the mail settings failed")
		return
	}

	c.JSON(http.StatusOK, newResponse(*settings))
}

func (h *Handler) Update(c *gin.Context) {
	var req settingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	var changed []string
	settings, err := h.store.UpdateMailSettings(c.Request.Context(), func(settings *model.MailSettings) (bool, error) {
		var err error
		changed, err = req.applyTo(settings, h.sealer)
		return len(changed) > 0, err
	})
	if err != nil {
		respond.Failure(c, h.log, err, "updating the mail settings failed")
		return
	}

	if len(changed) == 0 {
		c.JSON(http.StatusOK, newResponse(*settings))
		return
	}

	// Which settings moved, never what to: the password is one of them, and
	// the activity log is read by more people than this page is.
	h.audit.RecordWith(c, "mail.settings_updated", targetType, targetID, map[string]any{
		"fields": changed,
	})

	c.JSON(http.StatusOK, newResponse(*settings))
}

func (h *Handler) Test(c *gin.Context) {
	var req testRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	stored, err := h.store.MailSettings(c.Request.Context())
	if err != nil {
		respond.Failure(c, h.log, err, "loading the mail settings failed")
		return
	}

	settings, err := req.settings(stored, h.sealer)
	if err != nil {
		respond.Failure(c, h.log, err, "reading the mail settings to test failed")
		return
	}

	// As every email is: headed by the organisation's name and logo, and
	// from it unless the form names a sender.
	sender := brand.Name
	if organization, err := h.store.Organization(c.Request.Context()); err == nil {
		settings.Brand = mail.BrandOf(organization, h.signInURL)
		if organization.Name != "" {
			sender = organization.Name
		}
	}
	if settings.FromName == "" {
		settings.FromName = sender
	}

	to := req.To
	if to == "" {
		respond.Fail(c, testNeedsRecipient)
		return
	}

	err = mail.Deliver(c.Request.Context(), settings, mail.Message{
		To:      to,
		Subject: sender + ": a test message",
		Body:    testBody,
	})
	if err != nil {
		// What the mail server said is the whole point of the test, so it is
		// given back rather than logged and hidden behind a 500.
		h.log.Warn("a test email failed", "error", err, "host", settings.Host)
		h.audit.RecordWith(c, "mail.test_failed", targetType, targetID, map[string]any{
			"to": to, "host": settings.Host,
		})

		respond.Fail(c, testFailed, "reason", err.Error())

		return
	}

	h.audit.RecordWith(c, "mail.test_sent", targetType, targetID, map[string]any{
		"to": to, "host": settings.Host,
	})

	c.JSON(http.StatusOK, gin.H{"sent": true, "to": to})
}

const testBody = "This is a test message from your sign-in service.\n\n" +
	"If you are reading it, the mail settings on the Mail page work: " +
	"password resets, address confirmations and one-time codes will reach people.\n"

func (h *Handler) Content(c *gin.Context) {
	ctx := c.Request.Context()

	languages, err := h.store.Languages(ctx)
	if err != nil {
		respond.Failure(c, h.log, err, "listing languages failed")
		return
	}

	ids := make([]uuid.UUID, len(languages))
	for i, language := range languages {
		ids[i] = language.ID
	}
	text, err := h.store.Translations(ctx, ids...)
	if err != nil {
		respond.Failure(c, h.log, err, "loading translations failed")
		return
	}

	english := i18n.Resolve(i18n.IAM)

	out := make([]languageContent, 0, len(languages))
	for _, language := range languages {
		out = append(out, newLanguageContent(language, text[language.ID][string(i18n.IAM)], english))
	}

	c.JSON(http.StatusOK, contentResponse{Messages: model.MailMessageSpecs, Languages: out})
}

func (h *Handler) SaveContent(c *gin.Context) {
	language, err := h.store.Language(c.Request.Context(), c.Param("code"))
	if errors.Is(err, store.ErrNotFound) {
		respond.Fail(c, respond.LanguageNotFound)
		return
	}
	if err != nil {
		respond.Failure(c, h.log, err, "loading a language failed")
		return
	}

	var req contentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	if err := req.validate(); err != nil {
		respond.Failure(c, h.log, err, "validating email content failed")
		return
	}

	if err := h.store.SaveTranslationKeys(c.Request.Context(), language, string(i18n.IAM), req.Messages); err != nil {
		respond.Failure(c, h.log, err, "saving email content failed")
		return
	}

	h.audit.RecordWith(c, "mail.content_updated", contentTargetType, language.Code, map[string]any{
		"language": language.Code, "keys": len(req.Messages),
	})

	messages, err := h.store.Translation(c.Request.Context(), language.ID, string(i18n.IAM))
	if err != nil {
		respond.Failure(c, h.log, err, "loading a translation failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"language": newLanguageContent(*language, messages, i18n.Resolve(i18n.IAM)),
	})
}
