package integration

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/model"
)

func (s *liveServer) agoRefreshRotations(d time.Duration) {
	s.t.Helper()

	if err := s.db.Exec("UPDATE refresh_tokens SET revoked_at = revoked_at - make_interval(secs => ?) WHERE revoked_at IS NOT NULL", d.Seconds()+1).Error; err != nil {
		s.t.Fatal(err)
	}
}

func (s *liveServer) liveRefreshTokens(userID string) int64 {
	s.t.Helper()

	var count int64
	if err := s.db.Model(&model.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", userID).Count(&count).Error; err != nil {
		s.t.Fatal(err)
	}
	return count
}

func (s *liveServer) changeApplication(clientID string, change func(*model.Application)) {
	s.t.Helper()

	ctx := context.Background()
	app, err := s.store.ApplicationByClientID(ctx, clientID)
	if err != nil {
		s.t.Fatal(err)
	}
	before := *app
	change(app)
	if err := s.store.SaveApplication(ctx, &before, app); err != nil {
		s.t.Fatal(err)
	}
}

func (f *oauthFixture) refresh(token string) tokenResult {
	f.s.t.Helper()
	return f.token("/oauth2/token", f.clientID, f.clientSecret, url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {token},
	})
}

func TestLiveRefreshSurvivesALostAnswer(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	verifier, challenge := pkce(t)
	tokens := f.exchange(f.signIn(f.s.browser(), challenge).Query().Get("code"), verifier)
	first := tokens.str("refresh_token")
	if tokens.status != http.StatusOK || first == "" {
		t.Fatalf("exchange = %d %v", tokens.status, tokens.body)
	}

	lost := f.refresh(first)
	if lost.status != http.StatusOK {
		t.Fatalf("first refresh = %d %v", lost.status, lost.body)
	}

	retried := f.refresh(first)
	if retried.status != http.StatusOK || retried.str("refresh_token") == "" || retried.str("access_token") == "" {
		t.Fatalf("the retry within the grace = %d %v, want new tokens", retried.status, retried.body)
	}
	if retried.str("refresh_token") != lost.str("refresh_token") {
		t.Error("the retry was given a new refresh token, want the one the lost answer carried")
	}
	if retried.str("access_token") == lost.str("access_token") {
		t.Error("the retry was given the lost access token, want a new one")
	}
	if live := f.s.liveRefreshTokens(f.userID); live != 1 {
		t.Errorf("%d live refresh tokens after the retry, want 1: the lost one is replaced, not kept beside it", live)
	}

	next := f.refresh(retried.str("refresh_token"))
	if next.status != http.StatusOK {
		t.Fatalf("refresh with the retry's token = %d %v", next.status, next.body)
	}

	// Past the grace, the sealed copies go, and the first token presented
	// again is a replay.
	f.s.agoRefreshRotations(model.RefreshReuseGrace)
	if _, err := f.s.store.Sweep(t.Context(), time.Now(), time.Time{}); err != nil {
		t.Fatal(err)
	}
	var sealed int64
	if err := f.s.db.Model(&model.RefreshToken{}).Where("successor_sealed IS NOT NULL").Count(&sealed).Error; err != nil {
		t.Fatal(err)
	}
	if sealed != 0 {
		t.Errorf("%d sealed refresh tokens kept past the grace, want none", sealed)
	}
	if replay := f.refresh(first); replay.status != http.StatusBadRequest || replay.str("error") != "invalid_grant" {
		t.Errorf("the first token after the grace = %d %v, want invalid_grant", replay.status, replay.body)
	}
	if after := f.refresh(next.str("refresh_token")); after.status != http.StatusBadRequest {
		t.Errorf("the family's live token after the replay = %d %v, want it revoked with the family", after.status, after.body)
	}
}

func TestLiveRefreshTakesTwoAtOnce(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	verifier, challenge := pkce(t)
	first := f.exchange(f.signIn(f.s.browser(), challenge).Query().Get("code"), verifier).str("refresh_token")

	results := make([]tokenResult, 2)
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() { results[i] = f.refresh(first) })
	}
	wg.Wait()

	for i, result := range results {
		if result.status != http.StatusOK {
			t.Errorf("concurrent refresh %d = %d %v, want tokens", i, result.status, result.body)
		}
	}
	if live := f.s.liveRefreshTokens(f.userID); live != 1 {
		t.Errorf("%d live refresh tokens, want 1", live)
	}
}

