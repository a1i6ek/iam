# CLAUDE.md

An OAuth 2.0 authorization server and OpenID Connect provider in Go, with
three SvelteKit apps people use. `README.md` is the overview for people: keep
it true.

| App         | `make dev`            | `docker-compose.yml` | API it passes on              | What                             |
| ----------- | --------------------- | -------------------- | ----------------------------- | -------------------------------- |
| `web/auth`  | http://localhost:5173 | 127.0.0.1:5173       | auth, `IAM_AUTH_ADDR` :8080   | Sign-in pages, at the issuer     |
| `web/my`    | http://localhost:5174 | 127.0.0.1:5174       | my, `IAM_MY_ADDR` :8081       | Each person's account |
| `web/admin` | http://localhost:5175 | 127.0.0.1:5175       | admin, `IAM_ADMIN_ADDR` :8082 | The admin panel                  |

One Go binary serves three listeners, one per API: the provider,
`/webhooks`, `/api/v1/auth` and `/api/v1/native` on the auth one; `/api/v1/my`
on the my one; `/api/v1/admin` on the admin one. Never publish them. Each app
is a SvelteKit Node server that renders its pages and passes its `API_PATHS`
(`src/lib/server/api.ts`) on to its `API_URL`, so each app is one origin and
the browser never reaches the API. `web/my` is the issuer's client `my`: it
signs in with a code and PKCE, keeps the tokens in a sealed `__Host-` cookie
(`MY_SESSION_KEY`) and adds the access token to what it passes on. Postgres holds everything; Redis is an optional
cache. In production both, and nginx, are the server's own; the containers
share a network of their own, the apps published on loopback and the API
nowhere (`DEPLOY.md`).

## Commands

| What                | Command                                                                       |
| ------------------- | ----------------------------------------------------------------------------- |
| Run, this machine   | `make dev` (hot reload, `.env.local`, logs in `.logs/`)                       |
| Lint and unit tests | `make check` (`lint` + `test`, each also `-go` / `-web`)                      |
| Format              | `make fmt` (`lint` only reports)                                              |
| Design system       | `make ui` (copies `web/ui` into the apps; `lint-web` fails on a difference)   |
| Brand               | `make brand` (shows it; `name="…" logo=x.svg icon=y.svg` change it, never the slug) |
| Live tests          | `make test-integration` (every `TestLive…`, throwaway databases; `shard=1/4` a share) |
| Everything, locally | `make ci` (`lint-ci`, `check`, `test-integration`, `docker-config`, `vuln`, `audit`) |
| The examples, live  | `make test-examples` (`examples/e2e`: a real IAM, all five examples; `part=api`, `web`, `flutter`) |
| A refresh's cost    | `make load-test ref=origin/main` (100,000 people signed in, that commit beside this one) |
| The images, as run  | `make stack-test` (builds and runs the stack on a throwaway database; CI too) |
| Migrations          | `make migrate-new name=x`, `migrate-up`, `migrate-down`, `db-reset`           |
| Production          | `make docker-up` (`docker-compose.yml`, `.env.prod`): `DEPLOY.md`             |

Project commands: `/check`, `/preview` (the apps on spare ports), `/endpoint`,
`/migration`.

## Layout

```
cmd/iam/              serve, migrate, admin create, keys reseal; calls internal/app
internal/             layered, each importing only what is left of it
                      (layers_test.go; a new folder goes in its layerOf):
  model/                one file per table, every model in model.All()
  store/                every query; beside it, in the same layer: database/
                        (connection, migrations/), cache/ (Redis), mail/,
                        passkey/ (WebAuthn), phone/ (sends sign-in codes:
                        Telegram Gateway, WhatsApp Cloud API)
  signing/              the token-signing keys
  outbound/             the guarded HTTP client for supplied URLs
  authreq/              the authorization request every part shares
  signin/               the sign-in use cases
  oauth/                the token protocol; oidc/ and federation/ on top,
                        neither importing the other; admin/ is the panel's
  metrics/              Prometheus: every counter, served on IAM_METRICS_ADDR
  crypto/               jose, totp, recovery: primitives that know nothing of
                        the server; brand/ and config/ sit beside them
  http/                 server.go (New, the three sites); auth.go, my.go,
                        admin.go (each site's handlers and route table);
                        one package per subject under the site that serves
                        it — auth/ (sign-in, the provider), my/ (profile
                        and settings), admin/ (managing everything) — with
                        handler.go, request.go, response.go, validation.go,
                        a large one's handlers in a file per subject,
                        and New(deps Deps); what more than one site uses
                        (session, signedin, csrf, ratelimit, respond, …)
                        sits in http/ itself, and no site's package imports
                        another site's
  app/                  builds everything and runs it; apptest for tests
tests/integration/    the whole server over HTTP (TestLive…)
i18n/                 the text that ships: id/ (sign-in, en/ru/ky), admin/ (problems, en)
web/ui/               the design system: every shared component and style, once
web/<app>/            an independent SvelteKit app each; `src/lib/ui` is a copy
                      of web/ui (`make ui`), never edited there
examples/             integration examples, apps of their own (Go, Spring
                      Boot, SvelteKit, React, Flutter): outside make check,
                      CI's examples job runs each one's checks, and
                      examples/e2e signs in to all of them on a real IAM.
                      The two APIs answer every route alike, refusals too
```

