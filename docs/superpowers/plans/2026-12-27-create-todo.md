# Create Todo Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lay the backend foundation of the reference project through one endpoint, `POST /api/v1/todos`, built through every layer with tests.

**Architecture:** golang-standards/project-layout with hexagonal architecture, copied from fitness-app's `main` branch: `cmd/api` wires a Fiber v3 server with Wire; `internal/core` holds the entity, port and use case; `internal/adapters` holds the pgx repository, the HTTP handler and the problem+json mapper. PostgreSQL runs in Docker Compose; the API and the tests run on the host.

**Tech Stack:** Go 1.27.3, Fiber v3, pgx v5, goose, Wire, swag v2 (OpenAPI 3.1), go-playground/validator, zap, caarlos0/env, Ginkgo v2 + Gomega, mockery v3 (matryer), golangci-lint v2, PostgreSQL 18.

**Spec:** `docs/superpowers/specs/2026-12-27-create-todo-design.md`

## Global Constraints

- Module `github.com/kadirdeniz/golang-base-project`, `go 1.27.3`.
- The conventions are fitness-app's backend rules. Read them with `git -C ~/code/fitness-app show main:.claude/rules/backend/<file>.md` (`core.md`, `database.md`, `go.md`, `http.md`, `migrations.md`, `testing.md`, `wiring.md`) and the example files they name (`git -C ~/code/fitness-app show main:<path>`). Follow them except where this plan says otherwise.
- One file per use case: `service.go` holds `Service` and `NewService`; `create.go` holds `CreateInput` and `Create`. No `input.go`. Tests mirror it (`create_test.go`).
- No comments in code or configuration, except what a tool needs: swag annotations, the `//go:build wireinject` tag, and the `## ` help descriptions in the Makefile.
- Imports: standard library, third party, then `github.com/kadirdeniz/golang-base-project/...`. In an adapter named like a core service, alias the core package `coretodo`; in `cmd/api/wire.go` alias adapters `tododb` and `httptodo`.
- Logs: sentence-case messages, camelCase keys (`requestId`).
- Errors are logged once. The problem mapper logs one `Error` line for every 5xx it writes; the request log logs every request at `Info` without the error text; services and repositories never log.
- Every error answer is `application/problem+json` and carries `requestId`, the value of the `X-Request-ID` response header.
- Unknown request body members are rejected with 422 and the code `unknown`. Handlers bind with `c.Bind().WithoutAutoHandling().Body(&req)`, so the problem mapper sees every bind error. This replaces fitness-app's `WithAutoHandling`, which turns every decode error into a plain 400 and loses which member failed.
- The request body limit is 1 MiB.
- Databases `app` (development) and `app_test` (integration tests) with user and password `app`.
- pgx at v5.14.1 or later. All other dependencies at their latest release when added.
- golangci-lint `v2.15.0` and mockery `v3.9.1` as pinned binaries under `bin/` (the Makefile installs them, as in fitness-app). wire, swag, goose and ginkgo through the go.mod `tool` directive.
- Commits are Conventional Commits with the `api` scope where it applies, on `feature/create-todo`, each ending with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. A client sends a member the request does not define, such as `id` or `completed`: the request is rejected with 422, the code `unknown` and a pointer to that member, and never reaches the service (Task 7).
2. A title of 200 Turkish characters (`ğ` × 200) is accepted, because the limit counts characters, not bytes; 201 characters are rejected (Task 7).
3. A body over the 1 MiB limit is answered with 413 and never reaches the service. A 2 MiB body pins that the limit is below Fiber's 4 MiB default (Task 7).
4. A body that is not `application/json` is rejected with a 4xx and never reaches the service (Task 7).
5. A query that outlives the request deadline returns an error matching `context.DeadlineExceeded` from pgx, so the mapper answers 503 instead of 500 (Task 5 pins the pgx side, Task 7 the HTTP side).

---

### Task 1: Tooling and the database container

**Files:**
- Create: `go.mod`, `Makefile`, `.env.development`, `.golangci.yml`, `deployments/docker-compose.yaml`, `deployments/postgres/create-test-database.sh`
- Modify: `.gitignore`

**Interfaces:**
- Produces: Make targets `help`, `db-up`, `db-down`, `migrate`, `migration`, `run`, `generate`, `lint`, `fmt`, `test`, `test-unit`, `test-integration`; the variables `$(GOLANGCI_LINT)` and `$(MOCKERY)` with the paths `bin/golangci-lint-v2.15.0/golangci-lint` and `bin/mockery-v3.9.1/mockery`.

- [ ] **Step 1: Create `go.mod` and add the tools**

Run: `go mod init github.com/kadirdeniz/golang-base-project && go mod edit -go=1.27.3 && go get -tool github.com/google/wire/cmd/wire github.com/swaggo/swag/v2/cmd/swag github.com/pressly/goose/v3/cmd/goose github.com/onsi/ginkgo/v2/ginkgo`
Expected: `go.mod` has a `tool` block with the four commands, and `go tool goose -version` prints a version.

