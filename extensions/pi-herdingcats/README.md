# pi-herdingcats extension

Bridges Pi Coding Agent to HerdingCats: `list_bots`, `get_bot_info`,
`send_message`, `delegate_task`, `get_task_status`, `request_review`,
`report_progress`, `request_human`, `complete_task`, `create_checkpoint`,
`publish_artifact`, `read_artifact`.

Every tool shells out to `herdingcats ... --json`, so delegation limits,
deduplication, task state, and audit stay in one place.

**Verification status:** developed without Pi installed in the build
environment. The extension API surface (default-export factory +
`registerTool`) must be verified against your installed Pi version.
If the API is not recognized, the extension throws loudly and registers
nothing — it never silently pretends tools exist. See
`docs/pi-integration.md`.
