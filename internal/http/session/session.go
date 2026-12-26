// Package session reads who is calling (an administrator, a user, or an admin
// API token) and guards routes by session and permission.
package session

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/admin"
	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/oauth"
)

// Cookie carries the admin session token, HttpOnly so script (and an XSS bug)
// cannot read it.
const Cookie = brand.AdminSessionCookie

const (
	adminKey   = "admin"
	sessionKey = "session_id"
)

func Set(c *gin.Context, token string, secure bool) {
	write(c, token, int(auth.SessionLifetime.Seconds()), secure)
}

func Clear(c *gin.Context, secure bool) {
	write(c, "", -1, secure)
}

func write(c *gin.Context, value string, maxAge int, secure bool) {
	writeCookie(c, cookie{name: Cookie, path: "/", sameSite: http.SameSiteLaxMode}, value, maxAge, secure)
}

// cookie is one of the session and sign-in cookies: its name without the
// prefix, and the path and SameSite it is set with over plain http.
type cookie struct {
	name     string
	path     string
	sameSite http.SameSite
}

// writeCookie sets a session or sign-in cookie. Over https it is named with
// brand.HostPrefix, which the browser holds to Secure, Path=/ and no Domain,
// so no sibling subdomain can plant or overwrite it. Over plain http, where
// a browser refuses the prefix, it keeps its bare name and its narrow path.
func writeCookie(c *gin.Context, which cookie, value string, maxAge int, secure bool) {
	name, path := which.name, which.path
	if secure {
		name, path = brand.HostPrefix+which.name, "/"
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: which.sameSite,
	})
}

// secureKey is where CookieMode leaves whether the site's cookies are
// the https ones.
const secureKey = "session_cookies_secure"

// CookieMode says, for every request a site's router answers, whether its session
// and sign-in cookies are the https ones, so each is read under the one name
// it is written under.
func CookieMode(secure bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(secureKey, secure)
		c.Next()
	}
}

// read is a session or sign-in cookie's value under the name this site
// writes it with — the __Host- one over https — or "" when the browser sent
// none, or two.
func read(c *gin.Context, name string) string {
	if c.GetBool(secureKey) {
		name = brand.HostPrefix + name
	}
	return single(c, name)
}

// sessionCookie is read for a session or sign-in cookie: none at all on a
// request that carries a bearer token. CSRF lets such a request through on
// its token alone, so it must never be judged by a cookie instead.
func sessionCookie(c *gin.Context, name string) string {
	if Bearer(c) != "" {
		return ""
	}
	return read(c, name)
}

func Require(service *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := Token(c)

		user, current, err := service.Authenticate(c.Request.Context(), token)
		if err != nil {
			respond.Abort(c, respond.NotSignedIn)
			return
		}

		c.Set(adminKey, user)
		c.Set(sessionKey, current.ID)

		c.Next()
	}
}

var tokenRefused = respond.Define(http.StatusUnauthorized, "token_refused", respond.Admin)

// RequireAny accepts an administrator's cookie or an admin API token, which
// wins. A token caller acts as a service admin with its token's permissions,
// never a super admin.
func RequireAny(service *auth.Service, provider *oauth.Service, log *slog.Logger) gin.HandlerFunc {
	cookie := Require(service)

	return func(c *gin.Context) {
		token := Bearer(c)
		if token == "" {
			cookie(c)
			return
		}

		caller, err := provider.AdminCaller(c.Request.Context(), token)
		if errors.Is(err, oauth.ErrTokenRefused) {
			c.Header("WWW-Authenticate", `Bearer realm="`+brand.Realm+`", error="invalid_token"`)
			respond.Abort(c, tokenRefused)
			return
		}
		if err != nil {
			respond.Failure(c, log, err, "checking an admin API token failed")
			c.Abort()
			return
		}

		c.Set(adminKey, model.ServiceAdmin(*caller.Application, caller.Permissions))
		c.Next()
	}
}

func RequestOf(c *gin.Context) auth.Request {
	return auth.Request{IP: c.ClientIP(), UserAgent: c.Request.UserAgent(), KnownBrowser: AdminKnownBrowser(c)}
}

// Bearer is the access token in the request's Authorization header, or ""
// when it carries none. Only the Bearer scheme is a token, here and to CSRF
// alike, so a request is judged by its token or by its cookie, never neither.
func Bearer(c *gin.Context) string {
	scheme, token, found := strings.Cut(c.GetHeader("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

// Token is the administrator's session cookie, or "" when absent or
// duplicated: a cookie planted from a sibling subdomain cannot stand in for it.
func Token(c *gin.Context) string {
	return sessionCookie(c, Cookie)
}

func RequireSetup(service *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := Token(c)

		user, _, state, err := service.Session(c.Request.Context(), token)
		if err != nil || (state != auth.StateSignedIn && state != auth.StateEnroll) {
			respond.Abort(c, respond.NotSignedIn)
			return
		}

		c.Set(adminKey, user)

		c.Next()
	}
}

func Can(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if admin := Admin(c); admin == nil || !admin.HasPermission(permission) {
			respond.Abort(c, respond.NotAllowed)
			return
		}

		c.Next()
	}
}

func CanAnywhere(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		admin := Admin(c)

		for _, permission := range permissions {
			if admin != nil && admin.HasPermissionAnywhere(permission) {
				c.Next()
				return
			}
		}

		respond.Abort(c, respond.NotAllowed)
	}
}

func Allowed(c *gin.Context, permission string, application uuid.UUID) bool {
	admin := Admin(c)

	return admin != nil && admin.HasPermissionFor(permission, &application)
}

func AllowedScope(c *gin.Context, permission string, application *uuid.UUID) bool {
	if application == nil {
		admin := Admin(c)
		return admin != nil && admin.HasPermission(permission)
	}

	return Allowed(c, permission, *application)
}

func SeesRole(c *gin.Context, role model.UserRole) bool {
	return role.Global() || Allowed(c, model.PermApplicationsRead, *role.ApplicationID)
}

func Reach(c *gin.Context, permission string) []uuid.UUID {
	admin := Admin(c)
	if admin == nil {
		return []uuid.UUID{}
	}

	all, ids := admin.ApplicationsWith(permission)
	if all {
		return nil
	}

	return ids
}

var superAdminOnly = respond.Define(http.StatusForbidden, "super_admin_only", respond.Admin)

func RequireSuperAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if admin := Admin(c); admin == nil || !admin.IsSuperAdmin() {
			respond.Abort(c, superAdminOnly)
			return
		}

		c.Next()
	}
}

func ID(c *gin.Context) uuid.UUID {
	id, _ := c.Get(sessionKey)
	current, _ := id.(uuid.UUID)

	return current
}

func Admin(c *gin.Context) *model.Admin {
	value, _ := c.Get(adminKey)
	admin, _ := value.(*model.Admin)

	return admin
}
