# The rules in one place, and starting a new project from this repository

Date: 2027-01-02. Branch: `feature/template`.

## Intent

This repository exists so that new projects can copy it. Today, a project cloned from it gets a mix of three things:

1. the conventions it should follow;
2. the way the owner works;
3. this repository's own story.

The owner wants that tidied before auth: "bir sonraki proje bu repodan clonelandığında nasıl olacak oralara dokunalım … çok fazla decision bulunuyor … bunlar çok dağılmadan bir toparlayalım".

What a clone gets today:

- **21 decision records (about 760 lines) that mix three kinds of content:**
  - **How code is written:** layout, errors, bodies, deadlines, data, the list API, tests, web, Docker, the environment, the toolchain.
  - **How work is done:** approvals, gitflow, worktrees, execution and review, overnight runs, enforcement.
  - **This repository's own story:**
    - 0001 says "this is a reference todo project";
    - 0013 holds the todo scope and the order of slices;
    - dated status lines record how each rule changed;
    - "the owner said" appears 53 times.
- **CLAUDE.md** tells a new project that it is "a reference project: a deliberately small todo app".
- **README.md** is two lines.
- **This repository's history:** 5 specs, 5 plans and 4 research notes under `docs/`, which reference record numbers, fitness-app paths and temporary paths.
- **The project name** `golang-base-project` appears about 160 times: the Go module path in every import, `.golangci.yml`, `.mockery.yml`, and, derived from `go.mod`, the Compose project names and the image names. Nothing says how to rename it.
- **Claude's reading path:** Claude reads CLAUDE.md's index, then several records, for every task. `.claude/rules/` files load on their own when Claude touches matching files, but the only one there (`tests.md`) just points at 0016.

**Agreed with the owner (approach (a)):** a new project starts with one current set of rules and the todo app as its working example. The first real feature copies the todo's pattern, and the todo is deleted after that. This repository's history does not travel.

## Goals

- **Every convention lives in one place:** `.claude/rules/`, grouped by area.
  - Each file holds the current rule and a short why. There are no dates, status lines or "the owner said".
  - Each file loads when Claude works on matching files, or always, for the workflow.
- **CLAUDE.md is a short map:** a one-paragraph project description, the workflow in brief, the commands, which rule file covers which work, and the open topics.
- **README.md is for people:** what the project is, prerequisites, quick start, commands, layout, tests, where the rules are, and how to start a new project from this repository.
- **`docs/decisions/` holds only decisions about this project** (not conventions):
  - Here it keeps two records: this repository's purpose and yardstick, and the application scope.
  - In a new project it starts empty, with its README and template.
- **`scripts/new-project.sh <module path>` turns a fresh clone into a new project.** It:
  - renames the module and the project everywhere;
  - removes this repository's history and its project records;
  - resets CLAUDE.md's and README's project paragraph;
  - leaves a project that passes its done gate.
- **Nothing is lost.** Every rule in the 21 records is in a rule file, or, when it is this repository's own, in its two project records.

## Non-goals

- No change to application behaviour, the API or the web screen.
- No auth, CI, lefthook or depguard. Those stay "later steps".
- No new conventions. Content is moved and rewritten as current rules, not re-decided. An inconsistency found while merging is fixed to match the code, and listed in the pull request.
- No GitHub template-repository settings, and no `gh repo create`. The script works on any clone.

## Anti-goals

- A rule stated in two places, for example once in a rule file and again in CLAUDE.md or README. CLAUDE.md and README link to rules and do not restate them. The only exception is the commands, which README lists for people.
- A rule file that is just a pointer to another document. The file holds the rule.
- A new project that still names `golang-base-project`, the todo reference purpose, or this repository's dates and history.
- A rename script that leaves a project that does not build, or does not pass `make lint`, `make test` and `make test-e2e`.
- Losing a rule that lives in a record today, or a "why" the owner would want kept.

## Approaches

- **Where conventions live:**
  - **Chosen:** `.claude/rules/` files, path-scoped. Claude Code loads each one when it works on matching files, so an agent gets the right rules without reading an index, and a human reads the same files through README.
  - **Rejected:** keep the ADR records and regroup them into fewer records. They stay history-shaped, with status lines, and Claude still has to find them.
  - **Rejected:** one handbook document. It is always loaded or never, and it is long.