A handler reads a request, asks a service or the store, and answers. Only
`store` writes queries; only `http` answers requests; rules live in
`validation.go` and the model. No repository interfaces: a service calls the
store it is given.

## Security invariants

An identity server: these are not style. Keep each one, and add a test for
every new case.

- **Secrets at rest.** Codes, refresh tokens, sessions and links are 256
  random bits stored as SHA-256 (`model.NewSecret`). Provider secrets, SMTP
  passwords, TOTP seeds and keys are sealed with `jose.Sealer`, bound to
  table, column and row (`SealFor(model.X.YWhere(), …)`; a new sealed column
  gets its `…Where` in `model/sealed.go` and joins `store.SealedColumns`).
  `IAM_OLD_SECRET_KEYS` open what older keys sealed until `keys reseal`
 . Short codes and throttle keys are keyed hashes (`Sealer.Tag`).
  Nothing keeps a token it hands out; a just-replaced refresh token's
  successor is kept for a retry sealed to the replaced token itself
  (`jose.SealTo`), which only its holder can present.
- **A refresh family is one row** (`model.RefreshToken`), its live token's hash
  replaced in place; no index holds a column a use changes
  (`TestLiveRefreshLoad`). The token names the row and is signed
  (`oauth/refresh_token.go`, `Sealer.Tag`): only a token this server signed
  ends a family, so the family's id, in every access token (`fid`), ends
  nothing. A replay that ends one is in the activity log
  (`user.refresh_token_replayed`).
- **Single use is one conditional UPDATE** (`… WHERE used_at IS NULL`, checked
  by `RowsAffected`): codes (emailed and phone), refresh tokens, PAR handles, device approvals,
  passkey ceremonies, client assertion `jti`s, app attestation challenges;
  an App Attest key's counter only rises (`AdvanceAppAttestKey`). A replayed code
  revokes what it issued; a replayed refresh token revokes its family, unless
  within `model.RefreshReuseGrace` (30 s), when it gets the same successor.
- **Session cookies** are read only through `session.Token`, `UserToken` or
  `SignInState` (a duplicated cookie is none), written `__Host-` over https.
  Sessions are read from Postgres on every request, never cached.
- **Outbound calls to supplied URLs** go through
  `outbound.NewFederationClient` (no private, link-local, reserved or
  metadata addresses, nor a NAT64 or 6to4 one carrying them). A provider's or client's keys are refetched at most once a
  minute per key set. Keys from outside are 2048–4096-bit RSA, measured.
- **Redirects** are exact-matched URIs (`Application.AllowsRedirect`; a
  desktop app's `127.0.0.1`/`[::1]` on any port, never `localhost`) or paths
  checked by `safePath` / `safeNext`. A `request` object or `registration`
  parameter is refused, never ignored. Expo Go's `exp://` is refused for
  every application: a development build has the app's own scheme.
- **Every client uses PKCE (S256)**, confidential ones too.
- **Client profiles** (web, spa, native, desktop, machine)
  decide what an application may use, applied on every save (`Normalize`,
  `Validate`). Machines: `client_credentials` only, tokens of at most 15
  minutes for one `resource`, no refresh token; their own key by default
  (`private_key_jwt`), or a client secret. `admin-cli` signs with its key.
  What a profile starts with is `model.NewApplication`; an update keeps what
  it leaves out, and a method the profile does not allow is refused.
- **Allowed origins**: a request carrying `Origin` is held to the
  client's (`AllowsOrigin`, checked in `authenticate` once the client has
  proved itself). Web and SPA: those listed, else their redirect URIs'
  origins; native and desktop: those listed, else any; a machine: none.
- **Signing** is ES256 by default (`model.DefaultSigningAlgorithm`), for
  APIs' access tokens and applications' ID and logout tokens; the panel offers
  RS256 for a library that takes nothing else. Left as the standards say: a
  client that registers itself naming none gets RS256, and a signed
  introspection answer is RS256.
- **Client assertions** (`private_key_jwt`) are verified fully, then their
  `jti` taken once, last. One authentication method per request.
- **Bearer tokens only**: no DPoP. Only the `Bearer` scheme is a
  token, to the session and CSRF alike: a request carrying one has no
  session or sign-in cookie (`session.sessionCookie`). A token naming a key (`cnf`) is
  refused in `verifyAccessToken`; registering for bound tokens is refused.
- **Development mode** (`MODE=dev` in `.env.local`, `config.Development`) makes
  every emailed and phone sign-in code zeros (`model.DevelopmentOTP`), sends
  none (`phone.Development`, offering only the channels the panel turned on;
  `mailCode` logs it) and drops the resend wait
  (`signin.otpSettings`); the codes stay single use, counted and throttled.
  `config.Load` refuses it unless the issuer, account and admin URLs are all
  loopback, and the server warns at every start. `MODE=prod` is the default;
  `docker-compose.yml` passes on `.env.prod`'s. Nothing else may depend on the
  mode: a new relaxation is a security change, with its test.
