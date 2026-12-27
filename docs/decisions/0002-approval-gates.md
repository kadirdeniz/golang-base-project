# 0002. Approval gates

Status: accepted, 2026-12-27.

## Decision

- The owner approves three times:
  1. **Requirements.** Claude restates the request in its own words, with scope and assumptions, and asks only what would change the result. Planning starts after the owner confirms.
  2. **Design and plan.** The design is written to `docs/superpowers/specs/YYYY-MM-DD-<topic>-design.md` and approved, then the implementation plan to `docs/superpowers/plans/YYYY-MM-DD-<topic>.md` and approved.
  3. **Pull request.** The owner reviews and merges.
- Between the second and the third approval, agents work autonomously: implementation, reviews, design choices and small calls. They stop and ask only when something would change the requirements or the architecture.
- Every call made autonomously is listed in the pull request description under "Decisions taken during implementation", and every postponed finding under "Deferred items". A call that is a lasting convention also gets a record here (0001).
- The flow uses the superpowers skills: brainstorming, writing-plans, subagent-driven-development (0005), finishing-a-development-branch.
- The owner converses in Turkish. Everything written into the repository (code, docs, rules, commits, pull requests) is English.

## Why

The owner wants to be sure the request is understood and the architecture is right before anything is built, and then to let the agents finish without interruptions.

## Where it lives

- `CLAUDE.md` (Workflow).
- `docs/superpowers/specs/`, `docs/superpowers/plans/`.
