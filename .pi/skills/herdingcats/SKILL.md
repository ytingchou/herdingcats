---
name: herdingcats
description: Interact with HerdingCats, the local-first multi-agent AI Bot platform (Herdr + Pi). Use when the user asks to create/share/import Bots, run or delegate tasks, check the needs-you inbox, approve work, bind projects, set triggers, or troubleshoot HerdingCats via its CLI, web API, Bot YAML definitions, or share packs.
---

# HerdingCats — agent skill

HerdingCats （管一群自主 AI Bot 就像趕貓） is a local-first, Git-native
multi-agent Bot platform built on Herdr + Pi Coding Agent. One Go binary,
zero dependencies, Windows/Linux. 17 built-in Bots (incl. `cat-helper`
貓咪小幫手， the product-help Bot) + 6 Groups. UI and docs are zh-TW first.

## Golden rules

- **Never put credentials in Bot/group definitions.** Validation rejects
  credential literals. Provider keys live only in Pi's own config
  (`~/.pi/agent/models.json`, `auth.json`); reference env vars as `env:NAME`.
- **Never fake success.** If Pi/Herdr/AI is not configured, execution is
  DEMO (labeled, no tokens). Say so. Usage/cost that is unavailable stays
  "unavailable" — never invent numbers.
- **Trust ladder is process, not sandbox.** supervised = human approves
  important actions; trusted = may act; propose-only = only proposes.
  Imported Bots always reset to supervised. Delegation cannot escalate
  permissions beyond the original task authorization.
- Prefer the CLI (`herdingcats ... --json`) over editing state files.
  State lives in `$HERDINGCATS_HOME` (default `~/.herdingcats`):
  `bots/<id>/`, `groups/`, `state.json` (+ `.bak`), `config.yaml`.
  Do not hand-edit `state.json` while the web UI is running; CLI
  commands are safe to run concurrently (cross-process lock + merge).

## Quick start / verify

```sh
herdingcats doctor        # Git/Herdr/Pi/SSH capability check, honest output
herdingcats health        # one-screen plain-language status
herdingcats bot list      # 17 built-in Bots after init
herdingcats ask "幫我修登入逾時的 bug"   # auto-route to the right Bot
herdingcats open          # local web UI (loopback + token, zh-TW)
```

First run auto-initializes. AI connection: `herdingcats setup`
(reuse existing Pi settings, recommended — writes nothing to Pi files;
or company LiteLLM wizard — key only into Pi `models.json`).

## Run work

```sh
herdingcats run <bot> "<task>" [--stream] [--worktree --repo <path>]
herdingcats chat <bot> "<message>" [--stream] [--temporary]
herdingcats ask --chief "<anything>"        # Chief of Staff dispatches
herdingcats team run "<goal>" --group <id> [--parallel N] [--budget tokens]
herdingcats goal new "<outcome>" [--bot X] [--run]   # acceptance + evidence
herdingcats task list|show <id>|cancel <id>|retry <id>|logs <id>
herdingcats task evidence <id> --note "..."   # manual evidence for the gate
```

`@<bot-id>` mentions in group chat / Bot replies hand off a delegated task.
Delegation depth/cycle/fan-out limits are enforced in code.

## Autonomous Bot meetings

Bots meet on a topic and decide by vote; watch live in the web meeting
room （左側邊欄 🗣️ Bot 會議） or CLI. Phases: agenda (chair, default
`chief-of-staff`) → proposals → critique → revision → vote → decision.
Every speech is a real Bot task (source `meeting`); DEMO speeches are
labeled simulated. Majority decides; tie → chair tiebreak speech;
tie+high-risk or chair abstains → escalates to needs-you (approve runs
the decision actions, reject cancels). Decision action items are
risk-tiered: low-risk auto-create+run tasks, high-risk
(destructive/cost/external/credential keywords) are created held
(`WaitingForHuman`) with a needs-you approval before running. Minutes
are versioned artifacts. Limits: ≤8 participants, ≤3 critique/revision
rounds, speech/time/budget caps, loop detection.

```sh
herdingcats meeting start "<topic>" [--bots a,b,c] [--chair chief-of-staff] [--agenda "a;b"] [--max-rounds N] [--budget tokens] [--time-limit sec] [--async]
herdingcats meeting list|show <id>|watch <id>     # watch streams speeches (cross-process ok)
herdingcats meeting propose "<topic>" [--by <bot>] [--bots a,b]  # Bot proposes -> needs-you; approve starts it
herdingcats meeting interject <id> "<text>"       # injected into next speech
herdingcats meeting stop <id> | veto <id>         # veto cancels pending/held decision actions
```

Participants omitted = auto-selected by topic keyword/role. Vote parsing
accepts `VOTE: approve|reject|abstain` plus zh/en keywords
（贊成/反對/棄權）; unparseable = abstain. Inbox kinds:
`meeting-proposal`, `meeting-escalation`, `meeting-action` — approve/
reject via the normal inbox flow (web or CLI).

## Needs-you inbox (human in the loop)

```sh
herdingcats inbox list
herdingcats inbox approve <id>     # CLI: synchronous resume
herdingcats inbox reject <id>
herdingcats inbox answer <id> "<text>"
herdingcats trust show <bot>|approve <task-id>|revoke <bot>
```

