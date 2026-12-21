package federation

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/a1i6ek/iam/internal/authreq"
	"github.com/a1i6ek/iam/internal/model"
)

// fakeVKID answers as VK ID's OAuth 2.1 does, and keeps what it was sent.
type fakeVKID struct {
	token   *http.Request
	tokenF  url.Values
	profile *http.Request
	profF   url.Values
}

func (f *fakeVKID) RoundTrip(request *http.Request) (*http.Response, error) {
	body, _ := io.ReadAll(request.Body)
	form, _ := url.ParseQuery(string(body))

	answer := func(json string) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(json)),
			Request:    request,
		}, nil
	}

	switch request.URL.Host + request.URL.Path {
	case "id.vk.ru/oauth2/auth":
		f.token, f.tokenF = request, form
		return answer(`{"access_token":"vk-access","refresh_token":"vk-refresh","id_token":"x.y.z",
			"token_type":"Bearer","expires_in":3600,"user_id":9007199254740993,"state":"` + form.Get("state") + `","scope":"email phone"}`)
	case "id.vk.ru/oauth2/user_info":
		f.profile, f.profF = request, form
		return answer(`{"user":{"user_id":"9007199254740993","first_name":"Ada","last_name":"Lovelace",
			"avatar":"https://sun.userapi.example/a.jpg","email":"Ada@Example.com","phone":"79991234567"}}`)
	}
	return nil, errors.New("unexpected request to " + request.URL.String())
}

func vkIDService(vk *fakeVKID) (*Service, *model.SocialProvider) {
	s := &Service{
		log:    slog.New(slog.NewTextHandler(io.Discard, nil)),
		issuer: "https://id.example",
		social: &http.Client{Transport: vk},
	}
	provider := &model.SocialProvider{Kind: model.SocialVK, Slug: "vk", ClientID: "54321"}
	return s, provider
}

// VK ID trades the code with the device_id its redirect carried, the
// sign-in's state and PKCE verifier, and no secret: VK's own SDK sends none.
func TestAVKIDCodeIsTradedTheWayVKIDAsks(t *testing.T) {
	vk := &fakeVKID{}
	s, provider := vkIDService(vk)

	token, err := s.exchangeSocialCode(context.Background(), provider, socialExchange{
		code:     "the-code",
		verifier: "the-verifier",
		state:    "the-state",
		callback: url.Values{"code": {"the-code"}, "device_id": {"the-device"}, "type": {"code_v2"}},
	})
	if err != nil {
		t.Fatalf("exchangeSocialCode() error = %v", err)
	}
	if token.AccessToken != "vk-access" {
		t.Errorf("access token = %q", token.AccessToken)
	}

	if got := vk.token.URL.String(); got != "https://id.vk.ru/oauth2/auth" {
		t.Errorf("token endpoint = %q", got)
	}
	for name, want := range map[string]string{
		"grant_type":    "authorization_code",
		"code":          "the-code",
		"code_verifier": "the-verifier",
		"state":         "the-state",
		"device_id":     "the-device",
		"client_id":     "54321",
		"redirect_uri":  "https://id.example/oauth2/social/vk/callback",
	} {
		if got := vk.tokenF.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if vk.tokenF.Has("client_secret") || vk.token.Header.Get("Authorization") != "" {
		t.Error("a client secret was sent to VK ID")
	}
}

// A redirect without its device_id cannot be traded, and is refused rather
// than sent on.
func TestAVKIDRedirectWithoutItsDeviceIsRefused(t *testing.T) {
	vk := &fakeVKID{}
	s, provider := vkIDService(vk)

	_, err := s.exchangeSocialCode(context.Background(), provider, socialExchange{
		code: "the-code", verifier: "v", state: "s", callback: url.Values{"code": {"the-code"}},
	})
	if !errors.Is(err, authreq.ErrSocialUpstream) {
		t.Fatalf("error = %v, want ErrSocialUpstream", err)
	}
	if vk.token != nil {
		t.Error("the code was sent to VK ID anyway")
	}
}

// The profile is posted for, the token in the form and never the address, and
// read into who the person is; VK ID proves neither the address nor the
// number, so neither is trusted.
func TestAVKIDProfileIsPostedForAndRead(t *testing.T) {
	vk := &fakeVKID{}
	s, provider := vkIDService(vk)

	identity, err := s.socialIdentity(context.Background(), provider, &socialToken{AccessToken: "vk-access"}, "")
	if err != nil {
		t.Fatalf("socialIdentity() error = %v", err)
	}

	if vk.profile.Method != http.MethodPost {
		t.Errorf("profile method = %s, want POST", vk.profile.Method)
	}
	if got := vk.profile.URL.String(); got != "https://id.vk.ru/oauth2/user_info?client_id=54321" {
		t.Errorf("profile address = %q", got)
	}
	if got := vk.profF.Get("access_token"); got != "vk-access" {
		t.Errorf("access_token = %q", got)
	}
	if vk.profile.Header.Get("Authorization") != "" {
		t.Error("the token was also sent in a header")
	}

	want := socialIdentity{
		Subject:   "9007199254740993",
		Email:     "ada@example.com",
		Phone:     "+79991234567",
		FirstName: "Ada",
		LastName:  "Lovelace",
		Picture:   "https://sun.userapi.example/a.jpg",
	}
	if *identity != want {
		t.Errorf("identity = %+v, want %+v", *identity, want)
	}
}

// VK's grey camera, its stand-in for no photo, is not taken as a picture.
func TestVKIDsStandInIsNoPicture(t *testing.T) {
	vk, _ := model.SocialSpecFor(model.SocialVK)

	tests := []struct {
		name   string
		avatar string
		want   string
	}{
		{name: "a photo", avatar: "https://sun.userapi.example/a.jpg", want: "https://sun.userapi.example/a.jpg"},
		{name: "the stand-in", avatar: "https://vk.ru/images/camera_200.png"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := map[string]any{"user": map[string]any{"user_id": "1", "avatar": tt.avatar}}
			if got := readIdentity(vk, claims, nil).Picture; got != tt.want {
				t.Errorf("Picture = %q, want %q", got, tt.want)
			}
		})
	}
}

// The sign-in starts at VK ID with PKCE and the scopes VK ID names.
func TestVKIDIsAskedForWithPKCE(t *testing.T) {
	vk, _ := model.SocialSpecFor(model.SocialVK)

	if vk.AuthorizeURL != "https://id.vk.ru/authorize" || !vk.PKCE {
		t.Errorf("VK ID starts at %q, PKCE %v", vk.AuthorizeURL, vk.PKCE)
	}
	if got := strings.Join(vk.Scopes, " "); got != "vkid.personal_info email phone" {
		t.Errorf("scopes = %q", got)
	}
}
