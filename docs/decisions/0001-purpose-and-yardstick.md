# 0001. Purpose and yardstick

Status: accepted, 2026-12-27.

## Decision

- This repository is a reference project, not a product. Its deliverable is the structure, the tools and the Claude Code setup that new projects copy, so that Claude Code writes code in the owner's shape without the owner explaining it again. The application is a deliberately small todo app.
- The yardstick for every change: a Claude Code session that starts with no context must reproduce the same result.
- Therefore every settled decision is written into the repository when it is settled: a record in `docs/decisions/` and its line in CLAUDE.md, in the same branch as the work, or in a small docs pull request when there is no work yet. A decision that lives only in a conversation or in Claude's memory is not recorded.
- A decision taken while designing a slice gets its record in that slice's branch, written together with the design and before the plan, so the plan can cite it. Its number is the next free one.
- A question the records leave open is asked, not guessed: undecided topics are listed in CLAUDE.md's Open topics.
- Detailed per-layer coding rules (`.claude/rules/`) and skills can come later. The decision records cannot wait.
- Done includes "every new decision is recorded", and the final review of a branch checks it.

## Why

Two earlier attempts at this idea stalled half-way. Claude's memory is local to one machine and one directory, so it never reaches a copied project; only files in the repository do.

## Where it lives

- `CLAUDE.md` (Decisions list and Workflow).
- `docs/decisions/`.
