# Roadmap

Milestones follow the product spec; `.agent/STATUS.md` tracks honest state.

- **M0 Foundation** — repo, config, store, CLI, doctor. ✅ v0.1
- **M1 First working Bot** — Bot definitions, Pi headless, tasks, basic TUI. ✅ v0.1 (demo fallback when Pi absent)
- **M2 Interactive execution** — Herdr adapter + Pi extension live validation on machines with Herdr/Pi installed.
- **M3 Bot ecosystem** — 12 templates, wizard/clone, Git registry, import/export. ✅ v0.1 core; version pinning/rollback next.
- **M4 Multi-agent collaboration** — groups, message bus, delegation, worktrees. ✅ v0.1 core; parallel worker pool next.
- **M5 Remote execution** — SSH hosts ✅ v0.1; remote worker lifecycle/reconnection next.
- **M6 Long-running tasks** — memory, scheduler, usage ✅ v0.1 core; context handoff/checkpoint automation next.
- **M7 Productivity integrations** — Jira Data Center read-only ✅ v0.1; Pi/OpenCode activity adapters, Jira writes with approval next.
- **M8 Product quality** — full TUI, SQLite migration, packaging, CI/CD live validation.

## v0.2 candidates (from Orca gap analysis)

See `docs/feature-ideas-from-orca.md`. Top candidates: parallel worktree
lifecycle, diff review loop, @mention group handoff, needs-you inbox,
agent race, webhook/file/Jira triggers, project binding + multi-repo
tasks, stuck detection + assignee handoff, rate-limit recovery,
jump-anywhere fuzzy finder.
