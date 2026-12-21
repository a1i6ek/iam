package changelogs

import (
	"context"
	"database/sql"
)

// An account its person asked to delete waits a week, when it can still be
// kept, before the sweep deletes it (model.User.DeleteAfter). Nullable, so
// adding it rewrites no row; its index comes next, outside a transaction.
func init() {
	add(9, upAccountDeletion, downAccountDeletion)
}

func upAccountDeletion(_ context.Context, tx *sql.Tx) error {
	return run(tx, "letting an account wait to be deleted",
		`ALTER TABLE users ADD COLUMN delete_after timestamptz`,
	)
}

// downAccountDeletion forgets which accounts were waiting to be deleted: they
// are kept.
func downAccountDeletion(_ context.Context, tx *sql.Tx) error {
	return run(tx, "forgetting the accounts waiting to be deleted",
		`ALTER TABLE users DROP COLUMN IF EXISTS delete_after`,
	)
}
