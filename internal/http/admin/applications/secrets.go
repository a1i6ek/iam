package applications

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/model"
)

// RotateSecret replaces a confidential client's secret. With an overlap the
// old one keeps working that long, so the app can be given the new one
// first; without, it stops at once. The body may be left out.
func (h *Handler) RotateSecret(c *gin.Context) {
	app, ok := h.find(c, model.PermApplicationsWrite)
	if !ok {
		return
	}
	if !h.changeable(c, app) {
		return
	}

	var req rotateRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			respond.Fail(c, respond.InvalidBody)
			return
		}
	}
	overlap, err := req.overlap()
	if err != nil {
		respond.Failure(c, h.log, err, "reading a secret rotation failed")
		return
	}

	before := *app
	secret, err := app.IssueSecret(time.Now(), overlap)
	if errors.Is(err, model.ErrNoSecret) {
		respond.Fail(c, noSecret)
		return
	}
	if err != nil {
		respond.Failure(c, h.log, err, "making a client secret failed")
		return
	}

	if err := h.store.SaveApplication(c.Request.Context(), &before, app); err != nil {
		respond.Failure(c, h.log, err, "saving the new secret failed")
		return
	}

	h.audit.RecordWith(c, "application.secret_rotated", targetType, app.ID.String(), map[string]any{"overlap_seconds": int(overlap.Seconds())})

	c.JSON(http.StatusOK, newSecretResponse(h.withCount(c, app), secret))
}

// EndPreviousSecret stops the secret the last rotation replaced working now,
// rather than when the overlap chosen for it ends: once every copy of the
// application has the new one, or at once when the old one leaked.
func (h *Handler) EndPreviousSecret(c *gin.Context) {
	app, ok := h.find(c, model.PermApplicationsWrite)
	if !ok {
		return
	}
	if !h.changeable(c, app) {
		return
	}

	before := *app
	if !app.EndPreviousSecret(time.Now()) {
		respond.Fail(c, noPreviousSecret)
		return
	}

	if err := h.store.SaveApplication(c.Request.Context(), &before, app); err != nil {
		respond.Failure(c, h.log, err, "ending the previous secret failed")
		return
	}

	h.audit.Record(c, "application.previous_secret_ended", targetType, app.ID.String())

	c.JSON(http.StatusOK, newSecretResponse(h.withCount(c, app), ""))
}

func issueIfNeeded(app *model.Application) (string, error) {
	if !app.HasSecret() || app.ClientSecretHash != "" {
		return "", nil
	}

	return app.IssueSecret(time.Now(), 0)
}
