# 0014. Docker builds only production images

Status: accepted, 2026-12-27; the web image and the migration step, 2027-01-02.

## Decision

- Each binary, and the web app, has one production Dockerfile with two stages. The API's:
  - a builder on the Go image (`golang:1.27.5-alpine`) with BuildKit cache mounts for the module and build caches, building a static binary with `CGO_ENABLED=0`, `-trimpath` and `-ldflags "-s -w -X main.version=${VERSION}"`;
  - `gcr.io/distroless/static-debian13:nonroot` running it as `ENTRYPOINT`.
- The web image's:
  - a builder on `node:26-trixie-slim` (no corepack, so `npm install -g pnpm@12.16.1`), running `pnpm install --frozen-lockfile` with a BuildKit cache mount on the pnpm store, then `pnpm build` with `output: "standalone"`;
  - `gcr.io/distroless/nodejs26-debian13:nonroot` running `node server.js` from the standalone output on `0.0.0.0:3000`.
  - `API_ORIGIN` is a build argument (default `http://api:8080`), because Next bakes the rewrite destination into the build; `make build API_ORIGIN=<origin>` overrides it.
- All base images are pinned by their multi-arch digest.
- There is no `HEALTHCHECK`: distroless has no shell, and the platform probes `/livez` and `/readyz`.
- Only the files the build needs enter the context: an allowlist in `Dockerfile.dockerignore`, without test files, `web/.env*` and `web/**/*.pem` (gitignored, and `next build` would load the `.env*` values into the image).
- `make build` builds both images and tags them `<module>-api:<git describe>` and `<module>-web:<git describe>`, falling back to `dev`; the web build gets `API_ORIGIN` from the Makefile.
- Development never runs in a container: no development targets, no source bind mounts, no air in Docker (0015).
- Migrations are never run at API startup; they run as a separate one-shot step before the new API starts.
  - The step is the image `ghcr.io/kukymbr/goose-docker:3.28.0`, pinned by digest, with `internal/adapters/database/migrations` mounted read-only at `/migrations` and `GOOSE_DRIVER` and `GOOSE_DBSTRING` set. It runs `up` and exits.
  - The e2e run, the pipeline and production run it the same way (0015).
  - Its goose is 3.28 while `go.mod` has 3.30.2; plain SQL migrations read the same in both.
  - The owner's call: no migration image of our own.

## Why

The owner wants Docker for what it is best at. A two-stage build gives a small, reproducible, non-root image without depending on the host's toolchain.

## Where it lives

- `build/package/api/` and `build/package/web/` (`Dockerfile`, `Dockerfile.dockerignore`), `web/next.config.ts`, `Makefile` (`build`), `cmd/api/main.go` (`version`).
- To come: SBOM and provenance, image scanning and digest updates in CI.
