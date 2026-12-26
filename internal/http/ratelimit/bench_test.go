package ratelimit

import (
	"context"
	"strconv"
	"sync/atomic"
	"testing"
)

func BenchmarkAllowInMemory(b *testing.B) {
	l := New(1_000_000)
	ctx := context.Background()
	var next atomic.Uint64

	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			l.Allow(ctx, "198.51.100."+strconv.FormatUint(next.Add(1)%250, 10))
		}
	})
}
