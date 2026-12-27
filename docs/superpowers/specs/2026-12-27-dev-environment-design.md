# Development environment and tests

Date: 2026-12-27. Status: approved by the user on 2026-12-27.

## Intent

The reference project needs a development environment that every future project copies: one that runs fast on a developer's machine, gives every git worktree its own isolated environment so several agents can work in parallel, and keeps Docker for what it does best. Tests move next to the code, and integration tests stop depending on a shared database. This slice integrates the decisions taken after the first backend slice before more of them pile up.

## Goals

- Docker builds only the production image. The API gets one two-stage Dockerfile: build, then `distroless/static:nonroot`.
- Development runs on the host: the API under air with hot reload. Compose runs only the dependencies (PostgreSQL today, Mailpit later).
- Every worktree gets its own environment: its own compose project, PostgreSQL, volume and host ports. The environment starts when a worktree is created and on demand, and is stopped with its volume when the worktree is cleaned up.
- Integration tests use testcontainers: every suite starts its own PostgreSQL and applies the migrations itself.
- Tests sit next to the code as external `<pkg>_test` packages. Integration test files carry the `integration` build tag. Mocks stay in `test/mocks/`.

## Non-goals

- E2E tests, `deployments/compose.e2e.yaml` and `test/e2e/`: they run through the web UI and come with the frontend. This slice keeps the layout ready for them.
- The web app's Dockerfile (frontend).
- CI, image scanning, SBOM and provenance attestations, and base-image update automation (the CI step).
- Mailpit (the email-verification step).
- depguard, lefthook and cocogitto (the tooling step).
- A production migration job and deployment (the CI and deploy step). The image is ready for them.

## Anti-goals

- Containers running the app in development, or source bind-mounted into containers.
- Integration tests that can touch a developer's database.
- Ports or database names that one worktree's environment shares with another.

## Approaches

Chosen in the conversation:

- **Docker:** a production-only, two-stage Dockerfile (chosen). Rejected: fitness-app's multi-target Dockerfile with development and e2e targets (the owner wants no development in containers), and building the binary outside Docker and copying it in (depends on the host's toolchain and cross-compilation, so it is less reproducible).
- **Compose:** separate files for development and e2e, the e2e file including the development one (chosen). Rejected: one file with profiles, which is less readable.
- **Per-worktree database:** a PostgreSQL container per worktree in its own compose project (chosen). Rejected: one shared server with a database pair per worktree, which shares every later service, such as Mailpit, between worktrees.
- **Integration tests:** testcontainers (chosen, the owner's call). Rejected: the compose database's `app_test`, which ties tests to a running environment and an environment variable.
- **Test location:** next to the code (chosen once mocks stay in `test/mocks/`). Rejected: the mirrored `test/unit` and `test/integration` trees, which the owner used only to keep mocks out of package folders.

## Decisions

From the conversation:

- `build/package/api/Dockerfile`: a builder stage on the Go 1.27.5 image with BuildKit cache mounts for `/go/pkg/mod` and `/root/.cache/go-build`, `CGO_ENABLED=0`, `-trimpath` and `-ldflags="-s -w"`, then `gcr.io/distroless/static-debian13:nonroot` with `ENTRYPOINT ["/api"]`. Both base images are pinned by digest. There is no `HEALTHCHECK`: distroless has no shell, and the platform probes `/livez` and `/readyz`. Only the files the build needs enter the context.
- `deployments/compose.yaml` replaces `deployments/docker-compose.yaml`. It holds one `postgres` service whose host port and project name come from the worktree's environment. The healthcheck runs `pg_isready` over TCP.
- `scripts/env.sh` manages the per-worktree environment, adapted from fitness-app's. The project is `golang-base-project-<name>`, where `<name>` is `main` for the main checkout and the worktree's directory name otherwise. Every environment holds a slot that fixes its host ports. A slot whose ports are busy is skipped, because port 5432 is already taken on this machine. Commands: `up`, `down` (removes the volume and frees the slot), `urls`, `logs`, `ls`, and `run <command>`. `run` starts the environment if needed, loads `.env.development`, the slot's ports and the optional `.env`, then runs the command.
- The Makefile's `env-up`, `env-down` and `urls` call `env.sh`. `dev` runs the API under air through `env.sh run`, and `migrate` runs goose through `env.sh run`, so both start the environment on demand. `db-up` and `db-down` are removed.
- testcontainers-go with its PostgreSQL module. A shared helper in `test/postgres` starts the same PostgreSQL image as compose, applies the migrations with goose used as a library, and returns the connection settings as `configs.DB`, so suites open their pool with the real `database.NewPool`. Every suite starts its own container in `BeforeSuite` and removes it in `DeferCleanup`. Specs still truncate the tables they use before each spec.
- Migrations are embedded (`embed.FS` in `internal/adapters/database/migrations`), so the helper and any later migration binary read the same files.
- Every test moves next to the code it tests as an external `<pkg>_test` package with its suite file. The two database suites (pool and transaction) become one suite for the `database` package. Integration files start with `//go:build integration`. `make test-unit` runs without the tag and in parallel. `make test-integration` runs with it and needs only Docker. Ginkgo runs suites one after another; each suite's own container keeps them independent.
- `.mockery.yml` keeps generating into `test/mocks/`. `test/` holds `mocks/` and `postgres/` now, and `e2e/` later.
- CLAUDE.md, after PR #2 merges: running `make env-up` is the setup step after creating a worktree, and cleanup runs `scripts/env.sh down` before removing the worktree.

My calls, which the owner can override:

- Slots: slot `n` uses PostgreSQL `5432 + 10n` and API `8080 + 10n`. The main checkout starts looking at slot 0, and worktrees at slot 1.
- `make dev` replaces `make run`. Plain `go run` is no longer a separate target.
- air runs as a go.mod tool (`go tool air`), with `.air.toml` at the root as in fitness-app.
- The Dockerfile takes a `VERSION` build argument that `-ldflags -X` writes into `main.version`, and the "API listening" log line carries it. `make build` builds the image tagged with that version.
- The compose file drops `name: golang-base-project`: `env.sh` names the project, which also settles deferred minor M12.
- The integration guard on `DB_NAME` (`HaveSuffix("_test")`), `app_test`, `deployments/postgres/create-test-database.sh` and the `_test` export in the Makefile are removed: testcontainers makes them unnecessary.
- `env.sh` works with macOS's bash 3.2.

## Tests

- Every existing spec keeps passing after the move, with the same counts per behaviour.
- `test/postgres` is exercised by every integration suite. No suite reads `DB_*` from the environment.
- `env.sh` is verified by running it: `up` in two worktrees gives two projects on different ports; `urls` prints them; `down` removes the container, volume and slot; a busy port makes `up` take the next slot. The verification is recorded in the plan, and no unit tests are written for the script.
- The image builds, runs as a non-root user, and answers `/livez` when started with the development configuration against the worktree's database.
- Done means `make fmt`, `make lint`, `make test-unit`, `make test-integration`, `make build` and govulncheck pass, and `make generate` leaves no diff.

## Left to the builder

- `env.sh` internals beyond the commands and the slot rule above.
- The exact digests of the pinned base images, taken from the registry when the Dockerfile is written.
