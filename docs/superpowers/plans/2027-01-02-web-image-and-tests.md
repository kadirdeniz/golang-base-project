# The Web Image, the E2e Run and the Web Test Flow: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add three things:
- a production image for the web app;
- an e2e run of the whole system, with migrations run by `goose-docker` and Playwright driving the web UI;
- integration tests for the todos screen, with the API faked through MSW.

**Architecture:**
- **Web integration tests:** each test renders the real components, the real TanStack Query and the real openapi-fetch client. Only HTTP is faked, with MSW handlers typed from the OpenAPI.
- **Web image:** a two-stage Next.js standalone build that runs on distroless Node.
- **E2e run:** `deployments/compose.e2e.yaml` runs postgres → migrate (`goose-docker`) → api → web → a Playwright runner, in its own Compose project with no host ports. `make test-e2e` builds everything, runs the runner with `compose run` and removes everything afterwards.

**Tech Stack:** Vitest 5, Testing Library, MSW 3, openapi-msw 2, Next.js 16 standalone, Docker/BuildKit, Compose v5, goose-docker 3.28.0, Playwright 1.66.1.

**Spec:** `docs/superpowers/specs/2027-01-02-web-image-and-tests-design.md`. Read it first: the plan argues from it. Also read CLAUDE.md and the records it names: 0014, 0015, 0016, 0017, 0020 and 0021.

## Global Constraints

**Writing in the repository**
- Everything written into the repository is English.
- No comments in code or configuration, except what a tool needs (0007).
- Never edit generated files: `web/src/types/api.ts`, `web/src/components/ui/*`, `api/*`.
- Commits follow Conventional Commits, with scopes `web`, `build`, `test`, `docs`. Each message ends with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never push.

**Dependencies**
- New dependencies are added at their latest release with pnpm's caret range (0020): `msw` (3.0.13 today) and `openapi-msw` (2.1.1 today).
- The one exception is `@playwright/test`, pinned exactly to `1.66.1`, because it must match the runner image `mcr.microsoft.com/playwright:v1.66.1-noble`.
- pnpm is `12.16.1`, the web's `packageManager`. Installs use `--frozen-lockfile`. If a dependency has a build script pnpm stops on, add it to `allowBuilds` as `false`.

**Images**
- Every base image is pinned by its multi-arch index digest. Read it with `docker buildx imagetools inspect <ref>`, the `Digest:` line.
  - `node:26-trixie-slim`, the web builder. Node 26 has no corepack: install pnpm with `npm install -g pnpm@12.16.1`.
  - `gcr.io/distroless/nodejs26-debian13:nonroot`, the web runtime.
  - `ghcr.io/kukymbr/goose-docker:3.28.0`, the migrations.
  - `mcr.microsoft.com/playwright:v1.66.1-noble`, the e2e runner.
- There is no `HEALTHCHECK` in our images.

**Web code and tests**
- The web ESLint rules stand:
  - import direction shared → features → app (`src/testing` is unrestricted);
  - kebab-case file names;
  - Prettier with `semi: false`.
- Web test rules (spec, "The web test rules"):
  - Use only user-facing queries: role, label, text.
  - Interact through `@testing-library/user-event`.
  - No snapshots.
  - Fake HTTP only with MSW. An unhandled request fails the test.
  - Never `vi.mock` our own modules. Only third-party boundaries may be replaced: `next/navigation`, `next-themes`, and the next-intl navigation that the existing unit tests already replace.
  - Each test renders with a new `QueryClient`.
  - Names are `test("<verb in lower case> …")`.

**Docker resources**
- Never touch Docker resources that belong to another Compose project. The container `deployments-postgres-1` belongs to another project: leave it alone.
- The e2e Compose project is always `<checkout's env.sh project>-e2e`.

**Style**
- Keep it simple, as the owner wants. Use Fiber, pnpm, Compose, MSW and Playwright directly. Add no layer, helper or rule the spec does not name.

## Review Focus

