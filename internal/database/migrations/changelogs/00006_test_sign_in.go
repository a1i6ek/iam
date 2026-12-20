package changelogs

import (
	"context"
	"database/sql"
)

// Test numbers and test addresses (model/test_sign_in.go): listed in the
// phone and mail settings, they sign in with the fixed code and are sent
// nothing. Both tables hold one row, so the columns go on inside the
// transaction.
func init() {
	add(6, upTestSignIn, downTestSignIn)
}

func upTestSignIn(_ context.Context, tx *sql.Tx) error {
	return run(tx, "adding test numbers and addresses",
		`ALTER TABLE phone_settings ADD COLUMN test_numbers jsonb NOT NULL DEFAULT '[]'`,
		`ALTER TABLE mail_settings ADD COLUMN test_addresses jsonb NOT NULL DEFAULT '[]'`,
	)
}

// downTestSignIn drops both lists: those numbers and addresses are sent
// codes like any other.
func downTestSignIn(_ context.Context, tx *sql.Tx) error {
	return run(tx, "dropping test numbers and addresses",
		`ALTER TABLE phone_settings DROP COLUMN IF EXISTS test_numbers`,
		`ALTER TABLE mail_settings DROP COLUMN IF EXISTS test_addresses`,
	)
}
