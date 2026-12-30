package jose

import (
	"bytes"
	"testing"
)

const (
	secretNow    = "the-secret-in-use-now-0123456789abcdef"
	secretBefore = "the-secret-used-before-0123456789abcdef"
)

func TestASealedValueOpensOnlyWhereItWasSealedFor(t *testing.T) {
	sealer, err := NewSealer(secretNow)
	if err != nil {
		t.Fatal(err)
	}

	here := Bind("mail_settings", "password", "0192")
	sealed, err := sealer.SealFor(here, []byte("smtp password"))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name  string
		where Context
		opens bool
	}{
		{"where it was sealed for", here, true},
		{"another table's column", Bind("user_factors", "secret", "0192"), false},
		{"another row of the same column", Bind("mail_settings", "password", "0193"), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			plain, err := sealer.OpenFor(c.where, sealed)
			if c.opens != (err == nil) {
				t.Fatalf("OpenFor = %q, %v; want it to open: %v", plain, err, c.opens)
			}
			if c.opens && string(plain) != "smtp password" {
				t.Errorf("opened %q", plain)
			}
		})
	}
}

func TestATagFollowsTheTagKeyNotTheSecret(t *testing.T) {
	tagKey := []byte("the installation's own tag key, 32b")

	before := mustSealer(t, secretBefore)
	before.UseTagKey(tagKey)
	after := mustSealer(t, secretNow)
	after.UseTagKey(tagKey)

	if !bytes.Equal(before.Tag("purpose", []byte("code")), after.Tag("purpose", []byte("code"))) {
		t.Error("a tag changed with the secret, though the tag key did not")
	}
	if bytes.Equal(mustSealer(t, secretBefore).Tag("purpose", []byte("code")), mustSealer(t, secretNow).Tag("purpose", []byte("code"))) {
		t.Error("without a tag key, two secrets made the same tag")
	}
}

func mustSealer(t *testing.T, secret string) *Sealer {
	t.Helper()
	s, err := NewSealer(secret)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAKeyringOpensWhatItsOlderKeysSealed(t *testing.T) {
	const old, current = "the-old-secret-key-for-sealing-0123456789abcdef", "the-new-secret-key-for-sealing-0123456789abcdef"
	where := Bind("social_providers", "client_secret", "row-1")

	before, err := NewSealer(old)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := before.SealFor(where, []byte("provider secret"))
	if err != nil {
		t.Fatal(err)
	}

	ring, err := NewSealer(current, old)
	if err != nil {
		t.Fatal(err)
	}
	if plain, err := ring.OpenFor(where, sealed); err != nil || string(plain) != "provider secret" {
		t.Fatalf("the keyring opening the old key's value = %q, %v", plain, err)
	}
	if ring.Current(sealed) {
		t.Error("a value sealed under the old key is called current")
	}
	if _, err := ring.OpenFor(Bind("social_providers", "client_secret", "row-2"), sealed); err == nil {
		t.Error("the old key's value opened bound to another row")
	}

	resealed, err := ring.Reseal(where, sealed)
	if err != nil || !ring.Current(resealed) {
		t.Fatalf("Reseal = %v, current %v", err, ring.Current(resealed))
	}
	alone, err := NewSealer(current)
	if err != nil {
		t.Fatal(err)
	}
	if plain, err := alone.OpenFor(where, resealed); err != nil || string(plain) != "provider secret" {
		t.Errorf("the resealed value under the new key alone = %q, %v", plain, err)
	}
	if _, err := alone.OpenFor(where, sealed); err == nil {
		t.Error("the new key alone opened what the old one sealed")
	}
}

func TestAValueSealedToAHolderOpensOnlyWithWhatTheyHold(t *testing.T) {
	tagKey := []byte("the installation's own tag key, 32b")
	sealer := mustSealer(t, secretBefore)
	sealer.UseTagKey(tagKey)
	where := Bind("refresh_tokens", "replaced", "0192")

	sealed, err := sealer.SealTo("the replaced token", where, []byte("the next token"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, []byte("the next token")) {
		t.Fatal("it was kept as it is")
	}

	rekeyed := mustSealer(t, secretNow)
	rekeyed.UseTagKey(tagKey)
	elsewhere := mustSealer(t, secretBefore)

	tests := []struct {
		name   string
		sealer *Sealer
		holder string
		where  Context
		opens  bool
	}{
		{"with it", sealer, "the replaced token", where, true},
		{"with it, under a new secret key", rekeyed, "the replaced token", where, true},
		{"with another token", sealer, "another token", where, false},
		{"with it, in another row", sealer, "the replaced token", Bind("refresh_tokens", "replaced", "0193"), false},
		{"with it, in another installation", elsewhere, "the replaced token", where, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plain, err := tt.sealer.OpenHeldBy(tt.holder, tt.where, sealed)
			if tt.opens != (err == nil) || tt.opens && string(plain) != "the next token" {
				t.Errorf("OpenHeldBy = %q, %v; want it to open: %v", plain, err, tt.opens)
			}
		})
	}
	if _, err := sealer.OpenHeldBy("the replaced token", where, nil); err == nil {
		t.Error("nothing at all opened")
	}
}