1. **An e2e run while the checkout's development environment is up.** It leaves that environment's database, containers and ports untouched. Two checkouts' e2e runs never share containers, networks or volumes. Pinned in Task 4, Step 7.
2. **A failing e2e test.** `make test-e2e` exits non-zero, still removes every container and volume it created, and leaves the HTML report and a trace on the host. Pinned in Task 4, Step 6.
3. **The web container with no reachable API.** It still serves `/en`, `/tr` and `/en/todos` and keeps running; the API path answers an error instead of the process crashing. Pinned in Task 3, Step 4.
4. **The machine's time zone and locale.** The "Added …" date in an integration test reads the same on any machine: Vitest runs with `TZ=UTC`, and tests use fixed `createdAt` values. Pinned in Task 1, Step 3, and Task 2, Step 1.
5. **A request the test did not declare.** It fails the test with MSW's unhandled-request error, instead of passing silently or hanging. Pinned in Task 1, Step 6.

---

### Task 1: The web integration-test foundation and the create form on MSW

**Files:**
- Modify: `web/package.json`, `web/pnpm-lock.yaml` (add `msw` and `openapi-msw` as dev dependencies)
- Modify: `web/vitest.config.mts` (`TZ=UTC` for the test run)
- Modify: `web/src/testing/setup-tests.ts`
- Create: `web/src/testing/mocks/server.ts`
- Create: `web/src/testing/data-generators.ts`
- Create: `web/src/testing/test-utils.tsx`
- Create: `web/src/testing/navigation.ts`, unless a maintained library covers the App Router's `useSearchParams` (spec, "Web integration tests")
- Modify (rewrite): `web/src/features/todos/components/create-todo-form.test.tsx`
- Modify: `docs/decisions/0016-tests.md` (add a "Web" section with the six web test rules and the placement), `docs/decisions/0020-web-foundation.md` (its Tests section points to 0016), `docs/decisions/0021-web-data-access.md` (its Tests section: MSW, no `vi.mock` of our modules)

**Interfaces:**
- Produces:
  - `server` from `@/testing/mocks/server`: `setupServer()` with no default handlers.
  - `http` from `@/testing/mocks/server`: `createOpenApiHttp<paths>({ baseUrl: "/api/v1" })`, the typed handler factory. Tests write `http.get("/todos", …)`, `http.post("/todos", …)`, `http.patch("/todos/{todoId}", …)` and `http.delete("/todos/{todoId}", …)`.
  - `todo(overrides?: Partial<Todo>): Todo` from `@/testing/data-generators`, where `Todo = components["schemas"]["todo.Response"]`. Its defaults:
    - `id: crypto.randomUUID()`;
    - `title: "Buy milk"`;
    - not completed;
    - `createdAt` and `updatedAt` `"2027-01-02T09:30:00Z"`;
    - every other member that the generated type requires.
  - `renderWithProviders(ui: React.ReactElement, options?: { locale?: "en" | "tr"; url?: string }): RenderResult` from `@/testing/test-utils`. Defaults are `locale: "en"` and `url: "/en/todos"`.
    - It sets the jsdom URL with `window.history.replaceState` before rendering.
    - It renders inside `NextIntlClientProvider` with that locale's messages, a new `QueryClient({ defaultOptions: { queries: { retry: false } } })` and sonner's `Toaster`.
  - `setup-tests.ts` does the following:
    - starts `server` before all tests with `onUnhandledRequest: "error"`;
    - resets its handlers after each test and closes it after all tests;
    - replaces `next/navigation` so that `useSearchParams` follows `window.location.search` and re-renders on `history.pushState`, `history.replaceState` and `popstate`, with the module's other exports kept through `importOriginal`;
    - lets openapi-fetch's relative base URL `/api/v1` resolve against `window.location.origin` under Node's fetch, without changing `web/src/lib/api-client.ts`. For example, a `Request` subclass on `globalThis` that resolves a relative string input.

- [ ] **Step 1: Add the dependencies.** Run `pnpm --dir web add -D msw openapi-msw`, then `make web-install`.
  - Expected: the lockfile is updated and the install finishes with `--frozen-lockfile`.

