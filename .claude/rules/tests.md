---
paths:
  - "**/*_test.go"
  - "test/**"
  - "web/**/*.test.*"
  - "web/src/testing/**"
  - ".mockery.yml"
  - ".golangci.yml"
---

## Go tests: principles

- Use the standard `testing` package with testify (`require` and `mock`). No Ginkgo, no Gomega.
- Make `make test-unit` run every unit test with one command, without Docker, network or `time.Sleep`.
- Keep unit runs cacheable: no flag that disables Go's test cache (`-count=1`, `-shuffle`) in `make test-unit`.
- Treat a flaky test as a bug. Give every new behaviour a test.
- Test each layer on its own, with its dependencies mocked at the layer boundary:
  - core services mock the core's ports;
  - HTTP handlers mock the service interface their package declares;
  - middleware and the problem mapper mock the `Logger` interface their package declares;
  - entities and pure functions are tested without mocks;
  - the database adapter is tested against a real PostgreSQL (see Integration tests).
- Mock only interfaces declared by their consumer (see backend.md).

## Go tests: independence

- Call `t.Parallel()` first in every test function and every subtest.
- Build a test's own mocks, data and server. Share nothing between tests except read-only values.
- Never change global state in a test: process environment, `os.Stdout`/`os.Stderr`, package variables, the global logger.
- Let an integration package's `TestMain` set a process-wide value once, before `m.Run`, when the behaviour under test depends on it (`time.Local` in `database/todo`, testcontainers' logger). Tests never change it.

## Go tests: shape

