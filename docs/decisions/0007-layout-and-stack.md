# 0007. Layout and stack

Status: accepted, 2026-12-27.

## Decision

- Layout: golang-standards/project-layout with a hexagonal core.
  - `cmd/api`: entry point and Wire wiring.
  - `internal/core/entities`, `internal/core/ports`, `internal/core/services/<service>`: the core.
  - `internal/adapters/{http,database,logger}`: adapters; the HTTP layer has one package per route group (`router.go`, `handler.go`, `dto.go`), the database layer one package per entity (`schema.go`, `mapper.go`, `repository.go`).
  - `configs`, `pkg`, `api` (generated OpenAPI), `build/package`, `deployments`, `scripts`, `test` (0016).
- The core imports nothing from `internal/adapters`, Fiber, pgx or other infrastructure. Interfaces are declared where they are consumed; the core's ports are shared by its services.
- Fixed stack: Go, Fiber v3, PostgreSQL with pgx v5 and raw SQL, goose, Wire, swag v2 (OpenAPI 3.1), go-playground/validator, zap, caarlos0/env, Ginkgo v2 with Gomega, mockery v3 (matryer template), golangci-lint v2 with gofumpt and goimports.
- No comments in code or configuration, except what a tool needs (`//go:build`, `//go:embed`, swag annotations, the Wire build tag, the Makefile's `## ` help lines, a shebang).
- Code used three times or fewer is written inline rather than extracted.
- Imports: standard library, third party, then this module.
- Logs: sentence-case messages, camelCase keys.
- The specs and plans under `docs/superpowers/` are historical records of how each slice was built. They may point at files of the owner's earlier project (fitness-app) or at temporary paths that a copied project does not have; those references are not instructions.
- The binding conventions are these decision records and the code. Per-layer rules will be written into `.claude/rules/`. Until then the todo slice is the canonical example of every layer: `internal/core/entities/todo.go`, `internal/core/services/todo/`, `internal/adapters/database/todo/`, `internal/adapters/http/todo/`, `cmd/api/wire.go`, and the specs next to them.

## Why

The owner uses this structure across projects and finds it clear; the reference keeps it and changes only what is recorded in these decisions.

## Where it lives

- The code itself; `.golangci.yml`; `.mockery.yml`; `go.mod`.
