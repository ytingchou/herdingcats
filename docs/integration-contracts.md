# Verified integration contracts

Source: web research of official Herdr/Pi documentation at project start
(2026-12-15), cross-checked against the mission spec. **Live status:
UNVERIFIED on a real installation** — neither Herdr nor Pi was installed
in the development VM. Adapters therefore probe the installed binary and
degrade gracefully; the installed binary is the authority.

## Herdr

- Terminal multiplexer for coding agents: workspaces / tabs / panes / agents.
- Control only inside a Herdr pane (`HERDR_ENV=1`).
- Discover via `herdr --help`; command groups: `agent`, `pane`,
  `workspace`, `tab`, `worktree`, `terminal`, `notification`,
  `integration`, `session`, `machine`.
- Most control commands return JSON. IDs: `w1`, `w1:t1`, `w1:p1`.
- `herdr workspace list`
- `herdr agent list` / `herdr agent start <name> --kind <kind> --pane <id> [-- args]`
- `herdr agent prompt` / `wait` / `get` / `read`
- `herdr pane split --current --direction right --cwd <dir>`, `herdr pane run`
- Agent names: `[a-z][a-z0-9_-]{0,31}`.
- SSH machine forwarding: `herdr --machine <label> agent list`.

HerdingCats adapter: capability probe parses `herdr --help` for groups actually
present; control refused when `HERDR_ENV!=1` unless `--force-external`;
agent-name validation; fake-Herdr fixture tests.

## Pi Coding Agent

- Headless: `pi --mode rpc [--provider X] [--model pattern] [--name N] [--no-session]`.
- Strict JSONL with LF framing on stdin/stdout; commands are JSON objects
  with optional `id` correlation: `prompt`, `steer`, `follow_up`, `abort`,
  `get_state`, `get_messages`, `set_model`, `compact`, `fork`, `bash`.
- Responses: `{type:"response", id, success, ...}`; streaming session events.
- `extension_ui_request` / `extension_ui_response` sub-protocol:
  `select`/`confirm`/`input`/`editor` block; `notify` etc. are
  fire-and-forget. HerdingCats cancels blocking requests headlessly.
- Close stdin for orderly shutdown. RPC rejects `@file` args.
- Prompt command shape used: `{"id":"herdingcats-1","type":"prompt","message":"…"}`.
  The `message` field name and streaming event shapes (`assistantMessageEvent`
  deltas, `agent_end`, usage fields) are parsed defensively and must be
  confirmed against the installed Pi version — fake-Pi fixture tests encode
  the assumed contract so a mismatch is easy to spot and fix.
- Extension API (default-export factory + `registerTool`) likewise must be
  verified live; the bridge throws loudly if unrecognized.

## SSH

Existing OpenSSH client/config/keys; `ssh -G <alias>` for resolution;
BatchMode + ConnectTimeout for probes; host-key verification preserved;
no additional exposed ports (stdio/tunnel transport).
