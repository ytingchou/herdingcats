<div align="center">

# 🐱 HerdingCats

**管一群自主 AI Bot 就像趕貓。現在你有工具了。**

你自己的 AI Bot 團隊 — local-first、Git-native，
以 [Herdr](https://github.com/herdrdev/herdr) + Pi Coding Agent 打造。

[![Go](https://img.shields.io/badge/Go-stdlib--only-00ADD8?logo=go&logoColor=white)](#從原始碼建置)
[![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20Linux-blue)](#系統需求)
[![Status](https://img.shields.io/badge/status-v0.27.1-orange)](#專案狀態)
[![Dependencies](https://img.shields.io/badge/dependencies-zero-brightgreen)](#主要功能)

[English](README.md) · [繁體中文](README.zh-TW.md) ·
[⚡ 快速上手 QUICKSTART](QUICKSTART.zh-TW.md) ·
[建立你的第一個 Bot](docs/create-your-first-bot.zh-TW.md) ·
[文件](#文件)

</div>

---

> **收斂（v0.11）**：導覽第一層只剩首頁/對話/需要你/空間/Gallery，進階收合；技能建立統一技能工坊、外觀統一 Gallery 商店、預算＋LiteLLM 用量併入成本中心、觸發器/排程/巡邏/今日建議統一自動化（自動遷移）。已移除 CLI（v0.11 deprecated、現在打了會給遷移提示並拒絕）：tour、tui、daemon/start/stop、registry、host、jira、interrupt/stack、race、evidence、patience、usage、budget。舊 state 紀錄保留不刪。見 `docs/convergence-review.zh-TW.md`。

## 🖥️ Web 介面

雙擊開啟就是這個介面，不用終端機。左側邊欄切換專案與功能、看 Bot 團隊誰在忙；
主頁用中文打一句話派工，下方四區一眼掌握：需要你決定、進行中、等待中、已規劃。
⌘K 搜尋 Bot／專案／技能／任務，深色淺色跟隨系統也可手動切換。

![HerdingCats assistant-ui 對話介面（示範資料）](docs/screenshots/assistant-ui-chat.svg)

![經典介面主頁（淺色，示範資料）](docs/screenshots/home-light.svg)

![HerdingCats Web 主頁（深色，示範資料）](docs/screenshots/home-dark.svg)

- **新手上手（v0.16）**：歡迎卡一鍵「30 秒第一個成果」（DEMO 本機示範、不用設定先看成果），職務範本包 PM／工程師／QA／主管預覽→一鍵套用→可復原（團隊＋版面＋範例任務），再引導連 LiteLLM／沿用 Pi。詳見 [docs/onboarding.zh-TW.md](docs/onboarding.zh-TW.md)
- **降低摩擦＋信任（v0.17）**：全域熱鍵快速派工（Ctrl+Shift+D；Windows 自動註冊、Linux/macOS 綁桌面快速鍵）、拖檔案到 Bot 身上預覽派工、錯誤白話翻譯＋一鍵修復、Bot 成長週報、私有分享牆（評分只存本機）。詳見 [docs/friction-trust.zh-TW.md](docs/friction-trust.zh-TW.md)
- **晨報/下班交接（v0.15）**：每天第一次打開自動顯示晨報（昨日/夜間成果、需要你、排程結果、今日建議一頁看完）；下班一鍵交接夜間佇列，Bot 繼續跑（電腦需開著，睡眠/關機停佇列下次續跑）；小工具視窗快速派工、開機自動啟動。詳見 [docs/daily-habit.zh-TW.md](docs/daily-habit.zh-TW.md)
- **需要你**：所有要你核准/回答的事集中分診，鍵盤 j/k 選、a 核准、r 拒絕
- **對話**：串流回覆、白話工具進度、附件拖放、注音組字不誤送
- **Bot 自主會議** — 給一個議題，Bot 自己開會：主席議程 → 提案 → 批判 → 修訂 → 投票 → 決策，會議室即時觀看（發言高亮、提案卡、票數），辦公室場景圍會議桌；隨時插話/停止/否決，低風險行動自動建任務執行、高風險（刪除/花費/對外）先進「需要你」核准，會議紀錄存成果庫（版本化）。Bot 也能提議開會進你的收件匣等核准，詳見 [docs/meetings.zh-TW.md](docs/meetings.zh-TW.md)
- **團隊協作**：共享任務板平行分工，隨時 @Bot 插話
- **成果庫／成本中心**：版本化成果、每週額度與用量
- **🐱 貓咪小幫手**：右下角浮動貓咪，任何使用問題隨叫隨到；還沒連 AI 也能用內建常見問題回答

![貓咪小幫手面板（示範資料）](docs/screenshots/cat-helper.svg)

### 風格包（一句 prompt 切換）

「使用 Muse 風格」暖紙柔和卡片：

![Muse 風格](docs/screenshots/style-muse.svg)

「使用 Grok Bot 風格」深黑高對比：

![Grok Bot 風格](docs/screenshots/style-grok.svg)

「使用 Orca 風格」團隊板鮮明、密度高：

![Orca 風格](docs/screenshots/style-orca.svg)

「使用 herdr app 風格」終端窗格、等寬字：

![herdr app 風格](docs/screenshots/style-herdr.svg)

（受啟發的原創配色與版面，無第三方素材或商標；截圖為示範資料。）

給 coding agent 的專案 Skill 在 `skills/herdingcats/SKILL.md`（Pi 用 `.pi/skills/`），安裝方式見 [docs/agent-skill.zh-TW.md](docs/agent-skill.zh-TW.md)。


## 🎨 一句話換版面＋🏢 辦公室場景

首頁打一句 prompt（「深海夜晚、卡片大一點、辦公室場景」）整個版面
立刻變；預設畫廊有貓咪咖啡館、太空站、春日手帳、報紙編輯室、
遊戲任務板，還有風格包：一句「使用 Muse 風格」「使用 Grok Bot 風格」
「使用 Orca 風格」「使用 herdr app 風格」整站換裝（受啟發的原創配色，
無第三方素材）。辦公室是 Gather Town 風俯視地圖：17 位 Bot 在地圖上
走動，忙碌回座位打字、閒置去休息區、需要你舉手、開會走進會議室
圍桌發言，可拖曳平移/滾輪縮放。主題可存檔、匯出 mod 包分享。
詳見 [docs/customization.zh-TW.md](docs/customization.zh-TW.md)。

主畫面排版另外是**版面檔案**：`~/.herdingcats/layouts/*.json` 窗格樹
（內建 classic／office-first／board／chat-focus／retro98），右上角
「🧩 版面」或 `Ctrl+Shift+L` 切換，改檔存檔 hot-reload，coding agent
也能直接寫新版面（同資料夾附 README 指南），寫壞自動退回經典不白畫面。
辦公室閒置 Bot 會打瞌睡、喝咖啡、看書、閒聊；點 Bot 開卡片（需要你
可直接核准），拖 Bot 換座位會存起來。詳見
[docs/layouts.zh-TW.md](docs/layouts.zh-TW.md)。

**Bot 空間**：左側邊欄「🪟 空間」一句話建立互動小 app（Sprint 看板/
會議追蹤/專案儀表板/資料探索器），資料表持久化，人和 Bot 都能讀寫，
Bot 可持續更新；成果庫「一鍵變空間」、版面區塊 `space:<id>`、版本還原、
pack 私有分享。沙箱同 mod：不能連網/讀檔，權限宣告 server 強制。
詳見 [docs/spaces.zh-TW.md](docs/spaces.zh-TW.md)。

![Bot 空間（示範資料）](docs/screenshots/spaces.svg)

**Gallery＋沙箱 mod**：左側邊欄「🛍️ Gallery」內建離線目錄 46 個
（版面×12、mod×14、主題×16、空間×4，含辦公室/看板/聊天頻道/任務控制/牧場、
Bot 卡片/CI 儀表/Git 面板/筆記/時鐘/CPU-RAM/番茄鐘/LiteLLM 用量、
catppuccin/tokyo-night 等色系），
一鍵安裝不用連外網/GitHub，公司 VM 離線也能用。Mod 跑在沙箱 iframe
（不能連網/讀檔/執行程式），只能用你核准的權限橋；匯出 pack commit
到公司私有 GitLab/Azure，同事貼私有網址匯入（先審查權限再安裝）。
詳見 [docs/mods-gallery.zh-TW.md](docs/mods-gallery.zh-TW.md)。
LiteLLM 用量 mod 用既有連線抓本週花費，週預算預設 US$500/人，
在成本中心可改；抓不到誠實顯示，不編數字。

![Gallery 新 mod：時鐘/CPU-RAM/番茄鐘/LiteLLM 用量（示範資料）](docs/screenshots/gallery-mods-v010.svg)

**節慶與舞台風格**：首頁打「聖誕節風格」下雪（大雪/小雪調密度）、
聖誕老人爬側邊欄牆揮手、麋鹿巴卡片邊緣、辦公室聖誕樹彩燈禮物、
Bot 聖誕帽、拐杖糖按鈕、貓咪小幫手麋鹿角；打「K-pop neon 風格」
粉紫青霓虹舞台、應援棒粒子、小卡卡片、辦公室聚光燈。Gallery 有對應
版面+主題；減少動態/「不要動畫」可關。

![聖誕節慶首頁（示範資料）](docs/screenshots/christmas.svg)

![K-pop Neon 舞台（示範資料）](docs/screenshots/kpop-neon.svg)

![Gallery 離線目錄（示範資料）](docs/screenshots/gallery.svg)

![沙箱 mod 面板（示範資料）](docs/screenshots/mod-panel.svg)

#### Gallery 安裝後長這樣

以下都是從內建 Gallery 一鍵安裝後實際套用的畫面（示範資料）。

版面：看板（團隊任務板＋需要你＋任務）：

![版面：看板（團隊任務板＋需要你＋任務）（示範資料）](docs/screenshots/gallery-layout-board.svg)

版面：聊天頻道（對話＋Bot 卡片 mod＋需要你）：

![版面：聊天頻道（對話＋Bot 卡片 mod＋需要你）（示範資料）](docs/screenshots/gallery-layout-chat.svg)

版面：任務控制（辦公室＋用量 mod＋成本中心）：

![版面：任務控制（辦公室＋用量 mod＋成本中心）（示範資料）](docs/screenshots/gallery-layout-mission.svg)

版面：牧場（辦公室地圖＋首頁四區）：

![版面：牧場（辦公室地圖＋首頁四區）（示範資料）](docs/screenshots/gallery-layout-pasture.svg)

版面：復古 98（懷舊視窗＋時鐘 mod）：

![版面：復古 98（懷舊視窗＋時鐘 mod）（示範資料）](docs/screenshots/gallery-layout-retro98.svg)

版面：太空站（艦橋辦公室＋會議紀錄 mod）：

![版面：太空站（艦橋辦公室＋會議紀錄 mod）（示範資料）](docs/screenshots/gallery-layout-starship.svg)

版面：賽博城市（辦公室＋CI mod＋任務）：

![版面：賽博城市（辦公室＋CI mod＋任務）（示範資料）](docs/screenshots/gallery-layout-cyber-city.svg)

Mod：Bot 卡片：

![Mod：Bot 卡片（示範資料）](docs/screenshots/gallery-mod-agent-cards.svg)

Mod：CI 儀表：

![Mod：CI 儀表（示範資料）](docs/screenshots/gallery-mod-ci-dashboard.svg)

Mod：用量儀表：

![Mod：用量儀表（示範資料）](docs/screenshots/gallery-mod-usage-dashboard.svg)

Mod：筆記：

![Mod：筆記（示範資料）](docs/screenshots/gallery-mod-notes.svg)

主題：Catppuccin：

![主題：Catppuccin（示範資料）](docs/screenshots/gallery-theme-catppuccin.svg)

主題：Tokyo Night：

![主題：Tokyo Night（示範資料）](docs/screenshots/gallery-theme-tokyo-night.svg)

主題：Gruvbox：

![主題：Gruvbox（示範資料）](docs/screenshots/gallery-theme-gruvbox.svg)



![版面選單與 office-first 版面（示範資料）](docs/screenshots/layout-switcher.svg)

![辦公室 Bot 卡片（示範資料）](docs/screenshots/office-card.svg)

![Bot 辦公室俯視地圖（示範資料）](docs/screenshots/office-gather.svg)

![預設畫廊](docs/screenshots/preset-gallery.svg)

## 🚀 三步驟開始（不用管 Bot）

```sh
# 1. 雙擊資料夾裡的 start.bat（Windows）或 HerdingCats.desktop（Linux）；macOS: sh start.sh
#    第一次會自動組裝，之後雙擊就開瀏覽器介面，不用終端機
# 2. 點你的工作（前端/Java/Python/資料/PM/全團隊），團隊自動設定
# 3. 用中文打你想請 Bot 幫忙的事，例如：幫我修登入逾時的 bug
herdingcats ask "修這個 bug"   # 終端機也可以，自動派工
```

新同事先看 [QUICKSTART.zh-TW.md](QUICKSTART.zh-TW.md) 與 [docs/for-colleagues.zh-TW.md](docs/for-colleagues.zh-TW.md)
或開 Web 新手引導。依工作一鍵設定：`herdingcats preset list`。
分享 Bot：點卡片「分享」（先去敏預覽）→ 同事拖放檔案或貼上 `HC-BOT-1:` 分享碼即可建立/更新，見 [docs/bot-sharing.zh-TW.md](docs/bot-sharing.zh-TW.md)。分享整個設定：`herdingcats share`，同事一句 import 就好。

HerdingCats 讓每位工程師建立、管理、分享與協調自己的持久 AI Bot 團隊：
會把工作委派給前端／Python／Java 工程師的架構師、獨立的 code reviewer、
驗證工程師、Jira 專案經理、週報 Bot、自動化 Bot、統籌、事故醫生、
會議助理、PR Reviewer — **內建 17 個 Bot 與
6 個 Bot 群組**，全部以純檔案定義（`bot.yaml` + `SOUL.md` + `AGENTS.md`），
可透過一般 Git repo 分享。

Bot 是持久的身分，不是常駐的 LLM 程序。Worker 需要時才啟動、任務與訊息
都持久保存，Bot 之間可以直接委派工作，不用你在終端機之間複製貼上。

## 主要功能

### 🤖 Bot 與 Bot 群組
- **17 個內建 Bot** — 統籌 Chief of Staff、通用助理、架構師、UI/UX 設計師、
  前端／Python／Java／Airflow 工程師、Jira PM、週報、code reviewer、
  驗證工程師、自動化、事故醫生、會議助理、PR Reviewer、貓咪小幫手（見[下表](#內建-bot)）
- **6 個內建 Bot 群組** — 工程團隊、Python/Java 全端、資料工程、
  專案管理、設計與品質團隊
- **四種建立方式** — 互動精靈、clone 現有 Bot、用自然語言描述生成、
  匯入去敏分享包；不用寫程式
- **純檔案定義** — `bot.yaml` + `SOUL.md` + `AGENTS.md` + skills／範例，
  含 schema 驗證與清楚的錯誤訊息
- **✨ 建立 Bot 精靈** — 用中文描述工作（「幫我盯 Airflow 失敗」）→
  回答 3–5 個大按鈕問題（可跳過）→ 預覽卡片、試跑範例任務 → 建立；
  也能從範本／複製現有 Bot 開始，代號重複會建議新代號。頭像 emoji＋
  底色＋語氣（專業／親切／簡潔／幽默）存在 `bot.yaml` 並寫進 SOUL。
  CLI：`herdingcats bot new "用中文描述工作"`。詳見
  [docs/bot-wizard-home.zh-TW.md](docs/bot-wizard-home.zh-TW.md)
- **🏠 Bot 首頁四區** — 🔔 需要你決定／▶️ 進行中／⏳ 等待中／
  🗓️ 已規劃，一眼看完、卡片上直接核准／回答／重試／取消，
  每 5 秒自動更新；另有團隊狀態列、今日建議、最近完成。
  CLI：`herdingcats home`／`status`
- **📦 成果庫** — Bot 成果自動版本化保存（文件/架構圖/API Spec/SQL/
  報告/Diff/測試報告），預覽、複製、下載、版本比較、回復舊版，
  或交給另一位 Bot 審查改進自動變新版：`artifact list|show|diff|restore|handoff`
- **🧪 Bot 評測** — 每位 Bot 有測試案例（必填欄位/格式/不洩漏/未授權寫入），
  本機驗證、回歸警告、分享包附案例與上次結果，匯入前可先在本機驗證：
  `bot eval add|run|history`
- **💰 成本中心** — 每週額度、依 Bot/模型/專案用量、70/90% 警告、
  智慧路由建議、CSV 匯出；金額只用 provider 回報或你輸入的費率，不猜價格：
  `herdingcats cost`
- **🧭 統籌 Chief of Staff** — 單一入口分派專家 Bot、晨報彙整 needs-you；
  `ask --chief` 或 Web「交給統籌分派」，也可設為 ask 預設。詳見
  [docs/artifacts-eval-cost.zh-TW.md](docs/artifacts-eval-cost.zh-TW.md)

### 🐈 多代理協作
- **Bot 間委派** — Bot 把子任務交給另一個 Bot，對方需要時才啟動；
  原 Bot 可繼續其他工作或等待
- **持久訊息匯流排** — 直接／群組訊息、mention、review 請求、進度回報、
  人工核准請求、去重
- **程式強制的安全上限** — 委派深度、循環偵測、fan-out 上限、
  防重複執行、重試限制，不是只靠 prompt
- **Pi extension bridge** — Bot 可用 `list_bots`、`delegate_task`、
  `request_review`、`report_progress`、`request_human` 等工具
- **@mention 自動交棒**（v0.2）— 在群組對話、訊息或 Bot 回覆裡提到
  `@code-reviewer`，該 Bot 自動接手委派任務，受同樣的深度／循環／
  fan-out 上限約束
- **Needs-you inbox**（v0.2）— 核准、提問、失敗任務集中在一個持久佇列：
  `inbox list|approve|reject|answer`，可選終端機鈴聲
  （`HERDINGCATS_BELL=1`）
- **信任階梯**（v0.3）— propose-only → supervised → autonomous，自主權用核准賺
- **證據門**（v0.3）— 改 code 的任務要有 diff／證據指令通過／明確 waiver 才算完成
- **成本守門 + model 路由**（v0.3）— 每任務／每日 token 預算，便宜 model 先上
- **巡邏 Bot**（v0.3）— 定時檢查失敗任務／stale worktree／Jira 逾期，沒事不吵你
- **本機網頁介面**（v0.3）— `herdingcats open`／雙擊桌面捷徑：繁中瀏覽器介面、loopback+token、中文選字不誤送、@ 選 Bot、拖放貼上附件、inbox 與任務頁，免 Electron
- **易用層**（v0.3）— 裸打 `herdingcats` 首頁、`ask` 自動派工、preset、health、團隊包分享、Web 新手引導
- **專案綁定 + 觸發器** — 綁定資料夾 Bot 自動在那工作（worktree 預設、規範注入）；檔案/Jira/Git/排程/webhook 自動派工，見 [docs/projects-triggers.zh-TW.md](docs/projects-triggers.zh-TW.md)
- **串流回覆 + 卡住偵測** — 網頁對話逐字串流（SSE）、白話工具進度
- **團隊協作** — 給一群 Bot 一個目標，協調者拆成共享任務板：獨立任務平行、相依任務等交接（摘要＋成果＋證據），隨時 @Bot 插話、暫停、改派，預算/重複/檔案衝突都有上限把關，詳見 [docs/team-collaboration.zh-TW.md](docs/team-collaboration.zh-TW.md)
- **Bot 養成** — 個性與記憶看得見改得動、任務後自動學（待你確認）、每日主動巡視給「今日建議」（只看不動）、技能從連續對話萃取（技能工坊多選對話／聊天錄製／重複模式主動建議，草稿可試跑、可合併），詳見 [docs/skill-mining.zh-TW.md](docs/skill-mining.zh-TW.md) 與 [docs/bot-growth.zh-TW.md](docs/bot-growth.zh-TW.md)
- **MCP 工具池** — 所有 Bot 共用 MCP server 工具（stdio／streamable HTTP／legacy SSE，`mcp.json` Claude Desktop 相容、金鑰 `$環境變數` 引用不外洩）；設定頁加入/測試/啟停、每 Bot 白名單（或 bot.yaml `mcp_tools`），刪除/寫入/執行類工具 Bot 呼叫前需你核准（autonomous 除外），詳見 [docs/mcp.zh-TW.md](docs/mcp.zh-TW.md)
- **Context 管理＋Goal Mode** — 對話太長自動清理/交接摘要/開新段落（防變笨，你永遠跟同一位 Bot 聊）、五層記憶標籤；交代成果 Bot 自己做到驗收（條件/子任務/預算/證據報告），詳見 [docs/context-goal.zh-TW.md](docs/context-goal.zh-TW.md)
  （正在讀檔案/跑指令…）、計時、中止按鈕、重整接回；Bot 太久沒消息
  跳提醒，一鍵繼續等/輕推（Pi steer）/換 Bot 接手（帶上下文）/
  快速模型重跑/中止，永不自動殺掉。耐心程度可調
  （Web 設定頁調整）。CLI
  `ask/chat/run --stream` 同步支援（tty 預設開）

### ⚙️ 執行層：Herdr + Pi
- **互動 Worker** — Pi TUI 跑在 Herdr workspace/pane 裡，你隨時可以
  切進去接手對話
- **Headless Worker** — Pi RPC 模式（`pi --mode rpc`，嚴格 JSONL），
  結構化事件、取消、逾時、用量回報
- **能力查核、絕不假裝** — `herdingcats doctor` 檢查 Git／Herdr／Pi；
  沒有 Pi 時用明確標示的 **DEMO runtime** 評估完整流程，不消耗 token
- **沿用你的 Pi 設定** — 本地已設定好 Pi 的話，初始化精靈會偵測到
  （`pi --list-models`、預設 provider/model，只讀名稱不讀金鑰），
  一鍵「使用現有的 Pi 設定」+ 分組模型清單選模型，此模式絕不修改
  Pi 設定檔。既有 provider（含 LiteLLM）、model、extension、
  skill 直接繼承；不要求複製憑證，Bot 定義裡寫入憑證字面值會被拒絕
- **公司 LiteLLM 初始化精靈** — 第一次開啟引導填網址、API Key、選模型
  （網頁或 `herdingcats setup`）；金鑰只存在 Pi 的 `models.json`
  （0600、自動備份），不進 HerdingCats 狀態、紀錄或分享包。
  見 [docs/litellm-setup.zh-TW.md](docs/litellm-setup.zh-TW.md)。

### 🌿 Worktree 與 Review（v0.2）
- **平行 worktree** — `run <bot> --worktree --repo <path>` 給任務自己的
  branch + Git worktree；你的主 checkout 與未提交變更永遠不被碰，
  cleanup 拒絕 dirty／未合併的工作
- **Review loop** — `review <task>` 看 diff，`--note "path:line …"` 把
  意見變成 follow-up 任務丟回同一個 Bot，`--commit-message` 草擬
  commit message（絕不自動 commit）

### 📋 任務、記憶與排程
- **持久任務** — 強制狀態機（排隊 → 執行 → 等人工 → 驗證 → 完成／失敗）、
  相依性、優先級、冪等鍵、fork／retry／cancel、稽核歷史
- **持久記憶** — 全域／專案／Bot／群組／任務範圍，存在 LLM 歷史之外，
  可搜尋、可匯出
- **Cron 排程** — 支援時區（內建 Asia/Taipei）、暫停／恢復、
  防錯過與防重複執行、執行歷史；不用 LLM 醒著看時鐘
- **週報** — 依 HerdingCats 任務 + Git 證據生成，繁中／英文，
  區分已實作／已測試／已驗證

### 🌐 分享與整合
- **Gallery 私有 pack** — Bot、群組、mod、版面、主題、空間以去敏 pack
  經私有 GitLab/Azure 或本機資料夾分享，安裝前審查權限與程式碼
- **Jira Data Center** — 唯讀 client 在 Jira 觸發器與 MCP 工具之後
  （JQL 輪詢＋baseline 去重）；無直連 CLI
- **用量追蹤** — provider 有回報才在成本中心顯示 token／成本；沒有就顯示
  unavailable，絕不編造

### 🔒 Local-first 設計
- **單一 Go 執行檔、零相依** — 不需要 Docker、Kubernetes、Redis、
  PostgreSQL、SaaS、GPU、Electron，也不需要中央伺服器
- **受限企業網路可用** — 可從內部 Git 鏡像安裝；Windows 10/11 與
  Linux x64
- **可回復** — 狀態原子寫入 + 備份回復（`~/.herdingcats`）；
  任務、訊息、排程、記憶重開機都在

## 運作方式

```mermaid
flowchart LR
    You([你]) --> CLI[HerdingCats CLI / Web 介面]
    CLI --> Core[Bot · 群組 · 任務 · 訊息匯流排<br/>自動化 · 記憶 · Gallery pack]
    Core -->|headless| RPC[Pi RPC worker]
    Core -->|互動| Herdr[Herdr workspace / pane]
    Herdr --> PiTUI[Pi TUI worker]
    Core --> Git[(私有 GitLab/Azure<br/>分享 pack)]
    RPC --> Delegate{委派給<br/>另一個 Bot}
    PiTUI --> Delegate
    Delegate --> Core
```

核心概念分開：**Bot** 是持久身分、**Task** 是持久工作單位、
**Worker** 是執行實例、**Session** 是有界的模型對話、
**Workspace** 是隔離的執行環境、**Bot Group** 是能溝通協作的團隊。

## 系統需求

| 元件 | 需要嗎 | 說明 |
|---|---|---|
| HerdingCats 執行檔 | ✅ | 單一執行檔，Windows/Linux x64 |
| Git | ✅ | Worktree、分享 |
| Pi Coding Agent | 建議 | Headless RPC + 互動 TUI；沒有可用 DEMO runtime |
| Herdr | 建議 | 在 workspace/pane 跑互動 Worker |
| Docker／DB／SaaS／GPU | ❌ 永遠不用 | Local-first 設計 |

## 快速開始

```sh
git clone https://github.com/ytingchou/herdingcats.git
cd herdingcats
./install.sh              # Windows: .\install.ps1

herdingcats init          # 安裝 17 個 Bot + 6 個群組到 ~/.herdingcats
herdingcats doctor        # 檢查 Git / Herdr / Pi / SSH
herdingcats bot list
herdingcats chat assistant "Hello, help me plan my week"
herdingcats run architect "Review this API design"
herdingcats group chat engineering-team "Design a paginated orders API"
```

> 還沒裝 Pi？上面全部都能用標示 DEMO 的 runtime 跑，
> 先把 Bot、委派、任務、排程摸熟，不花 token。

## 範例

建立與分享自己的 Bot：

```sh
herdingcats bot create --from-description "Senior Python engineer specializing in FastAPI"
herdingcats bot clone assistant my-assistant
herdingcats bot export my-assistant my-assistant.zip
herdingcats bot share my-assistant               # 去敏分享檔/分享碼
herdingcats gallery import <private-pack>        # 審查後安裝私有 pack
```

Bot 之間委派：

```sh
herdingcats run architect "Design the orders API"   # 記下 task id
herdingcats delegate --from architect --to code-reviewer --task <id> "Review the design"
herdingcats task list
```

排程 recurring 工作：

```sh
herdingcats schedule create --cron "0 9 * * 5" --bot weekly-reporter \
  --prompt "Summarize my engineering work this week" --tz Asia/Taipei
herdingcats watch
```

Bot 定義就是檔案：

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
    model: inherit        # 沿用你的 Pi provider/model 設定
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

## 內建 Bot

| Bot | ID | 做什麼 |
|---|---|---|
| 通用助理 | `assistant` | 對話、寫作、翻譯、腦力激盪、研究 |
| 軟體架構師 | `architect` | 系統／API／DB 設計、ADR、取捨分析、任務拆解 |
| UI/UX 設計師 | `uiux-designer` | UX、wireframe、設計系統、無障礙 |
| 前端工程師 | `frontend-engineer` | React / Next.js / TypeScript / Tailwind |
| Python 工程師 | `python-engineer` | FastAPI、SQLAlchemy、async、pytest |
| Java 工程師 | `java-engineer` | Spring Boot、JPA、Maven/Gradle、JUnit |
| Airflow 工程師 | `airflow-engineer` | DAG、排程、backfill、冪等 |
| Jira 專案經理 | `jira-pm` | Jira Data Center：JQL、backlog、sprint、報表 |
| 週報 Bot | `weekly-reporter` | 有證據的週報（繁中／英文） |
| Code Reviewer | `code-reviewer` | 獨立 diff review，含嚴重度與證據 |
| 驗證工程師 | `verification-engineer` | 測試規劃、驗收檢查、證據 |
| 自動化 Bot | `automation` | 自然語言 → 排程任務與提醒 |
| 🧭 統籌 Chief of Staff | `chief-of-staff` | 單一入口分派專家、晨報與 needs-you 彙整 |
| 🐛 事故醫生 | `incident-doctor` | Log/錯誤根因分析、處置與 postmortem |
| 📋 會議助理 | `meeting-assistant` | 決策、待辦（負責人/期限）、未決問題追蹤 |
| 🔄 PR Reviewer | `pr-reviewer` | PR/MR 審查（Azure Repos/GitLab/GitHub），只讀 |
| 🐱 貓咪小幫手 | `cat-helper` | 右下角浮動小幫手：還沒連 AI 也能用內建 FAQ 回答使用問題 |

內建群組：`engineering-team`、`python-fullstack-team`、
`java-fullstack-team`、`data-engineering-team`、
`project-management-team`、`design-quality-team`。

## CLI 一覽

```text
herdingcats init | doctor | version | home | status | open | setup
herdingcats ask "<what you want done>" [--chief]   # 自動派工單一入口
herdingcats bot new|list|show|create|clone|validate|export|import|share|remove
herdingcats chat <bot> [message]        herdingcats run <bot> "<task>"
herdingcats group list|show|create|chat
herdingcats team run|board|list|pause|resume|cancel|say|reassign
herdingcats meeting start|list|watch|say|stop
herdingcats delegate --from <bot> --to <bot> --task <id> "<objective>"
herdingcats task list|show|cancel|retry|fork|logs|evidence
herdingcats inbox list|approve|reject|answer
herdingcats trust|patrol   # 信任階梯、巡邏 Bot
herdingcats project add|list|use|pin|note      herdingcats trigger|watch
herdingcats goal|artifact|cost|context|skill   # 目標、成果庫、成本、記憶、技能
herdingcats mod list|check|enable|disable|remove|install
herdingcats gallery list|install|uninstall|import|export   # 離線目錄
herdingcats mcp list|test|tools|call
herdingcats schedule create|list|pause|resume|run|history
herdingcats memory add|search|list|export
herdingcats cost | report weekly | herdr|pi doctor
herdingcats share | import-pack | preset | health | config
```

多數指令支援 `--json`。Exit codes：`0` 成功、`1` 錯誤、`2` 用法錯誤。

## 從原始碼建置

```sh
git clone https://github.com/ytingchou/herdingcats.git
cd herdingcats
go vet ./... && go test ./...
./scripts/build.sh        # 交叉編譯 Windows/Linux/macOS（amd64+arm64）到 dist/
# dist/ 是產物（gitignored）：裡面的副本由 build.sh 刷新，
# 要改請改 repo 根目錄的檔案，不要手改 dist/。
```

只用 Go 標準函式庫 — 零外部相依，離線與受限企業環境都能建置。

## 文件

| 主題 | 文件 |
|---|---|
| 快速上手 | [docs/getting-started.zh-TW.md](docs/getting-started.zh-TW.md) · [EN](docs/getting-started.md) |
| 建立第一個 Bot | [docs/create-your-first-bot.zh-TW.md](docs/create-your-first-bot.zh-TW.md) · [EN](docs/create-your-first-bot.md) |
| Bot 設定 | [docs/bot-configuration.md](docs/bot-configuration.md) |
| Bot 群組與溝通 | [docs/bot-groups.md](docs/bot-groups.md) · [docs/bot-communication.md](docs/bot-communication.md) |
| 分享 Bot | [docs/share-your-bot.md](docs/share-your-bot.md) |
| Herdr / Pi 整合 | [docs/herdr-integration.md](docs/herdr-integration.md) · [docs/pi-integration.md](docs/pi-integration.md) |
| 記憶與 context | [docs/memory-and-context.md](docs/memory-and-context.md) |
| 自動化與週報 | [docs/automation.md](docs/automation.md) · [docs/weekly-reporter.md](docs/weekly-reporter.md) |
| Jira Data Center | [docs/jira-data-center.md](docs/jira-data-center.md) |
| 架構與安全 | [docs/architecture.md](docs/architecture.md) · [docs/security.md](docs/security.md) |
| 疑難排解 | [docs/troubleshooting.md](docs/troubleshooting.md) |
| v0.2 功能 | [docs/v0.2-features.md](docs/v0.2-features.md) |
| v0.3 功能 | [docs/v0.3-features.md](docs/v0.3-features.md) |
| 同事快速上手 | [docs/for-colleagues.zh-TW.md](docs/for-colleagues.zh-TW.md) · [EN](docs/for-colleagues.md) |
| Bot 精靈與首頁 | [docs/bot-wizard-home.zh-TW.md](docs/bot-wizard-home.zh-TW.md) |
| Bot 養成與技能工坊 | [docs/bot-growth.zh-TW.md](docs/bot-growth.zh-TW.md) · [docs/skill-mining.zh-TW.md](docs/skill-mining.zh-TW.md) |
| Bot 分享 | [docs/bot-sharing.zh-TW.md](docs/bot-sharing.zh-TW.md) |
| 專案綁定與觸發器 | [docs/projects-triggers.zh-TW.md](docs/projects-triggers.zh-TW.md) |
| 團隊協作與 Bot 會議 | [docs/team-collaboration.zh-TW.md](docs/team-collaboration.zh-TW.md) · [docs/meetings.zh-TW.md](docs/meetings.zh-TW.md) |
| Context 與 Goal Mode | [docs/context-goal.zh-TW.md](docs/context-goal.zh-TW.md) |
| 成果庫／評測／成本 | [docs/artifacts-eval-cost.zh-TW.md](docs/artifacts-eval-cost.zh-TW.md) |
| MCP 工具池 | [docs/mcp.zh-TW.md](docs/mcp.zh-TW.md) |
| 版面檔案與客製化 | [docs/layouts.zh-TW.md](docs/layouts.zh-TW.md) · [docs/customization.zh-TW.md](docs/customization.zh-TW.md) · [docs/ui-redesign.zh-TW.md](docs/ui-redesign.zh-TW.md) · [docs/convergence-review.zh-TW.md](docs/convergence-review.zh-TW.md) · [docs/spaces.zh-TW.md](docs/spaces.zh-TW.md) |
| Mod 與離線 Gallery | [docs/mods-gallery.zh-TW.md](docs/mods-gallery.zh-TW.md) |
| 公司 LiteLLM 設定 | [docs/litellm-setup.zh-TW.md](docs/litellm-setup.zh-TW.md) |
| 給 coding agent 的 Skill | [docs/agent-skill.zh-TW.md](docs/agent-skill.zh-TW.md) |
| 實機驗證清單 | [docs/live-validation.zh-TW.md](docs/live-validation.zh-TW.md) |
| OSS／SAST 掃描說明 | [docs/oss-scanner.zh-TW.md](docs/oss-scanner.zh-TW.md) |
| 整合契約 | [docs/integration-contracts.md](docs/integration-contracts.md) |
| 功能想法（Orca 對照） | [docs/feature-ideas-from-orca.md](docs/feature-ideas-from-orca.md) |

## 對話介面（v0.27.0）

對話用 assistant-ui primitives（MIT）重構，自訂 runtime 接既有 API；預建 bundle 內嵌，安裝不跑 npm、不用 CDN。舊版介面在 `?ui=old`。見 docs/assistant-ui-chat.zh-TW.md。

## 速度優化（v0.26.0）

任務先分類 simple/medium/complex（長度、結構、架構/除錯/重構/多步驟
關鍵字中英、附件數）：簡單/中等先用快速模型，複雜直接用主力模型，
判斷理由顯示在對話與任務詳情。各模型延遲（首字/總時 p50/p95、樣本數）
本機實測 — `herdingcats speed`、`GET /api/speed`、成本中心速度卡；
沒樣本就老實顯示無資料，DEMO 嘗試有標示。注入 context 分段修剪
（保留頭尾、你的任務文字不修剪）並快取（Bot+任務+指紋，60 秒 TTL）。
確定唯讀的工作 bounded 平行（MCP 工具清單、唯讀批次、會議投票），
需核准的一律循序。Pi 預熱池保留 idle 程序（網頁啟動預熱，
`HERDINGCATS_PI_POOL=0` 停用，錯誤/取消後永不重用，不跨 Bot、
暫時對話不用池）。首字立刻串流；重型 UI view 延後載入。
詳見 [docs/speed.zh-TW.md](docs/speed.zh-TW.md)。

## 多模態與交付物品質（v0.25.0）

圖片附件顯示能力 badge（👁️ 視覺模型／📎 僅路徑），依
`pi --list-models` 的 `images` 欄位判讀，查不到就標未知、不猜；
圖片以路徑交給 Pi 並明說指示（不發明 Pi 旗標）。OCR 與音訊轉文字
是外部工具 hook（`HERDINGCATS_OCR_CMD`／`HERDINGCATS_TRANSCRIBE_CMD`：
路徑為最後參數、bytes 餵 stdin、stdout 出文字），未設定就老實說
不可用。composer 有 🎤 語音輸入（瀏覽器 SpeechRecognition、zh-TW、
即時文字；不支援的瀏覽器明說）。交付物：結構化 JSON/Markdown 輸入
產生真的報告（Markdown/HTML）、簡報（PPTX）、試算表（XLSX/CSV）
檔案（標準函式庫 OOXML），存入成果庫可預覽/下載；任何成果都能在
UI 匯出 pptx/xlsx/html/md/csv。指令：
`herdingcats deliverable create|export|templates`。
詳見 [docs/multimodal-deliverables.zh-TW.md](docs/multimodal-deliverables.zh-TW.md)。

## 脈絡記憶與主動跟進（v0.24.0）

結構化記憶（偏好/專案/人物/決策/慣例）從明確陳述擷取，更正會取代
舊事實，相關條目自動召回進 prompt。設定頁或
`herdingcats memory-structured list|add|delete` 可檢視編輯刪除，只存本機。
主動跟進為 opt-in＋安靜時段：對話完成通知、+24h 後續建議、
卡住/等待提醒、晨報主動跟進區（`herdingcats proactive on|off|scan`）。

## 週報 dashboard（v0.23.0）

新手引導時週報 Bot 會詢問是否根據 Pi session log 建立每週週報
dashboard 空間：週日為一週開始、W651 格式（W＋年份個位數＋週次）、
預設列出近四週、每週日自動更新，只讀本機並去敏。
指令：`herdingcats onboarding weekly-dashboard`。

## 專案狀態

**v0.27.0。** 已實作並測試：完整 CLI、17 Bot + 6 群組、
持久任務／訊息、委派上限、自動化觸發器、記憶、
週報、Jira Data Center 唯讀 client（觸發器/MCP）、Pi RPC + Herdr adapter（能力查核、
fake fixture 測試）、Pi extension bridge、平行 worktree、review loop、
@mention 交棒、needs-you 收件匣、信任階梯、
證據門、成本守門、巡邏 Bot、公司 LiteLLM 設定、Bot 精靈與首頁、
養成包、專案綁定與觸發器、串流與卡住偵測、團隊協作、Context 管理與
Goal Mode、成果庫／評測／成本中心、技能工坊、MCP 工具池、Bot 自主
會議、辦公室場景、agent 可編輯版面檔案、沙箱 mod 與內建離線 Gallery、每日習慣／新手引導／降低摩擦＋信任
（晨報、職務範本包、熱鍵快速派工、私有分享牆），v0.17.1 驗證修正（跨程序鎖安全儲存、分享牆匯入同意流程、pack 匯出機密掃描），
v0.17.2 Windows 腳本 ASCII-only 編碼修正（PowerShell 5.1），以及
v0.19.0 更深的 SAST 修正（測試假憑證改 runtime 產生、偵測 pattern
byte-code 組裝、守門測試更嚴；git history allowlist 說明見
[docs/oss-scanner.zh-TW.md](docs/oss-scanner.zh-TW.md)；見
[CHANGELOG.md](CHANGELOG.md)）。

誠實標示部分完成：遠端 Worker 生命週期／重連（herdr SSH）、
週報的 Pi/OpenCode 活動 adapter。
真實 Pi/Herdr 整合仍需在兩者都安裝的機器上驗證 — HerdingCats 會誠實
回報，不假裝。完整分類見 [`.agent/STATUS.md`](.agent/STATUS.md)，
下一步見 [`ROADMAP.md`](ROADMAP.md)。

## 貢獻

歡迎 issue 與 pull request。請先讀 [`AGENTS.md`](AGENTS.md) — 重點：
不要發明 Herdr/Pi API（以安裝的 binary 或文件查證）、維持 Go
stdlib-only、Bot 定義不放憑證、DEMO 執行要標示、提交前跑
`go vet ./... && go test ./...`。

## 安全

Bot 定義絕不含憑證 — 驗證會拒絕憑證字面值，provider 設定留在 Pi，
log 與報表自動遮罩，子 Bot 不能超出原任務授權。
詳見 [docs/security.md](docs/security.md)。

## 授權

授權方式待專案擁有者決定。在加入 `LICENSE` 檔案之前，
預設保留所有權利。

---

<div align="center">

🐱 *HerdingCats — 因為你的 Bot 不會自己把自己趕好。*

</div>



## v0.13 Artifacts / Design

![Artifacts preview](docs/screenshots/artifacts-preview.svg)

![Gallery thumbnails](docs/screenshots/gallery-thumbnails.svg)


## 更新 / Updating

git pull/sync 新版後重跑 install.ps1 / install.sh，自動停舊版、升級、重啟、驗證、失敗退回上一版；資料在 ~/.herdingcats 不受影響。詳見 [docs/updating.zh-TW.md](docs/updating.zh-TW.md)。
