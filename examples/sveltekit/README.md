# SvelteKit website

A server-rendered website (SvelteKit 3, Node adapter) that signs people in with
IAM and calls the protected API for them. It is a confidential client: the
tokens stay on its server, sealed in an `HttpOnly` cookie, and the browser
never holds one. What to register is in [the examples' README](../README.md).

| Library                                                   | For                                                                                                |
| --------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| [`openid-client`](https://github.com/panva/openid-client) | Discovery, the code flow with PKCE, state and nonce, the ID token check, refresh, userinfo, logout |
| [`jose`](https://github.com/panva/jose)                   | Sealing the session cookie (`dir`, `A256GCM`)                                                      |

## Run

Node 22 or later; an API on `API_URL` (go-api or spring-boot-api).

```sh
cp .env.example .env    # or: ../scripts/register-dev.sh
npm install
npm run dev             # http://localhost:5190
npm run build && npm start
```

## Where to look

- [`src/lib/server/oidc.ts`](src/lib/server/oidc.ts): the client, from IAM's
  discovery document, authenticated with its secret.
- [`src/routes/auth/`](src/routes/auth): `login` (to IAM, with PKCE, a state
  and a nonce kept in a short sealed cookie), `callback` (the code exchanged
  and the ID token checked) and `logout` (a POST; IAM's logout with
  `id_token_hint`).
- [`src/hooks.server.ts`](src/hooks.server.ts): reads the session on every
  request and refreshes the access token 30 seconds before it runs out. IAM
  rotates refresh tokens, so the new one is written back; a refused refresh
  signs the person out here.
- [`src/routes/`](src/routes): the profile (the ID token, userinfo, and what
  the API sees), notes and the account, each calling the API from the server
  with the person's token.

SvelteKit checks a form's origin in production builds only: `npm run dev`
takes a cross-site form, `npm start` refuses it.
