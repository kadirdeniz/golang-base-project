# 0005. Execution and review

Status: accepted, 2026-12-27; execution method changed 2026-12-30; workspace deletion made explicit 2026-12-30.

## Decision

- The execution method is the one writing-plans recommends for the plan; do not ask the owner. It recommends inline ("native") execution when the tasks are tightly coupled, and subagent-driven development otherwise (owner, 2026-12-30).
- Subagent-driven development runs as:
  - a fresh implementer subagent per task, working test-first;
  - a review after **every** task (spec compliance and quality), with fix rounds that resume the implementer and end in a scoped re-review;
  - a final whole-branch review on the most capable model, then one fix wave and one scoped re-review.
- The owner keeps every per-task review, even for small tasks; do not propose trimming them.
- Implementers never spawn subagents or reviewers. They commit on the feature branch in the worktree and never push; the controller pushes and opens the pull request after the final review (0003).
- The controller records every ruling and deferred finding in a ledger under `.superpowers/sdd/` while the plan runs (the skill's script writes a `.gitignore` inside that directory, so it is never committed), copies them into the pull request description, and deletes the plan's workspace (`.superpowers/sdd/<plan>/`: ledger, briefs, reports, review packages) once the pull request is open. The workspace is scratch: its rulings and deferred items live in the pull request description, the work in git. The owner's rule against deleting files that were never committed does not cover it (owner, 2026-12-30).
- Model choice: mid-tier for mechanical tasks and most reviews, the most capable model for judgment-heavy tasks and the final review.

## Why

In the first two slices the final reviews found most of the critical and important defects; the per-task reviews keep each step small and checked. The owner prefers the extra small reviews to fewer, larger ones.

## Where it lives

- superpowers' `subagent-driven-development` skill.
- Pull request descriptions ("Decisions taken during implementation", "Deferred items").
