# The examples, end to end

One command starts a real IAM and all five examples, signs people in to each
of them, and checks what an application needs from IAM: signing in and out,
who the person is, what they may do, and their account.

```sh
make test-examples              # everything, a minute and a half
make test-examples part=api     # the two APIs, without a browser
make test-examples part=web     # the website and the single-page app, in Chrome
make test-examples part=flutter # the mobile app's screens, on each API
make test-examples part=api,flutter # both; only what they need is built
```

It needs Go, Node 24, Bun, Java 25, Flutter, Google Chrome, `jq`, `psql` and
a Postgres: `postgres:postgres` on `localhost:5432`, or another one in
`E2E_DB_ADMIN_DSN`.

## What it starts

```
Chrome ──► website (sveltekit) ─────────► go-api ──────────┐
Chrome ──► single-page app (react) ─────► spring-boot-api ─┤
Flutter ─► its own sign-in screens ─────► each API in turn ┤
tests ───► both APIs, with real tokens                     │
   all of them sign in at, and the APIs call, ───────────► IAM ──► Postgres
```

`run.sh` builds IAM and its web apps as in production, runs them in
development mode (every sign-in code is `000000`, nothing is sent), registers
the examples with [`register-dev.sh`](../scripts/register-dev.sh), the script
you use yourself, and starts them. Nothing is mocked but the phone: its secure
storage and its browser.

Nothing of yours is touched. It has a database (`iam_examples_e2e`) and ports
of its own (817x, 818x, 527x, 529x), keeps its settings in a temporary folder,
builds the web apps from a copy, and takes everything down at the end.

## What it checks

| Tests                                              | On                      | What                                                                                                                                                                                 |
| -------------------------------------------------- | ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| [`api/tokens`](tests/api/tokens.spec.ts)           | both APIs               | Only IAM's access token for this API is taken: not an ID token, a refresh token, one for another audience, a changed or unsigned one. CORS lets in the single-page app's origin only |
| [`api/permissions`](tests/api/permissions.spec.ts) | both APIs               | Who is calling; one's own notes and nobody else's; only the scopes the app asked for; a role given and taken away                                                                    |
| [`api/account`](tests/api/account.spec.ts)         | both APIs               | The profile, sessions, connected apps, password, deleting the account, and a blocked person, through token exchange                                                                  |
| [`web/apps`](tests/web/apps.spec.ts)               | website, SPA            | Signing in by code and by password, notes, a moderator, the account, a new password, signing out, single sign-on, where the tokens are kept, a forged callback                       |
| [`web/refresh`](tests/web/refresh.spec.ts)         | website, SPA            | Tokens refreshed as they run out, holding what the person may do now; a blocked person signed out of the website                                                                     |
| [`flutter/e2e`](../flutter/e2e/app_test.dart)      | mobile app, on each API | Signing in on the app's own screens, a wrong code, notes, the account, signing out, the refresh, and PKCE                                                                            |

The two APIs run the same tests, so they stay the same API.

## When something fails

- The end of every program's log is printed. `E2E_LOGS=some/folder` keeps them
  whole.
- Playwright keeps a trace of each failed test:
  `npx playwright show-trace test-results/…/trace.zip`. In CI, both are the
  run's `examples-e2e` artifact.
- Watch it: `examples/e2e/run.sh web --headed --workers 1`. Anything after the
  part goes to Playwright: `-g "moderator"` runs the tests of that name.
- Look around: `KEEP=1 examples/e2e/run.sh none` starts it all, prints the
  addresses and the administrator, and waits for Ctrl-C.

## Adding a test

Each test signs in people of its own (`newEmail()`), so tests run side by side
and in any order. `signIn()` ([`lib/iam.ts`](lib/iam.ts)) gets real tokens
without a browser, `Admin` ([`lib/admin.ts`](lib/admin.ts)) does what an
administrator does in the panel, and `Api` ([`lib/api.ts`](lib/api.ts)) calls
a protected API. A new route goes in both APIs, and its test in `tests/api`.
