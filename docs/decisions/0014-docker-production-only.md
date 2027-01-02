# 0014. Docker builds only production images

Status: accepted, 2026-12-27.

## Decision

- Each binary, and the web app, has one production Dockerfile with two stages. The API's:
  - a builder on the Go image (`golang:1.27.5-alpine`) with BuildKit cache mounts for the module and build caches, building a static binary with `CGO_ENABLED=0`, `-trimpath` and `-ldflags "-s -w -X main.version=${VERSION}"`;
  - `gcr.io/distroless/static-debian13:nonroot` running it as `ENTRYPOINT`.
- The web image's:
  - a builder on `node:26-trixie-slim` (no corepack, so `npm install -g pnpm@12.16.1`), running `pnpm install --frozen-lockfile` with a BuildKit cache mount on the pnpm store, then `pnpm build` with `output: "standalone"`;
  - `gcr.io/distroless/nodejs26-debian13:nonroot` running `node server.js` from the standalone output on `0.0.0.0:3000`.
  - `API_ORIGIN` is a build argument (default `http://api:8080`), because Next bakes the rewrite destination into the build.
- All base images are pinned by their multi-arch digest.
- There is no `HEALTHCHECK`: distroless has no shell, and the platform probes `/livez` and `/readyz`.
- Only the files the build needs enter the context: an allowlist in `Dockerfile.dockerignore`, without test files.
- `make build` builds both images and tags them `<module>-api:<git describe>` and `<module>-web:<git describe>`, falling back to `dev`; the web build gets `API_ORIGIN` from the Makefile.
- Development never runs in a container: no development targets, no source bind mounts, no air in Docker (0015).
- Migrations are never run at API startup; production runs them as a separate one-shot step, defined with the deployment.

## Why

The owner wants Docker for what it is best at. A two-stage build gives a small, reproducible, non-root image without depending on the host's toolchain.

## Where it lives

- `build/package/api/` and `build/package/web/` (`Dockerfile`, `Dockerfile.dockerignore`), `web/next.config.ts`, `Makefile` (`build`), `cmd/api/main.go` (`version`).
- To come: SBOM and provenance, image scanning and digest updates in CI.