- [ ] **Step 2: Write the failing tests.** Rewrite `create-todo-form.test.tsx` with `renderWithProviders(<CreateTodoForm />)` and no `vi.mock`. Each test declares its answers with `server.use(http.post("/todos", …))`, and reads the request body inside the handler. The tests:
  - `test("rejects a blank title without sending a request")`:
    - type `"   "`, click **Add**;
    - expect the text `Enter a title.`, and `aria-invalid="true"` on the **New todo** textbox;
    - no handler is declared, so a request would fail the test.
  - `test("sends the title and clears the field")`:
    - the handler records the body and answers 201 with `todo({ title: "Buy milk" })`;
    - type `Buy milk`, click **Add**;
    - expect the recorded body to equal `{ title: "Buy milk" }`, and the textbox value to become `""`.
  - `test("shows the API's 422 under the field")`:
    - the handler answers 422 with `{ type: "/problems/validation-error", title: "…", status: 422, requestId: "r1", errors: [{ pointer: "#/title", code: "too_long" }] }`, completed with any members the generated problem type requires;
    - expect the text `Keep the title to 200 characters or fewer.`
  - `test("shows a toast when the request fails")`:
    - the handler answers 500 with a problem body;
    - expect the text `The todo could not be added. Try again.`

- [ ] **Step 3: Run the tests and see them fail.** Run `pnpm --dir web test src/features/todos/components/create-todo-form.test.tsx`.
  - Expected: FAIL, because `@/testing/test-utils` and `@/testing/mocks/server` do not exist.

- [ ] **Step 4: Implement `src/testing/`** (Interfaces above), and set `TZ=UTC` for the test run in `vitest.config.mts`.

- [ ] **Step 5: Run the whole web suite and see it pass.** Run `make web-test`, then `make web-lint`.
  - Expected: every test file passes, including the unchanged unit tests. Lint, format and typecheck pass.

- [ ] **Step 6: Prove that an undeclared request fails a test.** Delete the `server.use(...)` line from `"sends the title and clears the field"` and run the file.
  - Expected: FAIL, with MSW's unhandled-request error for `POST /api/v1/todos`.
  - Restore the line, run again, and expect PASS.

- [ ] **Step 7: Update the records.**
  - **0016:** a "Web" section with the six rules of the spec's "The web test rules", `src/testing/`'s contents and the commands (`make web-test`).
  - **0020:** its Tests section says the web follows 0016's web rules, and that `src/testing/` holds the setup, the MSW server, the data generators and `renderWithProviders`.
  - **0021:** its Tests section describes the MSW form test instead of `vi.mock`, and drops "No MSW".
  - Add each record's dated status note, the same way the existing notes are written.

- [ ] **Step 8: Commit.** Message: `test(web): fake the API with MSW and test the create form through it`.

---

### Task 2: The todos screen's integration tests

**Files:**
- Create: `web/src/features/todos/components/todos-screen.test.tsx`. If `TodosPage` from `web/src/app/[locale]/todos/page.tsx` renders in jsdom, create `web/src/app/[locale]/todos/page.test.tsx` instead and render the page. Record the choice in 0021.
- Modify, only when a test exposes a bug: the component under test, in its own `fix(web): …` commit.

**Interfaces:**
- Consumes: from Task 1, `server`, `http`, `todo()`, `renderWithProviders`, and the `next/navigation` replacement.
- Renders: `<><CreateTodoForm /><TodosToolbar /><TodosList /></>`, or the page.
- The list `GET /todos` sends the parameters that `toTodosQuery` produces (`web/src/features/todos/utils/todos-query.ts`).
  - Handlers read them from `new URL(request.url).searchParams`.
  - A test checks the last request its handler saw.

