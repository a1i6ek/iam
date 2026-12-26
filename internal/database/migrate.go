package database

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
	"github.com/pressly/goose/v3/lock"
	"gorm.io/gorm"

	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/database/migrations"
)

func Migrate(db *gorm.DB, log *slog.Logger) error {
	ctx := context.Background()
	if err := refuseSquashedHistory(db); err != nil {
		return err
	}
	provider, err := newProvider(db)
	if err != nil {
		return err
	}

	before, err := provider.GetDBVersion(ctx)
	if err != nil {
		return err
	}
	if _, err := provider.Up(ctx); err != nil {
		return err
	}
	after, err := provider.GetDBVersion(ctx)
	if err != nil {
		return err
	}

	if after == before {
		log.Info("database is up to date", "version", after)
	} else {
		log.Info("migrations applied", "from", before, "to", after)
	}
	return nil
}

const VersionTable = "schema_migrations"

var ErrSquashedHistory = errors.New("this database was made by migrations that have since been squashed " +
	"into one setup, and cannot be stepped forward: back it up and start the server on a new, empty " +
	"database (a development one: make db-reset)")

func refuseSquashedHistory(db *gorm.DB) error {
	var before, exists bool
	err := db.Raw(`SELECT to_regclass('goose_db_version') IS NOT NULL, to_regclass(?) IS NOT NULL`, VersionTable).
		Row().Scan(&before, &exists)
	if err != nil || before {
		return cmp.Or(err, ErrSquashedHistory)
	}
	if !exists {
		return nil
	}

	var applied []int64
	err = db.Raw(`SELECT DISTINCT version_id FROM ` + VersionTable + ` WHERE version_id > 0 AND is_applied`).
		Scan(&applied).Error
	if err != nil {
		return err
	}
	known := map[int64]bool{}
	for _, migration := range migrations.All() {
		known[migration.Version] = true
	}
	for _, version := range applied {
		if !known[version] {
			return ErrSquashedHistory
		}
	}

	// A version 1 from before a fold is version 1 still, but lacks what the
	// setup makes today: the providers' app client ids, which no earlier setup
	// has, tell them apart.
	if slices.Contains(applied, 1) {
		var folded bool
		err = db.Raw(`SELECT EXISTS (SELECT 1 FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = 'social_providers' AND column_name = 'native_client_ids')`).
			Row().Scan(&folded)
		if err != nil {
			return err
		}
		if !folded {
			return ErrSquashedHistory
		}
	}
	return nil
}

func MigrateDown(db *gorm.DB, log *slog.Logger) error {
	ctx := context.Background()
	provider, err := newProvider(db)
	if err != nil {
		return err
	}

	if _, err := provider.Down(ctx); err != nil {
		return err
	}
	version, err := provider.GetDBVersion(ctx)
	if err != nil {
		return err
	}

	log.Info("rolled back", "version", version)
	return nil
}

func MigrateReset(db *gorm.DB, log *slog.Logger) error {
	if err := refuseSquashedHistory(db); errors.Is(err, ErrSquashedHistory) {
		if err := dropEveryTable(db); err != nil {
			return err
		}
		log.Info("dropped a database from before the squash, to build it again")
	} else if err != nil {
		return err
	}

	provider, err := newProvider(db)
	if err != nil {
		return err
	}

	ctx := context.Background()
	if _, err := provider.DownTo(ctx, 0); err != nil {
		return fmt.Errorf("take the database down: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("build the database again: %w", err)
	}

	log.Info("database reset")
	return nil
}

func dropEveryTable(db *gorm.DB) error {
	var tables []string
	if err := db.Raw(`SELECT quote_ident(tablename) FROM pg_tables WHERE schemaname = current_schema()`).
		Scan(&tables).Error; err != nil {
		return err
	}
	if len(tables) == 0 {
		return nil
	}
	return db.Exec("DROP TABLE " + strings.Join(tables, ", ") + " CASCADE").Error
}

type MigrationState struct {
	Version   int64
	Applied   bool
	AppliedAt time.Time
}

func MigrateStatus(db *gorm.DB) ([]MigrationState, error) {
	provider, err := newProvider(db)
	if err != nil {
		return nil, err
	}

	statuses, err := provider.Status(context.Background())
	if err != nil {
		return nil, err
	}

	states := make([]MigrationState, 0, len(statuses))
	for _, status := range statuses {
		states = append(states, MigrationState{
			Version:   status.Source.Version,
			Applied:   status.State == goose.StateApplied,
			AppliedAt: status.AppliedAt,
		})
	}
	return states, nil
}

func newProvider(db *gorm.DB) (*goose.Provider, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	locker, err := lock.NewPostgresSessionLocker(
		lock.WithLockID(migrationLockID()),
		// Asked for every second, for up to ten minutes: a long migration
		// on another instance is waited for, not failed.
		lock.WithLockTimeout(1, 600),
		lock.WithUnlockTimeout(1, 60),
	)
	if err != nil {
		return nil, err
	}

	store, err := database.NewStore(database.DialectPostgres, VersionTable)
	if err != nil {
		return nil, err
	}

	return goose.NewProvider(goose.DialectCustom, sqlDB, nil,
		goose.WithStore(store),
		goose.WithGoMigrations(migrations.All()...),
		goose.WithDisableGlobalRegistry(true),
		goose.WithSessionLocker(locker),
	)
}

// migrationLockID is this project's advisory lock, so another program
// migrating with goose on the same server waits for nothing of ours.
func migrationLockID() int64 {
	sum := fnv.New64a()
	_, _ = sum.Write([]byte(brand.Slug + " migrations"))
	return int64(sum.Sum64() >> 1)
}

func (s MigrationState) String() string {
	if !s.Applied {
		return fmt.Sprintf("%05d  pending", s.Version)
	}
	return fmt.Sprintf("%05d  applied %s", s.Version, s.AppliedAt.Local().Format(time.DateTime))
}
