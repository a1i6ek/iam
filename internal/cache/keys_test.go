package cache

import (
	"context"
	"testing"
)

func TestLiveKeyNamesAndFlush(t *testing.T) {
	r := liveRedis(t)
	ctx := context.Background()

	keep(t, r.Cache, Languages, "all", "en")
	keep(t, r.Sessions, Admins, "ada", "Ada")

	if names, err := r.Cache.KeyNames(ctx, "languages:entry:all"); err != nil || len(names) != 1 {
		t.Fatalf("key names = %v, %v; want the languages' one value", names, err)
	}

	if err := r.Cache.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	wantMiss(t, r.Cache, Languages, "all", "the cache database was flushed")
	wantHit(t, r.Sessions, Admins, "ada", "Ada")
}
