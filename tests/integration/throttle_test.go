package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/config"
	"github.com/a1i6ek/iam/internal/crypto/totp"
	"github.com/a1i6ek/iam/internal/model"
)

func throttledFixture(t *testing.T) *oauthFixture {
	return newOAuthFixtureWith(t, func(cfg *config.Config) {
		cfg.TrustedProxies = []string{"127.0.0.1/32", "::1/128"}
	})
}

func (b *browser) signInFrom(address, email, password string) (int, string) {
	b.t.Helper()

	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req, err := http.NewRequest(http.MethodPost, b.s.root+"/api/v1/auth/login", bytes.NewReader(body))
	if err != nil {
		b.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", address)

	res, err := b.http.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()

	var out struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(res.Body).Decode(&out)

	return res.StatusCode, out.Code
}

func (f *oauthFixture) waitOver(t *testing.T) {
	t.Helper()
	if err := f.s.db.Exec("UPDATE sign_in_throttles SET blocked_until = now() - interval '1 second'").Error; err != nil {
		t.Fatal(err)
	}
}

func TestLiveASprayFromManyAddressesIsThrottledPerAccount(t *testing.T) {
	t.Parallel()

	f := throttledFixture(t)

	for i := range 6 {
		if status, _ := f.s.browser().signInFrom(fmt.Sprintf("198.51.100.%d", i+1), adaEmail, "wrong-password"); status != http.StatusUnauthorized {
			t.Fatalf("guess %d = %d, want 401", i+1, status)
		}
	}

	if status, code := f.s.browser().signInFrom("198.51.100.99", adaEmail, adaPassword); status != http.StatusUnauthorized || code != "invalid_credentials" {
		t.Errorf("the right password from a new address while throttled = %d %s, want 401 invalid_credentials", status, code)
	}

	f.waitOver(t)
	if status, code := f.s.browser().signInFrom("198.51.100.100", adaEmail, adaPassword); status != http.StatusOK {
		t.Errorf("the right password once the wait is over = %d %s, want 200", status, code)
	}
}

func TestLiveEachWaitIsLongerThanTheLast(t *testing.T) {
	t.Parallel()

	f := throttledFixture(t)

	wait := func() time.Duration {
		t.Helper()
		var seconds float64
		err := f.s.db.Raw(`SELECT COALESCE(MAX(EXTRACT(EPOCH FROM blocked_until - now())), 0) FROM sign_in_throttles WHERE key LIKE 'email:%'`).Scan(&seconds).Error
		if err != nil {
			t.Fatal(err)
		}
		return time.Duration(seconds * float64(time.Second))
	}

	for range 6 {
		f.s.browser().signInFrom("198.51.100.1", adaEmail, "wrong-password")
	}
	first := wait()

	f.waitOver(t)
	f.s.browser().signInFrom("198.51.100.1", adaEmail, "wrong-password")
	second := wait()

	if first < 20*time.Second || second < first+20*time.Second {
		t.Errorf("waits = %v then %v, want about 30s then a minute", first, second)
	}
}

func TestLiveAnUnknownAddressIsThrottledLikeAKnownOne(t *testing.T) {
	f := throttledFixture(t)

	const nobody = "nobody@example.com"
	const attempts, rounds = 7, 6

	// The quickest of several rounds, each attempt with its own: a busy machine
	// slows some rounds, a real difference shows in every one. The first round
	// only warms the server up.
	best := map[string]*[attempts]time.Duration{adaEmail: {}, nobody: {}}
	for round := range rounds {
		if err := f.s.db.Exec("DELETE FROM sign_in_throttles").Error; err != nil {
			t.Fatal(err)
		}

		answers := map[string][]string{}
		for i := range attempts {
			for _, email := range []string{adaEmail, nobody} {
				start := time.Now()
				status, code := f.s.browser().signInFrom(fmt.Sprintf("198.51.100.%d", i+1), email, "wrong-password")
				took := time.Since(start)

				answers[email] = append(answers[email], fmt.Sprintf("%d %s", status, code))
				if round == 1 || (round > 1 && took < best[email][i]) {
					best[email][i] = took
				}
			}
		}
		if fmt.Sprint(answers[adaEmail]) != fmt.Sprint(answers[nobody]) {
			t.Fatalf("answers differ:\n  an account: %v\n  nobody:     %v", answers[adaEmail], answers[nobody])
		}
	}

	var known, unknown time.Duration
	for i := range attempts {
		known += best[adaEmail][i]
		unknown += best[nobody][i]
	}
	if ratio := float64(known) / float64(unknown); ratio < 0.5 || ratio > 2 {
		t.Errorf("seven attempts took %v for an account and %v for nobody, want about the same", known, unknown)
	}
	t.Logf("seven attempts took %v for an account and %v for nobody", known, unknown)
}

func TestLiveAResetEndsTheWait(t *testing.T) {
	t.Parallel()

	f := throttledFixture(t)

	for i := range 6 {
		f.s.browser().signInFrom(fmt.Sprintf("198.51.100.%d", i+1), adaEmail, "wrong-password")
	}

	f.s.browser().account(http.MethodPost, "/forgot-password", map[string]string{"email": adaEmail}, nil)
	token := tokenIn(t, f.s.mail.waitFor(t, adaEmail, "/reset-password").Body, "/reset-password")
	if status := f.s.browser().account(http.MethodPost, "/reset-password", map[string]string{
		"token": token, "password": "ada-new-password-1",
	}, nil); status != http.StatusOK {
		t.Fatalf("reset = %d", status)
	}

	if status, code := f.s.browser().signInFrom("198.51.100.50", adaEmail, "ada-new-password-1"); status != http.StatusOK {
		t.Errorf("the new password straight after the reset = %d %s, want 200", status, code)
	}
}

func TestLiveForgotPasswordTakesAsLongForAnyAddress(t *testing.T) {
	f := newOAuthFixture(t)

	ask := func(email string) time.Duration {
		sent := len(f.s.mail.to(email))
		start := time.Now()
		if status := f.s.browser().account(http.MethodPost, "/forgot-password", map[string]string{"email": email}, nil); status != http.StatusAccepted {
			t.Fatalf("forgot-password = %d", status)
		}
		took := time.Since(start)

		if email == adaEmail {
			for deadline := time.Now().Add(3 * time.Second); len(f.s.mail.to(email)) == sent; time.Sleep(time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatalf("no reset link mailed to %s", email)
				}
			}
		}
		return took
	}

	ask(adaEmail)
	ask("nobody@example.com")
	known, unknown := time.Hour, time.Hour
	for range 25 {
		f.s.db.Exec("DELETE FROM password_resets")
		known = min(known, ask(adaEmail))
		unknown = min(unknown, ask("nobody@example.com"))
	}

	if ratio := float64(known) / float64(unknown); ratio > 1.5 {
		t.Errorf("an account's address took %v and nobody's %v, want about the same", known, unknown)
	}
}