- **The todo app in a new project:**
  - **Chosen (owner):** (a) it stays as the example, and the history goes.
  - **Rejected:** (b) keep everything.
  - **Rejected:** (c) delete the todo too, which leaves no working pattern to copy.
- **Starting a new project:**
  - **Chosen:** a one-shot script. Its result is provable: run it on a copy and run the done gate there.
  - **Rejected:** a README checklist only. About 160 replacements by hand are error-prone.

## Design

### The rule files (`.claude/rules/`)

Each file starts with the `paths:` frontmatter Claude Code uses (none for always-loaded files). It then holds the rules as short imperative bullets grouped under headings, a `## Why` with the reasons worth keeping, and `## Where it lives` with the files.

The mapping below is the builder's checklist: every bullet of every listed record lands in its file.

| File | Loads | From records |
|---|---|---|
| `workflow.md` | always | 0001 (recording decisions and the yardstick, as rules for any project), 0002, 0003, 0004, 0005, 0006, 0018 |
| `backend.md` | `cmd/**`, `internal/**`, `go.mod` | 0007, 0008, 0011; the logging part of 0009 |
| `http-api.md` | `internal/adapters/http/**`, `api/**` | 0009 (problem+json, problem types), 0010, 0019 |
| `data.md` | `internal/adapters/database/**` | 0012 |
| `tests.md` | `**/*_test.go`, `test/**`, `web/**/*.test.*`, `web/src/testing/**` | 0016 |
| `web.md` | `web/**` | 0020, 0021 |
| `environment.md` | `Makefile`, `scripts/**`, `deployments/**`, `build/**`, `.env*`, `.air.toml` | 0014, 0015, 0017 |

