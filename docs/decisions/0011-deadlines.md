# 0011. Request and query deadlines

Status: accepted, 2026-12-27.

## Decision

- Every request has a deadline: the `RequestTimeout` middleware sets `API_REQUEST_TIMEOUT` on the request context, and handlers pass `c.Context()` to services, never `c`.
- The pool backs it up on the server side: `statement_timeout` is `DB_STATEMENT_TIMEOUT` (sent in whole milliseconds, about three times the request timeout) and `idle_in_transaction_session_timeout` is 60 seconds. `MaxConns` comes from `DB_MAX_CONNS`.
- An error matching `context.DeadlineExceeded` answers 503 `/problems/request-timeout` (0009).
- Configuration rejects a request timeout of zero or less and a statement timeout under one millisecond.

## Why

Fiber v3 never cancels `c.Context()` on its own, so without a middleware a slow query hangs forever (research: `docs/research/2026-12-27-go-backend-patterns/README.md`).

## Where it lives

- `internal/adapters/http/middleware/timeout.go`, `internal/adapters/database/pool.go`, `internal/config/config.go`, `.env.development`.
