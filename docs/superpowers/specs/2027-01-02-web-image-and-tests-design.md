# The web image, the e2e run and the web test flow

Date: 2027-01-02. Branch: `feature/e2e`.

## Intent

The web app works on the host (`make web-dev`), but nothing builds it for production and nothing tests it end to end. The owner wants four things:

1. a production image for the web app, like the API's;
2. migrations run by a third-party goose Docker image, the same way here and in the pipeline (owner's call: no migration image of our own);
3. the e2e run planned in 0015 and 0016: the real images, a real database, and Playwright driving the web UI;
4. the web test flow analysed against Bulletproof React, and a single way to test the web from now on.

The analysis (point 4), as agreed with the owner:

- **Today:** six Vitest files with 25 tests, all beside the code. They cover pure functions (URL → list query, 422 → form fields), the message keys, and two small shared components. The only feature test, `create-todo-form.test.tsx`, replaces our own `useCreateTodo` with `vi.mock`, so TanStack Query, the API client and the request never run. The todos screen itself (list, filters, sort, pages, complete, edit, delete) has no test.
- **Bulletproof React:** most tests are integration tests. The API is faked at the network with MSW, not by mocking fetch or hooks. `src/testing/` holds the test utilities, the MSW mocks and the data generators. Playwright runs the e2e tests.
- **From now on,** the web has three kinds of tests:
  - **Unit tests** cover pure functions and shared components, as today.
  - **Integration tests** are the main kind. A feature's screen is rendered with its real components, its real TanStack Query and its real API client. Only HTTP is faked, with MSW. This is the web's version of the Go rule "mock at the layer boundary": the web's boundary is the API.
  - **E2e tests** cover the critical user flows, on the real images, with Playwright.

## Goals

- `build/package/web/Dockerfile` builds a small, non-root production image of the web app. `make build` builds the API and web images.
- `deployments/compose.e2e.yaml` and `make test-e2e` run the whole system and the Playwright tests against it. Nothing runs on the host but Docker. The run exits with the tests' result and leaves nothing behind.
- The todos screen has integration tests that cover everything the screen does. The create form's test moves to MSW.
- The web test rules are recorded, short, in 0016, so every later feature is tested the same way.

## Non-goals

- No CI workflow. The e2e run is written so that CI can call `make test-e2e` unchanged (0016: e2e on pull requests to `dev`).
- No deployment manifests. The records only say how production will run migrations.
- No new screen behaviour, and no visual change.
- One browser for now (Chromium).

## Anti-goals

- A migration image or Dockerfile of our own (the owner chose a third-party image).
- Integration tests that `vi.mock` our own modules, or that reimplement the API in a fake database.
- E2e tests that depend on each other, on order, or on an empty database.
- An e2e run that needs host ports, leaves containers or volumes behind, or collides with a developer's environment or another worktree's run.

## Approaches

- **Migrations.**
  - Chosen by the owner: the third-party `ghcr.io/kukymbr/goose-docker`, with the migrations folder mounted at `/migrations`.
  - Rejected: a `cmd/migrate` binary with the migrations embedded, in an image of our own.
  - Also rejected: baking the migrations into a thin image built `FROM goose-docker`, because the owner wants no image of our own. In a pipeline the repository is checked out at the released commit, so the mount works there too.
- **Web tests.**
  - Chosen: Bulletproof's priority on integration tests with MSW.
  - Rejected: keep mocking our own hooks with `vi.mock`. It tests the component against our guess of the hook, not against the API contract.
  - Also rejected: a fake database in the mocks, as Bulletproof does with `@mswjs/data`. Each test instead declares the answers it needs, which keeps the mocks as small as the test.
- **Test file placement.**
  - Chosen: beside the code, as 0020 records and as the Go side does.
  - Rejected: Bulletproof's `__tests__` folders.
- **E2e location.**
  - Chosen: `test/e2e/` as its own project, as 0016 records. E2e tests the web, the API and the database together, and its runner needs only Playwright.
  - Rejected: Bulletproof's `web/e2e/` inside the web app.

## Design

### The web image

- `build/package/web/Dockerfile`, built from the repository root with an allowlist in `build/package/web/Dockerfile.dockerignore` (the same pattern as the API, 0014). Only `web/` enters the context, without `node_modules`, `.next`, test files or `src/testing`.
- `web/next.config.ts` sets `output: "standalone"`.
- **Builder stage:**
  - Runs on `node:26-trixie-slim`. This is Debian 13, the same glibc as the runtime. The standalone output copies `node_modules` from the builder, so a native addon built on Alpine's musl, such as `sharp`, would not load on distroless.
  - Installs pnpm at the `packageManager` version with `npm install -g`, because Node 26 no longer ships corepack.
  - Runs `pnpm install --frozen-lockfile` with a BuildKit cache mount for the pnpm store, then `pnpm build`.
  - `ARG API_ORIGIN` is passed to the build, because the rewrite is fixed at build time (0021).
  - `NEXT_TELEMETRY_DISABLED=1`.
- **Runtime stage:**
  - Runs on `gcr.io/distroless/nodejs26-debian13:nonroot`.
  - Copies the standalone output and `.next/static`.
  - Sets `HOSTNAME=0.0.0.0` and `PORT=3000`, and runs `server.js`.
- Every base image is pinned by its multi-arch digest. There is no `HEALTHCHECK` (distroless, 0014).
- `make build` builds `<module>-api:<version>` and `<module>-web:<version>`. `API_ORIGIN` defaults to `http://api:8080` there, and can be overridden (`make build API_ORIGIN=…`).

### Migrations

- The image is `ghcr.io/kukymbr/goose-docker:3.28.0`, pinned by digest.
  - Its goose is 3.28, older than the library's 3.30.2 in `go.mod`. Our migrations are plain SQL files in goose's standard format, so the two read them the same way.
- The image runs once:
  - `internal/adapters/database/migrations` is mounted read-only at `/migrations`;
  - `GOOSE_DRIVER=postgres`;
  - `GOOSE_DBSTRING` is the database URL;
  - `GOOSE_COMMAND` is left at its default, `up`.
- Production and the pipeline run the same image the same way, as a one-shot step before the new API starts (0014). The pipeline itself is not built here.
- `make migrate` on the host stays as it is, running goose through `go tool`.

### The e2e run

- `deployments/compose.e2e.yaml` runs these services in order, each `depends_on` the previous one:
  1. **`postgres`:** `compose.yaml`'s definition, without its host port.
  2. **`migrate`:** `service_completed_successfully`.
  3. **`api`:** built from `build/package/api/Dockerfile`.
  4. **`web`:** built from `build/package/web/Dockerfile`, with `API_ORIGIN=http://api:8080`.
  5. **`e2e`:** the Playwright runner.
- The API's configuration comes from `.env.development`, overridden for containers (`DB_HOST=postgres`, `DB_PORT=5432`, `LOG_FORMAT=json`).
- No service publishes a port.
- `make test-e2e` runs three steps with `docker compose -p <checkout's project>-e2e -f deployments/compose.e2e.yaml`:
  1. `build`;
  2. `run --rm e2e`, which starts the runner's dependencies in order and returns the tests' exit code;
  3. `down --volumes --remove-orphans`, whatever the result.

  It then exits with the tests' exit code. Its own project name keeps runs from different worktrees, and the developer's environment, apart.
  - `up --exit-code-from e2e` is not used. It implies `--abort-on-container-exit`, so the one-shot `migrate` exiting stops the run. The builder check reproduced this with Compose v5.5.0.
- The runner is built from `test/e2e/Dockerfile`:
  - `FROM mcr.microsoft.com/playwright:v<version>-noble`, pinned by digest;
  - `<version>` is the exact `@playwright/test` version in `test/e2e/package.json`;
  - it installs the e2e project's dependencies and runs `playwright test`.
- `test/e2e/playwright-report` and `test/e2e/test-results` are bind-mounted out of the runner, so a failed run leaves its report and trace on the host. Both are gitignored.
- Before the tests start, a Playwright global setup waits until `http://web:3000/api/v1/todos` answers 200, for up to 60 s. One request through the web's proxy proves the web, the API, the migrations and the database are ready.

### The e2e project (`test/e2e/`)

- **Its own pnpm project:**
  - `package.json` with `@playwright/test` pinned exactly, and `typescript`;
  - `pnpm-lock.yaml`;
  - `tsconfig.json`;
  - `playwright.config.ts`: `testDir: "tests"`, Chromium only, `baseURL` from `BASE_URL` (default `http://web:3000`), `retries` 1 only when `CI` is set, `trace: "retain-on-failure"` (so a local run, which has no retry, still keeps a failed test's trace), the list and HTML reporters.
- `make web-install` also installs it. `make web-lint` also type-checks it and checks its formatting with the web's Prettier settings.
- **Tests** are `tests/*.spec.ts`, and they find elements by role and accessible name, as a user would.
  - The names a test uses are written in the test, in a small table per locale (`en`, `tr`). They are not read from `web/messages`. This keeps the project self-contained and its Docker context at `test/e2e`. A copy change then shows up in an e2e test on purpose, because e2e checks what the user reads.
  - Every test creates its own todos with a unique title (`crypto.randomUUID()` in it) and looks only at them, so tests run in parallel and in any order on a shared database.
- **First tests:** `tests/todos.spec.ts`, run once per locale (`en`, `tr`). Each run:
  - creates a todo;
  - completes it and finds it under Completed, not under Active;
  - edits its title;
  - deletes it after confirming.
- **One smoke test:** `/` redirects to `/en`, and the header's locale switcher moves to `/tr`.

### Web integration tests

- **Tools:**
  - MSW (`msw`) with `setupServer` in Vitest.
  - Handlers written with `openapi-msw` on the generated `paths` type, so a handler that no longer matches the API fails to type-check.
- **`src/testing/`** holds:
  - `setup-tests.ts`, which already exists. It gains the following: the MSW server starts before all tests with `onUnhandledRequest: "error"`, its handlers are reset after each test, and it closes after all of them.
  - `mocks/server.ts`: the server, with no default handlers.
  - `data-generators.ts`: `todo(overrides)`, returning a complete `todo.Response`.
  - `test-utils.tsx`: `renderWithProviders(ui, { locale, url })`, which renders inside `NextIntlClientProvider` with that locale's messages, a new `QueryClient` per call (`retry: false`) and the `Toaster`, with `window.location` set to `url` first.
- **`next/navigation` is the only module replaced,** because jsdom has no App Router. `useSearchParams` reads `window.location` and re-renders on `history.pushState` and `replaceState`, so the URL behaviour runs for real.
  - The builder uses a maintained library if one does this for the App Router, otherwise a helper of a few lines in `src/testing/`.
- **Each test declares the answers it needs** with `server.use(...)`.
  - A test that checks what the screen sends reads the request inside its handler: query parameters, JSON body, method.
  - Tests check what the user sees and what was sent, never component internals.
- **The todos screen's tests** render the page's three feature components together: `CreateTodoForm`, `TodosToolbar` and `TodosList`.
  - They live in `src/features/todos/components/todos-screen.test.tsx`, or in `src/app/[locale]/todos/page.test.tsx` if the route module renders in jsdom (the builder's call).
  - They cover:
    - the list, the empty state, the loading state, and the error state with its retry;
    - the filter tabs, sort and order: the request sent, the URL, and the return to page 1;
    - the page links, and the move to the previous page after deleting the last todo on a later page;
    - completion: the new state shown at once, the server's state restored and a toast when the request fails;
    - inline edit: Enter saves, Escape cancels, and a 422 shows under the field;
    - delete: after confirming, and not after cancelling;
    - create: the request, the list refreshed, a 422 under the field, and a toast for other errors.
- **`create-todo-form.test.tsx`** is rewritten on MSW. It has no `vi.mock` left.
- **The existing unit tests stay.** `theme-toggle` and `locale-switcher` may keep replacing `next-themes` and the i18n navigation, because those are third-party boundaries, not our API.

### The web test rules (recorded in 0016)

1. **Three kinds:** unit (pure functions, shared components), integration (a feature screen with only HTTP faked) and e2e (critical flows on the real system). Integration is the main kind.
2. **Placement:**
   - Unit and integration tests sit beside the code as `*.test.ts(x)`.
   - E2e tests are in `test/e2e/tests/*.spec.ts`.
   - Shared test code is in `src/testing/`.
3. **What a test sees:**
   - Queries by role, label or text, as a user finds things.
   - Interaction through `@testing-library/user-event`.
   - No snapshot tests.
4. **Fakes:**
   - HTTP only through MSW handlers typed from the OpenAPI.
   - An unhandled request fails the test.
   - Our own modules are never `vi.mock`ed.
   - Third-party boundaries jsdom lacks (`next/navigation`, `next-themes`) may be replaced.
5. **Independence:**
   - Each test renders with a new `QueryClient` and declares its own handlers.
   - E2e tests create their own data and look only at it.
6. **Names:** `test("…")` starts with a verb in lower case and states the behaviour (`"shows a toast when the delete fails"`).

### Commands and records

- **Make targets:**
  - `make test-e2e` is new.
  - `make build` builds both images.
  - `make web-install` and `make web-lint` also cover `test/e2e`.
- **Done gate** (CLAUDE.md and 0017): a change to the API or the web also passes `make test-e2e`.
- **Records:**
  - **0014:** the web image and the migration image, the latter also for the pipeline.
  - **0015:** the e2e run as built.
  - **0016:** the web test rules and the e2e project.
  - **0020:** tests point to 0016.
  - **0021:** the integration tests.
  - **CLAUDE.md:** the commands, the done gate, and the index lines.

## Calls made after the builder check

These are my calls, not the owner's:

- The web builder runs on Debian (`node:26-trixie-slim`), not Alpine, so native addons match the runtime's libc.
- `make test-e2e` runs `build`, then `run --rm e2e`, then `down`. It does not use `up --exit-code-from`.
- `trace: "retain-on-failure"` everywhere.
- E2e labels are written per locale in the tests.

## Left to the builder

- The exact digests. How the runner installs its dependencies (pnpm as in the web image). The compose mechanics for reusing `compose.yaml`'s postgres without its port.
- How openapi-fetch's relative base URL (`/api/v1`) resolves under Vitest. Node's fetch cannot resolve a relative URL. Solve it in the test setup, without changing what the browser sends.
- The `next/navigation` helper or library, and where the screen tests live (see above).
- How the e2e tests tell apart the Active and Completed lists, which other tests' todos share.
