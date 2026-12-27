# Tooling and workflow research (2026-12-27)

Scope: depguard stack enforcement, tool installation, git hooks, gitflow on GitHub, versioning, a Claude Code guard against skipping hooks, and govulncheck.
Every fact links to a source (list at the end). My own judgment is marked **(judgment)**. **(tested)** means I ran it locally (see §0).

## Recommendations at a glance

| Topic | Recommendation |
|---|---|
| Stack enforcement | depguard `lax` deny-lists in six rules (§1), plus `scripts/check-deps.sh` for what depguard cannot see |
| Tool install | `go tool` (go.mod `tool` block) for wire, swag, goose, mockery, govulncheck, lefthook. golangci-lint and cocogitto run as pinned release binaries through `scripts/tool.sh` |
| Git hooks | lefthook v2, installed with `go tool lefthook install`. It auto-installs from `scripts/env.sh`. Worktrees need nothing |
| Commit-msg checker | cocogitto `cog verify` (the same binary also does versioning) |
| Gitflow | Squash feature→dev. Merge-commit release/hotfix→main. Tag on main. Back-merge **main→dev** (not release→dev). A bot does the back-merge |
| Versioning | cocogitto: compute the version when the release branch is cut, tag on main with no bump commit, GitHub Release via `gh` |
| Claude guard | `permissions.deny` in `.claude/settings.json`, plus an optional PreToolUse script. CI is the real backstop |
| govulncheck | CI only (`go tool govulncheck ./...`): required on PRs to `main`, plus a daily scheduled run. Not in pre-push |

---

## 0. What was verified locally

- golangci-lint **v2.15.0** (Homebrew) and **v2.16.0** (official release binary, checksum OK). Go 1.27.3/1.27.4. lefthook v2.3.3, cocogitto 7.0.0, git-cliff v2.14.2. Sample module and git repos in a scratch dir.
- depguard config in §1: `golangci-lint config verify` passes. It produces exactly the expected 19 findings on both versions, and every allowed case passes.
- The depguard README's `**/internal/{**/,}*.go` glob **matches nothing on v2.15.0** but works on v2.16.0. v2.15.0 bundles depguard v2.2.1. v2.16.0 bundles depguard v2.3.0, which updated gobwas/glob to v1.0.0 ([gl-216-gomod], [dg-cmp]). `**/internal/core/**` works on both, so the config uses that form **(tested)**.
- `go get -tool` with wire, swag, goose, govulncheck, lefthook, mockery and svu in **one** go.mod: `go tool lefthook` **fails to compile** (`undefined: glob.Glob`). svu v3.4.4 requires gobwas/glob v1.1.0 and lefthook v2.3.3 requires v0.2.3, and MVS picks v1.1.0. Removing svu does not downgrade glob; `go get github.com/gobwas/glob@v0.2.3` does. The same run also raised the `go` line (1.27.3→1.27.4), upgraded 2 app-graph modules and added 145 modules to go.mod. `go build tool` catches the break **(tested)**.
- lefthook: hooks run in a fresh `git worktree` with no extra install. A partially staged file keeps its unstaged hunk out of the commit (with `stage_fixed`). `root: web/` passes paths relative to `web/`. pre-push is skipped when no pushed file matches the glob. `skip: [merge]` skips commit-msg on `git merge`. A fresh clone has no hooks until install **(tested)**.
- Gitflow history simulation (cog + git-cliff): the version computed on dev is wrong until **main** is merged back into dev (§4/§5) **(tested)**.
- `scripts/check-deps.sh`, `scripts/tool.sh` (cog path: download and checksum; golangci-lint path: pre-populated cache only, `install.sh` not executed) and the PreToolUse guard script were exercised against pass and fail cases **(tested)**.

---

## 1. Default stack enforcement with depguard

Facts that shape the config:
- golangci-lint v2: depguard rules live under `linters.settings.depguard.rules.<name>`. `deny` is a list of `{pkg, desc}`. `list-mode` is `original|strict|lax`. If no rules are defined, the default is **"only allow $gostd"**, so custom rules are mandatory ([gl-ref]).
- `lax` = allowed unless denied. If an allow entry is **longer** than the matching deny entry, the import is allowed ([dg], [gl-ref]).
- Entries are plain **string prefixes**. A trailing `$` makes an entry match exactly (`log$` does not match `log/slog`). A new major version shares the old prefix ([dg]).
- A file matched by several rules must pass **all** of them ([dg]). File globs should start with `**/` because files are matched against absolute paths ([dg]). `!` negates a glob. `$all` and `$test` are variables ([dg]).
- Generated files (`// Code generated ... DO NOT EDIT.`) are excluded by default (`linters.exclusions.generated: strict`) ([gl-ref]). That covers mocks, `wire_gen.go` and swag docs.
- mockery's `testify` template generates testify-based mocks. The `matryer` template generates moq-style function-field mocks ([mockery-tmpl]). That decides whether `testify/mock` must be allowed.

`.golangci.yml` (depguard part; merge into the existing file). **(tested on v2.15.0 and v2.16.0)**