- A rule file may be as long as its content needs. `web.md` can be split into `web.md` and `web-data.md` if it passes about 150 lines (the builder's call).
- Cross-references between rule files name the file (`see data.md`), never a record number.
- The done gate and the commands stay in CLAUDE.md, because every task needs them. `environment.md` explains the environment behind them.
- The records' "Where it lives" content becomes each file's `## Where it lives`.
- Record numbers disappear from code and configuration comments (there are none today), from the rules and from CLAUDE.md.

### `docs/decisions/` after the move

- `README.md` explains that this folder holds decisions about this project: scope, product choices, and exceptions to a rule.
  - A change to a convention is made in its rule file, in the same branch as the work.
  - The file keeps the template. It also says that open topics stay in CLAUDE.md until they are decided.
- This repository keeps two project records, renumbered:
  - `0001-purpose-and-yardstick.md`: the reference purpose and the zero-context yardstick, as they apply to this repository;
  - `0002-application-scope.md`: from 0013.
- The other 19 records are deleted. Their content is in the rule files, and git keeps their history.
- The specs, plans and research notes stay in this repository as its history. `workflow.md` says they are history, not instructions, which is what 0007 says today.

### CLAUDE.md

In this order:

1. **The project paragraph.** Here it describes the reference repository. After `new-project.sh`, it is a single placeholder line the owner replaces.
2. **Workflow in brief.** Three lines that point to `workflow.md`, which is always loaded.
3. **Commands and the done gate,** as today.
4. **The rule map:** one line per rule file, saying what it covers.
5. **Project decisions:** the index of `docs/decisions/`.
6. **Open topics and later steps,** as today.

Target: well under today's 63 lines.

### README.md

For people:

- what this is, with the project paragraph;
- the stack;
- prerequisites: Go 1.27.5, Node 26, pnpm 12.16.1, Docker with Compose v5;
- quick start: `make env-up`, `make migrate`, `make dev`, `make web-install`, `make web-dev`, then the URLs `make urls` prints;
- the commands, with one line each;
- the layout: a short tree of the top-level folders;
- tests: the three kinds, and where each lives;
- "Rules and decisions": links to `.claude/rules/` and `docs/decisions/`;
- "Start a new project from this repository": the steps and what the script does.

### `scripts/new-project.sh <module path>`

- **Usage:** in a fresh clone, run `scripts/new-project.sh github.com/<owner>/<name>`. The new name is the last path segment.
- **Refuses to run when:**
  - the working tree is dirty;
  - the module is already renamed;
  - the argument is not a module path;
  - the new name is not `^[a-z][a-z0-9-]*$`.
- **Steps:**
  1. `go mod edit -module <module path>`, then replace the old module path in every tracked file. This covers the Go imports, `.golangci.yml` and `.mockery.yml`.
  2. Replace the remaining `golang-base-project` occurrences in tracked files outside `docs/` with the new name. Examples: README's title, `web/package.json`'s `name`. The builder lists every occurrence in the plan.
  3. Regenerate what depends on the module (`make generate`), so the generated files match.
  4. Remove `docs/superpowers/specs/*`, `docs/superpowers/plans/*` and `docs/research/`. The empty `specs/` and `plans/` folders stay, with a `.gitkeep`, because the workflow writes there.
  5. Remove this repository's project records. `docs/decisions/` keeps only its `README.md`, and CLAUDE.md's project-decisions index is emptied.
  6. Reset CLAUDE.md's and README's project paragraph to the placeholder.
  7. Delete `scripts/new-project.sh` itself, and its line in README.
  8. Print the next steps:
     - review the diff;
     - commit;
     - set the git remote;
     - run `make env-up` and the done gate;
     - replace the todo example with the first feature, following its pattern.
- **The script does not:**
  - commit;
  - touch git remotes;
  - delete the todo code;
  - change `.claude/settings.json`.
- **Written like `scripts/env.sh`:** bash, `set -euo pipefail`, no comments. It runs on macOS and Linux, so no GNU-only `sed -i`: use a portable form such as a temp file, or `perl -pi`.

### Proof

- **Zero-context check.** A fresh subagent, given only the repository and no conversation, answers a fixed set of about fifteen questions. The questions cover every rule file. Examples:
  - "how does a handler bind a PATCH body";
  - "what does a list endpoint answer";
  - "where do web integration tests fake HTTP";
  - "how do I start an e2e run";
  - "what must a branch pass before its pull request".

  Each answer must match the old records.
- **The script on a throwaway copy.**
  1. Clone the branch into a temporary directory and run `scripts/new-project.sh github.com/example/sample-app`.
  2. Then: `git grep golang-base-project` finds nothing outside `.git`; `make lint`, `make test`, `make build`, `make web-lint`, `make web-test` and `make test-e2e` pass there; `make generate` leaves `git status` as the script left it.
  3. Tear down that copy's environments and delete it.
- **This repository's done gate** still passes, since no code changes except the small fix below.

### Folded in from PR #11

Three small follow-ups from PR #11 come along:

- The `down` in `scripts/env.sh`'s EXIT trap must not replace the tests' exit code. Add `|| true`, or an equivalent.
- The two record wordings go away with the rewrite. The rule now says the logs print when the run fails.
- The 0016 status-line punctuation goes away with the rewrite as well.

## Calls made after the builder check

These are my calls, not the owner's. They follow from 0001: this repository exists so that Claude builds the owner's projects the owner's way.

- **The owner's way of working travels unchanged to every new project.** `workflow.md` is always loaded. It holds:
  - the three approvals;
  - gitflow, worktrees, subagent-driven execution and the SDD workspace rules;
  - overnight runs and the enforcement plans;
  - the rule that the owner converses in Turkish and everything written into the repository is English.
- **Every rule that is still true stays, written as a current rule.** Only history goes: dates, "the owner said", what a rule used to be. Something planned but not built is kept as the current state, for example "git hooks and CI are planned: …".
- **The statement about specs and plans holds in both repositories.** `workflow.md` says: "specs and plans under `docs/superpowers/` record how past work was built; they are history, not instructions". That stays true in a new project, whose folders fill with its own specs and plans.
- **Open topics and later steps stay in a new project.** They are questions about the conventions, which the new project inherits with the same gaps. Only items about this repository's own scope would go, and there are none today.
- **`LICENSE` is Apache 2.0 with no copyright holder filled in.** The script leaves it as it is, and its next steps say to check the license.
- **On the throwaway copy, a failing command is a blocker.** That includes `make test-e2e`. The script must leave a project that passes its done gate. `make generate` after the script must produce no diff, which shows the script's own regeneration was complete.

## Left to the builder

- **The exact headings inside each rule file,** and whether `web.md` is split.
- **Which "why" lines to keep.** The rule: keep a reason when a reasonable engineer could otherwise undo the rule ("Alpine's musl breaks native addons"). Drop one that only records who decided it and when.
- **The portable replacement method** in the script, and the exact placeholder wording.
- **The fifteen questions** for the zero-context check, written before the move, from the old records.
