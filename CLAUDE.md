# CLAUDE.md

This repository is a reference project: a deliberately small todo app (Go API, PostgreSQL, a Next.js web app) whose real deliverable is its structure, its tools and this Claude Code setup. New projects copy it. A session with no context must be able to reproduce its results, so every settled decision has a record in `docs/decisions/`, listed below. Read the records that touch your task before planning it. A summary here and a record can disagree only by mistake: the record wins, and the summary is fixed.

## Workflow

- Three approvals: the requirements, then the design and the plan, then the pull request. Between the second and the third, work autonomously and list every call you made in the pull request description (0002).
- Gitflow: `feature/<name>` from `dev`, squash-merged into `dev`; `release/<x.y.z>` and `hotfix/<x.y.z>` merged into `main` with a merge commit and tagged `v<x.y.z>`, then `main` back-merged into `dev`. Never commit to `main` or `dev` directly. Conventional Commits (0003).
- Record every settled decision in `docs/decisions/` in the same branch as the work, and add its line below (0001).
- Specs go in `docs/superpowers/specs/`, plans in `docs/superpowers/plans/`. Run a plan with the execution method writing-plans recommends, without asking; subagent-driven runs review every task (0005).
- When a plan is finished, always push the branch and open a pull request into `dev` (finishing-a-development-branch's "Push and create a Pull Request"), without showing its menu. A run that cannot finish opens a draft pull request that says where it stopped (0018).
- The owner converses in Turkish; everything written into the repository is English.

## Worktrees

- Feature work happens in a git worktree at `.claude/worktrees/<name>` on `feature/<name>`, branched from `dev`. This is the worktree directory for superpowers' `using-git-worktrees` and `finishing-a-development-branch`.
- Creating a worktree is followed by `make -C .claude/worktrees/<name> env-up`, which starts its environment and prints its addresses.
- A worktree lives as long as its pull request. Once the pull request is merged, and at the latest before a new feature starts, clean up every worktree whose pull request is merged: run `.claude/worktrees/<name>/scripts/env.sh down`, remove the worktree, then delete its local branch. After removing worktrees, run `scripts/env.sh prune` from the main checkout.
- Check merges with `gh pr list --state merged --head <branch>`. Squash merges never appear in `git branch --merged`, so the local branch is deleted with `git branch -D`.
- Never remove a worktree that has uncommitted files (`git -C <worktree> status --porcelain` prints anything). List the files and ask first.

## Commands

- Environment: `make env-up`, `make urls`, `make env-down`; `scripts/env.sh ls` and `scripts/env.sh prune` (0015).
- Run: `make dev` (API under air), `make migrate`, `make migration name=<verb>_<table>`.
- Generate: `make generate` (OpenAPI, Wire, mocks, the web's API types; it runs `make web-install` first); never edit generated files.
- Check: `make fmt`, `make lint`, `make test-unit`, `make test-integration`, `make test`, `make build` (both images), `make test-e2e` (the production images in their own Compose project, 0015).
- Done means `make fmt`, `make lint`, `make test` and `make build` pass, `make generate` leaves `git status` clean, govulncheck finds nothing, an API change is smoke-tested with `make dev`, a change to the API or the web also passes `make test-e2e`, and every new decision is recorded (0001, 0017).
- Web: `make web-install`, `make web-dev` (the checkout's web port), `make web-lint`, `make web-test`, `make web-build`; `pnpm --dir web format` applies Prettier. A web change is done when `make web-lint`, `make web-test` and `make web-build` pass and both themes and both locales have been looked at with `make web-dev` (0020).

## Decisions

- [0001](docs/decisions/0001-purpose-and-yardstick.md) Purpose and yardstick: reference project; a zero-context session must reproduce results; record decisions when they are settled.
- [0002](docs/decisions/0002-approval-gates.md) Approval gates: requirements, design and plan, pull request; autonomous in between; calls listed in the pull request.
- [0003](docs/decisions/0003-gitflow.md) Gitflow: branches, squash vs merge commits, tags, back-merge `main` into `dev`, Conventional Commits.
- [0004](docs/decisions/0004-worktree-lifecycle.md) Worktree lifecycle: one per feature, own environment, cleanup after merge.
- [0005](docs/decisions/0005-execution-and-review.md) Execution and review: subagent-driven, a review after every task, a final whole-branch review.
- [0006](docs/decisions/0006-enforcement.md) Enforcement: git hooks and CI, `--no-verify` denied, depguard blocks only alternatives to the fixed stack (not built yet).
- [0007](docs/decisions/0007-layout-and-stack.md) Layout and stack: project-layout with a hexagonal core, every package under `internal/` (configuration in `internal/config`, handed out by the composition root), the fixed tools, no comments, the todo slice as the canonical example.
- [0008](docs/decisions/0008-use-case-per-file.md) One file per use case in a core service.
- [0009](docs/decisions/0009-error-contract-and-logging.md) Error contract and logging: problem+json with `requestId` everywhere, problem types, errors logged once.
- [0010](docs/decisions/0010-request-bodies.md) Request bodies and responses: JSON only (PATCH too, an absent or `null` member left unchanged), json/v2, unknown members rejected, 1 MiB, 201 with `Location`.
- [0011](docs/decisions/0011-deadlines.md) Deadlines: request timeout middleware, `statement_timeout`, 503 on timeout.
- [0012](docs/decisions/0012-data-conventions.md) Data conventions: value entities, UUID v7, UTC, `INSERT ... RETURNING`, raw pgx on the pool (no Transactor until a use case needs one), columns computed in the UPDATE, page-based lists (one constant filter, `LIMIT`/`OFFSET` and a `count(*)`) with an index per sort, ICU collation on sorted text, goose migrations.
- [0013](docs/decisions/0013-application-scope.md) Application scope: todos with simple auth and email verification, built in slices; the web app after the todo API, then auth and email verification.
- [0014](docs/decisions/0014-docker-production-only.md) Docker builds only the two-stage, distroless production images (API and web); migrations never at startup.
- [0015](docs/decisions/0015-development-environment.md) Development environment: host development, dependencies-only compose, per-worktree environments through `env.sh`.
- [0016](docs/decisions/0016-tests.md) Tests: testify and the test rules (parallel, mocks with expectations, a database per test), next to the code, mocks in `test/mocks`, the web test rules and `src/testing/`, e2e in `test/e2e` against the production images.
- [0017](docs/decisions/0017-toolchain-and-generated-code.md) Toolchain and generated code: Go 1.27.5, tool install paths, generated files committed.
- [0018](docs/decisions/0018-overnight-runs.md) Overnight runs: approve in the evening, run unattended, a pull request (or a draft with the blocker) in the morning.
- [0019](docs/decisions/0019-list-api-contract.md) List API contract: page-based pagination (`page`, `limit`, `sort`, `order`, filters) bound by Fiber with typed members, `{items, page, limit, total}`, a default order per sort, unknown parameters ignored and invalid ones a 422 with `parameter`, a 404 for a malformed or missing id.
- [0020](docs/decisions/0020-web-foundation.md) Web foundation: Next.js 16 with shadcn (Base UI), next-intl (`en`, `tr` in the URL), next-themes, a deep teal OKLCH palette whose tokens meet WCAG AA in both themes, Bulletproof React folders with ESLint-enforced import direction and kebab-case names, Vitest, the `web-*` make targets.
- [0021](docs/decisions/0021-web-data-access.md) Web data access: the web origin forwards `/api/v1` to the API (`API_ORIGIN`), types generated from the OpenAPI (response members required), `openapi-fetch` with `ApiError`, TanStack Query per operation, react-hook-form with zod and 422s written to fields, list state in the URL.

## Open topics

Not decided yet, so not recorded; ask the owner instead of guessing (0001):

- Deleting remote feature branches after a merge, and GitHub's squash-merge default message (PR title and description).
- How an overnight run answers permission requests: deny and report, or allow some (0018).
- ETag and `If-Match` for lost updates (0019).

Later steps: CI workflows and branch rulesets; lefthook, cocogitto and the depguard configuration; one install path for all tools; the future of Wire and swag v2 (including the OpenAPI 3.1 null form `type: [T, "null"]`, which swag v2 rc6 cannot write, 0019); per-layer rules in `.claude/rules/`, skills and agents.
