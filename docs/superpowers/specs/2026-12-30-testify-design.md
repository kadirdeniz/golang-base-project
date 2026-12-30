# Testify and the test rules

Date: 2026-12-30. Branch: `feature/testify`.

## Intent

The owner does not want Ginkgo and Gomega. The tests move to the standard `testing` package with testify. The owner also wants one set of rules that says how tests are written, so that every test in this repository, and in every project copied from it, is written the same way. The rules come first; then every existing test is rewritten to them.

The owner's requirements, in their words turned into rules:

1. Tests run as fast and as easily as possible.
2. Code is tested as units; mocking is set up correctly.
3. Tests are independent of each other and run in parallel.

The owner also agreed that database tests keep running against a real PostgreSQL in testcontainers, and chose testify's mocks (approach A below).

## Goals

- testify (`require` and `mock`) replaces Ginkgo and Gomega everywhere; neither stays in `go.mod`.
- The test rules are recorded in `docs/decisions/0016-tests.md`, and linters enforce every rule a linter can check.
- Every test and subtest calls `t.Parallel()`, unit and integration alike; nothing is `Serial` any more.
- `make test-unit` needs no Docker, no network and no sleeps, and benefits from Go's test cache.
- Every behaviour the current specs check is still checked after the move.

## Non-goals

- No new test cases beyond what the two refactors below need. Coverage stays what it is.
- No change to application behaviour. The three code changes below (configuration, logger, Swagger document) only change how tests reach the code or let it be built in parallel.
- No CI, no depguard configuration, no coverage gate: those stay with enforcement (0006).
- No e2e changes; e2e comes with the frontend.

## Anti-goals

- A test that passes only when run alone, only in a particular order, or only without `-race`.
- A mock expectation that can be silently left unmet, or a mock call that nobody asserted.
- A shared mock, a shared database row or any global state between tests.
- Hand-written fakes for things mockery can generate. A small test-only implementation is allowed only when the test plugs real behaviour into the code under test, such as a `Router` that registers a test route; never to stand in for a dependency whose calls or results the test controls.

## Approaches

### Test library

- **testify with the standard `testing` package (chosen by the owner).** `require` gives one-line equality, JSON and error checks; testify's mocks pair with it. It is the most widely used Go test library, so a zero-context session already writes it correctly.
- Standard library with go-cmp. No assertion library, but every JSON comparison (13 today) and every error check needs a helper or several lines. Rejected for the boilerplate.

### Mocks

- **A. mockery's testify template (chosen by the owner).** Expectations are declared before the call with typed `EXPECT()` methods; an unexpected call fails at once, and an expectation left unmet fails when the test ends, because the generated `New<Interface>(t)` registers the check.
- B. Keep the matryer template. Plain function fields, calls asserted afterwards; an expected call that never happens passes unless the test remembers to assert it. Rejected because that check is easy to forget.
- Hand-written fakes (for example an in-memory repository). Rejected: they drift from the real behaviour, and generated files are never edited by hand (0017).

## The test rules

