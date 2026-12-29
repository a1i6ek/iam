package model

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"time"

	"github.com/a1i6ek/iam/internal/crypto/jose"
)

func NewClientID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate client id: %w", err)
	}

	return hex.EncodeToString(b[:]), nil
}

var ErrNoSecret = errors.New("a public client has no secret")

// MaxSecretOverlap is the longest a rotated secret keeps working beside its
// successor.
const MaxSecretOverlap = 7 * 24 * time.Hour

// IssueSecret makes a new secret. With an overlap, the one it replaces keeps
// working for that long, so the client can be given the new one first; with
// none it stops at once, and any older one kept from before goes too.
func (a *Application) IssueSecret(now time.Time, overlap time.Duration) (string, error) {
	if !a.HasSecret() {
		return "", ErrNoSecret
	}
	overlap = min(overlap, MaxSecretOverlap)

	if overlap > 0 && a.ClientSecretHash != "" {
		until := now.Add(overlap)
		a.PreviousSecretHash, a.PreviousSecretExpiresAt = a.ClientSecretHash, &until
	} else {
		a.PreviousSecretHash, a.PreviousSecretExpiresAt = "", nil
	}

	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate client secret: %w", err)
	}

	secret := base64.RawURLEncoding.EncodeToString(b[:])
	sum := sha256.Sum256([]byte(secret))

	a.ClientSecretHash = hex.EncodeToString(sum[:])
	a.SecretHint = secret[len(secret)-4:]
	a.SecretCreatedAt = &now

	return secret, nil
}

// CheckSecret reports whether a presented secret is the application's: its
// current one, or the one it replaced while that overlap lasts. Both are
// compared, in constant time.
func (a Application) CheckSecret(secret string, now time.Time) bool {
	sum := sha256.Sum256([]byte(secret))
	presented := []byte(hex.EncodeToString(sum[:]))

	current := a.ClientSecretHash != "" && subtle.ConstantTimeCompare(presented, []byte(a.ClientSecretHash)) == 1
	previous := a.PreviousSecretHash != "" && a.PreviousSecretExpiresAt != nil && now.Before(*a.PreviousSecretExpiresAt) &&
		subtle.ConstantTimeCompare(presented, []byte(a.PreviousSecretHash)) == 1

	return current || previous
}

// EndPreviousSecret stops the secret a rotation replaced working now,
// instead of when its overlap ends. It reports whether there was one.
func (a *Application) EndPreviousSecret(now time.Time) bool {
	live := a.PreviousSecretHash != "" && a.PreviousSecretExpiresAt != nil && now.Before(*a.PreviousSecretExpiresAt)
	a.PreviousSecretHash, a.PreviousSecretExpiresAt = "", nil
	return live
}

func (a Application) SameKeys(other Application) bool {
	return a.JWKSURI == other.JWKSURI && slices.EqualFunc(a.JWKS, other.JWKS, func(x, y jose.JWK) bool {
		tx, errX := jose.Thumbprint(x)
		ty, errY := jose.Thumbprint(y)
		return errX == nil && errY == nil && tx == ty
	})
}

func (a Application) checkKeys() error {
	switch {
	case len(a.JWKS) > 0 && a.JWKSURI != "":
		return fmt.Errorf("give jwks or jwks_uri, not both")
	case len(a.JWKS) > MaxClientKeys:
		return fmt.Errorf("jwks: at most %d keys", MaxClientKeys)
	}

	for i, jwk := range a.JWKS {
		if jwk.Use != "" && jwk.Use != "sig" {
			return fmt.Errorf("jwks: key %d is not a signing key (use %q)", i+1, jwk.Use)
		}
		if jwk.Algorithm != "" && !slices.Contains(jose.Algorithms, jwk.Algorithm) {
			return fmt.Errorf("jwks: key %d is for %s; ES256, PS256 and RS256 are accepted", i+1, jwk.Algorithm)
		}
		if _, err := jose.ParseJWK(jwk); err != nil {
			return fmt.Errorf("jwks: key %d: %w", i+1, err)
		}
	}

	if a.JWKSURI != "" {
		parsed, err := url.Parse(a.JWKSURI)
		if err != nil || !parsed.IsAbs() || parsed.Host == "" || parsed.Fragment != "" {
			return fmt.Errorf("jwks_uri must be an absolute URL")
		}
		if parsed.Scheme != "https" && !(parsed.Scheme == "http" && loopback(parsed.Hostname())) {
			return fmt.Errorf("jwks_uri must use https, unless it is on localhost")
		}
	}

	return nil
}
