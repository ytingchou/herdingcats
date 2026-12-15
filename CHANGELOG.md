# Changelog

## v0.2.0 — Orca top-5: worktrees, review, @mentions, inbox, race

- Parallel worktree lifecycle: `run --worktree --repo <path>` (branch
  `herdingcats/<task-id>`, worktree under HERDINGCATS_HOME, worker cwd =
  worktree), `worktree list|show|cleanup --yes [--force]`; invalid repo
  fails before task creation; cleanup refuses dirty/unmerged work.
- Review loop: `review <task>` diff/result, repeatable `--note` creates a
  same-Bot follow-up child task in the same worktree, `--commit-message`
  prints a labeled draft (never auto-commits/pushes).
- @mention handoff in group chat, `message send`, and Bot replies, under
  existing depth/cycle/fan-out/dedup limits; self/unknown mentions
  reported; tasks/messages carry `source=mention`.
- Needs-you inbox: durable items from WaitingForHuman tasks, approval
  messages (`message send --type approval`, Pi `request_human`), and
  failed tasks; `inbox list|show|approve|reject|answer`, optional
  terminal bell via HERDINGCATS_BELL=1.
- Agent race: `race --bots a,b[,c] [--worktree --repo <path>]` runs Bots
  in parallel goroutines, `race show` comparison table, `race pick`
  winner/losers with opt-in loser worktree cleanup.
- Docs: docs/v0.2-features.md; README EN + zh-TW feature lists updated.
  Live Pi/Herdr integration still unverified (not installed in dev VM).

## v0.1.0 — first vertical slice

- CLI: init/doctor/version/status/tui, bot CRUD+clone+validate+export/
  import/install, group list/show/create/chat, chat/run, delegate,
  message list/send, task list/show/cancel/retry/fork/logs, worker list,
  host add/list/doctor/remove (SSH), registry add/list/search/sync (Git),
  schedule create/list/pause/resume/run/history + daemon, memory
  add/search/list/export, usage, config, report weekly, jira doctor/search
  (Data Center, read-only), herdr/pi doctor. `--json` where sensible.
- Exactly 12 built-in Bot templates and 6 Bot Groups, embedded and
  installed by `herdingcats init`.
- Durable store (atomic JSON + JSONL audit) under `HERDINGCATS_HOME`/`~/.herdingcats`;
  task state machine with enforced transitions; delegation depth/cycle/
  fan-out/duplicate limits; secret redaction; credential-literal rejection.
- Runtimes: Pi RPC client (JSONL, fake-Pi tested), labeled demo runtime,
  Herdr adapter (capability probe, HERDR_ENV guard, fake-Herdr tested),
  SSH transport (ssh -G parsing, BatchMode probe).
- Pi extension bridge (`extensions/pi-herdingcats`) shelling to CLI `--json`;
  fails loudly if the Pi extension API is unrecognized.
- Docs (EN + zh-TW quick starts), install scripts, GitHub Actions
  build/release workflow prepared locally (orphan dist tag).
