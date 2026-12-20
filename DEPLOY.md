# Deploying IAM on a server

One Linux machine. Docker runs the API and the three apps
(`docker-compose.yml`); Postgres, Redis, nginx and Prometheus are the
server's own, installed and run however you like.

```
internet ─▶ nginx (TLS) ─▶ 127.0.0.1:3000  iam-auth  ─▶ iam-server:8080 (auth) ─┐
                       ├─▶ 127.0.0.1:3002  iam-my    ─▶ iam-server:8081 (my)   ├─┐
                       └─▶ 127.0.0.1:3001  iam-admin ─▶ iam-server:8082 (admin)┘ │
                                                                                  │
          Postgres, Redis on the host (host.docker.internal) ◀────────────────────┘
          Prometheus scrapes 127.0.0.1:9464
```

- **A network of their own.** The four containers share the `iam` network
  (172.30.0.0/24, or the /24 `IAM_DOCKER_NETWORK` names). The apps and
  the metrics are published on the host's loopback alone, so `docker ps`
  lists them; nginx reaches the apps there.
- **The API is published nowhere.** Each API has its own port (ADR 0030):
  8080 the provider and the sign-in pages' API, 8081 the My API, 8082 the
  admin API. None may be reachable from outside: only each one's app reaches it,
  over the network. The compose file fixes it whatever `.env.prod` says.
- **The API believes only the apps** about who is calling
  (`IAM_TRUSTED_PROXIES`, fixed to their two addresses), and the apps believe
  only nginx's `X-Real-IP`.
- **Postgres and Redis are the host's,** reached at `host.docker.internal`,
  so `.env.prod` names that host, not `localhost`.
- **Containers** run as unprivileged users with no capabilities, read-only
  filesystems, `no-new-privileges`, memory and process limits, and capped
  logs.

## What you need

- Docker Engine with the Compose plugin, and git.
- PostgreSQL 14+ and, optionally, Redis 6.2+, both reachable from the
  containers (below).
- nginx, with certificates for three names: the sign-in pages (the issuer,
  such as `auth.example.com`), the account (`my.example.com`) and the panel
  (`admin.example.com`).
- A firewall that lets in 22, 80 and 443 only:
  `sudo ufw allow OpenSSH && sudo ufw allow 80,443/tcp && sudo ufw enable`
  (behind Cloudflare, 80 and 443 from its ranges alone: below).

## The database

A database, an owner that migrates it, and a role the server runs as, which
reads and writes rows and nothing more. The server makes that role itself on
its first start, from `IAM_DB_DSN`, when it migrates as the owner:

```sql
-- openssl rand -hex 32 for each password. CREATEROLE lets the server make
-- iam_app; without it, make iam_app here (LOGIN PASSWORD '…') instead.
CREATE ROLE iam LOGIN CREATEROLE PASSWORD '…';
CREATE DATABASE iam OWNER iam;
```

```sh
IAM_DB_MIGRATE_DSN=postgres://iam:…@host.docker.internal:5432/iam?sslmode=disable
IAM_DB_DSN=postgres://iam_app:…@host.docker.internal:5432/iam?sslmode=disable
IAM_REDIS_HOST=host.docker.internal
```

Use hex passwords: a `/` or `+` makes the URL unparseable. Give Redis a
password (`requirepass`) and set `IAM_REDIS_PASSWORD`; leave
`IAM_REDIS_HOST` empty to run without it.

The containers come from 172.30.0.0/24, so Postgres and Redis have to listen
beyond loopback, and the firewall lets in that network alone:

```sh
# postgresql.conf: listen_addresses = '*'
# pg_hba.conf:     host  iam  all  172.30.0.0/24  scram-sha-256
# redis.conf:      bind 0.0.0.0, with requirepass set
sudo ufw allow from 172.30.0.0/24 to any port 5432,6379 proto tcp
```

ufw's default denies everyone else, so neither is on the internet.

**When another network holds that range**, compose stops with "Pool
overlaps with other one on this address space": Docker often hands a whole
/16, such as 172.30.0.0/16, to another project's network. `make docker-up`
checks first and names the network. Pick a free /24, set its first three
numbers in `.env.prod` (10.x is outside the pools Docker hands out), and use
that range in `pg_hba.conf` and ufw above:

```sh
docker network ls -q | xargs docker network inspect --format '{{.Name}} {{range .IPAM.Config}}{{.Subnet}} {{end}}'
IAM_DOCKER_NETWORK=10.250.0   # in .env.prod: the stack is then 10.250.0.0/24
```

