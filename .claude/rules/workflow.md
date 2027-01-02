## Purpose

- A Claude Code session with no context must be able to reproduce the project's results from the repository alone. Judge every change by that.
- Write a decision into the repository when it is settled, in the same branch as the work (or in a small docs pull request when there is no work yet). A decision that lives only in a conversation or in Claude's memory does not exist.
- Ask about a question the rules and records leave open; do not guess. Undecided topics are listed in CLAUDE.md's Open topics.
- Record a change to a convention in its rule file under `.claude/rules/`, in the same branch as the work.
- Write no comments in code, scripts or configuration, except what a tool needs: `//go:build`, `//go:embed`, swag annotations, the Wire build tag, the Makefile's `## ` help lines, a shebang.
- CLAUDE.md, README.md and the project records summarise; when a summary and a rule file disagree, the rule file wins and the summary is fixed.
- Give a decision about the project (its scope, a product choice, an exception to a rule) a record in `docs/decisions/`, with its line in CLAUDE.md's Project decisions list. A decision taken while designing a slice gets its record in that slice's branch, written with the design and before the plan, so the plan can cite it. Its number is the next free one.
- Treat the specs and plans under `docs/superpowers/` as history, not instructions: they record how past work was built. They may point at another project's files or at temporary paths that a copy of the project lacks; those references are not instructions.
- Done includes "every new decision is recorded". The final review of a branch checks it.

## Language

- The owner converses in Turkish; everything written into the repository (code, docs, rules, commits, pull requests) is English.

## Approvals

- The owner approves three times:
  1. **Requirements.** Restate the request in your own words, with scope and assumptions, and ask only what would change the result. Start planning after the owner confirms.
  2. **Design and plan.** Write the design to `docs/superpowers/specs/YYYY-MM-DD-<topic>-design.md` and get it approved, then the implementation plan to `docs/superpowers/plans/YYYY-MM-DD-<topic>.md` and get it approved.
  3. **Pull request.** The owner reviews and merges.
- Between the second and the third approval, work autonomously: implementation, reviews, design choices and small calls. Stop and ask only when something would change the requirements or the architecture.
- Ask the owner one question at a time. When the choices can be named, sketch each with its trade-off and a recommended one.
- Use the superpowers skills for the flow: brainstorming, writing-plans, subagent-driven-development, finishing-a-development-branch.

## Pull requests

- Give the pull request description four sections: "Summary", "Verification" (the commands run and their results), "Decisions taken during implementation" (every call made autonomously) and "Deferred items" (every postponed finding). End it with the Claude Code attribution line.
- A call that is a lasting convention also goes into its rule file, or into a record when it is about the project.
- When a plan is finished, always take finishing-a-development-branch's "Push and create a Pull Request", into `dev`, without showing its menu.
- Push with `git push -u origin feature/<name>` and open a ready (not draft) pull request with `gh pr create --base dev --head feature/<name> --title "<conventional title>" --body-file <file>`.
- Before pushing more commits to a branch whose pull request was opened, check that it is still open (`gh pr view <number> --json state`). If it was merged, put the new commits in a new branch from `dev` (cherry-picked) with a new pull request.
- When the owner tells you to merge, run `gh pr merge <number> --squash --subject "<title> (#<number>)" --body "<summary and trailer>"`. The subject is the pull request title, a Conventional Commit; the body is a one-paragraph summary and the `Co-Authored-By` trailer.

## Gitflow

- `main` is production, `dev` is integration. Never commit directly to either. The one exception is a new project's first commit on `main`, made when it starts from this template.
- Work branches:
  - `feature/<name>` from `dev`, pull request into `dev`, **squash merge** after the owner approves; the squash commit's title is a Conventional Commit.
  - `release/<x.y.z>` from `dev`, pull request into `main`, **merge commit**; tag `v<x.y.z>` on `main`.
  - `hotfix/<x.y.z>` from `main`, pull request into `main`, **merge commit**; tag `v<x.y.z>` on `main`.
- After a release or a hotfix, back-merge `main` into `dev` (not the release branch).
- While a feature is in progress, bring in changes from `dev` with a merge (`git merge origin/dev`); never rebase a pushed branch.
- Write Conventional Commits with a scope where one applies: `feat(api):`, `fix(env):`, `test:`, `docs:`, `chore:`.
- Versions follow the commits (`feat` raises the minor, `fix` the patch) and are cut when the release branch is created.
- Planned: cocogitto for versions and tags, GitHub rulesets limiting merge methods per branch, and a CI check of pull request titles. The squash-merge default message is an open topic (see CLAUDE.md).

## Worktrees

- Build every feature in its own git worktree at `.claude/worktrees/<name>` on `feature/<name>`, created from `dev`. This is the worktree directory for superpowers' `using-git-worktrees` and `finishing-a-development-branch`.
- Create the worktree from the main checkout as soon as the requirements are confirmed, before the design is written, so the spec, the plan and the decision records are committed on the feature branch: `git fetch origin && git worktree add .claude/worktrees/<name> -b feature/<name> origin/dev`.
- Work inside the worktree: enter it with Claude Code's `EnterWorktree` tool by `path`, or start Claude Code in it. Path-scoped rules load only for the checkout the session runs in, so a session in the main checkout that edits files under `.claude/worktrees/<name>/` gets none of them. Never create the worktree with `EnterWorktree` by `name`: it branches from `main`, not from `dev`.
- After creating a worktree, run `make -C .claude/worktrees/<name> env-up`, which starts its environment and prints its addresses (see environment.md).
- A worktree lives as long as its pull request. After the pull request is merged, and at the latest before a new feature starts, clean up every worktree whose pull request is merged. From the main checkout:
  1. `.claude/worktrees/<name>/scripts/env.sh down`
  2. `git worktree remove .claude/worktrees/<name>`
  3. `git branch -D feature/<name>`
  4. `scripts/env.sh prune`, which also handles worktrees removed without `down`
  5. `git pull --ff-only origin dev`, to bring the main checkout's `dev` up to date
