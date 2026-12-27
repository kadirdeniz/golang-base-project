# 0003. Gitflow

Status: accepted, 2026-12-27. Release tooling and branch protection are not built yet (0006).

## Decision

- Branches: `main` is production, `dev` is integration. Work branches:
  - `feature/<name>` from `dev`, pull request into `dev`, **squash merge** after the owner approves. The squash commit's title is a Conventional Commit.
  - `release/<x.y.z>` from `dev`, pull request into `main`, **merge commit**; tag `v<x.y.z>` on `main`.
  - `hotfix/<x.y.z>` from `main`, pull request into `main`, **merge commit**; tag `v<x.y.z>` on `main`.
  - After a release or a hotfix, back-merge **`main` into `dev`** (not the release branch), so the tag is reachable from `dev`.
- Never commit directly to `main` or `dev`.
- Commits are Conventional Commits with a scope where one applies: `feat(api):`, `fix(env):`, `test:`, `docs:`, `chore:`.
- Versions follow the commits (`feat` raises the minor, `fix` the patch) and are cut when the release branch is created.

## Why

- Squash keeps `dev` at one commit per feature.
- Release and hotfix use merge commits because squashing them makes `main` and `dev` diverge and every back-merge conflict, and makes the next changelog list shipped features again.
- Back-merging `main` keeps the tag reachable from `dev`; back-merging the release branch leaves it unreachable and recomputes the released version. Both were tested in `docs/research/2026-12-27-tooling-and-workflow/README.md`.

## Where it lives

- `CLAUDE.md` (Workflow).
- Tooling to come: cocogitto for versions and tags, GitHub rulesets limiting merge methods per branch, a CI check of pull request titles (0006).
