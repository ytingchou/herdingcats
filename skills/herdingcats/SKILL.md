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
  Do not hand-edit `state.json` while the web UI is running.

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
herdingcats race --bots a,b "<objective>"   # same task, pick the winner
herdingcats task list|show <id>|cancel <id>|retry <id>|logs <id>
```

`@<bot-id>` mentions in group chat / Bot replies hand off a delegated task.
Delegation depth/cycle/fan-out limits are enforced in code.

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

## Projects, triggers, schedules

```sh
herdingcats project add <path> [--name X]   # auto-detect git/stack
herdingcats project use <name> | project default [--bot X] [--group Y]
herdingcats trigger add --name X --type file|schedule|jira|git|webhook --bot Y --prompt "..."
herdingcats trigger list|enable <id>|disable <id>|test <id>   # dry-run first
herdingcats watch                            # triggers need web/watch running
herdingcats schedule create --cron "0 9 * * 5" --bot <id> --prompt "..." [--tz Asia/Taipei]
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
- `POST team`, `GET/POST goals`, `GET artifacts`, `GET cost`,
  `GET/POST projects`, `GET/POST triggers`, `POST setup/*`

Never hold a request open for a whole task: start a job and follow SSE.
Approve/health must stay fast even while Bots run.

## Pi extension

`extensions/pi-herdingcats` bridges Pi to HerdingCats with tools
`list_bots`, `get_bot_info`, `send_message`, `delegate_task`,
`get_task_status`, `request_review`, `report_progress`, `request_human`,
`complete_task`, `create_checkpoint`, `publish_artifact`, `read_artifact`.
Every tool shells out to `herdingcats ... --json` so limits/audit stay central.
If the Pi extension API is unrecognized it throws loudly — never pretends.

## Troubleshooting

- Bot stuck: UI escalates (wait / nudge / switch Bot / cheap model / cancel);
  it never auto-kills. CLI: `herdingcats patience [fast|normal|patient]`.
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
