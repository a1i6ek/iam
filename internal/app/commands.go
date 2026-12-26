package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/a1i6ek/iam/internal/config"
	"github.com/a1i6ek/iam/internal/crypto/jose"
	"github.com/a1i6ek/iam/internal/database"
	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

func Migrate(cfg config.Config, log *slog.Logger, command string, report func(string)) error {
	ownerCfg := cfg.DB
	if cfg.DB.MigrateDSN != "" {
		ownerCfg.DSN = cfg.DB.MigrateDSN
	}
	owner, err := database.Open(ownerCfg, log)
	if err != nil {
		return err
	}
	defer database.Close(owner)

	switch command {
	case "up":
		if cfg.DB.MigrateDSN != "" {
			return database.MigrateAsOwner(cfg.DB, log)
		}
		return database.Migrate(owner, log)
	case "down":
		return database.MigrateDown(owner, log)
	case "status":
		states, err := database.MigrateStatus(owner)
		if err != nil {
			return err
		}
		for _, state := range states {
			report(fmt.Sprint(state))
		}
		return nil
	case "reset":
		if err := database.MigrateReset(owner, log); err != nil {
			return err
		}
		if cfg.DB.MigrateDSN != "" {
			return database.MigrateAsOwner(cfg.DB, log)
		}
		return nil
	default:
		return fmt.Errorf("unknown command %q: want up, down, status or reset", command)
	}
}

func CreateFirstAdmin(ctx context.Context, cfg config.Config, log *slog.Logger, created *model.Admin) error {
	db, err := database.Open(cfg.DB, log)
	if err != nil {
		return err
	}
	defer database.Close(db)

	return store.New(db).CreateFirstAdmin(ctx, created)
}

// Reseal seals every sealed value again under IAM_SECRET_KEY, opening each
// with whichever of it and IAM_OLD_SECRET_KEYS sealed it, and reports how
// many it changed in each column. It may be stopped and run again; once it
// has run through, the old keys open nothing any more and may be dropped.
func Reseal(ctx context.Context, cfg config.Config, log *slog.Logger, report func(string)) error {
	db, err := database.Open(cfg.DB, log)
	if err != nil {
		return err
	}
	defer database.Close(db)

	sealer, err := jose.NewSealer(cfg.SecretKey, cfg.OldSecretKeys...)
	if err != nil {
		return err
	}

	st := store.New(db)
	for _, column := range store.SealedColumns {
		changed, err := st.Reseal(ctx, column, sealer)
		if err != nil {
			return err
		}
		report(fmt.Sprintf("%s.%s: %d sealed again", column.Table, column.Column, changed))
	}
	return nil
}
