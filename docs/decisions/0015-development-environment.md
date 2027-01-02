# 0015. Development environment

Status: accepted, 2026-12-27; the web port added, 2027-01-01; `API_ORIGIN` for the web, 2027-01-01. The e2e part comes with the web production image.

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
- E2E, with the frontend: `deployments/compose.e2e.yaml` includes `compose.yaml` and adds a one-shot migrate, the API and web production images, and a Playwright runner. It runs in its own ephemeral project with no host ports; `make test-e2e` brings it up with `--exit-code-from e2e` and removes it with its volumes.
- Docker runtimes: OrbStack and Docker Desktop work; colima likely needs `TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock` for integration tests (unverified).

## Why

Hot reload is much faster on the host than through bind mounts, and parallel agents need isolated databases and ports. Another project's PostgreSQL already holds port 5432 on the owner's machine, which is why slots skip busy ports.

## Where it lives

- `scripts/env.sh`, `deployments/compose.yaml`, `.env.development`, `.air.toml`, `Makefile` (`env-up`, `env-down`, `urls`, `dev`, `migrate`, `web-dev`).
