package changelogs

import (
	"context"
	"database/sql"
)

// The sweep asks every hour for the accounts whose week has passed: only the
// few waiting are indexed, built without holding up writes to users.
func init() {
	addOutsideTransaction(10, upAccountDeletionIndex, downAccountDeletionIndex)
}

func upAccountDeletionIndex(ctx context.Context, db *sql.DB) error {
	return onOneConnection(ctx, db, "indexing the accounts waiting to be deleted",
		`DROP INDEX CONCURRENTLY IF EXISTS idx_users_delete_after`,
		`CREATE INDEX CONCURRENTLY idx_users_delete_after ON users (delete_after) WHERE delete_after IS NOT NULL`,
	)
}

func downAccountDeletionIndex(ctx context.Context, db *sql.DB) error {
	return onOneConnection(ctx, db, "dropping the index of accounts waiting to be deleted",
		`DROP INDEX CONCURRENTLY IF EXISTS idx_users_delete_after`,
	)
}
