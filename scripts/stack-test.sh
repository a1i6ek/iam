#!/usr/bin/env bash
#
# Builds the production images and runs them as docker-compose.yml does, then
# checks that each site reaches its own API and no other. It never reads
# .env.prod: the stack runs under a project of its own, with a throwaway
# configuration and its own database, and is taken down afterwards.
#
#   make stack-test                 # Postgres and Redis on this machine
#   KEEP=1 make stack-test          # leave it running to look around
#
# STACK_DB_DSN is the database the containers use (created and dropped here
# when STACK_DB_ADMIN_DSN is set); STACK_REDIS_HOST their Redis, empty for none.
# STACK_SUBNET_PREFIX (172.30.1) and STACK_METRICS_PORT (9464) move it off
# what a stack or a server already running here holds.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

project=iam-stack-test
dsn="${STACK_DB_DSN:-postgres://postgres:postgres@host.docker.internal:5432/iam_stack_test?sslmode=disable}"
admin_dsn="${STACK_DB_ADMIN_DSN-postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable}"
database="$(basename "${dsn%%\?*}")"
redis_host="${STACK_REDIS_HOST-host.docker.internal}"

die() { echo "stack-test: $*" >&2; exit 1; }

# A subnet of its own, so a production stack on this machine (172.30.0.0/24)
# does not stop it; its ports are still the real ones.
net="${STACK_SUBNET_PREFIX:-172.30.1}"
metrics_port="${STACK_METRICS_PORT:-9464}"
for port in 3000 3001 3002 "$metrics_port"; do
	code=0 && curl -s -o /dev/null --max-time 1 "http://127.0.0.1:$port" || code=$?
	[[ $code == 7 ]] || die "port $port is in use (is the stack already up? docker compose down)"
done

work="$(mktemp -d)"
env_file="$work/stack.env"
override="$work/override.yml"

cleanup() {
	status=$?
	if [[ $status != 0 ]]; then
		docker compose -p "$project" -f docker-compose.stack.yml -f "$override" --env-file "$env_file" logs --tail 80 || true
	fi
	if [[ -z ${KEEP:-} ]]; then
		docker compose -p "$project" -f docker-compose.stack.yml -f "$override" --env-file "$env_file" down --remove-orphans >/dev/null 2>&1 || true
		[[ -n $admin_dsn ]] && psql "$admin_dsn" -qc "DROP DATABASE IF EXISTS \"$database\" WITH (FORCE)" >/dev/null 2>&1 || true
		if [[ -n $redis_host ]] && command -v redis-cli >/dev/null; then
			keys="$(redis-cli --scan --pattern 'iam-stack-test:*' 2>/dev/null || true)"
			# shellcheck disable=SC2086 # one key per word
			[[ -z $keys ]] || redis-cli del $keys >/dev/null 2>&1 || true
		fi
	fi
	rm -rf "$work"
	exit "$status"
}
trap cleanup EXIT

secret() { openssl rand -base64 32; }
cat >"$env_file" <<EOF
MODE=prod
IAM_ISSUER=http://localhost:3000
IAM_MY_URL=http://localhost:3002
IAM_ADMIN_URL=http://localhost:3001
IAM_SECRET_KEY=$(secret)
IAM_MY_CLIENT_SECRET=$(secret)
MY_SESSION_KEY=$(secret)
IAM_DB_DSN=$dsn
IAM_REDIS_HOST=$redis_host
IAM_REDIS_PREFIX=iam-stack-test:
IAM_ADMIN_MFA=optional
IAM_ADDRESS_HEADER=x-real-ip
EOF

# The stack's own file, with this configuration in place of .env.prod, the
# container names left to the project and the network on its own subnet, so
# nothing clashes with a real one.
cat >"$override" <<EOF
networks:
  iam: { ipam: !override { config: [{ subnet: $net.0/24 }] } }
services:
  iam-server:
    container_name: !reset null
    env_file: !override [$env_file]
    environment: { IAM_TRUSTED_PROXIES: "$net.10/32,$net.11/32,$net.12/32" }
    networks: !override { iam: { ipv4_address: $net.2 } }
    ports: !override ["127.0.0.1:$metrics_port:9464"]
  iam-auth: { container_name: !reset null, networks: !override { iam: { ipv4_address: $net.10 } } }
  iam-admin: { container_name: !reset null, networks: !override { iam: { ipv4_address: $net.11 } } }
  iam-my: { container_name: !reset null, networks: !override { iam: { ipv4_address: $net.12 } } }
EOF

