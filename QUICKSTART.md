# 🐱 HerdingCats Quick Start (for colleagues, out of the box)

No terminal, no Go knowledge, no Bot management. **Double-click, type, click.**
Windows and Linux work the same way.

## 3 steps

### 1️⃣ Double-click to open (Windows / Linux, equally easy)

| | Windows | Linux |
|---|---|---|
| Double-click | **`start.bat`** | **`HerdingCats.desktop`** |
| First run | Assembles automatically (~1 minute), then just opens | Same |
| Free Go tool missing | Explains in plain language, asks before installing (winget) — press Enter | Same, via apt/dnf/pacman/zypper/brew — press Enter, password may be needed |
| Double-click does nothing | Read the plain-language message in the black window (it stays open) | Right-click the folder, open a terminal, run `sh start.sh` (no execute permission needed) |

> Linux note: some desktops ask once — right-click the `.desktop` file
> and choose "Allow Launching", then double-click works.
> macOS: run `sh start.sh`.
>
> Already installed? Double-click the desktop shortcut
> "HerdingCats 貓咪團隊" (Windows and Linux; on Linux you can also
> search HerdingCats in the app menu).

**Windows first-run popups (all normal):**
- **SmartScreen "Windows protected your PC"**: the program has no paid
  code-signing certificate yet. Click "More info" → "Run anyway", once.
- **Antivirus warning**: freshly built programs are sometimes flagged.
  If the folder came from a trusted colleague, choose Allow/Keep.
- **PowerShell execution policy**: `start.bat` needs no setting changes.
  Only if you run `install.ps1` yourself and it is blocked, use
  `powershell -ExecutionPolicy Bypass -File .\install.ps1`.
- **ARM64 PCs** (rare laptops): building produces the right version
  automatically; a prebuilt exe from a colleague should be named
  `herdingcats-windows-arm64.exe` (most PCs are amd64).

### 2️⃣ Your browser opens the Bot team UI
First run shows a welcome card:
0. Connect AI (either way): **if Pi is already configured on this computer**, the welcome card offers "✅ 使用現有的 Pi 設定（推薦）" — one click, no key entry, your Pi files are not modified. Otherwise click "🔌 設定公司 AI 連線" and enter your company LiteLLM URL + API key, pick a model (~1 minute; ask IT for URL/key; the key stays on this computer only).
1. Pick your job (Frontend / Java / Python / Data / PM / Full team) — setup is automatic.
2. Click an example (fix a bug, weekly report, check Jira…), or type what you want.
3. Press Send. Chinese input is IME-safe: Enter while composing never sends early.

> Browser didn't open? Copy the `http://127.0.0.1:…` link printed in
> the window into your browser. On an SSH Linux host, the window shows
> how to forward the link to your own computer's browser.

### Watch progress live — and get help if a Bot gets stuck
Replies **stream in word by word** with plain progress ("📖 reading files…",
"⚙️ running a command…") and an elapsed timer. Hit **🛑 Stop** anytime;
refreshing the page reattaches to the running job.
If a Bot goes quiet too long, a banner offers one-click actions:
**keep waiting / 👉 nudge it / 🔀 switch Bot (context carries over) /
⚡ rerun on the fast model / stop**. It never kills a Bot on its own.
Tune how soon it reminds you in Settings → patience (fast / normal / patient).

### 3️⃣ Approve with one click when asked
When a Bot needs approval or an answer, "🔔 需要你" appears — click ✅ / ✖ / 💬.
Everything else (patrols, budget guardrail, retries, memory) is automatic.

## Troubleshooting

| Problem | Fix |
|---|---|
| Double-click does nothing (Windows) | Read the plain-language message in the black window; screenshot it for whoever gave you the folder |
| Double-click does nothing (Linux) | Right-click the `.desktop` file → "Allow Launching", or run `sh start.sh` |
| Go is missing | Press Enter to auto-install; if the corporate network blocks it, ask a colleague for a prebuilt binary in this folder |
| Browser didn't open | Copy the printed `http://127.0.0.1:…` link into your browser (Linux may already have copied it) |
| SmartScreen blocks it | "More info" → "Run anyway", once |
| "練習模式 (DEMO)" banner | Pi isn't installed yet, so Bots only demo the flow. Ask a colleague to install Pi, then reopen |
| Can I close the black window? | It means the team is running; closing stops it. Tasks and memory persist for next time |

## FAQ
- **Do I need commands?** No. Terminal fans can use `herdingcats ask "…"` instead.
- **Will Bots wreck my files?** Code tasks run in isolated worktrees; important actions need your approval.
- **Where is my data?** Locally, in `~/.herdingcats`.
- **Share with colleagues?** Give them the folder: Windows double-clicks `start.bat`, Linux double-clicks `HerdingCats.desktop`.

More: [docs/for-colleagues.md](docs/for-colleagues.md) · [繁體中文](QUICKSTART.zh-TW.md)

**Project binding + triggers**: bind a folder (`herdingcats project add <path>` or the web 📁 tab) and Bots work there automatically (worktree by default for code changes, conventions injected). Triggers (file/schedule/Jira/git/webhook) dispatch Bots automatically with cooldown, daily caps, dry-run and loop protection; they run while the web UI or `herdingcats watch` is open. See [docs/projects-triggers.zh-TW.md](docs/projects-triggers.zh-TW.md).

## ✨ Create your own Bot + 🏠 home four zones

- Click "✨ 建立新 Bot" (Create Bot) on the home page: describe the job
  in plain Chinese (or tap an example), answer a few big-button
  questions (skippable), preview the card, test-drive, done. Templates
  and cloning work too. CLI: `herdingcats bot new "幫我盯 Airflow 失敗"`.
- The home page shows four zones at a glance: 🔔 needs you (approve /
  answer inline), ▶️ running, ⏳ waiting, 🗓️ planned (schedules /
  patrols / triggers, disabled until you enable them), refreshed every
  5 seconds. CLI: `herdingcats home`.

## Bots that learn

- The 👥 團隊協作 (Team) tab: give a Bot group one goal — they split it onto a shared task board, work in parallel, hand off to each other; @ a Bot anytime to adjust.
- Home shows 今日建議 (daily suggestions): Bots look around read-only and propose; nothing runs until you approve.
- After a task, tap 👍/👎 or 🎓 存成技能 (save as skill) to reuse the approach.
- Each Bot card has 🧠 個性與記憶 (personality & memory): view/edit what it remembers.

## 🎯 Goal Mode & conversation memory

- Long chats are managed automatically (meter in chat header, handoff summaries, segment rotation) — you always talk to the same Bot.
- Big outcomes: 🎯 Goals tab — state the result, confirm criteria/plan, Bots work to an evidence-backed acceptance report. See docs/context-goal.zh-TW.md

## 📦 Artifacts, 🧪 evaluation, 💰 cost, 🧭 Chief of Staff

- 📦 成果庫 tab: Bot outputs saved versioned — preview/copy/download/diff/restore, or hand to another Bot for review.
- 🧪 評測 on a Bot card runs its test cases; import preview offers 在本機驗證 (verify locally) before updating.
- 💰 成本中心 tab: weekly quota, per-Bot/model usage, 70/90% alerts; USD never invented.
- 🧭 交給統籌分派 on the home page: one entry point that delegates and briefs you. See docs/artifacts-eval-cost.zh-TW.md
