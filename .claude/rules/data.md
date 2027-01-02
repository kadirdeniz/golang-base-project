---
paths:
  - "internal/adapters/database/**"
---

## Values and times

- Return every timestamp from a repository mapper with `.UTC()`, whatever the process time zone.
- Let the database fill `created_at` and `updated_at`. A create runs `INSERT ... RETURNING`, so the entity carries the database's values.
- Write raw pgx SQL on the repository's pool (`r.pool`). List the columns; never `SELECT *`.
- Add no Transactor. Bring a transaction pattern in when a use case needs one.
- Reject control characters in text fields at the transport layer (see http-api.md).

## Missing rows

- Turn a missing row into `ports.ErrNotFound`: `pgx.ErrNoRows` on a get or an update, zero affected rows on a delete.

## Updates

- Compute an update's columns in the UPDATE statement itself, from the values Go passes on (`NULL` for a value the client did not send), and end it with `RETURNING` the columns, as a create does.
- Decide no column's value with an `if` in Go. For todos:
  - `title = coalesce(<title>, title)`;
  - `completed_at = CASE WHEN <completed> IS NULL THEN completed_at WHEN <completed> THEN coalesce(completed_at, now()) ELSE NULL END`;
  - `updated_at = now()`, on every update.

## Lists

- Page by page number.
- End every sort with `id` as its tiebreaker, in the same direction: `ORDER BY created_at DESC, id DESC`.
- Use one constant for the filter, shared by the page and the count: `WHERE (@completed::boolean IS NULL OR (completed_at IS NOT NULL) = @completed)`, with `completed` bound from a `*bool` (`nil` is `NULL`).
- Build the `ORDER BY` in a small function from the core's typed sort field and order. The column (`created_at`, `title`) and the direction (`ASC`, `DESC`) are constants, never client text.
- Page with `LIMIT @limit OFFSET @offset`, where `offset = (page - 1) * limit`. Bind the values with `pgx.NamedArgs`.
- Take the total with a second statement, `SELECT count(*)` with the same filter.
- Trust the query the HTTP layer checked. Do not check the page, the limit, the sort or the order again in the repository.
- Keep a sortable column `NOT NULL` and give it an index on `(<column>, id)`, created by the migration that makes it sortable. The one index serves both directions.

## Collation

- Put an ICU collation on every sorted text column, so its index and `ORDER BY` follow one order in every environment. The default is `COLLATE "und-x-icu"` (Unicode root order, language-neutral).
- For a project whose users are mainly Turkish, switch the column to `tr-x-icu` with one migration: `ALTER TABLE <table> ALTER COLUMN <column> TYPE text COLLATE "tr-x-icu"`. It rebuilds the column's indexes.

## Migrations

- Write migrations as goose files created with `make migration name=<verb>_<table>`, embedded in `internal/adapters/database/migrations`.
- Never edit a migration once it is merged.
- Never run migrations at API startup.

## Why

- pgx returns timestamps in the process's local zone, so without `.UTC()` an API response could carry an offset such as `+03:00`.
- The UPDATE computes its columns in one statement, so there is no gap between reading a row and writing it, and the database, not Go, decides when a todo was completed.
- No use case needs a transaction, and the list accepts a `total` that a write between its two statements can change, so a Transactor would be code without a caller.
- `id` makes the order total, so rows with the same sort value come in the same order on every request and a page boundary inside a tie never repeats or skips one. One direction for both columns lets one `(<column>, id)` index serve the sort both ways.
- A sortable column stays `NOT NULL` because where nulls sort (`NULLS FIRST` or `LAST`) is not settled. A nullable column becomes sortable only together with that rule.
- `OFFSET` reads and drops every row before the page, so a deep page costs more, and a row added or deleted while a client pages moves others to a neighbouring page. Both are accepted.
- The database's default collation depends on how its cluster was created, so without a collation on the column the same list is ordered differently in another environment, and the index serves `ORDER BY` only when both use the same collation. Measured on `postgres:18-alpine`:
  - the default collation: `Zebra < apple < banana < istanbul < Çay < İzmir < ılık`;
  - `und-x-icu`: `apple < banana < Çay < istanbul < İzmir < ılık < Zebra`;
  - `tr-x-icu`: `apple < banana < Çay < ılık < istanbul < İzmir < Zebra`.

## Where it lives

- `internal/core/entities/todo.go`, `internal/adapters/database/todo/`, `internal/adapters/database/pool.go`.
- `internal/adapters/database/migrations/` (`20261230210551_index_todos.sql` sets the collation and the sort indexes).