Web approve returns immediately and resumes as a background streaming job.
Needs-you is one unified list everywhere (badge, home, inbox page,
health): open inbox items + pending memory candidates. `inbox list`
shows both; candidate ids approve/reject the same way （記住/不要記）.

## Create / share / import Bots

Bot definition = folder `bots/<id>/` with `bot.yaml` + `SOUL.md`
(persona/expertise) + `AGENTS.md` (hard boundaries) + `examples.md`:

```yaml
apiVersion: herdingcats/v1
kind: Bot
metadata:
  id: my-bot            # [a-z][a-z0-9_-]*
  name: 我的 Bot
  version: 1.0.0
  description: "一句話說明"
  emoji: "🤖"
  tone: "活潑可愛"
spec:
  role: helper
  runtime: {type: pi, model: inherit, thinking: medium}
  instructions: {soul: SOUL.md, rules: AGENTS.md}
  skills: [writing]
  execution: {requiredCapabilities: [none]}
  memory: {enabled: true, scope: project}
  workspace: {strategy: git-worktree}   # or none
  collaboration: {enabled: true, maxDelegationDepth: 3}
  workers: {maxConcurrency: 2}
  permissions: {read: allow, write: workspace, gitCommit: ask, gitPush: ask, externalWrite: ask}
```

```sh
herdingcats bot new "用中文描述工作"     # wizard: interview + preview
herdingcats bot validate <id|path>
herdingcats bot share <id>[,<id>...] [--code] [--yes]   # sanitized, preview first
herdingcats bot share --group <group-id> | --all-custom
herdingcats bot import <file.herdingcats-bot.json|HC-BOT-1:...> [--create|--update]
herdingcats bot restore-backup <id>     # roll back last import update
```

Share packs (`*.herdingcats-bot.json` or `HC-BOT-1:` code) are
allowlist-sanitized + secret-scanned with a redaction report and checksum;
memory is excluded by default; import previews a diff, backs up, and
resets trust to supervised. Always show the user the redaction preview
before exporting — pattern scanning cannot guarantee custom secret formats.

## Projects & automation (unified)

```sh
herdingcats project add <path> [--name X]   # auto-detect git/stack
herdingcats project use <name> | project default [--bot X] [--group Y]
herdingcats trigger add --name X --type file|schedule|jira|git|webhook --bot Y --prompt "..."
herdingcats trigger list|enable <id>|disable <id>|test <id>   # dry-run first
herdingcats watch                            # triggers need web/watch running
herdingcats automation list   # triggers + migrated schedules/patrols + suggestions
herdingcats schedule create --cron "0 9 * * 5" --bot <id> --prompt "..." [--tz Asia/Taipei]  # becomes a schedule trigger
```

Triggers default disabled, with cooldown + daily caps + loop protection.
There is no OS daemon: triggers/patrol run only while web UI or `watch` is open.

## Web API

Loopback only, token required: `herdingcats open` prints/opens
`http://127.0.0.1:<port>/?token=...`. Send header `X-HC-Token: <token>`
(SSE endpoints accept `?token=`). Key endpoints (all under `/api/`):

- `GET health` — fast cached snapshot (needs_you/inbox_open = unified
  needs-you count, bots, ai_configured, demo)
- `GET home`, `GET bots`, `GET groups`, `GET tasks`
- `GET inbox` — unified needs-you cards [{kind: inbox|candidate, id,
  title, body, bot_name, status_zh, actions}]; candidate cards act via
  `POST growth/candidates/<id> {action: approve|reject}`
- `POST jobs {text, bot?, group?, chief?, attachments?}` → async job;
  `GET jobs/<id>/events` SSE (text/tool/status/notice/done/error)
- `POST inbox/<id>/approve|reject|answer` — returns immediately, job_id included
- `POST help {text, page}` — 貓咪小幫手： FAQ answer instantly (works
  before AI setup), else streams a cat-helper job
- `GET/POST meetings {topic, participants?, chair?, max_rounds?}`,
  `POST meetings/propose`, `GET meetings/<id>`,
  `GET meetings/<id>/events` SSE (replay stored speeches, then
  speech/phase/vote/decision/action/interjection/heartbeat/done),
  `POST meetings/<id>/interject|stop|veto`
- `POST team`, `GET/POST goals`, `GET artifacts`, `GET cost`,
  `GET/POST projects`, `GET/POST triggers`, `POST setup/*`

Never hold a request open for a whole task: start a job and follow SSE.
Approve/health must stay fast even while Bots run.

## Skills: mine from conversation, don't just teach once

Skills live across a conversation (ask → correct → refine → confirm),
not in one reply. Three capture paths, one draft-review flow:

- CLI: `herdingcats skill mine <task-id> <task-id> ...` or
  `skill mine --topic 週報 --bot assistant --days 30` (add `--merge`
  to fold into a similar existing skill); `skill suggest` lists
  repeated-request patterns (≥3 similar asks) worth saving;
  `skill teach <task>` remains the single-task shortcut.
