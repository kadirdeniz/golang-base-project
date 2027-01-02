# CLAUDE.md

<!-- project:start -->
This repository is a reference project: a deliberately small todo app (Go API, PostgreSQL, a Next.js web app) whose real deliverable is its structure, its tools and this Claude Code setup. New projects copy it. A session with no context must be able to reproduce its results, so every settled decision is written into the repository.
<!-- project:end -->

## Workflow

- Three approvals: the requirements, then the design and the plan, then the pull request. Between the second and the third, work autonomously and list every call you made in the pull request description.
- Gitflow with Conventional Commits: `feature/<name>` from `dev` in a worktree, squash-merged into `dev`; never commit to `main` or `dev` directly.
- When a plan is finished, push the branch and open a pull request into `dev`. The owner converses in Turkish; everything written into the repository is English. The full workflow is in `.claude/rules/workflow.md`.

## Commands

- Environment: `make env-up`, `make urls`, `make env-down`; `scripts/env.sh ls` and `scripts/env.sh prune`.
- Run: `make dev` (API under air), `make migrate`, `make migration name=<verb>_<table>`.
- Generate: `make generate` (OpenAPI, Wire, mocks, the web's API types; it runs `make web-install` first); never edit generated files.
- Check: `make fmt`, `make lint`, `make test-unit`, `make test-integration`, `make test`, `make build` (both images), `make test-e2e`.
- Done means `make fmt`, `make lint`, `make test` and `make build` pass, `make generate` leaves `git status` clean, govulncheck finds nothing, an API change is smoke-tested with `make dev`, a change to the API or the web also passes `make test-e2e`, and every new decision is recorded.
- Web: `make web-install`, `make web-dev`, `make web-lint`, `make web-test`, `make web-build`; `pnpm --dir web format` applies Prettier. A web change is done when `make web-lint`, `make web-test` and `make web-build` pass and both themes and both locales have been looked at with `make web-dev`.

## Rules

Each file in `.claude/rules/` loads when you work on matching files; read the one that covers your task.

- `workflow.md`: purpose, approvals, pull requests, gitflow, worktrees, execution and review, overnight runs, enforcement (always loaded).
- `backend.md`: layout, configuration, the core, one file per use case, stack, code style, deadlines, logging.
- `http-api.md`: errors and problem types, request bodies, responses, single resources, lists.
- `data.md`: values and times, missing rows, updates, lists, collation, migrations.
- `tests.md`: test rules for Go and the web, mocks, databases per test, e2e.
- `web.md`, `web-data.md`: the web app's stack, structure, i18n, theme and palette; and its API access, forms and list state.
- `environment.md`: toolchain, gate commands, production images, migrations, the development environment, the e2e run.

## Project decisions

<!-- decisions:start -->
- [0001](docs/decisions/0001-purpose-and-yardstick.md) Purpose and yardstick: reference project; a zero-context session must reproduce results.
- [0002](docs/decisions/0002-application-scope.md) Application scope: todos with simple auth and email verification, built in slices; the web app after the todo API, then auth and email verification.
<!-- decisions:end -->

## Open topics

Not decided yet, so not recorded; ask the owner instead of guessing:

- Deleting remote feature branches after a merge, and GitHub's squash-merge default message (PR title and description).
- How an overnight run answers permission requests: deny and report, or allow some.
- ETag and `If-Match` for lost updates.

Later steps: CI workflows and branch rulesets; lefthook, cocogitto and the depguard configuration; one install path for all tools; the future of Wire and swag v2 (including the OpenAPI 3.1 null form `type: [T, "null"]`, which swag v2 rc6 cannot write); skills and agents.
