package signin

import (
	"context"
	"encoding/hex"
	"net"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/model"
)

// Users' sign-ins are throttled, never locked: every attempt is counted
// before it is checked, against the address typed (so an unknown address
// counts the same) and the caller's network, and each failure past a few
// waits longer. A browser that signed in before (model.KnownBrowser) has a
// budget of its own, so a stranger keeps only strangers waiting.

const (
	throttlePurpose     = "sign-in throttle"
	knownBrowserPurpose = "user known browser"
)

type signInKeys struct {
	keys []model.ThrottleKey
	// account is the key a success forgets; network is the one it only
	// gives its attempt back to; address is the address typed, which a
	// proof of the address forgets too.
	account string
	network model.ThrottleKey
	address string
}

func (s *Service) keysFor(email string, client authreq.Client) signInKeys {
	address := "email:" + s.accountKey(email)
	account := address

	normalized := model.NormalizeEmail(email)
	if browser := model.KnownBrowser(s.sealer, knownBrowserPurpose, client.KnownBrowser, normalized, s.now()); browser != "" {
		account = "browser:" + s.browserKey(browser, normalized)
	}

	network := model.ThrottleKey{Key: "network:" + networkOf(client.IP), Free: model.ThrottleFreeNetwork}

	return signInKeys{
		keys:    []model.ThrottleKey{{Key: account, Free: model.ThrottleFree}, network},
		account: account,
		network: network,
		address: address,
	}
}

func (s *Service) reserve(ctx context.Context, keys signInKeys) (bool, error) {
	return s.store.ReserveSignIn(ctx, keys.keys, s.now())
}

// succeeded forgets the attempts against the address typed, and gives the
// network back the one this took.
func (s *Service) succeeded(ctx context.Context, keys signInKeys) error {
	if err := s.store.ClearSignIn(ctx, keys.account); err != nil {
		return err
	}
	return s.store.ReturnSignIn(ctx, keys.network)
}

func (s *Service) passwordRight(ctx context.Context, keys signInKeys) error {
	return s.store.ReturnSignIn(ctx, keys.network)
}

// accountKey names an address typed without naming it: a keyed hash of it
// as it is compared.
func (s *Service) accountKey(email string) string {
	tag := s.sealer.Tag(throttlePurpose, []byte(model.NormalizeEmail(email)))
	return hex.EncodeToString(tag[:16])
}

func (s *Service) browserKey(browser, normalized string) string {
	tag := s.sealer.Tag(throttlePurpose, []byte("browser\x00"+browser+"\x00"+normalized))
	return hex.EncodeToString(tag[:16])
}

func networkOf(address string) string {
	ip := net.ParseIP(address)
	if ip == nil || ip.To4() != nil {
		return address
	}
	return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
}