- Web: 技能工坊 timeline multi-select (Shift-click a span) →
  `POST /api/skills/mine {task_ids|bot/topic/days, use_model}` returns
  a structured draft (name, when_to_use, inputs, steps, output_format,
  pitfalls from user corrections, examples, provenance task ids) plus
  `similar`/`diff` for merge-vs-new. `use_model:true` also starts an
  async refinement job (`job_id`); rule draft is the honest fallback.
- Capture mode: `POST /api/skills/capture/start {bot}` → chat naturally
  → `POST /api/skills/capture/stop {bot}` returns a draft from that span.
- `GET /api/skills/timeline?bot=&topic=&days=`,
  `GET /api/skills/suggestions`, `POST /api/skills/suggestions/dismiss`,
  `POST /api/skills/draft/test {draft, sample}` (async job, test before
  save), `POST /api/skills/merge {existing_id, draft}`,
  `GET /api/skills?q=` library search (runs/last_used_at on each skill).
- Apply in chat: message text `/skill <name-or-id> <input>` via
  `POST /api/jobs`. Skills share inside bot packs (output_format and
  pitfalls included, sanitized; examples/provenance never shared).


## MCP tools (shared pool for every Bot)

Config: `~/.herdingcats/mcp.json`, Claude-Desktop shape
`{"mcpServers": {"name": {"command": "...", "args": [...], "env": {"K": "$VAR"}} | {"url": "https://...", "headers": {...}, "type": "http|sse"}}}`.
Secrets only as `$VAR` refs — expanded at runtime, never logged/shared.
Transports: stdio subprocess, streamable HTTP, legacy HTTP+SSE.

- CLI: `herdingcats mcp list|add <name> --command <cmd> --args-json '[...]'|--url <url>|remove|enable|disable|test <name>|tools (--bot <id>|--human)|call <server> <tool> (--bot <id>|--human) [--args-json '{...}'] [--approved <inbox-id>]` (all `--json`). Omitting bot never means human; only explicit `--human` (CLI/web internal) is a human call. Unknown/destructive tools default-deny: approval binds exact args, single-use, 30-min expiry.
- Web API: `GET /api/mcp`, `POST /api/mcp/servers {name,config}`,
  `POST /api/mcp/servers/<name>/test|enable|disable|delete`,
  `GET /api/mcp/tools?bot=<id>`, `POST /api/mcp/call {server,tool,args,bot,approved_id}`,
  `POST /api/mcp/bot-tools {bot, tools[]|null}` (null clears restriction).
- Per-Bot allowlist: patterns `server/tool`, `server/*`, `tool`, `*`;
  empty = all. Set via web override or bot.yaml `spec.mcp_tools: [...]`.
- Approval gate: destructive-looking tool names (delete/write/exec/run/
  send/pay...; get/list/read/search prefixes are read-ish) called by a
  Bot below `autonomous` trust return `needs_approval` + `inbox_id`
  WITHOUT executing. Human approves in needs-you inbox, then retry the
  call with `--approved <inbox-id>` / `approved_id`. Never bypass.
- Pi extension tools: `mcp_list {bot}`, `mcp_call {bot,server,tool,args,approved_id?}`.
  Task prompts auto-list configured MCP servers for the Bot.
- Audit records bot/server/tool only, never argument values.

## Pi extension

`extensions/pi-herdingcats` bridges Pi to HerdingCats with tools
`list_bots`, `get_bot_info`, `send_message`, `delegate_task`,
`get_task_status`, `request_review`, `report_progress`, `request_human`,
`complete_task`, `create_checkpoint`, `publish_artifact`, `read_artifact`,
`mcp_list`, `mcp_call` (see MCP section).
Every tool shells out to `herdingcats ... --json` so limits/audit stay central.
If the Pi extension API is unrecognized it throws loudly — never pretends.

## Troubleshooting

- Bot stuck: UI escalates (wait / nudge / switch Bot / cheap model / cancel);
  it never auto-kills. Patience level: Web Settings (fast/normal/patient).
- AI not connected: `herdingcats setup` → reuse Pi settings or LiteLLM;
  DEMO label means no real model yet.
- Approve/health slow: fixed in v0.5.3+ (async jobs + cached health);
  update by syncing the new source tag and reopening. Data in
  `~/.herdingcats` is preserved; new built-in Bots install automatically.
- Corporate/offline: single binary, stdlib-only, no downloads at runtime;
  delivery is a Git source tag (no Release asset needed).
- Ask the cat: web UI bottom-right 🐱, or `herdingcats run cat-helper "<問題>"`.

Full CLI reference: `herdingcats --help`. Docs in repo `docs/` (zh-TW):
`bot-sharing.zh-TW.md`, `projects-triggers.zh-TW.md`,
`litellm-setup.zh-TW.md`, `agent-skill.zh-TW.md` (install this skill).

## Customization / office scene

- `GET /api/theme`; `POST /api/theme/prompt {prompt}` one-sentence restyle
  (zh/en keywords: 深海/暖色/粉彩/黑白/緊湊/舒適/大卡片/辦公室/海邊小屋/夜晚開燈；
  named style packs: 使用 Muse 風格 / 使用 Grok Bot 風格 / 使用 Orca 風格 /
  使用 herdr app 風格, preset ids muse-style|grok-style|orca-style|herdr-style,
  inspired-by original palettes, theme.font sans|serif|mono),
  `theme/preset {preset_id}`, `theme/apply|undo|reset|save|export|import`.
