---
paths:
  - "Makefile"
  - "scripts/**"
  - "deployments/**"
  - "build/**"
  - ".env*"
  - ".air.toml"
---

## Toolchain

- Use Go 1.27.5. Take a patch release when govulncheck reports standard-library vulnerabilities. Use pgx v5.14.1 or later. Add a dependency at its latest release.
- Run wire, swag, goose and air through the go.mod `tool` directive (`go tool <name>`).
- Install golangci-lint v2.15.0 and mockery v3.9.1 as pinned binaries under `bin/`, installed by the Makefile.
- Commit the generated files: `api/` (swag), `cmd/api/wire_gen.go` (Wire), `test/mocks/` (mockery) and `web/src/types/api.ts` (openapi-typescript from `api/swagger.json`). Never edit them; run `make generate`, which must leave no diff. It runs `make web-install` first.
- Open: one install path for all tools (`go tool` for mockery, govulncheck and lefthook, a binary only for golangci-lint). Wire is archived upstream and swag v2 is still a release candidate; both are kept for now.

## Gate commands

- `make fmt` formats the code with golangci-lint.
- `make lint` checks Wire (`wire diff`) and runs golangci-lint, integration files included.
- `make test` runs the unit and the integration tests; `make test-unit` and `make test-integration` run each alone.
- `make build` builds the production images.
- `make test-e2e` runs the e2e tests against the production images. Run it for a change to the API or the web.
- `make generate` must leave `git status` clean.
- Run `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`; it must find nothing.
- Smoke-test an API change against the running API: `make migrate`, `make dev` in the background, the new endpoint's success and one failure with `curl` against the address `make urls` prints, then stop air.
- The done gate itself is in CLAUDE.md.

## Production images

- Give each binary, and the web app, one production Dockerfile with two stages, under `build/package/<name>/`.
- The API image:
  - builder on `golang:1.27.5-alpine` with BuildKit cache mounts for the module and build caches, building a static binary with `CGO_ENABLED=0`, `-trimpath` and `-ldflags "-s -w -X main.version=${VERSION}"`;
  - `gcr.io/distroless/static-debian13:nonroot` running it as `ENTRYPOINT`.
- The web image:
  - builder on `node:26-trixie-slim` (no corepack, so `npm install -g pnpm@12.16.1`), running `pnpm install --frozen-lockfile` with a BuildKit cache mount on the pnpm store, then `pnpm build` with `output: "standalone"`;
  - `gcr.io/distroless/nodejs26-debian13:nonroot` running `node server.js` from the standalone output on `0.0.0.0:3000`;
  - `API_ORIGIN` is a build argument (default `http://api:8080`), because Next bakes the rewrite destination into the build; `make build API_ORIGIN=<origin>` overrides it.
- Pin every base image by its multi-arch digest.
- Add no `HEALTHCHECK`: the platform probes `/livez` and `/readyz`.
- Keep the build context to the files the build needs: an allowlist in `Dockerfile.dockerignore`, without test files, `web/.env*` and `web/**/*.pem`.
- `make build` tags the images `<module>-api:<git describe>` and `<module>-web:<git describe>`, falling back to `dev`; the web build gets `API_ORIGIN` from the Makefile.
- Never run development in a container: no development targets, no source bind mounts, no air in Docker.
- Planned: SBOM and provenance, image scanning and digest updates in CI.

## Migrations

- Never run migrations at API startup. Run them as a separate one-shot step before the new API starts.
- The step is the image `ghcr.io/kukymbr/goose-docker:3.28.0`, pinned by digest, with `internal/adapters/database/migrations` mounted read-only at `/migrations` and `GOOSE_DRIVER` and `GOOSE_DBSTRING` set. It runs `up` and exits.
- Run it the same way in the e2e run and in production; the pipeline (planned) does too.
- Build no migration image of our own.
- Its goose is 3.28 while `go.mod` has 3.30.2; plain SQL migrations read the same in both.

## Development environment