func TestLiveRefreshTwoTabsKeepTheirTokens(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	verifier, challenge := pkce(t)
	t1 := f.exchange(f.signIn(f.s.browser(), challenge).Query().Get("code"), verifier).str("refresh_token")

	tabA := f.refresh(t1)
	tabB := f.refresh(t1)
	if tabA.status != http.StatusOK || tabB.status != http.StatusOK {
		t.Fatalf("the two refreshes = %d %v and %d %v", tabA.status, tabA.body, tabB.status, tabB.body)
	}

	// Long after the grace, tab A refreshes with what it was given.
	f.s.agoRefreshRotations(model.RefreshReuseGrace)
	later := f.refresh(tabA.str("refresh_token"))
	if later.status != http.StatusOK {
		t.Fatalf("tab A's refresh after the grace = %d %v, want tokens: it was signed out for tab B's refresh", later.status, later.body)
	}
	if live := f.s.liveRefreshTokens(f.userID); live != 1 {
		t.Errorf("%d live refresh tokens, want 1", live)
	}
}

func TestLiveRefreshGraceEndsWithTheFamily(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	verifier, challenge := pkce(t)
	first := f.exchange(f.signIn(f.s.browser(), challenge).Query().Get("code"), verifier).str("refresh_token")

	second := f.refresh(first).str("refresh_token")
	if revoked := f.token("/oauth2/revoke", f.clientID, f.clientSecret, url.Values{"token": {second}}); revoked.status != http.StatusOK {
		t.Fatalf("revoke = %d %v", revoked.status, revoked.body)
	}

	if retry := f.refresh(first); retry.status != http.StatusBadRequest || retry.str("error") != "invalid_grant" {
		t.Errorf("a replaced token after its family was revoked = %d %v, want invalid_grant", retry.status, retry.body)
	}
	if live := f.s.liveRefreshTokens(f.userID); live != 0 {
		t.Errorf("%d live refresh tokens after revocation, want none", live)
	}
}

func TestLivePKCECannotBeLeftOut(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)

	spaID, _, _ := f.register(map[string]any{
		"name": "Storefront", "profile": "spa",
		"grant_types":   []string{"authorization_code"},
		"redirect_uris": []string{"https://store.example.com/callback"},
		"scopes":        []string{"openid"},
	})

	for _, client := range []struct{ name, id, redirect string }{
		{"a public client", spaID, "https://store.example.com/callback"},
		{"a confidential client", f.clientID, shopRedirect},
	} {
		location := f.s.browser().visit(f.s.root + "/oauth2/authorize?" + url.Values{
			"response_type": {"code"}, "client_id": {client.id}, "scope": {"openid"},
			"redirect_uri": {client.redirect}, "state": {"s"},
		}.Encode())
		if location.Query().Get("error") != "invalid_request" || !strings.Contains(location.Query().Get("error_description"), "code_challenge") {
			t.Errorf("%s's request without PKCE went to %s, want invalid_request about code_challenge", client.name, location)
		}
	}

	verifier, challenge := pkce(t)
	code := f.signIn(f.s.browser(), challenge).Query().Get("code")

	if downgraded := f.exchange(code, ""); downgraded.status != http.StatusBadRequest || downgraded.str("error") != "invalid_grant" {
		t.Errorf("exchange without the verifier = %d %v, want invalid_grant", downgraded.status, downgraded.body)
	}
	if spent := f.exchange(code, verifier); spent.status != http.StatusBadRequest {
		t.Errorf("the code after a failed exchange = %d %v, want it spent", spent.status, spent.body)
	}
}

