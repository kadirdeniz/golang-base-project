# The Rules in One Place and the New-Project Script: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Three things:
- move every convention from the 21 decision records into path-scoped `.claude/rules/` files;
- turn CLAUDE.md into a short map and README.md into a guide for people;
- add `scripts/new-project.sh`, which turns a fresh clone into a new project that passes its done gate.

**Architecture:**
- **The rule files come first** (Tasks 1–3). Each is written from its source records, which stay untouched until the switch, so each task can be checked bullet by bullet against them.
- **Task 4 is the switch.** It deletes the moved records, keeps two project records, and rewrites CLAUDE.md and README.md.
- **Task 5 adds the script** and proves it on a throwaway clone.
- **The controller closes the plan** with a zero-context question check.

**Tech Stack:** Markdown, Claude Code rules (`.claude/rules/*.md` with `paths:` frontmatter), bash, perl, git, the existing make targets.

**Spec:** `docs/superpowers/specs/2027-01-02-project-template-design.md`. Read it first, especially its mapping table and "Calls made after the builder check".

## Global Constraints

**Writing**
- Everything written into the repository is English. Code, scripts and configuration have no comments, except what a tool needs.
- The two HTML comment marker pairs are tool-needed for the script:
  - `<!-- project:start -->` / `<!-- project:end -->` in CLAUDE.md and README.md;
  - `<!-- decisions:start -->` / `<!-- decisions:end -->` in CLAUDE.md.

**Rule files**
- They live in `.claude/rules/`: `workflow.md`, `backend.md`, `http-api.md`, `data.md`, `tests.md`, `web.md` (and `web-data.md` if `web.md` would pass about 150 lines), and `environment.md`.
- Each starts with YAML frontmatter `paths:` listing the spec's globs. `workflow.md` has no frontmatter: it is always loaded.
- The globs are:
  - `backend.md`: `cmd/**`, `internal/**`, `go.mod`;
  - `http-api.md`: `internal/adapters/http/**`, `api/**`;
  - `data.md`: `internal/adapters/database/**`;
  - `tests.md`: `**/*_test.go`, `test/**`, `web/**/*.test.*`, `web/src/testing/**`;
  - `web.md` (and `web-data.md`): `web/**`;
  - `environment.md`: `Makefile`, `scripts/**`, `deployments/**`, `build/**`, `.env*`, `.air.toml`.
- Each file holds:
  - the rules as short imperative bullets under `##` headings;
  - then `## Why`: keep a reason only when a reasonable engineer could otherwise undo the rule;
  - then `## Where it lives`: the files.
- A rule file contains no dates, no status lines, no "the owner said" or "decided", no record numbers (`0016`), and no history of what a rule used to be.
  - Cross-references name the file: `see data.md`.
  - Something planned but not built is stated as the current state: "planned: …".
- Content is moved, not re-decided. Every rule that is still true in a source record appears in its rule file.
  - When a record contradicts the code, write what the code does. List the contradiction in the task report, for the pull request.
- The owner's way of working travels to every project. `workflow.md` includes the rule: "The owner converses in Turkish; everything written into the repository is English."

**Changes**
- No application behaviour changes. The only code changes are:
  - `|| true` (or an equivalent) on the `down` in `scripts/env.sh`'s e2e EXIT trap;
  - the new `scripts/new-project.sh`.

**Commits and Docker**
- Commits follow Conventional Commits, scopes `docs` or `build`. Each message ends with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never push.
- Docker: never touch another Compose project's resources (`golang-base-project-main-*`, `deployments-postgres-1`, anything not created by the task). Remove only what the task created.

**Style**
- Keep it simple (owner). Add no tooling, linter or generator beyond the script.

## Review Focus

1. **A rule that silently disappears in the move.** Every still-true rule of each source record is in its rule file.
   - Pinned in Tasks 1–3, Step 2, by a record → section mapping in the report.
   - Also pinned by the controller's zero-context check.
2. **A `paths:` glob that matches nothing,** so the rule never loads. Pinned in Tasks 1–3, Step 3: every glob must match at least one tracked file (`git ls-files` with the equivalent pathspec).
3. **`new-project.sh` run the wrong way:** on a dirty tree, a second time, with no argument, or with a bad module path or name. Each must exit non-zero with a one-line message and change nothing. Pinned in Task 5, Step 2.
4. **A new project that still names this repository:** `golang-base-project`, "reference project", or its history. Pinned in Task 5, Step 4: `git grep` in the copy finds nothing.
5. **A README command that does not exist.** Every `make <target>` README names is listed by `make help`. Pinned in Task 4, Step 4.

