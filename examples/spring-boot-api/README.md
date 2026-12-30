# Spring Boot API

The same protected API as [`go-api`](../go-api), in Spring Boot 4 with Spring
Security 7: IAM's access tokens for it, the caller, their notes, and their
IAM account through IAM's My API. The routes and what to register are in
[the examples' README](../README.md).

| Starter                                          | For                                                                |
| ------------------------------------------------ | ------------------------------------------------------------------ |
| `spring-boot-starter-security-oauth2-resource-server` | Checking IAM's tokens (`NimbusJwtDecoder`, `JwtValidators`)    |
| `spring-boot-starter-security-oauth2-client`     | Token exchange (`TokenExchangeOAuth2AuthorizedClientProvider`)     |
| `spring-boot-starter-restclient`                 | `RestClient` for userinfo and the My API                           |
| `spring-boot-starter-webmvc`, `-validation`, `-actuator` | The routes, request checks, `/actuator/health`             |

## Run

Java 25. Maven comes with the wrapper.

```sh
cp .env.example .env        # or: ../scripts/register-dev.sh
./mvnw spring-boot:run      # http://localhost:8071
./mvnw test                 # without IAM
./mvnw package && java -jar target/iam-example-api-0.0.1-SNAPSHOT.jar
```

`application.yaml` imports `.env` (`spring.config.import`); the environment
wins over it.

## Where to look

- [`Problems.java`](src/main/java/com/example/iamapi/Problems.java): every
  refusal as `{"error", "detail"}`; Spring Security alone sends an empty body.
- [`IamConfig.java`](src/main/java/com/example/iamapi/IamConfig.java):
  - `jwtDecoder`: IAM's keys through discovery, ES256 only, and Spring's
    RFC 9068 validator (`createAtJwtValidator`): `typ` `at+jwt`, `iss`,
    `aud` (this API's identifier), `exp`, `iat`, `sub`, `client_id`.
  - `authorizedClientManager`: Spring Security's token exchange, as the
    `my-api` registration (this API's own client) with
    `resource=urn:iam:my-api`. Spring would send the caller's token typed
    `jwt`; IAM takes it as what it is, an access token. Nothing is kept
    between calls, so a narrower token sent later is never answered with a
    wider one exchanged before.
  - `httpClients`: every `RestClient` speaks HTTP/1.1. Over plain http the
    JDK client asks to upgrade to HTTP/2 (`h2c`), which a Node server in front
    of IAM (as in development) never answers, and the call hangs.
- [`SecurityConfig.java`](src/main/java/com/example/iamapi/SecurityConfig.java):
  the permission (scope) each route needs, stateless, bearer tokens only, CORS.
- [`NotesController.java`](src/main/java/com/example/iamapi/NotesController.java):
  deleting a note checks the data too: its author may, anyone else only with
  `notes.manage`. [`Scopes.java`](src/main/java/com/example/iamapi/Scopes.java)
  reads a token's scopes and roles.
- [`AccountController.java`](src/main/java/com/example/iamapi/AccountController.java):
  `/api/me` (the token and IAM's userinfo) and the account calls, passed on to
  the My API with the exchanged token.
