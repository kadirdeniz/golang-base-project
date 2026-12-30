# 0016. Tests

Status: accepted, 2026-12-27. The e2e part comes with the frontend.

## Decision

- Ginkgo v2 with Gomega. Specs sit next to the code as external `<pkg>_test` packages, each package with a `<pkg>_suite_test.go` calling `RunSpecs(t, "<Layer> <Name> Suite")`.
- One spec file per use case in the core (`create_test.go`, 0008) and one per endpoint in the HTTP layer, named after the use case (`internal/adapters/http/todo/create_test.go`); helpers shared by an HTTP package's specs live in its `helpers_test.go`. A repository's specs live in its `repository_test.go`.
- Mocks: mockery v3 with the matryer template, configured in `.mockery.yml`, generated into `test/mocks/` (never into package folders). Set the `XFunc` fields in `BeforeEach`, assert calls with `HaveExactElements`.
- Integration specs:
  - files, suite files included, start with `//go:build integration`, and the suite passes `Label("integration")` to `RunSpecs`; a package is either all unit or all integration;
  - every suite starts its own PostgreSQL with `test/postgres.Start`, which runs testcontainers with `postgres:18-alpine`, applies the embedded migrations with goose and returns `configs.DB`; suites open their pool with the real `database.NewPool`;
  - specs are `Serial` and truncate the tables they use (`TRUNCATE ... CASCADE`) before each spec;
  - they never read `DB_*` from the environment and never touch a developer database.
- `test/` holds `mocks/`, `postgres/` and, with the frontend, `e2e/` (a standalone Playwright project driving the web UI; each test creates its own user; retries only in CI, once, with a trace).
- Commands: `make test-unit` (no tag, parallel), `make test-integration` (tag and label filter; finds Docker through the Docker CLI context), `make test`. One integration package outside make: `DOCKER_HOST=$(docker context inspect --format '{{.Endpoints.docker.Host}}') go tool ginkgo --tags integration <package path>`.
- Every new behaviour gets a spec; a flaky spec is a bug. When CI exists: unit and integration on every pull request, e2e on pull requests to `dev`.

## Why

- The owner keeps mocks out of package folders, so mocks have their own place and tests can sit next to the code.
- testcontainers isolates integration tests from any running environment and from each other.

## Where it lives

- The `*_test.go` files next to the code, `test/postgres/postgres.go`, `.mockery.yml`, `Makefile` (`test-unit`, `test-integration`), `.golangci.yml` (`run.build-tags`).
