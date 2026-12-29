package model

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// AllowsRedirect is whether uri is one of the application's redirect URIs.
// Matching is exact, but a desktop app's loopback URI matches on any port: the
// app opens whichever port is free when it signs in (RFC 8252 §7.3). Only
// 127.0.0.1 and [::1] are loosened so; localhost matches exactly or not at
// all, since a resolver may point it elsewhere (RFC 8252 §8.3).
func (a Application) AllowsRedirect(uri string) bool {
	if slices.Contains(a.RedirectURIs, uri) {
		return true
	}
	if a.Profile != ProfileDesktop {
		return false
	}

	sent, err := url.Parse(uri)
	if err != nil || sent.Scheme != "http" || !loopbackAddress(sent.Hostname()) {
		return false
	}

	for _, registered := range a.RedirectURIs {
		want, err := url.Parse(registered)
		if err != nil || want.Scheme != "http" || !loopbackAddress(want.Hostname()) {
			continue
		}
		if want.Hostname() == sent.Hostname() && want.Path == sent.Path && want.RawQuery == sent.RawQuery && sent.User == nil && sent.Fragment == "" {
			return true
		}
	}

	return false
}

// checkRedirectURI enforces RFC 9700 and the profile: absolute, no fragment or
// wildcard; https, or http on loopback, for a web app or an SPA; a claimed
// https address or a private-use scheme for a mobile app (RFC 8252), or Expo
// Go's while it is developed; and a loopback address or a private-use scheme
// for a desktop app, never localhost, which a resolver may point elsewhere
// (RFC 8252 §8.3).
func (a Application) checkRedirectURI(raw string) error {
	kind := a.Profile

	if strings.Contains(raw, "*") {
		return fmt.Errorf("%q: wildcards are not allowed, redirect URIs are matched exactly", raw)
	}

	parsed, err := url.Parse(raw)
	if err != nil || !parsed.IsAbs() {
		return fmt.Errorf("%q is not an absolute URI", raw)
	}

	if parsed.Fragment != "" || strings.Contains(raw, "#") {
		return fmt.Errorf("%q must not have a fragment", raw)
	}

	switch parsed.Scheme {
	case "https":
		if parsed.Host == "" {
			return fmt.Errorf("%q has no host", raw)
		}
		if kind == ProfileDesktop {
			return fmt.Errorf("%q: a desktop app is sent back to a loopback address, such as http://127.0.0.1/callback, or a private-use scheme", raw)
		}
		return nil
	case "http":
		switch {
		case kind == ProfileDesktop && loopbackAddress(parsed.Hostname()):
			return nil
		case kind == ProfileDesktop && loopback(parsed.Hostname()):
			return fmt.Errorf("%q: use 127.0.0.1 or [::1], not localhost, which a resolver may point elsewhere", raw)
		case kind == ProfileNative && loopback(parsed.Hostname()):
			return fmt.Errorf("%q: a mobile app is sent back to https or a private-use scheme; a loopback address is a desktop app's", raw)
		case loopback(parsed.Hostname()):
			return nil
		}
		return fmt.Errorf("%q must use https, unless it is on localhost", raw)
	case "exp", "exps":
		// Expo Go's: the scheme is shared by every app it runs, and the
		// address names a developer's machine. A development build, of Expo,
		// Flutter or a native app, has the app's own scheme instead.
		if kind == ProfileNative {
			return fmt.Errorf("%q is Expo Go's, which any app it runs answers: use the app's own private-use scheme, such as com.example.shop:/callback, which its development builds have too", raw)
		}
		return fmt.Errorf("%q must use https", raw)
	default:
		// A private-use scheme is a reverse domain name, so it has a dot in
		// it and cannot be mistaken for javascript: or data:.
		if (kind == ProfileNative || kind == ProfileDesktop) && strings.Contains(parsed.Scheme, ".") {
			return nil
		}
		return fmt.Errorf("%q must use https", raw)
	}
}

