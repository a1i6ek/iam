#!/usr/bin/env bash
# Registers everything the examples need on a development IAM, through its
# admin API, and writes each example's .env with what it was given.
#
#   IAM_ADMIN_EMAIL=you@example.com IAM_ADMIN_PASSWORD=… examples/scripts/register-dev.sh
#
# Safe to run again: what exists is reused, and the two client secrets are
# rotated (a secret is shown only once, so a new one is the only way to write
# it down again). For development only: on a real server, register the
# examples in the admin panel (see examples/README.md) and keep the secrets in
# your secret store.
set -euo pipefail

ADMIN_URL="${IAM_ADMIN_URL:-http://localhost:5175}"     # the admin panel
ISSUER="${IAM_ISSUER:-http://localhost:5173}"           # the sign-in pages
MY_API_URL="${IAM_MY_API_URL:-http://127.0.0.1:8081}"   # IAM_MY_ADDR: private, reached from the backends only
EMAIL="${IAM_ADMIN_EMAIL:?set IAM_ADMIN_EMAIL to a super administrator}"
PASSWORD="${IAM_ADMIN_PASSWORD:?set IAM_ADMIN_PASSWORD}"

API_IDENTIFIER="${EXAMPLES_API_IDENTIFIER:-urn:examples:api}"
GO_API_URL="http://localhost:8070"
SPRING_API_URL="http://localhost:8071"
SVELTEKIT_URL="http://localhost:5190"
REACT_URL="http://localhost:5191"
FLUTTER_REDIRECT="com.example.iamexamples:/callback"

here="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
jar="$(mktemp)"
trap 'rm -f "$jar"' EXIT

command -v jq >/dev/null || { echo "jq is required: https://jqlang.org/download/" >&2; exit 1; }

# admin METHOD PATH [JSON]: one admin API call, its answer on stdout; a
# problem stops the script with the server's own sentence.
admin() {
  local method="$1" path="$2" body="${3:-}" answer status
  answer="$(curl -sS -b "$jar" -c "$jar" -X "$method" "$ADMIN_URL/api/v1/admin$path" \
    -H 'Content-Type: application/json' -H "Origin: $ADMIN_URL" \
    ${body:+--data "$body"} -w '\n%{http_code}')"
  status="${answer##*$'\n'}"
  answer="${answer%$'\n'*}"
  if [[ "$status" -ge 400 ]]; then
    echo "$method $path: $status $(jq -r '.detail // .title // .' <<<"$answer" 2>/dev/null || echo "$answer")" >&2
    exit 1
  fi
  printf '%s' "$answer"
}

echo "Signing in to $ADMIN_URL as $EMAIL"
admin POST /auth/login "$(jq -nc --arg u "$EMAIL" --arg p "$PASSWORD" '{username: $u, password: $p}')" >/dev/null

# The examples' API: notes to protect, and the account scopes an exchange
# carries over to IAM's My API, whose scopes have the same names.
api="$(admin GET /apis | jq -c --arg id "$API_IDENTIFIER" '.apis[] | select(.identifier == $id)')"
if [[ -z "$api" ]]; then
  echo "Registering the API $API_IDENTIFIER"
  api="$(admin POST /apis "$(jq -nc --arg id "$API_IDENTIFIER" '{
    name: "Examples API", identifier: $id, signing_algorithm: "RS256", enforce_roles: false,
    description: "The API the examples protect (go-api, spring-boot-api).",
    scopes: [
      {name: "notes.read",  description: "Read your notes"},
      {name: "notes.write", description: "Write notes"},
      {name: "my.read",     description: "See your account through the app"},
      {name: "my.write",    description: "Change your account through the app"}
    ]}')" | jq -c '.api')"
fi
api_id="$(jq -r '.id' <<<"$api")"
api_scopes="$(jq -c '[.scopes[].id]' <<<"$api")"

my_api="$(admin GET /apis | jq -c '.apis[] | select(.system == "my")')"
my_api_id="$(jq -r '.id' <<<"$my_api")"
my_api_scopes="$(jq -c '[.scopes[].id]' <<<"$my_api")"

# application NAME PROFILE JSON-EXTRA: the application of that name, made if
# there is none; its JSON on stdout, with client_secret when one was issued.
application() {
  local name="$1" profile="$2" extra="$3" found
  found="$(admin GET "/applications?search=$(jq -rn --arg n "$name" '$n|@uri')&limit=50" \
    | jq -c --arg n "$name" '[.applications[] | select(.name == $n)][0] // empty')"
  if [[ -n "$found" ]]; then
    if [[ "$profile" == "web" || "$profile" == "machine" ]]; then
      admin POST "/applications/$(jq -r '.id' <<<"$found")/secret" '{"overlap_seconds":0}'
    else
      jq -c '{application: .}' <<<"$found"
    fi
    return
  fi
  echo "Registering the application $name" >&2
  admin POST /applications "$(jq -nc --arg n "$name" --arg p "$profile" --argjson e "$extra" '{name: $n, profile: $p} + $e')"
}

