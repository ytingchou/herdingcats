# HerdingCats

**Herding autonomous AI Bots is like herding cats. Now you have a tool for it.**

Your own AI Bot team, local-first and Git-native — built on Herdr + Pi Coding Agent.

HerdingCats lets every software engineer create, manage, share, and orchestrate
persistent AI Bots: an architect that delegates to frontend/python/java
engineers, an independent code reviewer, a verification engineer, a Jira
project manager, a weekly reporter, an automation bot — 12 built-in Bots
and 6 Bot Groups out of the box, all customizable as plain files
(`bot.yaml` + `SOUL.md` + `AGENTS.md`) and shareable through ordinary Git
repositories.

- **Local-first, lightweight:** one Go executable, no Docker/Kubernetes/
  Redis/PostgreSQL/SaaS, no GPU, no Electron. Works in restricted corporate
  networks and from an internal Git mirror.
- **Real integrations, honestly reported:** interactive workers run Pi TUI
  inside Herdr; headless workers use Pi RPC (`pi --mode rpc`, JSONL).
  `herdingcats doctor` capability-checks Git/Herdr/Pi/SSH and never fakes
  success — without Pi, a clearly labeled DEMO runtime lets you evaluate
  the full workflow without consuming tokens.
- **Durable everything:** tasks, bot-to-bot messages, schedules, memory,
  and audit history persist across restarts (`~/.herdingcats`).
- **Safe delegation:** depth, cycle, fan-out, and duplicate limits are
  enforced in code, not just prompts. Credentials are rejected in Bot
  definitions; provider config is reused from Pi, never duplicated.

## Quick start

```sh
git clone <repository-url> && cd herdingcats
./install.sh            # Windows: .\install.ps1
herdingcats init            # installs 12 Bots + 6 Groups into ~/.herdingcats
herdingcats doctor          # check Git / Herdr / Pi / SSH
herdingcats bot list
herdingcats chat assistant "Hello, help me plan my week"
herdingcats run architect "Review this API design"
herdingcats group chat engineering-team "Design a paginated orders API"
```

## Create and share your own Bot

```sh
herdingcats bot create --from-description "Senior Python engineer specializing in FastAPI"
herdingcats bot clone assistant my-assistant
herdingcats bot export my-assistant my-assistant.zip
herdingcats registry add team ~/team-bots        # or a Git URL
herdingcats registry search python
herdingcats bot install team/backend-engineer
```

## Delegate between Bots

```sh
herdingcats run architect "Design the orders API"          # note the task id
herdingcats delegate --from architect --to code-reviewer --task <id> "Review the design"
herdingcats task list
```

## Schedule recurring work

```sh
herdingcats schedule create --cron "0 9 * * 5" --bot weekly-reporter \
  --prompt "Summarize my engineering work this week" --tz Asia/Taipei
herdingcats daemon
```

## Documentation

Start with [docs/getting-started.md](docs/getting-started.md) and
[docs/create-your-first-bot.md](docs/create-your-first-bot.md).
繁體中文：[README.zh-TW.md](README.zh-TW.md) ·
[docs/getting-started.zh-TW.md](docs/getting-started.zh-TW.md)

## Status

v0.1.0 vertical slice: CLI, 12 Bots, 6 Groups, durable tasks/messages,
delegation limits, scheduler, Git registry, SSH host management, memory,
weekly report, Jira Data Center read-only client, Pi RPC + Herdr adapters
(capability-checked). See `.agent/STATUS.md` for the honest
implemented / partial / not-implemented classification, and
`docs/integration-contracts.md` for verified Herdr/Pi interfaces.
