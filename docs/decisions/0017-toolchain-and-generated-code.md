# 0017. Toolchain and generated code

Status: accepted, 2026-12-27; ginkgo removed from the tools, 2026-12-30; the web's API types added to the generated files, 2027-01-01; `make test-e2e` added to the done gate, 2027-01-02.

## Decision

- Go 1.27.5; patch releases are taken when govulncheck reports standard-library vulnerabilities. pgx is v5.14.1 or later. A dependency is added at its latest release.
- Tools: wire, swag, goose and air through the go.mod `tool` directive (`go tool <name>`); golangci-lint v2.15.0 and mockery v3.9.1 as pinned binaries under `bin/`, installed by the Makefile.
- Generated files are committed: `api/` (swag), `cmd/api/wire_gen.go` (Wire), `test/mocks/` (mockery), `web/src/types/api.ts` (openapi-typescript from `api/swagger.json`, 0021). Never edit them; run `make generate`, which must leave no diff.
- Before calling work done: `make fmt`, `make lint` (Wire diff and golangci-lint, integration files included), `make test`, `make build`, `make generate` with a clean `git status`, `make test-e2e` for a change to the API or the web, and `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` with no findings. A change to the API is also smoke-tested against the running API: `make migrate`, `make dev` in the background, the new endpoint's success and one failure with `curl` against the address `make urls` prints, then stop air.

## Why

Pinned versions and committed generated code make a fresh clone build the same way, and let review see generated changes.

## Where it lives

- `go.mod`, `Makefile`, `.golangci.yml`.
- Open: one install path for all tools (research recommends `go tool` for mockery, govulncheck and lefthook, and a binary only for golangci-lint); Wire is archived upstream and swag v2 is still a release candidate, both kept for now.
