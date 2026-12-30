#!/usr/bin/env bash
#
# Measures what a token refresh costs with many people signed in, on a
# throwaway database: this code, and another commit's beside it.
#
#   scripts/load-test.sh                # this code
#   scripts/load-test.sh origin/main    # that commit, then this code
#
# IAM_LOAD_FAMILIES, IAM_LOAD_HISTORY and IAM_LOAD_REFRESHES size it
# (tests/integration/load_refresh_test.go). The server, the load and Postgres
# share this machine, so the numbers compare two commits; they do not size a
# server.
set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

load_env
dsn="${IAM_TEST_DB_DSN:-${DB_URL:-${IAM_DB_DSN:-}}}"
[[ -n $dsn ]] || die "no database to test against: set IAM_DB_DSN in .env.local, or IAM_TEST_DB_DSN"
export IAM_TEST_DB_DSN="$dsn" GIN_MODE=release IAM_TEST_REDIS="${IAM_TEST_REDIS:-}"
export IAM_LOAD_FAMILIES="${IAM_LOAD_FAMILIES:-100000}" IAM_LOAD_HISTORY="${IAM_LOAD_HISTORY:-10}" IAM_LOAD_REFRESHES="${IAM_LOAD_REFRESHES:-40000}"

measure() { # measure <folder> <name>
	echo "==> $2"
	(cd "$1" && go test -count=1 -timeout 15m -v -run '^TestLiveRefreshLoad$' ./tests/integration) >"$work/log" 2>&1 ||
		{ tail -n 40 "$work/log" >&2; die "the load test failed on $2"; }
	sed -n 's/^ *load_refresh_test.go:[0-9]*: //p' "$work/log"
}

work="$(mktemp -d)"
other="$work/other"
trap '[[ ! -d $other ]] || git worktree remove --force "$other"; rm -rf "$work"' EXIT

if [[ -n ${1:-} ]]; then
	commit="$(git rev-parse --verify --short "$1^{commit}")" || die "no commit $1"
	git worktree add -q --detach "$other" "$commit"
	cp tests/integration/load_refresh_test.go "$other/tests/integration/"
	measure "$other" "$1 ($commit)"
fi
measure . "this code"