---

### Task 1: The backend, HTTP API and data rules

**Files:**
- Create: `.claude/rules/backend.md`, from 0007, 0008, 0011 and the logging part of 0009.
- Create: `.claude/rules/http-api.md`, from 0009 (problem+json, problem types, `requestId`), 0010 and 0019.
- Create: `.claude/rules/data.md`, from 0012.
- Do not modify `docs/decisions/` or CLAUDE.md. Task 4 does the switch.

**Interfaces:**
- Produces: the three files with the globs from Global Constraints. Task 4's CLAUDE.md rule map names them.
- 0007's line "the todo slice is the canonical example of every layer" (its file list) goes into `backend.md`, stated as the current rule. 0007's "specs and plans are history" line goes to `workflow.md` in Task 3, not here.

- [ ] **Step 1: Write the three files** from their source records (`docs/decisions/00NN-*.md`), by the Global Constraints.

- [ ] **Step 2: Map every bullet.** In the report, add a table for each source record:

  | record bullet (first words) | rule file § heading | kept / dropped (why) |
  |---|---|---|

  Only history (dates, attributions, former states) may be dropped. A "why" may be dropped by the Global Constraints rule.

- [ ] **Step 3: Check the globs.** For each glob, run `git ls-files -- ':(glob)<glob>' | head -3`.
  - Expected: at least one file for every glob.

- [ ] **Step 4: Check the forbidden content.** Run `grep -n -E '(^|[^0-9])0[0-9]{3}([^0-9]|$)|20[0-9]{2}-[0-9]{2}-[0-9]{2}|[Oo]wner (said|decided|chose)|Status:' .claude/rules/{backend,http-api,data}.md`.
  - Expected: no output.

- [ ] **Step 5: Commit.** Message: `docs: write the backend, HTTP API and data rules`.

---

### Task 2: The test and web rules

**Files:**
- Modify (rewrite): `.claude/rules/tests.md`, from 0016.
  - It holds the Go test rules, the web test rules, `src/testing/`, the e2e project, the Linux root-owned report note and the commands.
  - Its frontmatter globs are the four in Global Constraints. The current file only points at 0016, and that pointer goes.
- Create: `.claude/rules/web.md` from 0020 and 0021, or `web.md` (0020) plus `web-data.md` (0021) if one file would pass about 150 lines.

**Interfaces:**
- Consumes: the Task 1 file names, for cross-references.
- Produces: `tests.md` and `web.md` (and `web-data.md`), for Task 4's rule map.

- [ ] **Step 1: Write the files** by the Global Constraints. Keep:
  - the shadcn and init commands from 0020 (they reproduce the setup);
  - the palette tokens' rule;
  - the WCAG AA rule.

  Drop the "owner to confirm" and date notes.

- [ ] **Step 2: Map every bullet,** as in Task 1, Step 2, for 0016, 0020 and 0021.

- [ ] **Step 3: Check the globs,** as in Task 1, Step 3.

- [ ] **Step 4: Check the forbidden content,** as in Task 1, Step 4, on these files.

- [ ] **Step 5: Commit.** Message: `docs: write the test and web rules`.

---

### Task 3: The workflow and environment rules, and the e2e trap fix

**Files:**
- Create: `.claude/rules/workflow.md`, always loaded, with no frontmatter. It comes from:
  - 0001: recording decisions and the zero-context yardstick, stated for any project;
  - 0002, 0003, 0004, 0005 (including the SDD workspace rules), 0006 (hooks, CI and depguard as planned) and 0018;
  - 0007's line on specs and plans as history, worded as in the spec;
  - the Turkish and English rule;
  - from CLAUDE.md's Workflow section: every line that is a rule.
- Create: `.claude/rules/environment.md`, from 0014, 0015 and 0017. It holds the images, the migration image and the pipeline, the development environment, the e2e run (the project `e2e-<project>`, the trap, the logs when the run fails, the `frontend` alias), and the toolchain.
  - The done gate itself stays in CLAUDE.md (Task 4). `environment.md` states how each gate command works.
- Modify: `scripts/env.sh`. The `down` in the e2e EXIT trap becomes `… down --volumes --remove-orphans || true`, or an equivalent, so a failing `down` cannot replace the tests' exit code.

