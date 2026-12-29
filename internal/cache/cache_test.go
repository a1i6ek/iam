package cache

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/config"
)

const testRedisEnv = "IAM_TEST_REDIS"

func liveRedis(t *testing.T) *Redis {
	t.Helper()

	addr := os.Getenv(testRedisEnv)
	if addr == "" {
		t.Skipf("%s is not set", testRedisEnv)
	}

	host, portText, _ := strings.Cut(addr, ":")
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("%s = %q, want host:port", testRedisEnv, addr)
	}

	suffix := make([]byte, 6)
	_, _ = rand.Read(suffix)
	prefix := brand.Slug + "_test_" + hex.EncodeToString(suffix) + ":"

	r, err := Open(context.Background(), config.Redis{Host: host, Port: port, CacheDB: 14, SessionDB: 15, Prefix: prefix},
		slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		ctx := context.Background()
		for _, c := range r.Databases() {
			if err := c.Flush(ctx); err != nil {
				t.Error(err)
			}
			if left, _ := c.client.Keys(ctx, prefix+"*").Result(); len(left) > 0 {
				t.Errorf("Flush left %v in the %s database", left, c.name)
			}
		}
		_ = r.Close()
	})

	return r
}

func liveCache(t *testing.T) *Cache {
	t.Helper()
	return liveRedis(t).Cache
}

func TestNoRedisIsAnEmptyCache(t *testing.T) {
	r, err := Open(context.Background(), config.Redis{}, slog.Default())
	if err != nil || r != nil {
		t.Fatalf("Open(no host) = %v, %v; want nil, nil", r, err)
	}
	c := r.CacheDB()

	keep(t, c, Languages, "all", "en")
	c.Forget(t.Context(), Languages)
	r.ForgetEverything(t.Context())
	wantMiss(t, c, Languages, "all", "there is no Redis")
	if r.SessionDB() != nil || r.Databases() != nil {
		t.Error("no Redis had a session database")
	}
	if err := r.Close(); err != nil {
		t.Error(err)
	}
}

func TestOpenRefusesARedisThatDoesNotAnswer(t *testing.T) {
	_, err := Open(context.Background(), config.Redis{Host: "127.0.0.1", Port: 1}, slog.Default())
	if err == nil {
		t.Fatal("Open() = nothing, want an error naming the address")
	}
	if !strings.Contains(err.Error(), "127.0.0.1:1") {
		t.Errorf("error = %q, want it to say where it looked", err)
	}
}

// keep stores a value as the store does, under the version it read, and get
// reads one.
func keep(t *testing.T, c *Cache, group, entry string, value any) {
	t.Helper()

	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}

	var ignored json.RawMessage
	version, _ := c.Read(t.Context(), group, entry, &ignored)
	c.Write(t.Context(), group, entry, raw, version, TTL)
}

func get(t *testing.T, c *Cache, group, entry string) (string, bool) {
	t.Helper()

	var value string
	_, hit := c.Read(t.Context(), group, entry, &value)
	return value, hit
}

func wantHit(t *testing.T, c *Cache, group, entry, want string) {
	t.Helper()
	if got, hit := get(t, c, group, entry); !hit || got != want {
		t.Errorf("%s %s = %q, %v; want %q kept", group, entry, got, hit, want)
	}
}

func wantMiss(t *testing.T, c *Cache, group, entry, why string) {
	t.Helper()
	if got, hit := get(t, c, group, entry); hit {
		t.Errorf("%s %s = %q, want a miss: %s", group, entry, got, why)
	}
}

func TestLiveForgettingAGroup(t *testing.T) {
	c := liveCache(t)

	keep(t, c, Languages, "ru", "Войти")
	keep(t, c, Organization, "settings", brand.Name)
	wantHit(t, c, Languages, "ru", "Войти")
	wantMiss(t, c, Languages, "de", "nobody kept it")

	c.Forget(t.Context(), Languages)

	wantMiss(t, c, Languages, "ru", "its group was forgotten")
	wantHit(t, c, Organization, "settings", brand.Name)
}

func TestLiveAValueLoadedBeforeAWriteIsNeverServedAfterIt(t *testing.T) {
	c := liveCache(t)
	ctx := t.Context()

	var ignored string
	version, _ := c.Read(ctx, Languages, "all", &ignored)
	c.Forget(ctx, Languages)
	c.Write(ctx, Languages, "all", []byte(`"stale"`), version, TTL)

	wantMiss(t, c, Languages, "all", "it was loaded before the write that forgot the group")
}

func TestLiveALostVersionBringsNothingBack(t *testing.T) {
	c := liveCache(t)

	keep(t, c, Languages, "all", "from before")
	if err := c.client.Del(t.Context(), c.versionKey(Languages)).Err(); err != nil {
		t.Fatal(err)
	}

	wantMiss(t, c, Languages, "all", "redis evicted the group's version")
	keep(t, c, Languages, "all", "after")
	wantHit(t, c, Languages, "all", "after")
}

