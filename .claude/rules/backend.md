---
paths:
  - "cmd/**"
  - "internal/**"
  - "go.mod"
---

## Layout

- Follow golang-standards/project-layout with a hexagonal core.
  - `cmd/api`: the entry point and the Wire wiring.
  - `internal/core/entities`, `internal/core/ports`, `internal/core/services/<service>`: the core.
  - `internal/adapters/{http,database,logger}`: the adapters.
    - The HTTP layer has one package per route group (`router.go`, `handler.go`, `dto.go`).
    - The database layer has one package per entity (`schema.go`, `mapper.go`, `repository.go`).
  - `internal/config`: the configuration code, loaded from the environment with caarlos0/env, one struct per section (`API`, `DB`, `Log`).
  - Outside `internal/`: `api` (the generated OpenAPI), `build/package`, `deployments`, `scripts`, `test` (see tests.md) and `web` (the Next.js app, see web.md).
- Put every Go package under `internal/`.
  - `pkg/` is only for code that other repositories import. There is none.
  - `configs/` is only for configuration file templates or default configuration files. There are none; configuration code is not a configuration file.
- The todo slice is the canonical example of every layer. Copy its shape for a new resource:
  - `internal/core/entities/todo.go`
  - `internal/core/services/todo/`
  - `internal/adapters/database/todo/`
  - `internal/adapters/http/todo/`
  - `cmd/api/wire.go`
  - the tests next to them

## Configuration

- Load configuration in the composition root: `cmd/<binary>` reads it and Wire hands each adapter's constructor only its own section (`database.NewPool(config.DB)`, `http.NewServer(config.API, ...)`, `logger.New(config.Log)`).
- A later binary shares `internal/config` and loads its own sections.
- Reject a request timeout of zero or less and a statement timeout under one millisecond at load time.

## The core

- Import nothing from `internal/adapters`, `internal/config`, Fiber, pgx or other infrastructure in the core. A value a use case needs is a constructor parameter.
- Declare an interface where it is consumed. The core's ports are shared by its services.
- Make an entity a value type in `internal/core/entities`: `New<Entity>()` sets a UUID v7 id, `WithX` methods return a changed copy, a zero value means unset, sentinel errors sit at the top of the entity's file.
- Never log in a service or a repository (see Logging).

## Services: one file per use case

- A core service is one package, `internal/core/services/<service>/`.
  - `service.go` holds the `Service` struct with its ports and `NewService`.
  - Every use case has its own file, `<use_case>.go`, holding its `<UseCase>Input` and the method.
  - Every use case has its own test file, `<use_case>_test.go`, next to it.
- Do not create an `input.go`.
- When a service's dependencies grow past a handful of ports, split it by domain into smaller services.

## Stack

- The stack is fixed: Go, Fiber v3, PostgreSQL with pgx v5 and raw SQL, goose, Wire, swag v2 (OpenAPI 3.1), go-playground/validator, zap, caarlos0/env, testify (`require`, `mock`), mockery v3 (testify template), golangci-lint v2 with gofumpt and goimports.
- Use Fiber, the validator and pgx directly. Add no custom layer around them.

## Code style

- Write no comments in code or configuration, except what a tool needs: `//go:build`, `//go:embed`, swag annotations, the Wire build tag, the Makefile's `## ` help lines, a shebang.
- Write code that is used three times or fewer inline instead of extracting it.
- Order imports as standard library, third party, then this module.
- Write log messages in sentence case and log keys in camelCase.

## Deadlines

- Give every request a deadline: the `RequestTimeout` middleware sets `API_REQUEST_TIMEOUT` on the request context.
- Pass `c.Context()` to services, never `c`.
- Back the deadline up on the server side through the pool (see data.md for the SQL side):
  - `statement_timeout` is `DB_STATEMENT_TIMEOUT`, sent in whole milliseconds, about three times the request timeout;
  - `idle_in_transaction_session_timeout` is 60 seconds;
  - `MaxConns` comes from `DB_MAX_CONNS`.
- Map an error matching `context.DeadlineExceeded` to a 503 `/problems/request-timeout` (see http-api.md).

## Logging

- Log each error once.
  - The problem mapper logs one `Error` line, `Request failed`, with `requestId`, `method`, `path` and `error`, for an unknown error and for a known error whose status is 5xx.
  - The request log writes one `Info` line, `Request handled`, per request, without the error text.
  - The recover middleware logs a panic with its stack.
  - Services and repositories never log.

## Why

- Configuration is not a port. Reading the environment is infrastructure, done once by the composition root, and narrowing each constructor to its own section keeps every adapter's dependencies visible.
- `internal/` is enforced by the compiler. `pkg/` and `configs/` mean something specific in project-layout, and configuration code and validation code are neither.
- One file per use case keeps files small and makes adding a use case predictable: a new file and a new test file. A single service file grows into 400 lines with 1,000-line test files.
- Fiber v3 never cancels `c.Context()` on its own, so without the timeout middleware a slow query hangs forever.
- Logging in one place shows every failure exactly once.

## Where it lives

- `internal/config/config.go`, `cmd/api/wire.go`, `.golangci.yml`, `.mockery.yml`, `go.mod`.
- `internal/core/services/todo/service.go`, `create.go`, `create_test.go`.
- `internal/adapters/http/middleware/{timeout,requestlog,recover}.go`, `internal/adapters/http/problem/problem.go`, `internal/adapters/database/pool.go`, `.env.development`.
