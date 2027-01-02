# 0001. Purpose and yardstick

Status: accepted, 2026-12-27; reduced to this repository's own purpose, 2027-01-02.

## Decision

- This repository is a reference project, not a product. Its deliverable is the structure, the tools and the Claude Code setup that new projects copy, so that Claude Code writes code in the owner's shape without the owner explaining it again. The application is a deliberately small todo app.
- The yardstick for every change: a Claude Code session that starts with no context must reproduce the same result.
- The conventions live in `.claude/rules/`, the decisions about this project in `docs/decisions/`, and a new project starts from this repository with `scripts/new-project.sh`.

## Why

Two earlier attempts at this idea stalled half-way. Claude's memory is local to one machine and one directory, so it never reaches a copied project; only files in the repository do.

## Where it lives

- `CLAUDE.md` and `README.md` (the project paragraph).
- `.claude/rules/workflow.md` (the rules that make the yardstick work).