- Put tests next to the code in the external `<pkg>_test` package and use only what the package exports.
- Files:
  - one test file per use case in the core (`create.go` → `create_test.go`);
  - one per endpoint in the HTTP layer, named after the use case (`internal/adapters/http/todo/create_test.go`);
  - one per source file elsewhere (a repository's tests in `repository_test.go`).
- Call `t.Helper()` in every helper.
  - A helper used by one test file stays in that file.
  - A package gets a `helpers_test.go` only for helpers that two or more of its test files share. In an HTTP endpoint package that includes the request helpers every endpoint's test uses (`serve`, `post` in `internal/adapters/http/todo`).
  - A helper that more than one package needs is a package under `test/`.
- Write no suite files and no `main_test.go`. `TestMain` exists only in integration packages, as the first function of the test file of the package's central type or function (`pool_test.go` for `NewPool` in `database`, `repository_test.go` in `database/todo`).
- Write one test per function, method or endpoint:
  - a function or endpoint is `Test<Name>` (`TestCreate`, `TestNewServer`);
  - a method is `Test<Type>_<Method>` (`TestService_Create`).
- Write cases as subtests with `t.Run`, named as a sentence starting with a lower-case verb (`"rejects an empty title"`). Variations of the same flow are rows of a table; different flows are separate subtests.
- Use fixed values for time (`time.Date(...)`) and identifiers in expectations.
- Test deadlines with short timeouts, never by sleeping.
- Take contexts from `t.Context()`. Inside `t.Cleanup`, where `t.Context()` is already cancelled, use `context.WithoutCancel(t.Context())`.

## Go tests: assertions

- Use only `require`, never `assert`, so a test stops at its first failure.
- Compare JSON bodies with `require.JSONEq`.
- Compare errors with `require.ErrorIs`, `require.ErrorAs` or `require.EqualError`.
  - Use `require.ErrorContains` only for an error whose text comes from another library (caarlos0/env, zap).
  - Use `require.Same` when the test checks that an error is returned unchanged.
- Call `require.NoError` before using a result.
- Compare floats with `require.InDelta(t, want, got, 0)`: testifylint rejects `require.Equal` on floats.

## Go tests: mocks

- Generate mocks with mockery v3 and the testify template, configured in `.mockery.yml`, into `test/mocks/`. Never generate into package folders.
- Create a mock with the generated constructor (`portsmocks.NewTodoRepository(t)`) inside the test or subtest that uses it. Never share a mock between subtests.
- Set expectations with `EXPECT()` before the code under test runs. End every expectation with `.Once()` or `.Times(n)`. Never use `.Maybe()`.
- Match arguments by value.
  - Use `mock.Anything` only for a `context.Context`.
  - Use `mock.MatchedBy` only for a value the test cannot know in advance (a latency, a generated request id).
- Give a dependency that must not be called a mock with no expectations, so any call fails the test.
- Take results from `.Return(...)`. Use `.RunAndReturn(...)` only when the result depends on the arguments.
- Generate a mock for every consumer-declared interface a test replaces, including `http.Pinger`.
- Generate logger mocks with `unroll-variadic: false`, set once at the top of `.mockery.yml`. A logger's `args ...any` is then matched as one `[]any`.
- Capture a generated request id with `.Run(...)` and compare it with the response's `X-Request-ID` header.

## Integration tests

- Start every file of an integration package with `//go:build integration`. A package is either all unit or all integration.
- Make the package's `TestMain` call `postgres.Main(m)` from `test/postgres/postgres.go`, after setting any process-wide value the package depends on.
  - It starts one `postgres:18-alpine` container with testcontainers and applies the embedded migrations with goose into a template database.
  - It runs the tests, stops the container with `defer` and exits.
  - Go runs every package as its own test binary, so each integration package has its own container, and `go test` may start them in parallel.
- Get a test's database with `pool := postgres.Pool(t)`: a new database created from the template, opened with the real `database.NewPool` and pinged. It is dropped in `t.Cleanup` after the pool's close, and a failed drop fails the test.
- Never truncate tables. Each test sees only its own rows, so tests run in parallel.
- Never read `DB_*` from the environment and never touch a developer database.
- Never disable testcontainers' reaper (Ryuk): a test that panics skips the `defer`, and Ryuk then removes the container.

## HTTP tests

- Run HTTP tests in process through Fiber's `app.Test`, never on a network port. Check status, headers and the JSON body.
- Send requests with `fibertest.Send(t, app, req)` from `test/fibertest/fibertest.go`.
  - It calls `app.Test` with `fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true}`, reads and closes the body, and returns a `fibertest.Reply` (status, header, body).
  - A package's own request helpers (`serve`, `post`) build on it.
  - A helper never returns an open `*http.Response`: the `bodyclose` linter rejects it.

## Go test linters and commands

- Let the linters enforce what a linter can check: testifylint, paralleltest, tparallel, usetesting, testpackage, thelper, and forbidigo in `_test.go` files (no `assert`, no `.Maybe()`, no `time.Sleep`).
- Run `make test-unit` (`go test -race ./...`, no tag), `make test-integration` (`go test -race -tags integration` on the packages whose test files carry the tag) and `make test` (both).
- Run one integration package outside make with `DOCKER_HOST=$(docker context inspect --format '{{.Endpoints.docker.Host}}') go test -race -tags integration <package path>`. `make test-integration` finds Docker the same way, through the Docker CLI context.
- Planned: unit and integration tests on every pull request, e2e on pull requests to `dev`, once CI exists.

## Web tests

- Write three kinds of test:
  - unit: pure functions, shared components;
  - integration: a feature screen with only HTTP faked; the main kind;
  - e2e: critical flows on the real system.
- Place unit and integration tests beside the code as `*.test.ts(x)`, e2e tests in `test/e2e/tests/*.spec.ts`, and shared test code in `web/src/testing/`.
- Query by role, label or text, as a user finds things. Interact through `@testing-library/user-event`. Write no snapshot tests.
- Fake HTTP only through MSW handlers typed from the OpenAPI (`openapi-msw` on the generated `paths`).
- Fail a test on an unhandled request. The setup records `request:unhandled` events and checks them after each test, because the app would turn a rejected fetch into an error state.
- Never `vi.mock` a module of ours, with one exception: the locale switcher's unit test replaces `@/lib/i18n/navigation` (next-intl's navigation). Third-party boundaries that jsdom lacks (`next/navigation`, `next-themes`, the next-intl navigation) may be replaced.
- Test a component's options and choices: a component's unit test checks the options it offers and the call a choice makes.
- Render each test with a new `QueryClient` and declare its own handlers with `server.use(...)`.
- Render a component inside `NextIntlClientProvider` with the English messages (`renderWithProviders`).
- Name tests with `test("...")` starting with a lower-case verb and stating the behaviour (`"shows a toast when the delete fails"`).
- Run Vitest with `TZ=UTC`. The command is `make web-test`.

