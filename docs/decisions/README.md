# Decisions

This folder holds the settled decisions about this project: its scope, its product choices and its exceptions to a rule. Each has one record here: what was decided, why, and where it lives. CLAUDE.md lists each record in one line.

Conventions are not recorded here. They live in `.claude/rules/`, and a change to a convention is made in its rule file, in the same branch as the work. Open topics stay in CLAUDE.md until they are decided.

## Adding or changing a decision

- Write the record in the same branch as the work that applies it, or in a small docs pull request when there is no work yet.
- Name it `NNNN-<topic>.md` with the next free number, and add its line to CLAUDE.md's project decisions list, between `<!-- decisions:start -->` and `<!-- decisions:end -->`: `scripts/new-project.sh` empties that block, so a line outside it survives as a broken link.
- A changed decision is edited in place, with the date of the change in its status line. A reversed one becomes `Status: superseded by NNNN`.
- Only settled decisions get a record.

## Template

```markdown
# NNNN. Title

Status: accepted, YYYY-MM-DD.

## Decision

## Why

## Where it lives
```