- Theme is presentation-only data in state; mod pack kind
  `herdingcats-theme-mod`, all values validated/clamped on import.
- Office scene is a Gather-Town-like top-down canvas map (rooms, desks,
  meeting room, lounge, pantry; bots walk between them, pan/zoom, click
  bot = card panel (needs-you inline), drag bot = swap seats,
  click meeting room = live meeting). It renders from
  `GET /api/home` bots state + `meeting`
  (bot ids at the meeting table: live autonomous meeting first, else
  active team run) + `meeting_goal`; live meetings also carry
  `meeting_id`, `meeting_speaker`, `meeting_speech`, `meeting_phase`
  for the speaker bubble.

## Layout files + office completion

- Layouts are agent-editable JSON window trees in
  `HERDINGCATS_HOME/layouts/<name>.json` (guide: `layouts/README.md`,
  installed on init, user edits never overwritten). Node types
  row|column|stack|block with weight/min_w/min_h; a block with
  `floating:true` (or top-level `floating`) is a drawer. Blocks:
  sidebar, office, home-zones, chat, team-board, inbox, tasks,
  artifacts, cost, cat-helper, text (plain text only — HTML/script is
  rejected by validation and rendered via textContent).
- Built-ins: classic (current UI), office-first, board, chat-focus,
  retro98. Switch via header 🧩 menu, Ctrl+Shift+L, theme prompt
  「使用 office-first layout」/「切換版面 board」, or API:
  `GET /api/layouts`, `GET /api/layouts/active` (tree + etag/version +
  error; poll for hot-reload), `POST /api/layouts/switch {name}`,
  `POST /api/layouts/export {name}`, `POST /api/layouts/import
  {name?, layout|content}` (validated + clamped), `POST
  /api/layouts/reset` (escape hatch to classic). Invalid active file
  falls back to classic with problems listed — never a blank page.
  Active layout persists in state.
- Office canvas: idle Bots nap (Zzz)/coffee/read/small-talk in the
  lounge (deterministic zh-TW lines, not AI speech); click a Bot for a
  card (status, current task, context %, model or honest unknown,
  needs-you approve/reject/answer via existing inbox/growth APIs, open
  chat); drag Bot/desk to another desk to swap seats, persisted via
  `POST /api/office/desk-order {order:[bot-ids]}` (also in
  `GET /api/home` as `desk_order`, per-bot card fields
  task_title/model/context_pct/context_known/needs_*/helper_for).
  Delegated child-task Bots stand by the parent Bot desk (real
  parent_id data). Desk monitors show task snippet / APPROVE? /
  idle screensaver. Scene variants cafe|starship|cyberpunk|retro|
  holiday (plus existing) have their own room names + decor
  （艦橋/Ready Room, neon signs, CRT scanlines, tree lights).

## Mods + built-in offline Gallery (no GitHub/external needed)

- Company VMs may be offline except private GitLab/Azure: the Gallery
  catalog is bundled in the binary (46 original inspired-by entries:
  12 layouts, 14 mods, 16 themes, 4 spaces). Install with zero network:
  `herdingcats gallery list [--kind layout|mod|theme|space]`,
  `gallery install <id>` (e.g. `mod-agent-cards`, `layout-office`,
  `theme-catppuccin`), `gallery uninstall <id>`. Web: sidebar 🛍️ Gallery.
- A mod is `HERDINGCATS_HOME/mods/<name>/{mod.json,main.js}`. It runs in a
  sandboxed iframe (`sandbox="allow-scripts"`, no same-origin, CSP
  `connect-src 'none'`): no network, filesystem, exec, cookies, or parent
  access. Only exit is `window.hc.call(method, params)`, validated by the
  host and re-checked server-side against manifest permissions:
  `read:bots|tasks|inbox|cost|meetings|artifacts|skills|system|litellm`,
  `action:approve|chat|meeting`, `storage` (per-mod key/value).
  Bridge methods: bots, tasks, inbox, cost, meetings, artifacts, skills,
  approve {id,action}, chat {bot,text}, meeting {topic},
  storage.get/set/delete/list. Undeclared permission = 403, always.
- Manage: `herdingcats mod list|check [name]|enable|disable|remove <name>`,
  `mod install <folder|.zip|.json|private-url> [--yes]`. Hot-reload on
  main.js edit (etag poll). Mount in a layout block: `"mod:<name>"`.
- Private sharing: `herdingcats gallery export <mod|layout|theme> <name>`
  prints a `herdingcats-pack` JSON; commit it to private GitLab/Azure.
  `gallery import <folder|.zip|.json|private-url> [--yes] [--allow-private-host <host>]` audits first; private hosts need explicit confirmation + exact host allowlist (SSRF guard)
  (declared permissions + JS warnings for fetch/eval/parent access);
  risky packs need explicit confirmation. Zip import refuses path
  traversal; cloud metadata URLs are refused. Never require GitHub.
