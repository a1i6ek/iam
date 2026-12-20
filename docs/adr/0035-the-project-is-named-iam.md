# 0035 The project is named IAM

- **Status:** Accepted (2026-12-20).

## Context

The project was named ID: the Go module `github.com/a1i6ek/id`, the binary
`cmd/id`, and the slug `id` that every identifier is built from (cookies, the
Redis prefix, the system APIs' URNs, metrics, the `ID_` settings, the SSO
domain challenge). A two-letter word that is also the commonest column and
parameter name made the project hard to search for and its names hard to
tell from an ordinary `id`.

## Decision

- The project is IAM: the module is `github.com/a1i6ek/iam`, the binary
  `cmd/iam`, the image and container `iam-server`, the compose project
  `iam-service`, and the sign-in pages' catalogue `i18n/iam` (translation
  app `iam`).
- The slug is `iam` (`internal/brand` and each app's `brand.ts`), so every
  name built from it changes with it: settings are `IAM_…`, cookies `iam_…`,
  metrics `iam_…`, Redis keys `iam:`, the system APIs `urn:iam:admin-api`
  and `urn:iam:my-api`, the domain challenge `_iam-challenge`.
- Changelog 5 renames what an installation stored under the old slug: the
  system APIs' identifiers, the resources of tokens and requests under way,
  and the translations' app. Changelog 2 keeps the URNs it wrote, written
  out, so it does what it did whatever the slug is.
- People still see the organisation's name, never IAM (unchanged).

## Alternatives rejected

- **Renaming the code and keeping the slug `id`:** nothing would break, but
  the old name would live on in every cookie, setting and URN, which is
  where operators and integrators meet it.
- **Reading `ID_` settings as well as `IAM_`:** two names for each setting
  forever, and the scripts and the server would both have to agree on the
  fallback (`TestTheScriptsReadDotEnvLikeTheServer`). Renaming `.env.prod`
  once is one `sed`.

## Consequences

- An upgrade renames `.env.prod` and `.env.local`, stops the old compose
  project, and signs everyone out once (`DEPLOY.md`, "From ID").
- Machine clients asking for `resource=urn:id:…` ask for `urn:iam:…`;
  Prometheus rules and dashboards follow the new metric names.
- Earlier ADRs keep the old names: they are never rewritten.