sveltekit="$(application "Examples SvelteKit" web "$(jq -nc --arg u "$SVELTEKIT_URL" '{
  redirect_uris: [$u + "/auth/callback"], post_logout_redirect_uris: [$u + "/"], website_url: $u}')")"
react="$(application "Examples React" spa "$(jq -nc --arg u "$REACT_URL" '{
  redirect_uris: [$u + "/callback"], post_logout_redirect_uris: [$u + "/"], website_url: $u}')")"
flutter="$(application "Examples Flutter" native "$(jq -nc --arg r "$FLUTTER_REDIRECT" '{
  redirect_uris: [$r], post_logout_redirect_uris: [$r]}')")"
backend="$(application "Examples backend" machine '{}')"

id_of() { jq -r '.application.id' <<<"$1"; }
client_of() { jq -r '.application.client_id' <<<"$1"; }
secret_of() { jq -r '.client_secret // empty' <<<"$1"; }

# Each app that signs people in may ask for the examples' API, every scope.
for app in "$sveltekit" "$react" "$flutter"; do
  admin PUT "/applications/$(id_of "$app")/apis/$api_id" "$(jq -nc --argjson s "$api_scopes" '{scopes: $s}')" >/dev/null
done

# The backend calls the My API, and may exchange the apps' tokens for it:
# a token carrying my.read or my.write for the examples' API becomes one for
# the My API with the same scopes, acting for the same person.
admin PUT "/applications/$(id_of "$backend")/apis/$my_api_id" "$(jq -nc --argjson s "$my_api_scopes" '{scopes: $s}')" >/dev/null
rules="$(jq -nc --arg b "$(id_of "$backend")" --arg s "$(id_of "$sveltekit")" --arg r "$(id_of "$react")" --arg f "$(id_of "$flutter")" '{
  rules: [$s, $r, $f] | map({application_id: $b, subject_application_id: ., scopes: ["my.read", "my.write"]})}')"
admin PUT "/apis/$my_api_id/exchange-rules" "$rules" >/dev/null

backend_env() {
  cat <<EOF
# Written by examples/scripts/register-dev.sh: development values, never commit.
PORT=$1
IAM_ISSUER=$ISSUER
API_AUDIENCE=$API_IDENTIFIER
IAM_MY_API_URL=$MY_API_URL
IAM_CLIENT_ID=$(client_of "$backend")
IAM_CLIENT_SECRET=$(secret_of "$backend")
CORS_ORIGINS=$REACT_URL,$SVELTEKIT_URL
EOF
}

backend_env "${GO_API_URL##*:}" >"$here/go-api/.env"
backend_env "${SPRING_API_URL##*:}" >"$here/spring-boot-api/.env"

cat >"$here/sveltekit/.env" <<EOF
# Written by examples/scripts/register-dev.sh: development values, never commit.
ORIGIN=$SVELTEKIT_URL
PORT=${SVELTEKIT_URL##*:}
IAM_ISSUER=$ISSUER
IAM_CLIENT_ID=$(client_of "$sveltekit")
IAM_CLIENT_SECRET=$(secret_of "$sveltekit")
API_URL=$GO_API_URL
API_AUDIENCE=$API_IDENTIFIER
SESSION_SECRET=$(openssl rand -base64 32)
EOF

cat >"$here/react-tanstack/.env" <<EOF
# Written by examples/scripts/register-dev.sh: development values, never commit.
VITE_IAM_ISSUER=$ISSUER
VITE_IAM_CLIENT_ID=$(client_of "$react")
VITE_API_URL=$GO_API_URL
VITE_API_AUDIENCE=$API_IDENTIFIER
EOF

cat >"$here/flutter/config/dev.json" <<EOF
{
  "IAM_ISSUER": "$ISSUER",
  "IAM_CLIENT_ID": "$(client_of "$flutter")",
  "IAM_REDIRECT_URI": "$FLUTTER_REDIRECT",
  "API_URL": "$GO_API_URL",
  "API_AUDIENCE": "$API_IDENTIFIER"
}
EOF

echo
echo "Done. Each example's .env (and flutter/config/dev.json) now holds its values."
echo "  API identifier        $API_IDENTIFIER"
echo "  SvelteKit client      $(client_of "$sveltekit")"
echo "  React client          $(client_of "$react")"
echo "  Flutter client        $(client_of "$flutter")"
echo "  Backend client        $(client_of "$backend")"
