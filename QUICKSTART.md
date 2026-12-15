# 🐱 HerdingCats Quick Start (for colleagues, out of the box)

No terminal, no Go knowledge, no Bot management. **Double-click, type, click.**

## 3 steps

### 1️⃣ Double-click `start.bat`
Open the HerdingCats folder and double-click **`start.bat`** (Windows).
- First run assembles the program automatically (~1 minute); after that it just opens.
- If the free Go tool is missing, it explains in plain language and asks before installing — press Enter to accept.
- Linux / macOS: run `./start.sh`.

> Already installed? Double-click the desktop shortcut "HerdingCats 貓咪團隊".

### 2️⃣ Your browser opens the Bot team UI
First run shows a welcome card:
1. Pick your job (Frontend / Java / Python / Data / PM / Full team) — setup is automatic.
2. Click an example (fix a bug, weekly report, check Jira…), or type what you want.
3. Press Send. Chinese input is IME-safe: Enter while composing never sends early.

### 3️⃣ Approve with one click when asked
When a Bot needs approval or an answer, "🔔 需要你" appears — click ✅ / ✖ / 💬.
Everything else (patrols, budget guardrail, retries, memory) is automatic.

## Troubleshooting

| Problem | Fix |
|---|---|
| Double-click does nothing | Read the plain-language message in the black window (it stays open); screenshot it for whoever gave you the folder |
| Go is missing | Press Enter to auto-install; if the corporate network blocks it, ask a colleague for a prebuilt `herdingcats.exe` in this folder, then double-click again |
| Browser didn't open | Copy the `http://127.0.0.1:…` link from the black window into your browser |
| "練習模式 (DEMO)" banner | Pi isn't installed yet, so Bots only demo the flow. Ask a colleague to install Pi, then reopen |
| Can I close the black window? | It means the team is running; closing stops it. Tasks and memory persist for next time |

## FAQ
- **Do I need commands?** No. Terminal fans can use `herdingcats ask "…"` instead.
- **Will Bots wreck my files?** Code tasks run in isolated worktrees; important actions need your approval.
- **Where is my data?** Locally, in `~/.herdingcats`.
- **Share with colleagues?** Give them the folder and tell them to double-click `start.bat`.

More: [docs/for-colleagues.md](docs/for-colleagues.md) · [繁體中文](QUICKSTART.zh-TW.md)