func checkLogoutURI(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || !parsed.IsAbs() || parsed.Host == "" {
		return fmt.Errorf("%q is not an absolute URL", raw)
	}

	if parsed.Fragment != "" || strings.Contains(raw, "#") {
		return fmt.Errorf("%q must not have a fragment", raw)
	}

	switch {
	case parsed.Scheme == "https":
		return nil
	case parsed.Scheme == "http" && loopback(parsed.Hostname()):
		return nil
	default:
		return fmt.Errorf("%q must use https, unless it is on localhost", raw)
	}
}

func loopback(host string) bool {
	return host == "localhost" || loopbackAddress(host)
}

func loopbackAddress(host string) bool {
	return host == "127.0.0.1" || host == "::1"
}

// AllowsOrigin is whether a browser on origin may call the provider's endpoints
// for this client. A request with no Origin is not a browser's and is not asked
// about. A machine's credential never belongs in a browser; a web or SPA app
// allows the origins it lists, or its redirect URIs' when it lists none; a
// mobile or desktop app, whose web views send origins of their own, only what it
// lists, or any when it lists none.
func (a Application) AllowsOrigin(origin string) bool {
	origin = strings.ToLower(strings.TrimSpace(origin))
	switch {
	case a.Profile == ProfileMachine:
		return false
	case len(a.AllowedOrigins) > 0:
		return slices.Contains(a.AllowedOrigins, origin)
	case a.Profile == ProfileWeb || a.Profile == ProfileSPA:
		return slices.Contains(a.RedirectOrigins(), origin)
	default:
		return true
	}
}

// RedirectOrigins are the origins of the web addresses among its redirect
// URIs: what a web or SPA app allows when it lists no origins.
func (a Application) RedirectOrigins() []string {
	out := []string{}
	for _, uri := range a.RedirectURIs {
		parsed, err := url.Parse(uri)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
			continue
		}
		origin := originOf(parsed)
		if !slices.Contains(out, origin) {
			out = append(out, origin)
		}
	}
	return out
}

// checkOrigin holds a listed origin to what a browser sends: a scheme and a
// host, no path and no wildcard; https, or http on this machine while it is
// developed. A mobile app's web view may name its own scheme.
func (a Application) checkOrigin(origin string) error {
	parsed, err := url.Parse(origin)
	switch {
	case err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.Opaque != "":
		return fmt.Errorf("%q is not an origin: write scheme://host, with a port if it has one", origin)
	case strings.Contains(parsed.Host, "*"):
		return fmt.Errorf("%q: list each origin; wildcards are not allowed", origin)
	case parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.User != nil:
		return fmt.Errorf("%q is not an origin: it has no path, query or fragment", origin)
	case parsed.Scheme == "https":
		return nil
	case parsed.Scheme == "http" && loopback(parsed.Hostname()):
		return nil
	case parsed.Scheme != "http" && a.Profile == ProfileNative:
		return nil
	default:
		return fmt.Errorf("%q must use https, unless it is on localhost", origin)
	}
}

// tidyOrigins writes origins as browsers send them: lower case, no trailing
// slash, no default port; each once.
func tidyOrigins(origins []string) []string {
	out := []string{}
	for _, origin := range origins {
		origin = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(origin)), "/")
		if parsed, err := url.Parse(origin); err == nil && parsed.Scheme != "" && parsed.Host != "" && parsed.Path == "" {
			origin = originOf(parsed)
		}
		if origin != "" && !slices.Contains(out, origin) {
			out = append(out, origin)
		}
	}
	return out
}

// originOf is a URL's origin as a browser sends it in Origin: scheme and
// host, lower case, with the port only when it is not the scheme's default.
func originOf(u *url.URL) string {
	scheme, host, port := strings.ToLower(u.Scheme), strings.ToLower(u.Hostname()), u.Port()
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port == "" || (scheme == "https" && port == "443") || (scheme == "http" && port == "80") {
		return scheme + "://" + host
	}
	return scheme + "://" + host + ":" + port
}

func tidyURIs(uris []string) []string {
	out := []string{}
	for _, uri := range uris {
		uri = strings.TrimSpace(uri)
		if uri != "" && !slices.Contains(out, uri) {
			out = append(out, uri)
		}
	}

	return out
}