func TestLiveStartingForgetsEverything(t *testing.T) {
	r := liveRedis(t)

	keep(t, r.Cache, Languages, "all", "another database's")
	keep(t, r.Sessions, Clients, "web", "another database's")

	r.ForgetEverything(t.Context())

	wantMiss(t, r.Cache, Languages, "all", "the server started")
	wantMiss(t, r.Sessions, Clients, "web", "the server started")
}

func TestLiveTakeSharesOneBucket(t *testing.T) {
	c := liveRedis(t).Sessions
	ctx := context.Background()

	const perMinute = 3

	for i := range perMinute {
		ok, _, err := c.Take(ctx, "public:203.0.113.7", perMinute)
		if err != nil || !ok {
			t.Fatalf("attempt %d = %v, %v; want allowed", i+1, ok, err)
		}
	}

	ok, wait, err := c.Take(ctx, "public:203.0.113.7", perMinute)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("the attempt after the burst was allowed")
	}
	if wait <= 0 || wait > 21e9 {
		t.Errorf("wait = %v, want about the 20 seconds one token takes to refill", wait)
	}

	if ok, _, _ := c.Take(ctx, "public:203.0.113.8", perMinute); !ok {
		t.Error("another address was refused")
	}
	if ok, _, _ := c.Take(ctx, "admin:203.0.113.7", perMinute); !ok {
		t.Error("the admin server's bucket was spent by the public server")
	}
}

func TestLiveAForgetThatFailedIsMadeFirst(t *testing.T) {
	c := liveCache(t)
	keep(t, c, Languages, "all", "before the write")

	// What Forget leaves behind when Redis did not answer it.
	c.pending[Languages] = 1

	wantMiss(t, c, Languages, "all", "a write's forget was pending")
	if c.hasPending() {
		t.Errorf("pending = %v after Redis answered, want none", c.pending)
	}

	keep(t, c, Languages, "all", "after the write")
	wantHit(t, c, Languages, "all", "after the write")
}

func TestLiveCooldownAfterAFailure(t *testing.T) {
	c := liveCache(t)
	ctx := t.Context()

	keep(t, c, Languages, "all", "before the write")
	c.failed(ctx, errors.New("redis did not answer"))

	wantMiss(t, c, Languages, "all", "redis is in its cooldown")
	if _, _, err := c.Take(ctx, "public:203.0.113.7", 5); !errors.Is(err, errUnavailable) {
		t.Errorf("Take() during the cooldown = %v, want errUnavailable", err)
	}

	c.Forget(ctx, Languages)
	c.retryAt = time.Time{}

	wantMiss(t, c, Languages, "all", "a write was made during the cooldown")
	keep(t, c, Languages, "all", "after the write")
	wantHit(t, c, Languages, "all", "after the write")
}

func TestAfterTheCooldownOneCallerTries(t *testing.T) {
	c := &Cache{log: slog.New(slog.DiscardHandler)}
	c.failed(t.Context(), errors.New("redis did not answer"))

	if c.available() {
		t.Error("redis was asked during the cooldown")
	}

	c.retryAt = time.Time{}
	if !c.available() {
		t.Error("nobody tried after the cooldown")
	}
	if c.available() {
		t.Error("a second caller tried before the first was answered")
	}

	c.recovered()
	for range 2 {
		if !c.available() {
			t.Error("redis answered, and is not used by everyone")
		}
	}
}

func TestOnlyRedisFailingStartsTheCooldown(t *testing.T) {
	gone, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name string
		ctx  context.Context
		err  error
		down bool
	}{
		{"the caller went away", gone, context.Canceled, false},
		{"a dial timed out", context.Background(), context.DeadlineExceeded, true},
		{"the connection was refused", context.Background(), errors.New("connection refused"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Cache{log: slog.New(slog.DiscardHandler)}
			c.failed(tt.ctx, tt.err)
			if c.down != tt.down {
				t.Errorf("down = %v, want %v", c.down, tt.down)
			}
		})
	}
}

func TestAnUnreachableRedisIsAMissAndRemembersWhatToForget(t *testing.T) {
	c := &Cache{
		client:  redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1, DialerRetries: 1}),
		log:     slog.New(slog.DiscardHandler),
		pending: map[string]uint64{},
	}
	t.Cleanup(func() { _ = c.Close() })

	c.Forget(t.Context(), Languages)
	c.Forget(t.Context(), Organization)

	if want := map[string]uint64{Languages: 1, Organization: 2}; !maps.Equal(c.pending, want) {
		t.Errorf("pending = %v, want %v", c.pending, want)
	}
	if version, hit := c.Read(t.Context(), Languages, "all", new(string)); version != "" || hit {
		t.Errorf("Read() = %q, %v; want nothing to write back under", version, hit)
	}
}
