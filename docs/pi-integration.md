# Pi Coding Agent integration

Two execution modes, one task model:

**Headless (implemented, fake-Pi tested):** `pi --mode rpc` with strict
JSONL (LF framing) on stdin/stdout. Commands are JSON objects with optional
`id` correlation (`prompt`, `steer`, `follow_up`, `abort`, `get_state`,
`get_messages`, `set_model`, `compact`, `fork`, `bash`); responses are
`{type:"response",id,success,...}`; session events stream; the
`extension_ui_request/response` sub-protocol is handled by explicitly
cancelling blocking UI requests headlessly (never hanging); stdin close is
orderly shutdown; RPC rejects `@file` args. Usage (tokens/cost) is recorded
only when Pi reports it.

**Interactive (adapter ready, live-validation pending):** Pi TUI inside a
Herdr workspace plus the `extensions/pi-herdingcats` bridge exposing
`list_bots`, `send_message`, `delegate_task`, `get_task_status`,
`request_review`, `report_progress`, `request_human`, `complete_task`,
`create_checkpoint`, `publish_artifact`, `read_artifact`. The extension
shells to `herdingcats ... --json` and throws loudly if the installed Pi
extension API is not recognized.

Model/provider: HerdingCats reuses Pi's existing configuration (LiteLLM and
custom providers included). Per-Bot `model: inherit` is the default;
aliases are configurable; no model IDs are hardcoded and HerdingCats never
silently switches provider. `herdingcats pi doctor` reports detection honestly.
