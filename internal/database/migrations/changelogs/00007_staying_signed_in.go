package changelogs

import (
	"context"
	"database/sql"
)

// Staying signed in until signing out (ADR 0036):
//
//   - an application may keep people signed in (applications.keep_signed_in),
//     off for those there are, on for the account app, whose tokens live as
//     long as the browser session they name;
//   - a flow may renew its sessions in use (login_flows.renew_sessions), on
//     for every flow, so a session ends only when unused for its lifetime;
//   - a session records how long it renews for and when it was last used.
//     Those already made keep their fixed end (renew_for 0).
//
// Every column is added with a constant default, so adding it rewrites no
// rows, and user_sessions, which grows, is not scanned.
func init() {
	add(7, upStayingSignedIn, downStayingSignedIn)
}

func upStayingSignedIn(_ context.Context, tx *sql.Tx) error {
	return run(tx, "keeping people signed in",
		`ALTER TABLE applications ADD COLUMN keep_signed_in boolean NOT NULL DEFAULT false`,
		`UPDATE applications SET keep_signed_in = true,
			refresh_token_idle_lifetime = GREATEST(refresh_token_idle_lifetime, 15552000)
			WHERE client_id = 'my'`,
		`ALTER TABLE login_flows ADD COLUMN renew_sessions boolean NOT NULL DEFAULT true`,
		// Every flow there is renews; a new one says what it does.
		`ALTER TABLE login_flows ALTER COLUMN renew_sessions DROP DEFAULT`,
		`ALTER TABLE user_sessions ADD COLUMN renew_for bigint NOT NULL DEFAULT 0`,
		`ALTER TABLE user_sessions ADD COLUMN last_used_at timestamptz`,
	)
}

// downStayingSignedIn drops them: sessions end at the expiry their last
// renewal gave them, and refresh families at the one their last rotation did.
// The account app's longer idle lifetime is kept, within a year.
func downStayingSignedIn(_ context.Context, tx *sql.Tx) error {
	return run(tx, "no longer keeping people signed in",
		`ALTER TABLE user_sessions DROP COLUMN IF EXISTS last_used_at`,
		`ALTER TABLE user_sessions DROP COLUMN IF EXISTS renew_for`,
		`ALTER TABLE login_flows DROP COLUMN IF EXISTS renew_sessions`,
		`ALTER TABLE applications DROP COLUMN IF EXISTS keep_signed_in`,
	)
}