- [ ] **Step 1: Write the tests.** One `test(...)` per flow. The names and the assertions:
  - **`"shows the first page with each todo's added date and the count"`**
    - GET answers `items: [todo({ title: "Buy milk", createdAt: "2027-01-02T09:30:00Z" })]`, `total: 1`, `page: 1`, `limit: 20`.
    - The list named **Todos** has one item with `Buy milk` and `Added Jan 2, 2027`.
    - `1 todo` is shown.
  - **`"shows the empty state when there are no todos"`**
    - `items: []`, `total: 0`.
    - Expect `No todos yet`.
  - **`"shows a loading state until the todos arrive"`**
    - The handler waits on a promise the test resolves.
    - First an element with `aria-busy="true"`; after resolving, the **Todos** list.
  - **`"shows the error state and loads again on retry"`**
    - The first GET answers 500 and the second answers one todo.
    - Expect `Your todos could not be loaded`; click **Try again**; expect the todo.
  - **`"filters by completion and goes back to the first page"`**
    - Start at `url: "/en/todos?page=2"` and click the **Completed** tab.
    - The last request has `completed=true` and page 1, and `window.location.search` is `?completed=true`.
    - Then click **Active** and expect `completed=false`.
  - **`"sorts by title from A to Z, then reverses the order"`**
    - Choose **Title** in **Sort by**. The request has `sort=title` and `order=asc`, and the order button reads `A to Z`.
    - Click it. The request has `order=desc`, and the URL is `?sort=title&order=desc`.
  - **`"moves to another page and keeps the current one on screen while it loads"`**
    - The first GET answers `total: 45`. The page-2 GET waits on a promise.
    - Click the link to page 2. The list keeps its items with `aria-busy="true"`, and the URL has `page=2`.
    - Resolve the promise. Page 2's items are shown.
  - **`"shows the previous page after deleting the last todo on a later page"`**
    - Start at `url: "/en/todos?page=3"`. Page 3 answers one todo with `total: 41`.
    - Click **Delete “…”**, then **Delete** in the dialog. DELETE is sent for that id.
    - The URL has `page=2`, and a GET for page 2 follows.
  - **`"completes a todo"`**
    - PATCH records its body and answers the completed todo.
    - Check the todo's checkbox, named by its title.
    - The body equals `{ completed: true }`, and the list is fetched again.
  - **`"shows the new state at once and restores it when completing fails"`**
    - PATCH waits on a promise, then answers 500.
    - The checkbox is checked before the answer.
    - After the answer it is unchecked, and `The todo could not be updated. Try again.` is shown.
  - **`"saves an edited title with Enter and discards it with Escape"`**
    - Click **Edit “Buy milk”**, replace the **Title** textbox's text with `Buy oat milk` and press Enter. The PATCH body equals `{ title: "Buy oat milk" }`.
    - Edit again, type, and press Escape. No second PATCH is recorded, and the title is unchanged.
  - **`"shows the API's 422 under an edited title"`**
    - PATCH answers a 422 problem with `pointer: "#/title"` and `code: "too_long"`.
    - Expect `Keep the title to 200 characters or fewer.`
  - **`"deletes a todo only after confirming"`**
    - Click **Delete “Buy milk”**, then **Cancel**. No DELETE is recorded.
    - Open the dialog again and click **Delete**. DELETE is recorded once, and the list is fetched again.
  - **`"adds a todo and refreshes the list"`**
    - POST answers 201. The list GET is called again after it, and the new todo is shown.

- [ ] **Step 2: Run them.** Run `pnpm --dir web test src/features/todos`.
  - Expected: PASS. A failing test is either a wrong test (fix the test) or a bug. A bug is fixed in the component in its own commit, `fix(web): <what>`, and named in the task report.

- [ ] **Step 3: Check the suite runs the same way every time.** Run `make web-test` three times, and once with `TZ=America/New_York make web-test`.
  - Expected: all pass, every time.

- [ ] **Step 4: Commit.** Message: `test(web): cover the todos screen with integration tests`.

---

### Task 3: The web production image

**Files:**
- Modify: `web/next.config.ts` (`output: "standalone"`).
- Create: `build/package/web/Dockerfile` and `build/package/web/Dockerfile.dockerignore`.
  - The context is the repository root, with an allowlist.
  - Only `web/` enters, without `node_modules`, `.next`, `*.test.*` or `src/testing`.
- Modify: `Makefile`.
  - `build` builds both images: `<module>-api:$(VERSION)` and `<module>-web:$(VERSION)`.
  - `API_ORIGIN ?= http://api:8080` is passed as a build argument.
