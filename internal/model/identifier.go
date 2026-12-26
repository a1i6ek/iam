package model

import (
	"errors"
	"net/mail"
	"strings"
)

type IdentifierKind string

const (
	IdentifierEmail IdentifierKind = "email"
	IdentifierPhone IdentifierKind = "phone"
)

const MaxIdentifierLength = 255

var ErrIdentifierInvalid = errors.New("type an email address, or a phone number with its country code")

func ParseIdentifier(typed string) (IdentifierKind, string, error) {
	typed = strings.TrimSpace(typed)
	if typed == "" || len(typed) > MaxIdentifierLength {
		return "", "", ErrIdentifierInvalid
	}

	if strings.Contains(typed, "@") {
		parsed, err := mail.ParseAddress(typed)
		if err != nil || parsed.Address != typed || parsed.Name != "" {
			return "", "", ErrIdentifierInvalid
		}
		return IdentifierEmail, NormalizeEmail(typed), nil
	}

	number, err := NormalizePhone(typed)
	if err != nil {
		return "", "", ErrIdentifierInvalid
	}
	return IdentifierPhone, number, nil
}
