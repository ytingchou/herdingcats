# Automation and scheduling

Deterministic scheduler — no LLM stays running to watch the clock.

```sh
herdingcats schedule create --cron "0 9 * * 5" --bot weekly-reporter \
  --prompt "Summarize my engineering work" --tz Asia/Taipei
herdingcats schedule list          # shows next run
herdingcats schedule pause <id>    # / resume / run / history
herdingcats watch                  # foreground automation loop (Ctrl+C to stop)
herdingcats watch --once           # poll once (cron/systemd friendly)
herdingcats automation list        # unified triggers/schedules/patrol/suggestions
```

- 5-field cron (`*`, `*/n`, ranges, lists), timezone-aware
  (default `Asia/Taipei`, embedded tz database for Windows).
- Next 3 runs are previewed at creation.
- Duplicate execution is prevented by durable execution records keyed on
  (schedule, scheduled slot); the next run advances before execution so a
  crash cannot re-fire the same slot.
- Missed runs while watch/web is down: the slot fires once on next tick
  (no catch-up storm), then the schedule advances from now.
- Scheduled actions respect the same permission/approval policies as
  interactive ones.

Legacy schedules/patrols auto-migrate to automation triggers on load
(originals disabled, never double-run). There is no OS daemon service:
automation runs while the web UI or `watch` is open — the removed
`daemon/start/stop` commands now refuse with that migration hint.

The `automation` Bot turns natural language ("every Friday 9am…") into a
structured proposal you confirm before enabling.
