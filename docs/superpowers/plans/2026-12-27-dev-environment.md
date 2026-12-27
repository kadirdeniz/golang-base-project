# Development Environment and Tests Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give every worktree its own on-demand Docker environment for dependencies, run the API on the host under air, build a production-only image, move tests next to the code, and run integration tests on testcontainers.

**Architecture:** `scripts/env.sh` owns the per-worktree environment (compose project, slot, ports) and wraps every command that needs it; the Makefile calls it. Integration tests never read the environment: a shared `test/postgres` helper starts a PostgreSQL container per suite and applies the embedded migrations. The Dockerfile only produces the production image.

**Tech Stack:** Go 1.27.5, Docker with BuildKit, Docker Compose, bash 3.2 (macOS), air, goose (CLI and library), testcontainers-go with its postgres module, Ginkgo v2, distroless.

**Spec:** `docs/superpowers/specs/2026-12-27-dev-environment-design.md`

## Global Constraints

- The existing conventions stay: read them in `docs/superpowers/plans/2026-12-27-create-todo.md` (Global Constraints) and fitness-app's rules (`git -C ~/code/fitness-app show main:.claude/rules/backend/<file>.md`, or the export `/private/tmp/claude-501/-Users-kadirdeniz-code-golang-base-project/860d7345-5505-4920-83fd-85eb3500c00d/scratchpad/fitness-main/.claude/rules/backend/`).
- No comments in code or configuration, except tool directives: `//go:build integration`, `//go:embed`, swag annotations, the wire build tag, the Makefile `## ` help lines, a Dockerfile parser directive if BuildKit needs one, and the bash shebang.
- Tests are external `<pkg>_test` packages next to the code. Every suite keeps its current `RunSpecs` name, except that the pool and transaction suites become one `"Database Suite"`.
- Integration test files, suite files included, start with `//go:build integration`, and their suites run with `Label("integration")` passed to `RunSpecs`.
- Mocks stay in `test/mocks/`; `.mockery.yml` is unchanged.
- PostgreSQL image `postgres:18-alpine` in both `deployments/compose.yaml` and `test/postgres`.
- Compose project names are `golang-base-project-<name>`: `main` for the main checkout, the lower-cased worktree directory name otherwise.
- Slot `n` uses PostgreSQL host port `5432 + 10n` and API port `8080 + 10n`; the main checkout starts at slot 0, worktrees at slot 1; slots go up to 9; a slot with any busy port is skipped.
- `env.sh` runs on macOS's bash 3.2: no associative arrays, no `${var,,}`, no `mapfile`.
- Never run Docker against any compose project other than `golang-base-project-*`, and never touch the container `deployments-postgres-1`.
- Ginkgo runs suites one after another, so integration suites run sequentially; each has its own container, which keeps them independent. (This replaces the spec's "in parallel across suites", which Ginkgo does not do.)
- Commits are Conventional Commits on `feature/dev-environment`, never amended, never pushed by the implementer.

## Review Focus

1. Two worktrees run `env.sh up` at the same moment: the lock gives them different slots (Task 3).
2. A slot file whose compose project no longer exists is reclaimed instead of being skipped forever (Task 3).
3. A developer's `.env` sets `DB_PORT` or `API_PORT`: the slot's ports still win, so a worktree never reaches another worktree's database (Task 3).
4. Integration tests run while a development environment is up: testcontainers maps random ports, so neither disturbs the other (Task 2).
5. The production image starts as a non-root user and answers `/livez` with only the development configuration and a reachable database (Task 4).

---

### Task 1: Unit tests next to the code

**Files:**
- Move (as `git mv`, keeping content): `test/unit/configs/*` → `configs/`; `test/unit/adapters/logger/*` → `internal/adapters/logger/`; `test/unit/core/entities/*` → `internal/core/entities/`; `test/unit/core/services/todo/*` → `internal/core/services/todo/`; `test/unit/adapters/http/{http_suite_test.go,server_test.go}` → `internal/adapters/http/`; `test/unit/adapters/http/middleware/*` → `internal/adapters/http/middleware/`; `test/unit/adapters/http/problem/*` → `internal/adapters/http/problem/`; `test/unit/adapters/http/todo/*` → `internal/adapters/http/todo/`
- Modify: `Makefile` (`test-unit`)

**Interfaces:**
- Produces: `make test-unit` running `go tool ginkgo -r -p --randomize-all --race --fail-on-pending --keep-going ./...` without build tags.

- [ ] **Step 1: Record the baseline**

Run: `make test-unit 2>&1 | grep -E "Suite.* - [0-9]+/[0-9]+ specs"`
Expected: the eight unit suites with their counts (HTTP Server 17, HTTP Middleware 25, HTTP Problem 9 or more, HTTP Todo 19, Adapters Logger 5, Configs Load 51, Core Entities 3, Core Todo 2). Keep the list.

- [ ] **Step 2: Move the files and keep them external packages**

`git mv` each file. Package clauses stay `<pkg>_test`; fix only what the move breaks (none expected, since imports are module paths). Remove the empty `test/unit/` tree.

- [ ] **Step 3: Point `test-unit` at `./...`**

- [ ] **Step 4: Verify**

Run: `make test-unit 2>&1 | grep -E "Suite.* - [0-9]+/[0-9]+ specs" && make lint`
Expected: the same suites with the same counts as Step 1; lint 0 issues.

- [ ] **Step 5: Commit**

```bash
git add -A configs internal test Makefile
git commit -m "test: move the unit specs next to the code"
```

---

### Task 2: Integration tests on testcontainers

**Files:**
- Create: `internal/adapters/database/migrations/migrations.go`, `test/postgres/postgres.go`
- Move: `test/integration/adapters/database/todo/*` → `internal/adapters/database/todo/`; `test/integration/adapters/database/pool/pool_test.go` and `.../transaction/transaction_test.go` → `internal/adapters/database/`, with one new `internal/adapters/database/database_suite_test.go` replacing the two suite files
- Modify: `Makefile` (`test-integration`, `test`), `go.mod`, `go.sum`

**Interfaces:**
- Produces:
  - `migrations.FS embed.FS` (package `migrations`, `//go:embed *.sql`).
  - `postgres.Start(ctx context.Context) (configs.DB, func(), error)` in `test/postgres`: runs `postgres:18-alpine` through testcontainers-go's postgres module with database, user and password `app`, waits until it accepts connections, applies `migrations.FS` with a goose `Provider` over a `database/sql` handle from pgx's `stdlib`, and returns `configs.DB{Host, Port: <mapped port>, User: "app", Password: "app", Name: "app", SSLMode: "disable", MaxConns: 10, StatementTimeout: 15 * time.Second}` and a cleanup that terminates the container.
  - `make test-integration` running `go tool ginkgo -r --tags integration --label-filter integration --randomize-all --race --fail-on-pending --keep-going ./...`; `make test` running `test-unit` then `test-integration`.

- [ ] **Step 1: Write `test/postgres` and the embed package**

Add `github.com/testcontainers/testcontainers-go` and its `modules/postgres`, and `github.com/pressly/goose/v3` as a library dependency, at their latest releases. Alias the testcontainers module `tcpostgres` inside package `postgres`.

- [ ] **Step 2: Move the integration specs and rewire their suites**

Each integration file starts with `//go:build integration`. Each suite calls `RunSpecs(t, "<name>", Label("integration"))` and, in `BeforeSuite`, `cfg, stop, err := postgres.Start(ctx)`, `DeferCleanup(stop)`, then `database.NewPool(ctx, cfg)` as today. The `configs.Load()` call and the `HaveSuffix("_test")` guard are removed. Specs keep `Serial` and their `TRUNCATE ... CASCADE`. The database package's suite holds the pool and transaction specs (including the probe table set-up). Remove the empty `test/integration/` tree.

- [ ] **Step 3: Switch the Makefile targets**

`test-integration` as in Interfaces; drop the `DB_NAME := $(DB_NAME)_test` export.

- [ ] **Step 4: Verify isolation from any environment**

Run: `env -u DB_HOST -u DB_PORT -u DB_NAME make test-integration` with no compose project of this repo running, then again with the old `golang-base-project` stack up.
Expected both times: Database Suite 7/7 (pool 3, transaction 4) and Database Todo Suite 4/4 pass, `docker ps` shows the testcontainers containers only while the suites run, and `make test-unit` still shows no integration suite.

- [ ] **Step 5: Commit**

```bash
git add -A internal test Makefile go.mod go.sum
git commit -m "test: run the integration specs on testcontainers"
```

---

### Task 3: Per-worktree environment

**Files:**
- Create: `scripts/env.sh` (executable), `deployments/compose.yaml`, `.air.toml`
- Delete: `deployments/docker-compose.yaml`, `deployments/postgres/create-test-database.sh`
- Modify: `Makefile`, `.env.development`, `go.mod`, `go.sum`

**Interfaces:**
- Produces:
  - `scripts/env.sh up | down | urls | logs [service] | ls | run <command...>`.
    - `up`: takes the lock, reclaims slot files whose project has no containers, keeps this checkout's slot or allocates the first free one per the slot rule, writes the project name to `<git common dir>/env-slots/<slot>`, exports `DB_PORT` and `API_PORT`, runs `docker compose -p <project> --env-file .env.development -f deployments/compose.yaml up -d --wait`, releases the lock, prints `urls`.
    - `down`: `docker compose ... down --volumes --remove-orphans`, then deletes the slot file.
    - `urls`: `API: http://localhost:<api>/api/v1`, `Swagger: http://localhost:<api>/swagger`, `Postgres: localhost:<db>`, or a line saying the environment is not running.
    - `run`: runs `up` when the project's `postgres` is not running, loads `.env.development` then the optional `.env` with `set -a`, then exports the slot's `DB_PORT` and `API_PORT` last, and `exec`s the command.
  - Makefile targets: `env-up` (`scripts/env.sh up`), `env-down` (`scripts/env.sh down`), `urls`, `dev` (`scripts/env.sh run go tool air`), `migrate` (`scripts/env.sh run` with goose against `postgres://$DB_USER:$DB_PASSWORD@$DB_HOST:$DB_PORT/$DB_NAME?sslmode=$DB_SSL_MODE`, the `$` escaped for make); `db-up`, `db-down` and `run` are removed; the top-level `include .env.development` / `-include .env` / `export` lines are removed, since nothing else needs them.
  - `deployments/compose.yaml`: fitness-app's `postgres` service shape, `postgres:18-alpine`, `${DB_USER:?}`/`${DB_PASSWORD:?}`/`${DB_NAME:?}`, port `"${DB_PORT:?}:5432"`, volume `postgres-data:/var/lib/postgresql`, healthcheck `pg_isready -h 127.0.0.1 -U ${DB_USER:?} -d ${DB_NAME:?}`; no top-level `name`, no init scripts.
  - `.env.development`: `DB_PORT=5432` and `API_PORT=8080` (the slot-0 defaults that `env.sh` overrides); every other value unchanged.
  - air as a go.mod tool (`go get -tool github.com/air-verse/air`); `.air.toml` is fitness-app's.

- [ ] **Step 1: Write `env.sh`, the compose file, `.air.toml` and the Makefile changes**

Adapt fitness-app's `scripts/env.sh` (read it from the export) to the commands above; drop its test, e2e and service-specific branches.

- [ ] **Step 2: Verify one environment**

Run: `make env-up && make urls && make migrate && make dev` (background), then `curl -s -o /dev/null -w '%{http_code}' localhost:<api>/livez` and a `POST /api/v1/todos`, then stop air.
Expected: the project is `golang-base-project-dev-environment` on the first free slot from 1 (5432 is busy on this machine, so the slot's ports are free ones), `/livez` 200, the POST 201, and air restarts the API when a Go file is touched.

- [ ] **Step 3: Verify the Review Focus cases**

- Two environments: create a scratch worktree (`git worktree add .claude/worktrees/env-check -b env-check HEAD`), run `scripts/env.sh up` in it and in this worktree at the same time (`&` both, then `wait`); `scripts/env.sh ls` shows two projects on different slots and ports.
- Reclaim: `docker compose -p golang-base-project-env-check -f deployments/compose.yaml down --volumes` without `env.sh`, then `scripts/env.sh up` here: the `env-check` slot file is gone, and this checkout keeps its slot.
- `.env` override: with `printf 'DB_PORT=1\nAPI_PORT=1\n' > .env`, `scripts/env.sh run printenv DB_PORT API_PORT` prints the slot's ports; delete that `.env` afterwards.
- Clean up: `scripts/env.sh down` in the scratch worktree if still up, `git worktree remove .claude/worktrees/env-check`, `git branch -D env-check`.

- [ ] **Step 4: Commit**

```bash
git add -A scripts deployments .air.toml Makefile .env.development go.mod go.sum
git commit -m "feat(api): give every worktree its own environment"
```

---

### Task 4: Production image

**Files:**
- Create: `build/package/api/Dockerfile`, `build/package/api/Dockerfile.dockerignore`
- Modify: `cmd/api/main.go`, `Makefile` (`build`)

**Interfaces:**
- Produces:
  - `var version = "dev"` in `cmd/api/main.go`; the `"API listening"` line logs `"version", version`.
  - Dockerfile: builder `golang:1.27.5-alpine` pinned by digest, `go mod download` in its own layer, BuildKit cache mounts for `/go/pkg/mod` and `/root/.cache/go-build`, `CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/api ./cmd/api` with `ARG VERSION=dev`; runtime `gcr.io/distroless/static-debian13:nonroot` pinned by digest, `COPY --from=builder /out/api /api`, `ENTRYPOINT ["/api"]`; no `HEALTHCHECK`. Look up both digests with `docker buildx imagetools inspect`.
  - `Dockerfile.dockerignore`: allowlist `*` then `!go.mod`, `!go.sum`, `!api`, `!cmd`, `!configs`, `!internal`, `!pkg`, and `**/*_test.go` excluded.
  - Makefile `build`: `docker build -f build/package/api/Dockerfile --build-arg VERSION=$(VERSION) -t golang-base-project-api:$(VERSION) .` with `VERSION ?= $(shell git describe --tags --always --dirty)`.

- [ ] **Step 1: Write the Dockerfile, the ignore file, the version variable and the target**

- [ ] **Step 2: Verify the image**

Run: `make build`, then `docker image inspect golang-base-project-api:<version> --format '{{.Config.User}}'`, then run it with `--env-file .env.development -e DB_HOST=host.docker.internal -e DB_PORT=<slot db port> -p <free port>:8080` and `curl` `/livez`.
Expected: the user is `nonroot` (or `65532`); `/livez` answers 200; the container log's `API listening` line carries the version; the image is a few tens of MB at most (`docker image ls`).

- [ ] **Step 3: Commit**

```bash
git add build cmd/api/main.go Makefile
git commit -m "feat(api): build the production image"
```

---

### Task 5: Worktree rules and the full gate

**Files:**
- Modify: `CLAUDE.md` (arrives from `dev` once PR #2 is merged)

- [ ] **Step 1: Bring in `dev`**

Run: `git fetch origin && git merge --no-edit origin/dev`. Expected: `CLAUDE.md` exists with the Worktrees section. If it does not, PR #2 is not merged: stop and report.

- [ ] **Step 2: Add the environment to the worktree rules**

Two changes in CLAUDE.md's Worktrees section: after the first bullet, add that creating a worktree is followed by `make env-up` in it, which starts its environment and prints its addresses; in the cleanup bullet, the order becomes: run `scripts/env.sh down` in the worktree, remove the worktree, then delete its local branch.

- [ ] **Step 3: Stop the first slice's stack**

Run: `docker compose -p golang-base-project -f deployments/compose.yaml --env-file .env.development stop`. It keeps its volume; report its name (`golang-base-project_postgres-data`) so the owner can remove it.

- [ ] **Step 4: Run the full gate**

Run: `make fmt && make lint && make test && make build && make generate && git status --porcelain && go run golang.org/x/vuln/cmd/govulncheck@latest ./...`
Expected: lint 0 issues, every suite passes, the image builds, `git status --porcelain` prints nothing, govulncheck finds nothing.

- [ ] **Step 5: Commit**

```bash
git add CLAUDE.md
git commit -m "docs: start and stop the worktree environment in the worktree rules"
```
