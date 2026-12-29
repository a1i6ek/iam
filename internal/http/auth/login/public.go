package login

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/validate"
	"github.com/a1i6ek/iam/internal/store"
)

func (h *Handler) Request(c *gin.Context) {
	pending, err := h.oauth.Pending(c.Request.Context(), c.Param("handle"))
	if err != nil {
		h.fail(c, err, "loading a sign-in request failed")
		return
	}

	c.JSON(http.StatusOK, newRequestResponse(pending))
}

func (h *Handler) Application(c *gin.Context) {
	app, err := h.authreq.ApplicationByClientID(c.Request.Context(), c.Param("client_id"))
	if errors.Is(err, store.ErrNotFound) {
		respond.Fail(c, respond.ApplicationNotFound)
		return
	}
	if err != nil {
		h.fail(c, err, "loading an application failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"application": app})
}

func (h *Handler) Organization(c *gin.Context) {
	organization, err := h.authreq.Organization(c.Request.Context())
	if err != nil {
		h.fail(c, err, "loading the organization failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"organization": organization})
}

func (h *Handler) OrganizationLogo(c *gin.Context) {
	logo, err := h.authreq.OrganizationLogo(c.Request.Context())
	if errors.Is(err, store.ErrNotFound) {
		respond.Fail(c, respond.OrganizationLogoNotFound)
		return
	}
	if err != nil {
		h.fail(c, err, "loading the organization logo failed")
		return
	}

	respond.Image(c, logo.ContentType, logo.Data, logo.Version, false)
}

func (h *Handler) LoginOptions(c *gin.Context) {
	options, err := h.signin.LoginOptions(c.Request.Context(), c.Query("request"))
	if err != nil {
		h.fail(c, err, "loading the login options failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"login": options})
}

func (h *Handler) Languages(c *gin.Context) {
	languages, fallback, err := h.signin.Languages(c.Request.Context())
	if err != nil {
		h.fail(c, err, "listing languages failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"languages": languages, "default": fallback})
}

func (h *Handler) LanguageText(c *gin.Context) {
	language, messages, err := h.signin.LanguageText(c.Request.Context(), c.Param("code"))
	if errors.Is(err, store.ErrNotFound) {
		respond.Fail(c, respond.LanguageNotFound)
		return
	}
	if err != nil {
		h.fail(c, err, "loading a language failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"language": language, "messages": messages})
}

func (h *Handler) SocialProviders(c *gin.Context) {
	providers, err := h.federation.SocialButtons(c.Request.Context())
	if err != nil {
		h.fail(c, err, "listing social providers failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"providers": providers})
}

func (h *Handler) SSOButtons(c *gin.Context) {
	buttons, available, err := h.federation.SSOButtons(c.Request.Context())
	if err != nil {
		h.fail(c, err, "listing single sign-on connections failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"connections": buttons, "available": available})
}

func (h *Handler) DiscoverSSO(c *gin.Context) {
	var req discoverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}
	if err := validate.Struct(req); err != nil {
		respond.Failure(c, h.log, err, "validating a single sign-on lookup failed")
		return
	}

	connection, enforced, err := h.federation.DiscoverSSO(c.Request.Context(), req.Email)
	if errors.Is(err, store.ErrNotFound) {
		respond.Fail(c, noSSOConnection)
		return
	}
	if err != nil {
		h.fail(c, err, "finding a single sign-on connection failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"connection": connection, "enforced": enforced})
}
