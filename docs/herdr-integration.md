# Herdr integration

Herdr is the interactive terminal layer: workspaces/tabs/panes/agents,
with Pi TUI running inside a pane so you can enter a worker and keep
interacting normally.

Verified contract (see `integration-contracts.md`): control commands work
inside a Herdr pane (`HERDR_ENV=1`); discover via `herdr --help` and group
help (`agent`, `pane`, `workspace`, `tab`, `worktree`, `terminal`,
`notification`, `integration`, `session`, `machine`); most control
commands return JSON; IDs look like `w1`, `w1:t1`, `w1:p1`;
`herdr workspace list`, `herdr agent list/start <name> --kind <kind>
--pane <id> [-- args]`, `herdr agent prompt/wait/get/read`,
`herdr pane split --current --direction right --cwd <dir>`,
`herdr pane run`; agent names match `[a-z][a-z0-9_-]{0,31}`; SSH machine
forwarding via `herdr --machine <label> agent list`.

HerdingCats behavior:
- `herdingcats herdr doctor` probes the installed binary and reports command
  groups actually present — the installed binary is the authority.
- Control commands are **refused outside a Herdr pane** unless you pass
  `--force-external` (with the risk on you).
- HerdingCats never terminates unrelated Herdr workspaces/panes/sessions.
- Structured Pi lifecycle events are preferred over screen scraping.

Live status: adapter + guards are implemented and fake-Herdr tested;
end-to-end interactive worker attach requires a machine with Herdr + Pi
installed and is tracked as live-validation pending in `.agent/STATUS.md`.
