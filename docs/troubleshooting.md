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

**Schedule didn't run** — is `herdingcats daemon` running (or a cron job
calling `herdingcats daemon --once`)? Check `schedule list` (paused? next run?)
and `schedule history` (duplicate prevention may have suppressed a slot).

**SSH probe fails** — `host doctor` uses BatchMode: key-based auth must
work non-interactively (`ssh <alias>` should not prompt). Fix your SSH
config; HerdingCats never stores passwords.

**Windows** — use `install.ps1`; timezone data is embedded; state lives in
`%USERPROFILE%\.herdingcats` unless `HERDINGCATS_HOME` is set.
