# 0007. Layout and stack

Status: accepted, 2026-12-27; configuration moved to `internal/config` and `pkg` removed, 2026-12-30; tests moved from Ginkgo and Gomega to testify, 2026-12-30; the web app started in `web`, 2027-01-01.

## Decision

- Layout: golang-standards/project-layout with a hexagonal core.
  - `cmd/api`: entry point and Wire wiring.
  - `internal/core/entities`, `internal/core/ports`, `internal/core/services/<service>`: the core.
  - `internal/adapters/{http,database,logger}`: adapters; the HTTP layer has one package per route group (`router.go`, `handler.go`, `dto.go`), the database layer one package per entity (`schema.go`, `mapper.go`, `repository.go`).
  - `internal/config`: the configuration code, loaded from the environment with caarlos0/env; one struct per section (`API`, `DB`, `Log`).
  - `api` (generated OpenAPI), `build/package`, `deployments`, `scripts`, `test` (0016); `web` for the Next.js web app, whose stack and structure are in 0020.
- Every Go package lives under `internal/`. `pkg/` is only for code that other repositories import, and there is none. `configs/` is only for configuration file templates or default configuration files, and there are none; configuration code is not configuration files.
- Configuration belongs to the composition root: `cmd/<binary>` loads it and Wire hands each adapter's constructor only its own section (`database.NewPool(config.DB)`, `http.NewServer(config.API, ...)`, `logger.New(config.Log)`). Later binaries share `internal/config` and load their own sections.
- The core imports nothing from `internal/adapters`, `internal/config`, Fiber, pgx or other infrastructure; a value a use case needs is a constructor parameter. Interfaces are declared where they are consumed; the core's ports are shared by its services.
- Fixed stack: Go, Fiber v3, PostgreSQL with pgx v5 and raw SQL, goose, Wire, swag v2 (OpenAPI 3.1), go-playground/validator, zap, caarlos0/env, testify (`require`, `mock`), mockery v3 (testify template), golangci-lint v2 with gofumpt and goimports.
- No comments in code or configuration, except what a tool needs (`//go:build`, `//go:embed`, swag annotations, the Wire build tag, the Makefile's `## ` help lines, a shebang).
- Code used three times or fewer is written inline rather than extracted.
- Imports: standard library, third party, then this module.
- Logs: sentence-case messages, camelCase keys.
- The specs and plans under `docs/superpowers/` are historical records of how each slice was built. They may point at files of the owner's earlier project (fitness-app) or at temporary paths that a copied project does not have; those references are not instructions.
- The binding conventions are these decision records and the code. Per-layer rules will be written into `.claude/rules/`. Until then the todo slice is the canonical example of every layer: `internal/core/entities/todo.go`, `internal/core/services/todo/`, `internal/adapters/database/todo/`, `internal/adapters/http/todo/`, `cmd/api/wire.go`, and the tests next to them.

## Why

The owner uses this structure across projects and finds it clear; the reference keeps it and changes only what is recorded in these decisions.

golang-standards/project-layout describes `/configs` as "configuration file templates or default configs" and `/pkg` as "library code that's ok to use by external applications", and recommends `internal` for private code because the compiler enforces it. The configuration code and the validation package were neither, so they moved under `internal/`. In hexagonal terms configuration is not a port: reading the environment is infrastructure, done once by the composition root, and narrowing each constructor to its own section keeps every adapter's dependencies visible.

## Where it lives

- The code itself (`internal/config/config.go`, `cmd/api/wire.go`); `.golangci.yml`; `.mockery.yml`; `go.mod`.
