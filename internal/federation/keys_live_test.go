package federation

import (
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/database/databasetest"
	"github.com/a1i6ek/iam/internal/store"
)

func testStore(t *testing.T) *store.Store {
	t.Helper()

	db, _ := databasetest.Open(t)

	return store.New(db)
}

type clock struct{ at time.Time }

func (c *clock) now() time.Time { return c.at }

func (c *clock) advance(d time.Duration) { c.at = c.at.Add(d) }
