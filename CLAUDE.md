# CLAUDE.md

## Worktrees

- Feature work happens in a git worktree at `.claude/worktrees/<name>` on `feature/<name>`, branched from `dev`. This is the worktree directory for superpowers' `using-git-worktrees` and `finishing-a-development-branch`.
- Creating a worktree is followed by `make -C .claude/worktrees/<name> env-up`, which starts its environment and prints its addresses.
- A worktree lives as long as its pull request. Once the pull request is merged, and at the latest before a new feature starts, clean up every worktree whose pull request is merged: run `.claude/worktrees/<name>/scripts/env.sh down`, remove the worktree, then delete its local branch. After removing worktrees, run `scripts/env.sh prune` from the main checkout.
- Check merges with `gh pr list --state merged --head <branch>`. Squash merges never appear in `git branch --merged`, so the local branch is deleted with `git branch -D`.
- Never remove a worktree that has uncommitted files (`git -C <worktree> status --porcelain` prints anything). List the files and ask first.
