# 0015. Development environment

Status: accepted, 2026-12-27; the web port added, 2027-01-01; `API_ORIGIN` for the web, 2027-01-01; the e2e run, 2027-01-02.

## Decision

- Development runs on the host: `make dev` runs the API under air with hot reload, `make migrate` applies migrations. Compose runs only the dependencies.
- `deployments/compose.yaml` holds PostgreSQL (`postgres:18-alpine`), published on loopback only; Mailpit joins it with email verification.
- `scripts/env.sh` gives every checkout and worktree its own environment:
  - compose project `<module>-<name>`, where `<module>` is the last element of the go.mod module path and `<name>` is `main` or the worktree directory;
  - slot `n` fixes the host ports: PostgreSQL `5432 + 10n`, API `8080 + 10n`, web `3000 + 10n`; the main checkout starts at slot 0, worktrees at slot 1; a slot with a busy port is skipped;
  - slot files live in the git common directory and record the project and the checkout path; a lock serialises allocation;
  - commands: `up`, `down` (removes the volume), `urls`, `logs`, `ls`, `prune` (environments of removed checkouts), `run <command>` (starts the environment if needed, then runs the command).
- Environment values: `.env.development` is committed with non-secret values, `.env` is gitignored for secrets. Both are read as dotenv files (one `KEY=VALUE` per line, no shell expansion) with the precedence: the caller's environment, then `.env`, then `.env.development`, and the slot's `DB_PORT`, `API_PORT` and `WEB_PORT` always last. Compose and the command see the same values.
- The environment starts when a worktree is created (0004) and on demand: `make dev`, `make migrate` and `make web-dev` go through `env.sh run`; `make web-dev` runs the web app on `WEB_PORT` with `API_ORIGIN=http://localhost:$API_PORT`, so the web forwards `/api/v1` to the checkout's API (0020, 0021).
- E2E: `make test-e2e` runs `scripts/env.sh e2e` in the Compose project `e2e-<env.sh project>` (for example `e2e-golang-base-project-main`; a prefix, because `<project>-e2e` is also the development project of a worktree named `<name>-e2e`), so two checkouts never share containers, networks or volumes, and the checkout's development environment is untouched.
  - `deployments/compose.e2e.yaml` has postgres (from `compose.yaml`, without its host port and its named volume), a one-shot `migrate` (0014), the API and web production images and a Playwright runner; no service publishes a port.
  - The steps are `compose build` and `compose run --rm e2e`; the script exits with the `run` code. `compose down --volumes --remove-orphans` runs from an `EXIT` trap (`INT` and `TERM` exit, so Ctrl-C cleans up too). When the build or the run fails, the last 200 log lines of `migrate`, `api` and `web` go to stderr before the teardown. `up --exit-code-from e2e` is not used: it stops the whole run when the one-shot `migrate` exits.
  - The API gets `DB_USER`, `DB_PASSWORD` and `DB_NAME` from the shell like postgres and `migrate` do, so the three see the same values.
  - The images (`e2e-<env.sh project>-{api,web,e2e}`) stay after a run, for the layer cache, and neither `down` nor `prune` removes them; remove them with `docker image rm` or `docker image prune`.
  - The runner reaches the web at `http://frontend:3000`, a network alias of the `web` service: Chromium answers `ERR_SSL_PROTOCOL_ERROR` to plain HTTP for the host `web`, apparently a rule specific to that name; a neutral alias works. The cause is not established.
- Docker runtimes: OrbStack and Docker Desktop work; colima likely needs `TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock` for integration tests (unverified).

## Why

Hot reload is much faster on the host than through bind mounts, and parallel agents need isolated databases and ports. Another project's PostgreSQL already holds port 5432 on the owner's machine, which is why slots skip busy ports.

## Where it lives

- `scripts/env.sh`, `deployments/compose.yaml`, `.env.development`, `.air.toml`, `deployments/compose.e2e.yaml`, `Makefile` (`env-up`, `env-down`, `urls`, `dev`, `migrate`, `web-dev`, `test-e2e`).
