# HerdingCats for colleagues — 2-minute start

You don't need to manage Bots. You just ask.

## Easiest: double-click (Windows and Linux alike)

Windows: double-click `start.bat`. Linux: double-click
`HerdingCats.desktop` (first time may need right-click → "Allow
Launching"; or run `sh start.sh`, no execute permission needed).
First run assembles automatically; if Go is missing it asks in plain
language before installing (winget on Windows,
apt/dnf/pacman/zypper/brew on Linux).

Install creates a **HerdingCats 貓咪團隊** desktop shortcut.
Double-click it and a Traditional-Chinese web UI opens in your browser:
one big input box — type in Chinese what you want help with. Click
example chips or Bot cards, drag/drop or paste files and images,
type @ to hand off to a Bot. Enter never sends while you're composing
Chinese characters (Shift+Enter for newline).

Prefer terminal? `herdingcats open` opens the same UI; bare
`herdingcats` opens the web UI on Windows, friendly home elsewhere.

## 3 steps (terminal)

```sh
# 1. Install (clone the repo and build with Go; no release published yet)
git clone https://github.com/ytingchou/herdingcats.git && cd herdingcats
./install.sh            # Windows: .\install.ps1

# 2. Open it — auto-setup, friendly home screen
herdingcats

# 3. Ask for anything — routing is automatic
herdingcats ask "fix this bug: login times out"
herdingcats ask "overdue Jira issues?"
herdingcats ask "weekly report"
```

## ✨ Create your own Bot

Click "✨ 建立新 Bot" on the home page and describe the job in plain
Chinese (e.g. "幫我盯 Airflow 失敗"), answer a few big-button
questions (skippable), preview, test-drive, create — no code needed.
The home four zones (🔔 needs you / ▶️ running / ⏳ waiting /
🗓️ planned) show the whole team at a glance with inline actions.
See [bot-wizard-home.zh-TW.md](bot-wizard-home.zh-TW.md).

## Good to know

- `herdingcats health` — is everything OK? Does anything need me?
- `herdingcats preset list` — one-command setup by job (frontend-dev,
  java-dev, data, pm…): `herdingcats preset use pm`
- `herdingcats inbox list` — decisions waiting for you, in one place.
  Bots batch non-urgent stuff here instead of interrupting you.
- In a Git repo, code tasks automatically run in an isolated worktree;
  your checkout is never touched. `herdingcats review <task>` shows diffs.
- No Pi installed? DEMO mode still shows the full workflow, no tokens.
- First run: connect AI either way — if Pi is already configured on this computer, one-click "use existing Pi settings" (recommended; no key entry, Pi files untouched); otherwise complete the company LiteLLM wizard (URL + API key + model; see [litellm-setup.zh-TW.md](litellm-setup.zh-TW.md)). The key stays on this computer only. Switch source or model anytime in Settings.
- A colleague shared a team pack? One command:
  `herdingcats import-pack <pack>` then `herdingcats`.
- A colleague shared a Bot? Click "📥 匯入 Bot" (Import Bot) on the home
  page, drag-drop the file or paste the share code, preview the diff,
  then create new or update existing (backed up first, rollback ready).
  Share yours the same way: **Share** on the Bot card — a sanitization
  preview removes keys/passwords/personal data before anything leaves.
- Replies stream live (word by word, plain progress, elapsed timer),
  stop anytime; if a Bot goes quiet too long you get a stuck banner
  with one-click keep-waiting / nudge / switch Bot (context carries) /
  fast-model rerun / stop — never an auto-kill. Patience level in web
  Settings or `herdingcats patience fast|normal|patient`. CLI
  `ask/chat/run --stream` streams too (default on a tty).
- `herdingcats tour` — 2-minute guided tour.

Defaults are already on: patrol checks, budget guardrail, auto-retry,
supervised trust. Nothing to configure unless you want to.

**Project binding + triggers**: bind a folder (`herdingcats project add <path>` or the web 📁 tab) and Bots work there automatically (worktree by default for code changes, conventions injected). Triggers (file/schedule/Jira/git/webhook) dispatch Bots automatically with cooldown, daily caps, dry-run and loop protection; they run while the web UI or `herdingcats watch` is open. See [docs/projects-triggers.zh-TW.md](docs/projects-triggers.zh-TW.md).

## 🎯 Goal Mode & conversation memory

State the outcome (🎯 Goals tab): Bots draft acceptance criteria and a plan for your confirmation, only interrupt for decisions/over-budget, and finish with a criterion-by-criterion evidence report. Long chats stay sharp via automatic handoff summaries and segment rotation. See docs/context-goal.zh-TW.md

## 📦 Artifacts, 🧪 evaluation, 💰 cost, 🧭 Chief of Staff

Bot outputs live in the 📦 成果庫 tab, versioned: preview, diff, restore,
or hand to another Bot. 🧪 評測 on a Bot card verifies quality; verify an
imported Bot locally before updating. 💰 成本中心 shows weekly quota and
per-Bot usage (USD never invented). 🧭 交給統籌分派 is the single entry
point that delegates and briefs you. See artifacts-eval-cost.zh-TW.md.
