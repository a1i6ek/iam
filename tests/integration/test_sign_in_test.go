package integration

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/config"
)

func (f *fakeChannels) sentTo(number string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	sent := 0
	for _, message := range f.telegram {
		if message["phone_number"] == number {
			sent++
		}
	}
	return sent
}

func TestLiveTestNumbersAndAddressesSignInWithTheFixedCode(t *testing.T) {
	t.Parallel()

	fake := newFakeChannels(t)
	s := newLiveServerWith(t, func(cfg *config.Config) {
		cfg.Phone.TelegramURL = fake.telegramURL
	})
	super := s.superAdmin()
	allowUnverifiedAddresses(t, super)

	super.must(http.StatusOK, http.MethodPatch, "/otp", map[string]any{"resend_seconds": 0}, nil)
	super.must(http.StatusOK, http.MethodPatch, "/phone", map[string]any{
		"telegram_enabled": true, "telegram_token": fakeTelegramToken,
	}, nil)
	super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+defaultFlow(t, super), map[string]any{
		"steps": []string{"identifier", "email_code", "phone_code"}, "allow_registration": true,
	}, nil)

	refusals := []struct {
		name string
		path string
		body map[string]any
	}{
		{name: "a test number that is no number", path: "/phone", body: map[string]any{"test_numbers": []string{"call me"}}},
		{name: "an address as a test number", path: "/phone", body: map[string]any{"test_numbers": []string{"dev@example.com"}}},
		{name: "a test number twice", path: "/phone", body: map[string]any{"test_numbers": []string{"+996700000009", "+996 700 000 009"}}},
		{name: "a test address that is no address", path: "/mail", body: map[string]any{"test_addresses": []string{"nobody"}}},
		{name: "a number as a test address", path: "/mail", body: map[string]any{"test_addresses": []string{"+996700000009"}}},
	}
	for _, tt := range refusals {
		if status := super.do(http.MethodPatch, tt.path, tt.body, nil); status != http.StatusBadRequest {
			t.Errorf("%s = %d, want 400", tt.name, status)
		}
	}

	const (
		testNumber  = "+996700000009"
		realNumber  = "+996555000222"
		testAddress = "dev@example.com"
		realAddress = "someone@example.com"
		fixedCode   = "000000"
	)

	var phone struct {
		Phone struct {
			TestNumbers []string `json:"test_numbers"`
		} `json:"phone"`
	}
	super.must(http.StatusOK, http.MethodPatch, "/phone", map[string]any{"test_numbers": []string{"+996 700 000 009"}}, &phone)
	if !slices.Equal(phone.Phone.TestNumbers, []string{testNumber}) {
		t.Fatalf("test numbers saved = %v, want %s", phone.Phone.TestNumbers, testNumber)
	}
	var mailSaved struct {
		Mail struct {
			TestAddresses []string `json:"test_addresses"`
		} `json:"mail"`
	}
	super.must(http.StatusOK, http.MethodPatch, "/mail", map[string]any{"test_addresses": []string{"Dev@Example.com"}}, &mailSaved)
	if !slices.Equal(mailSaved.Mail.TestAddresses, []string{testAddress}) {
		t.Fatalf("test addresses saved = %v, want %s", mailSaved.Mail.TestAddresses, testAddress)
	}

	type started struct {
		Phone *struct {
			Handle string `json:"handle"`
		} `json:"phone"`
		Code *struct {
			Handle string `json:"handle"`
		} `json:"code"`
	}
	start := func(b *browser, identifier string) string {
		t.Helper()
		var answer started
		if status := b.account(http.MethodPost, "/login/start", map[string]any{"identifier": identifier}, &answer); status != http.StatusOK {
			t.Fatalf("starting with %s = %d, want 200", identifier, status)
		}
		switch {
		case answer.Phone != nil:
			return answer.Phone.Handle
		case answer.Code != nil:
			return answer.Code.Handle
		}
		t.Fatalf("starting with %s held no code", identifier)
		return ""
	}
	finish := func(b *browser, path, handle, code string) (int, string) {
		t.Helper()
		var problem problemBody
		status := b.account(http.MethodPost, path, map[string]any{"handle": handle, "code": code}, &problem)
		return status, problem.Code
	}

	b := s.browser()
	handle := start(b, testNumber)
	if sent := fake.sentTo(testNumber); sent != 0 {
		t.Errorf("a test number was sent %d codes, want none", sent)
	}
	if status, _ := finish(b, "/login/phone/code", handle, fixedCode); status != http.StatusOK {
		t.Fatalf("a test number's fixed code = %d, want 200", status)
	}
	if status, code := finish(s.browser(), "/login/phone/code", handle, fixedCode); status != http.StatusGone || code != "code_expired" {
		t.Errorf("a test number's code again = %d %s, want 410 code_expired", status, code)
	}

	b = s.browser()
	handle = start(b, realNumber)
	sentCode := fake.telegramCode(t, realNumber)
	if sentCode != fixedCode {
		if status, code := finish(b, "/login/phone/code", handle, fixedCode); status != http.StatusBadRequest || code != "code_invalid" {
			t.Errorf("the fixed code for a number not listed = %d %s, want 400 code_invalid", status, code)
		}
	}
	if status, _ := finish(b, "/login/phone/code", handle, sentCode); status != http.StatusOK {
		t.Errorf("the code sent to a number not listed = %d, want 200", status)
	}

	b = s.browser()
	handle = start(b, testAddress)
	if status, _ := finish(b, "/login/code", handle, fixedCode); status != http.StatusOK {
		t.Fatalf("a test address's fixed code = %d, want 200", status)
	}

	b = s.browser()
	handle = start(b, realAddress)
	emailed := codeIn(t, s.mail.wait(t, realAddress).Body, 6)
	if emailed != fixedCode {
		if status, code := finish(b, "/login/code", handle, fixedCode); status != http.StatusBadRequest || code != "code_invalid" {
			t.Errorf("the fixed code for an address not listed = %d %s, want 400 code_invalid", status, code)
		}
	}
	if status, _ := finish(b, "/login/code", handle, emailed); status != http.StatusOK {
		t.Errorf("the code emailed to an address not listed = %d, want 200", status)
	}

	time.Sleep(200 * time.Millisecond)
	if got := s.mail.to(testAddress); len(got) != 0 {
		t.Errorf("a test address was emailed %d messages, want none", len(got))
	}

	super.must(http.StatusOK, http.MethodPatch, "/phone", map[string]any{"test_numbers": []string{}}, nil)
	start(s.browser(), testNumber)
	if sent := fake.sentTo(testNumber); sent != 1 {
		t.Errorf("a number taken off the list was sent %d codes, want 1", sent)
	}
}
