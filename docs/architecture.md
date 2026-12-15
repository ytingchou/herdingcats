# Architecture

Modular monolith, one Go executable, stdlib only (see `.agent/DECISIONS.md`
for why Cobra/Bubble Tea/SQLite-driver are deferred and the migration path).

```
CLI / TUI (line dashboard)          Pi extension (TypeScript)
        |                                   | shells to CLI --json
        v                                   v
  Application core (internal/core)
  ├─ Bot/Group registry (files: bot.yaml+SOUL.md+AGENTS.md)
  ├─ Task manager (state machine, delegation limits)
  ├─ Message bus (durable, dedup keys)
  ├─ Scheduler (cron + timezone, duplicate-proof executions)
  ├─ Memory (Markdown + structured records, token search)
  ├─ Host manager / SSH transport (existing ssh config)
  ├─ Git registry (local folder or git clone/pull)
  ├─ Usage tracker (Pi-reported only; unavailable stays unavailable)
  └─ Audit log (JSONL, secret-redacted)
        |
  Runtime adapters
  ├─ Pi RPC (headless JSONL)      ├─ Herdr (interactive, HERDR_ENV guard)
  ├─ Demo runtime (labeled)       └─ SSH probe/transport
        |
  Durable store: HERDINGCATS_HOME/state.json (atomic + .bak) + audit.jsonl
```

Concepts stay separate: **Bot** = persistent identity (files), **Task** =
durable unit of work, **Worker** = execution instance, **Session** = bounded
model conversation (owned by Pi), **Workspace** = isolated execution
environment (Git worktree / Herdr workspace), **Bot Group** = collaborating
Bots. A persistent Bot needs no permanently running LLM process; workers
start on demand.

The backend is independent of the TUI so a future web dashboard can reuse
the same services.