func (f *oauthFixture) networkFailures(t *testing.T, address string) int {
	t.Helper()
	var failures int
	err := f.s.db.Raw("SELECT COALESCE(MAX(failures), 0) FROM sign_in_throttles WHERE key = ?", "network:"+address).
		Scan(&failures).Error
	if err != nil {
		t.Fatal(err)
	}
	return failures
}

func TestLiveARightPasswordDoesNotMakeItsNetworkWait(t *testing.T) {
	t.Parallel()

	f := throttledFixture(t)
	const office = "203.0.113.7"

	err := f.s.db.Exec(`INSERT INTO sign_in_throttles (id, created_at, updated_at, key, failures, expires_at)
		VALUES (gen_random_uuid(), now(), now(), ?, ?, now() + interval '1 hour')`,
		"network:"+office, model.ThrottleFreeNetwork-1).Error
	if err != nil {
		t.Fatal(err)
	}

	for i := range 2 {
		if status, code := f.s.browser().signInFrom(office, adaEmail, adaPassword); status != http.StatusOK {
			t.Fatalf("right password %d from the office = %d %s, want 200", i+1, status, code)
		}
	}
	if got := f.networkFailures(t, office); got != model.ThrottleFreeNetwork-1 {
		t.Errorf("the office's count = %d after two right passwords, want it left at %d", got, model.ThrottleFreeNetwork-1)
	}
}

func TestLiveASignInWithASecondFactorLeavesItsNetworkAsItWas(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	f.withSteps("identifier", "password", "social", "totp")

	owner := f.s.browser()
	_, challenge := pkce(t)
	f.signIn(owner, challenge)
	secret, _ := addAuthenticator(t, owner)

	before := f.networkFailures(t, "127.0.0.1")
	held := f.heldSignIn(t)
	if status, code := answerSecondFactor(held, map[string]any{"code": codeAt(t, secret, totp.Step(time.Now()))}); status != http.StatusOK {
		t.Fatalf("the right code = %d %s, want 200", status, code)
	}
	if after := f.networkFailures(t, "127.0.0.1"); after != before {
		t.Errorf("the network's count went from %d to %d over a right sign-in, want it unchanged", before, after)
	}
}

func TestLiveAKnownBrowserIsNotKeptWaitingByStrangers(t *testing.T) {
	t.Parallel()

	f := throttledFixture(t)

	owner := f.s.browser()
	if status, code := owner.signInFrom("203.0.113.5", adaEmail, adaPassword); status != http.StatusOK {
		t.Fatalf("the owner's first sign-in = %d %s", status, code)
	}

	for i := range 6 {
		if status, _ := f.s.browser().signInFrom(fmt.Sprintf("198.51.100.%d", i+1), adaEmail, "wrong-password"); status != http.StatusUnauthorized {
			t.Fatalf("guess %d = %d, want 401", i+1, status)
		}
	}

	if status, code := f.s.browser().signInFrom("198.51.100.99", adaEmail, adaPassword); status != http.StatusUnauthorized || code != "invalid_credentials" {
		t.Errorf("the right password from a browser never signed in = %d %s, want it waiting", status, code)
	}
	if status, code := owner.signInFrom("203.0.113.5", adaEmail, adaPassword); status != http.StatusOK {
		t.Errorf("the right password from the owner's browser = %d %s, want 200: strangers' failures are not its", status, code)
	}

	for range 6 {
		owner.signInFrom("203.0.113.5", adaEmail, "wrong-password")
	}
	if status, _ := owner.signInFrom("203.0.113.5", adaEmail, adaPassword); status != http.StatusUnauthorized {
		t.Errorf("the right password after the browser's own six failures = %d, want it waiting", status)
	}

	if err := f.s.db.Exec("UPDATE sign_in_throttles SET failures = 0, blocked_until = NULL").Error; err != nil {
		t.Fatal(err)
	}
	for range 6 {
		f.s.browser().signInFrom("198.51.100.7", "grace@example.com", "wrong-password")
	}
	if status, _ := owner.signInFrom("203.0.113.5", "grace@example.com", "wrong-password"); status != http.StatusUnauthorized {
		t.Fatalf("a guess at another address = %d, want 401", status)
	}
	var waits int64
	if err := f.s.db.Raw("SELECT count(*) FROM sign_in_throttles WHERE key LIKE 'browser:%' AND failures > 0").Scan(&waits).Error; err != nil {
		t.Fatal(err)
	}
	if waits != 0 {
		t.Errorf("a guess at another address was counted on the browser's own budget (%d keys)", waits)
	}
}
