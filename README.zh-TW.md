# HerdingCats

**管一群自主 AI Bot 就像趕貓。現在你有工具了。**

你自己的 AI Bot 團隊，local-first、Git-native — 以 Herdr + Pi Coding Agent 打造。

HerdingCats 讓每位工程師建立、管理、分享與協調自己的持久 AI Bot：會把工作
委派給前端／Python／Java 工程師的架構師、獨立的 code reviewer、驗證
工程師、Jira 專案經理、週報 Bot、自動化 Bot — 內建 12 個 Bot 與 6 個
Bot 群組，全部是可自訂的純檔案（`bot.yaml` + `SOUL.md` + `AGENTS.md`），
可透過一般 Git repo 分享。

- **Local-first、輕量：** 單一 Go 執行檔，不需要 Docker／Kubernetes／
  Redis／PostgreSQL／SaaS／GPU／Electron；可在受限的企業網路與內部
  Git mirror 使用。
- **真實整合、誠實回報：** 互動 worker 在 Herdr 內跑 Pi TUI；headless
  worker 用 Pi RPC（`pi --mode rpc`，JSONL）。`herdingcats doctor` 會實際
  檢查 Git／Herdr／Pi／SSH，絕不假裝成功 — 沒有 Pi 時使用明確標示的
  DEMO runtime，可完整體驗流程而不消耗 token。
- **一切持久化：** 任務、Bot 間訊息、排程、記憶與稽核紀錄都存在
  `~/.herdingcats`，重開機不遺失。
- **安全委派：** 深度、循環、fan-out 與重複委派限制由程式強制執行，
  不只是 prompt。Bot 定義禁止嵌入憑證；模型 provider 設定直接沿用 Pi。

## 快速開始

```sh
git clone <repository-url> && cd herdingcats
./install.sh            # Windows: .\install.ps1
herdingcats init            # 安裝 12 個 Bot + 6 個群組到 ~/.herdingcats
herdingcats doctor          # 檢查 Git / Herdr / Pi / SSH
herdingcats bot list
herdingcats chat assistant "你好，幫我規劃這週工作"
herdingcats group chat engineering-team "設計一個分頁訂單 API"
```

## 建立與分享自己的 Bot

```sh
herdingcats bot create --from-description "專精 FastAPI 的資深 Python 工程師"
herdingcats bot clone assistant my-assistant
herdingcats bot export my-assistant my-assistant.zip
herdingcats registry add team ~/team-bots        # 或 Git URL
herdingcats bot install team/backend-engineer
```

文件：[docs/getting-started.zh-TW.md](docs/getting-started.zh-TW.md) ·
[docs/create-your-first-bot.zh-TW.md](docs/create-your-first-bot.zh-TW.md)
