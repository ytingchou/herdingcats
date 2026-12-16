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

## Pi RPC streaming events (defensive parsing, live-unverified)

- Text deltas: `{type:"message_update", assistantMessageEvent:
  {type:"text_delta", delta:"…"}}` and top-level `{delta:"…"}` shapes
  are recognized; thinking deltas map to a 思考中 status.
- Tool lifecycle: event types containing `tool` with start/call,
  update, or end/result/complete; tool name from `toolName` /
  `tool_name` / `name` / `tool.name`, mapped to plain zh-TW progress
  labels. Unknown event shapes are ignored, never fatal.
- `steer` is a verified RPC command name; the exact payload shape
  (`{"type":"steer","message":"…"}`) is assumed like `prompt` and must
  be confirmed live. Cancel kills the Pi process (context cancel).
- All of the above must be re-verified against the installed Pi;
  fake-Pi fixture tests encode the assumed contract.

## Pi models.json + LiteLLM (documented, live-unverified)

- Pi reads global `~/.pi/agent/models.json`;
  `providers.<id>` = `{name, baseUrl, apiKey (literal or "$ENV_VAR"
  interpolation), api: "openai-completions", authHeader,
  models: [{id, name}]}`.
- LiteLLM exposes `GET /v1/models` (auth header) returning model ids, and
  OpenAI-compatible `POST /v1/chat/completions`.
- HerdingCats setup wizard merges `providers.litellm` into that file
  (preserving other providers/fields, timestamped backup, mode 0600);
  the API key lives only there. Pi RPC is launched with
  `--provider litellm --model <selected>[:thinking]`.
- Must be confirmed against the installed Pi + a real company LiteLLM:
  field names, thinking suffix, and whether Pi picks up models.json
  changes without restart.

## Pi existing-provider detection (documented, live-unverified)

- `pi --list-models [search]` lists available models (provider, model id,
  context, reasoning, images) then exits. HerdingCats parses it
  defensively (table or provider/id rows); unknown format falls back to
  models.json and reports partial.
- `--provider` requires `--model`; `--model provider/id[:thinking]`.
- Agent dir = `$PI_CODING_AGENT_DIR` or `~/.pi/agent`.
- `settings.json` non-secret defaults: `defaultProvider`,
  `defaultModel`, `defaultThinkingLevel` (only these fields are read).
- `models.json` providers: only id/name/baseUrl host/model id+name and
  key *presence* are read for detection — never key values.
- `auth.json` may hold credentials: only top-level provider names are
  read, never values. Env provider keys: names only.
- "Use existing Pi" mode writes ONLY HerdingCats state
  (provider/model/thinking selection); Pi files are never modified.
  Detection results (credential-free) are cached in state with a
  timestamp; refresh re-runs `--list-models`.

## SSH

Existing OpenSSH client/config/keys; `ssh -G <alias>` for resolution;
BatchMode + ConnectTimeout for probes; host-key verification preserved;
no additional exposed ports (stdio/tunnel transport).