- API: `GET /api/gallery`, `POST /api/gallery/install|uninstall|import|export`,
  `GET /api/mods`, `GET /api/mods/<name>/code|check`,
  `POST /api/mods/<name>/call|enable|disable|remove`.
- Writing a mod: declare only needed permissions, render into `#app`,
  use `hc.call` for data/actions, storage for notes/prefs. Audit is
  heuristic; the sandbox + CSP + server permission check is the boundary.

## Bot Spaces, utility mods, festive styles (v0.10.0)

- Spaces are sidebar mini-apps: `herdingcats space list`,
  `space create "<one sentence>" [--bot id]`, `space template <id>`
  (sprint-board|meeting-tracker|project-dashboard|data-explorer),
  `space show|data <id>`, `space update-data <id> --table t --rows-json '[...]'`,
  `space from-artifact <artifact-id>`, `space restore <id> <version>`,
  `space export <id> [--with-data]`, `space delete <id>`.
  Stored in `HERDINGCATS_HOME/spaces/<id>/{space.json,index.html,data.json,versions.json}`;
  declared tables only (undeclared columns rejected), permissions
  `read:tasks|read:inbox|action:chat` enforced server-side; own data
  needs no permission. Sandboxed iframe (allow-scripts, CSP
  connect-src 'none'); bridge `window.hc.space.{tables,list,insert,update,remove,kvGet,kvSet,tasks,inbox,askBot}`.
  Layout block `"space:<id>"`. Share via pack to private GitLab/Azure
  (default no data; with-data is secret-scanned). Pi tools:
  `create_space`, `read_space`, `update_space_data`.
  API: `GET /api/spaces`, `POST /api/spaces/create|from-artifact`,
  `GET /api/spaces/<id>/code|versions`,
  `POST /api/spaces/<id>/call|data|restore|delete|export`.
- Gallery now 46 entries (12 layouts, 14 mods, 16 themes, 4 spaces);
  `gallery list --kind space` works. New mods: `mod-clock`
  (analog/digital/timezones, storage), `mod-cpu-ram` (permission
  `read:system`, bridge method `system`: Go runtime + Linux /proc +
  Windows memory/CPU), `mod-pomodoro` (25/5 adjustable, notify, today
  count, storage), `mod-litellm-usage` (permission `read:litellm`,
  bridge `litellm.usage`: LiteLLM `/spend/logs` + `/key/info` with the
  existing server-side key only — never sent to mod JS; weekly budget
  default US$500, configurable via cost settings `weekly_budget_usd`;
  used/remaining/by-model/local by-Bot, near-limit >=80% warning,
  honest errors, never fabricated).
- Festive themes: prompt `聖誕節風格` (effect christmas, snow density
  via `大雪`/`小雪`, Santa/reindeer/office tree) and `K-pop neon 風格`
  (effect kpop, neon stage). Gallery `layout-christmas`,
  `theme-christmas`, `layout-kpop-neon`, `theme-kpop-neon`.
  Reduced-motion / anim none disables overlays.

## Convergence / removed CLI

Web nav first layer: 首頁/對話/需要你/空間/Gallery; advanced collapsed
（協作/成果與技能/自動化/專案/任務/成本/設定）; Cmd-K reaches everything.
Merged entries: skill creation only in 技能工坊； appearance only via
Gallery shop; cost center absorbs budget + LiteLLM token usage
(`herdingcats cost`); automation unified page + `herdingcats automation
list` (legacy schedules/patrols auto-migrate to triggers, originals
disabled, no double-run); eval/context/report are Bot card tabs.
Removed CLI (deprecated v0.11, now refused with a migration hint,
exit 2 — never use): tour, tui, daemon/start/stop, registry, host,
jira (direct), interrupt/stack, race, evidence, patience, usage,
budget. Replacements: daemon→`watch`, registry/host→Gallery private
packs / herdr SSH, jira→Jira trigger or MCP, race→`team run` / Bot
eval, evidence→`task show` + `task evidence <id> --note`, patience→Web
Settings, usage/budget→`cost` (+ `cost budget set|show` guardrail).
Legacy hosts/registries/races/checkpoints in state.json are preserved
verbatim (open checkpoints marked migrated, paused task un-paused);
evidence gate, budget guardrail and Jira trigger engine remain.


## Design system v2 (v0.12)

Web UI uses an Apple-grade design system: 8pt spacing, neutral color ramp, hairline borders, layered elevation, restrained accent. Gallery layouts/mods/themes/spaces share the same tokens; office scene palettes are desaturated with plank floors. Screenshots in README are regenerated from a consistent DEMO seed at 1440x900.

## v0.13

- Artifacts: preview Markdown/HTML-sandbox/CSV-chart/JSON, `POST /api/artifacts/edit`, `POST /api/artifacts/comment`, export `download?format=html|print`, bot revise via handoff.
- Design: SVG icons, assets in `internal/core/assets/{web.html,web.css,web.js}` go:embed, palette registry single source, Gallery thumbnails.
- Removed CLI: tour/tui/daemon/start/stop/registry/host/jira/interrupt/stack/race/evidence/patience/usage/budget — exit 2 with migration hint. Use automation/cost/task evidence/cost budget.


## v0.14 hardening / auto-healing

