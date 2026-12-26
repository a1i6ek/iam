package recovery

import (
	"strings"
	"testing"

	"github.com/a1i6ek/iam/internal/crypto/jose"
)

const purpose = "test recovery code"

func testSealer(t *testing.T) *jose.Sealer {
	t.Helper()

	sealer, err := jose.NewSealer("test-secret-at-least-32-bytes-long!!")
	if err != nil {
		t.Fatal(err)
	}

	return sealer
}

func TestNewRecoveryCodesAreTheShapeTheyAreReadIn(t *testing.T) {
	sealer := testSealer(t)
	codes, hashes, err := New(sealer, purpose)
	if err != nil {
		t.Fatal(err)
	}

	if len(codes) != Count || len(hashes) != Count {
		t.Fatalf("got %d codes and %d hashes, want %d of each", len(codes), len(hashes), Count)
	}

	seen := map[string]bool{}
	for i, code := range codes {
		half := letters / 2

		switch {
		case len(code) != letters+1:
			t.Errorf("code %q is %d characters, want %d", code, len(code), letters+1)
		case code[half] != '-':
			t.Errorf("code %q has no dash in the middle", code)
		case !Is(code):
			t.Errorf("code %q is not recognised as a recovery code", code)
		}

		for _, letter := range strings.ReplaceAll(code, "-", "") {
			if !strings.ContainsRune(alphabet, letter) {
				t.Errorf("code %q has %q, which is not in the alphabet", code, letter)
			}
		}

		if seen[code] {
			t.Errorf("code %q was handed out twice", code)
		}
		seen[code] = true

		if hashes[i] != Hash(sealer, purpose, code) {
			t.Errorf("the hash stored for %q is not its own", code)
		}
	}
}

func TestRecoveryCodeLettersAreEvenlySpread(t *testing.T) {
	sealer := testSealer(t)

	const (
		rounds   = 1000
		favoured = 256 % len(alphabet) // 8: the letters a modulo would repeat
		expected = float64(favoured) / float64(len(alphabet))
		bound    = 0.008
	)

	letters, hits := 0, 0

	for range rounds {
		codes, _, err := New(sealer, purpose)
		if err != nil {
			t.Fatal(err)
		}

		for _, code := range codes {
			for _, letter := range strings.ReplaceAll(code, "-", "") {
				letters++
				if strings.IndexRune(alphabet, letter) < favoured {
					hits++
				}
			}
		}
	}

	share := float64(hits) / float64(letters)
	if share < expected-bound || share > expected+bound {
		t.Errorf("the first %d letters are %.4f of %d, want %.4f give or take %.3f",
			favoured, share, letters, expected, bound)
	}
}
