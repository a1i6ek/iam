# Integrating with IAM: examples

Five small apps that sign people in with IAM, protect an API with its tokens
and permissions, read who the person is, and let them manage their IAM
account. Each one uses the established library for its platform:

| Example                              | What it is                        | Signs in with / checks tokens with                                                                                                       | Port |
| ------------------------------------ | --------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- | ---- |
| [`go-api`](go-api)                   | A protected API (resource server) | [`coreos/go-oidc`](https://github.com/coreos/go-oidc), [`golang.org/x/oauth2`](https://pkg.go.dev/golang.org/x/oauth2)                   | 8070 |
| [`spring-boot-api`](spring-boot-api) | The same API, in Spring Boot      | Spring Security's OAuth2 Resource Server and OAuth2 Client                                                                               | 8071 |
| [`sveltekit`](sveltekit)             | A server-rendered website (a BFF) | [`openid-client`](https://github.com/panva/openid-client) (OpenID Certified), [`jose`](https://github.com/panva/jose)                    | 5190 |
| [`react-tanstack`](react-tanstack)   | A single-page app                 | [`oidc-client-ts`](https://github.com/authts/oidc-client-ts), `react-oidc-context`, TanStack Router and Query                            | 5191 |
| [`flutter`](flutter)                 | A mobile app (Android, iOS)       | Its own sign-in screens on IAM's native sign-in API; [`flutter_web_auth_2`](https://pub.dev/packages/flutter_web_auth_2) for the browser | —    |

The two APIs answer the same routes, so any app works with either: point its
`API_URL` at 8070 or 8071.

## How the pieces fit

The apps (website, SPA, mobile) talk to two things only: IAM, to sign in,
and their own API, for everything else. The API talks to IAM for them: to
check tokens, and to read and change the person's account.

```
web / mobile app ──sign in──────────────► IAM (sign-in pages, native sign-in API)
web / mobile app ──Bearer token─────────► your API (go-api, spring-boot-api)
                                            ├─ checks the token: IAM's keys, aud, scopes
                                            └─ account calls ──► IAM's My API (token exchange)
```

```mermaid
flowchart LR
    subgraph People's devices
        W[sveltekit<br/>website]
        R[react-tanstack<br/>SPA]
        F[flutter<br/>mobile app]
    end
    subgraph IAM
        A[Sign-in pages<br/>the issuer]
        M[My API<br/>private, IAM_MY_ADDR]
    end
    API[go-api / spring-boot-api<br/>urn:examples:api]

    W & R & F -- "1. sign in: code + PKCE,<br/>resource=urn:examples:api" --> A
    W & R & F -- "2. Bearer access token" --> API
    API -- "3. userinfo" --> A
    API -- "4. token exchange (RFC 8693)" --> A
    API -- "5. Bearer exchanged token" --> M
```

1. **Signing in.** Every app uses the authorization code flow with PKCE.
   It asks for `resource=urn:examples:api`, so its access token is for the
   API: its `aud` is the API's identifier. Every app with the `refresh_token`
   grant gets a refresh token at sign-in and keeps the person signed in with
   it.
   - The **website and the SPA** send the person to IAM's sign-in pages,
     which offer every way in the login flow allows: a code by email or by
     phone (WhatsApp, Telegram), which also makes a new account; a password,
     with registration and the "forgot password" link; social providers; a
     second factor, the terms and consent. The app builds none of it.
   - The **mobile app** draws its own sign-in screens on IAM's **native
     sign-in API** (`/api/v1/native`): the same flow, rules and throttles,
     no browser, ending in a code the app exchanges with its PKCE verifier.
     Social providers open in the system browser and come back to the app.
     Its "Use IAM's sign-in page instead" button is the browser way, as on
     the web.
2. **Protecting the API, with permissions.** The API takes only a token
   IAM signed (checked against IAM's published keys), typed `at+jwt` (an ID
   token is never an access token), from this issuer, for this API,
   unexpired, and holding the scope the route needs. It keys each person's
   data on `sub`, never on their address.
3. **Permissions are scopes, granted by roles.** The API's scopes are its
   permissions. It **enforces roles** in IAM, so a token carries a scope only
   when one of the person's roles grants it: an app may ask for
   `notes.manage`, but only a moderator's token holds it. With the `roles`
   scope, the token also names the roles (`roles` for the application's,
   `global_roles` for everyone's), for showing, or for a rule a scope cannot
   express. Two kinds of check:
   - **by route**: `GET /api/admin/notes` needs `notes.manage`, checked
     before the handler runs;
   - **by data**: `DELETE /api/notes/{id}` needs `notes.write`, and then
     the note's own author, or `notes.manage`, checked in the handler.

   | Role          | Given to       | Grants                                                     |
   | ------------- | -------------- | ---------------------------------------------------------- |
   | `notes-user`  | every new user | `notes.read`, `notes.write`, `my.read`, `my.write`         |
   | `notes-admin` | moderators     | `notes.manage`, and everything `notes-user` has (inherits) |

   A role taken away narrows the person's token at its next refresh, within
   ten minutes. A role given counts from their next sign-in: a refresh never
   adds a permission (RFC 6749, section 6).

4. **Who the person is.** The ID token says who signed in; `GET /api/me`
   shows what the API sees: the token's claims, and IAM's userinfo, which
   takes the same access token.
5. **Managing the account.** IAM's My API (`/api/v1/my`: the person's
   profile, password, sessions, social connections, connected apps and
   deleting the account) takes only a token for it, and listens only
   beside IAM (`IAM_MY_ADDR`, never published). So the API, running beside
   IAM, does it for the apps: it exchanges the person's token for one for the
   My API (RFC 8693 token exchange, as its own machine client) and passes the
   call on. IAM allows the exchange only by a rule an administrator made, and
   the token it issues holds only the scopes the person's token held under
   the same names (`my.read`, `my.write`), acts for the same person, and ends
   with their token.

| API route                                      | Permission     | What                                                                   |
| ---------------------------------------------- | -------------- | ---------------------------------------------------------------------- |
| `GET /api/health`                              | none           | Up                                                                     |
| `GET /api/me`                                  | any            | The token's claims (scopes, roles) and IAM's userinfo                  |
| `GET /api/notes`                               | `notes.read`   | The person's own notes (in memory)                                     |
| `POST /api/notes`                              | `notes.write`  | `{"text"}`                                                             |
| `DELETE /api/notes/{id}`                       | `notes.write`  | Its author; anyone else needs `notes.manage` too                       |
| `GET /api/admin/notes`                         | `notes.manage` | Everyone's notes                                                       |
| `GET /api/account`                             | `my.read`      | The IAM profile (My API `GET /me`)                                     |
| `PATCH /api/account`                           | `my.write`     | `{"first_name", "last_name"}` (`PATCH /me`)                            |
| `POST /api/account/password`                   | `my.write`     | `{"current_password", "new_password"}`; ends every refresh token       |
| `DELETE /api/account`                          | `my.write`     | Deletes the account in a week: `{"current_password"}` where it has one |
| `DELETE /api/account/deletion`                 | `my.write`     | Keeps an account asked to be deleted                                   |
| `GET /api/account/connections`                 | `my.read`      | The social accounts they sign in with                                  |
| `GET /api/account/sessions`                    | `my.read`      | Where they are signed in; `current` marks the token's own (its `sid`)  |
| `DELETE /api/account/sessions/{id}`            | `my.write`     | Sign one of them out                                                   |
| `GET /api/account/applications`                | `my.read`      | Apps that can still act for them                                       |
| `DELETE /api/account/applications/{client_id}` | `my.write`     | Take an app's access away                                              |

Every refusal answers `{"error", "detail"}`, a code for the app and a sentence
for the person, the same from both APIs:

| Status | `error`                            | When                                                        | The app                      |
| ------ | ---------------------------------- | ----------------------------------------------------------- | ---------------------------- |
| 400    | `invalid_request`                  | The body is not what the route takes                        | Shows `detail`               |
| 401    | `invalid_request`, `invalid_token` | No token; or one not for this API, run out, or ended at IAM | Refreshes, or signs in again |
| 403    | `insufficient_scope`               | A good token without the permission                         | Hides or explains the action |
| 404    | `not_found`                        | No such note                                                | Loads the list again         |
| 502    | `exchange_failed`, `my_api_…`      | The API's own setup in IAM, or IAM out of reach             | Says to try later            |

401 and 403 also carry `WWW-Authenticate` (RFC 6750). An account route passes
on IAM's own problem, with its `code` and `detail`, when IAM refuses a change.

## What to register in IAM

| In IAM                            | For              | Settings                                                                                                                                                              | The app is given                     |
| --------------------------------- | ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------ |
| **API** `urn:examples:api`        | both APIs        | Scopes `notes.read`, `notes.write`, `notes.manage`, `my.read`, `my.write`; **Enforce roles** on                                                                       | `API_AUDIENCE`                       |
| **Roles** (global)                | the permissions  | `notes-user` (default: every new user) granting `notes.read`, `notes.write`, `my.read`, `my.write`; `notes-admin` granting `notes.manage` and inheriting `notes-user` | —                                    |
| **Web application**               | `sveltekit`      | Callback `http://localhost:5190/auth/callback`, sign-out return `http://localhost:5190/`; the API allowed; the `roles` scope                                          | `IAM_CLIENT_ID`, `IAM_CLIENT_SECRET` |
| **Single-page app**               | `react-tanstack` | Callback `http://localhost:5191/callback`, sign-out return `http://localhost:5191/`; the API allowed; the `roles` scope                                               | `VITE_IAM_CLIENT_ID`                 |
| **Mobile app**                    | `flutter`        | Callback and sign-out return `com.example.iamexamples:/callback`; the API allowed; the `roles` scope; **Sign in from the app's own screens** on                       | `IAM_CLIENT_ID`                      |
| **Server or service** application | both APIs        | The **My API** allowed (`my.read`, `my.write`)                                                                                                                        | `IAM_CLIENT_ID`, `IAM_CLIENT_SECRET` |
| **My API → Token exchange**       | both APIs        | One rule per app above: the machine application may exchange that app's tokens, `my.read` and `my.write`                                                              | —                                    |

Only the website and the machine have a secret. An SPA and a mobile app are
public clients: their code ships to people, so PKCE alone proves them.

## Quick start (development)

You need IAM running with `make dev` (sign-in pages on 5173, the panel on
5175, the My API on 8081), a super administrator, and `jq`.

```sh
# 1. Register everything above and write each example's .env (and
#    flutter/config/dev.json). Safe to run again; it rotates the two secrets.
IAM_ADMIN_EMAIL=you@example.com IAM_ADMIN_PASSWORD='…' examples/scripts/register-dev.sh
#    Add EXAMPLES_MODERATOR=an@address to give that account notes-admin
#    (sign in once first, so the account exists).

# 2. An API (either one)
cd examples/go-api && go run .                       # http://localhost:8070
cd examples/spring-boot-api && ./mvnw spring-boot:run # http://localhost:8071

# 3. An app
cd examples/sveltekit && npm install && npm run dev       # http://localhost:5190
cd examples/react-tanstack && npm install && npm run dev  # http://localhost:5191
cd examples/flutter && flutter run --dart-define-from-file=config/dev.json
```

In development mode (`MODE=dev`) every emailed and phone code is `000000`,
so any address or number signs in, and a new one makes an account.
Accounts made before the script added the roles hold none, and so no
permission: give them `notes-user` in the panel (Users, Role mapping). Without the script, register the table above in the admin
panel and copy each example's `.env.example` to `.env`.

Running it again rotates the two secrets: restart the APIs and the SvelteKit
app after it, or their calls to IAM are refused (`invalid_client`).

The script reads `IAM_ADMIN_URL` (default `http://localhost:5175`),
`IAM_ISSUER` (`http://localhost:5173`) and `IAM_MY_API_URL`
(`http://127.0.0.1:8081`) for an IAM elsewhere. It is for development only:
in production, register in the panel and keep the secrets in your secret
store.

## Going to production

- **https everywhere.** Each example allows plain http only for an issuer on
  `localhost`. The Flutter example allows cleartext only in its debug build.
- **Exact addresses.** Callback and sign-out URLs are matched exactly: add the
  production ones to each application.
- **Secrets** (`IAM_CLIENT_SECRET`, `SESSION_SECRET`) come from the
  environment or a secret store, never git. `.env` and `flutter/config/dev.json`
  are ignored.
- **The APIs reach the My API privately.** It is never published; run the API
  that manages accounts on IAM's network (or the same host) and set
  `IAM_MY_API_URL` to the My API's listener.
- **Tokens in a browser.** The SvelteKit app keeps them on its server, in a
  sealed cookie; the SPA keeps them in `sessionStorage`, readable by any script
  on its page: serve it with a strict Content Security Policy and no
  third-party scripts.
- **A token can end before it runs out.** Signing out, a new password or a
  blocked account revokes it at IAM, and an API checking the token by its
  signature alone cannot see that. The My API can: when IAM refuses to
  exchange a token, the API answers 401 (`invalid_token`), and the app
  refreshes or signs in again.
- **Check permissions in the API, never only in the app.** The apps hide a
  button the token does not allow, for the person's sake; the API refuses
  the call either way.
- **Notes are in memory** in both APIs: a real API keeps its own data, keyed
  on `sub`.

## Tests

**Together, on a real IAM:** `make test-examples` starts IAM and all five
examples, signs people in to the website, the single-page app and the mobile
app, and checks permissions, profiles and accounts on both APIs. CI runs it on
every pull request. [`e2e`](e2e) says what it covers and how to look into a
failure.

**Each alone, without IAM:**

| Example           | Checks                                           |
| ----------------- | ------------------------------------------------ |
| `go-api`          | `go vet ./... && go test ./...`                  |
| `spring-boot-api` | `./mvnw test`                                    |
| `sveltekit`       | `npm run check && npm run lint && npm run build` |
| `react-tanstack`  | `npm run lint && npm run build`                  |
| `flutter`         | `flutter analyze && flutter test`                |

The unit tests use stand-ins: the APIs' against a stand-in issuer and My
API (the permissions, and each account route reaching the My API with the
exchanged token), the Flutter app's against a stand-in native sign-in API
(PKCE, each sign-in step, the token exchange's checks, and the sign-in
screens).
