package cache

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/a1i6ek/iam/internal/metrics"
)

// TTL bounds how long an entry nobody reads takes up memory; writes forget
// what they change.
const TTL = time.Hour

// Read fills dst with a group's entry and says whether it had it. The version
// is the group's at that moment: what is then loaded from the database is
// written back under it (Write), so a Forget meanwhile leaves it unread. It is
// empty while there is no Redis to use.
func (c *Cache) Read(ctx context.Context, group, entry string, dst any) (version string, hit bool) {
	if c == nil || !c.available() || !c.settle(ctx) {
		return "", false
	}

	values, err := c.client.MGet(ctx, c.versionKey(group), c.entryKey(group, entry)).Result()
	if err != nil {
		c.failed(ctx, err)
		return "", false
	}

	version, _ = values[0].(string)
	if version == "" {
		if version, err = c.firstVersion(ctx, group); err != nil {
			c.failed(ctx, err)
			return "", false
		}
	}
	c.recovered()

	kept, _ := values[1].(string)
	of, raw, _ := bytes.Cut([]byte(kept), separator)
	hit = string(of) == version && json.Unmarshal(raw, dst) == nil

	result := "miss"
	if hit {
		result = "hit"
	}
	metrics.CacheReads.WithLabelValues(group, result).Inc()

	return version, hit
}

// Write keeps an entry, encoded as JSON, under the version Read gave.
func (c *Cache) Write(ctx context.Context, group, entry string, raw []byte, version string, ttl time.Duration) {
	if c == nil || version == "" || ctx.Err() != nil || !c.available() {
		return
	}

	value := slices.Concat([]byte(version), separator, raw)
	if err := c.client.Set(ctx, c.entryKey(group, entry), value, ttl).Err(); err != nil {
		c.failed(ctx, err)
		return
	}
	c.recovered()
}

// Forget drops everything cached in the given groups, for every process. It is
// called after a write commits; when Redis is unreachable the groups stay
// pending until it answers.
func (c *Cache) Forget(ctx context.Context, groups ...string) {
	if c == nil || len(groups) == 0 {
		return
	}

	err := errUnavailable
	if c.available() {
		if err = c.renew(ctx, groups); err == nil {
			c.recovered()
			return
		}
		c.failed(ctx, err)
	}

	c.mu.Lock()
	c.missed++
	for _, group := range groups {
		c.pending[group] = c.missed
	}
	c.mu.Unlock()

	c.log.Error("cache: could not forget a group; not using the cache until it is forgotten",
		"groups", groups, "error", err)
}

// settle forgets what is pending, and says whether nothing is.
func (c *Cache) settle(ctx context.Context) bool {
	c.mu.Lock()
	pending := maps.Clone(c.pending)
	c.mu.Unlock()

	if len(pending) == 0 {
		return true
	}

	groups := slices.Sorted(maps.Keys(pending))
	if err := c.renew(ctx, groups); err != nil {
		c.failed(ctx, err)
		return false
	}
	c.recovered()

	c.mu.Lock()
	// A group a write missed again meanwhile stays pending.
	maps.DeleteFunc(c.pending, func(group string, missed uint64) bool { return pending[group] == missed })
	settled := len(c.pending) == 0
	c.mu.Unlock()

	c.log.Info("cache: forgot what a write changed while redis was away", "groups", groups)

	return settled
}

func (c *Cache) hasPending() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.pending) > 0
}

// renew gives each group a version never used before. Versions are random, not
// counted: a counter that Redis evicted or lost would start again and bring
// back what it had named the first time.
func (c *Cache) renew(ctx context.Context, groups []string) error {
	pairs := make([]any, 0, 2*len(groups))
	for _, group := range groups {
		pairs = append(pairs, c.versionKey(group), rand.Text())
	}

	return c.client.MSet(ctx, pairs...).Err()
}

// firstVersion versions a group that has none. Of the processes that find it
// missing at once, one sets it and all of them read that one.
func (c *Cache) firstVersion(ctx context.Context, group string) (string, error) {
	key := c.versionKey(group)
	if err := c.client.SetNX(ctx, key, rand.Text(), 0).Err(); err != nil {
		return "", err
	}

	version, err := c.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", errEvicted
	}
	return version, err
}

var (
	separator  = []byte("\n")
	errEvicted = errors.New("redis dropped a key it was just given; is it out of memory?")
)

func (c *Cache) versionKey(group string) string {
	return c.key("cache", group, "version")
}

func (c *Cache) entryKey(group, entry string) string {
	return c.key("cache", group, "entry", entry)
}
