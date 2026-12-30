# 0016. Tests

Status: accepted, 2026-12-27; moved to testify with the test rules, 2026-12-30. The e2e part comes with the frontend.

## Decision

Tests use the standard `testing` package with testify (`require` and `mock`). Every test follows these rules.

1. **Fast and easy.** `make test-unit` runs every unit test with one command, without Docker, network or `time.Sleep`. Unit runs stay cacheable: no flag that disables Go's test cache (such as `-count=1` or `-shuffle`) in `make test-unit`.
2. **Units.** Each layer is tested on its own, with its dependencies mocked at the layer boundary:
   - core services mock the core's ports;
   - HTTP handlers mock the service interface their package declares;
   - middleware and the problem mapper mock the `Logger` interface their package declares;
   - entities and pure functions are tested without mocks;
   - the database adapter is tested against a real PostgreSQL (rule 9), because what it does is SQL.

   Only interfaces declared by their consumer (0007) are mocked.
3. **Independent and parallel.** Every test function and every subtest calls `t.Parallel()` first. A test builds its own mocks, data and server; nothing is shared between tests except read-only values. No test changes global state: process environment, `os.Stdout`/`os.Stderr`, package variables, the global logger. An integration package's `TestMain` may set a process-wide value once, before `m.Run`, when the behaviour under test depends on it (the repository's `time.Local`, testcontainers' logger); tests never change it.
4. **Behaviour through the public API.** Tests live next to the code in the external `<pkg>_test` package and use only what the package exports.
5. **Layout.** One test file per use case in the core (`create.go` → `create_test.go`, 0008), one per endpoint in the HTTP layer named after the use case (`internal/adapters/http/todo/create_test.go`), one per source file elsewhere (a repository's tests in `repository_test.go`). Helpers shared by a package's tests live in its `helpers_test.go` and call `t.Helper()`. No suite files. `TestMain` exists only in integration packages.
6. **Names and tables.** One test per function, method or endpoint: a function or endpoint is `Test<Name>` (`TestCreate`, `TestNewServer`); a method is `Test<Type>_<Method>` (`TestService_Create`). Cases are subtests run with `t.Run`, named as a sentence starting with a verb in lower case (`"rejects an empty title"`). Variations of the same flow are rows of a table; different flows are separate subtests.
7. **Assertions.** Only `require`, never `assert`, so a test stops at its first failure. JSON bodies are compared with `require.JSONEq`, errors with `require.ErrorIs`, `require.ErrorAs` or `require.EqualError`; `require.ErrorContains` only for an error whose text comes from another library (caarlos0/env, zap); `require.Same` when the test checks an error is returned unchanged; `require.NoError` before using a result.
8. **Mocks.**
   - Created with the generated constructor, `portsmocks.NewTodoRepository(t)`, inside the test or subtest that uses them; never shared between subtests.
   - Expectations are set with `EXPECT()` before the code under test runs, and every expectation ends with `.Once()` or `.Times(n)`; `.Maybe()` is not used.
   - Arguments are matched by value. `mock.Anything` is used only for a `context.Context`; `mock.MatchedBy` only for a value the test cannot know in advance.
   - A dependency that must not be called gets a mock with no expectations, so any call fails the test.
   - Results come from `.Return(...)`; `.RunAndReturn(...)` only when the result depends on the arguments.
   - Generated mocks cover every consumer-declared interface a test replaces, including `http.Pinger`.
9. **Integration tests.**
   - Every file of an integration package starts with `//go:build integration`; a package is either all unit or all integration.
   - The package's `TestMain` starts one PostgreSQL container with `test/postgres` and applies the migrations once, into a template database.
   - Each test gets its own database, created from that template and dropped when the test ends, and opens its pool with the real `database.NewPool`. Tests never truncate tables and never see each other's rows, so they run in parallel.
   - They never read `DB_*` from the environment and never touch a developer database.
10. **Determinism.** Fixed values for time (`time.Date(...)`) and identifiers in expectations; deadlines are tested with short timeouts, never by sleeping; contexts come from `t.Context()`, and inside `t.Cleanup`, where `t.Context()` is already cancelled, from `context.WithoutCancel(t.Context())`.
11. **HTTP tests** run in process through Fiber's `app.Test`, never on a network port, and check status, headers and the JSON body.
12. A flaky test is a bug. Every new behaviour gets a test.

Around the rules:

- Mocks: mockery v3 with the testify template, configured in `.mockery.yml`, generated into `test/mocks/` (never into package folders).
- `test/` holds `mocks/`, `postgres/` and, with the frontend, `e2e/` (a standalone Playwright project driving the web UI; each test creates its own user; retries only in CI, once, with a trace).
- Commands: `make test-unit` (`go test -race ./...`, no tag), `make test-integration` (`go test -race -tags integration` on the packages whose test files carry the tag; finds Docker through the Docker CLI context), `make test` (both). One integration package outside make: `DOCKER_HOST=$(docker context inspect --format '{{.Endpoints.docker.Host}}') go test -race -tags integration <package path>`.
- When CI exists: unit and integration on every pull request, e2e on pull requests to `dev`.

### How the rules are applied

- Per-test databases come from `test/postgres`. `postgres.Start` runs `postgres:18-alpine` with testcontainers, applies the embedded migrations with goose into the template database and returns the server and a stop function, `(*Server, func(), error)`; the stop is what `run` defers. `server.Database(t)` creates a database from the template, drops it in `t.Cleanup` (a failed drop fails the test) and returns its `config.DB`.
- Each integration package's `TestMain` calls `postgres.Start` once and keeps the server in a package variable. Its `helpers_test.go` has `newPool(t)`, which calls `server.Database(t)`, opens the pool with `database.NewPool`, registers the pool's close and pings the pool. The close is registered after the drop, so it runs first.
- `TestMain` is `os.Exit(run(m))`, and `run` stops the container with `defer`. A test that panics skips that `defer`; testcontainers' reaper (Ryuk) then removes the container. Do not disable Ryuk.
- HTTP test helpers read and close the response body and return a small snapshot (status, header, body). The `bodyclose` linter rejects a helper that returns an open `*http.Response`.
- Every `app.Test` call passes `fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true}`. Fiber's default of one second fails under `-race` when every test runs in parallel.
- Logger mocks are generated with `unroll-variadic: false`, set once at the top of `.mockery.yml`. A logger's `args ...any` is matched as one `[]any`, with `mock.MatchedBy` only when a value cannot be known (a latency, a generated request id). A generated request id is captured with `.Run(...)` and compared with the response's `X-Request-ID` header.
- Floats are compared with `require.InDelta(t, want, got, 0)`, because testifylint rejects `require.Equal` on floats.
- Linters enforce the rules a linter can check: testifylint, paralleltest, tparallel, usetesting, testpackage, thelper, and forbidigo in `_test.go` files (no `assert`, no `.Maybe()`, no `time.Sleep`).

## Why

- The owner does not want Ginkgo and Gomega, and set three requirements: tests run as fast and as easily as possible; code is tested as units, with mocks set up correctly; tests are independent of each other and run in parallel. Rules 1–3 state them, and the other rules serve them.
- testify over the standard library with go-cmp: `require` gives one-line equality, JSON and error checks, where the standard library needs a helper or several lines for each. It is the most widely used Go test library, so a session with no context already writes it correctly.
- testify's mocks over the matryer template: expectations are declared before the call; an unexpected call fails at once, and an unmet expectation fails when the test ends, because the generated `New<Interface>(t)` registers the check. With matryer, an expected call that never happens passes unless the test remembers to assert it.
- A real PostgreSQL: what the database adapter does is SQL, so the owner kept its tests on PostgreSQL in testcontainers. The container isolates them from any running environment, and one database per test lets them run in parallel.
- The owner keeps mocks out of package folders, so mocks have their own place and tests can sit next to the code.

## Where it lives

- The `*_test.go` files next to the code, `test/postgres/postgres.go`, `.mockery.yml`, `.golangci.yml` (the test linters, `run.build-tags`), `Makefile` (`test-unit`, `test-integration`), `.claude/rules/tests.md`.