## `web/src/testing/`

- `setup-tests.ts`:
  - starts the MSW server with `onUnhandledFrame: "error"` and fails a test that made an unhandled request;
  - unmounts rendered components, dismisses toasts and resets the handlers after each test;
  - stubs `window.scrollTo` (jsdom lacks it);
  - replaces `useSearchParams` of `next/navigation` with one that follows `window.location`;
  - lets openapi-fetch's relative base URL resolve under Node's fetch.
- `mocks/server.ts`: the server with no default handlers, and the typed `http`.
- `data-generators.ts`: `todo(overrides)`.
- `navigation.ts`: the `useSearchParams` replacement.
- `test-utils.tsx`: `renderWithProviders(ui, { locale, url })`.

## e2e project

- `test/e2e/` is a standalone Playwright project driving the web UI, run by `make test-e2e`. See environment.md for how the run works.
- Its files: `package.json` with `@playwright/test` pinned exactly to the runner image's version, its own lockfile, `playwright.config.ts`, `global-setup.ts` (waits up to 60 s for `/api/v1/todos` to answer 200), `tests/*.spec.ts`, and a `Dockerfile` on the pinned Playwright image.
- Find elements by role and an exact accessible name, written in the test in a table per locale (`en`, `tr`), not read from `web/messages`. Run the flow once per locale.
- Create the test's own data with unique titles and look only at it.
- Use one Chromium project, `fullyParallel`, and `forbidOnly` in CI. Retry once, in CI only. Keep traces `retain-on-failure`.
- Write the HTML report and traces to `test/e2e/playwright-report` and `test/e2e/test-results` (gitignored), bind-mounted so they stay on the host after a failure. On a Linux host the runner (root) writes these folders root-owned.
- Format `test/e2e` with the web's Prettier settings minus the Tailwind plugin and its options (`semi: false` only), because it has no Tailwind. `make web-lint` checks its formatting and types.

## Why

- Tests run as fast and as easily as possible, as units with mocks set up correctly, independent of each other and in parallel. The other rules serve these three.
- testify over the standard library with go-cmp: `require` gives one-line equality, JSON and error checks, where the standard library needs a helper or several lines each. It is the most widely used Go test library, so a session with no context already writes it correctly.
- testify's mocks over the matryer template: expectations are declared before the call, an unexpected call fails at once, and an unmet expectation fails when the test ends, because the generated `New<Interface>(t)` registers the check. With matryer, an expected call that never happens passes unless the test remembers to assert it.
- A real PostgreSQL for the database adapter: what it does is SQL. The container isolates the tests from any running environment, and one database per test lets them run in parallel.
- Mocks live in `test/mocks/`, outside package folders, so tests can sit next to the code.
- Fiber's default `app.Test` timeout of one second fails under `-race` when every test runs in parallel, hence the 10 s.

## Where it lives

- The `*_test.go` files next to the code, `test/postgres/postgres.go`, `test/fibertest/fibertest.go`, `test/mocks/`.
- `.mockery.yml`, `.golangci.yml` (the test linters, `run.build-tags`), `Makefile` (`test-unit`, `test-integration`, `test-e2e`, `web-test`).
- `web/src/testing/`, `web/vitest.config.mts`, `web/**/*.test.*`, `test/e2e/`.