- [ ] **Step 2: Write `.env.development`**

Exact values:

```
API_PORT=8080
API_SWAGGER_ENABLED=true
API_READ_TIMEOUT=10s
API_WRITE_TIMEOUT=10s
API_IDLE_TIMEOUT=120s
API_REQUEST_TIMEOUT=5s

DB_HOST=localhost
DB_PORT=5432
DB_USER=app
DB_PASSWORD=app
DB_NAME=app
DB_SSL_MODE=disable
DB_MAX_CONNS=10
DB_STATEMENT_TIMEOUT=15s

LOG_LEVEL=debug
LOG_FORMAT=console

TZ=UTC
```

- [ ] **Step 3: Write the compose file and the init script**

`deployments/docker-compose.yaml`: one `postgres` service, image `postgres:18-alpine`, `POSTGRES_USER`/`POSTGRES_PASSWORD`/`POSTGRES_DB` from `${DB_USER:?}`/`${DB_PASSWORD:?}`/`${DB_NAME:?}`, port `"${DB_PORT:?}:5432"`, named volume `postgres-data:/var/lib/postgresql`, `./postgres:/docker-entrypoint-initdb.d:ro`, and fitness-app's `pg_isready` healthcheck. `deployments/postgres/create-test-database.sh` runs `psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB"` with `CREATE DATABASE "${POSTGRES_DB}_test" OWNER "$POSTGRES_USER"`, under `set -eu`.

- [ ] **Step 4: Write the Makefile**

