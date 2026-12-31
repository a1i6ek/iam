# IAM

The company's sign-in server: an OAuth 2.0 authorization server and OpenID
Connect provider in Go, with three SvelteKit apps.

| Part        | Port | What                                            |
| ----------- | ---- | ----------------------------------------------- |
| `web/auth`  | 5173 | Sign-in pages, at the issuer                    |
| `web/my`    | 5174 | Each person's account                           |
| `web/admin` | 5175 | The admin panel                                 |
| API (Go)    | 8080 | OAuth/OIDC endpoints and the sign-in pages' API |
|             | 8081 | The My API (the account app)                    |
|             | 8082 | The admin API (the admin panel)                 |

All three are drawn with one design system, [`web/ui`](web/ui/README.md).
With `make dev` running, http://localhost:5175/design shows every component.

## How it works

```
browser ─▶ web/auth  ─▶ API :8080   /oauth2, /.well-known, /api/v1/auth
        ─▶ web/my    ─▶ API :8081   /api/v1/my     (token from the session)
        ─▶ web/admin ─▶ API :8082   /api/v1/admin  (admin session or token)
                          │
                          ├─ Postgres  everything
                          └─ Redis     optional cache
```

- The browser only talks to the apps. Each app passes its API paths on to
  its own API listener, which is never published.
- **Signing in:** an application sends people to the issuer
  (`/oauth2/authorize`, authorization code with PKCE). The sign-in pages
  ask for a phone number or an email address and send a one-time code
  (WhatsApp or Telegram, or email). Passwords, passkeys, social providers
  and SSO (OIDC, SAML) are switched on per login flow in the panel.
- **Partners' SSO:** a connection signs people in only at email domains its
  company has proved in DNS. The panel says which applications it reaches,
  how long a sign-in lasts and which roles it may never give, and signs its
  people out when it is turned off or made the only way in.
- **Tokens:** the token endpoint issues signed JWT access tokens, ID tokens
  and rotating refresh tokens. Servers use `client_credentials`.
- **Admin panel:** applications, APIs and scopes, users and roles, login
  flows, providers, mail and phone settings, languages, activity.
- **Trying the API:** the Postman button in the admin panel's header
  downloads every endpoint as a Postman collection. The requests are
  in Postman's sidebar, inside the folders: opening a folder shows only its
  documentation. For the admin
  API, make a machine application with a client secret, put its
  `client_id` and `client_secret` in the collection's variables, and run
  "Get an admin API token" first.

## Running it

```sh
make setup   # once: writes .env.local, creates the database
make dev     # the API and the three apps with hot reload, logs in .logs/
```

`make dev` runs in development mode: sign-in codes are `000000` and nothing
is sent. Open the admin panel at http://localhost:5175 and create the first
administrator.

| Command                 | What                                       |
| ----------------------- | ------------------------------------------ |
| `make check`            | Lint and unit tests                        |
| `make ui`               | Copies the design system into the apps     |
| `make brand`            | Shows or changes the name, logo and icon   |
| `make test-integration` | Tests against a real Postgres              |
| `make ci`               | What CI runs, but the stack and examples   |
| `make test-examples`    | Signs in to every example on a real IAM    |
| `make load-test`        | What a token refresh costs, many signed in |
| `make stack-test`       | Builds the images and runs the whole stack |
| `make docker-up`        | Production, from `.env.prod` (`DEPLOY.md`) |

## Integrating an application

[`examples/`](examples) has a website (SvelteKit), a single-page app (React), a
mobile app (Flutter) and the same protected API twice (Go, Spring Boot), each
signing people in or checking their permissions with IAM. CI runs them together
against a real server.

## Configuration

Settings come from `.env.local` on a developer's machine or `.env.prod` in
Docker; `.env.example` lists every one. The ones that matter:

| Setting                                          | What                                                         |
| ------------------------------------------------ | ------------------------------------------------------------ |
| `MODE`                                           | `prod` (default) or `dev` (fixed codes, loopback only)       |
| `IAM_ISSUER`                                     | The sign-in app's URL, which applications name               |
| `IAM_MY_URL`, `IAM_ADMIN_URL`                    | The account app's and the admin panel's URLs                 |
| `IAM_AUTH_ADDR`, `IAM_MY_ADDR`, `IAM_ADMIN_ADDR` | The three API listeners, loopback by default                 |
| `IAM_SECRET_KEY`                                 | Seals every stored secret (`openssl rand -base64 32`); back it up |
| `IAM_OLD_SECRET_KEYS`                            | Earlier keys, while rotating (`DEPLOY.md`)                   |
| `IAM_MY_CLIENT_SECRET`, `MY_SESSION_KEY`         | The account app's client secret and cookie key               |
| `IAM_DB_DSN`, `IAM_DB_MIGRATE_DSN`               | Postgres; migrations run on start (`IAM_DB_MIGRATE`)         |
| `IAM_REDIS_HOST`                                 | Redis; empty runs without it                                 |
| `IAM_TRUSTED_PROXIES`                            | The apps' addresses, the only callers believed about the IP  |
| `IAM_ADMIN_MFA`                                  | `optional` or `required` for administrators                  |
| `IAM_PASSKEY_RP_ID`                              | The passkeys' domain; never change it once in use            |
| `IAM_SMTP_*`                                     | The mail server, until saved in the panel                    |
| `IAM_TELEGRAM_*`, `IAM_WHATSAPP_*`               | Phone codes, until saved in the panel                        |
| `IAM_ORGANIZATION_*`                             | Name, support contacts and links, until saved in the panel   |

Deploying on a server, nginx, backups and rotating the secret key are in
`DEPLOY.md`.
