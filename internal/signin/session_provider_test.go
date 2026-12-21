package signin

import (
	"context"
	"errors"
	"testing"

	"github.com/a1i6ek/iam/internal/model"
)

// A session is named by the provider it signed in through, as the panel names
// it; one deleted since keeps its slug. The providers are read only when a
// session signed in through one.
func TestASessionIsNamedByItsProvider(t *testing.T) {
	providers := []model.SocialProvider{
		{Slug: "vk", Name: "VK ID", Kind: model.SocialVK},
		{Slug: "google", Name: "Google", Kind: model.SocialGoogle},
	}

	read := 0
	list := func(context.Context) ([]model.SocialProvider, error) {
		read++
		return providers, nil
	}

	named, err := SessionProviders(context.Background(), list,
		[]string{model.SocialMethod("vk")},
		[]string{model.AMRPassword},
		model.WithSecondFactor([]string{model.SocialMethod("gone")}, model.AMROneTimeCode),
	)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		slug string
		want *SessionProvider
	}{
		{"vk", &SessionProvider{Name: "VK ID", Kind: model.SocialVK}},
		{"gone", &SessionProvider{Name: "gone"}},
		{"", nil},
	}
	for _, tt := range tests {
		got := named[tt.slug]
		if (got == nil) != (tt.want == nil) || (got != nil && *got != *tt.want) {
			t.Errorf("named[%q] = %+v, want %+v", tt.slug, got, tt.want)
		}
	}
	if _, ok := named["google"]; ok {
		t.Error("a provider no session used was named")
	}
	if read != 1 {
		t.Errorf("the providers were read %d times, want once", read)
	}

	// No session through a provider: nothing is read.
	failing := func(context.Context) ([]model.SocialProvider, error) { return nil, errors.New("not read") }
	if _, err := SessionProviders(context.Background(), failing, []string{model.AMRPassword}); err != nil {
		t.Errorf("the providers were read for sessions that used none: %v", err)
	}
}
