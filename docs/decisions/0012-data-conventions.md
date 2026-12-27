# 0012. Data conventions

Status: accepted, 2026-12-27.

## Decision

- Entities are value types in `internal/core/entities`: `New<Entity>()` sets a UUID v7 id, `WithX` methods return a changed copy, a zero value means unset, sentinel errors sit at the top of the entity's file.
- Times are UTC: repository mappers return every timestamp with `.UTC()`, whatever the process time zone.
- The database fills `created_at` and `updated_at`; a create runs `INSERT ... RETURNING` so the entity carries the database's values.
- SQL is raw pgx on `database.Conn(ctx, pool)`, which joins a transaction carried in the context (`Transactor.WithinTx`). Columns are listed, never `SELECT *`.
- Migrations are goose files created with `make migration name=<verb>_<table>`, embedded in `internal/adapters/database/migrations`, never edited once merged, and never run at API startup.
- Text fields reject control characters at the transport layer (0010).

## Why

pgx returns timestamps in the process's local zone, so without `.UTC()` an API response could carry an offset such as `+03:00`.

## Where it lives

- `internal/core/entities/todo.go`, `internal/adapters/database/todo/`, `internal/adapters/database/transaction.go`, `internal/adapters/database/migrations/`.
