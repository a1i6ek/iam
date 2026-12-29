package store

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/a1i6ek/iam/internal/cache"
)

func (s *Store) WithCache(r *cache.Redis) *Store {
	s.cache = r.CacheDB()
	s.sessions = r.SessionDB()
	return s
}

func (s *Store) in(group string) *cache.Cache {
	if slices.Contains(cache.Groups[cache.SessionDatabase], group) {
		return s.sessions
	}
	return s.cache
}

func cached[T any](ctx context.Context, s *Store, group, entry string, load func() (T, error)) (T, error) {
	return cachedFor(ctx, s, group, entry, cache.TTL, load)
}

// cachedFor is cached for a group that ages out instead of being forgotten:
// what it holds may be up to ttl old.
//
// Requests that miss the same entry at once share one load. They share it by
// the group's version, so one that began after a write never gets what was read
// before it; with no Redis there is no version, and each loads for itself.
func cachedFor[T any](ctx context.Context, s *Store, group, entry string, ttl time.Duration, load func() (T, error)) (T, error) {
	var kept T
	version, hit := s.in(group).Read(ctx, group, entry, &kept)
	if hit {
		return kept, nil
	}
	if version == "" {
		return load()
	}

	// own is what this request loaded, where it was the one that did. The
	// others each decode a copy, as from Redis, so none changes another's.
	var own *T
	shared, err, _ := s.loads.Do(group+" "+version+" "+entry, func() (any, error) {
		value, err := load()
		if err != nil {
			return nil, err
		}
		own = &value

		raw, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		s.in(group).Write(ctx, group, entry, raw, version, ttl)

		return raw, nil
	})
	if own != nil {
		return *own, nil
	}

	var value T
	if err == nil {
		err = json.Unmarshal(shared.([]byte), &value)
		return value, err
	}
	// The request that was loading gave up; this one did not.
	if gaveUp := errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded); gaveUp && ctx.Err() == nil {
		return load()
	}

	return value, err
}

// forget is called only after commit; forgetting earlier would let a reader
// cache the old row again.
func (s *Store) forget(ctx context.Context, groups ...string) {
	ctx, cancel := afterCommit(ctx)
	defer cancel()

	for _, group := range groups {
		s.in(group).Forget(ctx, group)
	}
}

const afterCommitTimeout = 2 * time.Second

func afterCommit(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), afterCommitTimeout)
}

func (s *Store) forgetting(ctx context.Context, err error, groups ...string) error {
	if err == nil {
		s.forget(ctx, groups...)
	}

	return err
}
