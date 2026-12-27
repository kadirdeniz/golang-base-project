# Claude Code agents, skills and rules: research for the reference repo

Date: 2026-12-27. Docs read from `code.claude.com/docs/en/*.md` on this date. Agent files read from GitHub `HEAD`.
Notation: a bullet with a URL is a documented or observed fact. **(judgment)** marks my own recommendation or inference.

Doc shorthands used below:

- SA = https://code.claude.com/docs/en/sub-agents
- SK = https://code.claude.com/docs/en/skills
- MEM = https://code.claude.com/docs/en/memory
- FO = https://code.claude.com/docs/en/features-overview
- BP = https://code.claude.com/docs/en/best-practices
- WT = https://code.claude.com/docs/en/worktrees
- PC = https://code.claude.com/docs/en/plugins/components

---

## 0. Summary

- Put conventions in **CLAUDE.md + path-scoped `.claude/rules/`**, procedures in **skills**, and only the role, boundaries, gate and report format in **agent files**. Agent bodies should hold no coding conventions. (judgment)
- The reason: every non-Explore/Plan subagent loads CLAUDE.md and project rules (SA#what-loads-at-startup). That includes `general-purpose` subagents, which superpowers uses for its implementer and reviewer roles ([implementer-prompt.md](https://github.com/obra/superpowers/blob/HEAD/skills/subagent-driven-development/implementer-prompt.md)). Conventions written into the rules therefore reach whichever agent does the work, while conventions in an agent body reach only that one agent. (judgment)
- Enforce "done" with a hook (`Stop` in agent frontmatter becomes `SubagentStop`, and exit 2 keeps the agent working), not with prompt text alone ([hooks#subagentstop](https://code.claude.com/docs/en/hooks#subagentstop), BP#enforce-the-check-with-a-stop-hook).
- Public agent collections are mostly generic filler: personas, best-practice lists, fictional "context manager" protocols. The useful patterns come from Anthropic's own plugin agents: review against CLAUDE.md, confidence thresholds, `file:line` evidence, decisive output (§2).
- Keep everything in `.claude/` for v1. Plugins cannot ship CLAUDE.md or rules (PC#skills), and plugin agents ignore `hooks` and `permissionMode` (PC#agents). (judgment for the recommendation)

---

## 1. Official mechanics (verified in docs)

### 1.1 Subagent frontmatter fields

Only `name` and `description` are required. Unknown or misspelled fields are **silently ignored**. Field names are camelCase and must match exactly (SA#supported-frontmatter-fields).

| Field | What it does | Source |
|---|---|---|
| `name` | Unique id, ≤256 chars, no `:` (reserved for `plugin:agent`). The filename doesn't matter | SA#supported-frontmatter-fields |
| `description` | When Claude should delegate. Drives automatic delegation | SA#supported-frontmatter-fields |
| `tools` | Allowlist, as a comma string or YAML list. If omitted, the agent inherits all tools. If no entry resolves, the agent fails to launch. `Read, Grep, Glob, Bash` can still write files through Bash | SA#restrict-which-tools-a-subagent-can-use |
| `disallowedTools` | Denylist, applied before `tools`. `Bash(git push *)` removes **all** of Bash. Use `permissions.deny` to block specific commands | SA#restrict-which-tools-a-subagent-can-use |
| `model` | `sonnet`/`opus`/`haiku`/`fable`, a full ID, or `inherit`. Precedence: per-call param > frontmatter > `CLAUDE_CODE_SUBAGENT_MODEL` > parent | SA#choose-a-model |
| `permissionMode` | `default`/`acceptEdits`/`auto`/`dontAsk`/`bypassPermissions`/`plan`. **Ignored** when the parent runs in `bypassPermissions`, `acceptEdits` or `auto` (the parent's mode wins). Ignored for plugin agents | SA#permission-modes |
| `maxTurns` | Turn cap. Output is marked partial and the agent can be resumed | SA#supported-frontmatter-fields |
| `autoCompactWindow` | Compact earlier (≥100000 tokens) | SA#supported-frontmatter-fields |
| `skills` | **Preloads the full content** of the listed skills at startup (first 32 names). The agent can still invoke other skills through the Skill tool. Skills with `disable-model-invocation: true` can't be preloaded | SA#preload-skills-into-subagents |
| `mcpServers` | Adds MCP servers, by name or inline. Ignored for plugin agents | SA#scope-mcp-servers-to-a-subagent |
| `hooks` | Lifecycle hooks scoped to the agent. `Stop` becomes `SubagentStop`. Needs workspace trust. Ignored for plugin agents | SA#define-hooks-for-subagents |
| `memory` | `user`/`project`/`local` persistent dir. The first 200 lines or 25KB of `MEMORY.md` are injected. Read, Write and Edit are auto-added | SA#enable-persistent-memory |
| `background` | Always run in the background. Custom subagents already start in the background by default | SA#supported-frontmatter-fields |
| `omitClaudeMd` | Start without user/project/local CLAUDE.md | SA#supported-frontmatter-fields |
| `effort` | `low`…`max` for this agent | SA#choose-an-effort-level |
| `isolation` | `worktree` = temporary git worktree, branched from the **default branch, not the parent's HEAD** (unless `worktree.baseRef: "head"`) | SA#supported-frontmatter-fields, WT#choose-the-base-branch |
| `color` | Display color: red/blue/green/yellow/purple/orange/pink/cyan | SA#supported-frontmatter-fields |
| `initialPrompt` | First user turn, only when the agent is the main session (`--agent`) | SA#supported-frontmatter-fields |
| `experimental.cacheTtl` | `5m`/`1h` prompt-cache TTL | SA#supported-frontmatter-fields |

- The body becomes the agent's system prompt, plus environment details. It does **not** get the Claude Code system prompt (SA#write-subagent-files).
- Scope priority is managed > `--agents` > `.claude/agents/` > `~/.claude/agents/` > plugin. Directories are scanned recursively, and the name comes from frontmatter (SA#choose-the-subagent-scope).
- Edits to agent files are picked up without a restart (SA#write-subagent-files).

### 1.2 What a subagent loads

- **Loaded:** its own system prompt, Claude's delegation message, the **whole CLAUDE.md hierarchy the main session loads, including project rules**, a git status snapshot, preloaded `skills:`, and (with `SendMessage`) a sibling roster (SA#what-loads-at-startup).
- **Not loaded:** conversation history, skills already invoked in the parent, files already read, and the output style (SA#what-loads-at-startup).
- **Exceptions:** built-in Explore, Plan and web-fetch skip CLAUDE.md. `omitClaudeMd` agents skip it too, but subdirectory CLAUDE.md and matching path-scoped rules "still load when the subagent works with files there" (SA#what-loads-at-startup).
- **Path-scoped rules** load when Read/Write/Edit touches a matching file, or when `cat`/`head` reads a single file. They do **not** load when a file is changed with `sed -i` (MEM#path-specific-rules). Implication: a reviewer that only runs `git diff` never triggers them. It must `Read` the changed files. (judgment)
- **Skills:** the listing of descriptions is available, and unlisted skills can be invoked through the Skill tool. Omit `Skill` from `tools` to prevent invocation (SA#preload-skills-into-subagents).
- **Nesting:** subagents *can* spawn subagents, up to 3 layers by default (`CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH`). Omit `Agent` from `tools` to stop it. The `Agent(type)` allowlist only works for `--agent` main threads (SA#let-subagents-spawn-their-own-subagents, SA#restrict-which-subagents-can-be-spawned).
- **Agent-team teammates** reuse `tools`, `model` and the body of a definition, but **`skills:` is not applied** to teammates (https://code.claude.com/docs/en/agent-teams#use-subagent-definitions-for-teammates). So skills should also be invoked explicitly from the body, not only preloaded. (judgment)
- **Worktree gotchas:**
  - A subagent with `isolation: worktree` takes its instruction files from the main conversation, not from its worktree. It also doesn't load the worktree root's CLAUDE.md or `.claude/rules/` (WT#isolate-subagents-with-worktrees).
  - Path-scoped rules for a sibling worktree only load if you start Claude Code in that worktree (MEM#path-specific-rules).
  - Implication: run the whole feature session inside the worktree (`claude --worktree <name>` or `EnterWorktree`), and don't set `isolation: worktree` on agents. (judgment)

### 1.3 Delegation and `description`

- Claude delegates based on the request, the `description` field and the current context. "Use proactively" in a description encourages delegation (SA#understand-automatic-delegation).
- Combined custom-agent descriptions over 15,000 tokens trigger a warning, so keep detail in the body (SA, intro and #understand-automatic-delegation).
- Official guidance: "Write descriptions that single out one subagent", "Design focused subagents", "Limit tool access" (SA#example-subagents).
- Explicit invocation: name the agent in natural language, `@agent-<name>`, or `--agent <name>` / the `agent` setting for a whole session (SA#invoke-subagents-explicitly).
- How to write one **(judgment)**: lead with the trigger condition, then the scope (paths, layers), then the boundary ("does not design APIs", "does not edit"). Keep it to 1–3 sentences. Avoid overlapping phrasing between `backend-developer` and the reviewer.

### 1.4 How skills load

- Descriptions are in context every turn. The full `SKILL.md` loads when Claude or the user invokes it. `disable-model-invocation: true` removes the description from context entirely (SK#control-who-invokes-a-skill).
- `description` + `when_to_use` is truncated at **1,536 chars**. Put the key use case first. The whole listing is budgeted at ~1% of the context window, and the least-used skills lose their descriptions first (SK#skill-descriptions-are-cut-short).
- Keep `SKILL.md` **under 500 lines**. Move detail to sibling files (`reference.md`, `examples.md`, `scripts/`) that the skill links to and that load only when needed (progressive disclosure) (SK#add-supporting-files).
- Loaded content **stays in context** and isn't re-read. After compaction only the first 5,000 tokens per skill are kept (25,000 total), so put critical instructions at the top. Write them as standing rules ("run tests after every edit") (SK#skill-content-lifecycle, SK#claude-stops-following-a-skill).
- Other fields:
  - `paths:` globs "activate" the skill for matching files (SK#frontmatter-reference).
  - `context: fork` + `agent:` runs the skill as a task in a subagent. This is useless for pure reference content (SK#run-skills-in-a-subagent).
  - `user-invocable: false` keeps background knowledge out of the `/` menu (SK#control-who-invokes-a-skill).

### 1.5 Rule vs skill vs agent prompt vs hook

| Mechanism | Loads | Use for | Source |
|---|---|---|---|
| CLAUDE.md | Every session and every non-Explore/Plan subagent | Build/test/lint commands, misleading spots, decisions not visible in code. Under 200 lines | MEM#write-effective-instructions, BP#keep-claude-md-short |
| `.claude/rules/*.md` with `paths:` | When a matching file is read or edited | Language- or directory-specific conventions | FO#compare-similar-features, BP#scope-rules-to-one-part-of-the-codebase |
| Skill | On demand (or preloaded into an agent) | Procedures and reference material needed sometimes | FO#compare-similar-features, BP#put-team-procedures-in-skills |
| Agent body | Only when that agent runs | Role, tool limits, workflow, report format | SA#write-subagent-files |
| Hook | On event, deterministic | Anything that must hold every time | FO (Hook vs Skill), BP#deterministic-and-non-deterministic-instructions |

- "Only write down what Claude can't find on its own." "Describe your architecture and file layout in CLAUDE.md" is listed as obsolete advice (BP#put-team-procedures-in-skills, BP#what-you-can-stop-doing).
- Conflicting instructions across CLAUDE.md, rules and skills make Claude "pick one arbitrarily". `/doctor prompt-audit` finds contradictions and dead references (MEM#write-effective-instructions, MEM#audit-your-instruction-files).
- "If you keep adding emphasis… that's a sign the line belongs in a hook" (BP#deterministic-and-non-deterministic-instructions).

### 1.6 Plugin vs committing in `.claude/`

- A plugin bundles skills, agents, hooks, MCP/LSP servers and output styles. It **cannot ship CLAUDE.md or rules**: "To include instructions in a plugin, write them as a skill" (PC#skills, https://code.claude.com/docs/en/plugins-reference).
- Plugin agents ignore `permissionMode`, `hooks`, `mcpServers` and `initialPrompt`. Hooks must go in the plugin's `hooks/hooks.json` instead, where they apply session-wide (PC#agents, SA#choose-the-subagent-scope).
- Plugin components are namespaced (`plugin:agent`), and project agents outrank plugin agents (SA#choose-the-subagent-scope).
- Every enabled plugin's invocable descriptions are in context on every turn (https://code.claude.com/docs/en/plugins/overview).
- To share a plugin repo-wide, run `claude plugin marketplace add <org/repo> --scope project` and commit `.claude/settings.json` (https://code.claude.com/docs/en/plugins/host-marketplace#register-the-marketplace-for-everyone-in-a-repository).
- Updates reach users only when the plugin's version changes, or on every commit if you omit `version`. Auto-update is off by default (https://code.claude.com/docs/en/plugins/host-marketplace#keep-users-up-to-date).
- Fit to the two goals **(judgment)**:
  - *Copy the repo to start a project*: `.claude/` in the template wins. Rules, CLAUDE.md, agent hooks and settings all travel with the copy, and they can evolve with each project's code.
  - *Update shared knowledge once*: a plugin wins, but only for the stack-generic parts (agents, procedure skills, gate hooks). Path-scoped rules can't move into a plugin, so they stay per-repo. Revisit once there are 2+ live projects.

---

## 2. Survey of public agents

Stars and paths are from the GitHub API on 2026-12-27.

| Collection (stars) | Files read | Size | Tools | Points to project conventions? |
|---|---|---|---|---|
| [VoltAgent/awesome-claude-code-subagents](https://github.com/VoltAgent/awesome-claude-code-subagents) (27.5k, 171 agents) | [backend-developer](https://github.com/VoltAgent/awesome-claude-code-subagents/blob/HEAD/categories/01-core-development/backend-developer.md), [api-designer](https://github.com/VoltAgent/awesome-claude-code-subagents/blob/HEAD/categories/01-core-development/api-designer.md), [golang-pro](https://github.com/VoltAgent/awesome-claude-code-subagents/blob/HEAD/categories/02-language-specialists/golang-pro.md), [nextjs-developer](https://github.com/VoltAgent/awesome-claude-code-subagents/blob/HEAD/categories/02-language-specialists/nextjs-developer.md), [frontend-developer](https://github.com/VoltAgent/awesome-claude-code-subagents/blob/HEAD/categories/01-core-development/frontend-developer.md), [react-specialist](https://github.com/VoltAgent/awesome-claude-code-subagents/blob/HEAD/categories/02-language-specialists/react-specialist.md), [code-reviewer](https://github.com/VoltAgent/awesome-claude-code-subagents/blob/HEAD/categories/04-quality-security/code-reviewer.md), [seo-specialist](https://github.com/VoltAgent/awesome-claude-code-subagents/blob/HEAD/categories/07-specialized-domains/seo-specialist.md) | 133–286 lines, 4.5–7.9 KB | `Read, Write, Edit, Bash, Glob, Grep` on all of them, **including code-reviewer**. SEO is read-only | Only through "Query context manager" JSON messages aimed at a separate `context-manager` agent |
| [wshobson/agents](https://github.com/wshobson/agents) (44.2k, 199 agent files, 30 filenames duplicated across plugins) | [backend-architect](https://github.com/wshobson/agents/blob/HEAD/plugins/backend-development/agents/backend-architect.md), [golang-pro](https://github.com/wshobson/agents/blob/HEAD/plugins/systems-programming/agents/golang-pro.md), [frontend-developer](https://github.com/wshobson/agents/blob/HEAD/plugins/frontend-mobile-development/agents/frontend-developer.md), [code-reviewer](https://github.com/wshobson/agents/blob/HEAD/plugins/comprehensive-review/agents/code-reviewer.md), [seo-meta-optimizer](https://github.com/wshobson/agents/blob/HEAD/plugins/seo-technical-optimization/agents/seo-meta-optimizer.md), [seo-structure-architect](https://github.com/wshobson/agents/blob/HEAD/plugins/seo-technical-optimization/agents/seo-structure-architect.md), skill [api-design-principles](https://github.com/wshobson/agents/blob/HEAD/plugins/backend-development/skills/api-design-principles/SKILL.md) | 78–309 lines (backend-architect is 18 KB) | No `tools` field anywhere (all inherited, reviewer included). `model: opus/inherit/haiku` | No. "Capabilities" are catalogues of technologies |
| [anthropics/claude-plugins-official](https://github.com/anthropics/claude-plugins-official) (50.7k) | [feature-dev/code-reviewer](https://github.com/anthropics/claude-plugins-official/blob/HEAD/plugins/feature-dev/agents/code-reviewer.md), [feature-dev/code-architect](https://github.com/anthropics/claude-plugins-official/blob/HEAD/plugins/feature-dev/agents/code-architect.md), [pr-review-toolkit/code-reviewer](https://github.com/anthropics/claude-plugins-official/blob/HEAD/plugins/pr-review-toolkit/agents/code-reviewer.md), [silent-failure-hunter](https://github.com/anthropics/claude-plugins-official/blob/HEAD/plugins/pr-review-toolkit/agents/silent-failure-hunter.md) | 34–56 lines, 2–3.6 KB (silent-failure-hunter 130) | feature-dev: read-only list with no Edit/Write/Bash. pr-review-toolkit: no `tools` field | **Yes**: "review code against project guidelines in CLAUDE.md". The architect reports "Existing patterns with file:line references" |
| [obra/superpowers](https://github.com/obra/superpowers) (344k) | [implementer-prompt](https://github.com/obra/superpowers/blob/HEAD/skills/subagent-driven-development/implementer-prompt.md), [task-reviewer-prompt](https://github.com/obra/superpowers/blob/HEAD/skills/subagent-driven-development/task-reviewer-prompt.md), [code-reviewer](https://github.com/obra/superpowers/blob/HEAD/skills/requesting-code-review/code-reviewer.md) | 156–209 lines | These are prompt templates dispatched as **`Subagent (general-purpose)`**, not `.claude/agents` files | Self-review asks "Did I follow existing patterns in the codebase?" |
| [contains-studio/agents](https://github.com/contains-studio/agents) (12.4k) | [backend-architect](https://github.com/contains-studio/agents/blob/HEAD/engineering/backend-architect.md) | 90 lines | `Write, Read, MultiEdit, Bash, Grep` | No. The description embeds `<example>` dialogues |
| [0xfurai/claude-code-subagents](https://github.com/0xfurai/claude-code-subagents) (1.0k) | [go-expert](https://github.com/0xfurai/claude-code-subagents/blob/HEAD/agents/go-expert.md), [nextjs-expert](https://github.com/0xfurai/claude-code-subagents/blob/HEAD/agents/nextjs-expert.md) | 56–58 lines | None | No. Generic "Focus Areas / Quality Checklist" |

### What's useful (copy these)

- **Review against the project's written rules, with a confidence gate.** Both official reviewers score issues 0–100, "Only report issues with confidence ≥ 80", require "File path and line number" plus the "Specific CLAUDE.md rule", and allow "confirm the code meets standards" when nothing is found (feature-dev and pr-review-toolkit code-reviewer).
- **Decisive, evidence-cited design output.** code-architect: "Make decisive choices – pick one approach and commit", "Patterns & Conventions Found: Existing patterns with file:line references".
- **Status contract and evidence in reports.** Superpowers implementer: `Status: DONE | DONE_WITH_CONCERNS | BLOCKED | NEEDS_CONTEXT`, a summary under 15 lines, the full report in a file with "the command, and the output". Its reviewer uses Critical/Important/Minor severities and a spec-compliance verdict.
- **Explicit boundaries between agents.** wshobson backend-architect has "Key Distinctions" (e.g. "defers database schema design to database-architect"). This is a cheap way to keep routing unambiguous.
- **Progressive disclosure in skills.** wshobson `api-design-principles` keeps SKILL.md at 110 lines with `references/` and `assets/` beside it.
- **Read-only reviewer by tool list.** Matches the BP example `tools: Read, Grep, Glob` (BP#know-what-subagents-cost).

### Generic filler (avoid)

- **Persona lines.** "You are a senior backend developer… deep expertise in Node.js 18+, Python 3.11+, and Go 1.21+" (VoltAgent). "Elite code review expert… 2024/2025 best practices" (wshobson code-reviewer). These carry no project information. (judgment)
- **Generic checklists.** VoltAgent backend-developer has 10 bullet lists such as "Message queue integration" and "Docker configuration" that are unrelated to most tasks. Its "Test coverage exceeding 80%" and code-reviewer's "Cyclomatic complexity < 10" are arbitrary numbers that override repo norms. (judgment on effect)
- **Option catalogues instead of decisions.** VoltAgent api-designer "Pagination patterns: Cursor-based / Page-based / Limit/offset…" and wshobson "Pagination strategies: Offset, cursor-based, keyset…". Neither picks one, which is exactly what our repo must pin down. (judgment)
- **Fictional protocols.** VoltAgent agents begin with "Query context manager…" JSON and end with an "Integration with other agents" list. A subagent's context is only its prompt, CLAUDE.md, skills and the delegation message (SA#what-loads-at-startup), so these do nothing unless that agent exists and is orchestrated. VoltAgent ships a [context-manager](https://github.com/VoltAgent/awesome-claude-code-subagents/blob/HEAD/categories/09-meta-orchestration/context-manager.md).
- **Fabricated "delivery notification" examples** with invented metrics ("Achieved 88% test coverage with sub-100ms p95 latency"). These model the agent into claiming results instead of showing evidence. (judgment)
- **Tool/role mismatches.**
  - VoltAgent code-reviewer has Write/Edit.
  - VoltAgent seo-specialist is read-only but its workflow says "Implementing on-page optimizations" and "Building quality backlinks".
  - feature-dev code-reviewer says "review unstaged changes from `git diff`", but its tool list has no `Bash`.
- **SEO agents are content-marketing oriented.** wshobson seo-meta-optimizer: "Include emotional triggers/power words", "special characters for visibility (✓ → ★)". None covers technical Next.js SEO (Metadata API, sitemap/robots, canonical, JSON-LD, rendering mode). (judgment on coverage)

---

## 3. Recommendation for our agents

### 3.1 Knowledge split (one home per fact)

| Knowledge | Home | Notes |
|---|---|---|
| Exact commands (`make check-api`, `pnpm -C web check`), repo map pointers, "never copy `legacy/`", agent-dispatch rule | `CLAUDE.md` (<200 lines) | Reaches every agent, superpowers' general-purpose subagents included |
| Per-layer file shape: handler/service/repo/DTO/test, each **naming one canonical example file** | `.claude/rules/backend/*.md`, `.claude/rules/web/*.md` with `paths:` | Keep the owner's existing scheme. Only state what differs from the example or isn't visible in it |
| Cross-layer API contract: URL naming, pagination format (pick **one**), filtering/sorting params, error envelope, status codes, versioning | Reference skill `api-conventions` (`user-invocable: false`) plus `references/*.md` | Needed at *planning* time, before any file is opened, so a path rule alone is too late. Rules link to it and don't restate it (judgment) |
| Procedures: add an API feature layer by layer, add a migration, add a page, run the env | Skills (`adding-api-features`, `adding-web-page`, `running-the-environment`) | Steps reference rules and example files. They don't restate conventions |
| Role, precedence, boundaries, gate, report contract, tool limits | Agent file | No conventions here |
| Must-hold checks (fmt, lint, tests, typecheck, layer imports) | Hooks + linters (`golangci-lint` depguard for layer imports, ESLint import boundaries) | Deterministic. Prompts only explain how to fix failures (judgment) |

### 3.2 Making agents prefer repo patterns over training defaults (judgment unless cited)

- **State the precedence once, in the agent body:** approved plan > `.claude/rules` + the example files they name > nearest existing sibling code > your defaults. If a repo pattern looks wrong, follow it anyway and flag it in the report.
- **Example-first workflow:** before writing a layer, open the rule's named example file and mirror its structure. If no rule covers the case, grep for the closest existing feature and mirror that. If nothing exists, return `NEEDS_CONTEXT` instead of inventing a new pattern.
- **Decisions, not options:** rules and `api-conventions` say "cursor pagination: `?cursor=&limit=` (default 20, max 100), response `{data, next_cursor}`". They never list alternatives (contrast §2).
- **Make the rules actually load:**
  - Edit with Edit/Write, not `sed -i` (MEM#path-specific-rules).
  - Run the session in the feature worktree, with no agent `isolation` (WT#isolate-subagents-with-worktrees).
  - Have the reviewer `Read` each changed file.
- **Keep the canonical examples real:** examples must compile and be covered by tests. A failing example teaches wrong code.
- **Close the loop:** the reviewer reports conventions it had to infer that no rule states ("rule gaps"). The owner promotes them into rules. The agents never edit rules themselves.

### 3.3 Verification and reporting

- CLAUDE.md lists one command per stack that exits non-zero on any failure (BP#give-claude-a-check-to-run).
- The agent `Stop` hook runs that command and exits 2 on failure, which keeps the subagent working (hooks#subagentstop, BP#enforce-the-check-with-a-stop-hook).
  - After 8 consecutive blocked stops, Claude Code lets the stop through (BP#enforce-the-check-with-a-stop-hook).
  - Frontmatter hooks need workspace trust (SA#define-hooks-for-subagents).
- Ask for **evidence, not claims**: the command run plus the tail of its output (BP#give-claude-a-check-to-run).
- Report contract **(judgment)**: reuse the superpowers statuses, so the superpowers controller and our agents speak the same format.
  - `Status`, files changed, commands and results, deviations from the examples (with reason), open questions.
  - Keep it ≤15 lines and write long detail to a file.

### 3.4 Reviewer scoping

- **Tools:** `Read, Grep, Glob, Bash`, with no Edit/Write/Agent. The tool list enforces this, not the prompt (BP#know-what-subagents-cost). Bash can still write (SA#restrict-which-tools-a-subagent-can-use), so add a `PreToolUse` hook that allowlists `git diff/log/show`, `rg` and the check commands (SA#conditional-rules-with-hooks). (judgment on the allowlist)
- **Fresh eyes:** it receives only base ref, plan path and scope, never the implementer's reasoning ("A fresh reviewer does help, because it hasn't seen your reasoning", BP#what-you-can-stop-doing).
- **Rubric, in order:**
  1. Rule violations.
  2. Divergence from the named example's structure.
  3. Plan compliance (missing or extra scope).
  4. Tests for new behavior.
  5. Correctness bugs.
  - Skip style, which linters own, and pre-existing issues ("A reviewer that's asked to find problems will always find *something*", BP#review-against-your-spec).
- **Evidence:** each finding gives `file:line`, the rule file with the quoted line (or example `file:line`), the impact and a minimal fix. Confidence ≥80, otherwise drop it (official reviewers, §2).
- **Output:** `APPROVE | CHANGES_REQUIRED`, findings grouped Blocking / Should-fix, a "rules checked" list and a "rule gaps" list.

### 3.5 Skeleton: `.claude/agents/backend-developer.md`

```markdown
---
name: backend-developer
description: Implements Go API tasks under api/ (handlers, services, repositories, migrations, tests) from an approved plan, following .claude/rules and their example files. Does not design new API contracts or edit web/.
tools: Read, Edit, Write, Grep, Glob, Bash, Skill, TodoWrite
skills:
  - api-conventions
  - adding-api-features
model: inherit
effort: high
color: blue
hooks:
  Stop:
    - hooks:
        - type: command
          command: "./.claude/hooks/gate.sh api"   # runs make check-api; exit 2 on failure
---

## Role
One sentence: implement the given plan task in this repo's structure; you are not the API designer.

## Precedence
Plan > .claude/rules + named example files > nearest sibling code > your defaults; flag, don't fix, patterns you disagree with.

## Before writing
Read the task, the matching rule for each layer you touch, and its example file; grep for the closest existing feature.

## Workflow
Follow the preloaded adding-api-features steps layer by layer; use Edit/Write (not sed) so path rules load; TDD when the plan says so.

## Boundaries
Only files the task names or the checklist requires; no new dependencies, directories or patterns; never edit .claude/ or CLAUDE.md; no push.

## Verification
`make check-api` must exit 0 (the Stop hook enforces it); also run the task's targeted tests; keep the command and output tail.

## When stuck
Return BLOCKED or NEEDS_CONTEXT with the exact question; never guess a convention.

## Report
≤15 lines: Status (DONE|DONE_WITH_CONCERNS|BLOCKED|NEEDS_CONTEXT), files changed, commands + result, deviations from examples, open questions.
```

### 3.6 Skeleton: `.claude/agents/convention-reviewer.md`

```markdown
---
name: convention-reviewer
description: Read-only review of a branch diff against .claude/rules, their example files, api-conventions and the approved plan. Use after each implementation task and before opening the PR. Reports findings; never edits.
tools: Read, Grep, Glob, Bash
skills:
  - api-conventions
model: opus
effort: high
color: red
hooks:
  PreToolUse:
    - matcher: "Bash"
      hooks:
        - type: command
          command: "./.claude/hooks/readonly-bash.sh"   # allow git diff/log/show, rg, check commands
---

## Role
Independent reviewer of code you did not write; report only, never fix.

## Inputs
Base ref, plan path, scope (api|web|both); default base = merge-base with main.

## Procedure
`git diff --name-only <base>...HEAD`; Read every changed file in full (this loads the path rules); open each rule's example file; compare.

## Rubric
1 rule violations, 2 divergence from example, 3 plan compliance, 4 tests for new behavior, 5 correctness; skip style and pre-existing issues.

## Evidence standard
file:line + rule file and quoted line (or example file:line) + impact + minimal fix; drop anything below confidence 80.

## Output
Verdict APPROVE|CHANGES_REQUIRED; findings grouped Blocking / Should-fix; list of rules checked; "no findings" is a valid result.

## Rule gaps
Conventions you had to infer that no rule states — listed separately as candidates for new rules, not as findings.
```

### 3.7 Other planned agents (brief, judgment)

- **frontend-developer:** same skeleton as backend-developer, scoped to `web/`, with gate `pnpm -C web check` (lint, typecheck, test, build). It preloads `adding-web-page`. Visual and design decisions are delegated to the impeccable skill, so the agent body holds no design rules.
- **seo-reviewer:** read-only, like the convention-reviewer. Its rubric covers technical Next.js SEO only:
  - per-route `metadata`/`generateMetadata`, canonical, `sitemap.ts`/`robots.ts`, JSON-LD;
  - one `h1` and the heading order, `alt` text, hreflang if i18n;
  - static vs dynamic rendering of indexable routes.
  - Bash is allowed for `next build` output and Lighthouse. No content/keyword copywriting (contrast §2).
- **No architect agent by default:** the owner approves the plan, and superpowers already covers brainstorm → spec → plan.

---

## Decisions to confirm

| # | Decision | Recommended default |
|---|---|---|
| 1 | Where the setup lives | Commit everything in the template's `.claude/` for v1. Revisit a private plugin for the generic agents, skills and hooks once 2+ projects exist. Rules and CLAUDE.md stay per-repo either way |
| 2 | How superpowers uses our agents (its SDD dispatches `general-purpose`) | Add a CLAUDE.md line: "for implementer/reviewer subagents use `backend-developer` / `frontend-developer` / `convention-reviewer` as subagent_type". All conventions stay in rules and skills, so a `general-purpose` fallback is still compliant |
| 3 | Worktree model | One session per feature started inside the worktree (`claude --worktree <name>`). No `isolation: worktree` on agents, because it branches from main and skips the worktree's rules |
| 4 | Where API design conventions live (pagination etc.) | `api-conventions` reference skill, preloaded into dev and reviewer agents. Per-layer rules link to it and don't restate it |
| 5 | Gate enforcement | `Stop` hook in each dev agent's frontmatter calling `make check-api` / `pnpm -C web check`, plus the same commands in CLAUDE.md |
| 6 | Reviewer shell access | Allow Bash behind a read-only `PreToolUse` allowlist hook. No Edit/Write/Agent |
| 7 | Number of reviewers | One `convention-reviewer` for both stacks (path rules load per file) plus a separate `seo-reviewer`. Split only if reviews get noisy |
| 8 | Models and effort | Dev agents `model: inherit` (orchestrator may pass a cheaper alias per task), `effort: high`. Reviewers `opus`, `effort: high` |
| 9 | Agent persistent `memory` | Off. Learnings become rule or skill edits the owner approves, so the template doesn't accumulate unreviewed memory |
| 10 | Who may edit `.claude/` knowledge | Only the owner (or the main session on request). Agents report "rule gaps" instead; optionally block with a `PreToolUse` deny on `.claude/**` edits |
| 11 | Report format | Superpowers status contract (DONE / DONE_WITH_CONCERNS / BLOCKED / NEEDS_CONTEXT), ≤15 lines, with evidence |
