package outbound

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

const maxOutboundRedirects = 5

var ErrBlockedAddress = errors.New("oidc: refusing to connect to a non-public address")

// NewFederationClient is the client for every call to an admin- or
// user-supplied URL. It refuses private, link-local, shared, unspecified and
// multicast addresses at every dial and redirect, checked on the resolved IP,
// so no such URL reaches the server's own network. Loopback is allowed only
// in development.
func NewFederationClient(timeout time.Duration, allowLoopback bool) *http.Client {
	dialer := &net.Dialer{Timeout: timeout}
	dialer.Control = func(_, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return err
		}
		ip := net.ParseIP(host)
		if ip == nil || blockedAddress(ip) || ip.IsLoopback() && !allowLoopback {
			return ErrBlockedAddress
		}
		return nil
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: &http.Transport{DialContext: dialer.DialContext},
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) >= maxOutboundRedirects {
				return errors.New("oidc: too many redirects")
			}
			return nil
		},
	}
}

func blockedAddress(ip net.IP) bool {
	if embedded := embeddedIPv4(ip); embedded != nil {
		return embedded.IsLoopback() || blockedAddress(embedded)
	}
	for _, reserved := range reservedRanges {
		if reserved.Contains(ip) {
			return true
		}
	}
	return ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified()
}

var reservedRanges = func() []*net.IPNet {
	var ranges []*net.IPNet
	for _, cidr := range []string{
		"0.0.0.0/8",
		"100.64.0.0/10",
		"192.0.0.0/24",
		"198.18.0.0/15",
		"240.0.0.0/4",
		"64:ff9b:1::/48",
		"2001::/32",
	} {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			panic(err)
		}
		ranges = append(ranges, network)
	}
	return ranges
}()

var (
	nat64     = &net.IPNet{IP: net.ParseIP("64:ff9b::"), Mask: net.CIDRMask(96, 128)}
	sixToFour = &net.IPNet{IP: net.ParseIP("2002::"), Mask: net.CIDRMask(16, 128)}
)

func embeddedIPv4(ip net.IP) net.IP {
	if ip.To4() != nil {
		return nil
	}
	switch {
	case nat64.Contains(ip):
		return net.IPv4(ip[12], ip[13], ip[14], ip[15])
	case sixToFour.Contains(ip):
		return net.IPv4(ip[2], ip[3], ip[4], ip[5])
	}
	return nil
}

func OnLoopback(address string) bool {
	parsed, err := url.Parse(address)
	if err != nil {
		return false
	}
	host := parsed.Hostname()
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