## First deployment

The repository is private, so the server needs to be able to read it: give it
a deploy key of its own, without write access.

```sh
git clone git@github.com:a1i6ek/iam.git && cd iam
cp .env.example .env.prod && chmod 600 .env.prod
$EDITOR .env.prod
docker compose up -d --build --wait   # or: make docker-up
```

`.env.prod` is the server's one file of settings (no `.env.local` there:
the scripts would read it instead). `docker-compose.yml` includes the
stack (`docker-compose.stack.yml`) with it, so a plain `docker compose up`
builds the apps with the addresses in it and hands the rest to the API, `MODE` included: `prod`
on a server (the default when unset). The server refuses `MODE=dev` unless
every address is on the machine itself.
`.env.example` lists each one with its default. On a server set at least:

| Setting                                   | To                                                                                             |
| ----------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `IAM_ISSUER`                              | `https://auth.example.com` — the one address integrations name                                 |
| `IAM_MY_URL`                              | `https://my.example.com`                                                                       |
| `IAM_ADMIN_URL`                           | `https://admin.example.com`                                                                    |
| `IAM_MY_CLIENT_SECRET`, `MY_SESSION_KEY`  | `openssl rand -base64 32` each: the account app's client secret, and its session cookie's key  |
| `IAM_SECRET_KEY`                          | `openssl rand -base64 32` — back it up, keep it forever                                        |
| `IAM_DB_DSN`, `IAM_DB_MIGRATE_DSN`        | as above                                                                                       |
| `IAM_REDIS_HOST`, `IAM_REDIS_PASSWORD`    | your Redis, or an empty host for none                                                          |
| `IAM_ADMIN_MFA`                           | `required`                                                                                     |
| `IAM_ORGANIZATION_*`, `IAM_SMTP_*`, phone | your company, mail server and phone channels; the admin panel takes over each once saved there |

`IAM_SECRET_KEY` unlocks the signing keys and every sealed secret: without
it every token and session is lost. The addresses are built into the apps,
so after changing `IAM_ISSUER`, `IAM_MY_URL` or `IAM_ADMIN_URL` rebuild
(`docker compose up -d --build`).

Then open `https://admin.example.com/new-super-admin` and make the first
administrator straight away: until someone has, whoever opens that page
first can.

The server refuses to start on plain http addresses other than localhost.
`IAM_ALLOW_INSECURE_HTTP` lets plain http through for a test setup, with a
warning at every start; never set it on a real server. It never lets a weak
`IAM_SECRET_KEY` through.

## nginx

One server block per site. The apps require `X-Real-IP`: it is how they,
the activity log and the rate limit know the caller. Never set
`IAM_ADDRESS_HEADER` on a server: empty, it makes every caller nginx.

```nginx
server {
    listen 443 ssl;
    http2 on;
    server_name auth.example.com;          # my.example.com: 3002, admin.example.com: 3001
    ssl_certificate     /etc/letsencrypt/live/auth.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/auth.example.com/privkey.pem;
    client_max_body_size 1m;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

WhatsApp's webhook is `https://auth.example.com/webhooks/whatsapp`; its verify
token and app secret are on the admin panel's Phone page.

An app opened at `127.0.0.1:3000` directly, past nginx, answers 500: no
`X-Real-IP`. Test through the domain, or send one:
`curl -H 'X-Real-IP: 192.0.2.1' http://127.0.0.1:3000/login`.

## Behind Cloudflare

Cloudflare's proxy in front of nginx needs four things, or every caller
looks like a Cloudflare server (one shared rate limit, a wrong activity
log) or sign-in breaks.

**The caller's address.** nginx takes it from `CF-Connecting-IP`, believed
only from Cloudflare's ranges; `X-Real-IP $remote_addr` then carries it on
unchanged. Rerun now and then: the ranges change, rarely.

```sh
{ for ip in $(curl -fsS https://www.cloudflare.com/ips-v4) $(curl -fsS https://www.cloudflare.com/ips-v6); do
    echo "set_real_ip_from $ip;"
  done
  echo "real_ip_header CF-Connecting-IP;"
} | sudo tee /etc/nginx/conf.d/cloudflare-real-ip.conf
sudo nginx -t && sudo systemctl reload nginx
```

**Only Cloudflare reaches nginx.** Otherwise the server's address skips it.
In place of `ufw allow 80,443/tcp`:

```sh
for ip in $(curl -fsS https://www.cloudflare.com/ips-v4) $(curl -fsS https://www.cloudflare.com/ips-v6); do
  sudo ufw allow proto tcp from "$ip" to any port 80,443
done
```

Or turn on Authenticated Origin Pulls and have nginx require Cloudflare's
client certificate.

**TLS: Full (strict),** with a Cloudflare Origin CA certificate in nginx for
both names. Never Flexible: Cloudflare would reach nginx over plain http
while the apps are built for https.

**Nothing that rewrites pages or challenges programs:**

- Rocket Loader and Email Address Obfuscation off: they inject scripts the
  pages' CSP refuses.
- No bot challenge where a program calls: a WAF skip rule for `/oauth2/*`,
  `/.well-known/*`, `/api/*` and `/webhooks/whatsapp`, or Bot Fight Mode off.
- No Cache Everything rule: pages are `no-store`, which Cloudflare respects.

Every name proxied (orange cloud). Universal SSL covers one level only, so
name the panel `admin-id.example.com`, not `admin.id.example.com`.
Cloudflare Access in front of the panel's name keeps its sign-in page to
your team.

## Updating

```sh
git pull
make db-backup               # first, always
make docker-up               # rebuilds what changed, migrates the database on start
```

### From ID: `ID_` settings

The project is now named IAM (ADR 0035), and every name built from its slug
changes with it. Before `make docker-up`:

- **Rename every setting** in `.env.prod` from `ID_` to `IAM_`
  (`sed -i 's/^ID_/IAM_/' .env.prod`); the values stay, the secret key
  exactly. A setting still named `ID_` is not read.
- **Take the old stack down** first: `docker compose -p id-service down`.
  Its network holds the same 172.30.0.0/24 and its apps the same ports, so
  until then compose stops with "Pool overlaps with other one on this
  address space"; `make docker-up` checks for it and says so. The
  containers and images are now `iam-server`, `iam-auth`, `iam-my` and
  `iam-admin` (were `id-server`, `auth-app`, `my-app`, `admin-app`), the
  compose project `iam-service` and its network `iam`.
- **Everyone signs in again**, once: the cookies are named `iam_…`.
- **The system APIs are `urn:iam:admin-api` and `urn:iam:my-api`**; the
  database is renamed on start (changelog 5), with the tokens and requests
  under way. A machine client asking for `resource=urn:id:…` has to ask
  for the new name; an API an administrator named keeps its own.
- **Metrics are `iam_…`**, not `id_…`: update Prometheus' rules and
  dashboards.
- **Redis keys start `iam:`** unless `IAM_REDIS_PREFIX` says otherwise; the
  old ones expire on their own.
- **An SSO domain still being proved** needs its TXT record at
  `_iam-challenge.<domain>`, with the value `iam-domain-verification=…`.
  Proved domains stay proved.
- **The binary is `bin/iam`** (`cmd/iam`), and the Go module
  `github.com/a1i6ek/iam`.

### From a version with one port and `web/id`

- **Three listeners** (ADR 0030): `ID_ADDR` is replaced by `ID_AUTH_ADDR`
  (8080), `ID_MY_ADDR` (8081) and `ID_ADMIN_ADDR` (8082); the server warns
  while `ID_ADDR` is set. A proxy or firewall rule naming 8080 for the
  admin API now names 8082.
- **The account moved** to its own site (ADR 0031): `ID_ACCOUNT_URL` is gone;
  set `ID_MY_URL`, `ID_MY_CLIENT_SECRET` and `MY_SESSION_KEY`, add an nginx
  block for it (port 3002) and a certificate. The sign-in pages' image is
  `auth-app` (was `id-app`).
- **The Account API is the My API:** `urn:<slug>:my-api`, scopes `my.read`
  and `my.write`, under `/api/v1/my` with a bearer token only. The database
  is renamed on start (changelog 2).
- **One sign-in field** (ADR 0032): an app calling `/api/v1/native/email` or
  `/api/v1/native/phone` moves to `/api/v1/native/login/start`.

### From Auth: `compose.yaml` and `AUTH_` settings

The project is now named ID, and the stack no longer runs Postgres or Redis.
Before pulling, dump the old database, then restore it into the server's own:

```sh
docker compose -f compose.yaml --env-file compose.env exec -T postgres \
  pg_dump -U auth -d auth --format=custom --no-owner >auth.dump
docker compose -f compose.yaml --env-file compose.env down
git pull
pg_restore -d "postgres://id:…@localhost:5432/id" --no-owner --no-acl auth.dump
```

