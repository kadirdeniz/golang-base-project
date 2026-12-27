# 0004. Worktree lifecycle

Status: accepted, 2026-12-27.

## Decision

- Every feature is built in its own git worktree at `.claude/worktrees/<name>` on `feature/<name>`, created from `dev`. `.claude/worktrees/` is declared as the worktree directory for superpowers' `using-git-worktrees` and `finishing-a-development-branch`.
- Creating a worktree is followed by `make -C .claude/worktrees/<name> env-up`, which starts the worktree's own environment (0015).
- A worktree lives as long as its pull request. After the pull request is merged, and at the latest before a new feature starts: stop its environment (`.claude/worktrees/<name>/scripts/env.sh down`), remove the worktree, delete its local branch, and run `scripts/env.sh prune` from the main checkout for worktrees removed without `down`.
- A merge is checked with `gh pr list --state merged --head <branch>`, because squash merges never show in `git branch --merged`; the local branch is deleted with `git branch -D`.
- A worktree with uncommitted files is never removed without asking the owner.

## Why

- Parallel agents need isolated checkouts and isolated databases.
- superpowers keeps the worktree after opening a pull request and never comes back after the merge, so the cleanup has to be a rule.

## Where it lives

- `CLAUDE.md` (Worktrees).
- `scripts/env.sh` (`down`, `prune`).
