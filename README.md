<div align="center">

# 🐱 HerdingCats

**Herding autonomous AI Bots is like herding cats. Now you have a tool for it.**

Your own AI Bot team — local-first, Git-native, built on
[Herdr](https://github.com/herdrdev/herdr) + Pi Coding Agent.

[![Go](https://img.shields.io/badge/Go-stdlib--only-00ADD8?logo=go&logoColor=white)](#building-from-source)
[![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20Linux-blue)](#requirements)
[![Status](https://img.shields.io/badge/status-v0.27.1-orange)](#project-status)
[![Dependencies](https://img.shields.io/badge/dependencies-zero-brightgreen)](#features)

[English](README.md) · [繁體中文](README.zh-TW.md) ·
[⚡ Quick Start](QUICKSTART.md) ·
[Create Your First Bot](docs/create-your-first-bot.md) ·
[Documentation](#documentation)

</div>

---

> **Convergence (v0.11):** nav first layer is Home/Chat/Needs-you/Spaces/Gallery with advanced collapsed; skill creation lives in the Skill Workshop, appearance in the Gallery shop, budget+LiteLLM usage in Cost Center, triggers/schedules/patrol/suggestions in unified Automation (auto-migrated). Removed CLI (deprecated in v0.11, now refused with a migration hint): tour, tui, daemon/start/stop, registry, host, jira, interrupt/stack, race, evidence, patience, usage, budget. Legacy state records are preserved, never deleted. See `docs/convergence-review.zh-TW.md`.

## 🖥️ Web UI

Double-click and this is what opens — no terminal needed. The sidebar
switches projects and views and shows which Bots are busy; the home page
takes one Chinese sentence and shows four zones at a glance: needs you,
running, waiting, planned. Cmd/Ctrl+K searches Bots/projects/skills/tasks;
light/dark follows the system or a manual toggle.

![HerdingCats assistant-ui chat (demo data)](docs/screenshots/assistant-ui-chat.svg)

![Classic UI home, light theme, demo data](docs/screenshots/home-light.svg)

![HerdingCats web home, dark theme, demo data](docs/screenshots/home-dark.svg)

- **Onboarding (v0.16)**: one-click "first result in 30 seconds" DEMO artifact before any setup, role packs (PM/engineer/QA/manager) with preview -> apply -> undo (team + layout + example tasks), then guided LiteLLM / existing-Pi setup. See [docs/onboarding.zh-TW.md](docs/onboarding.zh-TW.md)
- **Friction+Trust (v0.17)**: global hotkey quick dispatch (Ctrl+Shift+D; Windows RegisterHotKey, Linux/macOS shortcut to `herdingcats quick`), drag-drop files onto Bots with preview, plain-language errors with one-click fixes, Bot growth weekly report, private share wall with local ratings. See [docs/friction-trust.zh-TW.md](docs/friction-trust.zh-TW.md)
- **Morning briefing / off-work handoff (v0.15)**: first open of the day shows yesterday/night results, needs-you, trigger results and suggestions on one page; one-click off-work queues night tasks (machine must stay awake; sleep pauses the queue, resumed on next start); widget quick-dispatch + autostart. See [docs/daily-habit.zh-TW.md](docs/daily-habit.zh-TW.md)
- **Needs you**: every approval/question in one triage inbox (j/k, a/r keys)
- **Chat**: streaming replies, plain-language tool progress, attachments, IME-safe
- **Team**: shared task board with parallel division of labor, @bot interjections
- **Artifacts / Cost**: versioned outputs, weekly quota and usage
- **🐱 Cat Helper**: floating cat button, ask any usage question; built-in FAQ answers even before AI is connected

![Cat Helper panel, demo data](docs/screenshots/cat-helper.svg)

### Style packs (one prompt)

"Use Muse style" — warm paper, soft cards:

![Muse style](docs/screenshots/style-muse.svg)

"Use Grok Bot style" — deep black, high contrast:

![Grok Bot style](docs/screenshots/style-grok.svg)

"Use Orca style" — vivid team board, dense:

![Orca style](docs/screenshots/style-orca.svg)

"Use herdr app style" — terminal panes, monospace:

![herdr app style](docs/screenshots/style-herdr.svg)

(Inspired-by original palettes/layouts, no third-party assets or trademarks; demo data.)

A project skill for coding agents lives at `skills/herdingcats/SKILL.md` (`.pi/skills/` for Pi); see [docs/agent-skill.zh-TW.md](docs/agent-skill.zh-TW.md).


## 🎨 One-prompt restyle + 🏢 office scene

Type one sentence on the home page ("deep sea night, bigger cards,
office scene") and the whole layout changes instantly. The preset
gallery ships cat cafe, space station, spring notebook, newspaper and
game-board layouts plus named style packs — one prompt like
"use Muse style", "use Grok Bot style", "use Orca style" or
"use herdr app style" restyles the whole UI (inspired-by original
palettes, no third-party assets). The office is a Gather-Town-like
top-down map: 17 Bots walk around, type at their desks when busy,
lounge when idle, raise a hand when they need you, and gather in the
meeting room to speak; drag to pan, scroll to zoom. Idle Bots nap, sip
coffee, read and small-talk in the lounge; click a Bot for its card
(approve/reject/answer needs-you inline), drag a Bot to another desk to
swap seats (persisted).
See [docs/customization.zh-TW.md](docs/customization.zh-TW.md).

The main-area arrangement is a **layout file**:
`~/.herdingcats/layouts/*.json` window trees (built-in classic /
office-first / board / chat-focus / retro98), switched from the 🧩 menu
or `Ctrl+Shift+L`, hot-reloaded on save — a coding agent can write new
layouts (guide README installed alongside), and an invalid file falls
back to classic instead of blanking the page.
See [docs/layouts.zh-TW.md](docs/layouts.zh-TW.md).

**Bot Spaces**: sidebar "🪟 Spaces" — one sentence creates an interactive
mini-app (sprint board / meeting tracker / project dashboard / data
explorer) with persistent declared data tables; humans and Bots read/write
via a sandboxed bridge, Bots keep updating it, artifacts convert in one
click, layout block `space:<id>`, version restore, private pack sharing.
See [docs/spaces.zh-TW.md](docs/spaces.zh-TW.md).

![Bot Spaces, demo data](docs/screenshots/spaces.svg)

**Gallery + sandboxed mods**: the sidebar "🛍️ Gallery" bundles an offline
catalog of 46 entries (12 layouts, 14 mods, 16 themes, 4 spaces —
office/board/chat channels/mission/pasture layouts,
agent-cards/CI/Git/notes/clock/CPU-RAM/pomodoro/LiteLLM-usage mods,
catppuccin/tokyo-night-style palettes), one-click install with zero
network or GitHub, built for offline company VMs. Mods run in a sandboxed
iframe (no network/filesystem/exec) behind a permission bridge you approve
at install. Export a pack, commit it to private GitLab/Azure, colleagues
import by private URL after a permission audit. See
[docs/mods-gallery.zh-TW.md](docs/mods-gallery.zh-TW.md).
The LiteLLM usage mod reads this week's spend via your existing connection;
weekly budget defaults to US$500/person, configurable in the cost center;
failures are shown honestly, never fabricated.

![New Gallery mods: clock/CPU-RAM/pomodoro/LiteLLM usage, demo data](docs/screenshots/gallery-mods-v010.svg)

**Festive & stage styles**: prompt "聖誕節風格" (Christmas) for adjustable
snowfall, Santa climbing the sidebar wall, reindeer clinging to cards,
office tree lights/gifts/Santa hats, candy buttons, cat-helper antlers;
prompt "K-pop neon 風格" for a pink/purple/cyan neon stage, lightstick
particles, photocard cards and office spotlights. Gallery ships matching
layouts + themes; reduced-motion turns animation off.

![Christmas homepage, demo data](docs/screenshots/christmas.svg)

![K-pop Neon stage, demo data](docs/screenshots/kpop-neon.svg)

![Offline Gallery catalog, demo data](docs/screenshots/gallery.svg)

![Sandboxed mod panels, demo data](docs/screenshots/mod-panel.svg)

#### Gallery, after installing

Each shot below is the real UI after one-click installing that Gallery entry (demo data).

Layout: Board (team board + needs-you + tasks):

![Layout: Board (team board + needs-you + tasks), demo data](docs/screenshots/gallery-layout-board.svg)

Layout: Chat channels (chat + agent-cards mod + needs-you):

![Layout: Chat channels (chat + agent-cards mod + needs-you), demo data](docs/screenshots/gallery-layout-chat.svg)

Layout: Mission control (office + usage mod + cost):

![Layout: Mission control (office + usage mod + cost), demo data](docs/screenshots/gallery-layout-mission.svg)

Layout: Pasture (office map + home zones):

![Layout: Pasture (office map + home zones), demo data](docs/screenshots/gallery-layout-pasture.svg)

Layout: Retro 98 (retro windows + clock mod):

![Layout: Retro 98 (retro windows + clock mod), demo data](docs/screenshots/gallery-layout-retro98.svg)

Layout: Starship (bridge office + meeting-minutes mod):

![Layout: Starship (bridge office + meeting-minutes mod), demo data](docs/screenshots/gallery-layout-starship.svg)

Layout: Cyber city (office + CI mod + tasks):

![Layout: Cyber city (office + CI mod + tasks), demo data](docs/screenshots/gallery-layout-cyber-city.svg)

Mod: Agent cards:

![Mod: Agent cards, demo data](docs/screenshots/gallery-mod-agent-cards.svg)

Mod: CI dashboard:

![Mod: CI dashboard, demo data](docs/screenshots/gallery-mod-ci-dashboard.svg)

Mod: Usage dashboard:

![Mod: Usage dashboard, demo data](docs/screenshots/gallery-mod-usage-dashboard.svg)

Mod: Notes:

![Mod: Notes, demo data](docs/screenshots/gallery-mod-notes.svg)

Theme: Catppuccin:

![Theme: Catppuccin, demo data](docs/screenshots/gallery-theme-catppuccin.svg)

Theme: Tokyo Night:

![Theme: Tokyo Night, demo data](docs/screenshots/gallery-theme-tokyo-night.svg)

Theme: Gruvbox:

![Theme: Gruvbox, demo data](docs/screenshots/gallery-theme-gruvbox.svg)



![Layout switcher + office-first layout, demo data](docs/screenshots/layout-switcher.svg)

![Office Bot card, demo data](docs/screenshots/office-card.svg)

![Bot office top-down map, demo data](docs/screenshots/office-gather.svg)

## 🚀 Start in 3 steps (no Bot management)

```sh
# 1. double-click start.bat (Windows) or HerdingCats.desktop (Linux); macOS: sh start.sh
#    first run assembles automatically, then it just opens the browser UI
# 2. pick your job (Frontend/Java/Python/Data/PM/Full team) — setup is automatic
# 3. type what you want in Chinese or English — e.g. 幫我修登入逾時的 bug
herdingcats ask "fix this bug"   # terminal works too, routing is automatic
```

New colleague? Read [QUICKSTART.md](QUICKSTART.md) and [docs/for-colleagues.md](docs/for-colleagues.md) or run
the web onboarding guide. Setup by job: `herdingcats preset list`.
Share a Bot: click **Share** on its card (sanitized preview first) → colleagues drag-drop the file or paste the `HC-BOT-1:` code to create/update it. See [docs/bot-sharing.zh-TW.md](docs/bot-sharing.zh-TW.md). Team setup: `herdingcats share` → one import command.

---

HerdingCats lets every software engineer create, manage, share, and
orchestrate their own persistent AI Bot team: an architect that delegates
to frontend / Python / Java engineers, an independent code reviewer, a
verification engineer, a Jira project manager, a weekly reporter, an
automation bot — **17 built-in Bots and 6 Bot Groups out of the box**,
all defined as plain files (`bot.yaml` + `SOUL.md` + `AGENTS.md`) and
shareable through ordinary Git repositories.

A Bot is a persistent identity, not a permanently running LLM process.
Workers start on demand, tasks and messages are durable, and a Bot can
delegate work to another Bot without you copy-pasting between terminals.

## Features

### 🤖 Bots & Bot Groups
- **17 built-in Bots** — chief of staff （統籌 single entry), assistant, architect, UI/UX designer, frontend /
  Python / Java / Airflow engineers, Jira PM, weekly reporter, code
  reviewer, verification engineer, automation, incident doctor,
  meeting assistant, PR reviewer, cat helper (see [table](#built-in-bots))
- **6 built-in Bot Groups** — engineering, Python/Java full-stack, data
  engineering, project management, design & quality teams
- **Create Bots four ways** — interactive wizard, clone an existing Bot,
  generate from a natural-language description, or import a sanitized
  share pack; no code required
- **Plain-file definitions** — `bot.yaml` + `SOUL.md` + `AGENTS.md` +
  skills/examples, with schema validation and useful error messages
- **✨ Bot creation wizard** — describe the job in plain Chinese
  ("幫我盯 Airflow 失敗") → answer 3-5 big-button questions (skippable)
  → preview card + test-drive an example task → create; or start from a
  template / clone an existing Bot, with duplicate-id suggestions.
  Avatar emoji + color + tone （專業/親切/簡潔/幽默） persist in
  `bot.yaml` and SOUL.md. CLI: `herdingcats bot new "<description>"`.
  See [docs/bot-wizard-home.zh-TW.md](docs/bot-wizard-home.zh-TW.md)
- **🏠 Bot home, four zones** — 🔔 needs you / ▶️ running / ⏳ waiting /
  🗓️ planned on one screen, inline approve/answer/retry/cancel,
  auto-refresh every 5s, plus roster strip, daily suggestions and
  recent completions. CLI: `herdingcats home` / `status`

- **📦 Artifacts library** — every Bot output saved versioned (docs/
  diagrams/API specs/SQL/reports/diffs/test reports): preview, copy,
  download, version diff, restore, hand to another Bot for review:
  `artifact list|show|diff|restore|handoff`
- **🧪 Bot evaluation** — per-Bot test cases (required fields/format/
  no-secret/no-unauthorized-write), local runs, regression warnings,
  cases + last results travel in share packs with 在本機驗證 before update:
  `bot eval add|run|history`
- **💰 Cost center** — weekly quota, per-Bot/model/project usage,
  70/90% alerts, smart-routing suggestions, CSV export; USD only from
  provider-reported cost or your own entered rate, never invented:
  `herdingcats cost`
- **🧭 Chief of Staff** — single entry that delegates to specialists and
  aggregates the morning briefing/needs-you: `ask --chief`, web button,
  or set as the ask default. See
  [docs/artifacts-eval-cost.zh-TW.md](docs/artifacts-eval-cost.zh-TW.md)

### 🐈 Multi-agent collaboration
- **Bot-to-Bot delegation** — a Bot hands a child task to another Bot,
  which activates on demand; the originator can keep working or wait
- **Durable message bus** — direct/group messages, mentions, review
  requests, progress reports, human-approval requests, deduplication
- **Safety limits enforced in code** — delegation depth, cycle
  detection, fan-out caps, duplicate-execution prevention, retries
- **Pi extension bridge** — Bots get tools such as `list_bots`,
  `delegate_task`, `request_review`, `report_progress`, `request_human`
- **@mention handoff** (v0.2) — mention `@code-reviewer` in a group chat,
  message, or Bot reply and that Bot automatically picks up a delegated
  task, under the same depth/cycle/fan-out limits
- **Needs-you inbox** (v0.2) — approvals, questions, and failed tasks in
  one durable queue: `inbox list|approve|reject|answer`, optional
  terminal bell (`HERDINGCATS_BELL=1`)
- **Trust ladder** (v0.3) — propose-only → supervised → autonomous;
  autonomy is earned with approved results, revocable in one command
- **Evidence gate** (v0.3) — code tasks complete only with a diff,
  passing evidence command, or explicit waiver; no evidence, no done
- **Cost guardrail + model routing** (v0.3) — per-task/day token budgets,
  cheap model first with fallback on failure
- **Patrol Bots** (v0.3) — scheduled checks (failed tasks, stale
  worktrees/branches, Jira overdue), silent unless anomaly
- **Local web UI** (v0.3) — `herdingcats open` / double-click desktop shortcut:
  zh-TW browser UI, loopback + token, IME-safe Enter, @mention autocomplete,
  drag/drop/paste attachments, inbox + tasks pages, no Electron
- **Ease of use** (v0.3) — bare `herdingcats` home screen, `ask`
  auto-routing, presets by job, `health`, team-pack `share`/`import-pack`,
  web onboarding guide — colleagues never manage Bots
- **Per-Bot quick sharing** — share one/many Bots or a Group as a
  sanitized `*.herdingcats-bot.json` file or `HC-BOT-1:` code (secret
  scanner + redaction report before export; credentials, env values,
  MCP secrets, personal paths/emails, memory, trust and schedules
  never leave). Import always previews a diff, then creates new
  (auto-rename) or updates existing with backup + rollback

### ⚙️ Execution: Herdr + Pi
- **Interactive workers** — Pi TUI inside a Herdr workspace/pane; jump in
  and continue the conversation yourself at any time
- **Headless workers** — Pi RPC mode (`pi --mode rpc`, strict JSONL) with
  structured events, cancellation, timeouts, and usage reporting
- **Capability-checked, never faked** — `herdingcats doctor` probes Git /
  Herdr / Pi; without Pi, a clearly labeled **DEMO runtime** lets
  you evaluate the full workflow without consuming tokens
- **Reuse your Pi setup** — already configured Pi? The first-run wizard
  detects it (`pi --list-models`, settings defaults, provider names only —
  never credential values) and offers one-click "use existing Pi
  settings" with a grouped model picker; Pi files are never modified in
  this mode. Existing providers (including LiteLLM),
  models, extensions, and skills are inherited; HerdingCats never asks
  you to duplicate credentials, and Bot definitions containing credential
  literals are rejected
- **Autonomous Bot meetings** — give a topic and Bots meet on their own: chair agenda → proposals → critique → revision → vote → decision, streamed live in the meeting room (speaking highlight, proposal cards, vote tally) and around the office meeting table; interject/stop/veto anytime, low-risk decision actions auto-run as tasks, high-risk ones (destructive/cost/external) wait for your approval, minutes are versioned artifacts. Bots can also propose a meeting into your needs-you inbox. See [docs/meetings.zh-TW.md](docs/meetings.zh-TW.md)
- **Team collaboration** — give a Bot group one goal; the coordinator decomposes it onto a shared task board, independent tasks run in parallel, dependent ones wait for handoffs (summary+artifacts+evidence); @bot interjection, pause/reassign, budget/duplicate/file-conflict rails. See [docs/team-collaboration.zh-TW.md](docs/team-collaboration.zh-TW.md)
- **Project binding + triggers** — bind a folder, Bots work there (worktree default); file/Jira/git/schedule/webhook auto-dispatch with cooldown/caps/dry-run
- **Streaming replies + stuck detection** — web chat streams word by
- **MCP tool pool** — every Bot shares MCP server tools (stdio / streamable HTTP / legacy SSE, Claude-Desktop-compatible `mcp.json`, secrets via `$ENV` refs never logged); settings page add/test/enable, per-Bot allowlists (or bot.yaml `mcp_tools`), destructive-looking tools need human approval before a Bot calls them (autonomous trust excepted) — see [docs/mcp.zh-TW.md](docs/mcp.zh-TW.md)
- **Bot growth** — visible/editable Bot memory (SOUL.md/MEMORY.md) learned from tasks + feedback with your confirmation, daily read-only look-around 今日建議 suggestions, and skills mined from continuous conversation (multi-select timeline, capture mode, repeated-pattern suggestions; drafts are test-runnable and mergeable — see docs/skill-mining.zh-TW.md and docs/bot-growth.zh-TW.md)
- **Context management + Goal Mode** — long chats auto-trim, checkpoint (decisions/files/questions/next steps), and rotate segments with handoff so Bots don't get dumb; five labeled memory layers; state an outcome and Bots work to acceptance criteria with budgets, checkpoints, and an evidence report (see docs/context-goal.zh-TW.md)
  word (SSE) with plain-language tool progress, elapsed timer, stop
  button, and reload reattach; a quiet Bot triggers a stuck banner with
  one-click keep-waiting / nudge (Pi steer) / switch Bot with context /
  fast-model rerun / stop — never an auto-kill. Patience level is
  configurable in Web Settings; CLI
  `ask/chat/run --stream` streams too (default on a tty)
- **Company LiteLLM setup wizard** — first run guides you through URL +
  API key + model selection (web UI or `herdingcats setup`); the key is
  stored only in Pi's own `models.json` (0600, backed up), never in
  HerdingCats state, logs, or share packs. See
  [docs/litellm-setup.zh-TW.md](docs/litellm-setup.zh-TW.md)

### 🌿 Worktrees & review (v0.2)
- **Parallel worktrees** — `run <bot> --worktree --repo <path>` gives the
  task its own branch + Git worktree; your main checkout and uncommitted
  changes are never touched, cleanup refuses dirty/unmerged work
- **Review loop** — `review <task>` shows the diff, `--note "path:line …"`
  sends notes back as a follow-up task to the same Bot,
  `--commit-message` drafts a commit message (never auto-commits)

### 📋 Tasks, memory & scheduling
- **Durable tasks** — enforced state machine (queued → running →
  waiting-for-human → verifying → completed/failed), dependencies,
  priorities, idempotency keys, fork/retry/cancel, audit history
- **Persistent memory** — global / project / Bot / group / task scopes
  stored outside LLM history, searchable and exportable
- **Cron scheduling** — timezone-aware (Asia/Taipei built in),
  pause/resume, missed-run and duplicate-execution protection, execution
  history; no LLM needs to stay awake to watch the clock
- **Weekly reports** — generated from HerdingCats tasks + Git evidence,
  in Traditional Chinese or English, distinguishing implemented vs.
  tested vs. verified work

### 🌐 Sharing & integrations
- **Gallery private packs** — share Bots, Groups, mods, layouts, themes
  and spaces as sanitized packs through private GitLab/Azure or local
  folders, with permission/code audit before install
- **Jira Data Center** — read-only client behind Jira triggers and MCP
  tools (JQL polling with baseline dedupe); no direct CLI
- **Usage tracking** — tokens/cost in the cost center when the provider
  reports them; unavailable metrics stay "unavailable", never fabricated

### 🔒 Local-first by design
- **One Go executable, zero dependencies** — no Docker, Kubernetes,
  Redis, PostgreSQL, SaaS, GPU, or Electron; no mandatory central server
- **Works in restricted corporate networks** — install from an internal
  Git mirror; Windows 10/11 and Linux x64
- **Recoverable** — atomic state writes with backup recovery under
  `~/.herdingcats`; tasks, messages, schedules, and memory survive restarts

## How it works

```mermaid
flowchart LR
    You([You]) --> CLI[HerdingCats CLI / Web UI]
    CLI --> Core[Bot · Group · Task · Message Bus<br/>Automation · Memory · Gallery packs]
    Core -->|headless| RPC[Pi RPC worker]
    Core -->|interactive| Herdr[Herdr workspace / pane]
    Herdr --> PiTUI[Pi TUI worker]
    Core -->|SSH| Remote[Remote host<br/>Herdr + Pi]
    Core --> Git[(Private GitLab/Azure<br/>share packs)]
    RPC --> Delegate{Delegate to<br/>another Bot}
    PiTUI --> Delegate
    Delegate --> Core
```

Core concepts stay separate: a **Bot** is a persistent identity, a
**Task** is a durable unit of work, a **Worker** is an execution
instance, a **Session** is a bounded model conversation, a **Workspace**
is an isolated execution environment, and a **Bot Group** is a team of
Bots that can communicate and collaborate.

## Requirements

| Component | Required? | Notes |
|---|---|---|
| HerdingCats binary | ✅ | Single executable, Windows/Linux x64 |
| Git | ✅ | Worktrees, registries, sharing |
| Pi Coding Agent | Recommended | Headless RPC + interactive TUI; DEMO runtime without it |
| Herdr | Recommended | Interactive workers in workspaces/panes |
| SSH | Optional | Remote workers; reuses your existing SSH config |
| Docker / DB / SaaS / GPU | ❌ Never | Local-first by design |

## Quick start

```sh
git clone https://github.com/ytingchou/herdingcats.git
cd herdingcats
./install.sh              # Windows: .\install.ps1

herdingcats init          # installs 17 Bots + 6 Groups into ~/.herdingcats
herdingcats doctor        # capability-check Git / Herdr / Pi / SSH
herdingcats bot list
herdingcats chat assistant "Hello, help me plan my week"
herdingcats run architect "Review this API design"
herdingcats group chat engineering-team "Design a paginated orders API"
```

> No Pi yet? Everything above still runs on the labeled DEMO runtime, so
> you can explore Bots, delegation, tasks, and schedules token-free.

## Examples

Create and share your own Bot:

```sh
herdingcats bot create --from-description "Senior Python engineer specializing in FastAPI"
herdingcats bot clone assistant my-assistant
herdingcats bot export my-assistant my-assistant.zip
herdingcats bot share my-assistant               # sanitized share file/code
herdingcats gallery import <private-pack>        # audited private pack install
```

Delegate between Bots:

```sh
herdingcats run architect "Design the orders API"   # note the task id
herdingcats delegate --from architect --to code-reviewer --task <id> "Review the design"
herdingcats task list
```

Schedule recurring work:

```sh
herdingcats schedule create --cron "0 9 * * 5" --bot weekly-reporter \
  --prompt "Summarize my engineering work this week" --tz Asia/Taipei
herdingcats watch
```

A Bot definition is just files:

```yaml
# bots/backend-engineer/bot.yaml
apiVersion: herdingcats/v1
kind: Bot
metadata:
  id: backend-engineer
  name: Backend Engineer
  version: 1.0.0
spec:
  runtime:
    type: pi
    model: inherit        # reuse your Pi provider/model config
    thinking: medium
  instructions:
    soul: SOUL.md
    rules: AGENTS.md
  skills: [spring-boot, api-design, testing]
  collaboration:
    enabled: true
    maxDelegationDepth: 3
  permissions:
    read: allow
    write: workspace
    gitPush: ask
    externalWrite: ask
```

## Built-in Bots

| Bot | ID | What it does |
|---|---|---|
| General Assistant | `assistant` | Chat, writing, translation, brainstorming, research |
| Software Architect | `architect` | System/API/DB design, ADRs, trade-offs, task decomposition |
| UI/UX Designer | `uiux-designer` | UX, wireframes, design systems, accessibility |
| Frontend Engineer | `frontend-engineer` | React / Next.js / TypeScript / Tailwind |
| Python Engineer | `python-engineer` | FastAPI, SQLAlchemy, async, pytest |
| Java Engineer | `java-engineer` | Spring Boot, JPA, Maven/Gradle, JUnit |
| Airflow Engineer | `airflow-engineer` | DAGs, scheduling, backfills, idempotency |
| Jira Project Manager | `jira-pm` | Jira Data Center: JQL, backlog, sprints, reports |
| Weekly Reporter | `weekly-reporter` | Evidence-based weekly reports (zh-TW / en) |
| Code Reviewer | `code-reviewer` | Independent diff review with severity + evidence |
| Verification Engineer | `verification-engineer` | Test planning, acceptance checks, evidence |
| Automation Bot | `automation` | Natural language → scheduled tasks & reminders |
| 🧭 Chief of Staff | `chief-of-staff` | Single entry: delegates to specialists, morning/needs-you briefing |
| 🐛 Incident Doctor | `incident-doctor` | Log/error root-cause, mitigation, postmortems |
| 📋 Meeting Assistant | `meeting-assistant` | Decisions, action items, open-question tracking |
| 🔄 PR Reviewer | `pr-reviewer` | PR/MR review (Azure Repos/GitLab/GitHub), read-only |
| 🐱 Cat Helper | `cat-helper` | Floating help panel: offline FAQ answers even before AI is connected |

Built-in Groups: `engineering-team`, `python-fullstack-team`,
`java-fullstack-team`, `data-engineering-team`,
`project-management-team`, `design-quality-team`.

## CLI overview

```text
herdingcats init | doctor | version | home | status | open | setup
herdingcats ask "<what you want done>" [--chief]   # auto-routed single entry
herdingcats bot new|list|show|create|clone|validate|export|import|share|remove
herdingcats chat <bot> [message]        herdingcats run <bot> "<task>"
herdingcats group list|show|create|chat
herdingcats team run|board|list|pause|resume|cancel|say|reassign
herdingcats meeting start|list|watch|say|stop
herdingcats delegate --from <bot> --to <bot> --task <id> "<objective>"
herdingcats task list|show|cancel|retry|fork|logs|evidence
herdingcats inbox list|approve|reject|answer
herdingcats trust|patrol   # trust ladder, patrol Bots
herdingcats project add|list|use|pin|note      herdingcats trigger|watch
herdingcats goal|artifact|cost|context|skill   # goals, library, cost, memory, skills
herdingcats mod list|check|enable|disable|remove|install
herdingcats gallery list|install|uninstall|import|export   # offline catalog
herdingcats mcp list|test|tools|call
herdingcats schedule create|list|pause|resume|run|history
herdingcats memory add|search|list|export
herdingcats cost | report weekly | herdr|pi doctor
herdingcats share | import-pack | preset | health | config
```

Most commands support `--json` for automation. Exit codes: `0` ok,
`1` error, `2` usage error.

## Building from source

```sh
git clone https://github.com/ytingchou/herdingcats.git
cd herdingcats
go vet ./... && go test ./...
./scripts/build.sh        # cross-compiles Windows/Linux/macOS (amd64+arm64) into dist/
# dist/ is generated output (gitignored): copies there are refreshed by
# build.sh — edit the repo-root files, never dist/ by hand.
```

Go standard library only — zero external dependencies, so builds work
offline and in restricted corporate environments.

## Documentation

| Topic | Doc |
|---|---|
| Getting started | [docs/getting-started.md](docs/getting-started.md) · [繁中](docs/getting-started.zh-TW.md) |
| Create your first Bot | [docs/create-your-first-bot.md](docs/create-your-first-bot.md) · [繁中](docs/create-your-first-bot.zh-TW.md) |
| Bot configuration | [docs/bot-configuration.md](docs/bot-configuration.md) |
| Bot Groups & communication | [docs/bot-groups.md](docs/bot-groups.md) · [docs/bot-communication.md](docs/bot-communication.md) |
| Share your Bot | [docs/share-your-bot.md](docs/share-your-bot.md) |
| Herdr / Pi integration | [docs/herdr-integration.md](docs/herdr-integration.md) · [docs/pi-integration.md](docs/pi-integration.md) |
| Memory & context | [docs/memory-and-context.md](docs/memory-and-context.md) |
| Automation & weekly reports | [docs/automation.md](docs/automation.md) · [docs/weekly-reporter.md](docs/weekly-reporter.md) |
| Jira Data Center | [docs/jira-data-center.md](docs/jira-data-center.md) |
| Architecture & security | [docs/architecture.md](docs/architecture.md) · [docs/security.md](docs/security.md) |
| Troubleshooting | [docs/troubleshooting.md](docs/troubleshooting.md) |
| v0.2 features | [docs/v0.2-features.md](docs/v0.2-features.md) |
| v0.3 features | [docs/v0.3-features.md](docs/v0.3-features.md) |
| For colleagues | [docs/for-colleagues.md](docs/for-colleagues.md) · [繁中](docs/for-colleagues.zh-TW.md) |
| Bot wizard & home （繁中） | [docs/bot-wizard-home.zh-TW.md](docs/bot-wizard-home.zh-TW.md) |
| Bot growth & skill mining （繁中） | [docs/bot-growth.zh-TW.md](docs/bot-growth.zh-TW.md) · [docs/skill-mining.zh-TW.md](docs/skill-mining.zh-TW.md) |
| Bot sharing （繁中） | [docs/bot-sharing.zh-TW.md](docs/bot-sharing.zh-TW.md) |
| Projects & triggers （繁中） | [docs/projects-triggers.zh-TW.md](docs/projects-triggers.zh-TW.md) |
| Team collaboration & meetings （繁中） | [docs/team-collaboration.zh-TW.md](docs/team-collaboration.zh-TW.md) · [docs/meetings.zh-TW.md](docs/meetings.zh-TW.md) |
| Context & Goal Mode （繁中） | [docs/context-goal.zh-TW.md](docs/context-goal.zh-TW.md) |
| Artifacts / eval / cost （繁中） | [docs/artifacts-eval-cost.zh-TW.md](docs/artifacts-eval-cost.zh-TW.md) |
| MCP tool pool （繁中） | [docs/mcp.zh-TW.md](docs/mcp.zh-TW.md) |
| Layout files & customization （繁中） | [docs/layouts.zh-TW.md](docs/layouts.zh-TW.md) · [docs/customization.zh-TW.md](docs/customization.zh-TW.md) · [docs/ui-redesign.zh-TW.md](docs/ui-redesign.zh-TW.md) · [docs/convergence-review.zh-TW.md](docs/convergence-review.zh-TW.md) · [docs/spaces.zh-TW.md](docs/spaces.zh-TW.md) |
| Mods & offline Gallery （繁中） | [docs/mods-gallery.zh-TW.md](docs/mods-gallery.zh-TW.md) |
| Company LiteLLM setup （繁中） | [docs/litellm-setup.zh-TW.md](docs/litellm-setup.zh-TW.md) |
| Agent skill for coding agents （繁中） | [docs/agent-skill.zh-TW.md](docs/agent-skill.zh-TW.md) |
| Live validation checklist （繁中） | [docs/live-validation.zh-TW.md](docs/live-validation.zh-TW.md) |
| OSS/SAST scanner note （繁中） | [docs/oss-scanner.zh-TW.md](docs/oss-scanner.zh-TW.md) |
| Integration contracts | [docs/integration-contracts.md](docs/integration-contracts.md) |
| Feature ideas (Orca gap analysis) | [docs/feature-ideas-from-orca.md](docs/feature-ideas-from-orca.md) |

## Chat (v0.27.0)

Chat rebuilt on assistant-ui primitives (MIT) with a custom runtime over existing APIs; prebuilt bundle embedded, no npm/CDN at install. Classic UI at `?ui=old`. See docs/assistant-ui-chat.zh-TW.md.

## Speed (v0.26.0)

Tasks are classified simple/medium/complex (length, structure,
code/debug/architecture/multi-step keywords zh+en, attachments):
simple/medium run cheap-model-first, complex runs strong-model-first,
with the decision and reasons shown in chat and task detail. Per-model
latency (first-token + total p50/p95, sample counts) is measured
locally — `herdingcats speed`, `GET /api/speed`, and the speed card in
the cost center; no samples means honestly unavailable, DEMO attempts
are labeled. Injected context is trimmed per section (head/tail
preserved, your objective never trimmed) and cached per
bot+objective+fingerprint (60s TTL). Read-only work runs bounded-
parallel (MCP tool listing, read-only MCP batches, meeting votes);
anything gated stays sequential. A Pi prewarm pool keeps an idle Pi
process per bot/model/workdir (prewarmed on web start,
`HERDINGCATS_PI_POOL=0` disables, never reused after error/cancel,
never across Bots or for temporary chats). First text delta streams
immediately; heavy UI views lazy-load.
Details: [docs/speed.zh-TW.md](docs/speed.zh-TW.md).

## Multimodal + deliverable quality (v0.25.0)

Image attachments show a capability badge (👁️ vision model / 📎
path-only) derived from the `images` column of `pi --list-models` —
unknown stays unknown, never guessed; images go to Pi by path with an
explicit instruction (no invented Pi flags). OCR and audio
transcription are external-tool hooks (`HERDINGCATS_OCR_CMD` /
`HERDINGCATS_TRANSCRIBE_CMD`: path as last arg, bytes on stdin, text
on stdout); unset means honestly unavailable. The composer has a 🎤
voice-input button (browser SpeechRecognition, zh-TW, interim text;
honest fallback where unsupported). Deliverables: structured
JSON/Markdown input generates real report (Markdown/HTML), slides
(PPTX) and spreadsheet (XLSX/CSV) files via stdlib OOXML, stored as
artifacts with preview/download; any artifact exports to
pptx/xlsx/html/md/csv from the UI. CLI:
`herdingcats deliverable create|export|templates`.
Details: [docs/multimodal-deliverables.zh-TW.md](docs/multimodal-deliverables.zh-TW.md).

## Context memory + proactive (v0.24.0)

Structured memory (preferences/projects/people/decisions) is captured
from explicit statements, corrections supersede older facts, and
relevant entries are auto-recalled into prompts. Review/edit/delete in
Settings or `herdingcats memory-structured list|add|delete`; local only.
Proactive follow-through is opt-in with quiet hours: completion notices
in chat, +24h follow-up suggestions, stuck/waiting reminders, and a
morning-briefing proactive section (`herdingcats proactive on|off|scan`).

## Weekly report dashboard (v0.23.0)

During onboarding the weekly reporter Bot asks whether to build a
weekly report dashboard Space from Pi session logs: Sunday-start
weeks, W651 labels (W + year digit + week), last 4 weeks by default,
auto-updated Sundays, local-only and redacted.
CLI: `herdingcats onboarding weekly-dashboard`.

## Project status

**v0.27.0.** Implemented and tested: full CLI, 17 Bots + 6 Groups,
durable tasks/messages, delegation limits, automation triggers,
memory, weekly report, Jira Data Center read-only client (triggers/MCP),
Pi RPC + Herdr adapters (capability-checked, fake-fixture
tested), Pi extension bridge, parallel worktrees, review loop, @mention
handoff, needs-you inbox, trust ladder,
evidence gate, budget guardrail, patrol Bots, company LiteLLM setup,
Bot wizard + home, growth pack, project binding + triggers, streaming +
stuck detection, team collaboration, context management + Goal Mode,
artifacts/eval/cost center, skill mining, MCP tool pool, autonomous Bot
meetings, office scene, agent-editable layout files, and sandboxed mods, Bot Spaces, offline Gallery (46 entries),
Christmas/K-pop themes, convergence, the v0.12 design-system refactor
with a built-in offline Gallery, daily-habit/onboarding/friction+trust
features (morning briefing, role packs, hotkey quick dispatch, share
wall), v0.17.1 validation hardening (lock-safe saves, wall-import
consent, pack-export secret scan), v0.17.2 Windows-script ASCII-only
encoding fix for PowerShell 5.1, and v0.19.0 deeper SAST fix
(runtime-generated fake credentials in tests, byte-coded detection
patterns, stricter guard test; see
[docs/oss-scanner.zh-TW.md](docs/oss-scanner.zh-TW.md) for the
git-history allowlist note) — see [CHANGELOG.md](CHANGELOG.md)).

Honestly partial: remote worker lifecycle/reconnect (herdr SSH),
Pi/OpenCode activity adapters for weekly reports. Live Pi/Herdr integration still needs validation on a
machine where both are installed — HerdingCats reports that instead of
faking it. See [`.agent/STATUS.md`](.agent/STATUS.md) for the full
implemented / partial / not-implemented classification and
[`ROADMAP.md`](ROADMAP.md) for what's next.

## Contributing

Issues and pull requests are welcome. Please read [`AGENTS.md`](AGENTS.md)
first — the short version: never invent Herdr/Pi APIs (verify against the
installed binary or docs), keep the Go stdlib-only rule, never put
credentials in Bot definitions, label demo execution as DEMO, and run
`go vet ./... && go test ./...` before submitting.

## Security

Bot definitions must never contain credentials — validation rejects
credential literals, provider config stays in Pi, secrets are redacted
from logs and reports, and child Bots cannot exceed the original task's authorization. Details in
[docs/security.md](docs/security.md).

## License

License to be decided by the project owner. Until a `LICENSE` file is
added, all rights are reserved by default.

---

<div align="center">

🐱 *HerdingCats — because your Bots were never going to herd themselves.*

</div>




## v0.13 Artifacts / Design

![Artifacts preview](docs/screenshots/artifacts-preview.svg)

![Gallery thumbnails](docs/screenshots/gallery-thumbnails.svg)


## 更新 / Updating

git pull/sync 新版後重跑 install.ps1 / install.sh，自動停舊版、升級、重啟、驗證、失敗退回上一版；資料在 ~/.herdingcats 不受影響。詳見 [docs/updating.zh-TW.md](docs/updating.zh-TW.md)。
