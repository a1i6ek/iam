---
description: Write a database migration the way this repository writes them
argument-hint: "<what it should change>"
---

Write a migration for: $ARGUMENTS

A migration is a SQL file in `internal/database/migrations`, numbered in order
and embedded in the binary. `make migrate-new name=x` writes it with the next
number, its `-- +goose Up` and `-- +goose Down` waiting. `00001_schema.sql` is the
whole first schema and the rows it starts with, and is never touched.

- `Up` runs in one transaction, its statements written out in full. One with
  semicolons inside it (a `DO` block) goes between `-- +goose StatementBegin`
  and `-- +goose StatementEnd`.
- Write each statement as the model would make it: the drift test,
  `TestLiveTheMigrationsMakeWhatTheModelsDescribe`, compares every column,
  constraint and index of a migrated database with what `AutoMigrate` of
  `model.All()` makes, and names whatever differs.
- A new `NOT NULL` column needs a value for the rows that already exist: add
  it with a default, and drop the default after if the model has none.
- `Down` undoes it (`DROP TABLE`, `DROP COLUMN`) and says in a comment what is
  lost.
- A new model goes in `model.All()`, and `TestAllListsEveryModel` counts them,
  so bump the count.
- An index on a table that grows (refresh_tokens, users) is made
  `CREATE INDEX CONCURRENTLY`, so an upgrade does not hold up writes while it
  builds. That cannot run in a transaction: give it a file of its own with
  `-- +goose NO TRANSACTION` at the top, and `SET statement_timeout = 0;` before
  it and `RESET statement_timeout;` after. `DROP INDEX CONCURRENTLY IF EXISTS`
  first: a build that fails leaves an INVALID one behind. `audit_logs` is a part
  a month and takes no `CONCURRENTLY`: make the index on it `ON ONLY`, then
  `CONCURRENTLY` on each part, and `ATTACH PARTITION` each to it.
- The server's connections end a statement after `IAM_DB_STATEMENT_TIMEOUT`
  (15 s). A step that may take longer on a large database starts with
  `SET LOCAL statement_timeout = 0;` in its transaction.
- Never edit a migration that has already run anywhere.

Then `make migrate-up`, `make migrate-status`, and `make test-integration`,
which applies every migration to a throwaway database and runs the drift
test.
