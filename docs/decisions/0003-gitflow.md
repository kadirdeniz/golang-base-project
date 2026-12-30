# 0003. Gitflow

Status: accepted, 2026-12-27. Release tooling and branch protection are not built yet (0006).

## Decision

- Branches: `main` is production, `dev` is integration. Work branches:
  - `feature/<name>` from `dev`, pull request into `dev`, **squash merge** after the owner approves. The squash commit's title is a Conventional Commit.
  - `release/<x.y.z>` from `dev`, pull request into `main`, **merge commit**; tag `v<x.y.z>` on `main`.
  - `hotfix/<x.y.z>` from `main`, pull request into `main`, **merge commit**; tag `v<x.y.z>` on `main`.
  - After a release or a hotfix, back-merge **`main` into `dev`** (not the release branch), so the tag is reachable from `dev`.
- The squash commit's subject is the pull request title, a Conventional Commit, followed by `(#<number>)`; its body is a one-paragraph summary and the `Co-Authored-By` trailer. When the owner tells Claude to merge, Claude runs `gh pr merge <number> --squash --subject "<title> (#<number>)" --body "<summary and trailer>"`. When the owner merges on GitHub, GitHub proposes the commit list as the body until the repository's squash default is set (0006).
- A finished branch is pushed with `git push -u origin feature/<name>` and opened as a ready (not draft) pull request with `gh pr create --base dev --head feature/<name> --title "<conventional title>" --body-file <file>`.
- While a feature is in progress, changes from `dev` are brought in with a merge (`git merge origin/dev`), never by rebasing a pushed branch.
- Before pushing more commits to a branch whose pull request was opened, check that the pull request is still open (`gh pr view <number> --json state`). If it was merged, the new commits go in a new branch from `dev` (cherry-picked) and a new pull request.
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