**Interfaces:**
- Produces: `workflow.md` and `environment.md`, for Task 4's rule map.
- The rule on decisions in `workflow.md` is the new model:
  - a change to a convention is made in its rule file, in the same branch as the work;
  - a decision about the project (scope, a product choice, an exception to a rule) gets a record in `docs/decisions/`, listed in CLAUDE.md;
  - an undecided question goes into CLAUDE.md's Open topics.

- [ ] **Step 1: Write the two rule files** by the Global Constraints.

- [ ] **Step 2: Map every bullet,** as in Task 1, Step 2, for 0001 (its generic part), 0002–0006, 0014, 0015, 0017, 0018 and CLAUDE.md's Workflow section.

- [ ] **Step 3: Check the globs,** as in Task 1, Step 3, for `environment.md`.

- [ ] **Step 4: Check the forbidden content,** as in Task 1, Step 4.

- [ ] **Step 5: Prove the trap fix.** Run `make test-e2e` once.
  - Expected: `4 passed`, exit 0, and nothing left under `label=com.docker.compose.project=e2e-golang-base-project-template`.

- [ ] **Step 6: Commit.** Two commits:
  - `docs: write the workflow and environment rules`;
  - `fix(build): keep the e2e exit code when the cleanup fails`.

---

### Task 4: The switch: project records, CLAUDE.md and README.md

**Files:**
- Delete: `docs/decisions/0002`–`0012` and `0014`–`0021`, the 19 records whose content is now in the rule files.
- Replace:
  - `docs/decisions/0001-purpose-and-yardstick.md`, rewritten for this repository only: the reference purpose and the yardstick as they apply here;
  - `docs/decisions/0002-application-scope.md`, from 0013, with the todo scope and the order of the slices.

  Both keep the record template from `docs/decisions/README.md`, including a `Status:` line.
- Modify: `docs/decisions/README.md`. This folder holds decisions about this project only. Conventions live in `.claude/rules/`. Open topics stay in CLAUDE.md. Keep the template.
- Modify (rewrite): `CLAUDE.md`, in the spec's order:
  1. the project paragraph between the project markers;
  2. the workflow in three lines, pointing to `workflow.md`;
  3. the commands and the done gate, as today, with the record numbers replaced by rule file names;
  4. the rule map, one line per rule file;
  5. the project decisions index between the decisions markers;
  6. the open topics and later steps.

  Target: under 50 lines.
- Modify (rewrite): `README.md`, by the spec's README section, except "Start a new project", which Task 5 adds. It carries the project paragraph between the project markers, with the same text as CLAUDE.md's.
- Modify:
  - `web/AGENTS.md` and `web/CLAUDE.md`, only if they name a record number;
  - any remaining file outside `docs/superpowers/` and `docs/research/` that names a record number: replace it with the rule file.

**Interfaces:**
- Consumes: every rule file from Tasks 1–3.
- Produces, for Task 5:
  - the marker pairs;
  - the decisions index with its two lines;
  - README's headings, among them `## Rules and decisions`, after which Task 5 inserts `## Start a new project from this repository`.

- [ ] **Step 1: Write the records, CLAUDE.md and README.md,** and delete the 19 records.

- [ ] **Step 2: Check that nothing points at a deleted record.** Run `git grep -n -w -E '00(0[2-9]|1[0-9]|2[01])' -- ':!docs/superpowers' ':!docs/research'`.
  - Expected: only lines inside the two project records that name each other, or nothing.

- [ ] **Step 3: Check the markers.** Run `grep -c -e '<!-- project:start -->' -e '<!-- project:end -->' CLAUDE.md README.md` and `grep -c -e '<!-- decisions:start -->' -e '<!-- decisions:end -->' CLAUDE.md`.
  - Expected: 2 per file for the project markers, and 2 for the decisions markers.

- [ ] **Step 4: Check every command README names** (Review Focus 5). Every `make <target>` in README.md appears in `make help`.
  - Expected: no missing target.

- [ ] **Step 5: Check the length.** Run `wc -l CLAUDE.md`.
  - Expected: under 50.

- [ ] **Step 6: Commit.** Message: `docs: keep only project decisions in docs/decisions and rewrite CLAUDE.md and README`.

---

### Task 5: `scripts/new-project.sh` and its proof

