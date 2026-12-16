# Troubleshooting

**`herdingcats doctor` says Pi/Herdr NOT FOUND** — they are not in `PATH` for
this shell. Install them or fix PATH; meanwhile chat/run use the labeled
DEMO runtime. HerdingCats will not pretend otherwise.

**Herdr control refused** — control only works inside a Herdr pane
(`HERDR_ENV=1`). Run HerdingCats inside Herdr, or pass `--force-external`
knowingly.

**Bot definition invalid** — `herdingcats bot validate <id>` prints the exact
YAML/credential error with line context. Remember the YAML subset: no flow
maps `{..}`, anchors, or tab indentation.

**State recovery** — if `state.json` is corrupt, HerdingCats falls back to
`state.json.bak` automatically. Back up `~/.herdingcats` to move machines.

**Schedule didn't run** — is the web UI or `herdingcats watch` running
(or a cron job calling `herdingcats watch --once`)? There is no OS
daemon. Check `automation list` / `schedule list` (paused? next run?)
and `schedule history` (duplicate prevention may have suppressed a slot).

**Removed command** — `tour/tui/daemon/registry/host/jira/race/
interrupt/stack/evidence/patience/usage/budget` were removed after one
deprecated version; running one prints the migration path (e.g.
`usage`/`budget` → `herdingcats cost`, `daemon` → `herdingcats watch`).
Legacy state records are preserved in `state.json`, never deleted.

**Windows** — use `install.ps1`; timezone data is embedded; state lives in
`%USERPROFILE%\.herdingcats` unless `HERDINGCATS_HOME` is set.

**Windows `missing closing }` / garbled text in install.ps1** — Windows
PowerShell 5.1 reads a BOM-less `.ps1` as ANSI, so non-ASCII text garbles
and breaks quotes/braces. Fixed in v0.17.2: `install.ps1`/`start.bat` are
ASCII-only (plus a UTF-8 BOM on the `.ps1`), so they parse in PowerShell
5.1 and 7+ under any codepage. Sync v0.17.2+ and re-run install; do not
re-save the script in Notepad to "fix" its encoding.
