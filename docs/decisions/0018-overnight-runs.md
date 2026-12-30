# 0018. Overnight runs

Status: accepted, 2026-12-30. The handling of permission requests during a run is still open.

## Decision

- The owner settles the requirements and approves the design and the plan in the evening (0002). The approved plan then runs unattended overnight, and a pull request into `dev` is waiting in the morning.
- Nothing in the run waits for the owner:
  - when a plan is finished, superpowers' finishing-a-development-branch always takes "Push and create a Pull Request", into `dev`, without showing its menu (0003);
  - the execution method is the one writing-plans recommends, without asking (0005);
  - Claude Code continues by itself when a usage limit resets (`autoContinueAtUsageLimit: true` in the owner's user settings);
  - the run is started in a tmux session under `caffeinate -i`, so a closed terminal or a sleeping Mac does not stop it.
- When the run meets a problem it cannot solve, it finishes everything it can and opens a **draft** pull request whose description says where it stopped, what was tried and what the owner has to decide.
- The pull request triggers a push notification, so the owner sees it in the morning.

## Why

The owner wants to decide in the evening and review in the morning; every stop in the night costs a whole day.

## Where it lives

- `CLAUDE.md` (Workflow).
- The owner's `~/.claude/settings.json` (`autoContinueAtUsageLimit`).
- To come: a start script under `scripts/` (tmux, `caffeinate`, the run's settings) and the handling of permission requests during a run (open topic).
