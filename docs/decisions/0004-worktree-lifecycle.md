# 0004. Worktree lifecycle

Status: accepted, 2026-12-27.

## Decision

- Every feature is built in its own git worktree at `.claude/worktrees/<name>` on `feature/<name>`, created from `dev`. `.claude/worktrees/` is declared as the worktree directory for superpowers' `using-git-worktrees` and `finishing-a-development-branch`.
- The worktree is created from the main checkout as soon as the requirements are confirmed, before the design is written, so the spec, the plan and the decision records are committed on the feature branch: `git fetch origin && git worktree add .claude/worktrees/<name> -b feature/<name> origin/dev`.
- The session then works inside the worktree: enter it with Claude Code's `EnterWorktree` tool by `path`, or run every command from the worktree's absolute path. Never create the worktree with `EnterWorktree` by `name`: it branches from the default branch (`main`), not from `dev`.
- Creating a worktree is followed by `make -C .claude/worktrees/<name> env-up`, which starts the worktree's own environment (0015).
- A worktree lives as long as its pull request. After the pull request is merged, and at the latest before a new feature starts: stop its environment (`.claude/worktrees/<name>/scripts/env.sh down`), remove the worktree, delete its local branch, and run `scripts/env.sh prune` from the main checkout for worktrees removed without `down`.
- A merge is checked with `gh pr list --state merged --head <branch>`, because squash merges never show in `git branch --merged`; the local branch is deleted with `git branch -D`.
- The exact cleanup, from the main checkout: `.claude/worktrees/<name>/scripts/env.sh down`, `git worktree remove .claude/worktrees/<name>`, `git branch -D feature/<name>`, `scripts/env.sh prune`, then `git pull --ff-only origin dev` to bring the main checkout's `dev` up to date. Remote branches are left to the owner.
- A worktree with uncommitted files is never removed without asking the owner.

## Why

- Parallel agents need isolated checkouts and isolated databases.
- superpowers keeps the worktree after opening a pull request and never comes back after the merge, so the cleanup has to be a rule.

## Where it lives

- `CLAUDE.md` (Worktrees).
- `scripts/env.sh` (`down`, `prune`).
