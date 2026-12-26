package model

import (
	"strings"
	"unicode/utf8"
)

func Truncate(value string, max int) string {
	value = strings.ToValidUTF8(value, "")
	if len(value) <= max {
		return value
	}

	for max > 0 && !utf8.RuneStart(value[max]) {
		max--
	}

	return value[:max]
}