- Panic recovery per request + background job; crash reports in ~/.herdingcats/crash-reports.log (bounded, redacted, local only)
- Watchdog in start.bat/start.sh: auto-restart with backoff, 5 consecutive failures stop; HERDINGCATS_NO_WATCHDOG=1 disables
- Auto-upgrade on double-click: rebuild, verify, keep .prev, rollback on failure; docs/updating.zh-TW.md
- GET /api/version (uptime/goroutines/memory/crashes), GET /api/debug/pprof/ (token, loopback)
- Bounded state compaction, audit/crash log rotation, job runtime eviction

## v0.15 daily habit

- Morning briefing: Web 🌅 晨報 (auto-shows first open of day), CLI `herdingcats morning [--json]`, API `GET /api/daily/morning` + `POST /api/daily/morning/seen`. Aggregates yesterday/night results, needs-you, trigger runs, suggestions, running.
- Off-work handoff: Web 🌙 下班交接, CLI `offwork add "<task>" [--bot X]|start|status|end`, API `daily/offwork*`, `daily/night`. Night queue dispatches as async jobs only while web/supervisor runs and machine is awake; sleep/shutdown leaves tasks queued, resumed next start — never claim overnight completion if machine slept.
- Tray fallback widget: `/widget?token=...` needs-you count + quick dispatch (`POST /api/daily/dispatch`, `GET /api/daily/tray`); no native tray (stdlib). Autostart: `herdingcats autostart on|off|status`, install `--autostart`/`-Autostart`.

## v0.16 onboarding

- 30-second first result: welcome card button / CLI `herdingcats onboarding demo [--force]` / `POST /api/onboarding/demo` creates a visible DEMO artifact from bundled sample meeting notes using local rules — no AI setup, no token, idempotent, always labeled DEMO (never claim AI ran). Then guide user to LiteLLM / existing-Pi setup.
- Role packs pm|engineer|qa|manager: CLI `onboarding packs|preview <id>|apply <id>|undo`, API `GET /api/onboarding`, `POST /api/onboarding/apply {pack}`, `POST /api/onboarding/undo`. Preview is read-only; apply sets bot team (supervised trust) + group + layout + example tasks (+ Fri 09:00 weekly schedule for pm/manager); undo restores previous layout/preset and removes only the pack-created schedule. Example tasks only fill the ask box, never auto-run.
- Docs: docs/onboarding.zh-TW.md.

## v0.17 friction+trust

- Quick dispatch: `herdingcats quick ["一句話"]`; hotkey
  `herdingcats hotkey [show|set ctrl+shift+h|off]` (Windows
  RegisterHotKey when web UI runs; Linux/macOS bind desktop shortcut
  to `herdingcats quick`; in-page Ctrl+Shift+D). API
  `GET|POST /api/friction/hotkey`.
- Drag-drop: drop files on Bot card/roster -> preview -> upload ->
  `POST /api/friction/drop {bot,objective,attachments}` (paths confined
  to ~/.herdingcats/attachments).
- Friendly errors: `POST /api/friction/translate {error}` ->
  {code,title,explain,fix,fix_text,raw}; `POST /api/friction/fix {fix}`.
- Weekly: `herdingcats weekly [--json]`, `GET /api/friction/weekly`
  (time saved = estimate, stated assumption).
- Share wall: `herdingcats wall list|add --title --author --source <private-url>|--pack|--pack-file|import <id> [--yes] [--allow-private-host <host>]|rate <id> 1-5`;
  API `/api/friction/wall[/import|/rate]`. Local/private only, ratings
  local, import audits + trust reset supervised.

## v0.17.1 validation hardening (behavior changes)

- `Save` never writes unlocked: lock contention past the bounded retry
  returns an error (web/watch final-save on shutdown). Goal/context
  APIs return 500 on save failure instead of fake success.
- Share wall import = gallery/import consent flow: first call audits
  (`needs_confirm` with warnings/permissions, or
  `needs_private_confirm` with host); only a second call with
  `confirm:true` (+ user-confirmed `allow_private_host`) installs.
  CLI: `wall import <id> --yes [--allow-private-host <host>]`.
  Wall sources are private GitLab/Azure URLs only — local paths are
  rejected at add and import. Wall Bot packs always create new Bots.
- Pack export secret scan: `gallery export <kind> <name> [--yes]`,
  `space export <id> [--with-data] [--yes]`, web `confirm:true`;
  likely secrets block export (`needs_confirm` + redactions) until
  confirmed. Scanner also catches 密碼：… labels, DB connection
  strings, 64+ hex keys, and sig/signature/auth URL parameters.
- Artifact-to-space does NOT auto-grant `action:chat`; opt in with
  `space from-artifact <id> --allow-chat` / `allow_chat:true`.
  Space bridge is rate-limited (askBot 10/min, writes 60/min,
  reads 120/min; kv max 200 keys).
- Any `<cmd> --help` prints usage and exits 0 without running.

## v0.17.2 Windows script encoding

- `install.ps1`, `start.bat`, `dist/install.ps1` are ASCII-only (English
  messages; Chinese shortcut name built from code points), `.ps1` keeps
  UTF-8 BOM, `.bat` has none. Reason: Windows PowerShell 5.1 reads a
  BOM-less `.ps1` as ANSI -> garbled text breaks quotes/braces
  ("missing closing }"). Never add non-ASCII to `.ps1`/`.bat`/`.cmd`;
  regression test `TestWindowsScriptsASCIIOnly` enforces it repo-wide.