```yaml
version: "2"

linters:
  enable:
    - depguard
  settings:
    depguard:
      rules:
        # 1. Fixed stack: deny only known alternatives; everything else stays free.
        stack:
          list-mode: lax
          files:
            - $all
          allow:
            # Longer than the matching deny prefix, so these win.
            - github.com/onsi/ginkgo/v2
            - github.com/swaggo/swag/v2
            # Only with mockery `template: testify`; delete when using `template: matryer`.
            - github.com/stretchr/testify/mock
          deny:
            # --- DI ---
            - pkg: go.uber.org/fx
              desc: "DI is Google Wire. Add a provider to the wire.NewSet in the DI package and run `go tool wire ./...`. Do not add another DI framework."
            - pkg: go.uber.org/dig
              desc: "DI is Google Wire. Add a provider to the wire.NewSet in the DI package and run `go tool wire ./...`."
            - pkg: github.com/samber/do
              desc: "DI is Google Wire. Add a provider to the wire.NewSet in the DI package and run `go tool wire ./...`."
            # --- HTTP ---
            - pkg: github.com/gin-gonic/gin
              desc: "HTTP is Fiber v3 (github.com/gofiber/fiber/v3). Add handlers/routes in internal/adapters/http."
            - pkg: github.com/labstack/echo
              desc: "HTTP is Fiber v3 (github.com/gofiber/fiber/v3). Add handlers/routes in internal/adapters/http."
            - pkg: github.com/go-chi/chi
              desc: "HTTP is Fiber v3 (github.com/gofiber/fiber/v3). Add handlers/routes in internal/adapters/http."
            - pkg: github.com/gorilla/mux
              desc: "HTTP is Fiber v3 (github.com/gofiber/fiber/v3). Add handlers/routes in internal/adapters/http."
            - pkg: github.com/gofiber/fiber$
              desc: "Use Fiber v3: github.com/gofiber/fiber/v3."
            - pkg: github.com/gofiber/fiber/v2
              desc: "Use Fiber v3: github.com/gofiber/fiber/v3."
            # --- DB / ORM ---
            - pkg: gorm.io/
              desc: "No ORM. Use pgx v5 (github.com/jackc/pgx/v5/pgxpool) with plain SQL in internal/adapters/postgres."
            - pkg: github.com/jinzhu/gorm
              desc: "No ORM. Use pgx v5 (github.com/jackc/pgx/v5/pgxpool) with plain SQL in internal/adapters/postgres."
            - pkg: github.com/jmoiron/sqlx
              desc: "Use pgx v5 (github.com/jackc/pgx/v5/pgxpool); pgx.CollectRows/RowToStructByName replace sqlx scanning."
            - pkg: entgo.io/
              desc: "No ORM. Use pgx v5 (github.com/jackc/pgx/v5/pgxpool) with plain SQL in internal/adapters/postgres."
            - pkg: github.com/uptrace/bun
              desc: "No ORM. Use pgx v5 (github.com/jackc/pgx/v5/pgxpool) with plain SQL in internal/adapters/postgres."
            - pkg: github.com/lib/pq
              desc: "The Postgres driver is pgx v5 (github.com/jackc/pgx/v5)."
            - pkg: github.com/jackc/pgx$
              desc: "Use pgx v5: github.com/jackc/pgx/v5."
            - pkg: github.com/jackc/pgx/v4
              desc: "Use pgx v5: github.com/jackc/pgx/v5."
            # --- Migrations ---
            - pkg: github.com/golang-migrate/migrate
              desc: "Migrations use goose (github.com/pressly/goose/v3): add a SQL file under the migrations dir, run `go tool goose`."
            - pkg: ariga.io/atlas
              desc: "Migrations use goose (github.com/pressly/goose/v3): add a SQL file under the migrations dir, run `go tool goose`."
            # --- Testing ---
            - pkg: github.com/stretchr/testify
              desc: "Tests use Ginkgo v2 + Gomega (Expect(x).To(Equal(y))). Mocks come from mockery (`go tool mockery`)."
            - pkg: gopkg.in/check.v1
              desc: "Tests use Ginkgo v2 + Gomega."
            - pkg: github.com/onsi/ginkgo
              desc: "Use Ginkgo v2: github.com/onsi/ginkgo/v2."
            - pkg: github.com/golang/mock
              desc: "Mocks are generated by mockery v3: add the interface to .mockery.yml and run `go tool mockery`."
            - pkg: go.uber.org/mock
              desc: "Mocks are generated by mockery v3: add the interface to .mockery.yml and run `go tool mockery`."
            # --- Logging ---
            - pkg: github.com/sirupsen/logrus
              desc: "Logging is zap via the logger adapter (internal/adapters/logger); inject it with Wire."
            - pkg: github.com/rs/zerolog
              desc: "Logging is zap via the logger adapter (internal/adapters/logger); inject it with Wire."
            # --- Config ---
            - pkg: github.com/spf13/viper
              desc: "Config is loaded only by internal/config (env vars). Add a field there; do not add a config library."
            - pkg: github.com/kelseyhightower/envconfig
              desc: "Config is loaded only by internal/config (env vars). Add a field there; do not add a config library."
            - pkg: github.com/joho/godotenv
              desc: "Config comes from the environment; local values are set by scripts/env.sh / Docker Compose, not .env loading."
            # --- Docs ---
            - pkg: github.com/swaggo/swag
              desc: "Use swag v2: github.com/swaggo/swag/v2 (`go tool swag init`)."

        # 2. Standard `log` only in cmd/*/main.go (before the zap logger exists).
        stdlib-log:
          list-mode: lax
          files:
            - $all
            - "!**/cmd/*/main.go"
          deny:
            - pkg: log$
              desc: "Use the injected *zap.Logger (internal/adapters/logger). Standard `log` is allowed only in cmd/*/main.go."

        # 3. log/slog only inside the logger adapter.
        slog:
          list-mode: lax
          files:
            - $all
            - "!**/internal/adapters/logger/**"
          deny:
            - pkg: log/slog
              desc: "Use the injected *zap.Logger. log/slog is allowed only in internal/adapters/logger."

        # 4. database/sql only where goose needs a *sql.DB.
        database-sql:
          list-mode: lax
          files:
            - $all
            - "!**/internal/adapters/postgres/migrate/**"
            - "!**/migrations/**"
          deny:
            - pkg: database/sql$
              desc: "Use pgx v5 (*pgxpool.Pool from github.com/jackc/pgx/v5/pgxpool). database/sql is allowed only in the goose migration runner."
            - pkg: github.com/jackc/pgx/v5/stdlib
              desc: "Use *pgxpool.Pool. The database/sql bridge is allowed only in the goose migration runner."

        # 5. Hexagonal core: no adapters, no infrastructure.
        core:
          list-mode: lax
          files:
            - "**/internal/core/**"
          deny:
            - pkg: github.com/kadirdeniz/golang-base-project/internal/adapters$
              desc: "internal/core must not import adapters. Declare an interface in internal/core/ports; implement it in internal/adapters; bind it in Wire."
            - pkg: github.com/kadirdeniz/golang-base-project/internal/adapters/
              desc: "internal/core must not import adapters. Declare an interface in internal/core/ports; implement it in internal/adapters; bind it in Wire."
            - pkg: github.com/gofiber/
              desc: "No HTTP types in core. Map requests/responses in internal/adapters/http and pass core types in."
            - pkg: net/http
              desc: "No HTTP in core. Map status codes/requests in internal/adapters/http; return core errors from services."
            - pkg: github.com/jackc/
              desc: "No DB types in core. Declare a repository interface in internal/core/ports; implement it with pgx in internal/adapters/postgres."
            - pkg: database/sql
              desc: "No DB types in core. Declare a repository interface in internal/core/ports; implement it in internal/adapters/postgres."
            - pkg: github.com/pressly/goose
              desc: "Migrations are infrastructure; keep them in internal/adapters/postgres."
            - pkg: go.uber.org/zap
              desc: "Core must not depend on zap. Accept a logger port interface from internal/core/ports (implemented in internal/adapters/logger)."
            - pkg: github.com/google/wire
              desc: "Wire provider sets belong in the DI package, not in internal/core."
            - pkg: github.com/swaggo/
              desc: "Swagger annotations/types belong in internal/adapters/http."

        # 6. Entities are the innermost ring: nothing else from core.
        core-entities:
          list-mode: lax
          files:
            - "**/internal/core/entities/**"
          allow:
            - github.com/kadirdeniz/golang-base-project/internal/core/entities$
            - github.com/kadirdeniz/golang-base-project/internal/core/entities/
          deny:
            - pkg: github.com/kadirdeniz/golang-base-project/internal/core/
              desc: "internal/core/entities must not import other core packages (ports, services, ...). Move the shared type into entities."

formatters:
  enable:
    - gofumpt
    - goimports
```

Notes:
- Why database/sql is allowed in the migration runner: goose runs migrations on a `*sql.DB` (`goose.Up(db *sql.DB, dir string)`) ([goose]). With pgx, that `*sql.DB` comes from the `pgx/v5/stdlib` bridge **(judgment)**.
- The `core` rule goes beyond the brief **(judgment)**: zap, net/http, wire and swag are also denied there. Remove whatever you don't want (see Decisions).
- `internal/config`, `internal/adapters/postgres/migrate`, `migrations/` and the DI package are placeholder paths. Adjust them to the real layout.
- Pin golangci-lint **≥ v2.16.0** if you want the README's `{**/,}` globs. The config above avoids them **(tested)**.

### What depguard cannot catch, and what can

