#!/usr/bin/env bash
#
# Runs every TestLive… test against Postgres and Redis, each on a throwaway
# database of its own.
#
#   scripts/test-integration.sh        # all of them
#   scripts/test-integration.sh 2/4    # the second of four shares
#
# The first share is every package but tests/integration, the largest by far,
# whose tests the others split by name: each test is in exactly one.
set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

shard="${1:-}"
[[ -z $shard || $shard =~ ^([1-9][0-9]*)/([1-9][0-9]*)$ ]] || die "the share is n/of, such as 2/4, not $shard"
index="${BASH_REMATCH[1]:-}" of="${BASH_REMATCH[2]:-}"
[[ -z $shard ]] || ((of >= 2 && index <= of)) || die "there is no share $shard"

load_env
dsn="${IAM_TEST_DB_DSN:-${DB_URL:-${IAM_DB_DSN:-}}}"
[[ -n $dsn ]] || die "no database to test against: set IAM_DB_DSN in .env.local, or IAM_TEST_DB_DSN"
export IAM_TEST_DB_DSN="$dsn"
export IAM_TEST_REDIS="${IAM_TEST_REDIS:-${IAM_REDIS_HOST:+$IAM_REDIS_HOST:${IAM_REDIS_PORT:-6379}}}"
# A failure prints what the test logged: not every route of every server too.
export GIN_MODE="${GIN_MODE:-release}"

live() { go test -count=1 -parallel 8 "$@"; }

if [[ -z $shard ]]; then
	live -run Live ./internal/... ./tests/...
elif ((index == 1)); then
	packages="$(go list ./internal/... ./tests/... | grep -v '/tests/integration$')"
	# shellcheck disable=SC2086 # one package per word
	live -run Live $packages
else
	listed="$(go test -list Live ./tests/integration)"
	names="$(awk -v n="$((index - 2))" -v of="$((of - 1))" '/^Test/ && i++ % of == n' <<<"$listed" | paste -sd '|' -)"
	[[ -n $names ]] || die "share $shard has no tests"
	live -run "^($names)\$" ./tests/integration
fi