- **Test numbers and addresses** (`model/test_sign_in.go`): the panel's
  Phone and Mail settings list at most 20 of each, held to exactly the form a
  sign-in compares (E.164, a lower-case address). Those sign in with the
  fixed code (`DevelopmentOTPCode`) and are sent nothing, in either mode;
  every other number and address gets a random code. The code stays single
  use, counted and throttled.
- **Sign-in is throttled, never locked**, counted before it is checked
  (`ReserveSignIn`) against the network and a keyed hash of the address typed;
  a known browser (`model.KnownBrowser`) has its own budget. Administrators
  likewise, by username. Unknown accounts cost a dummy hash
  (`CompareDummyPassword`); failures and taken addresses answer alike.
- **Emailed-code sign-in** (`signin/logincode.go`, step `email_code`) is a
  way in of its own, not a check after the password; the default flow
  offers it and the phone code first (both on by default; a phone code
  shows once a channel is set up), the password instead. The sign-in page
  has one field for a number or an address (`POST /login/start`,
  `model.ParseIdentifier`: an `@` is an address, anything else a number),
  the server's reading deciding. Applications that sign people in start with the `phone` scope
  before `email`. It follows the phone sign-in's
  rules: a code to any address, throttled per address and network, one per
  address per resend wait (`store.CreateLoginCode`); the account is looked
  up only once the code is proved, a new address makes one
  (`codeRegistration`), and the code proves the address (`ProveEmail`).
  It needs mail sending on: with it off, no code arrives.
- **Phone sign-in** (`signin/phone.go`) is a code by the WhatsApp Cloud
  API or Telegram Gateway (`model.PhoneSettings`, tokens sealed), with no
  password. The server chooses: WhatsApp first, Telegram where WhatsApp is
  not set up or could not send (`model.PhoneDeliveryOrder`), one code
  waiting at a time; the page asks for none, and a caller may still name
  one. A code goes to
  any number from the countries the panel allows (`PhoneSettings.AllowsNumber`,
  checked before anything is sent), throttled per number and network, and one
  per number per resend wait across every sign-in; the account is looked up
  only once the code is proved, and a new number makes one under the flow's
  and the application's registration rules, checked before the code is
  spent. Numbers are E.164 (`model.NormalizePhone`), shown masked. A code
  goes in the page's language: WhatsApp's template in the language set for
  it (`WhatsAppLanguageFor`); Telegram writes its own, in its app's.
  WhatsApp's webhook (`phonehook`, `/webhooks/whatsapp`) takes a post only
  signed with the app secret (sealed), answers Meta's check only with the
  verify token (`phone.WebhookVerifyToken`), and keeps no number.
- **Email is optional:** an account has an address, a number, or both;
  or neither, when a social provider made it without proving either
  (`SignsInOnlyThroughProviders`), and then its connections are its only
  ways in: the last one is never removed (`store.ErrOnlyWayIn`). Name it
  with `Identifier()`, ask `ContactProved()` for a proved way in, and send
  mail only where `Email != ""`. A password goes only with an address.
