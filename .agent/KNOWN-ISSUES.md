# Known issues

- Herdr/Pi live behavior unverified (not installed in build VM). RPC event
  shapes and extension API are contract-based assumptions, parsed
  defensively; expect small fixes on first real run.
- Store is whole-file JSON: fine for personal scale, not for large task
  histories or heavy concurrency. Lock is best-effort (proceeds after 5s).
- YAML subset rejects flow maps/anchors/tabs — by design, with errors.
- `bot create --from-description` slug can be clunky; rename via clone.
- Schedule missed-run policy: fires once on next daemon tick, no catch-up.
- Daemon is foreground only; use cron/systemd/Task Scheduler with
  `herdingcats daemon --once` for unattended operation.
- Binaries ~8 MB (embedded templates + tzdata).
