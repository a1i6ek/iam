package changelogs

import (
	"context"
	"database/sql"
)

// The project was renamed from id to iam, and with it the slug identifiers
// are built from (internal/brand). What an installation stored under the old
// one is renamed too: the system APIs' identifiers, the resources the tokens
// and requests under way name, and the sign-in pages' translations. Written
// out rather than built from the slug, so this does the same thing whatever
// the slug becomes.
func init() {
	add(5, upRenameToIAM, downRenameToIAM)
}

var renamedAPIs = [][2]string{
	{"urn:id:admin-api", "urn:iam:admin-api"},
	{"urn:id:my-api", "urn:iam:my-api"},
}

func upRenameToIAM(_ context.Context, tx *sql.Tx) error {
	return run(tx, "renaming id to iam", renameStatements(false)...)
}

// downRenameToIAM puts the old names back. Tokens issued for the new
// identifiers stop being accepted, as they would for any API renamed.
func downRenameToIAM(_ context.Context, tx *sql.Tx) error {
	return run(tx, "renaming iam back to id", renameStatements(true)...)
}

func renameStatements(back bool) []string {
	// refresh_tokens grows, and resource has no index.
	statements := []string{`SET LOCAL statement_timeout = 0`}
	for _, pair := range renamedAPIs {
		from, to := pair[0], pair[1]
		if back {
			from, to = to, from
		}
		// Only the server's own APIs: one an administrator named is theirs.
		statements = append(statements,
			`UPDATE apis SET identifier = '`+to+`' WHERE identifier = '`+from+`' AND system <> ''`)
		for _, table := range []string{"refresh_tokens", "authorization_codes", "authorization_requests", "device_authorizations"} {
			statements = append(statements,
				`UPDATE `+table+` SET resource = '`+to+`' WHERE resource = '`+from+`'`)
		}
	}
	from, to := "id", "iam"
	if back {
		from, to = to, from
	}
	return append(statements, `UPDATE translations SET app = '`+to+`' WHERE app = '`+from+`'`)
}
