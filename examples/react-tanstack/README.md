# React + TanStack single-page app

A single-page app (React 19, Vite) that signs people in with IAM and calls the
protected API from the browser. It is a public client: no secret, PKCE only.
What to register is in [the examples' README](../README.md).

| Library                                                              | For                                                                               |
| -------------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| [`oidc-client-ts`](https://github.com/authts/oidc-client-ts)         | Discovery, the code flow with PKCE, the ID token check, refresh, userinfo, logout |
| [`react-oidc-context`](https://github.com/authts/react-oidc-context) | The sign-in state in React (`useAuth`)                                            |
| [`@tanstack/react-router`](https://tanstack.com/router)              | Routes, and sending signed-out people to sign in (`beforeLoad`)                   |
| [`@tanstack/react-query`](https://tanstack.com/query)                | Calling the API: queries, mutations, refetching                                   |

## Run

Node 22 or later; an API on `VITE_API_URL` that lists `http://localhost:5191`
in its `CORS_ORIGINS`.

```sh
cp .env.example .env    # or: ../scripts/register-dev.sh
npm install
npm run dev             # http://localhost:5191
npm run build           # dist/, served as any static site with a fallback to index.html
```

## Where to look

- [`src/auth.ts`](src/auth.ts): the settings `oidc-client-ts` is given:
  `resource` for the API's token, `automaticSilentRenew` (by the refresh
  token IAM gives every SPA with the grant), userinfo, and the tokens kept in
  `sessionStorage`, for this tab only.
- [`src/router.tsx`](src/router.tsx): the routes; pages for signed-in people
  sit under one layout route whose `beforeLoad` sends anyone else to
  `/welcome`.
- [`src/api.ts`](src/api.ts) and [`src/pages/`](src/pages): the API called
  with the access token in `Authorization`, never a cookie.

An SPA's tokens can be read by any script on its page. Serve it with a strict
Content Security Policy and no third-party scripts; if that is not possible,
keep the tokens on a server, as the SvelteKit example does.