- Modify: `web/package.json`. Change the `start` script to run the standalone server, but only if `next start` refuses the standalone output.
- Modify: `docs/decisions/0014-docker-production-only.md`.
  - Add the web image: its stages, base images, `API_ORIGIN` as a build argument and its tag.
  - Cut "the web image" from "To come".
- Modify: `CLAUDE.md`. The `make build` line says it builds both images.

**Interfaces:**
- Produces:
  - the image `<module>-web:<version>`, listening on `0.0.0.0:3000` (`HOSTNAME`, `PORT`);
  - `ARG API_ORIGIN`, used by Task 4's Compose file.
- **Builder stage:** `node:26-trixie-slim`.
  - `npm install -g pnpm@12.16.1`.
  - `pnpm install --frozen-lockfile`, with a BuildKit cache mount on the pnpm store.
  - `pnpm build`, with `API_ORIGIN` and `NEXT_TELEMETRY_DISABLED=1` set.
- **Runtime stage:** `gcr.io/distroless/nodejs26-debian13:nonroot`.
  - Copy `.next/standalone` to the working directory and `.next/static` to `.next/static`.
  - `CMD ["server.js"]`.

- [ ] **Step 1: Build the image.** Run `make build`.
  - Expected: both images are built. `docker image ls` shows `golang-base-project-web:<version>` and `golang-base-project-api:<version>`.

- [ ] **Step 2: Serve the pages from the image.** Run `docker run --rm -d --name gbp-web-check -p 127.0.0.1:3999:3000 golang-base-project-web:<version>`.
  - `curl -s -o /dev/null -w '%{http_code}'` on `/en`, `/tr` and `/en/todos` gives `200` for each.
  - `/en` contains `<html lang="en"` and `/tr` contains `<html lang="tr"`.

- [ ] **Step 3: Check the image.**
  - `docker inspect -f '{{.Config.User}}' golang-base-project-web:<version>` shows a non-root user.
  - Record the image's size for the PR description.

- [ ] **Step 4: Run the container with no API behind it.** The container from Step 2 has no API: `api:8080` does not resolve.
  - `curl http://127.0.0.1:3999/api/v1/todos` answers 5xx, not a hang.
  - `curl /en/todos` still answers 200.
  - `docker ps` still lists `gbp-web-check`.
  - Stop the container.

- [ ] **Step 5: Check that nothing else broke.** Run `make web-build`, `make web-lint` and `make web-test`.
  - Expected: all pass.

- [ ] **Step 6: Update the records** (0014, CLAUDE.md), then commit. Message: `build(web): add the production image`.

---

### Task 4: The e2e run