- **Social sign-in** keeps on a new account only the address and number
  the provider proved (`email_verified`, `phone_number_verified`, or the
  kind's `PhoneProved`); one it did not prove is never stored and never
  links. An existing account is linked only where the provider allows
  it (`link_verified_emails`, `link_verified_phones`) and the account
  proved the same address or number; a match that cannot be linked is
  refused, never made a second account.
- **Usernames** are shown, never signed in with. Every account has one
  (`chk_users_username`): `store.CreateUser` makes it from the address
  (`model.UsernameBase`), with random digits where taken; sent as
  `preferred_username`.
- **Second factors.** A flow requiring one is met only by the account's own
  (`model.MethodSecondFactor`), checked in `sessionMeets` and again in
  `finish`; a step-up rotates the session's token in one UPDATE. `amr` says
  `mfa` only then; a passkey's `amr` is what its flags say. Setting up a
  first factor while signing in needs a proved address. Every new factor
  mails the account.
- **Only the person, in their browser,** answers Consent, Agreements and
  device prompts or changes two-step settings and the address: these refuse
  other applications' tokens, and a pending page answers only the session
  `finish` recorded. The exceptions are native sign-in and the
  account app's tokens, which are the browser's session.
- **The My API** (`/api/v1/my`, `signedin.RequireToken`) takes only a bearer
  token for `brand.MyAPIIdentifier` (`my.read` for a `GET`, else
  `my.write`), never a cookie. A token from the `my` client holds to the
  live session its `sid` names (`oauth.Service.MyCaller`), read on every
  call; another application's is the person through that application only.
  `my` is built in (`model.NewMyApplication`, `IsBuiltIn`): made, given
  `IAM_MY_URL` and `IAM_MY_CLIENT_SECRET`, and allowed every My API scope at
  each start, asked for no consent, never deleted. `web/my` holds its own
  pages to their origin and to JSON before it adds the token, and reads only
  the public settings (`PUBLIC_AUTH_PATHS`) at the auth API.
- **Native sign-in** (`/api/v1/native`, `http/native`, `oauth/native.go`):
  only a native or desktop application whose `native_sign_in` the panel
  turned on, through the same `signin` use cases, throttles and flow as the
  sign-in page, with no cookie. Its requests are stored `native`; only those
  are answered there (`NativePending`), and only that API hands the code back
  in JSON, still bound to the app's PKCE challenge. Its Agreements and
  Consent are answered on the app's screen for the session bound to the
  request, and only one that API made (`BoundNatively`, written with the
  session in one UPDATE): a request finished in a browser is that browser's,
  or whoever started it could take another person's code. A provider SDK's
  id_token is taken only for kinds with published keys and an issuer
  (`SocialSpec.NativeTokens`), held to the provider's client IDs
  (`native_client_ids`) and a nonce derived from the handle.
  **App attestation** (`app_attestation`: off, monitor, required;
  `oauth/attestation.go`, `crypto/attest`) holds the start to App Attest or
  Play Integrity over a challenge taken once, before anything is checked;
  both are verified here, against Apple's root (shipped) and the Play
  Console's keys (the decryption key sealed), never by calling out. Monitor
  counts (`native_attestations_total`) and refuses nothing.
  **A mobile app keeps its own configuration**: the panel
  exports nothing for it, and holds only what the server checks (the
  builds, attestation, the providers' `native_client_ids`). A provider's
  own app redirects (Telegram's App Link) are the app's to keep: the server
  stores none, and `assetlinks.json` and `apple-app-site-association`
  publish only the applications' builds, for passkeys.
- **Renewing sessions**: a flow's session lifetime is
  how long a session lasts unused, always; signing an application
  in, a refresh in its family and the account app's calls renew it, at
  most hourly (`store.RenewUserSession`, an UPDATE held to a live session),
  and authorize writes its cookie again. A step-up is not a use
  (`UserSession.LastUsed`). `DELETE /api/v1/my/sessions` ends every other
  session, browser only.
- **Staying signed in**, never a switch: an application
  with the `refresh_token` grant gets a refresh token at every sign-in, and
  its families have no fixed end (but through SSO, below), each token
  lasting the idle lifetime (six
  months by default, a year at most) from its issue (`oauth.lastsUntil`);
  rotation, reuse detection and every revocation hold. Without the grant,
  people sign in each time. Signing a browser out ends the families begun
  in its session, all but those granted `offline_access`
  (`store.RevokeUserSession`).
- **Introspection** answers a token's own confidential client, or one listed
  for the token's API (`api_introspectors`). **Token exchange** only as a
  `token_exchange_rules` row allows, never widening scopes or lifetime.
- **Registration** of clients needs an admin token with `applications.write`.
  People register within an application's sign-in under its flow, or on the
  account page under the default flow.
- **Passwords** are Argon2id; lengths in `model` mirror the apps'
  `constants.ts`.
- **A listener per API**. `http.New` returns the auth, my and
  admin handlers; each keeps its own cookies, CSRF origin, HSTS and rate
  limits, and a path is served by one only. `IAM_AUTH_ADDR`, `IAM_MY_ADDR` and
  `IAM_ADMIN_ADDR` are loopback by default; one address for two is refused.
- **No other site calls cookie APIs.** CORS opens only the provider
  endpoints, without credentials. CSRF takes state changes only as JSON from
  the app's own origin. `web/auth` turns SvelteKit's origin check off for the
  provider's form posts, so it never has form actions.
- **Logout without `id_token_hint`** asks first (`/logout`). A `logout_hint`
  naming someone else signs nobody out.
- **SAML** holds the cross-site POST and checks it on the browser's GET;
  HTTP-POST binding only, no SHA-1, signed assertions, each ID once.
- **SSO** signs in only addresses at domains the connection has proved in DNS
  (`SSOProvedFor`): one listed and not proved signs in, finds, links and is
  required of nobody, and a connection lists at least one. The database gives
  a domain one connection (`idx_sso_domain_verifications_owner`). A proof
  stays; it is looked up daily (`KeepConnectionsChecked`), and a record gone
  only warns (`missing_since`, `sso_connection.domain_missing`), so a DNS
  mistake locks nobody out. A connection whose use is required refuses every
  other way in, by the account's own address (`SSORequiredFor`: passwords,
  codes, passkeys, social providers, another connection), so a new way in
  asks it too; none signs in an account at a domain another has proved
  (`heldByAnother`). It trusts `email_verified` only as a real `true`.
- **What a connection's sign-in may do** goes with the session, the refresh
  family and the held sign-in (`sso_connection_id`). Its applications
  (`limit_applications`, a flag of its own: an empty list is none, never all)
  are checked from the connection as it is now, in `conclude`, for a device
  and in `issue`; the account app is always reached. Its session lifetime is
  a hard end (`ends_at`) no use, refresh or `offline_access` moves. A held
  sign-in asks the connection again (`heldThrough`), and a session is made
  only while it is on, holding its row (`createSSOSessionIn`). Removing one
  signs its people out; `end_sessions` does so with any change and, where it
  is required, for everyone at its proved domains.
- **Roles from a provider**: a role newly mapped to a group needs the right to
  give that role, and one marked `sso_excluded`, or including one, is given
  and taken by no connection (`RoleGraph.SSOMayGive`), at the save and at
  every sign-in.
- **The first proof of an address** ends everything before it
  (`clearBeforeProofIn`).
- **A blocked user is frozen** (`is_blocked`, written only by
  `store.SetUserBlocked`; `SaveUser` omits it). Every check is
  `CanSignIn()`, never `IsActive` alone. Blocking and unblocking each end
  sessions, tokens, devices, emailed links and codes, and waiting sign-ins
  in one transaction, so nothing begun around a block survives it.
  `account_blocked` is said only after a proof (`authreq.CannotSignIn`);
  a wrong password still answers `invalid_credentials`.
- **Deleting an account waits a week** (`model.AccountDeletionWait`):
  `DELETE /api/v1/my/me` takes the password where the account has one,
  sets `delete_after` (written only by `ScheduleUserDeletion`, which keeps
  the first date, and `KeepUser`; `SaveUser` omits it) and mails the
  address. The account works until then and `DELETE /me/deletion` keeps
  it; the sweep deletes it after (`DeleteDueUsers`, re-checked under a row
  lock), as `DeleteUser`. An administrator marks a user deleted
  (`PUT /users/:id/deletion`, `MarkUserDeleted`: blocked and scheduled in
  one transaction) and restores one (`DELETE …/deletion`), which leaves the
  block to lift; `DELETE /users/:id` still deletes at once.
- **Ending a session, family, grant or user** writes `token_revocations` in
  the same transaction; `verifyAccessToken` checks it, never a cache.
  Back-channel notices are queued in that transaction too.
- **Administrators** get a new session after their second factor; idle ones
  expire. The first administrator is made once, under an advisory lock.
- **Nothing internal reaches a browser:** every error is a defined problem
  or `respond.Failure` (logged, 500). Logs never hold query strings.
- **Uploads** are what their bytes are: PNG or JPEG logos and avatars
  only. A person's picture (`model.UserAvatar`) is kept in Postgres and
  served by the My API (`/api/v1/my/avatar`, private), never stored as an
  address; a social provider's (`SocialClaims.Picture`, https only) is
  fetched once, through the guarded client, onto a new account, and its
  address is never logged.
- **Headers and CSP:** security headers on every response, HSTS over https,
  `no-store` pages; CSP `script-src 'self'` plus a nonce — never
  `unsafe-inline`, `unsafe-eval` or a new outside origin unasked.

## Adding things

- **An endpoint:** a method in its package under its site
  (`internal/http/<auth|my|admin>/`), mounted in that site's route table
  (`auth.go`, `my.go`, `admin.go`), on the admin site behind
  `session.Require` and its permission. What an app reads or sends has a type
  in that app's `src/lib/api/types.ts`, written by hand, and each
  answer struct an `apitypes.Match` in `types_test.go`, which holds the two
  to the same fields. A new or changed JSON request type needs
  `go run ./internal/http/admin/collection/gen`: the admin panel's
  Postman collection (the Postman button in its header,
  `GET /api/v1/admin/api-collection`) shows each route's example body from it
  (`TestTheRequestBodiesAreCurrent`). `/endpoint` walks through it.
- **An error:** `respond.Define(status, "code", respond.Admin|Public|Both)`
  beside the handler (or `respond/shared.go`), its sentence as
  `error.<code>` in `i18n/<app>/server.en.json` (for `iam`, in `.ru` and `.ky`
  too).
  Problem details (RFC 9457); OAuth endpoints keep RFC 6749's `error`.
- **A model:** its own file, embedding `Base`, in `model.All()` (bump
  `TestAllListsEveryModel`). Strings `not null;default:''`; enums carry a
  `check:chk_<table>_<column>` listing the Go constants; foreign keys have
  a deliberate `OnDelete` and an index; anything with `ExpiresAt` is swept.
- **A migration:** a SQL file in `internal/database/migrations`, embedded in
  the binary. `00001_schema.sql` is the whole schema and its first rows, and
  is never edited once it has run anywhere; a change is a new file
  (`make migrate-new`) with a `Down`. An index on a growing table is
  `CONCURRENTLY`, in a file of its own marked `-- +goose NO TRANSACTION`. The
  drift test (`TestLiveTheMigrationsMakeWhatTheModelsDescribe`) holds models
  and migrations together. Goose records versions in `schema_migrations`: a
  database with `goose_db_version`, a version not here, or a version 1 from
  before the last fold (it has no `audit_logs_rest`) is
  refused (`ErrSquashedHistory`);
  `make db-reset` rebuilds one. `/migration` walks through it.
- **The activity log is a part a month** (`audit_logs_2026_12`), kept by the
  hourly sweep (`store.keepAuditMonths`): three months are made ahead, and a
  month is dropped whole once all of it is past `IAM_AUDIT_RETENTION_DAYS`,
  never row by row. The runtime role has no DDL, so both are the owner's
  functions (`add_audit_months`, `drop_audit_months`), granted to it in
  `database/owner.go`. `audit_logs_rest` takes what no month does. A new
  column goes on `audit_logs` and reaches every month; an index too, but never
  `CONCURRENTLY` (`/migration` says how).
- **A metric:** a package-level vector in `internal/metrics`, labelled only
  with bounded values (a route's pattern, an action, a grant type known
  here), never an address, an id or what a caller typed. Served on
  `IAM_METRICS_ADDR`, apart from the API.
- **A permission:** `model/admin_permission.go`, `session.Can`, and
  `AdminPermissionName` in the admin panel's `types.ts`; and a migration
  giving it to the built-in roles that should have it.
- **An activity entry:** `audit.Record`, then its sentence and icon in the
  admin panel's `activity/actions.ts`; who may see its target in `maySeeName`.
- **A cached read:** only in the store, `cached(...)` for what every request
  reads and almost nothing changes; every write `forget`s its group. Text
  resolved from the shipped catalogue is keyed by `i18n.Fingerprint()`,
  so a release never serves the last one's. Never
  users, sessions, codes or tokens. A group has a random version, and an
  entry counts only under the version it was loaded at, so nothing read
  before a write is served after it; misses at once share one load; a server
  starting forgets everything. `cache.Overview` alone ages out (30 s).
  Everything works with no Redis.
- **A row that is edited** is written with the copy the edit read
  (`UpdateUser`, `UpdateAdmin`, `SaveApplication`: `saveChanges`), so only
  what changed is written and a password or secret replaced meanwhile stays;
  what an edit ends (sessions, tokens) ends in the same transaction. Whether
  a row exists is `exists`, never a count; a list is one query, never one a
  row.
- **A setting people sign in under:** a singleton row seeded from
  configuration, owned by the panel after. The organisation
  (`IAM_ORGANIZATION_*`) and the mail server (`IAM_SMTP_*`) follow the
  configuration at every start until the panel first saves them
  (`store.seedSettings`, `Base.Saved`).
- **A language:** the sign-in pages and emails ship in English, Russian and
  Kyrgyz (`i18n/iam/*.{en,ru,ky}.json`, `i18n.Shipped`): a new key
  goes in all three (`TestEveryShippedLanguageTranslatesEverything`). The
  panel and the admin API are English only. Other languages are added in the
  panel; what it saves for a shipped one is stored only where it differs.
  A sign-in page is in the reader's pick, else an application's
  `ui_locales`, else the panel's default; never the browser's languages,
  which would hide the default. The server resolves the same way
  (`pageLanguage`) for what it sends.
- **A panel page:** a folder in `src/routes/(panel)/` with `+page.ts`
  (`requirePermission`, the typed client in `lib/api/admin.ts`), query
  options in `lib/query/`, components in `lib/components/<feature>/`, and an
  entry in the sidebar's `sections.ts`. List filters live in the address.
  A list is a `DataTable` whose columns each name their `cell` snippet (it
  draws the `<td>`, on the server too), built from the shared cells: the name
  first and with no icon (`CellText`), `CellCode`, `CellTags`, `CellCount`,
  `CellEmpty`, a state as a dotted small `Badge`; a time on a page is `common/Time`, in
  the reader's zone (the `time-zone` cookie), so a reload never redraws it.
- **A page's width:** a table or the activity page takes the panel's whole
  width (`--content-max-width`); a page of settings, or of one thing, goes in a
  `PageContainer`, its header and tabs too (`--form-max-width`, in the
  middle), its fields in `FormSection`s. A field alone on its line is then
  about 36rem, as in a dialog, and none passes `--field-max-width`.
- **A panel form:** posts to an action in `src/routes/actions/<subject>/`
  with `use:enhance` and `submit()`, or calls the typed client for one-click
  changes.

## Conventions

- **Text:** sign-in pages never hold a literal (`useTranslator()`, keys in
  `i18n/iam/*.json`); the panel is English in the markup, showing the API's
  sentence for errors. Sentences have no plural forms: write them to read
  right with any number (`Осталось попыток: {count}`). A page's title is its short
  name and the company's (`BRAND.company`), nothing more (`PageTitle`, the
  panel's `pageTitle`: «Войти в аккаунт · Avtotet»); a panel page is titled as
  its heading (`brand.spec.ts`), one thing's page by its name.
- **Names:** the organisation's name and logo, set in the admin panel
  (Settings, Email branding), head its emails alone (`mail.Brand`: a
  `multipart/alternative` message, the logo linked at
  `model.OrganizationLogoPath` by its version, never attached); the pages
  name the company (`BRAND.company`), never a product name. The company's
  logo: `BrandLogo` in `web/ui`, the full wordmark from `app-logo.svg`, heads
  the headers of the sign-in pages (`AppHeader`) and the account pages,
  and `GateShell` (the panel's sign-in and setup: the logo and the theme, over a box as the sign-in pages'); the admin header, fixed at the top, is the menu button and the logo
  at the start, the Postman collection button, the theme and the account at the end, and never changes with the sidebar (the menu button folds it, or
  opens it as a panel on a narrow screen; folded, it shows icons
  only, a rule between its groups and each name in a tooltip). It is drawn inline in
  `currentcolor`, so it follows the theme; never an `<img>` of the asset.
  Before the wordmark stands the app mark: the browser icon
  (`favicon.svg`, Svelte's shape in the brand blue `#2475d6`, the same
  in each app), drawn in `--logo-mark` (a step lighter on a dark page). The sign-in
  pages' cards keep each application's own mark. Identifiers (cookies, the Redis prefix,
  URNs, `IAM_` settings, every one but `MODE`) are built from the slug in the brands
  (`internal/brand`, each app's `brand.ts`), which `brand_test.go` holds to
  the same value.
- **Styles:** one design system of our own, `web/ui` (its `README.md` says how
  to change, add or copy a component), for all three apps: plain CSS and
  Svelte, no UI library and no Tailwind. Edit it there, run `make ui`, and
  look at every component at `/design` on the admin panel (`Gallery.svelte`, in
  development only). It imports only relatively, `svelte` and `$app/forms`;
  its words come in as `labels`, so each app keeps its own language.
  Every button is `Button` (a link with `href`; its icon by `icon` or
  `iconAfter`, never an `<i>` among its words) or `IconButton`, the same one
  named by a tooltip: never a hand-made `<button>` drawn as one. The panel's
  sidebar is `SideNav`, fixed beside the page: an icon keeps its place as the
  menu folds. The panel's search is a `SearchButton` over that menu, which
  opens `SearchDialog` (so do `/` and Ctrl or Command K): every page the
  administrator may see, under its group's name. A control's fill comes from what it stands on (`ground.css`):
  the grey page is `data-ground="page"`, a card or a dialog
  `data-ground="card"`, and a component takes `--fill-*`, never `--vk-field`.
  Every dialog is `Dialog`, its motion there alone.
  Colours, spacing, radii, type and shadows only from tokens (Stylelint). An
  app's own `src/lib/styles` holds only what is its alone (the panel's
  `tokens.css`: its widths, chart and code colours). It follows
  VKUI (vkui.io): `palette.css` holds its vkBase colours as `--vk-*` (light
  and dark; its blue and greys a step deeper where text sits on them, for
  4.5:1), `tokens.css` the names components use and its type (vkBase's tokens exactly: 16/20 text, 24/28
  titles, 15/20 text at compact density), radii (8 a
  field or button, 12 a card) and sizes, with VKUI's density media query:
  fields 44 and buttons 30/36/44 by touch, 36 and 28/32/36 with a mouse
  from 768 wide; fields follow VKUI's FormItem and Input to the pixel,
  with three looks (`FieldBox`'s `look`: the label over the box, none,
  or floating inside it; the sign-in steps use none). A modal is
  `ModalPage`, VKUI's: its backdrop (`--vk-modal-backdrop`, VKUI's
  overlay in light, deeper in dark), focus on the page, a centred page, a bottom sheet
  on a phone, its round close button in its header. The sign-in
  pages follow VK ID's, under a fixed header as the account's
  (`AppHeader`: the logo, a link to `/`, then the language and the
  theme, across the window as the account's), and no footer: the application's
  mark at the top of the step's box where it has one, the box a centred white card on the grey page from 768
  wide and the plain white screen on a phone; tabs for a number or an address
  where both are offered (`SegmentedControl`, still one field the
  server reads); a back arrow on every later step; under the first
  step's button, what pressing it accepts, naming that button
  (`legal.consent`); under the box a
  Help button opening the support contacts (`SupportHelp`). Selects are `Select`,
  VKUI's CustomSelect (a listbox, never a native `<select>`). What opens
  over the page (a list, a menu, a calendar) is placed by `anchored`
  (`lib/anchor.ts`) on the one surface `popover` (`controls.css`), and closes
  when the focus leaves it or its anchor scrolls away. The
  built-in account app is named in the reader's language
  (`nameOf`, `account` on the public application). The account has a fixed header across the whole window (`AppBar`, one component for all three apps: the logo at
  the left, the settings search in the centre, then at the far end the language, the theme and the
  account menu, signing out asked again in a `ModalPage`, the language and the account each a `Menu`, VKUI's ActionSheet as a menu, the
  theme a light/dark toggle); its pages are reached from the menu and the
  search, with no navigation in the page. A theme change spreads from its
  button, as vkui.io's (`switchTheme`, a view transition). The account has the
  footer (`SiteFooter`: the company, the organisation's support and terms), and the admin panel's 2px bar along the top on
  every page change (`NavigationProgress`, a copy of the panel's); the
  sign-in pages have none. A whole code is sent once its last
  digit is in (`code_length`). A step's first field takes `autofocus`
  (`focusOnShow`: the caret goes in as the step shows, and back after the
  form was sent; never the browser's attribute). Every icon is Remix Icon,
  the spinner too.
  Every app ships Inter, variable, with code in Consolas where it is installed (`fonts.css`: Latin and
  Cyrillic with their extensions, which hold Kyrgyz's letters; Inter's
  Latin and Cyrillic preloaded, the system's faces behind it; held by each
  app's `fonts.spec.ts`). Code is
  set with `font-family: var(--font-family-mono)`, never a `font:`
  shorthand after it. Type is set by role: `font: var(--font-heading-xl…xs)`
  (24/32 to 12/16 in the panel; VKUI's titles, 24/28 to 14/18, on the
  sign-in pages) and `--font-body-lg`, `--font-body`,
  `--font-body-sm` (regular), built from the `--font-size-*`,
  `--font-weight-*` and `--line-height-*` tokens; Stylelint refuses a raw
  size or weight. On the sign-in pages and the account, text takes a role,
  never a `--font-size-*` or line height of its own: a size alone stays at
  touch size where the compact density takes the roles a step down. A card's
  title is `--font-heading-md`, a remark under the text `--font-body-sm`.
  Icons are Remix Icon 4.8.0 classes (`icons.spec.ts`).
- **SvelteKit 3:** `#lib/...` imports naming the file, no `svelte.config.js`,
  `resolve()` route ids written inline in `href` (the lint rule cannot see
  through a helper), `refreshAll()`, data fetched in `load`, no browser
  globals while rendering. Param matchers live in one `src/params.ts`
  (`defineParams`); `entries` goes in a page or `+server.ts`, never a
  layout.
- **Comments** are few and short, and say why.
- **Names** are spelled out; identifiers in American spelling.
- **Tests** are table-driven and named for what they prove. Live tests are
  `TestLive…`, start with `t.Parallel()`, and skip without
  `IAM_TEST_DB_DSN`. New components join the app's `a11y.spec.ts`.
- **A test that compares times** (the same answer for an unknown account)
  takes the quickest of several tries, the two sides in turn: one slow moment
  on a busy runner is not a leak.
- **CI** (`.github/workflows`): `ci.yml` runs make's own targets side by side,
  ending in `ci passed`, green only when every job is; a new job joins its
  `needs`. `security.yml` (`vuln`, `audit`) is part of it, and runs daily.
  Outside actions are pinned by commit; Go's cache is per job
  (`.github/actions/go`), written on main only. It deploys nothing.
- **Formatting** is enforced: gofmt and each app's Prettier (a hook runs
  them on every write).

## Gotchas

- **Never read `.env.local` or `.env.prod`.** `.env.example` lists them,
  briefly. `.env.local` is this machine's (`make dev`, the scripts);
  `.env.prod` is Docker's and the server's: `docker-compose.yml` includes
  `docker-compose.stack.yml` with it, for the containers and every `${…}`.
  Where both exist the server and the scripts read `.env.local`
  (`config.envFile`, `env_file`). A plain `.env` is read by nothing.
- **Do not restart a running stack** (8080–8082, 5173–5175): `/preview`
  runs one on spare ports.
- **Never edit a migration that has run anywhere.**
- **The browser opens the apps' ports only**; a path reaches the API only if
  it is in that app's `API_PATHS` (`TestEveryRouteIsReachableThroughItsApp`).
- **The API trusts only the apps' servers** to name the caller
  (`IAM_TRUSTED_PROXIES`).
- **Scripts and the server read the settings file alike** (`load_env`, viper):
  change both or neither (`TestTheScriptsReadDotEnvLikeTheServer`,
  `TestDotEnvLocalIsReadBeforeDotEnvProd`).
- **Postgres ends** statements past 15 s and idle transactions past 60 s; the
  runtime role has no DDL.
- **SvelteKit writes `event.cookies` only onto what `resolve` answers.** The
  API paths are answered in the hook, before it: `web/my`'s `toApi` sends a
  renewed session back itself (`sessionSetCookie`), or the browser keeps
  the replaced refresh token and the reuse check ends the family.
- **Each app's address is built in** (`ORIGIN` at build time).
- **The shell is zsh:** quote globs.
- **TypeScript stays on 6** until SvelteKit supports 7.

## Done means

1. `make check` passes.
2. `make docker-config` and `make stack-test` pass if compose or a Dockerfile changed;
   `make lint-ci` if a workflow did; `make test-examples` if an example, the
   provider, native sign-in or the My API did.
3. `make test-integration` passes if a migration, the store, SQL or a route
   changed.
4. New problem codes, translation keys and permissions are everywhere they
   belong.
5. New behaviour has a test; a security case always does.
6. A visible change was looked at in a browser (`/preview`).
7. `README.md` and this file are still true.

The summary says which checks ran and how they ended.

## Git

- Never commit, push, branch, tag or open a pull request unless asked.
- When committing: never `--amend`, `--force` or `--no-verify`; branch off
  `main` first.
- `.claude/settings.local.json` is personal and never committed.
