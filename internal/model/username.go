package model

import (
	"errors"
	"math/rand/v2"
	"regexp"
	"strings"
)

var ErrUsernameInvalid = errors.New("a username is 3 to 32 letters, digits, dots and underscores")

const (
	MinUsernameLength = 3
	MaxUsernameLength = 32
)

var username = regexp.MustCompile(`^[a-z0-9][a-z0-9_.]{2,31}$`)

func NormalizeUsername(typed string) (string, error) {
	name := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(typed), "@"))
	if !username.MatchString(name) {
		return "", ErrUsernameInvalid
	}
	return name, nil
}

const usernameFallback = "user"

func UsernameBase(email string) string {
	local, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(email)), "@")
	local, _, _ = strings.Cut(local, "+")

	var name strings.Builder
	for _, r := range local {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '.':
			name.WriteRune(r)
		case r == '-':
			name.WriteRune('_')
		}
	}

	base := strings.TrimLeft(name.String(), "_.")
	if base == "" {
		return usernameFallback
	}
	return base[:min(len(base), MaxUsernameLength-usernameDigitsMax)]
}

const usernameDigitsMax = 6

func UsernameStandsAlone(base string) bool {
	return base != usernameFallback && len(base) >= MinUsernameLength
}

func UsernameWithDigits(base string, attempt int) string {
	digits := min(4+attempt/3, usernameDigitsMax)
	var suffix strings.Builder
	for range digits {
		suffix.WriteByte(byte('0' + rand.IntN(10)))
	}
	return base + suffix.String()
}
