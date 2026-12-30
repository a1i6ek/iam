package integration

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/crypto/jose"
	"github.com/a1i6ek/iam/internal/model"
)

// TestLiveRefreshLoad measures what a refresh costs: people signed in already,
// each with a session of their own, their apps refreshing. It runs small with
// the other live tests; `make load-test` runs it at size, on this code and on
// another commit's, so it uses nothing that only one of them has.
//
//	IAM_LOAD_FAMILIES   people signed in (200)
//	IAM_LOAD_HISTORY    refreshes each has behind them (0): rows, where the
//	                    server keeps one for each token it replaced
//	IAM_LOAD_REFRESHES  refreshes measured (400)
func TestLiveRefreshLoad(t *testing.T) {
	families := loadSetting("IAM_LOAD_FAMILIES", 200)
	history := loadSetting("IAM_LOAD_HISTORY", 0)
	refreshes := loadSetting("IAM_LOAD_REFRESHES", 400)
	const workers = 32

	f := newOAuthFixture(t)
	verifier, challenge := pkce(t)
	if start := f.exchange(f.signIn(f.s.browser(), challenge).Query().Get("code"), verifier); start.str("refresh_token") == "" {
		t.Fatalf("exchange = %d %v", start.status, start.body)
	}
	if pool, err := f.s.db.DB(); err != nil {
		t.Fatal(err)
	} else if families > 1000 {
		pool.SetMaxOpenConns(25)
		pool.SetMaxIdleConns(25)
	}

	exec := func(query string, args ...any) {
		t.Helper()
		if err := f.s.db.Exec(query, args...).Error; err != nil {
			t.Fatal(err)
		}
	}
	scan := func(into any, query string, args ...any) {
		t.Helper()
		if err := f.s.db.Raw(query, args...).Scan(into).Error; err != nil {
			t.Fatal(err)
		}
	}

	// Before a family was one row, its tokens were bare secrets, each a row.
	var oneRow bool
	scan(&oneRow, "SELECT count(*) = 0 FROM information_schema.columns WHERE table_name = 'refresh_tokens' AND column_name = 'family_id'")
	family, sweep, sweepAt := ", family_id, idle_expires_at", "", ""
	if oneRow {
		family, sweep, sweepAt = "", ", sweep_after", ", r.expires_at + interval '7 days'"
	}

	// Seeding may pass the server's own limit on a statement.
	exec("SET statement_timeout = 0")
	exec(`CREATE TABLE load_families AS SELECT n, gen_random_uuid() AS user_id, gen_random_uuid() AS session_id, gen_random_uuid() AS family_id
		FROM generate_series(1, ?) n`, families)
	exec(`INSERT INTO users SELECT (jsonb_populate_record(u, jsonb_build_object(
			'id', l.user_id, 'email', 'load-' || l.n || '@example.com', 'username', 'load.' || l.n))).*
		FROM users u, load_families l WHERE u.id = ?`, f.userID)
	exec(`INSERT INTO user_role_members (user_id, user_role_id)
		SELECT l.user_id, m.user_role_id FROM user_role_members m, load_families l WHERE m.user_id = ?`, f.userID)
	exec(`INSERT INTO user_sessions SELECT (jsonb_populate_record(s, jsonb_build_object(
			'id', l.session_id, 'user_id', l.user_id, 'token_hash', encode(sha256(convert_to('session-' || l.n, 'UTF8')), 'hex')))).*
		FROM user_sessions s, load_families l WHERE s.id = (SELECT id FROM user_sessions WHERE user_id = ? LIMIT 1)`, f.userID)
	seed := func(id, name, revoked, more string, args ...any) {
		t.Helper()
		shared := ""
		if !oneRow {
			shared = "l.family_id, r.idle_expires_at, "
		}
		exec(`INSERT INTO refresh_tokens (id, created_at, updated_at, token_hash`+family+`, application_id, user_id, session_id,
				scope, resource, authenticated_at, methods, expires_at, revoked_at`+sweep+`)
			SELECT `+id+`, r.created_at, r.updated_at, encode(sha256(convert_to(`+name+`, 'UTF8')), 'hex'), `+shared+`r.application_id, l.user_id, l.session_id,
				r.scope, r.resource, r.authenticated_at, r.methods, r.expires_at, `+revoked+sweepAt+`
			FROM (SELECT * FROM refresh_tokens WHERE user_id = ? LIMIT 1) r, load_families l`+more, append([]any{f.userID}, args...)...)
	}
	seed("l.family_id", "'live-' || l.n", "NULL", "")
	if !oneRow && history > 0 {
		seed("gen_random_uuid()", "'spent-' || l.n || '-' || past", "now() - interval '1 day'", ", generate_series(1, ?) past", history)
	}

	// Those who refresh hold a token of the form the server makes.
	working := min(families, max(workers, refreshes/2))
	var ids []uuid.UUID
	scan(&ids, "SELECT family_id FROM load_families WHERE n <= ? ORDER BY n", working)
	mint := loadTokens(t, f, oneRow)
	tokens := make([]string, working)
	for i, id := range ids {
		tokens[i] = mint(id)
	}
	for from := 0; from < working; from += 1000 {
		var rows []string
		for i := from; i < min(from+1000, working); i++ {
			rows = append(rows, fmt.Sprintf("('%s'::uuid, '%s')", ids[i], model.HashSecret(tokens[i])))
		}
		exec("UPDATE refresh_tokens t SET token_hash = v.hash FROM (VALUES " + strings.Join(rows, ",") + ") v(id, hash) WHERE t.id = v.id")
	}

	client := &http.Client{
		Timeout:   20 * time.Second,
		Transport: &http.Transport{MaxIdleConnsPerHost: workers, MaxConnsPerHost: workers},
	}
	refresh := func(token string) (string, error) {
		req, err := http.NewRequest(http.MethodPost, f.s.root+"/oauth2/token", strings.NewReader(url.Values{
			"grant_type": {"refresh_token"}, "refresh_token": {token},
		}.Encode()))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.SetBasicAuth(url.QueryEscape(f.clientID), url.QueryEscape(f.clientSecret))
		res, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer res.Body.Close()
		var body struct {
			RefreshToken string `json:"refresh_token"`
			Error        string `json:"error"`
		}
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			return "", err
		}
		if res.StatusCode != http.StatusOK || body.RefreshToken == "" {
			return "", fmt.Errorf("%d %s", res.StatusCode, body.Error)
		}
		return body.RefreshToken, nil
	}
	// Each worker keeps to its own people, as each person's app does.
	run := func(count int) []time.Duration {
		latencies := make([]time.Duration, count)
		var wg sync.WaitGroup
		for w := range workers {
			wg.Go(func() {
				for i := w; i < count; i += workers {
					who := i % (working / workers * workers)
					started := time.Now()
					next, err := refresh(tokens[who])
					if err != nil {
						t.Errorf("refresh %d: %v", i, err)
						return
					}
					latencies[i], tokens[who] = time.Since(started), next
				}
			})
		}
		wg.Wait()
		return latencies
	}

	run(working / workers * workers)
	exec("VACUUM ANALYZE refresh_tokens")
	exec("CHECKPOINT")

	type usage struct {
		WAL, Rows, Bytes, Updated, Hot int64
	}
	measure := func() (u usage) {
		time.Sleep(1100 * time.Millisecond) // Postgres reports its counts once a second.
		scan(&u, `SELECT pg_wal_lsn_diff(pg_current_wal_lsn(), '0/0')::bigint AS wal,
			(SELECT count(*) FROM refresh_tokens) AS rows, pg_total_relation_size('refresh_tokens') AS bytes,
			n_tup_upd AS updated, n_tup_hot_upd AS hot FROM pg_stat_user_tables WHERE relname = 'refresh_tokens'`)
		return u
	}

	before := measure()
	started := time.Now()
	latencies := run(refreshes)
	elapsed := time.Since(started)
	after := measure()
	if t.Failed() {
		return
	}

	slices.Sort(latencies)
	at := func(p float64) time.Duration {
		return latencies[int(float64(len(latencies)-1)*p)].Round(10 * time.Microsecond)
	}
	each := func(a, b int64) float64 { return float64(b-a) / float64(refreshes) }
	added := after.Rows - before.Rows
	t.Logf("%d people, %d refreshes each behind them, %d refreshes, %d at once", families, history, refreshes, workers)
	t.Logf("  refreshes a second   %.0f", float64(refreshes)/elapsed.Seconds())
	t.Logf("  p50, p95, p99        %v, %v, %v", at(0.50), at(0.95), at(0.99))
	t.Logf("  rows added           %.2f a refresh", each(before.Rows, after.Rows))
	t.Logf("  written ahead (WAL)  %.1f kB a refresh", each(before.WAL, after.WAL)/1024)
	t.Logf("  updates in no index  %.0f%%", 100*float64(after.Hot-before.Hot)/float64(max(1, after.Updated-before.Updated)))
	t.Logf("  the table            %d rows, %.0f MB, %.0f bytes a person", after.Rows, float64(after.Bytes)/1e6, float64(after.Bytes)/float64(families))

	if oneRow && added != 0 {
		t.Errorf("%d refreshes added %d rows, want none: a family is one row", refreshes, added)
	}
	if p99 := at(0.99); p99 > 2*time.Second {
		t.Errorf("p99 = %v, want well under 2s", p99)
	}
}

