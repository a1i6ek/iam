package cache

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

const cooldown = 5 * time.Second

var errUnavailable = errors.New("redis is not answering")

// available says whether to ask Redis. After a failure nobody does for the
// cooldown; then one caller at a time tries, and the rest go on without it
// until that one is answered, rather than all waiting for a timeout.
func (c *Cache) available() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.down {
		return true
	}

	now := time.Now()
	if now.Before(c.retryAt) {
		return false
	}
	c.retryAt = now.Add(cooldown)

	return true
}

// failed starts the cooldown, unless it was the caller who gave up. The
// context says that, not the error: a dial that timed out is a
// DeadlineExceeded too.
func (c *Cache) failed(ctx context.Context, err error) {
	if ctx.Err() != nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.retryAt = time.Now().Add(cooldown)

	if !c.down {
		c.log.Warn("cache: redis did not answer; reading the database until it does", "error", err)
		c.down = true
	}
}

func (c *Cache) recovered() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.down {
		c.log.Info("cache: redis is answering again")
		c.down = false
	}
}

type quiet struct{ log *slog.Logger }

func (q quiet) Printf(ctx context.Context, format string, v ...any) {
	q.log.DebugContext(ctx, "redis: "+fmt.Sprintf(format, v...))
}