**Files:**
- Create: `deployments/compose.e2e.yaml`
- Create:
  - `test/e2e/package.json`, exact `@playwright/test@1.66.1`, plus `typescript`;
  - `test/e2e/pnpm-lock.yaml`;
  - `test/e2e/pnpm-workspace.yaml`, only if pnpm needs `allowBuilds`;
  - `test/e2e/tsconfig.json`;
  - `test/e2e/playwright.config.ts`;
  - `test/e2e/global-setup.ts`;
  - `test/e2e/Dockerfile`;
  - `test/e2e/.dockerignore`;
  - `test/e2e/tests/smoke.spec.ts`;
  - the Prettier settings `test/e2e` checks against (the web's, `semi: false`).
- Modify: `scripts/env.sh`. Add an `e2e` command.
- Modify: `Makefile`.
  - `test-e2e: ## Run the e2e tests against the production images` runs `scripts/env.sh e2e`.
  - `web-install` also installs `test/e2e`.
  - `web-lint` also type-checks `test/e2e` and checks its formatting.
  - Update `.PHONY`.
- Modify: `.gitignore`. Add `test/e2e/node_modules/`, `test/e2e/playwright-report/` and `test/e2e/test-results/`.
- Modify:
  - 0014: the migration image and the pipeline;
  - 0015: the e2e run as built;
  - 0016: the e2e project;
  - 0017 and `CLAUDE.md`: `make test-e2e` in the commands and in the done gate ("a change to the API or the web also passes `make test-e2e`").

**Interfaces:**
- Consumes: Task 3's web image (`build/package/web/Dockerfile`, `ARG API_ORIGIN`) and the API image (`build/package/api/Dockerfile`).
- `scripts/env.sh e2e` loads `.env.development` as `up` does and uses Compose project `"$project-e2e"`. It runs:

  ```
  docker compose -p "$project-e2e" --env-file "$root/.env.development" -f "$root/deployments/compose.e2e.yaml" build
  docker compose ... run --rm e2e        # its exit code is the result
  docker compose ... down --volumes --remove-orphans   # always runs
  ```

  It exits with the `run` command's exit code. Do not use `up --exit-code-from`, which stops the run when `migrate` exits (spec).
- `compose.e2e.yaml` has these services, with no `ports` anywhere:
  - **`postgres`:** `compose.yaml`'s service without its host port and without its named volume. For example, `extends` with `ports: !reset []`.
  - **`migrate`:**
    - image `ghcr.io/kukymbr/goose-docker:3.28.0@sha256:…`;
    - `../internal/adapters/database/migrations:/migrations:ro`;
    - `GOOSE_DRIVER: postgres`;
    - `GOOSE_DBSTRING: postgres://${DB_USER}:${DB_PASSWORD}@postgres:5432/${DB_NAME}?sslmode=disable`;
    - depends on `postgres` being `service_healthy`.
  - **`api`:**
    - built from `build/package/api/Dockerfile` with context `..`;
    - `env_file: ../.env.development`;
    - `environment: DB_HOST: postgres, DB_PORT: "5432", LOG_FORMAT: json`;
    - depends on `migrate` being `service_completed_successfully`.
  - **`web`:**
    - built from `build/package/web/Dockerfile` with context `..`;
    - `args: API_ORIGIN: http://api:8080`;
    - depends on `api`.
  - **`e2e`:**
    - built from `../test/e2e`;
    - `environment: BASE_URL: http://web:3000, CI: ${CI:-}`;
    - bind mounts `../test/e2e/playwright-report` and `../test/e2e/test-results` to the same paths under the runner's working directory;
    - depends on `web`;
    - follows Playwright's Docker guidance for Chromium (`ipc: host` or a larger `shm_size`).
- `test/e2e/Dockerfile`:
  - `FROM mcr.microsoft.com/playwright:v1.66.1-noble@sha256:…`;
  - `npm install -g pnpm@12.16.1`;
  - copy the manifests, then `pnpm install --frozen-lockfile`, then copy the rest;
  - `CMD ["pnpm", "exec", "playwright", "test"]`.
- `playwright.config.ts`:
  - `testDir: "tests"`, `fullyParallel: true`;
  - `retries: process.env.CI ? 1 : 0`;
  - `use: { baseURL: process.env.BASE_URL ?? "http://web:3000", trace: "retain-on-failure" }`;
  - one `chromium` project;
  - `reporter: [["list"], ["html", { open: "never" }]]`;
  - `globalSetup: "./global-setup.ts"`.
- `global-setup.ts` polls `${BASE_URL}/api/v1/todos` every second until it answers 200, and throws after 60 s.

- [ ] **Step 1: Write the smoke tests.** In `tests/smoke.spec.ts`:
  - `test("redirects the root to English")`: `page.goto("/")`, then `expect(page).toHaveURL(/\/en$/)`.
  - `test("switches to Turkish from the header")`: on `/en`, open the locale switcher and pick Türkçe, the option's label in `tr.json`. Then `expect(page).toHaveURL(/\/tr$/)` and `expect(page.locator("html")).toHaveAttribute("lang", "tr")`.
  - Find the elements by role and accessible name, using the names `web/messages/en.json` gives the header's controls.

- [ ] **Step 2: Build the e2e project and the Compose file.** Add `compose.e2e.yaml`, `scripts/env.sh e2e` and the make targets (Interfaces above). Run `make web-install` and `make web-lint`.
  - Expected: both pass, and `make web-lint` now covers `test/e2e`.

- [ ] **Step 3: Run the e2e tests.** Run `make test-e2e`.
  - Expected: the images build, migrate exits 0, and Playwright reports `2 passed`. The make target exits 0.

- [ ] **Step 4: Check that nothing is left behind.** Both commands, filtered with `label=com.docker.compose.project=golang-base-project-e2e-e2e`, must print nothing:
  - `docker ps -a --filter …`
  - `docker volume ls --filter …`

- [ ] **Step 5: Run it a second time.** Run `make test-e2e` again right away.
  - Expected: `2 passed`, exit 0.

- [ ] **Step 6: Prove a failure is reported** (Review Focus 2). Change the smoke test's expected URL to `/\/de$/` and run `make test-e2e`.
  - The target exits non-zero.
  - `test/e2e/playwright-report/index.html` exists, and a `trace.zip` exists under `test/e2e/test-results/`.
  - Step 4's checks print nothing.
  - Revert the change.

- [ ] **Step 7: Prove an e2e run leaves the development environment alone** (Review Focus 1).
  1. With this worktree's environment up (`make env-up`), run `make migrate`.
  2. Insert one todo through `make dev` and `curl -X POST` to the address `make urls` prints. Stop air.
  3. Run `make test-e2e`.
  4. Check that the development Postgres container is still running, and that its `todos` table still holds exactly that one row. Use `docker exec <dev postgres container> psql -U app -d app -tc 'select count(*) from todos'`.
  5. Check that `make urls` prints the same ports as before.

- [ ] **Step 8: Update the records, then commit.**
  - **0014:**
    - migrations run as the one-shot `ghcr.io/kukymbr/goose-docker:3.28.0`, pinned by digest, with the migrations folder mounted at `/migrations` and `GOOSE_DRIVER` and `GOOSE_DBSTRING`;
    - the pipeline and production run it the same way before the new API starts;
    - its goose is 3.28 while `go.mod` has 3.30.2, and plain SQL migrations read the same in both;
    - the owner's call: no migration image of our own.
  - **0015:** the E2E bullet as built (`scripts/env.sh e2e`, the project name, the three Compose steps and why not `up --exit-code-from`).
  - **0016:** the e2e project (`test/e2e` layout, per-locale labels in the tests, unique titles, Chromium, retries only in CI, `retain-on-failure` traces, the bind-mounted report).
  - **0017 and CLAUDE.md:** `make test-e2e` in the commands and in the done gate.

  Message: `test: run the e2e tests against the production images`.

---

### Task 5: The todos e2e flow in both locales

**Files:**
- Create: `test/e2e/tests/todos.spec.ts`

**Interfaces:**
- Consumes: Task 4's run (`make test-e2e`) and its config.
- Labels are a table per locale (`en`, `tr`) in the spec file, copied from `web/messages/{en,tr}.json`:
  - the **New todo** textbox;
  - **Add**;
  - the tabs **All**, **Active** and **Completed**;
  - **Edit “{title}”** and the **Title** textbox;
  - **Delete “{title}”** and the dialog's **Delete**.

  Name the ICU arguments with template literals.

- [ ] **Step 1: Write the test.** For each locale, add `test("creates, completes, edits and deletes a todo (<locale>)")`:
  1. Set `const title = \`e2e ${crypto.randomUUID()}\``.
  2. Go to `/<locale>/todos`, fill the new-todo textbox with `title` and click Add. Expect a list item with `title`.
  3. Check the checkbox named `title` and wait for its PATCH to answer.
  4. Click Completed: the item is visible. Click Active: no item with `title`. Click All.
  5. Click Edit “title”, fill the Title textbox with `${title} edited` and press Enter. Expect the edited item.
  6. Click Delete “… edited” and confirm. Expect no item with the edited title.

  Only the test's own `title` is looked at. Other tests' todos may share the list.

- [ ] **Step 2: Run the e2e tests.** Run `make test-e2e`.
  - Expected: `4 passed`, exit 0.

- [ ] **Step 3: Run the whole done gate for the branch.** Run, in order:
  - `make fmt`, `make lint`, `make test`, `make build`;
  - `make generate`, then `git status --porcelain`, which must print nothing;
  - `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`;
  - `make web-lint`, `make web-test`, `make web-build`, `make test-e2e`.

  Expected: all pass. Paste each command's last lines into the task report.

- [ ] **Step 4: Commit.** Message: `test: cover the todos flow end to end in both locales`.