| Gap | Why | Catch it with |
|---|---|---|
| go.mod `tool` lines and direct `require`s that no linted file imports | depguard checks imports only ([dg]). gomodguard also reports at import sites only ("searches for imported packages") ([gomodguard]) | `scripts/check-deps.sh` (below) in pre-commit + CI **(tested)** |
| `//nolint:depguard` | golangci-lint honours nolint. `nolintlint` can require a linter name and an explanation, but cannot forbid one linter ([gl-ref]) | Enable `nolintlint` with `require-specific: true`, `require-explanation: true`, and use the grep in `check-deps.sh` **(tested)** |
| Files marked generated | Excluded by default (`generated: strict`) ([gl-ref]). Any file with the header is skipped | CODEOWNERS review on generated dirs. Optionally a CI check that the generated header appears only in known paths **(judgment)** |
| `replace` swapping a module (e.g. pgx → a fork) | The import path stays allowed | `gomoddirectives` (forbids non-allow-listed `replace` by default; `replace-allow-list: []`) ([gl-ref]) |
| Allowed package used the "wrong" way (net/http server in adapters, `os.Getenv` outside internal/config) | depguard sees packages, not calls | `forbidigo` with `analyze-types: true` and patterns such as `^http\.ListenAndServe$` ([gl-ref]) **(judgment)** |
| Transitive use (an allowed lib that wraps logrus) | Only direct imports are checked ([dg]) | Accept it, or review `go mod graph` in PRs **(judgment)** |
| Non-Go code (Dockerfiles installing `migrate`, web/ deps) | Out of scope | CODEOWNERS on Dockerfiles. Web linting **(judgment)** |
| Agents weakening `.golangci.yml` itself | Config is just a file | CODEOWNERS + ruleset `require_code_owner_review` ([gh-rules-api]) + Claude `ask` rule (§6) **(judgment)** |
| Module path renamed after copying the repo | Layer rules contain the module path | Last check in `check-deps.sh` **(tested)** |

