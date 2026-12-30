# Go API

A protected API in Go: it takes IAM's access tokens for it, reads who is
calling, keeps each person's notes, and manages their IAM account through
IAM's My API. The routes and what to register are in [the examples'
README](../README.md).

| Library                                                     | For                                                          |
| ----------------------------------------------------------- | ------------------------------------------------------------ |
| [`github.com/coreos/go-oidc/v3`](https://github.com/coreos/go-oidc) | Discovery, IAM's keys (cached, refetched for a new `kid`), token verification, userinfo |
| [`github.com/go-jose/go-jose/v4`](https://github.com/go-jose/go-jose) | Reading the token's `typ` header                         |
| [`golang.org/x/oauth2`](https://pkg.go.dev/golang.org/x/oauth2) | The token source for userinfo                             |
| [`github.com/rs/cors`](https://github.com/rs/cors)          | CORS for the browser apps                                    |
| [`github.com/joho/godotenv`](https://github.com/joho/godotenv) | Reading `.env`                                            |

## Run

```sh
cp .env.example .env   # or: ../scripts/register-dev.sh
go run .               # http://localhost:8070
go test ./...          # without IAM: a stand-in issuer signs the tokens
```

## Where to look

- [`auth.go`](auth.go): the token check. `go-oidc` verifies the signature
  (ES256 only), `iss`, `aud` (this API's identifier) and `exp`; the
  middleware then refuses anything not typed `at+jwt` (an ID token) and
  answers 403 without the route's scope (`Require`). The caller's `sub`,
  `client_id`, scopes and roles go in the request's context; `Caller.Can`
  asks for a scope.
- [`notes.go`](notes.go): the permissions. A route needs its scope (checked
  by `Require` before the handler); deleting a note also checks the data:
  its author may, anyone else only with `notes.manage`.
- [`account.go`](account.go): `GET /api/me` (the token and IAM's userinfo), and
  the account calls: the person's token is exchanged at IAM's token endpoint
  (RFC 8693, `grant_type=urn:ietf:params:oauth:grant-type:token-exchange`,
  `resource=urn:iam:my-api`), authenticated with this API's own client, and
  the call is passed on to the My API with the token it gets. `x/oauth2` has
  no token exchange, so that is one form post.
- [`main.go`](main.go): the settings and the route table.
