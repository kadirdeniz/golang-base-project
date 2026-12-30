# 0006. Enforcement

Status: accepted, 2026-12-27; the blocked test alternatives became Ginkgo and Gomega instead of testify, 2026-12-30. Not built yet: it is the tooling and CI step.

## Decision

- Rules are enforced by tools, not by prose.
- The local gate is **git hooks**, not Claude Code hooks, so people and agents pass the same gate:
  - pre-commit: format and lint the changed files;
  - commit-msg: Conventional Commits check;
  - pre-push: unit tests.
- **CI is the real gate**, because git hooks can be skipped. Claude Code's settings deny `git commit --no-verify` and `git push --no-verify`.
- govulncheck runs in CI (pull requests to `main` and daily).
- **The stack is a default, not a whitelist.** depguard blocks only the known alternatives to the fixed tools (DI: fx, dig; HTTP: gin, echo, chi; data: gorm, sqlx, ent, bun; migrations: golang-migrate; tests: ginkgo, gomega; logs: logrus, zerolog; config: viper) and enforces the layer imports of 0007. Every other package is free. When the owner explicitly asks for an alternative, the agent removes its block in the same change, so it shows in the pull request.

## Why

- A rule that only exists as text drifts as soon as an agent forgets it.
- The owner wants hooks that every contributor gets, and no lock-in beyond the fixed stack.

## Where it lives

- Today: `make lint` (golangci-lint, `wire diff`) and govulncheck run by hand.
- To come: `lefthook.yml`, cocogitto, `.golangci.yml` depguard rules, `.github/workflows/`, `.claude/settings.json`. The tested configurations are in `docs/research/2026-12-27-tooling-and-workflow/README.md`; its test entries predate 2026-12-30, and the list in this record wins: block ginkgo and gomega, not testify.