**Files:**
- Create: `scripts/new-project.sh`, executable, with the spec's steps and refusals.
  - It uses bash with `set -euo pipefail`, no comments, and `perl -pi -e` for the in-place replacements (portable across macOS and Linux).
  - It replaces the text between the marker pairs.
  - Its placeholder text is the builder's call. It must say plainly that the paragraph describes the project and is to be replaced.
  - `.gitkeep` keeps `docs/superpowers/specs/` and `docs/superpowers/plans/`.
  - It deletes itself, and removes README's "Start a new project" section.
  - Its printed next steps include "check LICENSE".
- Modify: `README.md`. Insert `## Start a new project from this repository` after `## Rules and decisions`. It holds the steps:
  1. clone;
  2. `scripts/new-project.sh github.com/<owner>/<name>`;
  3. review and commit;
  4. set the remote;
  5. `make env-up` and the done gate;
  6. replace the todo example with the first feature, following its pattern.

  It also says what the script changes and what it leaves.

**Interfaces:**
- Consumes: Task 4's markers, the decisions index, README's headings, and `docs/decisions/0001-*.md` and `0002-*.md` (removed by the script).
- Usage: `scripts/new-project.sh <module path>`, where the module path matches `^[a-z0-9.-]+(/[A-Za-z0-9._-]+)+$` and the last segment matches `^[a-z][a-z0-9-]*$`. The old module path is read from `go.mod`.

- [ ] **Step 1: Write the script and the README section, then commit them.** Two commits:
  - `build: add the new-project script`;
  - `docs: explain starting a new project from this repository`.

  The proofs below clone the committed branch, so the script must be committed first.

- [ ] **Step 2: Prove the refusals** (Review Focus 3) on a throwaway clone. Set `C=$(mktemp -d)/sample-app` under the scratchpad, then run `git clone -q --branch feature/template "$PWD" "$C"`. Each of these must exit non-zero, print one line, and leave `git -C "$C" status --porcelain` empty and `go.mod` unchanged:
  - no argument;
  - `scripts/new-project.sh Sample`;
  - `scripts/new-project.sh github.com/example/Sample_App`;
  - a dirty tree (`touch "$C/x"`, run, then remove `x`).

- [ ] **Step 3: Run it for real.** Run `scripts/new-project.sh github.com/example/sample-app` in `$C`.
  - Expected: exit 0, and the next steps are printed.
  - Then run it a second time. Expected: it refuses, because the module is already renamed, and the tree is unchanged.

- [ ] **Step 4: Check that no trace of this repository is left** (Review Focus 4). In `$C`:
  - `git grep -n -i -e 'golang-base-project' -e 'reference project'` prints nothing;
  - `ls docs/decisions` shows only `README.md`;
  - `docs/superpowers/specs` and `docs/superpowers/plans` hold only `.gitkeep`;
  - `docs/research` is gone;
  - `scripts/new-project.sh` is gone;
  - CLAUDE.md and README show the placeholder between the markers;
  - the decisions index is empty.

- [ ] **Step 5: Run the done gate in the copy** (the spec's "Proof").
  1. In `$C`, commit the script's result in the throwaway clone only (`git -C "$C" add -A && git -C "$C" commit -qm init`). Then run:
     - `make env-up`;
     - `make lint`, `make test`, `make build`;
     - `make generate`, then `git status --porcelain`, which must print nothing;
     - `make web-install`, `make web-lint`, `make web-test`;
     - `make test-e2e`.

     Expected: all pass. `make test-e2e` reports `4 passed`.
  2. Then, in `$C`:
     - run `scripts/env.sh down`;
     - remove the copy's e2e images (`docker image ls` filtered by the copy's e2e project name) and its `sample-app-*` images;
     - delete `$C`.

- [ ] **Step 6: Commit any fix the proofs needed** in this worktree, as `fix(build): …` or `docs: …`, and re-run the proof it affects.

---

## Closing checks (controller)

1. **Zero-context check.**
   - The controller dispatches a question writer. Given only the old records at `b85147e` (`git show b85147e:docs/decisions/<file>`), it writes 15 questions, at least one per rule file, each with its expected answer and source line. The result goes to the plan workspace.
   - The controller then dispatches a fresh answerer. Given only the worktree at HEAD (CLAUDE.md, `.claude/rules/`, README, `docs/decisions/`, the code) and no conversation, it answers them.
   - Expected: every answer matches. A mismatch is a finding for the final fix wave.
2. **This repository's done gate on HEAD.** Run:
   - `make fmt`, `make lint`, `make test`, `make build`;
   - `make generate`, with a clean status afterwards;
   - govulncheck;
   - `make web-lint`, `make web-test`, `make web-build`;
   - `make test-e2e`.

   Expected: all pass.
