package changelogs

import (
	"context"
	"database/sql"
)

// Staying signed in is how the server works, not a choice (ADR 0037):
//
//   - every session renews in use, so login_flows.renew_sessions goes;
//   - every application with the refresh_token grant keeps people signed in,
//     its refresh families ending only unused, so applications.keep_signed_in
//     and the families' fixed end, applications.refresh_token_lifetime, go;
//   - what still has the old defaults, two weeks for a flow's sessions and
//     for an application's refresh tokens, moves to six months; a lifetime an
//     administrator chose is kept.
//
// Sessions and refresh tokens already handed out keep the end they were
// given, a refresh token's moving on at its next use.
func init() {
	add(8, upAlwaysSignedIn, downAlwaysSignedIn)
}

func upAlwaysSignedIn(_ context.Context, tx *sql.Tx) error {
	return run(tx, "always keeping people signed in",
		`UPDATE login_flows SET session_lifetime_hours = 4320 WHERE session_lifetime_hours = 336`,
		`UPDATE applications SET refresh_token_idle_lifetime = 15552000
			WHERE refresh_token_idle_lifetime = 1209600`,
		`ALTER TABLE login_flows DROP COLUMN renew_sessions`,
		`ALTER TABLE applications DROP COLUMN keep_signed_in`,
		`ALTER TABLE applications DROP COLUMN refresh_token_lifetime`,
	)
}

// downAlwaysSignedIn brings the switches back, on wherever they mean
// something, so nothing signs anyone out sooner: every application keeps
// people signed in, every flow renews, and families get a year's fixed end.
// The six months given to the old defaults are kept.
func downAlwaysSignedIn(_ context.Context, tx *sql.Tx) error {
	return run(tx, "keeping people signed in by choice",
		`ALTER TABLE applications ADD COLUMN refresh_token_lifetime bigint NOT NULL DEFAULT 31536000`,
		`ALTER TABLE applications ALTER COLUMN refresh_token_lifetime DROP DEFAULT`,
		`ALTER TABLE applications ADD COLUMN keep_signed_in boolean NOT NULL DEFAULT false`,
		`UPDATE applications SET keep_signed_in = true WHERE grant_types @> '["refresh_token"]'`,
		`ALTER TABLE login_flows ADD COLUMN renew_sessions boolean NOT NULL DEFAULT true`,
		`ALTER TABLE login_flows ALTER COLUMN renew_sessions DROP DEFAULT`,
	)
}
