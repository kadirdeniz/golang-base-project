# 0012. Data conventions

Status: accepted, 2026-12-27; keyset lists, collations on sorted text columns and computed columns in the UPDATE, 2026-12-31.

## Decision

- Entities are value types in `internal/core/entities`: `New<Entity>()` sets a UUID v7 id, `WithX` methods return a changed copy, a zero value means unset, sentinel errors sit at the top of the entity's file.
- Times are UTC: repository mappers return every timestamp with `.UTC()`, whatever the process time zone.
- The database fills `created_at` and `updated_at`; a create runs `INSERT ... RETURNING` so the entity carries the database's values.
- An update computes its columns in the UPDATE statement itself, from the values Go passes on (`NULL` for a value the client did not send), and ends with `RETURNING` the columns, as a create does. No `if` in Go decides a column's value. For todos:
  - `title = coalesce(<title>, title)`;
  - `completed_at = CASE WHEN <completed> IS NULL THEN completed_at WHEN <completed> THEN coalesce(completed_at, now()) ELSE NULL END`;
  - `updated_at = now()`, on every update.
- A missing row becomes `ports.ErrNotFound`: `pgx.ErrNoRows` on a get or an update, zero affected rows on a delete.
- SQL is raw pgx on `database.Conn(ctx, pool)`, which joins a transaction carried in the context (`Transactor.WithinTx`). Columns are listed, never `SELECT *`.
- Lists page by keyset (0019):
  - every sort ends with `id` as its tiebreaker, in the same direction: `ORDER BY created_at DESC, id DESC`;
  - the next page starts after the last item with a row comparison in the sort's direction: `(created_at, id) < (@value, @id)` for a descending sort, `>` for an ascending one;
  - a sortable column is `NOT NULL` and has an index on `(<column>, id)`, created by the migration that makes it sortable;
  - the query is built from constant SQL fragments keyed by the sort, never from client text, with `pgx.NamedArgs`, and fetches `limit + 1` rows to know whether a next page exists.
- A text column that is sorted carries an ICU collation on the column, so its index, `ORDER BY` and row comparisons follow one order in every environment. The default is `COLLATE "und-x-icu"` (Unicode root order, language-neutral). A project whose users are mainly Turkish switches the column to `tr-x-icu` with one migration (`ALTER TABLE <table> ALTER COLUMN <column> TYPE text COLLATE "tr-x-icu"`, which rebuilds the column's indexes).
- Migrations are goose files created with `make migration name=<verb>_<table>`, embedded in `internal/adapters/database/migrations`, never edited once merged, and never run at API startup.
- Text fields reject control characters at the transport layer (0010).

## Why

pgx returns timestamps in the process's local zone, so without `.UTC()` an API response could carry an offset such as `+03:00`.

Keyset row comparison stops at the first null pair, so a sortable column must be `NOT NULL`; `id` makes the order total, so ties never skip or repeat a row, and one direction for both columns lets one row comparison use one index.

The database's default collation depends on how its cluster was created, and the index, `ORDER BY` and the row comparison must agree, or pages skip and repeat rows. Measured on `postgres:18-alpine`: the default collation gives `Zebra < apple < banana < istanbul < Çay < İzmir < ılık`; `und-x-icu` gives `apple < banana < Çay < istanbul < İzmir < ılık < Zebra`; `tr-x-icu` gives `apple < banana < Çay < ılık < istanbul < İzmir < Zebra`.

Computing the columns in one UPDATE leaves no gap between reading a row and writing it, and the owner wants the database, not Go, to decide when a todo was completed.

## Where it lives

- `internal/core/entities/todo.go`, `internal/adapters/database/todo/`, `internal/adapters/database/transaction.go`, `internal/adapters/database/migrations/` (`20261230210551_index_todos.sql` sets the collation and the sort indexes).
