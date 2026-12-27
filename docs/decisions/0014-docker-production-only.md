# 0014. Docker builds only production images

Status: accepted, 2026-12-27.

## Decision

- Each binary has one production Dockerfile with two stages:
  - a builder on the Go image (`golang:1.27.5-alpine`) with BuildKit cache mounts for the module and build caches, building a static binary with `CGO_ENABLED=0`, `-trimpath` and `-ldflags "-s -w -X main.version=${VERSION}"`;
  - `gcr.io/distroless/static-debian13:nonroot` running it as `ENTRYPOINT`.
- Both base images are pinned by their multi-arch digest.
- There is no `HEALTHCHECK`: distroless has no shell, and the platform probes `/livez` and `/readyz`.
- Only the files the build needs enter the context: an allowlist in `Dockerfile.dockerignore`, without test files.
- `make build` tags the image `<module>-api:<git describe>`, falling back to `dev`.
- Development never runs in a container: no development targets, no source bind mounts, no air in Docker (0015).
- Migrations are never run at API startup; production runs them as a separate one-shot step, defined with the deployment.

## Why

The owner wants Docker for what it is best at. A two-stage build gives a small, reproducible, non-root image without depending on the host's toolchain.

## Where it lives

- `build/package/api/Dockerfile`, `build/package/api/Dockerfile.dockerignore`, `Makefile` (`build`), `cmd/api/main.go` (`version`).
- To come: the web image (Next.js standalone, same two-stage idea), SBOM and provenance, image scanning and digest updates in CI.