func TestLiveDesktopAppRedirectsToAnyLoopbackPort(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)

	nativeID, _, _ := f.register(map[string]any{
		"name": "Desktop", "profile": "desktop",
		"grant_types":   []string{"authorization_code"},
		"redirect_uris": []string{"http://127.0.0.1/callback", "com.example.desktop:/callback"},
		"scopes":        []string{"openid"},
	})

	var refused problemBody
	if status := f.super.do(http.MethodPost, "/applications", map[string]any{
		"name": "Desktop on localhost", "profile": "desktop", "grant_types": []string{"authorization_code"},
		"redirect_uris": []string{"http://localhost:3000/callback"}, "scopes": []string{"openid"},
	}, &refused); status != http.StatusBadRequest {
		t.Errorf("a desktop app registering localhost = %d %+v, want it refused", status, refused)
	}

	signIn := func(redirect string) (*url.URL, string) {
		t.Helper()
		verifier, challenge := pkce(t)
		b := f.s.browser()
		login := b.visit(f.s.root + "/oauth2/authorize?" + url.Values{
			"response_type": {"code"}, "client_id": {nativeID}, "scope": {"openid"}, "redirect_uri": {redirect},
			"state": {"s"}, "code_challenge": {challenge}, "code_challenge_method": {"S256"},
		}.Encode())
		if !strings.HasPrefix(login.String(), testSignInURL+"/login?") {
			return login, verifier
		}

		var out struct {
			RedirectTo string `json:"redirect_to"`
		}
		status := b.account(http.MethodPost, "/login", map[string]string{"request": login.Query().Get("request"), "email": adaEmail, "password": adaPassword}, &out)
		if status != http.StatusOK {
			t.Fatalf("login = %d", status)
		}
		back, err := url.Parse(out.RedirectTo)
		if err != nil {
			t.Fatal(err)
		}
		return back, verifier
	}

	for _, redirect := range []string{"http://127.0.0.1:53111/callback", "http://127.0.0.1:61999/callback", "com.example.desktop:/callback"} {
		t.Run(redirect, func(t *testing.T) {
			back, verifier := signIn(redirect)
			if !strings.HasPrefix(back.String(), redirect+"?") || back.Query().Get("code") == "" {
				t.Fatalf("signed in back to %s, want %s with a code", back, redirect)
			}

			tokens := f.token("/oauth2/token", nativeID, "", url.Values{
				"grant_type": {"authorization_code"}, "code": {back.Query().Get("code")},
				"redirect_uri": {redirect}, "code_verifier": {verifier},
			})
			if tokens.status != http.StatusOK || tokens.str("id_token") == "" {
				t.Errorf("exchange = %d %v", tokens.status, tokens.body)
			}
		})
	}

	for _, redirect := range []string{"http://127.0.0.1:53111/other", "http://localhost:53111/callback", "http://127.0.0.1:53111/callback?x=1", "http://localhost:3000/callback"} {
		t.Run("refused: "+redirect, func(t *testing.T) {
			back, _ := signIn(redirect)
			if !strings.HasPrefix(back.String(), testSignInURL+"/error?") {
				t.Errorf("an unregistered %s went to %s, want the error page", redirect, back)
			}
		})
	}
}

func (s *liveServer) sealedRefreshTokens() int64 {
	s.t.Helper()

	var count int64
	if err := s.db.Model(&model.RefreshToken{}).Where("successor_sealed IS NOT NULL").Count(&count).Error; err != nil {
		s.t.Fatal(err)
	}
	return count
}

func TestLiveRefreshGraceKeepsTheBindings(t *testing.T) {
	t.Parallel()

	t.Run("the client that holds it", func(t *testing.T) {
		f := newOAuthFixture(t)
		verifier, challenge := pkce(t)
		t1 := f.exchange(f.signIn(f.s.browser(), challenge).Query().Get("code"), verifier).str("refresh_token")
		t2 := f.refresh(t1).str("refresh_token")

		otherID, otherSecret, _ := f.register(map[string]any{
			"name": "Other", "profile": "web", "grant_types": []string{"authorization_code", "refresh_token"},
			"redirect_uris": []string{shopRedirect}, "scopes": []string{"openid"},
		})
		retry := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {t1}}

		if got := f.token("/oauth2/token", otherID, otherSecret, retry); got.str("refresh_token") != "" || got.str("error") != "invalid_grant" {
			t.Errorf("another client's retry = %d %v, want invalid_grant", got.status, got.body)
		}
		if got := f.token("/oauth2/token", f.clientID, "not-the-secret", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {t1}}); got.str("refresh_token") != "" || got.str("error") != "invalid_client" {
			t.Errorf("a retry with the wrong secret = %d %v, want invalid_client", got.status, got.body)
		}
		if got := f.refresh(t1); got.str("refresh_token") != t2 {
			t.Errorf("the client's own retry after those = %d %v, want the token it already got", got.status, got.body)
		}
	})
}

