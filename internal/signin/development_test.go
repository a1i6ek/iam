package signin

import (
	"testing"

	"github.com/a1i6ek/iam/internal/model"
)

// Only a development server's codes, and a listed test number's or
// address's, are fixed; any other is random, so twenty in a row are never
// all the same.
func TestOnlyDevelopmentAndTestCodesAreFixed(t *testing.T) {
	tests := []struct {
		name        string
		development bool
		test        bool
		length      int
	}{
		{"development, six digits", true, false, 6},
		{"development, eight digits", true, false, 8},
		{"production, six digits", false, false, 6},
		{"production, a test number or address", false, true, 6},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := &Service{development: test.development}

			seen := map[string]bool{}
			for range 20 {
				code, hash, err := s.newOTP(test.length, test.test)
				if err != nil {
					t.Fatal(err)
				}
				if len(code) != test.length || hash != model.HashSecret(code) {
					t.Fatalf("newOTP(%d) = %q, hash %q; want %d digits and their hash", test.length, code, hash, test.length)
				}
				seen[code] = true
			}

			fixed := len(seen) == 1 && seen[model.DevelopmentOTPCode(test.length)]
			if want := test.development || test.test; fixed != want {
				t.Errorf("codes %v: fixed = %v, want %v", seen, fixed, want)
			}
		})
	}
}
