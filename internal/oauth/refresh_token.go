package oauth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/crypto/jose"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

// A refresh token is its family's id, 256 random bits and this server's
// signature over both. The family keeps only the live token's hash, so the
// signature is what tells a token that was replaced, whose return ends the
// family, from one somebody made up with a family's id, which must not: an
// access token names its family to every API that reads it (`fid`).
//
// The signature alone opens nothing: only the live token's hash does. It is
// keyed by the installation's own key, so it outlasts IAM_SECRET_KEY.
const (
	refreshTokenPrefix  = "r1."
	refreshTokenPurpose = "refresh token"

	refreshSecretSize    = 32
	refreshSignatureSize = 32
	refreshTokenSize     = len(uuid.UUID{}) + refreshSecretSize + refreshSignatureSize
)

func (s *Service) mintRefreshToken(family uuid.UUID) (string, error) {
	secret := make([]byte, refreshSecretSize)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}

	body := append(family[:], secret...)
	return refreshTokenPrefix + base64.RawURLEncoding.EncodeToString(append(body, s.signRefreshToken(body)...)), nil
}

func (s *Service) signRefreshToken(body []byte) []byte {
	return s.sealer.Tag(refreshTokenPurpose, body)
}

// refreshFamilyOf is the row a refresh token of this server's names; false
// for anything it did not sign.
func (s *Service) refreshFamilyOf(token string) (uuid.UUID, bool) {
	encoded, ok := strings.CutPrefix(token, refreshTokenPrefix)
	if !ok {
		return uuid.Nil, false
	}
	// Strict: one token is one string, or its hash would say otherwise.
	raw, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil || len(raw) != refreshTokenSize {
		return uuid.Nil, false
	}

	body, signature := raw[:refreshTokenSize-refreshSignatureSize], raw[refreshTokenSize-refreshSignatureSize:]
	if !hmac.Equal(signature, s.signRefreshToken(body)) {
		return uuid.Nil, false
	}
	return uuid.UUID(body[:len(uuid.UUID{})]), true
}

// findRefreshToken is the family a token belongs to, live or replaced:
// store.ErrNotFound for one this server never issued.
func (s *Service) findRefreshToken(ctx context.Context, token string) (*model.RefreshToken, error) {
	id, ok := s.refreshFamilyOf(token)
	if !ok {
		return nil, store.ErrNotFound
	}
	return s.store.RefreshToken(ctx, id)
}

// replacedWhere binds a replaced token's successor to its family's row. It is
// not in model/sealed.go: sealed to the replaced token, it is never resealed.
func replacedWhere(family uuid.UUID) jose.Context {
	return jose.Bind("refresh_tokens", "replaced", family)
}

// replacedNow remembers `token` as replaced by `next`, for a retry.
func (s *Service) replacedNow(family uuid.UUID, token, next string, now time.Time) (model.ReplacedToken, error) {
	sealed, err := s.sealer.SealTo(token, replacedWhere(family), []byte(next))
	return model.ReplacedToken{Hash: model.HashSecret(token), At: now, Next: sealed}, err
}
