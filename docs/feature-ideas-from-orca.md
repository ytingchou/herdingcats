# Feature ideas from Orca — gap analysis (2026-12-15)

Reference: stablyai/orca README (Orca Bots, Chat or Terminal, Orchestrate
Agents, Run Anywhere, Mobile App, Review AI Output, Git Integration,
Parallel Worktrees, Design Mode, GitHub & Linear, Orca CLI, Plugins,
Split Anything, Bot Schedules & Triggers, Bot Memory in Markdown,
Jump Anywhere, Usage & Accounts, Automations).

HerdingCats is not an Electron IDE: no desktop/mobile app, no embedded
browser, no computer-use. The goal is to take Orca's *orchestration*
ideas that fit a Go stdlib CLI + Herdr + Pi, local-first and
corporate-network friendly.

## Already have (v0.1)

- Persistent Bots with soul/memory/skills, Bot Groups, delegation with
  code-enforced limits, durable tasks/messages, cron schedules,
  Git-native registry, SSH host management, usage reporting,
  Jira Data Center read-only, Pi extension tools, DEMO runtime.

## High value, feasible next (v0.2 candidates)

> Items 1–5 implemented in v0.2.0 — see [v0.2-features.md](v0.2-features.md).

1. **Parallel worktree lifecycle** (Orca: Parallel Worktrees)
   Wire the existing helper into tasks: each code-changing task gets a
   branch + worktree, base commit tracked, diff summary on completion,
   cleanup only after approval. Never touch uncommitted user changes.
2. **Review loop** (Orca: Review AI Output + Git Integration)
   `herdingcats review <task>` shows the diff; line notes become a
   follow-up task back to the same Bot. Draft commit message / PR
   description from the diff; failing test output can be sent back.
3. **@mention handoff in groups** (Orca: group hand-offs)
   When a Bot reply mentions `@code-reviewer`, that Bot automatically
   picks up the turn (still under delegation depth/cycle limits).
4. **Needs-you inbox** (Orca: mobile ping / Needs you)
   One queue for approvals, questions, and blocked tasks, with terminal
   bell / Windows toast notification. No mobile app needed.
5. **Agent race** (Orca: three-agent race)
   Same task to 2-3 Bots/models in separate worktrees; compare diffs
   and test results side by side; pick a winner, discard the rest.
6. **Triggers beyond cron** (Orca: Bot Schedules & Triggers)
   Local webhook listener (loopback only), file-watch trigger,
   git-commit trigger, Jira polling trigger (new issue with a label
   starts a Bot). All opt-in, all recorded as durable tasks.
7. **Project binding + multi-repo tasks** (Orca: project binding,
   Multi-Repo task folders)
   Bind a Bot to project(s) with default workspace/tools; one task can
   create synchronized worktrees across repos with a unified status.
8. **Stuck detection + assignee handoff** (Orca: change Assignee)
   Worker heartbeat; no progress past a threshold marks the task stuck
   and offers reassigning to another Bot with a checkpoint handoff.
9. **Rate-limit / crash recovery** (Orca: recover from rate limits)
   Backoff + retry, optional model fallback (only user-configured,
   never silent provider switch), resume from checkpoint.
10. **Jump anywhere** (Orca: Jump Anywhere)
    Fuzzy finder across Bots, groups, tasks, workspaces, hosts
    (`herdingcats jump`, Ctrl+P in TUI).

## Medium value, feasible later

- Chat <-> terminal continuity: resume a headless task interactively in
  a Herdr pane (needs Pi session-id plumbing), and vice versa.
- Per-Bot `MEMORY.md` file synced with the memory store (Orca-style
  editable Markdown memory).
- Attach files/images to a task as a context pack (Orca: drag files).
- Automation templates: nightly dependency bump, flaky-test sweep,
  weekly triage presets.
- Approval modes per Bot/task (ask vs. full access) wired into the
  needs-you inbox; per-Bot token budgets and quota warnings.
- More Bot templates as registry examples (security reviewer, DBA,
  DevOps, tech writer) without changing the 17 built-ins.
- TUI themes and custom commands from the registry (Orca: Plugins,
  terminal-sized).
- Cross-machine group rooms over SSH (Orca: Run Anywhere) — remote
  worker lifecycle + reconnect reconciliation first.
- GitHub/GitLab/Linear issue -> task, where the corporate network
  allows; Jira Data Center remains the primary integration.

## Explicitly out of scope

- Electron/desktop IDE, embedded browser, Design Mode element picker,
  mobile app/emulator, dictation, computer-use desktop driving,
  cloud VMs. HerdingCats stays a lightweight terminal tool; Herdr
  provides panes, Pi provides the agent.

## Round 2 (2026-12-15): more Orca ideas + original suggestions

### Still worth taking from Orca
- **Any-CLI-agent runtime (BYOA)**: generic command-template runtime so a
  Bot can run on Pi today and another CLI agent tomorrow, capability-checked.
- **Per-Bot MCP/tool config + access requests**: each Bot declares its
  tools; new tool access goes through the needs-you inbox for approval.
- **Publishable results**: task results as a self-contained HTML/Markdown
  bundle you can open/share, not a path on the Bot's machine.
- **Upcoming runs + attention state in status/TUI**: next schedule per
  Bot, quiet Bots folded, blocked Bots highlighted (terminal attention ring).
- **PR/check feedback loop**: failing CI checks or review comments become
  follow-up tasks automatically (where network policy allows).
- **Bot avatar/persona cards in the registry**: shareable identity cards
  (name, mascot, soul summary, skills, permissions) for team registries.

### Original suggestions (tailored to interrupt-driven, multi-project work)
1. **Interrupt stack for Bots (ReturnStack bridge)**: urgent task preempts
   a running Bot with a checkpoint; when done, the Bot resumes exactly
   where it left off. Bots get the same anti-interruption protection as you.
2. **Trust ladder / shadow mode**: a Bot starts propose-only; after N
   human-approved successes it earns write access per project. Autonomy
   is earned with evidence, revocable in one command.
3. **Evidence gate**: no task completes without attached evidence (diff,
   test output, or explicit "not tested"); verification Bot auto-reviews
   before anything is mergeable.
4. **Cost guardrail + model routing**: per-task/group/day token budgets,
   cheap model first, escalate only on failure; stop before burning quota.
5. **Patrol Bots (silent unless anomaly)**: scheduled checks for failed
   Airflow DAGs, overdue Jira, stale branches — no news means no message.
6. **Meeting-notes -> tasks**: paste notes, extract action items, draft
   Jira issues and Bot assignments for approval.
7. **Bot scorecard**: success rate, review-rejection rate, cost per
   completed task per Bot; routing picks the Bot that actually delivers.
8. **Focus mode / notification batching**: Bots batch non-urgent updates
   into the inbox; only true blockers interrupt you.
9. **Offline queue with ACK (FerryStack lesson)**: SSH disconnect queues
   work; reconnect reconciles with acknowledgements, never duplicates.
10. **Failure postmortem memory**: when a task fails review, draft a
    lesson into Bot memory/AGENTS.md for human approval, so the same
    mistake is not repeated.
11. **Team standup**: morning briefing from the Bot team — overnight
    results, blocked items, today's schedules, Jira highlights.
12. **Dry-run plan mode**: Bot shows its plan + predicted diff scope
    before writing; approve, edit, or reject from the inbox.
