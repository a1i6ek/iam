package signin

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/a1i6ek/iam/internal/authreq"
)

const breachTimeout = 2 * time.Second

var ErrPasswordBreached = authreq.NewProblem("password_breached")

func (s *Service) PasswordBreached(ctx context.Context, password string) bool {
	if s.pwnedURL == "" {
		return false
	}

	sum := sha1.Sum([]byte(password))
	digest := strings.ToUpper(hex.EncodeToString(sum[:]))
	prefix, suffix := digest[:5], digest[5:]

	ask, cancel := context.WithTimeout(ctx, breachTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ask, http.MethodGet, strings.TrimRight(s.pwnedURL, "/")+"/range/"+prefix, nil)
	if err != nil {
		return false
	}
	request.Header.Set("Add-Padding", "true")

	response, err := s.breachClient.Do(request)
	if err != nil {
		s.log.Warn("the breached password check did not answer; letting the password through", "error", err)
		return false
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return false
	}

	lines := bufio.NewScanner(response.Body)
	for lines.Scan() {
		found, count, ok := strings.Cut(strings.TrimSpace(lines.Text()), ":")
		if ok && strings.EqualFold(found, suffix) && count != "0" {
			return true
		}
	}
	// An answer cut off part way said nothing about the rest of the range:
	// let the password through, as when the API does not answer, but say so.
	if err := lines.Err(); err != nil {
		s.log.Warn("the breached password check's answer was cut off; letting the password through", "error", err)
	}

	return false
}

func (s *Service) refuseBreached(ctx context.Context, password string) error {
	if s.PasswordBreached(ctx, password) {
		return ErrPasswordBreached
	}
	return nil
}
