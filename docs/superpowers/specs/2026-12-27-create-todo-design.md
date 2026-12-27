# Create todo: the first backend slice

Date: 2026-12-27. Status: approved by the user on 2026-12-27.

## Intent

This repository is a reference project. Its deliverable is the structure, tools and patterns that every future project copies, so that Claude Code writes code in the owner's shape without the owner explaining it again. The app is a deliberately small todo app. The backend is built one slice at a time, and this first slice lays the backend foundation through a single endpoint, `POST /api/v1/todos`, with no auth and no mailer.

The layout, tools and conventions come from the `main` branch of fitness-app (`~/code/fitness-app`; read files with `git -C ~/code/fitness-app show main:<path>`), which the owner likes and keeps. Its `.claude/rules/backend/*.md` describe them layer by layer and are the reference for every file in this slice, except where the decisions below change them. Code from fitness-app may be adapted where it fits: the pool, the transactor, the logger, the middleware, the problem mapper and `pkg/validation`.

## Goals

- `POST /api/v1/todos` creates a todo through every backend layer: entity, port, use case, pgx repository, goose migration, HTTP router, handler and DTO, the central problem+json mapper, Wire wiring, configuration and logger.
- The foundation every later slice builds on: `cmd/api`, the server with its middleware and health checks, configuration, the Makefile, linters, mocks and the generated OpenAPI document.
- Tests at every layer, all passing.
- PostgreSQL runs in Docker Compose; the API runs on the host.

## Non-goals

These come in later slices:

- Listing, reading, updating and deleting todos, and pagination.
- Users, registration, login, sessions and ownership. `user_id` arrives with auth as a new migration on `todos`.
- Email verification with the mailer and Mailpit (the last backend step). Queue, worker and storage.
- Dockerfiles, running the API in a container, `scripts/env.sh` with per-worktree ports, and e2e tests. Docker and e2e are discussed in detail before they are built.
- CI, git hooks, depguard and the enforcement of the default stack (the tooling step, after the tooling research).
- The `.claude/` rules, skills and agents. They are written once the code shape is settled.
- The web app.

## Anti-goals

- A change to fitness-app's layout, tools or conventions that is not listed under Decisions.
- Throwaway code. Everything in this slice stays in the reference.
- Comments in code or configuration, except the ones a tool needs (swag annotations, the wire build tag).

## Approaches

How the database runs in this step, given that the machine has Docker but no local PostgreSQL:

- **A. A compose file with only PostgreSQL (chosen by the user).** Only Postgres runs in Docker; the API runs on the host with `go run`. Dockerfiles, containerized services and `env.sh` wait for the Docker discussion. The service definition is close to fitness-app's, so little is rewritten later.
- **B. PostgreSQL from Homebrew.** Rejected: it installs a permanent service on the machine, and every worktree would share one database, against per-worktree isolation.
- **C. An in-memory repository.** Rejected: it is throwaway code, and the database layer, one of the patterns this reference exists to show, would go untested.

## Decisions

From the conversation:

- One file per use case. `internal/core/services/todo/service.go` holds the `Service` struct and `NewService`; `create.go` holds `CreateInput` and `Create`. Tests mirror it: `test/unit/core/services/todo/create_test.go`. There is no `input.go`. This replaces fitness-app's "no file per use case" rule.
- Every request has a deadline. Fiber v3 never cancels `c.Context()` on its own, so a request-timeout middleware sets a context deadline, and the pool sets `statement_timeout` and `idle_in_transaction_session_timeout` (see `docs/research/2026-12-27-go-backend-patterns/README.md`).
- Errors are logged once, in the central problem mapper, and only for 5xx answers.
- pgx is on its latest patch release, checked with govulncheck.
- Integration tests use their own database and never touch the development one.
- Gitflow: `dev` is created from `main`, and this slice is built on `feature/create-todo` from `dev`, then squash-merged into `dev` after the owner approves the pull request.

My calls, which the owner can override:

- Module path `github.com/kadirdeniz/golang-base-project`, Go 1.27.3.
- `deployments/docker-compose.yaml` holds one `postgres` service: a pinned `postgres:18-alpine` image, a named volume, a healthcheck, and an init script that creates the test database. The databases are `app` and `app_test` with the user `app`. The names are generic so a copied project needs no rename here. The Docker discussion may reshape this file.
- Migrations run from the host with goose as a Go tool (`go tool goose`). `make migrate` migrates both databases; `make migration name=<verb>_<table>` creates a file.
- `.env.development` is committed with non-secret values and points at `localhost`; secrets go in the gitignored `.env`. The Makefile loads both for the targets that need them, and `make run` starts the API with `go run ./cmd/api`.
- Middleware in this slice: recover, request ID, request log, security headers and request timeout. Cross-origin protection comes with auth and the web app.
- Health checks: `/livez`, and `/readyz` with a database ping. Swagger UI is served when `API_SWAGGER_ENABLED` is true.
- Tools: wire, swag, goose and ginkgo through the go.mod `tool` directive; golangci-lint and mockery as pinned binaries in `bin/`, as in fitness-app. The tooling step may unify this.
- The endpoint takes `{"title": string}`: required, trimmed, at most 200 characters. It answers 201 with the created todo, `{id, title, completed, createdAt, updatedAt}`, and a `Location` header. The entity stores `CompletedAt`, where the zero value means open, with a `Completed()` method. The API design research is still running; if it settles the create response differently, the plan follows the research.
- Makefile targets: `help`, `db-up`, `db-down`, `migrate`, `migration`, `run`, `generate`, `lint`, `fmt`, `test`, `test-unit`, `test-integration`.

## Tests

- Entity: `test/unit/core/entities/todo_test.go`.
- Use case: `test/unit/core/services/todo/create_test.go` with mockery mocks. It covers success with full call assertions, and a repository error.
- HTTP: `test/unit/adapters/http/todo/create_test.go` through the real server. It covers 201 with the body and the `Location` header, a validation table (missing, blank, too long), malformed JSON answering 400, and an unexpected error answering 500 without details.
- Repository: `test/integration/adapters/database/todo/` against `app_test`, truncating `todos` before each spec.
- The middleware and the problem mapper are unit tested as in fitness-app.
- The slice is done when `make fmt`, `make lint`, `make test` pass and `make generate` leaves no diff.

## Left to the builder

- File-level details that fitness-app's rules already settle.
- Timeout defaults, pool settings and the names of new configuration variables, following the `configs` conventions.
