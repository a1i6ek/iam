package integration

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/a1i6ek/iam/internal/config"
	"github.com/a1i6ek/iam/internal/model"
)

func (f *oauthFixture) signedIn() tokenResult {
	f.s.t.Helper()
	verifier, challenge := pkce(f.s.t)
	return f.exchange(f.signIn(f.s.browser(), challenge).Query().Get("code"), verifier)
}

func (f *oauthFixture) refreshRows() []model.RefreshToken {
	f.s.t.Helper()
	var rows []model.RefreshToken
	if err := f.s.db.Where("user_id = ?", f.userID).Order("created_at").Find(&rows).Error; err != nil {
		f.s.t.Fatal(err)
	}
	return rows
}

func invalidGrant(r tokenResult) bool {
	return r.status == http.StatusBadRequest && r.str("error") == "invalid_grant" && r.str("refresh_token") == ""
}

func TestLiveARefreshFamilyIsOneRow(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	token := f.signedIn().str("refresh_token")
	first := f.refreshRows()
	for i := range 20 {
		f.s.agoRefreshRotations(model.RefreshReuseGrace)
		next := f.refresh(token)
		if next.status != http.StatusOK || next.str("refresh_token") == token {
			t.Fatalf("use %d = %d %v, want a new token", i, next.status, next.body)
		}
		token = next.str("refresh_token")
	}

	rows := f.refreshRows()
	if len(rows) != 1 || rows[0].ID != first[0].ID {
		t.Fatalf("twenty uses left %d rows, want the one the sign-in made", len(rows))
	}
	if n := len(rows[0].Replaced); n != 1 {
		t.Errorf("%d replaced tokens are remembered, want only the last: the rest are past their grace", n)
	}

	var row string
	if err := f.s.db.Raw("SELECT to_jsonb(r)::text FROM refresh_tokens r").Scan(&row).Error; err != nil {
		t.Fatal(err)
	}
	if strings.Contains(row, token) || !strings.Contains(row, model.HashSecret(token)) {
		t.Error("the row holds the live token itself, want its hash alone")
	}
}

// Only a token this server signed may end a family: its id is in every access
// token, which any API it is for can read.
func TestLiveAMadeUpRefreshTokenEndsNothing(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	live := f.signedIn().str("refresh_token")
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(live, "r1."))
	if err != nil {
		t.Fatal(err)
	}
	changed := func(at int) string {
		b := append([]byte{}, raw...)
		b[at] ^= 1
		return "r1." + base64.RawURLEncoding.EncodeToString(b)
	}
	family := f.refreshRows()[0].ID
	junk := append(family[:], make([]byte, 64)...)

	for name, token := range map[string]string{
		"another family's id":             changed(0),
		"another secret":                  changed(20),
		"another signature":               changed(len(raw) - 1),
		"the family's id, then nothing":   "r1." + base64.RawURLEncoding.EncodeToString(family[:]),
		"the family's id, then junk":      "r1." + base64.RawURLEncoding.EncodeToString(junk),
		"the live token without its form": strings.TrimPrefix(live, "r1."),
		"the live token and more":         live + "AAAA",
		"not base64":                      "r1.!!!",
		"the live token's hash":           model.HashSecret(live),
		"no hash at all":                  "r1.",
	} {
		if got := f.refresh(token); !invalidGrant(got) {
			t.Errorf("%s = %d %v, want invalid_grant", name, got.status, got.body)
		}
		f.token("/oauth2/revoke", f.clientID, f.clientSecret, url.Values{"token": {token}})
		if f.active(token) {
			t.Errorf("%s introspects as active", name)
		}
	}

	if after := f.refresh(live); after.status != http.StatusOK {
		t.Errorf("the live token after all of them = %d %v, want it untouched", after.status, after.body)
	}
	if n := f.replays(); n != 0 {
		t.Errorf("%d replays were written down, want none", n)
	}
}

func (f *oauthFixture) replays() int64 {
	f.s.t.Helper()
	var n int64
	if err := f.s.db.Model(&model.AuditLog{}).Where("action = 'user.refresh_token_replayed' AND target_id = ?", f.userID).Count(&n).Error; err != nil {
		f.s.t.Fatal(err)
	}
	return n
}

func TestLiveAReplacedRefreshTokenEndsItsFamilyHoweverOldItIs(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	other := f.signedIn().str("refresh_token")
	stolen := f.signedIn()
	token := stolen.str("refresh_token")
	for range 12 {
		f.s.agoRefreshRotations(model.RefreshReuseGrace)
		token = f.refresh(token).str("refresh_token")
	}

	if f.active(stolen.str("refresh_token")) {
		t.Error("a replaced token introspects as active")
	}
	if replay := f.refresh(stolen.str("refresh_token")); !invalidGrant(replay) {
		t.Fatalf("a token replaced twelve uses ago = %d %v, want invalid_grant", replay.status, replay.body)
	}
	if after := f.refresh(token); !invalidGrant(after) {
		t.Errorf("the family's live token after the replay = %d %v, want it ended", after.status, after.body)
	}
	if f.active(stolen.str("access_token")) {
		t.Error("the family's access token is active after the replay")
	}
	if kept := f.refresh(other); kept.status != http.StatusOK {
		t.Errorf("the person's other sign-in = %d %v, want it kept", kept.status, kept.body)
	}

	f.refresh(stolen.str("refresh_token"))
	if n := f.replays(); n != 1 {
		t.Errorf("%d replays were written down, want the one that ended the family", n)
	}
}

func TestLiveARetryFollowsQuickUsesToTheLiveToken(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	tokens := []string{f.signedIn().str("refresh_token")}
	for range model.MaxReplacedTokens {
		tokens = append(tokens, f.refresh(tokens[len(tokens)-1]).str("refresh_token"))
	}
	live := tokens[len(tokens)-1]

	for i, token := range tokens[:len(tokens)-1] {
		if got := f.refresh(token); got.str("refresh_token") != live {
			t.Errorf("retrying the token of %d uses ago = %d %v, want the live one", len(tokens)-1-i, got.status, got.body)
		}
	}

	f.refresh(live)
	if got := f.refresh(tokens[0]); !invalidGrant(got) {
		t.Errorf("one more use than is remembered = %d %v, want it taken for a replay", got.status, got.body)
	}
}

func TestLiveRefreshTokensOutlastTheSecretKey(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	first := f.signedIn().str("refresh_token")
	second := f.refresh(first).str("refresh_token")

	was := f.s.cfg.SecretKey
	next := startNode(t, f.s.db, f.s.cfg.DB, f.s.cache, f.s.mail, f.s.cfg.Issuer, func(cfg *config.Config) {
		*cfg = f.s.cfg
		cfg.SecretKey, cfg.OldSecretKeys = "a-new-secret-key-0123456789-ABCDEFGHIJ-abcdefghij", []string{was}
	}, false)
	after := f.on(next)

	if retry := after.refresh(first); retry.str("refresh_token") != second {
		t.Errorf("a retry under the new key = %d %v, want the token it already got", retry.status, retry.body)
	}
	third := after.refresh(second)
	if third.status != http.StatusOK {
		t.Fatalf("a refresh under the new key = %d %v", third.status, third.body)
	}
	f.s.agoRefreshRotations(model.RefreshReuseGrace)
	if replay := after.refresh(first); !invalidGrant(replay) {
		t.Errorf("a replay under the new key = %d %v, want invalid_grant", replay.status, replay.body)
	}
	if live := after.refresh(third.str("refresh_token")); !invalidGrant(live) {
		t.Errorf("the live token after it = %d %v, want the family ended", live.status, live.body)
	}
}