- Develop on the host: `make dev` runs the API under air with hot reload, `make migrate` applies migrations. Compose runs only the dependencies.
- `deployments/compose.yaml` holds PostgreSQL (`postgres:18-alpine`), published on loopback only. Mailpit joins it with email verification (planned).
- `scripts/env.sh` gives every checkout and worktree its own environment:
  - the compose project is `<module>-<name>`: `<module>` is the last element of the go.mod module path, `<name>` is `main` or the worktree directory;
  - slot `n` fixes the host ports: PostgreSQL `5432 + 10n`, API `8080 + 10n`, web `3000 + 10n`. The main checkout starts at slot 0, worktrees at slot 1; a slot with a busy port is skipped, and there are ten slots;
  - slot files live in the git common directory and record the project and the checkout path; a lock serialises allocation;
  - commands: `up`, `down` (removes the volume), `urls`, `logs [service]`, `e2e`, `ls`, `prune` (removes the environments of removed checkouts), `run <command>` (starts the environment if needed, then runs the command).
- Use `make env-up`, `make env-down` and `make urls` for the checkout's environment.
- Keep non-secret values in the committed `.env.development`; keep secrets in the gitignored `.env`. Both are dotenv files (one `KEY=VALUE` per line, no shell expansion). Precedence: the caller's environment, then `.env`, then `.env.development`, and the slot's `DB_PORT`, `API_PORT` and `WEB_PORT` always last. Compose and the command see the same values.
- The environment starts when a worktree is created (see workflow.md) and on demand: `make dev`, `make migrate` and `make web-dev` go through `env.sh run`. `make web-dev` runs the web app on `WEB_PORT` with `API_ORIGIN=http://localhost:$API_PORT`, so the web forwards `/api/v1` to the checkout's API (see web-data.md).
- OrbStack and Docker Desktop work. colima likely needs `TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock` for integration tests (unverified).

## E2E run

- `make test-e2e` runs `scripts/env.sh e2e` in the Compose project `e2e-<env.sh project>` (for example `e2e-golang-base-project-main`). Two checkouts never share containers, networks or volumes, and the checkout's development environment is untouched.
- `deployments/compose.e2e.yaml` has postgres (extended from `compose.yaml`, without its host port and its named volume), a one-shot `migrate`, the API and web production images and a Playwright runner. No service publishes a port.
- The steps are `compose build` and `compose run --rm e2e`; the script exits with the `run` code. Do not use `up --exit-code-from e2e`: it stops the whole run when the one-shot `migrate` exits.
- An `EXIT` trap runs `compose down --volumes --remove-orphans`, and `INT` and `TERM` exit, so Ctrl-C cleans up too. The `down` ends in `|| true`: a failing cleanup must not replace the tests' exit code.
- When the build or the run fails, the last 200 log lines of `migrate`, `api` and `web` go to stderr before the teardown.
- The API gets `DB_USER`, `DB_PASSWORD` and `DB_NAME` from the shell, like postgres and `migrate`, so the three see the same values.
- The images (`e2e-<env.sh project>-{api,web,e2e}`) stay after a run, for the layer cache; neither `down` nor `prune` removes them. Remove them with `docker image rm` or `docker image prune`.
- The runner reaches the web at `http://frontend:3000`, a network alias of the `web` service. Keep the alias: Chromium answers `ERR_SSL_PROTOCOL_ERROR` to plain HTTP for the host `web`, while a neutral alias works. The cause is not established.

## Why

- Hot reload is much faster on the host than through bind mounts, and parallel agents need isolated databases and ports. Another project's PostgreSQL may already hold port 5432, which is why slots skip busy ports.
- The e2e project is a prefix (`e2e-<project>`), because `<project>-e2e` is also the development project of a worktree named `<name>-e2e`.
- A two-stage build gives a small, reproducible, non-root image without depending on the host's toolchain.
- Distroless has no shell, so there is no `HEALTHCHECK`.
- The web build excludes `web/.env*` because `next build` would load its values into the image.
- A migration that runs at startup races with several API instances and runs before anyone has looked at it.
- Pinned versions and committed generated code make a fresh clone build the same way and let review see generated changes.

## Where it lives

- `build/package/api/` and `build/package/web/` (`Dockerfile`, `Dockerfile.dockerignore`), `web/next.config.ts`, `cmd/api/main.go` (`version`).
- `scripts/env.sh`, `deployments/compose.yaml`, `deployments/compose.e2e.yaml`, `.env.development`, `.air.toml`.
- `Makefile` (`build`, `env-up`, `env-down`, `urls`, `dev`, `migrate`, `web-dev`, `test-e2e`, and the gate targets), `go.mod`, `.golangci.yml`.