// loadTokens makes refresh tokens as the server does, with its own key where
// they are signed (oauth/refresh_token.go).
func loadTokens(t *testing.T, f *oauthFixture, signed bool) func(uuid.UUID) string {
	t.Helper()
	sealer, err := jose.NewSealer(f.s.cfg.SecretKey)
	if err != nil {
		t.Fatal(err)
	}
	where := model.ServerSecret{Name: model.ServerSecretTag}.ValueWhere()
	var sealed []byte
	if err := f.s.db.Raw("SELECT value FROM server_secrets WHERE name = ?", model.ServerSecretTag).Row().Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	key, err := sealer.OpenFor(where, sealed)
	if err != nil {
		t.Fatal(err)
	}
	sealer.UseTagKey(key)

	return func(family uuid.UUID) string {
		secret, _, err := model.NewSecret()
		if err != nil {
			t.Fatal(err)
		}
		if !signed {
			return secret
		}
		raw, err := base64.RawURLEncoding.DecodeString(secret)
		if err != nil {
			t.Fatal(err)
		}
		body := append(family[:], raw...)
		return "r1." + base64.RawURLEncoding.EncodeToString(append(body, sealer.Tag("refresh token", body)...))
	}
}

func loadSetting(name string, otherwise int) int {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil && n >= 0 {
		return n
	}
	return otherwise
}
