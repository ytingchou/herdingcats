# Changelog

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
