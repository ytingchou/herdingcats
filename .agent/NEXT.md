# Next actions (priority order)

1. Owner: repo ytingchou/herdingcats exists, source pushed. Release
   intentionally NOT created yet (owner decision 2026-12-15): do not push
   workflow/release-version until owner says so. v0.3.0 changes are local until parent pushes; live validation checklist: docs/live-validation.zh-TW.md.
2. On a machine with Pi installed: `herdingcats pi doctor`, run a real task,
   confirm RPC prompt/event/usage shapes; fix collectText/collectUsage if
   needed; record verified Pi version in docs/integration-contracts.md.
3. Inside a real Herdr pane: `herdingcats herdr doctor/status`, validate
   workspace/agent commands; then wire interactive worker launch
   (pane split + agent start pi + extension) and `worker attach`.
4. Verify pi-herdingcats extension registration against installed Pi; adjust
   registerTool shape if needed.
5. SSH: add a real host, `host doctor`, then remote worker lifecycle with
   lease + reconnect reconciliation.
6. Registry pinning/rollback; group install; parallel workers with
   per-Bot concurrency; acceptance-check configuration.
   Next Orca candidates: webhook/file/Jira triggers, project binding +
   multi-repo, stuck detection + assignee handoff, rate-limit recovery,
   jump-anywhere (docs/feature-ideas-from-orca.md items 6-10).
7. Pi/OpenCode activity adapters for weekly-reporter (discover formats
   from installed versions first).
8. Decide on vendoring dependencies (SQLite/Bubble Tea/Cobra) — D1 review.
