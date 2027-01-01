# 0012. Data conventions

Status: accepted, 2026-12-27; keyset lists, collations on sorted text columns and computed columns in the UPDATE, 2026-12-31; page-based lists in place of keyset lists, then repositories on the pool without a Transactor and one constant list filter, 2027-01-01.

## Decision

- Entities are value types in `internal/core/entities`: `New<Entity>()` sets a UUID v7 id, `WithX` methods return a changed copy, a zero value means unset, sentinel errors sit at the top of the entity's file.
- Times are UTC: repository mappers return every timestamp with `.UTC()`, whatever the process time zone.
- The database fills `created_at` and `updated_at`; a create runs `INSERT ... RETURNING` so the entity carries the database's values.
- An update computes its columns in the UPDATE statement itself, from the values Go passes on (`NULL` for a value the client did not send), and ends with `RETURNING` the columns, as a create does. No `if` in Go decides a column's value. For todos:
  - `title = coalesce(<title>, title)`;
  - `completed_at = CASE WHEN <completed> IS NULL THEN completed_at WHEN <completed> THEN coalesce(completed_at, now()) ELSE NULL END`;
  - `updated_at = now()`, on every update.
- A missing row becomes `ports.ErrNotFound`: `pgx.ErrNoRows` on a get or an update, zero affected rows on a delete.
- SQL is raw pgx on the repository's pool (`r.pool`). There is no Transactor: a transaction pattern comes back when a use case needs one. Columns are listed, never `SELECT *`.
- Lists page by page number (0019):
  - every sort ends with `id` as its tiebreaker, in the same direction: `ORDER BY created_at DESC, id DESC`;
  - the filter is one constant, used by the page and by the count: `WHERE (@completed::boolean IS NULL OR (completed_at IS NOT NULL) = @completed)`, with `completed` bound from a `*bool` (`nil` is `NULL`);
  - the `ORDER BY` is built by a small function from the core's typed sort field and order: the column (`created_at`, `title`) and the direction (`ASC`, `DESC`) are constants, never client text;
  - a page is `LIMIT @limit OFFSET @offset`, with `offset = (page - 1) * limit`; the values are bound with `pgx.NamedArgs`;
  - the total is a second statement, `SELECT count(*)` with the same filter;
  - the repository trusts the query the HTTP layer checked and does not check the page, the limit, the sort or the order again;
  - a sortable column is `NOT NULL` and has an index on `(<column>, id)`, created by the migration that makes it sortable; the one index serves both directions.
- A text column that is sorted carries an ICU collation on the column, so its index and `ORDER BY` follow one order in every environment. The default is `COLLATE "und-x-icu"` (Unicode root order, language-neutral). A project whose users are mainly Turkish switches the column to `tr-x-icu` with one migration (`ALTER TABLE <table> ALTER COLUMN <column> TYPE text COLLATE "tr-x-icu"`, which rebuilds the column's indexes).
- Migrations are goose files created with `make migration name=<verb>_<table>`, embedded in `internal/adapters/database/migrations`, never edited once merged, and never run at API startup.
- Text fields reject control characters at the transport layer (0010).

## Why

pgx returns timestamps in the process's local zone, so without `.UTC()` an API response could carry an offset such as `+03:00`.

No use case needs a transaction yet, and the list accepts a `total` that a write between its two statements can change (0019), so the Transactor was code without a caller; the owner removed it on 2027-01-01.

`id` makes the order total, so rows with the same sort value come in the same order on every request and a page boundary inside a tie never repeats or skips one; one direction for both columns lets one `(<column>, id)` index serve the sort both ways. A sortable column stays `NOT NULL` because where nulls sort (`NULLS FIRST` or `LAST`) is not settled; a nullable column becomes sortable only with that rule. `OFFSET` reads and drops every row before the page, so a deep page costs more, and a row added or deleted while a client pages moves others to a neighbouring page; both are accepted for this application (0019).

The database's default collation depends on how its cluster was created, so without a collation on the column the same list would be ordered differently in another environment, and the index serves `ORDER BY` only when both use the same collation. Measured on `postgres:18-alpine`: the default collation gives `Zebra < apple < banana < istanbul < Çay < İzmir < ılık`; `und-x-icu` gives `apple < banana < Çay < istanbul < İzmir < ılık < Zebra`; `tr-x-icu` gives `apple < banana < Çay < ılık < istanbul < İzmir < Zebra`.

Computing the columns in one UPDATE leaves no gap between reading a row and writing it, and the owner wants the database, not Go, to decide when a todo was completed.

## Where it lives

- `internal/core/entities/todo.go`, `internal/adapters/database/todo/`, `internal/adapters/database/migrations/` (`20261230210551_index_todos.sql` sets the collation and the sort indexes).
