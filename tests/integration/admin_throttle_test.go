package integration

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/config"
	"github.com/a1i6ek/iam/internal/crypto/totp"
)

func wrongCodeFor(t *testing.T, secret string) string {
	t.Helper()

	accepted := []string{}
	for step := -totp.Skew - 1; step <= totp.Skew+1; step++ {
		accepted = append(accepted, codeFor(t, secret, time.Now().Add(time.Duration(step)*totp.Period)))
	}

	for i := 0; ; i++ {
		if code := fmt.Sprintf("%06d", i); !slices.Contains(accepted, code) {
			return code
		}
	}
}

func TestLiveAdminCodeGuessesReachTheThrottle(t *testing.T) {
	t.Parallel()

	s := newLiveServerWith(t, func(cfg *config.Config) { cfg.AdminMFARequired = true })

	root := s.client()
	root.must(http.StatusCreated, http.MethodPost, "/setup", map[string]string{
		"email": superEmail, "password": superPassword, "first_name": "Root",
	}, nil)
	root.loginAnswer(superEmail, superPassword)
	var begun struct {
		Enrolment struct {
			Secret string `json:"secret"`
		} `json:"enrolment"`
	}
	root.must(http.StatusOK, http.MethodPost, "/mfa/totp", nil, &begun)
	secret := begun.Enrolment.Secret
	var confirmed struct {
		RecoveryCodes []string `json:"recovery_codes"`
	}
	root.must(http.StatusOK, http.MethodPost, "/mfa/totp/confirm", map[string]string{"code": codeFor(t, secret, time.Now())}, &confirmed)

	for i := range 6 {
		laptop := s.client()
		if _, answer := laptop.loginAnswer(superEmail, superPassword); answer.Next != "mfa" {
			t.Fatalf("sign-in %d next = %q, want mfa", i+1, answer.Next)
		}
		laptop.must(http.StatusOK, http.MethodPost, "/auth/mfa", map[string]string{"code": confirmed.RecoveryCodes[i]}, nil)
	}

	wrong := wrongCodeFor(t, secret)
	attacker := s.client()
	for range 3 {
		attacker.loginAnswer(superEmail, superPassword)
		for range 4 {
			attacker.do(http.MethodPost, "/auth/mfa", map[string]string{"code": wrong}, nil)
		}
	}

	if status, _ := attacker.loginAnswer(superEmail, superPassword); status == http.StatusOK {
		t.Error("the password still signs in after a dozen wrong codes, want the account waiting")
	}
	next := codeFor(t, secret, time.Now().Add(totp.Period))
	if status := attacker.do(http.MethodPost, "/auth/mfa", map[string]string{"code": next}, nil); status == http.StatusOK {
		t.Error("the right code still signed in after a dozen wrong ones, want the account waiting")
	}
}

func TestLiveUserCurrentPasswordGuessesAreThrottled(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)

	laptop := f.s.browser()
	if status := laptop.account(http.MethodPost, "/login", map[string]string{"email": adaEmail, "password": adaPassword}, nil); status != http.StatusOK {
		t.Fatalf("login = %d", status)
	}

	for range 6 {
		var refused problemBody
		laptop.account(http.MethodPost, "/password", map[string]string{"current_password": adaPassword, "new_password": adaPassword}, &refused)
		if refused.Code != "password_unchanged" {
			t.Fatalf("the right password, unchanged = %+v, want password_unchanged", refused)
		}
	}

	for i := range 5 {
		laptop.account(http.MethodPost, "/password", map[string]string{"current_password": fmt.Sprintf("guess-%d-password", i), "new_password": "irrelevant-123"}, nil)
	}

	if status := laptop.account(http.MethodPost, "/password", map[string]string{"current_password": adaPassword, "new_password": "taken-over-password"}, nil); status != http.StatusBadRequest {
		t.Errorf("the right current password after five wrong ones = %d, want 400", status)
	}

}

func TestLiveAdminCurrentPasswordGuessesAreThrottled(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	root := s.superAdmin()

	for i := range 5 {
		root.do(http.MethodPost, "/me/password", map[string]string{"current_password": fmt.Sprintf("guess-%d-password", i), "new_password": "irrelevant-password-1"}, nil)
	}

	if status := root.do(http.MethodPost, "/me/password", map[string]string{"current_password": superPassword, "new_password": "taken-over-password-1"}, nil); status != http.StatusBadRequest {
		t.Errorf("the right current password on a waiting account = %d, want 400", status)
	}
	if status := root.login(superEmail, superPassword); status == http.StatusOK {
		t.Error("signing in again in the guessing browser = 200, want it waiting")
	}
	if status := s.client().login(superEmail, superPassword); status != http.StatusOK {
		t.Errorf("signing in from another browser = %d, want 200: a session's guesses keep only its own browser waiting", status)
	}
}

func TestLiveAnUnknownAdminUsernameIsCountedLikeAKnownOne(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	s.client().must(http.StatusCreated, http.MethodPost, "/setup", map[string]string{
		"email": superEmail, "password": superPassword, "first_name": "Root",
	}, nil)

	failures := func() []int {
		var counts []int
		if err := s.db.Raw("SELECT failures FROM sign_in_throttles WHERE key LIKE 'admin:%' ORDER BY failures").Scan(&counts).Error; err != nil {
			t.Fatal(err)
		}
		return counts
	}

	guesser := s.client()
	for range 2 {
		if status, _ := guesser.loginAnswer(superEmail, "wrong-password-123"); status != http.StatusUnauthorized {
			t.Fatalf("a wrong password = %d, want 401", status)
		}
		if status, _ := guesser.loginAnswer("nobody@example.com", "wrong-password-123"); status != http.StatusUnauthorized {
			t.Fatalf("an unknown username = %d, want 401", status)
		}
	}

	if got := failures(); !slices.Equal(got, []int{2, 2}) {
		t.Errorf("the counts = %v, want the known and the unknown username at 2 each", got)
	}
}

func TestLiveAKnownBrowserSignsAnAdministratorInPastAStrangersGuesses(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	root := s.superAdmin()

	stranger := s.client()
	for range 6 {
		if status := stranger.login(superEmail, "wrong-password"); status != http.StatusUnauthorized {
			t.Fatalf("a stranger's guess = %d, want 401", status)
		}
	}

	if status := s.client().login(superEmail, superPassword); status != http.StatusUnauthorized {
		t.Errorf("the right password from a browser never signed in = %d, want it waiting", status)
	}
	if status := root.login(superEmail, superPassword); status != http.StatusOK {
		t.Errorf("the right password from the administrator's browser = %d, want 200", status)
	}

	// Its own budget is a throttle still: its own failures make it wait.
	for range 5 {
		root.login(superEmail, "wrong-password")
	}
	if status := root.login(superEmail, superPassword); status != http.StatusUnauthorized {
		t.Errorf("the right password after the browser's own five failures = %d, want it waiting", status)
	}
}