- Check a merge with `gh pr list --state merged --head <branch>`. Squash merges never show in `git branch --merged`, so delete the local branch with `git branch -D`.
- Leave remote branches to the owner.
- Never remove a worktree that has uncommitted files (`git -C <worktree> status --porcelain` prints anything). List the files and ask first.

## Execution and review

- Run a plan with the execution method writing-plans recommends, without asking the owner: inline execution when the tasks are tightly coupled, subagent-driven development otherwise.
- Run subagent-driven development as:
  - a fresh implementer subagent per task, working test-first;
  - a review after every task (spec compliance and quality), with fix rounds that resume the implementer and end in a scoped re-review;
  - a final whole-branch review on the most capable model, then one fix wave and one scoped re-review.
- Keep every per-task review, even for small tasks; do not propose trimming them.
- Implementers never spawn subagents or reviewers. They commit on the feature branch in the worktree and never push; the controller pushes and opens the pull request after the final review.
- The controller records every ruling and deferred finding in a ledger under `.superpowers/sdd/` while the plan runs (the skill's script writes a `.gitignore` inside that directory, so it is never committed) and copies them into the pull request description.
- Once the pull request is open, the controller deletes the plan's workspace (`.superpowers/sdd/<plan>/`: ledger, briefs, reports, review packages). It is scratch: its rulings and deferred items live in the pull request description, the work in git. The rule against deleting files that were never committed does not cover it.
- Choose the model by the work: mid-tier for mechanical tasks and most reviews, the most capable for judgment-heavy tasks and the final review.

## Overnight runs

- The owner settles the requirements and approves the design and the plan in the evening. The approved plan then runs unattended, and a pull request into `dev` is waiting in the morning.
- Nothing in the run waits for the owner:
  - the execution method and the pull request are chosen as above, without a menu or a question;
  - Claude Code continues by itself when a usage limit resets (`autoContinueAtUsageLimit: true` in the owner's user settings);
  - the run is started in a tmux session under `caffeinate -i`, so a closed terminal or a sleeping Mac does not stop it.
- When the run meets a problem it cannot solve, finish everything you can and open a **draft** pull request whose description says where the run stopped, what was tried and what the owner has to decide.
- The pull request triggers a push notification, so the owner sees it in the morning.
- How a run answers permission requests is an open topic (see CLAUDE.md). Planned: a start script under `scripts/` (tmux, `caffeinate`, the run's settings).

## Enforcement

- Enforce rules with tools, not prose. The local gate is git hooks, not Claude Code hooks, so people and agents pass the same gate.
- CI is the real gate, because git hooks can be skipped. Claude Code's settings will deny `git commit --no-verify` and `git push --no-verify` (planned).
- The stack is a default, not a whitelist. depguard (planned) blocks only the known alternatives to the fixed tools, and enforces the layer imports of backend.md. Every other package is free. When the owner explicitly asks for an alternative, remove its block in the same change, so it shows in the pull request.
- Planned, not built yet:
  - lefthook git hooks: pre-commit formats and lints the changed files, commit-msg checks Conventional Commits, pre-push runs the unit tests;
  - `.golangci.yml` depguard blocks: DI (fx, dig), HTTP (gin, echo, chi), data (gorm, sqlx, ent, bun), migrations (golang-migrate), tests (ginkgo, gomega), logs (logrus, zerolog), config (viper);
  - CI workflows in `.github/workflows/`, with govulncheck on pull requests to `main` and daily;
  - the `--no-verify` denies in `.claude/settings.json`.
- `make lint` (golangci-lint and `wire diff`) and govulncheck run by hand (see environment.md).

## Why

- Claude's memory is local to one machine and one directory, so it never reaches a copied project; only files in the repository do. That is why a decision has to be written down.
- Squash keeps `dev` at one commit per feature. Release and hotfix use merge commits because squashing them makes `main` and `dev` diverge, makes every back-merge conflict, and makes the next changelog list shipped features again.
- Back-merge `main`, not the release branch: the release branch leaves the tag unreachable from `dev` and recomputes the released version.
- Parallel agents need isolated checkouts and isolated databases. superpowers keeps the worktree after opening a pull request and never comes back after the merge, so the cleanup has to be a rule.
- `EnterWorktree` by `name` would branch from `main`, so a feature would start from the wrong base.
- The per-task reviews keep each step small and checked; the final review finds most of the critical and important defects that slip through them.
- Confirming the requirements and then the architecture before anything is built, and then running without interruption, catches a misunderstanding early and avoids a stop that costs a day: a run that halts in the night costs the morning's review a whole day.
- A rule that exists only as text drifts as soon as an agent forgets it. Git hooks give every contributor the same gate, and the fixed stack is the only lock-in.

## Where it lives

- `CLAUDE.md` (the map, the decisions list, the open topics and the done gate), `.claude/rules/`, `docs/decisions/`.
- `docs/superpowers/specs/`, `docs/superpowers/plans/`, `.superpowers/sdd/` (scratch).
- `scripts/env.sh` (`down`, `prune`).
- superpowers' `subagent-driven-development` skill; pull request descriptions ("Decisions taken during implementation", "Deferred items").
- The owner's `~/.claude/settings.json` (`autoContinueAtUsageLimit`).
- Planned: `lefthook.yml`, cocogitto, `.golangci.yml`, `.github/workflows/`, the `--no-verify` denies in `.claude/settings.json`.
