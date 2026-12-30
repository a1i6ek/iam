#!/usr/bin/env bash
#
# Starts a real IAM and all five examples, signs people in to each of them,
# and checks that permissions, profiles and accounts work end to end. Then it
# takes everything down.
#
#   examples/e2e/run.sh                    # everything (make test-examples)
#   examples/e2e/run.sh api                # one part: api, web or flutter
#   examples/e2e/run.sh api,flutter        # or some of them, building only what they need
#   examples/e2e/run.sh web --headed -g "website"   # the rest goes to Playwright
#   KEEP=1 examples/e2e/run.sh none        # only start it, to look around
#
# It needs Go, Node 24, Bun, Java 25, Google Chrome, jq, psql and a Postgres
# (E2E_DB_ADMIN_DSN, by default postgres:postgres on localhost:5432), and
# Flutter for that part. IAM runs in development mode, so every sign-in code
# is 000000 and nothing is sent.
#
# Nothing of yours is touched: a database of its own, ports of its own, the
# settings in a temporary folder, and the web apps built from a copy.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
examples="$(dirname "$here")"
root="$(dirname "$examples")"

part="${1:-all}"
[[ $# -eq 0 ]] || shift

die() { echo "e2e: $*" >&2; exit 1; }
need() { command -v "$1" >/dev/null || die "$1 is missing: $2"; }

[[ $part =~ ^(all|none|(api|web|flutter)(,(api|web|flutter))*)$ ]] || die "no part $part: all, none, or of api, web and flutter"
# wants <part>: whether this run tests it.
wants() { [[ $part == all || ",$part," == *",$1,"* ]]; }
# The website and the single-page app, which only their own tests open.
apps() { wants web || [[ $part == none ]]; }
need go https://go.dev/dl
need node https://nodejs.org
need bun https://bun.sh
need java https://adoptium.net
need jq https://jqlang.org/download
need psql https://www.postgresql.org/download
! wants flutter || need flutter https://docs.flutter.dev/get-started

admin_dsn="${E2E_DB_ADMIN_DSN:-postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable}"
database=iam_examples_e2e
dsn="$(sed -E "s#^([a-z]+://[^/]+/)[^?]*#\\1$database#" <<<"$admin_dsn")"

# Ports of their own, beside `make dev`'s and the examples' usual ones.
auth_api=8180 my_api=8181 admin_api=8182 metrics=9564
auth_app=5273 admin_app=5275
go_api=8170 spring_api=8171 sveltekit=5290 react=5291

export E2E_ISSUER="http://localhost:$auth_app"
export E2E_ADMIN_URL="http://localhost:$admin_app"
export E2E_GO_API_URL="http://localhost:$go_api"
export E2E_SPRING_API_URL="http://localhost:$spring_api"
export E2E_SVELTEKIT_URL="http://localhost:$sveltekit"
export E2E_REACT_URL="http://localhost:$react"
export E2E_ADMIN_EMAIL=admin@example.com
E2E_ADMIN_PASSWORD="$(openssl rand -hex 16)"
export E2E_ADMIN_PASSWORD

for port in $auth_api $my_api $admin_api $metrics $auth_app $admin_app $go_api $spring_api $sveltekit $react; do
	code=0 && curl -s -o /dev/null --max-time 1 "http://127.0.0.1:$port" || code=$?
	[[ $code == 7 ]] || die "port $port is in use (another run?)"
done

work="$(mktemp -d)"
logs="${E2E_LOGS:-$work/logs}"
export E2E_SETTINGS="$work/settings"
mkdir -p "$logs" "$E2E_SETTINGS"

pids=()
cleanup() {
	status=$?
	trap - EXIT INT TERM
	for pid in ${pids[@]+"${pids[@]}"}; do kill "$pid" 2>/dev/null || true; done
	wait 2>/dev/null || true
	psql "$admin_dsn" -qc "DROP DATABASE IF EXISTS $database WITH (FORCE)" >/dev/null 2>&1 || true
	if [[ $status != 0 ]]; then
		for log in "$logs"/*.log; do
			[[ -s $log ]] || continue
			echo "==> the end of $(basename "$log")"
			tail -n 25 "$log"
		done
	fi
	rm -rf "$work"
	exit "$status"
}
trap cleanup EXIT
trap 'exit 130' INT TERM

# start <name> <address that answers> <command…>: runs it, logging to <name>.log.
waiting=()
start() {
	local name="$1" address="$2"
	shift 2
	# "with" is a function, which ends in an exec of its own.
	(cd "$work" && if [[ $1 == with ]]; then "$@"; else exec "$@"; fi) >"$logs/$name.log" 2>&1 &
	pids+=($!)
	waiting+=("$name $address $!")
}

# ready: waits for everything started since the last time.
ready() {
	local entry name address pid
	for entry in "${waiting[@]}"; do
		read -r name address pid <<<"$entry"
		for _ in $(seq 240); do
			curl -sf -o /dev/null --max-time 2 "$address" && { echo "  ✓ $name"; continue 2; }
			kill -0 "$pid" 2>/dev/null || die "$name stopped"
			sleep 0.25
		done
		die "$name did not answer at $address"
	done
	waiting=()
}

# job <name> <command…>: runs it in the background; jobs waits for them all.
building=()
job() {
	local name="$1"
	shift
	("$@") >"$logs/build-$name.log" 2>&1 &
	building+=("$name $!")
}
jobs_done() {
	local entry name pid
	for entry in "${building[@]}"; do
		read -r name pid <<<"$entry"
		wait "$pid" || die "$name did not build"
		echo "  ✓ $name"
		rm -f "$logs/build-$name.log"
	done
	building=()
}

echo "==> building IAM and the APIs"
# The web apps are built from a copy: a stack running from this checkout
# serves its own builds, and they must stay as they are.
(cd "$root" && git ls-files -z -co --exclude-standard i18n web/auth web/admin examples/sveltekit examples/react-tanstack |
	while IFS= read -r -d '' file; do [[ ! -e $file ]] || printf '%s\0' "$file"; done |
	tar --null -T - -cf -) | tar -xf - -C "$work"

modules() { # modules <app> <install command…>: this checkout's, installed if missing
	local app="$1"
	shift
	[[ -d "$root/$app/node_modules" ]] || (cd "$root/$app" && "$@")
	ln -s "$root/$app/node_modules" "$work/$app/node_modules"
}
iam_app() { # iam_app <name> <origin>
	modules "web/$1" bun install --frozen-lockfile
	cd "$work/web/$1" && ORIGIN="$2" ./node_modules/.bin/vite build
}
iam_server() { cd "$root" && go build -o "$work/iam" ./cmd/iam; }
go_example() { cd "$examples/go-api" && go build -o "$work/go-api" .; }
spring_example() {
	cd "$examples/spring-boot-api" && ./mvnw -B -q package -DskipTests
	cp target/iam-example-api-*.jar "$work/spring-boot-api.jar"
}
browser_tests() { cd "$here" && { [[ -d node_modules ]] || npm ci; }; }

job iam iam_server
job sign-in-pages iam_app auth "$E2E_ISSUER"
job admin-panel iam_app admin "$E2E_ADMIN_URL"
job go-api go_example
job spring-boot-api spring_example
job tests browser_tests
jobs_done

echo "==> starting IAM"
psql "$admin_dsn" -qc "DROP DATABASE IF EXISTS $database WITH (FORCE)" 2>/dev/null
psql "$admin_dsn" -qc "CREATE DATABASE $database"
# From $work, so no .env.local of yours is read; without Redis or a mail server.
start iam "http://127.0.0.1:$auth_api/readyz" env MODE=dev GIN_MODE=release \
	IAM_AUTH_ADDR=127.0.0.1:$auth_api IAM_MY_ADDR=127.0.0.1:$my_api IAM_ADMIN_ADDR=127.0.0.1:$admin_api \
	IAM_METRICS_ADDR=127.0.0.1:$metrics IAM_ISSUER="$E2E_ISSUER" IAM_MY_URL=http://localhost:5274 \
	IAM_ADMIN_URL="$E2E_ADMIN_URL" IAM_ADMIN_MFA=optional IAM_TRUSTED_PROXIES=127.0.0.1/32,::1/128 \
	IAM_SECRET_KEY="$(openssl rand -base64 32)" IAM_MY_CLIENT_SECRET="$(openssl rand -base64 32)" \
	IAM_DB_DSN="$dsn" IAM_DB_DRIVER=postgres IAM_DB_MIGRATE=true IAM_REDIS_HOST= IAM_RATE_LIMIT=0 "$work/iam"
start sign-in-pages "$E2E_ISSUER/login" env API_URL=http://127.0.0.1:$auth_api HOST=127.0.0.1 PORT=$auth_app \
	node "$work/web/auth/build"
start admin-panel "$E2E_ADMIN_URL/login" env API_URL=http://127.0.0.1:$admin_api HOST=127.0.0.1 PORT=$admin_app \
	node "$work/web/admin/build"
ready

echo "==> registering the examples"
curl -sS --fail-with-body -o /dev/null -X POST "$E2E_ADMIN_URL/api/v1/admin/setup" \
	-H 'Content-Type: application/json' -H "Origin: $E2E_ADMIN_URL" \
	-d "$(jq -nc --arg e "$E2E_ADMIN_EMAIL" --arg p "$E2E_ADMIN_PASSWORD" '{email: $e, password: $p, first_name: "Admin"}')"
IAM_ADMIN_EMAIL="$E2E_ADMIN_EMAIL" IAM_ADMIN_PASSWORD="$E2E_ADMIN_PASSWORD" IAM_ADMIN_URL="$E2E_ADMIN_URL" \
	IAM_ISSUER="$E2E_ISSUER" IAM_MY_API_URL=http://127.0.0.1:$my_api EXAMPLES_SETTINGS_DIR="$E2E_SETTINGS" \
	EXAMPLES_GO_API_URL="$E2E_GO_API_URL" EXAMPLES_SPRING_API_URL="$E2E_SPRING_API_URL" \
	EXAMPLES_SVELTEKIT_URL="$E2E_SVELTEKIT_URL" EXAMPLES_REACT_URL="$E2E_REACT_URL" \
	"$examples/scripts/register-dev.sh" >"$logs/register.log" 2>&1 || die "the examples did not register"

# with <example> <command…>: the command with that example's settings.
with() {
	local name="$1"
	shift
	set -a
	# shellcheck disable=SC1090 # written by register-dev.sh just now
	. "$E2E_SETTINGS/$name.env"
	set +a
	exec "$@"
}

echo "==> starting the examples"
website() {
	modules examples/sveltekit npm ci
	cd "$work/examples/sveltekit" && with sveltekit ./node_modules/.bin/vite build
}
# The website calls the Go API and the single-page app the Spring Boot one,
# so each API is used by a real app.
spa() {
	modules examples/react-tanstack npm ci
	echo "VITE_API_URL=$E2E_SPRING_API_URL" >>"$E2E_SETTINGS/react-tanstack.env"
	cd "$work/examples/react-tanstack" && with react-tanstack ./node_modules/.bin/vite build
}
if apps; then
	job website website
	job single-page-app spa
	jobs_done
fi
start go-api "$E2E_GO_API_URL/api/health" with go-api "$work/go-api"
start spring-boot-api "$E2E_SPRING_API_URL/api/health" with spring-boot-api java -jar "$work/spring-boot-api.jar"
if apps; then
	start website "$E2E_SVELTEKIT_URL" with sveltekit env HOST=127.0.0.1 node "$work/examples/sveltekit/build"
	start single-page-app "$E2E_REACT_URL" bash -c \
		"cd examples/react-tanstack && exec ./node_modules/.bin/vite preview --host 127.0.0.1 --port $react --strictPort"
fi
ready

failed=()
projects=()
for name in api web; do ! wants "$name" || projects+=(--project "$name"); done
if [[ ${#projects[@]} != 0 ]]; then
	(cd "$here" && npx --no-install playwright test "${projects[@]}" "$@") || failed+=(playwright)
fi
if wants flutter; then
	# The app's own screens, against each API.
	for api in "$E2E_GO_API_URL" "$E2E_SPRING_API_URL"; do
		echo "==> the Flutter app, with the API at $api"
		(cd "$examples/flutter" && flutter test e2e --dart-define-from-file="$E2E_SETTINGS/flutter.json" \
			--dart-define=API_URL="$api") || failed+=("flutter with $api")
	done
fi

if [[ -n ${KEEP:-} ]]; then
	echo "==> running until Ctrl-C: website $E2E_SVELTEKIT_URL, SPA $E2E_REACT_URL, IAM $E2E_ISSUER"
	echo "    the panel $E2E_ADMIN_URL ($E2E_ADMIN_EMAIL, $E2E_ADMIN_PASSWORD); every sign-in code is 000000"
	while :; do sleep 60 & wait $!; done
fi
[[ ${#failed[@]} == 0 ]] || die "failed: ${failed[*]}"
