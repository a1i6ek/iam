package http

import (
	"net"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/config"
	"github.com/a1i6ek/iam/internal/http/admin/collection"
)

func authSite(cfg config.Config, routes []gin.RouteInfo) collection.Site {
	return collection.Site{
		Name:        "Auth API",
		Variable:    "auth_url",
		BaseURL:     strings.TrimRight(cfg.Issuer, "/"),
		Description: "OAuth 2.0 and OpenID Connect at the issuer, and the API the sign-in pages call with their cookies.",
		Routes:      routes,
	}
}

// mySite points at the My API's own listener: the account app passes on
// only its own session's token, so a token from elsewhere is sent there.
func mySite(cfg config.Config, routes []gin.RouteInfo) collection.Site {
	return collection.Site{
		Name:        "My API",
		Variable:    "my_url",
		BaseURL:     "http://" + loopback(cfg.MyAddr),
		Description: "The signed-in person's own account, with a token for " + brand.MyAPIIdentifier + " (my.read, my.write) in my_token. The API listens only on IAM_MY_ADDR, so it is reached from the machine it runs on.",
		Auth:        collection.MyToken,
		Flat:        true,
		Routes:      routes,
	}
}

// loopback names a listener bound to every address by its loopback one.
func loopback(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}

func adminSite(cfg config.Config, routes []gin.RouteInfo) collection.Site {
	return collection.Site{
		Name:        "Admin API",
		Variable:    "admin_url",
		BaseURL:     strings.TrimRight(cfg.AdminURL, "/"),
		Description: "Managing everything, with an admin API token in admin_token: run \"Get an admin API token\" first, with a machine application's client_id and client_secret.",
		Auth:        collection.AdminToken,
		Routes:      routes,
	}
}

func apiCatalog(cfg config.Config, others []collection.Site, admin []gin.RouteInfo) collection.Catalog {
	return collection.Catalog{
		Name:     strings.ToUpper(brand.Slug) + " API",
		Resource: brand.AdminAPIIdentifier,
		Sites:    append([]collection.Site{adminSite(cfg, admin)}, others...),
	}
}