## v0.17.4 SAST-clean source (supersedes v0.17.3 fragment approach)

No credential-shaped literals or fragments exist in source/tests/docs.
The company scanner constant-folds concatenation, so split fragments
still flag; every fake credential value in tests is generated at
runtime (`internal/core/fakecred_test.go`: `fakeCred(t)`, `fakeHex`,
byte-coded format prefixes), and production detection patterns are
byte-coded too. Never add a literal or fragment fake key/token/
password value — generate it at runtime, or the scanner blocks the
code and the guard test (`v0174_test.go`) fails. Git history still
contains old fake test literals (never real); history scans need an
allowlist or owner-run rewrite — see `docs/oss-scanner.zh-TW.md`.

## v0.18.0 assistant-first

- Default Bot is `assistant` (general assistant), chat-first classic layout only (other layouts hidden/migrated).
- Pi path: `HERDINGCATS_PI_PATH` env, `herdingcats setup pi-path [<path>|clear]`, common-path fallbacks; DEMO banner shows real degraded reason.
- Chat: streaming, steer/interrupt/regenerate, follow-up chips, long messages collapse.
- Meeting: results quick view, Slack-like live chat, internals collapsible.

## v0.19.0 chat persistence + performance

- Conversations API: `GET/POST /api/conversations` (bot/group/q/archived),
  `GET /api/conversations/<id>?limit=&before=` (paginated messages +
  running_job reconnect), `POST .../archive`, `POST .../draft`.
  `POST /api/jobs` accepts `conversation_id`; refresh restores thread,
  draft, scroll. Old jobs backfill into per-bot threads.
- Office scene default OFF (lazy canvas only when opened); polling
  health 30s / layout+home 15s; unchanged home payload skips re-render.

- Minimal mode: default enabled Bots are only `assistant`,
  `weekly-reporter`, `cat-helper` (`State.EnabledBots`, toggle via
  `POST /api/bots/<id>/enabled`, `GET /api/bots?all=1` for settings).
- Artifact = static deliverable (versioned/download); Space = living
  board/dashboard/tracker. `decideOutput` auto-decides with reason on
  the task/job (`output_kind/output_reason/space_id/artifact_id`);
  chat replies create no artifact. Convert: artifact->space existing,
  `POST /api/spaces/<id>/to-artifact` snapshot.

## v0.20.0 weekly report dashboard

- Onboarding asks (weekly reporter Bot) whether to build a weekly
  report dashboard Space from Pi session logs
  (`~/.pi/agent/sessions/**/*.jsonl`, override
  `HERDINGCATS_PI_SESSIONS`; local only, redacted, honest when none).
- Sunday-start weeks, label `W<year last digit><week:02d>` (W651 =
  week of Sun 2026-12-13; week containing Jan 1 is W601 of new year).
- Space `weekly-report-dashboard` lists last 4 weeks by default;
  per week sessions/messages/projects/tasks/highlights. Sunday 09:00
  schedule + refresh-on-open when stale.
- CLI `onboarding weekly-dashboard [--no|refresh]`, API
  `POST /api/onboarding/weekly-dashboard {enable}`.

## v0.21 needs-you + ACP
Needs-you badges only blocking risky decisions; informational items never badge. Remembered per-bot+action policies auto-answer (credential never). ACP adapter via HERDINGCATS_ACP_CMD (stdio JSON-RPC, session/request_permission typed options); fallback Pi RPC, Pi ACP unverified.

## v0.22 built-in ACP bridge
Default transport: HerdingCats ACP client <-> built-in ACP server adapter (`herdingcats acp-serve [--bot id]`) <-> Pi RPC. No Herdr2/h2 required; Herdr TUI is optional pane host only. Detection: HERDINGCATS_ACP_CMD override > built-in bridge (Pi installed) > Pi RPC fallback (HERDINGCATS_NO_ACP_BRIDGE=1). `setup transport [pi|claude|codex|opencode]` shows/sets; Settings shows transport+reason. ACP request_permission maps Pi extension_ui to policy/needs-you.

## v0.23.0 reliability

Transient runtime errors auto-retry with backoff (max 2, visible status);
permanent errors try an alternate model once; done-claims without evidence
get an evidence follow-up and are never marked complete without it. Tool
failures are counted/surfaced. Failures include a plain diagnosis + next
step. Text deltas are coalesced for smooth streaming.

## v0.24.0 context memory + proactive

- Structured memories: `GET/POST /api/context-memory`,
  `POST /api/context-memory/<id>/edit|delete`; CLI
  `memory-structured list|add <category> "<fact>"|delete <id>`.
  Categories preference/project/person/decision/convention; explicit
  statements captured, corrections supersede, relevant recall in prompt.
- Proactive (opt-in, quiet hours): `POST /api/context-memory/proactive`,
  CLI `proactive show|on|off|scan`; completion notices in chat, +24h
  follow-up suggestions, stuck/waiting reminders, morning section.