These replace the Ginkgo parts of 0016. Rules 1–3 are the owner's; the rest were proposed in the conversation and are approved with this design.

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
5. **Layout.** One test file per use case in the core (`create.go` → `create_test.go`, 0008), one per endpoint in the HTTP layer named after the use case (`internal/adapters/http/todo/create_test.go`, as today), one per source file elsewhere (a repository's tests in `repository_test.go`). Helpers shared by a package's tests live in its `helpers_test.go` and call `t.Helper()`. No suite files. `TestMain` exists only in integration packages.
6. **Names and tables.** One `Test<Unit>` per function, method or endpoint (`TestCreate`, `TestNewServer`). Cases are subtests run with `t.Run`, named as a sentence starting with a verb in lower case (`"rejects an empty title"`). Variations of the same flow are rows of a table; different flows are separate subtests.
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
10. **Determinism.** Fixed values for time (`time.Date(...)`) and identifiers in expectations; deadlines are tested with short timeouts, never by sleeping; contexts come from `t.Context()`.
11. **HTTP tests** run in process through Fiber's `app.Test`, never on a network port, and check status, headers and the JSON body.
12. A flaky test is a bug. Every new behaviour gets a test.

## The how

### Dependencies and tools

- Add `github.com/stretchr/testify` as a direct dependency. Remove `github.com/onsi/ginkgo/v2` (module and `tool` directive) and `github.com/onsi/gomega`.

### Mocks

- `.mockery.yml`: `template: testify`, with `template-data: unroll-variadic: false`, so the loggers' `args ...any` is matched as one slice. `dir`, `filename`, `pkgname` and `structname` stay as they are. `Pinger` in `internal/adapters/http` joins the mocked interfaces, replacing the hand-written `pinger` types in `server_test.go` and `todo/helpers_test.go`; the test `Router` implementations stay (anti-goals).
- `make generate` regenerates `test/mocks/`.

### Linters (`.golangci.yml`)

- Enable `testifylint`, `paralleltest`, `tparallel`, `usetesting` and `testpackage` (rule 4); `thelper` stays.
- Enable `forbidigo`, applied to `_test.go` files only, forbidding the `assert` package (rule 7), `.Maybe()` (rule 8) and `time.Sleep` (rules 1 and 10). The builder checks that each pattern catches its case.
- Remove `ginkgolinter` and the `revive` `dot-imports` exception for Ginkgo and Gomega.

### Makefile

- `test-unit`: `go test -race ./...`.
- `test-integration`: `go test -race -tags integration` on the integration packages only (the packages whose test files carry the `integration` tag), with `DOCKER_HOST` set from the Docker CLI context as today.
- `test`: both.
- The `GINKGO` variable goes.

### Code changes that tests need

- **Configuration.** Tests set environment variables today, which `t.Parallel()` forbids. `internal/config` gets `Parse(environment map[string]string) (Config, error)`, which holds today's parsing and validation (`env.ParseAsWithOptions` with `env.Options{Environment: environment}`); `Load()` keeps its signature and calls `Parse(env.ToMap(os.Environ()))`. Tests call only `Parse`.
- **Logger.** The logger test replaces `os.Stderr` today. `internal/adapters/logger` gets `NewWithOutput(cfg config.Log, output io.Writer) (*Logger, func(), error)`; `New(cfg)` keeps its signature and calls it with `os.Stderr`. Output on stderr stays exactly as today: encoder per format, level, ISO 8601 time, production sampling, caller with one frame skipped, no stack traces, and an error for an unknown format.
- **`test/postgres`.** `Start` keeps starting the container and applying the migrations, now into a template database; a new function, called with `t`, creates a database from the template, registers its drop with `t.Cleanup`, and returns that database's `config.DB`. The cloning must work when many tests call it at once.

- **Swagger document.** `http.NewServer` calls `api.SwaggerInfo.ReadDoc()`, which in swag v2.0.0-rc6 writes to the package-level `SwaggerInfo`; two servers built in parallel race under `-race` (Ginkgo hid it by running specs in separate processes). The server package reads the document once (`sync.OnceValue`) and serves that. Behaviour stays the same.
- **Repository time zone.** The test that the repository returns UTC whatever the process time zone sets `time.Local` today. The database todo package's `TestMain` sets `time.Local` to a fixed non-UTC zone before `m.Run` instead, and the test keeps asserting UTC.

### Moving the tests

- Every Ginkgo `It` and `Entry` becomes one test or one table row with the same meaning. `BeforeEach` set-up becomes a constructor or helper called by each test; `DeferCleanup` becomes `t.Cleanup`; `SpecContext` becomes `t.Context()`.
- Matryer-style call checks (`XCalls()` with `HaveExactElements`) become expectations set before the call.
- `BeIdenticalTo` becomes `require.Same`.
- The PR states the number of test cases before (Ginkgo's spec count per suite, unit and integration) and after (subtests and tests reported by `go test -v`).

### Records

- `docs/decisions/0016-tests.md`: rewritten in place with the rules above; status line "changed 2026-12-30".
- `0007`: the stack line names testify (`require`, `mock`) and mockery's testify template instead of Ginkgo, Gomega and the matryer template.
- `0017`: ginkgo leaves the `go tool` list.
- `0006`: the blocked test alternatives become Ginkgo and Gomega instead of testify.
- `CLAUDE.md`: the 0016 index line; "the mockery template" leaves the later steps.
- `.claude/rules/tests.md`: a rule scoped to `**/*_test.go` and `test/**` that tells Claude Code to follow 0016 when writing or changing a test, linking to it rather than restating it (decisions README).

## Verification

- `make fmt`, `make lint`, `make test`, `make build` pass; `make generate` leaves `git status` clean; govulncheck finds nothing; a `make dev` smoke test (0017).
- `go test -race -shuffle=on -count=3 ./...` and the same with `-tags integration` pass, to show the tests do not depend on order or on each other.
- `grep -r "onsi/" .` finds nothing outside `docs/`.
- The PR reports the unit and integration run times before and after.

## Left to the builder

- Names and shapes of helpers inside `helpers_test.go` files and of the new `test/postgres` function.
- How the Makefile finds the integration packages.
- The SQL for the template and the per-test databases, and how the clones avoid contention.
- How `NewWithOutput` reproduces today's zap configuration.