Then write `.env.prod` from `compose.env`. Every setting is renamed from `AUTH_`
to `ID_` (`sed 's/^AUTH_/ID_/'`); `PUBLIC_URL` is `ID_ISSUER` and
`ADMIN_URL` is `ID_ADMIN_URL`. Keep the secret key exactly. Point nginx at
3000, 3001 and 3002, with `X-Real-IP`.

What the rename changes for those already using it:

- **Everyone signs in again**, once: the cookies are named `id_…`.
- **The system APIs are `urn:id:admin-api` and `urn:id:account-api`**; the
  server renames them on start. An application asking for `resource=urn:auth:…`
  has to ask for the new name.
- **Metrics are `id_…`**, not `auth_…`: update Prometheus' rules and
  dashboards.
- **Redis keys start `id:`**; the old ones expire on their own.
- **The console is the admin app** (`web/admin`, image `admin-app`, compose
  service `admin-app`); its saved translations move over when the server migrates.
- **An SSO domain still being proved** needs its TXT record at
  `_id-challenge.<domain>`. Proved domains stay proved.

### From a version before 2026-12-02

- **The API has one port** (ADR 0016), 8080, and the admin API is on it. Never
  publish it. A firewall rule on 8081 protects nothing now, and a proxy sent
  straight to the API must refuse `/api/v1/admin`. Remove `ID_ADMIN_ADDR`,
  which does nothing: the server warns while it is set.
- **Outside containers, `ID_ADDR` is `127.0.0.1:8080` by default.** If it is
  set to `:8080`, change it. If the apps run on another machine, set it to an
  internal address.
- **The API does not describe itself any more** (ADR 0018):
  `/api/v1/account/openapi.json` and `/api/v1/admin/openapi.json` are gone.

### A database from before v0.0.1

The migrations were squashed into one setup for v0.0.1
(`internal/database/migrations/setup`), with tables and columns renamed,
and goose now records versions in `schema_migrations`. A database an earlier version made names changes in its history this
server does not have, so the server refuses it at start and says so; it is
not stepped forward. Back it up and start on a new, empty database: its rows
are not carried over. A development database is rebuilt with `make db-reset`.
What changed in each release before then is in the git history.

### A weak secret key

The server refuses to start with a weak `IAM_SECRET_KEY`, whatever else is set: a
key made only of hex digits needs at least 64 characters, and any other key at
least 43 characters and 16 distinct ones. A key made with `openssl rand -base64
32` (as `.env.example` says) or `openssl rand -hex 32` passes. The key
cannot be changed: under a new one nothing stored opens, so an installation
with a weak key starts again with a fresh database.

## Rotating the secret key

`IAM_SECRET_KEY` seals every stored secret. To replace it, say after a
suspected leak (ADR 0007):

1. `make db-backup`.
2. In `.env.prod`, move the current key into `IAM_OLD_SECRET_KEYS` and set a new
   `IAM_SECRET_KEY` (`openssl rand -base64 32`).
3. `make docker-up`: the server seals new secrets under the new key and still
   opens the old ones.
4. `docker compose exec iam-server /app/iam keys reseal`: it seals every stored secret
   again under the new key, in batches, and says how many in each table. It
   can be stopped and run again.
5. Empty `IAM_OLD_SECRET_KEYS` and `make docker-up` again. The old key opens
   nothing any more.

## Backups

`make db-backup` runs `pg_dump` against the database in `.env.prod` (as
`IAM_DB_MIGRATE_DSN` when set) and writes `backups/iam-<time>.dump`,
keeping the newest 14 (`KEEP=30 make db-backup` for more). Run it from cron,
and copy the dumps off the machine: they hold every user and every sealed
secret.

```
15 3 * * * cd /srv/iam && make db-backup >>/var/log/iam-backup.log 2>&1
```

Restoring is in the comment at the top of `scripts/db-backup.sh`.

## Checking it

Before deploying a change, `make stack-test` builds the images and runs
them on this machine as the server will, with a throwaway configuration and
database (never `.env.prod`), checking that each site reaches its own API and
that an administrator's session works end to end. CI runs it on every pull
request.

```sh
make docker-ps                         # every container healthy, with its address
make docker-logs service=iam-server    # the API's log
curl -sI https://auth.example.com/.well-known/openid-configuration   # 200, with HSTS
```

Prometheus scrapes `127.0.0.1:9464/metrics` (`IAM_METRICS_ADDR`), on this
machine only.