func TestLiveSealedRefreshTokensGoWithTheGrace(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	ctx := t.Context()

	signedIn := func() string {
		verifier, challenge := pkce(t)
		return f.exchange(f.signIn(f.s.browser(), challenge).Query().Get("code"), verifier).str("refresh_token")
	}

	read := signedIn()
	f.refresh(read)
	swept := signedIn()
	f.refresh(swept)
	if sealed := f.s.sealedRefreshTokens(); sealed != 2 {
		t.Fatalf("%d sealed refresh tokens after two rotations, want 2", sealed)
	}

	if _, err := f.s.store.ForgetRefreshSuccessors(ctx, time.Now()); err != nil {
		t.Fatal(err)
	}
	if sealed := f.s.sealedRefreshTokens(); sealed != 2 {
		t.Errorf("%d sealed refresh tokens after clearing within the grace, want both kept", sealed)
	}

	f.s.agoRefreshRotations(model.RefreshReuseGrace)

	// Read past the grace: refused as a replay, and its copy cleared.
	if got := f.refresh(read); got.status != http.StatusBadRequest {
		t.Errorf("a replaced token past the grace = %d %v, want refused", got.status, got.body)
	}
	if sealed := f.s.sealedRefreshTokens(); sealed != 1 {
		t.Errorf("%d sealed refresh tokens after one was read past the grace, want 1", sealed)
	}

	// Not read at all: the sweep that runs every grace clears it.
	cleared, err := f.s.store.ForgetRefreshSuccessors(ctx, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if cleared != 1 || f.s.sealedRefreshTokens() != 0 {
		t.Errorf("the sweep cleared %d, leaving %d, want the last one gone", cleared, f.s.sealedRefreshTokens())
	}
}

func TestLiveARotatedSecretMayOverlapItsSuccessor(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	clientID, first, appID := f.register(map[string]any{
		"name": "Shop backend", "profile": "web",
		"grant_types":   []string{"authorization_code", "client_credentials"},
		"redirect_uris": []string{shopRedirect},
	})
	f.authorizeAPI(appID, "orders:read")
	works := func(secret string) bool {
		return f.token("/oauth2/token", clientID, secret, url.Values{
			"grant_type": {"client_credentials"}, "resource": {ordersAPI},
		}).status == http.StatusOK
	}

	var rotated struct {
		Application struct {
			PreviousSecretUntil *time.Time `json:"previous_secret_until"`
		} `json:"application"`
		ClientSecret string `json:"client_secret"`
	}
	f.super.must(http.StatusOK, http.MethodPost, "/applications/"+appID+"/secret", map[string]any{"overlap_seconds": 3600}, &rotated)
	second := rotated.ClientSecret
	for range 2 {
		if !works(first) || !works(second) {
			t.Errorf("during the overlap: the replaced secret works = %v, the new one = %v; want both", works(first), works(second))
		}
	}
	if until := rotated.Application.PreviousSecretUntil; until == nil || until.Before(time.Now().Add(59*time.Minute)) {
		t.Errorf("previous_secret_until = %v, want about an hour from now", until)
	}

	f.super.must(http.StatusOK, http.MethodPost, "/applications/"+appID+"/secret", nil, &rotated)
	if works(first) || works(second) || !works(rotated.ClientSecret) {
		t.Error("a rotation with no overlap left an older secret working")
	}

	var refused problemBody
	if status := f.super.do(http.MethodPost, "/applications/"+appID+"/secret", map[string]any{"overlap_seconds": 8 * 24 * 3600}, &refused); status != http.StatusBadRequest || refused.Code != "application_secret_overlap_invalid" {
		t.Errorf("an overlap of eight days = %d %+v, want application_secret_overlap_invalid", status, refused)
	}
}

func TestLiveAnIdleRefreshFamilyEnds(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	f.s.changeApplication(f.clientID, func(app *model.Application) { app.RefreshTokenIdleLifetime = 3600 })

	verifier, challenge := pkce(t)
	first := f.exchange(f.signIn(f.s.browser(), challenge).Query().Get("code"), verifier).str("refresh_token")

	idle := func(token string) (idleAt, endsAt time.Time) {
		var row model.RefreshToken
		if err := f.s.db.Where("token_hash = ?", model.HashSecret(token)).First(&row).Error; err != nil {
			t.Fatal(err)
		}
		if row.IdleExpiresAt == nil {
			t.Fatal("a refresh token issued now has no idle expiry")
		}
		return *row.IdleExpiresAt, row.ExpiresAt
	}

	idleAt, endsAt := idle(first)
	if d := time.Until(idleAt); d < 59*time.Minute || d > 61*time.Minute || !idleAt.Equal(endsAt) {
		t.Errorf("the first token goes idle in %v (ends %v), want an hour, both alike", d, endsAt)
	}

	second := f.refresh(first)
	if second.status != http.StatusOK {
		t.Fatalf("refreshing = %d %v", second.status, second.body)
	}
	if nextIdle, nextEnd := idle(second.str("refresh_token")); !nextIdle.After(idleAt) || !nextEnd.After(endsAt) {
		t.Errorf("after a rotation: idle %v (was %v), end %v (was %v); want both moved on", nextIdle, idleAt, nextEnd, endsAt)
	}

	if err := f.s.db.Exec("UPDATE refresh_tokens SET idle_expires_at = now() - interval '1 second' WHERE token_hash = ?",
		model.HashSecret(second.str("refresh_token"))).Error; err != nil {
		t.Fatal(err)
	}
	if late := f.refresh(second.str("refresh_token")); late.status != http.StatusBadRequest || late.str("error") != "invalid_grant" {
		t.Errorf("an idle refresh token = %d %v, want invalid_grant", late.status, late.body)
	}
}