`include .env.development`, `-include .env`, `export`. `COMPOSE = docker compose --env-file .env.development -f deployments/docker-compose.yaml`. Each target has a `## ` description that `help` prints (fitness-app's awk line). Behaviour:
- `db-up`: `$(COMPOSE) up -d --wait`. `db-down`: `$(COMPOSE) down`.
- `migrate`: `go tool goose -dir internal/adapters/database/migrations postgres "<dsn>" up` for `$(DB_NAME)` and then `$(DB_NAME)_test`, with the DSN built from the `DB_*` variables.
- `migration`: `go tool goose -dir internal/adapters/database/migrations create $(name) sql`.
- `run`: `go run ./cmd/api`.
- `generate`: `go tool swag init --v3.1 -d internal/adapters/http -g server.go -o api`, `go tool wire gen ./cmd/...`, `$(MOCKERY)`.
- `lint`: `go tool wire diff ./cmd/...`, `$(GOLANGCI_LINT) run`. `fmt`: `$(GOLANGCI_LINT) fmt`.
- `test`: `test-unit` then `test-integration`.
- `test-unit`: `go tool ginkgo -r -p --randomize-all --race --fail-on-pending --keep-going ./test/unit`.
- `test-integration`: the same flags without `-p`, on `./test/integration`, with `DB_NAME=$(DB_NAME)_test` exported for that target only.
- The `$(GOLANGCI_LINT)` and `$(MOCKERY)` install rules are fitness-app's.

- [ ] **Step 5: Copy fitness-app's `.golangci.yml` and update `.gitignore`**

`.golangci.yml` as in fitness-app with `module-path` and `local-prefixes` set to `github.com/kadirdeniz/golang-base-project`. Append to `.gitignore`: `/bin/`, `/tmp/`, `.env`, `/.claude/settings.local.json`, `/.claude/worktrees/`.

- [ ] **Step 6: Verify the database container**

Run: `make db-up && docker compose --env-file .env.development -f deployments/docker-compose.yaml exec postgres psql -U app -d app -Atc "SELECT datname FROM pg_database WHERE datname LIKE 'app%' ORDER BY 1"`
Expected: two lines, `app` and `app_test`. Then `make help` lists every target with its description.

- [ ] **Step 7: Commit**

```bash
git add go.mod go.sum Makefile .env.development .golangci.yml .gitignore deployments
git commit -m "chore: add the tooling and the PostgreSQL container"
```

---

### Task 2: Configuration and logger

**Files:**
- Create: `configs/config.go`, `internal/adapters/logger/logger.go`
- Test: `test/unit/configs/configs_suite_test.go`, `test/unit/configs/config_test.go`, `test/unit/adapters/logger/logger_suite_test.go`, `test/unit/adapters/logger/logger_test.go`

**Interfaces:**
- Produces:
  - `configs.Config{API API; DB DB; Log Log}` with prefixes `API_`, `DB_`, `LOG_`.
  - `configs.API{Port uint16; SwaggerEnabled bool; ReadTimeout, WriteTimeout, IdleTimeout, RequestTimeout time.Duration}`.
  - `configs.DB{Host string; Port uint16; User, Password, Name, SSLMode string; MaxConns int32; StatementTimeout time.Duration}`.
  - `configs.Log{Level zapcore.Level; Format string}`.
  - `configs.Load() (Config, error)`.
  - `logger.New(cfg configs.Log) (*Logger, func(), error)` with `Info`, `Error` and `Fatal(ctx context.Context, msg string, args ...any)`.

- [ ] **Step 1: Write the failing config specs**

```go
It("loads every variable", func() {
	setValidEnv()
	cfg, err := configs.Load()
	Expect(err).NotTo(HaveOccurred())
	Expect(cfg.API.RequestTimeout).To(Equal(5 * time.Second))
	Expect(cfg.DB.MaxConns).To(Equal(int32(10)))
	Expect(cfg.DB.StatementTimeout).To(Equal(15 * time.Second))
	Expect(cfg.Log.Level).To(Equal(zapcore.DebugLevel))
})

DescribeTable("a missing required variable fails", func(name string) {
	setValidEnv()
	GinkgoT().Setenv(name, "")
	_, err := configs.Load()
	Expect(err).To(MatchError(ContainSubstring(name)))
}, Entry(nil, "API_REQUEST_TIMEOUT"), Entry(nil, "DB_STATEMENT_TIMEOUT"), Entry(nil, "DB_NAME"))
```

`setValidEnv` sets every variable from `.env.development` with `GinkgoT().Setenv`.

- [ ] **Step 2: Run and see it fail**

Run: `go tool ginkgo ./test/unit/configs`
Expected: FAIL to compile, `configs` has no `Load`.

- [ ] **Step 3: Implement `configs/config.go`**

caarlos0/env `env.ParseAs[Config]()`; every variable `required,notEmpty`, as in fitness-app.

- [ ] **Step 4: Write the logger spec, then implement `logger.New`**

The spec builds a logger from `configs.Log{Level: zapcore.InfoLevel, Format: "json"}` and asserts `New` succeeds and the cleanup runs without panicking. `New` is fitness-app's without `Debug`, `Warn` and `Slog`.

- [ ] **Step 5: Run the suites**

Run: `go tool ginkgo -r ./test/unit/configs ./test/unit/adapters/logger`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add configs internal/adapters/logger test/unit
git commit -m "feat(api): add the configuration and the logger"
```

---

### Task 3: Todo domain and the create use case

**Files:**
- Create: `internal/core/entities/todo.go`, `internal/core/ports/todo.go`, `internal/core/services/todo/service.go`, `internal/core/services/todo/create.go`, `.mockery.yml`, `test/mocks/core/ports/mocks.go` (generated)
- Test: `test/unit/core/entities/entities_suite_test.go`, `test/unit/core/entities/todo_test.go`, `test/unit/core/services/todo/todo_suite_test.go`, `test/unit/core/services/todo/create_test.go`

**Interfaces:**
- Produces:
  - `entities.Todo{ID, Title string; CompletedAt, CreatedAt, UpdatedAt time.Time}`; `entities.NewTodo() Todo` (UUID v7 id); `(Todo) WithTitle(title string) Todo` (trims spaces); `(Todo) Completed() bool`.
  - `ports.TodoRepository{ Create(ctx context.Context, t entities.Todo) (entities.Todo, error) }`, where the returned value carries the database's timestamps.
  - `todo.NewService(todos ports.TodoRepository) *Service`; `todo.CreateInput{Title string}`; `(*Service) Create(ctx context.Context, input CreateInput) (entities.Todo, error)`.
  - Mock `portsmocks.TodoRepository` with `CreateFunc`.

- [ ] **Step 1: Write the failing entity specs**

```go
Describe("NewTodo", func() {
	It("has a UUID v7 id and is open", func() {
		t := entities.NewTodo()
		id, err := uuid.Parse(t.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(id.Version()).To(Equal(uuid.Version(7)))
		Expect(t.Completed()).To(BeFalse())
	})
})
Describe("WithTitle", func() {
	It("trims surrounding spaces", func() {
		Expect(entities.NewTodo().WithTitle("  Buy milk \n").Title).To(Equal("Buy milk"))
	})
})
Describe("Completed", func() {
	It("is true once CompletedAt is set", func() {
		t := entities.NewTodo()
		t.CompletedAt = time.Now()
		Expect(t.Completed()).To(BeTrue())
	})
})
```

- [ ] **Step 2: Run and see it fail, then implement `todo.go`**

Run: `go tool ginkgo ./test/unit/core/entities` → FAIL to compile; implement per `core.md`; rerun → PASS.

- [ ] **Step 3: Add the port, `.mockery.yml` and generate the mock**

`.mockery.yml` is fitness-app's header with `github.com/kadirdeniz/golang-base-project/internal/core/ports: interfaces: TodoRepository:`. Run: `make bin/mockery-v3.9.1/mockery && bin/mockery-v3.9.1/mockery`. Expected: `test/mocks/core/ports/mocks.go`, package `portsmocks`.

- [ ] **Step 4: Write the failing use case specs**

```go
Describe("Create", func() {
	It("stores a new open todo with the trimmed title and returns what the repository stored", func(ctx SpecContext) {
		stored := entities.Todo{ID: "stored-id", Title: "Buy milk", CreatedAt: now, UpdatedAt: now}
		todos.CreateFunc = func(context.Context, entities.Todo) (entities.Todo, error) { return stored, nil }

		got, err := service.Create(ctx, todo.CreateInput{Title: "  Buy milk "})

		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(stored))
		Expect(todos.CreateCalls()).To(HaveExactElements(HaveField("T", And(
			HaveField("Title", "Buy milk"),
			HaveField("ID", Not(BeEmpty())),
			HaveField("CompletedAt", BeZero()),
		))))
	})

	It("returns a repository error unchanged", func(ctx SpecContext) {
		errDB := errors.New("db down")
		todos.CreateFunc = func(context.Context, entities.Todo) (entities.Todo, error) { return entities.Todo{}, errDB }

		_, err := service.Create(ctx, todo.CreateInput{Title: "Buy milk"})

		Expect(err).To(BeIdenticalTo(errDB))
	})
})
```

The call field name (`T`) follows the port's parameter name; adjust if mockery names it differently.

- [ ] **Step 5: Run and see it fail, then implement `service.go` and `create.go`**

Run: `go tool ginkgo ./test/unit/core/services/todo` → FAIL; implement; rerun → PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/core .mockery.yml test/mocks test/unit/core
git commit -m "feat(api): add the todo entity and the create use case"
```

---

### Task 4: Database pool and transactions

**Files:**
- Create: `internal/adapters/database/pool.go`, `internal/adapters/database/transaction.go`
- Test: `test/integration/adapters/database/pool/pool_suite_test.go`, `test/integration/adapters/database/pool/pool_test.go`, `test/integration/adapters/database/transaction/transaction_suite_test.go`, `test/integration/adapters/database/transaction/transaction_test.go`

**Interfaces:**
- Consumes: `configs.DB`.
- Produces: `database.NewPool(ctx context.Context, cfg configs.DB) (*pgxpool.Pool, func(), error)`; `database.Executor`; `database.Transactor` with `NewTransactor(pool *pgxpool.Pool) *Transactor` and `WithinTx(ctx context.Context, fn func(ctx context.Context) error) error`; `database.TxFromContext(ctx) (pgx.Tx, bool)`; `database.Conn(ctx context.Context, pool *pgxpool.Pool) Executor`. `transaction.go` is fitness-app's file unchanged apart from the module path.

- [ ] **Step 1: Write the failing pool specs**

```go
It("sets the server-side timeouts on every connection", func(ctx SpecContext) {
	var statement, idle string
	Expect(pool.QueryRow(ctx, "SHOW statement_timeout").Scan(&statement)).To(Succeed())
	Expect(pool.QueryRow(ctx, "SHOW idle_in_transaction_session_timeout").Scan(&idle)).To(Succeed())
	Expect(statement).To(Equal("15s"))
	Expect(idle).To(Equal("1min"))
})

It("caps the pool at DB_MAX_CONNS", func() {
	Expect(pool.Config().MaxConns).To(Equal(int32(10)))
})
```

The suite's `BeforeSuite` loads `configs.Load()` and opens `database.NewPool`, as in fitness-app.

- [ ] **Step 2: Run and see it fail**

Run: `make db-up && make test-integration`
Expected: FAIL to compile, no `database.NewPool`.

- [ ] **Step 3: Implement `NewPool`**

Build the URL as fitness-app does, then `pgxpool.ParseConfig`, set `MaxConns` from config, set `ConnConfig.RuntimeParams["statement_timeout"]` to the config value in milliseconds (`strconv.FormatInt(d.Milliseconds(), 10)`, because Postgres does not parse Go's `1m0s`), and `idle_in_transaction_session_timeout` to `"60000"`. Open with `pgxpool.NewWithConfig`.

- [ ] **Step 4: Write the transaction specs, then add `transaction.go`**

The suite creates its own table in `BeforeSuite` (`CREATE TABLE IF NOT EXISTS transaction_probe (id int PRIMARY KEY)`) and drops it in `DeferCleanup`. Specs, `Serial`, truncating the table before each:
- `WithinTx` commits when `fn` returns nil: the row inserted through `database.Conn(ctx, pool)` inside `fn` is visible afterwards.
- `WithinTx` rolls back when `fn` returns an error, and returns that error (`MatchError(errFail)`).
- A nested `WithinTx` joins the outer transaction: an outer failure after a successful inner call leaves no rows.
- `database.Conn` returns the transaction inside `WithinTx` (`TxFromContext` reports true) and the pool outside it.

- [ ] **Step 5: Run the integration suites**

Run: `make test-integration`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/adapters/database test/integration
git commit -m "feat(api): add the database pool and transactions"
```

---

### Task 5: Todo persistence

**Files:**
- Create: `internal/adapters/database/migrations/<timestamp>_create_todos.sql` (through `make migration name=create_todos`), `internal/adapters/database/todo/schema.go`, `internal/adapters/database/todo/mapper.go`, `internal/adapters/database/todo/repository.go`
- Test: `test/integration/adapters/database/todo/todo_suite_test.go`, `test/integration/adapters/database/todo/repository_test.go`

**Interfaces:**
- Consumes: `entities.Todo`, `ports.TodoRepository`, `database.Conn`.
- Produces: `tododb.NewRepository(pool *pgxpool.Pool) *Repository` implementing `ports.TodoRepository`.

- [ ] **Step 1: Create the migration**

Run: `mkdir -p internal/adapters/database/migrations && make migration name=create_todos`. Contents:

```sql
-- +goose Up
CREATE TABLE todos (
    id           uuid        PRIMARY KEY,
    title        text        NOT NULL,
    completed_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE todos;
```

Run: `make migrate`. Expected: both databases report the migration applied.

- [ ] **Step 2: Write the failing repository specs**

```go
It("stores an open todo and returns the database timestamps", func(ctx SpecContext) {
	t := entities.NewTodo().WithTitle("Buy milk")

	got, err := repo.Create(ctx, t)

	Expect(err).NotTo(HaveOccurred())
	Expect(got.ID).To(Equal(t.ID))
	Expect(got.Title).To(Equal("Buy milk"))
	Expect(got.CompletedAt).To(BeZero())
	Expect(got.CreatedAt).To(BeTemporally("~", time.Now(), time.Second))
	Expect(got.UpdatedAt).To(Equal(got.CreatedAt))

	var completedAt *time.Time
	Expect(pool.QueryRow(ctx, "SELECT completed_at FROM todos WHERE id = $1", t.ID).Scan(&completedAt)).To(Succeed())
	Expect(completedAt).To(BeNil())
})

It("stores the completion time of a completed todo", func(ctx SpecContext) {
	t := entities.NewTodo().WithTitle("Buy milk")
	t.CompletedAt = time.Now().UTC().Truncate(time.Microsecond)

	got, err := repo.Create(ctx, t)

	Expect(err).NotTo(HaveOccurred())
	Expect(got.CompletedAt).To(BeTemporally("~", t.CompletedAt, time.Microsecond))
})

It("returns an error matching context.DeadlineExceeded when the deadline has passed", func(ctx SpecContext) {
	expired, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
	defer cancel()

	_, err := repo.Create(expired, entities.NewTodo().WithTitle("Buy milk"))

	Expect(err).To(MatchError(context.DeadlineExceeded))
})
```

`Describe("Repository", Serial, ...)` truncates `todos` in `BeforeEach`.

- [ ] **Step 3: Run and see it fail, then implement the repository**

Run: `make test-integration` → FAIL. `Create` runs one `INSERT ... RETURNING id, title, completed_at, created_at, updated_at` on `database.Conn(ctx, r.pool)`, passes a nil `*time.Time` for a zero `CompletedAt`, and collects with `pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[schema])` into `toDomain`. If the deadline spec fails because pgx returns an error that does not unwrap to `context.DeadlineExceeded`, wrap it with `fmt.Errorf("insert todo: %w", err)` only after confirming the chain with `errors.Is`; do not translate it into a new sentinel. Rerun → PASS.

- [ ] **Step 4: Commit**

```bash
git add internal/adapters/database test/integration
git commit -m "feat(api): store todos in PostgreSQL"
```

---

### Task 6: HTTP foundation

**Files:**
- Create: `pkg/validation/validation.go`, `internal/adapters/http/problem/problem.go`, `internal/adapters/http/middleware/logger.go`, `internal/adapters/http/middleware/recover.go`, `internal/adapters/http/middleware/requestlog.go`, `internal/adapters/http/middleware/securityheaders.go`, `internal/adapters/http/middleware/timeout.go`, `internal/adapters/http/server.go`, `api/` (generated)
- Modify: `.mockery.yml`
- Test: `test/unit/adapters/http/problem/*`, `test/unit/adapters/http/middleware/*`, `test/unit/adapters/http/http_suite_test.go`, `test/unit/adapters/http/server_test.go`

**Interfaces:**
- Consumes: `configs.Config`.
- Produces:
  - `validation.New() *Validator` with `Validate(out any) error` returning `validation.Errors` (`[]FieldError{Path []string; Code string}`). Codes: `required` and `notblank` → `required`, `max` → `too_long`, anything else → `invalid`. Only the `notblank` custom validation is registered.
  - `problem.Details{Type, Title string; Status int; RequestID string; Errors []FieldError}` with the JSON names `type`, `title`, `status`, `requestId`, `errors` (`omitempty` only on `errors`), `problem.FieldError{Pointer, Code string}`, `problem.Logger{Error(ctx, msg, args...)}`, `problem.NewErrorHandler(logger Logger) fiber.ErrorHandler`.
  - `middleware.Logger{Info; Error}`, `middleware.Recover(logger Logger) fiber.Handler`, `middleware.RequestLog(logger Logger) fiber.Handler`, `middleware.SecurityHeaders() fiber.Handler`, `middleware.RequestTimeout(timeout time.Duration) fiber.Handler`.
  - `http.Router{Register(router fiber.Router)}`, `http.Pinger{Ping(ctx) error}`, `http.Logger{Info; Error}`, `http.NewServer(cfg configs.Config, logger Logger, db Pinger, routers ...Router) *fiber.App`.
  - Mocks: `httpmocks.Logger`, `middlewaremocks.Logger`, `problemmocks.Logger`.

- [ ] **Step 1: Write the failing problem mapper specs**

Each spec calls the handler through a tiny Fiber app with `requestid.New()`, whose route returns the error under test. Requests carry `X-Request-ID: test-request-id`, so every body below has `"requestId":"test-request-id"` after `status`, and every answer has `Content-Type: application/problem+json`:
- `validation.Errors{{Path: []string{"title"}, Code: "too_long"}}` → 422, `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/title","code":"too_long"}]}`. A path segment with `/` or `~` is escaped (`#/a~1b`, `#/a~0b`).
- `&fiber.BindError{Source: "body", Err: &json.SemanticError{JSONPointer: "/id", Err: json.ErrUnknownName}}` (`encoding/json/v2`) → 422, the validation-error body with `"errors":[{"pointer":"#/id","code":"unknown"}]`.
- `&fiber.BindError{Source: "body", Err: errors.New("unexpected end of JSON input")}` → 400, `{"type":"/problems/malformed-body","title":"The request body is not valid JSON.","status":400,"requestId":"test-request-id"}`.
- `fmt.Errorf("query: %w", context.DeadlineExceeded)` → 503, `{"type":"/problems/request-timeout","title":"The request took too long.","status":503,"requestId":"test-request-id"}`, and `logger.ErrorCalls()` has exactly one call whose args contain `"requestId"`.
- `errors.New("secret detail")` → 500, `{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"test-request-id"}`, and one `Error` call.
- `fiber.ErrNotFound` → 404, `{"type":"about:blank","title":"Not Found","status":404,"requestId":"test-request-id"}`.
- No `Error` call for any 4xx above.

- [ ] **Step 2: Run and see it fail, then implement `pkg/validation` and `problem`**

Run: `go tool ginkgo ./test/unit/adapters/http/problem` → FAIL. Adapt fitness-app's files. `known` holds only the request-timeout entry. The handler checks, in order: `validation.Errors`; `*fiber.BindError` whose error is a `*json.SemanticError` with `errors.Is(err, json.ErrUnknownName)` (pointer `"#" + string(JSONPointer)`), then any other `*fiber.BindError` as malformed-body; `known`; `*fiber.Error` as `about:blank` with `utils.StatusMessage(code)` as the title; anything else as internal-error. It sets `RequestID` from `requestid.FromContext(c)` on every body, and logs `"Request failed"` with `requestId`, `method`, `path` and `error` for every 5xx it writes from `known` or for an unknown error, never for a `*fiber.Error` (Recover already logs panics). Rerun → PASS.

- [ ] **Step 3: Write the failing middleware specs**

- `RequestTimeout(50 * time.Millisecond)`: a handler sees `c.Context().Deadline()` set and within 50ms from now.
- `RequestLog`: one `Info` call per request with `requestId`, `method`, `path`, `status` and `latency`, no `error` key, and no call for `/livez` or `/readyz`.
- `Recover`: a panicking handler answers 500 and logs one `Error` call with `stacktrace`.
- `SecurityHeaders`: `X-Frame-Options: DENY`, `Content-Security-Policy: frame-ancestors 'none'`, `Cache-Control: no-store`.

- [ ] **Step 4: Run and see them fail, then implement the middleware**

Run: `go tool ginkgo ./test/unit/adapters/http/middleware` → FAIL. `recover.go` and `securityheaders.go` are fitness-app's; `requestlog.go` is fitness-app's with every line at `Info` as `"Request handled"` and without the error; `timeout.go` is the research's `RequestContext` (`docs/research/2026-12-27-go-backend-patterns/README.md` §2) under the name `RequestTimeout`. Rerun → PASS.

- [ ] **Step 5: Write the failing server specs**

- `/livez` → 200; `/readyz` → 200 when the pinger succeeds and 503 when it fails.
- `/swagger` is served when `API.SwaggerEnabled` is true and answers 404 when false.
- An unknown path → 404.
- A route registered by a test router under `/api/v1` is reachable at `/api/v1/<path>`.

- [ ] **Step 6: Run and see them fail, then implement `server.go` and generate the docs**

`NewServer` sets the timeouts from `cfg.API`, `BodyLimit: 1 << 20`, `JSONDecoder` as `json.Unmarshal(data, v, json.RejectUnknownMembers(true))` from `encoding/json/v2`, `StructValidator: validation.New()`, `ErrorHandler: problem.NewErrorHandler(logger)`, then `Recover`, `requestid.New()`, `RequestLog`, `SecurityHeaders`, `RequestTimeout(cfg.API.RequestTimeout)`, the health checks, Swagger UI, and the `/api/v1` group. The swag general annotations are `@title Golang Base Project API`, `@version 1.0`, `@servers.url /api/v1`. Add the three `Logger` interfaces to `.mockery.yml`. Run: `go tool swag init --v3.1 -d internal/adapters/http -g server.go -o api && bin/mockery-v3.9.1/mockery && go tool ginkgo -r ./test/unit/adapters/http` → PASS.

- [ ] **Step 7: Commit**

```bash
git add pkg internal/adapters/http api .mockery.yml test/mocks test/unit/adapters/http
git commit -m "feat(api): add the HTTP server, middleware and problem details"
```

---

### Task 7: The create todo endpoint

**Files:**
- Create: `internal/adapters/http/todo/dto.go`, `internal/adapters/http/todo/handler.go`, `internal/adapters/http/todo/router.go`
- Modify: `.mockery.yml`, `api/` (regenerated)
- Test: `test/unit/adapters/http/todo/todo_suite_test.go`, `test/unit/adapters/http/todo/helpers_test.go`, `test/unit/adapters/http/todo/create_test.go`

**Interfaces:**
- Consumes: `coretodo.CreateInput`, `entities.Todo`, `http.NewServer`.
- Produces:
  - `httptodo.CreateRequest{Title string \`json:"title" validate:"notblank,max=200"\`}`.
  - `httptodo.TodoResponse{ID string \`json:"id"\`; Title string \`json:"title"\`; Completed bool \`json:"completed"\`; CreatedAt time.Time \`json:"createdAt"\`; UpdatedAt time.Time \`json:"updatedAt"\`}`.
  - `httptodo.Service{Create(ctx context.Context, input coretodo.CreateInput) (entities.Todo, error)}`, `httptodo.NewHandler(service Service) *Handler`, `(*Handler) Create(c fiber.Ctx) error`, `httptodo.NewRouter(handler *Handler) *Router`, `(*Router) Register(router fiber.Router)` registering `POST /todos`.
  - Mock `todomocks.Service`.

- [ ] **Step 1: Write the failing endpoint specs**

`helpers_test.go` has `serve(req, service)` building `http.NewServer` with a no-op `httpmocks.Logger`, a succeeding pinger, and `httptodo.NewRouter(httptodo.NewHandler(service))`; `create(ctx, body, contentType)` sends `POST /api/v1/todos` with `X-Request-ID: test-request-id`. `create_test.go`:

```go
It("creates the todo and answers 201 with it and its location", func(ctx SpecContext) {
	resp := create(ctx, `{"title":"Buy milk"}`, fiber.MIMEApplicationJSON)

	Expect(resp).To(HaveHTTPStatus(nethttp.StatusCreated))
	Expect(resp).To(HaveHTTPHeaderWithValue("Location", "/api/v1/todos/"+stored.ID))
	Expect(resp).To(HaveHTTPBody(MatchJSON(`{"id":"`+stored.ID+`","title":"Buy milk","completed":false,"createdAt":"2026-12-27T10:00:00Z","updatedAt":"2026-12-27T10:00:00Z"}`)))
	Expect(service.CreateCalls()).To(HaveExactElements(HaveField("Input", coretodo.CreateInput{Title: "Buy milk"})))
})

It("rejects a member the request does not define", func(ctx SpecContext) {
	resp := create(ctx, `{"title":"Buy milk","id":"mine"}`, fiber.MIMEApplicationJSON)

	Expect(resp).To(HaveHTTPStatus(nethttp.StatusUnprocessableEntity))
	Expect(resp).To(HaveHTTPBody(MatchJSON(`{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/id","code":"unknown"}]}`)))
	Expect(service.CreateCalls()).To(BeEmpty())
})

It("accepts 200 characters counted as characters, not bytes", func(ctx SpecContext) {
	resp := create(ctx, `{"title":"`+strings.Repeat("ğ", 200)+`"}`, fiber.MIMEApplicationJSON)
	Expect(resp).To(HaveHTTPStatus(nethttp.StatusCreated))
})

DescribeTable("rejects an invalid title without calling the service",
	func(ctx SpecContext, body, code string) {
		resp := create(ctx, body, fiber.MIMEApplicationJSON)

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusUnprocessableEntity))
		Expect(resp).To(HaveHTTPBody(MatchJSON(`{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/title","code":"`+code+`"}]}`)))
		Expect(service.CreateCalls()).To(BeEmpty())
	},
	Entry("missing", `{}`, "required"),
	Entry("blank", `{"title":"   "}`, "required"),
	Entry("too long", `{"title":"`+strings.Repeat("a", 201)+`"}`, "too_long"),
)
```

Five more specs, each asserting the service is not called unless stated:
- "answers 400 to malformed JSON": body `{"title":`, status 400 with the malformed-body problem from Task 6.
- "rejects a body that is not JSON": `text/plain` body `Buy milk`, status at least 400 and below 500, `Content-Type: application/problem+json`.
- "answers 413 to a body over the limit": a 2 MiB JSON body, status 413.
- "hides an unexpected error behind 500": the service returns `errors.New("secret detail")`; status 500 with the internal-error problem, and the body does not contain `secret detail`.
- "answers 503 when the request deadline passed": the service returns `fmt.Errorf("insert todo: %w", context.DeadlineExceeded)`; status 503 with the request-timeout problem body from Task 6.

`stored` is `entities.Todo{ID: "01940000-0000-7000-8000-000000000000", Title: "Buy milk", CreatedAt: 2026-12-27 10:00 UTC, UpdatedAt: the same}`; the default `CreateFunc` returns it.

- [ ] **Step 2: Run and see it fail**

Run: `go tool ginkgo ./test/unit/adapters/http/todo`
Expected: FAIL to compile, no package `httptodo`.

- [ ] **Step 3: Implement the DTOs, handler and router; add the mock**

The handler follows `http.md` except for binding: `c.Bind().WithoutAutoHandling().Body(&req)`, the service call with `coretodo.CreateInput{Title: req.Title}` and `c.Context()`, then `c.Location("/api/v1/todos/" + t.ID)` and `c.Status(fiber.StatusCreated).JSON(...)`. `Completed` is `t.Completed()`. Swag annotations: `@Summary Create a todo`, `@Tags todos`, `@Accept json`, `@Produce json`, `@Param body body CreateRequest true "The todo's title"`, `@Success 201 {object} TodoResponse`, `@Header 201 {string} Location "The new todo's URL"`, `@Failure 400 {object} problem.Details`, `@Failure 413 {object} problem.Details`, `@Failure 422 {object} problem.Details`, `@Failure 500 {object} problem.Details`, `@Failure 503 {object} problem.Details`, `@Router /todos [post]`. Add `internal/adapters/http/todo: Service` to `.mockery.yml`. Run: `bin/mockery-v3.9.1/mockery && go tool swag init --v3.1 -d internal/adapters/http -g server.go -o api`.

- [ ] **Step 4: Run the suite**

Run: `go tool ginkgo ./test/unit/adapters/http/todo`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/adapters/http api .mockery.yml test/mocks test/unit/adapters/http/todo
git commit -m "feat(api): add the create todo endpoint"
```

---

### Task 8: Wiring, entry point and the full gate

**Files:**
- Create: `cmd/api/main.go`, `cmd/api/wire.go`, `cmd/api/wire_gen.go` (generated)

**Interfaces:**
- Consumes: every constructor above.
- Produces: `initializeAPI(ctx context.Context, cfg configs.Config) (*application, func(), error)` with `application{server *fiber.App; logger *logger.Logger}`, and `routers(todoRouter *httptodo.Router) []http.Router`.

- [ ] **Step 1: Write `wire.go` and `main.go`**

`wire.go` follows fitness-app's: `wire.FieldsOf(new(configs.Config), "DB", "Log")`, `logger.New`, `database.NewPool`, `tododb.NewRepository`, `wire.Bind(new(ports.TodoRepository), new(*tododb.Repository))`, `todo.NewService`, `wire.Bind(new(httptodo.Service), new(*todo.Service))`, `httptodo.NewHandler`, `httptodo.NewRouter`, `routers`, `wire.Bind(new(http.Logger), new(*logger.Logger))`, `wire.Bind(new(http.Pinger), new(*pgxpool.Pool))`, `http.NewServer`, `wire.Struct(new(application), "*")`. `main.go` is fitness-app's.

- [ ] **Step 2: Generate and build**

Run: `make generate && go build ./...`
Expected: `cmd/api/wire_gen.go` is created and the build succeeds.

- [ ] **Step 3: Smoke test the running API**

Run `make db-up && make migrate`, start `make run` in the background, then `curl -si -X POST localhost:8080/api/v1/todos -H 'Content-Type: application/json' -d '{"title":"Buy milk"}'` and `curl -s localhost:8080/readyz`, then stop the API.
Expected: `HTTP/1.1 201 Created`, a `Location: /api/v1/todos/<uuid>` header, the todo JSON, and `OK` from `/readyz`. The log shows one `Request handled` line for the POST.

- [ ] **Step 4: Run the full gate**

Run: `make fmt && make lint && make test && make generate && git status --porcelain && go run golang.org/x/vuln/cmd/govulncheck@latest ./...`
Expected: lint reports 0 issues, every suite passes, `git status --porcelain` prints nothing after `generate` (generated files are committed and current), and govulncheck reports no vulnerabilities. `go list -m github.com/jackc/pgx/v5` shows v5.14.1 or later.

- [ ] **Step 5: Commit**

```bash
git add cmd go.mod go.sum
git commit -m "feat(api): wire the API and start it from cmd/api"
```