`scripts/check-deps.sh` (POSIX sh; ignores `// indirect` requires, so tool-only transitive deps such as viper don't trigger it) **(tested)**:

```sh
#!/bin/sh
# Fails when go.mod directly requires, or declares as a tool, a module that
# replaces part of the fixed stack, or when code suppresses depguard.
set -eu
cd "$(git rev-parse --show-toplevel)"

DENY='^(go\.uber\.org/(fx|dig)|github\.com/samber/do|github\.com/gin-gonic/gin|github\.com/labstack/echo|github\.com/go-chi/chi|github\.com/gorilla/mux|gorm\.io/|github\.com/jinzhu/gorm|entgo\.io/|github\.com/jmoiron/sqlx|github\.com/uptrace/bun|github\.com/lib/pq|github\.com/golang-migrate/|ariga\.io/atlas|github\.com/stretchr/testify|gopkg\.in/check\.v1|github\.com/golang/mock|go\.uber\.org/mock|github\.com/sirupsen/logrus|github\.com/rs/zerolog|github\.com/spf13/viper|github\.com/kelseyhightower/envconfig|github\.com/joho/godotenv)'
# testify is pulled in by mockery's testify template; keep it out of DENY if you use that template.

# Direct requirements (no "// indirect") and tool lines; go.mod is canonical-formatted by the go command.
direct=$(awk '
  /^require \(/ {blk="req"; next}
  /^tool \(/    {blk="tool"; next}
  /^\)/         {blk=""; next}
  /^require [^(]/ { if ($0 !~ /\/\/ indirect/) print $2; next }
  /^tool [^(]/    { print $2; next }
  blk=="req"  && $0 !~ /\/\/ indirect/ { print $1 }
  blk=="tool" { print $1 }
' go.mod)

bad=$(printf '%s\n' "$direct" | grep -E "$DENY" || true)
if [ -n "$bad" ]; then
  echo "go.mod: these modules replace part of the fixed stack (see .golangci.yml depguard messages):" >&2
  printf '  %s\n' $bad >&2
  exit 1
fi

if git grep -nE '//[[:space:]]*nolint:[^[:space:]]*depguard' -- '*.go'; then
  echo "Do not suppress depguard; change the import instead." >&2
  exit 1
fi

# Copied projects rename the module; the depguard layer rules must follow.
mod=$(go list -m)
if ! grep -q "pkg: $mod/internal/core/" .golangci.yml; then
  echo ".golangci.yml depguard rules do not reference module $mod; replace the old module path in .golangci.yml." >&2
  exit 1
fi
```

---

## 2. One consistent way to install tools

The mechanism, from the Go docs:
- `go get -tool <pkg>` adds a `tool` line plus the needed `require`s. `go tool <name>` runs it. `go tool` with no arguments lists the tools. `go get tool` upgrades all tools and `go install tool` installs all of them ([go-deps-tools], [go-ref-tool]).
- Tool requirements "participate in minimal version selection" with the app's requirements ([go-deps-tools]). So tools and the app share **one** module graph. §0 shows this breaking lefthook **(tested)**.
- `go tool` puts `$GOROOT/bin` first on `PATH`, so the tool uses the same `go` as the parent command ([go-help-tool]).

What each project officially says:

| Tool | Official position | Source |
|---|---|---|
| golangci-lint | **Binary install recommended.** "go install/go get, 'tools pattern', and tool command/directives installations aren't guaranteed to work". Reasons include: built with your Go version, untested dependency combinations, and "the dependencies of a tool can modify the dependencies of another tool or your project". "We don't recommend using go tool". If you use it anyway, give golangci-lint **its own** module or modfile (`go get -tool -modfile=golangci-lint.mod ...`) | [gl-install] |
| mockery v3 | GitHub Release binary **recommended**. `go install` is "Supported, but not recommended". The stated reason is that building from source needs a Go version ≥ mockery's go.mod. Never `@latest` | [mockery-install], [mockery-wiki] |
| wire | `go install github.com/google/wire/cmd/wire@latest`. The repo is **archived / "no longer maintained"** | [wire] |
| swag v2 | `go install github.com/swaggo/swag/v2/cmd/swag@latest`. Latest tag is `v2.0.0-rc6` (still RC) | [swag], [swag-rel] |
| goose | Homebrew, `go install …/goose/v3/cmd/goose@latest` (Go 1.26+), install script, release binary, Docker | [goose-install] |
| govulncheck | `go install golang.org/x/vuln/cmd/govulncheck@latest` | [govuln-tut] |
| lefthook | `go install github.com/evilmartians/lefthook/v2@v2.3.3` **or** `go get -tool github.com/evilmartians/lefthook/v2` (min Go 1.27). Its generated hook script falls back to `go tool lefthook` | [lh-go], [lh-hook-tmpl] |
| cocogitto (§5) | cargo, Homebrew, AUR/xbps/choco, or release tarballs (Rust binary, not installable with Go) | [cog-install], release assets |

Recommendation **(judgment)**:
- **Default: the go.mod `tool` block** for wire, swag, goose, mockery, govulncheck and lefthook. Agents need only Go. Versions are checksummed in go.sum. Each worktree builds tools on demand. Dependabot/Renovate update one file. The wire, swag and goose CLIs share a version with their libraries in the same go.mod.
  ```
  go get -tool github.com/google/wire/cmd/wire@v0.7.0
  go get -tool github.com/swaggo/swag/v2/cmd/swag@v2.0.0-rc6
  go get -tool github.com/pressly/goose/v3/cmd/goose@v3.30.2
  go get -tool github.com/vektra/mockery/v3@v3.9.2
  go get -tool golang.org/x/vuln/cmd/govulncheck@v1.11.0
  go get -tool github.com/evilmartians/lefthook/v2@v2.3.3
  ```
- **CI guard:** `go build tool` catches tool-vs-tool breaks like the glob one **(tested)**. Also `go mod tidy && git diff --exit-code go.mod go.sum`.
- **Exception 1 – golangci-lint:** a pinned release binary, as its docs insist. Keep one version file, `.golangci-lint-version` (`2.16.0`). golangci-lint-action reads it via `version-file` (accepts `.golangci-lint-version` or `.tool-versions`; `v` prefix optional) ([gla], action `src/version.ts`). Locally, `scripts/tool.sh` installs it with the official `install.sh` into a per-version cache shared by all clones and worktrees.
- **Exception 2 – cocogitto:** a pinned release tarball with a sha256 check (it is not Go).
- **Not an exception – mockery:** mockery's stated risk with source builds is a Go version below its go.mod. `go get -tool` raises our `go` line to satisfy it (we saw 1.27.3→1.27.4), so that risk doesn't apply **(judgment)**. Use the release binary if you prefer strict adherence (see Decisions).
- **Don't add svu as a `go tool`**: it breaks lefthook's build today **(tested)**.

`scripts/tool.sh` (cog download + checksum path tested; golangci-lint tested with a pre-filled cache):

```sh
#!/bin/sh
# scripts/tool.sh <golangci-lint|cog> [args...]
# Runs a pinned release binary; installs it on first use into a per-version cache
# shared by every clone and worktree. Everything else is `go tool <name>`.
set -eu
name=$1; shift
root=$(git rev-parse --show-toplevel)
cache="${XDG_CACHE_HOME:-$HOME/.cache}/golang-base-project-tools"
os=$(uname -s); arch=$(uname -m)

case "$name" in
golangci-lint)
  v=$(tr -d ' \n' < "$root/.golangci-lint-version"); v="v${v#v}"
  bin="$cache/golangci-lint/$v/golangci-lint"
  if [ ! -x "$bin" ]; then
    # Official binary install script (https://golangci-lint.run/docs/welcome/install/local/).
    curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b "$(dirname "$bin")" "$v" >&2
  fi ;;
cog)
  v=7.0.0
  case "$os/$arch" in
    Darwin/arm64)  t=aarch64-apple-darwin;       sum=429303b6d68c6461aa221ab4de82b26d0bbcdee7127947ea9c7c411ab9bc574c ;;
    Darwin/x86_64) t=x86_64-apple-darwin;        sum=591dcd462e2e35ecc21caf41a15a65d464b7ce1ce8a5c299fa0d46a7798dddb0 ;;
    Linux/x86_64)  t=x86_64-unknown-linux-musl;  sum=e03938ff2c4c86d71c00c0f3284dbbe95c5ca76fe34a51f33e945c23010d59bb ;;
    Linux/aarch64) t=aarch64-unknown-linux-gnu;  sum=379949f50c4f8245ef9532913e83f351c048b55e40ebd52ed8a850642c07a753 ;;
    *) echo "tool.sh: no cocogitto build for $os/$arch" >&2; exit 1 ;;
  esac
  bin="$cache/cog/$v/cog"
  if [ ! -x "$bin" ]; then
    tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
    f="cocogitto-$v-$t.tar.gz"
    curl -sSfL -o "$tmp/$f" "https://github.com/cocogitto/cocogitto/releases/download/$v/$f"
    echo "$sum  $tmp/$f" | shasum -a 256 -c - >/dev/null
    tar -xzf "$tmp/$f" -C "$tmp"
    mkdir -p "$(dirname "$bin")"; mv "$tmp/$t/cog" "$bin"
  fi ;;
*) echo "tool.sh: unknown tool $name (Go tools run via: go tool $name)" >&2; exit 2 ;;
esac
exec "$bin" "$@"
```
The sha256 values are the GitHub release-asset digests for cocogitto 7.0.0 (cocogitto ships no checksum file). The darwin-arm64 digest matched my local download **(tested)**.

---

## 3. Git hook tool

| Criterion | lefthook | pre-commit (pre-commit.com) | husky | plain `core.hooksPath` |
|---|---|---|---|---|
| Runtime needed | Single no-deps binary; installable as a Go tool ([lh-install], [lh-go]) | Python (`pip install pre-commit` or the `.pyz` zipapp) ([precommit]) | Node package manager (`npm install --save-dev husky`, `prepare` script) ([husky-start]) | None |
| Staged files only | `{staged_files}`/`{push_files}` + `glob` filtering ([lh-run], [lh-glob]) | Runs on staged contents and stashes unstaged changes ([precommit]) | Needs lint-staged or hand-written shell ([husky-start]) | Hand-written |
| Parallel | `parallel: true` + `piped` groups ([lh-parallel], [lh-jobs]) | Each hook's file list is split across processes unless `require_serial` ([precommit]) | No | Hand-written |
| Worktrees | Installs to `.git/hooks`. Git uses `$GIT_COMMON_DIR/hooks` for every worktree ([git-layout]) **(tested)** | Same location (judgment, untested) | Uses `core.hooksPath` ([husky-index]). Repo config is shared by all worktrees ([git-worktree]) | Relative `core.hooksPath` resolves per worktree root ([git-config], [git-hooks]) |
| Install per clone | `go tool lefthook install` once. Config is re-read on every hook run and hooks auto-sync on config change ([lh-cmd-install], [lh-no-auto]) | `pre-commit install` per clone ([precommit]) | Automatic via `npm install` `prepare`, but package.json is in `web/` ("Project Not in Git Root" how-to) ([husky-howto]) | `git config core.hooksPath .githooks` per clone |
| Versioned with repo | `lefthook.yml` + go.mod pin | `.pre-commit-config.yaml` (+ hook repos fetched) | `.husky/` + package.json | `.githooks/` |

**Recommendation: lefthook (judgment).** It is the only option meeting all five criteria without Node or Python. It is pinned in go.mod like every other Go tool, and its hook script finds it via `go tool lefthook` ([lh-hook-tmpl]).

`lefthook.yml` (**tested** end-to-end, with eslint replaced by `echo` and `env.sh` stubbed):

```yaml
min_version: 2.3.3
assert_lefthook_installed: true    # fail instead of silently skipping if lefthook can't be found
glob_matcher: doublestar           # "**/*.go" also matches root-level files

pre-commit:
  parallel: true
  jobs:
    - name: go
      glob: "**/*.go"
      group:
        piped: true                # format first, then lint the formatted files
        jobs:
          - name: go-fmt
            run: scripts/tool.sh golangci-lint fmt {staged_files}
            stage_fixed: true      # re-stage formatter changes
          - name: go-lint          # golangci-lint wants packages, not files from several packages
            run: scripts/tool.sh golangci-lint run $(for f in {staged_files}; do dirname "$f"; done | sort -u | sed 's|^|./|')
    - name: go-deps
      glob: ["go.mod", "**/*.go"]
      run: scripts/check-deps.sh
    - name: web-lint
      root: web/                   # {staged_files} become relative to web/
      glob: "web/**/*.{js,jsx,ts,tsx,mjs,cjs}"
      run: npx --no-install eslint --max-warnings=0 --no-warn-ignored {staged_files}

commit-msg:
  jobs:
    - name: conventional-commit
      skip: [merge]                # git merge also runs commit-msg; merge messages aren't conventional
      run: scripts/tool.sh cog verify --file {1}

pre-push:
  jobs:
    - name: go-unit-tests          # skipped when no pushed file matches
      glob: ["**/*.go", "go.mod", "go.sum"]
      run: scripts/env.sh test -p ./test/unit
```

Why it is shaped this way:
- `golangci-lint run` takes files only "from the same package". It also accepts `dir1 dir2/...` ([gl-qs]). So the hook passes the package directories of the staged files. In v2, `run` also reports formatter issues (gofumpt), and `fmt` accepts file paths ([gl-qs]) **(tested)**.
- Pre-commit lints whole packages, so problems already in sibling files show up too. That is fine in a clean reference repo **(judgment)**. For legacy code use `--new-from-rev=HEAD` ([gl-cli]).
- Commit-msg checker: **cocogitto `cog verify --file`** ([cog-verify]). It has no Node or Python requirement, its errors list allowed types and suggest fixes ([cog-verify]), and it is the same binary used for versioning (§5). commitlint, the checker lefthook's own example uses, needs Node ([lh-commitlint]).
- With `glob` and no file template, lefthook filters pre-push by `{push_files}` and skips the job when nothing matches ([lh-glob]) **(tested)**. Git runs hooks from the worktree root ([git-hooks]), so `scripts/env.sh` starts that worktree's own Compose stack. A pre-push failure then means Docker is down or a test failed. CI repeats the tests either way.
- `eslint --no-warn-ignored` stops ignored files passed explicitly from tripping `--max-warnings=0` ([eslint-cli]).

Installation flow:
- **Fresh clone:** run `go tool lefthook install`. A fresh clone has no hooks; `lefthook check-install` exits 1 until install ([lh-check-install]) **(tested)**. Make it automatic **(judgment)**: the first lines of `scripts/env.sh`, which every agent must run to test, are
  ```sh
  go tool lefthook check-install >/dev/null 2>&1 || go tool lefthook install
  ```
- **New worktree:** nothing to do. Hooks live in the common `.git/hooks` ([git-layout]), and each worktree's own `lefthook.yml` is read on every run ([lh-cmd-install]) **(tested)**.
- Do **not** set `core.hooksPath`: `lefthook install` stops when it is set ([lh-cmd-install]).
- The installed hook embeds the absolute path of the binary that ran `install`, which for `go tool` is in the go-build cache. If that path disappears, the hook falls back to `go tool lefthook` ([lh-hook-tmpl]) **(observed)**.
- Hook-skip paths an agent could use: `--no-verify` / `-n`; `LEFTHOOK=0`; `LEFTHOOK_EXCLUDE=...`; `lefthook-local.yml` overrides ([lh-env-lefthook], [lh-env-exclude], [lh-local]); `git -c core.hooksPath=/dev/null` ([git-config]). §6 blocks them. CI catches the rest.

---

## 4. Gitflow with squash merges on GitHub

Gitflow rules from the original post ([nvie]): the version is assigned when the release branch is started. A release is merged into master with `--no-ff` and the master commit is tagged. Release changes are merged back into develop. Hotfixes branch from master, and when a release branch exists the hotfix goes into it instead of develop.

### Flows (judgment, built on the above and tested in §0)

**Feature:** `feature/<slug>` from `dev` → PR to `dev` → **squash**. The PR title is a Conventional Commit; it becomes the squash title with repo setting `squash_merge_commit_title=PR_TITLE` ([gh-repo-api]).

**Release:**
1. On up-to-date `dev`: `V=$(scripts/tool.sh cog bump --auto --dry-run)`. With `tag_prefix = "v"` it prints e.g. `v1.4.0` **(tested)**. Then `git switch -c release/$V origin/dev && git push -u origin release/$V`.
2. Only fixes land on it: `bugfix/*` PRs → `release/$V`, **squash**.
3. PR `release/$V` → `main`, title `chore(release): $V`, **merge commit**.
4. A workflow on push to `main` (GitHub App token) checks that `$V` (from the merged branch name) equals `cog bump --auto --dry-run`. It then tags the merge commit with `git tag -a "$V" -m "$V" && git push origin "$V"`. cocogitto's documented "tag only" mode, `cog bump --version … --disable-bump-commit --disable-changelog` ([cog-misc]), is an alternative; I did not test its tag-prefix handling. Then it runs `gh release create "$V" --verify-tag --notes "$(cog changelog --at "$V")"`. `--verify-tag` aborts if the tag doesn't exist (`gh release create --help`).
5. The same workflow back-merges **`main` → `dev`** with a merge commit (`git merge --no-ff origin/main`) and pushes as a ruleset bypass actor. On conflict it opens a `main`→`dev` PR and fails loudly.

**Hotfix:** `hotfix/vX.Y.(Z+1)` from `main` (version from `cog bump --patch --dry-run` on main) → `fix:` commits → PR to `main`, **merge commit** → the same tag/release/back-merge workflow. If a `release/*` branch is open, the bot also merges `main` into it ([nvie] exception) **(judgment)**.

### Pitfalls of squash + gitflow (tested in §0)

- **Back-merge main, not the release branch.** Classic gitflow merges release→develop ([nvie]). That leaves the tag (on main's merge commit) unreachable from dev. The next `cog`/`git-cliff --bumped-version` on dev then returns the **already released** version (v1.1.0 again) **(tested)**.
- **Never squash release/hotfix → main, and never squash main → dev.** A squashed release commit isn't an ancestor of dev's feature commits. The next changelog re-lists shipped features, and a fix-only release bumps minor (got v1.2.0 instead of v1.1.1) **(tested)**.
- **Back-merge immediately after tagging.** Until then dev computes a stale version **(tested)**.
- **Local commit-msg hooks never see the squash commit.** GitHub writes it from the PR title, and the merger can edit it in the merge dialog ([gh-merging]). So validate the PR title in CI on `opened/edited/synchronize` ([gh-events]). Pass it via an env var, not `${{ }}` in the script, as the GitHub hardening guide says ([gh-secure-use]).
- **Squash body:** with `squash_merge_commit_message=COMMIT_MESSAGES`, WIP commit bodies go into the squash body ([gh-repo-api]), and a stray `BREAKING CHANGE:` footer would bump major. Use `BLANK` and mark breaking changes with `!` in the title **(judgment)**.
- **Merge-commit subjects** ("Merge pull request #12 …") aren't conventional. Set `ignore_merge_commits = true` in cog.toml ([cog-config]). Optionally set `merge_commit_title=PR_TITLE` so they read `chore(release): v1.4.0` ([gh-repo-api]).
- **`Require linear history` cannot be on `main`.** It allows only squash/rebase merges ([gh-rules]). On `dev` it only works if back-merges come from a bypass actor (below).
- Reusing a feature branch after its squash merge causes conflicts. Turn on auto-delete of head branches ([gh-repo-api] `delete_branch_on_merge`). Rulesets that block deletion also stop `main`/`dev` from being auto-deleted ([gh-autodelete]).

### GitHub settings that enforce it

Facts:
- Rulesets are available on public repos with GitHub Free and on all repos with Pro/Team/Enterprise ([gh-rules-about]). This repo is public.
- Multiple rulesets aggregate and the most restrictive version of each rule wins ([gh-rules-about]).
- **The merge method can be restricted per target branch**: the "Require a pull request" rule can "require a merge type of merge, squash, or rebase". The API field is `pull_request.parameters.allowed_merge_methods: [merge|squash|rebase]` ([gh-rules], [gh-rules-api]).
- Bypass actors can be roles, teams, GitHub Apps or Dependabot, in mode `always` or `pull_request` ([gh-rules-create], [gh-rules-api]). Pushes made with `GITHUB_TOKEN` don't trigger new workflow runs; use a GitHub App token ([gh-token-trigger]).
- Required status checks support a strict mode ("up to date before merging") ([gh-rules]).
- Commit-message and branch-name pattern rules exist in the API ([gh-rules-api]), but the docs point to GitHub Enterprise Cloud for them ([gh-rules-about]). Assume they are unavailable here and use CI checks.
- Rulesets can be imported/exported as JSON ([gh-rules-create]).

Proposal **(judgment)**: commit the ruleset JSON under `.github/rulesets/` and apply it with `scripts/github-setup.sh` (`gh api -X POST repos/{owner}/{repo}/rulesets --input …`). Copied projects then get the same protection from a tool, not from memory.

| Ruleset | Targets | Rules |
|---|---|---|
| `main` | `refs/heads/main` | deletion, non_fast_forward, pull_request(`allowed_merge_methods:["merge"]`, approvals ≥1), required_status_checks(strict) |
| `dev` | `refs/heads/dev` | deletion, non_fast_forward, pull_request(`["squash"]`), required_linear_history, required_status_checks. **Bypass:** release GitHub App (`always`), so back-merges are pushed by the bot |
| `release-hotfix` | `refs/heads/release/**/*`, `refs/heads/hotfix/**/*` ([gh-rules-create] fnmatch) | creation (bypass only: maintainers + bot), non_fast_forward, pull_request(`["squash"]`) for bugfix PRs, required_status_checks |
| `tags` (target `tag`) | `refs/tags/v*` | creation, update, deletion. Bypass: the release App only |

```json
{
  "name": "dev",
  "target": "branch",
  "enforcement": "active",
  "conditions": { "ref_name": { "include": ["refs/heads/dev"], "exclude": [] } },
  "bypass_actors": [{ "actor_id": 123456, "actor_type": "Integration", "bypass_mode": "always" }],
  "rules": [
    { "type": "deletion" },
    { "type": "non_fast_forward" },
    { "type": "required_linear_history" },
    { "type": "pull_request", "parameters": {
        "allowed_merge_methods": ["squash"],
        "dismiss_stale_reviews_on_push": true, "require_code_owner_review": true,
        "require_last_push_approval": false, "required_approving_review_count": 0,
        "required_review_thread_resolution": true } },
    { "type": "required_status_checks", "parameters": {
        "strict_required_status_checks_policy": false,
        "required_status_checks": [
          {"context": "pr-title"}, {"context": "branch-policy"}, {"context": "lint"},
          {"context": "deps"}, {"context": "unit"} ] } }
  ]
}
```
`actor_id` is the release App's ID (placeholder). Field names follow [gh-rules-api].

Repository merge settings ([gh-repo-api]): `allow_squash_merge=true`, `allow_merge_commit=true`, `allow_rebase_merge=false`, `squash_merge_commit_title=PR_TITLE`, `squash_merge_commit_message=BLANK`, `merge_commit_title=PR_TITLE`, `merge_commit_message=PR_BODY`, `delete_branch_on_merge=true`. Merge commits must stay enabled for the repo: if the repo disables a method a ruleset requires, the merge is blocked ([gh-rules]).

CI checks named above (sketch, **judgment**; action versions are the latest releases as of today):

```yaml
# .github/workflows/ci.yml
on:
  pull_request: { types: [opened, edited, synchronize, reopened] }
permissions: { contents: read }
jobs:
  pr-title:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - env: { TITLE: "${{ github.event.pull_request.title }}" }
        run: scripts/tool.sh cog verify "$TITLE"
  branch-policy:
    runs-on: ubuntu-latest
    steps:
      - env: { BASE: "${{ github.base_ref }}", HEAD: "${{ github.head_ref }}" }
        run: |
          case "$BASE:$HEAD" in
            dev:feature/*|dev:main|main:release/v*|main:hotfix/v*|release/*:bugfix/*|release/*:main) ;;
            *) echo "::error::$HEAD -> $BASE is not an allowed gitflow PR"; exit 1 ;;
          esac
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with: { go-version-file: go.mod }
      - uses: golangci/golangci-lint-action@v10
        with: { version-file: .golangci-lint-version }
  deps:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with: { go-version-file: go.mod }
      - run: scripts/check-deps.sh
      - run: go mod tidy && git diff --exit-code go.mod go.sum
      - run: go build tool
  unit:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - run: scripts/env.sh test -p ./test/unit
```

---

## 5. Versioning from Conventional Commits

| | Who decides the version at release cut | Changelog | Tag | GitHub Release | Gitflow fit |
|---|---|---|---|---|---|
| release-please | Itself, when its **Release PR** is merged ("Both squash-merge and merge commits work") ([rp]) | Yes ([rp]) | Yes, on merge of the release PR ([rp]) | Yes ([rp]) | Poor: "does not handle … complex branch management" ([rp]). Its release-PR model replaces our `release/*` branch; `target-branch` only picks one branch per workflow ([rpa]) |
| semantic-release | Itself, on every push to a release branch ([sr]) | Yes ([sr]) | Yes ([sr]) | Via plugin ([sr]) | **Officially unsupported**: "Avoid Git flow-style long-lived branch orchestration" ([sr-branching]). Needs Node ([sr]) |
| git-cliff | `git cliff --bumped-version` (you run it at cut) ([cliff-bump]) | Best-in-class templates; `--unreleased --tag`, `--latest`, `--strip`; `--use-branch-tags` ([cliff-args]) | No (you run `git tag`) | No (`gh release create`) | Good **(tested)**. Rust binary; needs a separate commit-msg checker |
| svu | `svu next` from git log ([svu]) | No | No (docs suggest `git tag $(svu next)`) ([svu]) | No | Version only. Go, but breaks lefthook as a go tool **(tested)** |
| cocogitto | `cog bump --auto --dry-run` (prints only the version; meant for scripts) ([cog-bump]) | `cog changelog --at <tag>` / ranges, templates incl. `remote` ([cog-changelog]) | `cog bump`; "tag only" with `--disable-bump-commit --disable-changelog` ([cog-misc]) | No (action outputs the version; use `gh`) ([cog-action]) | Good **(tested)**. Same binary does `cog verify` / `cog check` ([cog-verify], [cog-check]) |

**Recommendation: cocogitto (judgment).** One pinned binary covers the commit-msg hook, the PR-title check, history checks, the version at cut time, the changelog and the tag. That means fewer tools for agents to get wrong. Its `dry-run` output is script-friendly ([cog-bump]). Two caveats: the cocogitto-action runs on x86 Linux only ([cog-action]), so CI calls `scripts/tool.sh cog` instead. And `branch_whitelist` also blocks `--dry-run` on `dev` **(tested)**, so leave it unset or include `dev`. Use git-cliff only if you need richer changelogs.

`cog.toml`:
```toml
tag_prefix = "v"
ignore_merge_commits = true      # merge/back-merge subjects aren't conventional
# branch_whitelist left unset: it would also block `cog bump --auto --dry-run` on dev (tested)
```
Note: `cog bump --auto` never auto-bumps `0.y.z` to `1.0.0` ([cog-bump]). Cut `v1.0.0` explicitly with `--version`.

---

## 6. Claude Code guard against skipping hooks

Facts ([cc-perm], [cc-hooks]):
- Rules are `Tool(specifier)` and are evaluated **deny → ask → allow**. A deny from any settings scope can't be overridden, including by `settings.local.json`.
- In Bash rules, `*` matches any text including spaces. A `*` before the subcommand only produces a startup **warning for allow rules**.
- Deny/ask rules apply to every subcommand of `&&`, `||`, `;`, `|`, and to subshells, `$()` and loop bodies.
- Wrappers such as `timeout`, `nice` and `command` are stripped before matching. "A deny or ask rule matches past any leading assignment" (`FOO=bar rm …` hits `Bash(rm *)`).
- **Limits:** a rule matches the command text Claude writes. It "isn't a security boundary": `Bash(git push *)` doesn't stop `git -C . push …` or `sh -c '…'`. For full inspection, use a PreToolUse hook.
- Project `deny`/`ask` rules apply **without** workspace trust; `allow` rules wait for it. Project hooks need trust in interactive sessions but run in `-p`/SDK sessions ([cc-perm], [cc-hooks]).
- In setups without managed settings or a Team/Enterprise login, an installed **mod** can approve some calls a deny rule refuses ([cc-perm]).
- `Edit(path)` covers all built-in edit tools; `Write(path)` rules don't match, so use `Edit` ([cc-perm]). `/path` anchors at the project root for project settings ([cc-perm]).

Committed `.claude/settings.json` (rule syntax per [cc-perm]; `$schema` per [cc-settings]; I could not run Claude Code here to test the rules):

```json
{
  "$schema": "https://json.schemastore.org/claude-code-settings.json",
  "permissions": {
    "deny": [
      "Bash(*--no-verify*)",
      "Bash(git commit -n*)",
      "Bash(git commit * -n*)",
      "Bash(git * commit -n*)",
      "Bash(*core.hooksPath*)",
      "Bash(export LEFTHOOK*)",
      "Bash(env LEFTHOOK*)",
      "Bash(*lefthook* uninstall*)",
      "Edit(/lefthook-local.yml)"
    ],
    "ask": [
      "Edit(/lefthook.yml)",
      "Edit(/.golangci.yml)",
      "Edit(/scripts/check-deps.sh)",
      "Edit(/.claude/**)"
    ]
  },
  "hooks": {
    "PreToolUse": [
      { "matcher": "Bash",
        "hooks": [{ "type": "command", "command": "${CLAUDE_PROJECT_DIR}/.claude/hooks/block-hook-bypass.sh" }] }
    ]
  }
}
```
- `Bash(*--no-verify*)` with a leading `*` also catches `git -C . commit --no-verify`, `sh -c '… --no-verify'` and push/merge variants. Its cost is denying harmless commands that merely contain the string **(judgment)**.
- **Gaps in the rules:** clustered short flags (`git commit -anm`); a bare prefix assignment like `LEFTHOOK=0 git commit …` (assignments are stripped before matching, and matching on the assignment itself isn't documented); and hooks removed by scripts. The optional PreToolUse script below covers these **(tested)**. CI required checks (§4) are the real backstop.

`.claude/hooks/block-hook-bypass.sh` (exit 2 blocks the call and stderr goes to Claude ([cc-hooks])) **(tested** on 27 sample commands; one false positive: a commit message containing a ` -n` token**)**:

```bash
#!/bin/bash
# .claude/hooks/block-hook-bypass.sh — PreToolUse(Bash): refuse commands that skip git hooks.
cmd=$(jq -er '.tool_input.command // ""') || { echo "Blocked: hook could not read its input" >&2; exit 2; }
deny() { echo "Blocked: $1. Fix the failing check instead; CI runs the same checks." >&2; exit 2; }
grep -Eq -- '--no-verify'                                        <<<"$cmd" && deny "--no-verify skips git hooks"
grep -Eq -- '(^|[^[:alnum:]_./-])git[[:space:]](.*[[:space:]])?commit([[:space:]].*)?[[:space:]]-[A-Za-z]*n[A-Za-z]*([[:space:]]|$)' <<<"$cmd" && deny "git commit -n skips git hooks"
grep -Eq -- '(^|[^A-Za-z_])LEFTHOOK(_EXCLUDE|_CONFIG)?='         <<<"$cmd" && deny "LEFTHOOK* variables disable or reconfigure hooks"
grep -Eq -- 'core\.hooksPath'                                    <<<"$cmd" && deny "changing core.hooksPath disables lefthook"
grep -Eq -- 'lefthook([[:space:]]+[^[:space:]]+)*[[:space:]]+uninstall' <<<"$cmd" && deny "uninstalling hooks"
exit 0
```
It needs `jq`, as in the docs' example ([cc-hooks]). It is a guard against skipping hooks, not a quality gate, so it doesn't conflict with "git hooks are the local gate" **(judgment)**.

---

## 7. govulncheck

Facts ([govuln]):
- Run it from the module root: `govulncheck ./...`. Test files are included only with `-test`. Scan level `-scan symbol` is the default. `-mode binary <file>` scans a built binary, without call stacks.
- It queries `https://vuln.go.dev` (module paths only are sent).
- Results depend on the Go version of the `go` on `PATH` and on the build configuration.
- It exits non-zero when vulnerabilities are found, except with `-format json|sarif|openvex`.
- "There is no support for silencing vulnerability findings".
- golangci-lint's reference config has no govulncheck linter ([gl-ref]). Run it separately.
- govulncheck-action is "experimental" ([govuln-action]).

Pre-push vs CI **(judgment, based on the facts above)**:
- **Not in pre-push.** It needs the network. Findings change when the database updates, not when your code does, and they can't be silenced. One new advisory would block every unrelated push until someone bumps the dependency.
- **CI:** `go tool govulncheck ./...` after `actions/setup-go` with `go-version-file: go.mod`. `go tool` runs it with the same Go the toolchain selected ([go-help-tool]), so stdlib findings match the shipped Go. Make it a **required check on PRs to `main`** (release/hotfix). Add a **daily `schedule`** on `dev` and `main` so new advisories surface without a code change. Make it informational on feature PRs.
- Optionally run `govulncheck -mode binary` on the built image binary in the release workflow.
- Keep go.mod's `go`/`toolchain` on the latest patch: stdlib vulnerabilities depend on the Go version ([govuln]).

---

## Decisions to confirm

1. **golangci-lint as a pinned binary** (`.golangci-lint-version` + `scripts/tool.sh`; CI via `version-file`). Default: **yes**. The alternative is its own `-modfile` go tool.
2. **mockery via `go tool`** (deviates from mockery's "binary recommended"). Default: **go tool**. The alternative is adding it to `scripts/tool.sh`.
3. **mockery template.** Default: **`matryer`**, which removes the testify allowance from depguard and check-deps. Choose `testify` only if you want `.EXPECT()` mocks; then keep the `testify/mock` allow entry.
4. **Extra core denies** (zap, net/http, wire, swag) beyond the brief. Default: **keep**. Also confirm the placeholder paths (`internal/config`, `internal/adapters/postgres/migrate`, `migrations/`, DI package).
5. **Keep wire (archived) and swag v2 (RC)**, pinned exactly. Default: **keep**. Wire is codegen-only; fork it if a fix is ever needed.
6. **Versioning tool.** Default: **cocogitto**. The alternative is git-cliff for changelogs, plus a separate commit-msg checker.
7. **CHANGELOG.md in the repo vs GitHub Release notes only.** Default: **Release notes only**, via tag-only `cog bump`. That means no bot commits on `main`.
8. **Back-merge `main` → `dev` (not release → dev), done by a release GitHub App.** Default: **yes**. This requires creating the App and adding it as a ruleset bypass actor.
9. **dev merge method.** Default: **squash-only + linear history on dev, with the App bypassing for back-merges**. The alternative is allowing merge+squash on dev and relying on the `branch-policy` check.
10. **Squash commit = PR title, empty body; breaking changes via `!`.** Default: **yes**.
11. **Required approvals.** Default: **0 on `dev`** (agents merge after green CI) and **≥1 human on `main`**.
12. **Hooks auto-install from `scripts/env.sh`.** Default: **yes**.
13. **PreToolUse guard script in addition to deny rules.** Default: **yes**.
14. **govulncheck:** required on PRs to `main`, daily schedule, informational on feature PRs, never in pre-push. Default: **yes**.
15. **Rulesets as committed JSON applied by `scripts/github-setup.sh`.** Default: **yes**, so copied projects get identical protection.

---

## Sources

- [dg]: https://github.com/OpenPeeDeeP/depguard/blob/v2/README.md
- [dg-cmp]: https://github.com/OpenPeeDeeP/depguard/compare/v2.2.1...v2.3.0
- [gl-ref]: https://github.com/golangci/golangci-lint/blob/main/.golangci.reference.yml
- [gl-216-gomod]: https://github.com/golangci/golangci-lint/blob/v2.16.0/go.mod
- [gl-install]: https://golangci-lint.run/docs/welcome/install/local/
- [gl-qs]: https://golangci-lint.run/docs/welcome/quick-start/
- [gl-cli]: https://golangci-lint.run/docs/configuration/cli/
- [gla]: https://github.com/golangci/golangci-lint-action (README; `src/version.ts`)
- [gomodguard]: https://github.com/ryancurrah/gomodguard
- [go-deps-tools]: https://go.dev/doc/modules/managing-dependencies#tools
- [go-ref-tool]: https://go.dev/ref/mod#go-mod-file-tool
- [go-help-tool]: `go help tool` (Go 1.27.3), also https://pkg.go.dev/cmd/go#hdr-Run_specified_go_tool
- [mockery-install]: https://github.com/vektra/mockery/blob/v3/docs/installation.md (https://vektra.github.io/mockery/latest/installation/)
- [mockery-wiki]: https://github.com/vektra/mockery/wiki/Installation-Methods
- [mockery-tmpl]: https://github.com/vektra/mockery/blob/v3/docs/template/index.md
- [wire]: https://github.com/google/wire
- [swag]: https://github.com/swaggo/swag/blob/v2/README.md
- [swag-rel]: https://github.com/swaggo/swag/releases
- [goose]: https://github.com/pressly/goose
- [goose-install]: https://pressly.github.io/goose/installation/
- [govuln]: https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck
- [govuln-tut]: https://go.dev/doc/tutorial/govulncheck
- [govuln-action]: https://github.com/golang/govulncheck-action
- [lh-install]: https://github.com/evilmartians/lefthook/blob/master/docs/install.md
- [lh-go]: https://github.com/evilmartians/lefthook/blob/master/docs/installation/go.md
- [lh-hook-tmpl]: https://github.com/evilmartians/lefthook/blob/master/internal/templates/hook.tmpl
- [lh-cmd-install]: https://github.com/evilmartians/lefthook/blob/master/docs/usage/commands/install.md
- [lh-check-install]: https://github.com/evilmartians/lefthook/blob/master/docs/usage/commands/check-install.md
- [lh-no-auto]: https://github.com/evilmartians/lefthook/blob/master/docs/configuration/no_auto_install.md
- [lh-run]: https://github.com/evilmartians/lefthook/blob/master/docs/configuration/run.md
- [lh-glob]: https://github.com/evilmartians/lefthook/blob/master/docs/configuration/glob.md
- [lh-parallel]: https://github.com/evilmartians/lefthook/blob/master/docs/configuration/parallel.md
- [lh-jobs]: https://github.com/evilmartians/lefthook/blob/master/docs/configuration/jobs.md
- [lh-commitlint]: https://github.com/evilmartians/lefthook/blob/master/docs/examples/commitlint.md
- [lh-env-lefthook]: https://github.com/evilmartians/lefthook/blob/master/docs/usage/envs/LEFTHOOK.md
- [lh-env-exclude]: https://github.com/evilmartians/lefthook/blob/master/docs/usage/envs/LEFTHOOK_EXCLUDE.md
- [lh-local]: https://github.com/evilmartians/lefthook/blob/master/docs/usage/features/local.md
- [precommit]: https://pre-commit.com/
- [husky-index]: https://typicode.github.io/husky/ (https://github.com/typicode/husky/blob/main/docs/index.md)
- [husky-start]: https://typicode.github.io/husky/get-started.html (https://github.com/typicode/husky/blob/main/docs/get-started.md)
- [husky-howto]: https://typicode.github.io/husky/how-to.html (https://github.com/typicode/husky/blob/main/docs/how-to.md)
- [git-hooks]: https://git-scm.com/docs/githooks
- [git-config]: https://git-scm.com/docs/git-config#Documentation/git-config.txt-corehooksPath
- [git-layout]: https://git-scm.com/docs/gitrepository-layout
- [git-worktree]: https://git-scm.com/docs/git-worktree
- [eslint-cli]: https://eslint.org/docs/latest/use/command-line-interface
- [nvie]: https://nvie.com/posts/a-successful-git-branching-model/
- [gh-rules]: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets
- [gh-rules-about]: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets
- [gh-rules-create]: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/creating-rulesets-for-a-repository
- [gh-rules-api]: https://docs.github.com/en/rest/repos/rules#create-a-repository-ruleset
- [gh-repo-api]: https://docs.github.com/en/rest/repos/repos#update-a-repository
- [gh-squash]: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/configuring-pull-request-merges/configuring-commit-squashing-for-pull-requests
- [gh-merging]: https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/incorporating-changes-from-a-pull-request/merging-a-pull-request
- [gh-autodelete]: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/configuring-pull-request-merges/managing-the-automatic-deletion-of-branches
- [gh-token-trigger]: https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow
- [gh-secure-use]: https://docs.github.com/en/actions/reference/security/secure-use#use-an-intermediate-environment-variable
- [gh-events]: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#pull_request
- [rp]: https://github.com/googleapis/release-please
- [rpa]: https://github.com/googleapis/release-please-action
- [sr]: https://github.com/semantic-release/semantic-release
- [sr-branching]: https://semantic-release.org/foundation/supported-branching/
- [cliff-bump]: https://github.com/orhun/git-cliff/blob/main/website/docs/usage/bump-version.md (https://git-cliff.org/docs/usage/bump-version)
- [cliff-args]: https://github.com/orhun/git-cliff/blob/main/website/docs/usage/args.md
- [svu]: https://github.com/caarlos0/svu
- [cog-install]: https://github.com/cocogitto/cocogitto/blob/main/website/index.md (https://docs.cocogitto.io)
- [cog-bump]: https://github.com/cocogitto/cocogitto/blob/main/website/guide/bump.md
- [cog-verify]: https://github.com/cocogitto/cocogitto/blob/main/website/guide/verify.md
- [cog-check]: https://github.com/cocogitto/cocogitto/blob/main/website/guide/check.md
- [cog-changelog]: https://github.com/cocogitto/cocogitto/blob/main/website/guide/changelog.md
- [cog-misc]: https://github.com/cocogitto/cocogitto/blob/main/website/guide/misc.md
- [cog-config]: https://github.com/cocogitto/cocogitto/blob/main/website/reference/config.md
- [cog-action]: https://github.com/cocogitto/cocogitto/blob/main/website/ci_cd/action.md
- [cc-perm]: https://code.claude.com/docs/en/permissions
- [cc-hooks]: https://code.claude.com/docs/en/hooks
- [cc-settings]: https://code.claude.com/docs/en/settings