## v0.25.0 multimodal + deliverables

- Image vision capability comes only from the `images` column of
  `pi --list-models` (parsed into PiModelInfo.Images yes/no/unknown),
  matched to the selected model. No verified Pi image-attach flag:
  images pass by path + explicit instruction; badge in composer
  （視覺模型/僅路徑/+OCR). Metadata via stdlib image.DecodeConfig.
- OCR/transcription hooks: env `HERDINGCATS_OCR_CMD` /
  `HERDINGCATS_TRANSCRIBE_CMD`; command split on spaces (no shell),
  file path appended as last arg, file bytes on stdin, stdout = text
  (256KB cap, 120s). Unset = honestly unavailable, never fake.
  `GET /api/multimodal/capability`.
- Voice input: browser SpeechRecognition zh-TW in composer (mic
  button, interim transcript, honest unsupported fallback).
- Deliverables: `deliverable create --kind report|slides|sheet
  --title ... [--input file.json|file.md] [--format pptx|xlsx|html|md|csv]
  [--out path]`, `deliverable export <artifact-id> --format ...`,
  `deliverable templates`. API `POST /api/deliverable/create`,
  `POST /api/artifacts/export {id,format}`. PPTX/XLSX are stdlib
  OOXML (zip+xml, escaped, formula-safe); files under
  `~/.herdingcats/deliverables/`, artifact version carries
  file_name/file_rel/media_type; download serves the file,
  `?format=` generates on the fly. Artifact kinds add slides/sheet.

## v0.26.0 speed

- Complexity routing: tasks classified simple/medium/complex
  (length/structure/code/debug/architecture/multi-step keywords
  zh+en/attachments); simple+medium cheap-first, complex
  strong-first. Task/job carry complexity, route_decision,
  route_reason, first_token_ms, context_chars_saved,
  context_cache_hit.
- Latency: `GET /api/speed`, CLI `herdingcats speed [--json]`
  (read-only). Per-model first-token/total p50/p95 + sample counts
  from bounded local history (500); available=false with honest note
  when no samples; DEMO samples mode=demo.
- Context: per-section trim caps (head/tail), assembly cache
  bot+objective-hash+fingerprint, 60s TTL, invalidated on memory
  writes; stats in /api/speed context block.
- Parallel read-only only: MCP tools/list across servers;
  `POST /api/mcp/call-batch {bot|human, calls:[{server,tool,args}]}`
  parallel (<=4) only if every call positively read-only, else
  sequential through approval gate; response carries parallel flag.
  Meeting vote phase parallel from shared snapshot, recorded in
  participant order.
- Pi pool: prewarm on web start, key binary+provider+model+workdir+
  bot session name; HERDINGCATS_PI_POOL=0 disables (default 1 idle
  per key), idle TTL 5m (HERDINGCATS_PI_POOL_IDLE_SEC), health check
  on checkout, never reuse after error/cancel/timeout, never across
  Bots, temporary chats NoPool. Stats in /api/speed pi_pool block.
  Real Pi reuse live-unverified (fake Pi tested).
- Streaming: immediate typing/route status; first text delta not
  coalesced; SSE flush per event. UI heavy views lazy-load.

## v0.27.0 assistant-ui chat
- Default web chat rebuilt on assistant-ui primitives (MIT) with a
  custom ExternalStore runtime over existing APIs: conversations
  (persisted threads), POST /api/jobs, SSE job events, job actions
  (cancel/regenerate), /api/upload attachments, /api/inbox inline
  approvals. Tool-call cards, markdown/code, edit/copy, dictation.
- Frontend source web-src/; bundle prebuilt + committed + go:embed
  (internal/core/assets/chat.bundle.js). Install never runs npm,
  no CDN (offline). Rebuild on dev machine: cd web-src && npm i &&
  npm run build.
- Classic UI fallback: ?ui=old or HERDINGCATS_OLD_UI=1 (weekly/
  artifacts/spaces/needs-you/settings live there).

## v0.27.1 release completeness

- web-src/package-lock.json committed; bundle reproducible via
  `cd web-src && npm ci && npm run build` (dev only).
- THIRD_PARTY_NOTICES.md: full license texts for 91 runtime
  packages in chat.bundle.js; legalComments linked + banner.
- README hero = assistant-ui chat screenshot; empty-state
  scroll-to-bottom button fixed.

## v0.28.0 Steps timeline

- Assistant-ui chat groups a message's tool calls into one nested
  collapsible Steps timeline: summary (N steps, total duration),
  per-step icon/name/status/duration, spinner while running,
  expandable input/output. Result-first: collapsed to one quiet line
  by default; only blocking needs-you cards are prominent, with
  one-tap approve/reject/answer actions.
- Tool job events (SSE + persisted) carry tool_id, input, output
  (redacted, capped 4000 runes), is_error. GET /api/conversations/<id>
  messages include `steps` (persisted tool events) for refresh restore.

## v0.28.1 live-validation checklist (docs only)

- docs/live-validation.zh-TW.md now covers v0.28 (install/update +
  scanner, Pi detection, 3 default Bots, result-first Steps +
  needs-your-help card, weekly dashboard, colleague trial) with an
  honest unverified list. No behavior change.
