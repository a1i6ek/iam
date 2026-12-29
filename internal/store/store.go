// Package store is the only place that writes queries: everything above it gets
// models and this package's errors.
package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"

	"github.com/a1i6ek/iam/internal/cache"
)

type Store struct {
	db       *gorm.DB
	cache    *cache.Cache
	sessions *cache.Cache
	loads    singleflight.Group

	onLogout func()
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

var ErrNotFound = errors.New("not found")

var ErrDuplicate = errors.New("already exists")

func translate(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrNotFound
	case isUniqueViolation(err):
		return fmt.Errorf("%w: %w", ErrDuplicate, err)
	default:
		return err
	}
}

const uniqueViolation = "23505"

func isUniqueViolation(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.Code == uniqueViolation
}

// likeEscaper escapes what LIKE treats specially, so a search for "50%" or
// "first_name" finds those characters rather than matching anything.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func contains(search string) string {
	return "%" + likeEscaper.Replace(strings.ToLower(search)) + "%"
}

// ErrAlreadyUsed is a single-use secret presented again; it differs from
// ErrNotFound because a replay revokes what the first use issued.
var ErrAlreadyUsed = errors.New("already used")

func (s *Store) Ready(ctx context.Context) error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}