if [[ -n $admin_dsn ]]; then
	psql "$admin_dsn" -qc "DROP DATABASE IF EXISTS \"$database\" WITH (FORCE)" >/dev/null
	psql "$admin_dsn" -qc "CREATE DATABASE \"$database\"" >/dev/null
fi

echo "==> building and starting the stack"
docker compose -p "$project" -f docker-compose.stack.yml -f "$override" --env-file "$env_file" up -d --build --wait --wait-timeout 180

failures=0
# expect <status> <url> [location prefix]
expect() {
	local got location
	read -r got location < <(curl -s -o /dev/null -w '%{http_code} %{redirect_url}\n' -H 'X-Real-IP: 192.0.2.1' "$2")
	if [[ $got != "$1" || (-n ${3:-} && $location != "$3"*) ]]; then
		echo "FAIL $2: $got ${location:-}, want $1 ${3:-}"
		failures=$((failures + 1))
	else
		echo "ok   $2: $got"
	fi
}

echo "==> each site reaches its own API, and no other"
# auth: the sign-in pages, the provider and the auth API.
expect 200 http://localhost:3000/login
expect 200 http://localhost:3000/.well-known/openid-configuration
expect 200 http://localhost:3000/.well-known/jwks.json
expect 200 http://localhost:3000/api/v1/auth/organization
expect 401 http://localhost:3000/api/v1/auth/me
expect 303 http://localhost:3000/ http://localhost:3002
expect 404 http://localhost:3000/api/v1/admin/setup
expect 404 http://localhost:3000/api/v1/my/me
expect 404 'http://localhost:3000/api/v1/auth/..%2fadmin/setup'
# my: signs in at the issuer, and calls only the My API.
expect 303 http://localhost:3002/ http://localhost:3002/auth/login
expect 303 http://localhost:3002/auth/login http://localhost:3000/oauth2/authorize
expect 401 http://localhost:3002/api/v1/my/me
expect 200 http://localhost:3002/api/v1/auth/organization
expect 404 http://localhost:3002/api/v1/admin/setup
expect 404 http://localhost:3002/.well-known/openid-configuration
# admin: the panel and the admin API only.
expect 307 http://localhost:3001/login http://localhost:3001/new-super-admin
expect 200 http://localhost:3001/api/v1/admin/setup
expect 404 http://localhost:3001/.well-known/openid-configuration
expect 404 http://localhost:3001/api/v1/my/me
# Metrics, on loopback only.
expect 200 "http://127.0.0.1:$metrics_port/metrics"

echo "==> an administrator's session, through the panel"
jar="$work/cookies"
admin=(-s -o "$work/body" -w '%{http_code}' -b "$jar" -c "$jar" -H 'X-Real-IP: 192.0.2.1'
	-H 'Content-Type: application/json' -H 'Origin: http://localhost:3001')
password="$(openssl rand -hex 16)"
# step <name> <status> <curl arguments…>
step() {
	local name="$1" want="$2" got
	shift 2
	got="$(curl "${admin[@]}" "$@")"
	if [[ $got == "$want" ]]; then
		echo "ok   $name: $got"
	else
		echo "FAIL $name: $got, want $want: $(head -c 300 "$work/body")"
		failures=$((failures + 1))
	fi
}
step "the first administrator" 201 -X POST http://localhost:3001/api/v1/admin/setup \
	-d "{\"email\":\"stack@example.com\",\"password\":\"$password\",\"first_name\":\"Stack\"}"
step "a second setup, refused" 409 -X POST http://localhost:3001/api/v1/admin/setup \
	-d "{\"email\":\"other@example.com\",\"password\":\"$password\",\"first_name\":\"Other\"}"
step "a wrong password" 401 -X POST http://localhost:3001/api/v1/admin/auth/login \
	-d '{"username":"stack@example.com","password":"not the password"}'
step "another site's origin, refused" 403 -X POST http://localhost:3001/api/v1/admin/auth/login \
	-H 'Origin: http://localhost:3000' -d "{\"username\":\"stack@example.com\",\"password\":\"$password\"}"
step "signing in" 200 -X POST http://localhost:3001/api/v1/admin/auth/login \
	-d "{\"username\":\"stack@example.com\",\"password\":\"$password\"}"
step "the session in use" 200 http://localhost:3001/api/v1/admin/me
step "the session, not on another site" 404 http://localhost:3000/api/v1/admin/me
step "signing out" 200 -X POST http://localhost:3001/api/v1/admin/auth/logout
step "the session, ended" 401 http://localhost:3001/api/v1/admin/me

[[ $failures == 0 ]] || die "$failures checks failed"
echo "==> the stack is up and every site answers as it should"
