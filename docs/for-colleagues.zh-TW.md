# HerdingCats 同事快速上手 — 2 分鐘

你不用管 Bot，直接問就好。

## 最簡單：雙擊就好（Windows / Linux 一樣）

Windows 雙擊資料夾裡的 `start.bat`、Linux 雙擊 `HerdingCats.desktop`
（第一次可能要右鍵「允許啟動 / Allow Launching」；也可以在終端機打
`sh start.sh`，不需要執行權限）。第一次會自動組裝，缺 Go 會先用中文
問你要不要自動安裝（Windows winget、Linux apt/dnf/pacman/zypper/brew）。

安裝後桌面會有「HerdingCats 貓咪團隊」捷徑，**雙擊**就會在瀏覽器打開
繁體中文介面：一個大輸入框，用中文打你想請 Bot 幫忙的事就好。
可以點範例、點 Bot 卡片直接聊、拖放或貼上檔案／圖片，
輸入 @ 可以選 Bot 交棒。中文選字按 Enter 不會誤送（Shift+Enter 換行）。

不想用瀏覽器？終端機打 `herdingcats open` 也會開同一個介面；
`herdingcats` 裸打在 Windows 直接開網頁、其他系統顯示友善首頁。

## 三步驟（終端機版）

```sh
# 1. 安裝（clone repo 後用 Go 建置；目前尚未發布 release）
git clone https://github.com/ytingchou/herdingcats.git && cd herdingcats
./install.sh            # Windows: .\install.ps1

# 2. 打開它 — 自動設定、友善首頁
herdingcats

# 3. 問任何事 — 自動派給對的 Bot
herdingcats ask "修這個 bug：登入逾時"
herdingcats ask "Jira 有哪些逾期工單？"
herdingcats ask "產生週報"
```

## 📁 專案與 ⚡ 觸發器

綁定專案資料夾後不用每次交代路徑；觸發器讓 Bot 在檔案變更、Jira 新票、Git 新 commit 或排程時間自動做事。詳見 [projects-triggers.zh-TW.md](projects-triggers.zh-TW.md)。

## ✨ 建立自己的 Bot

首頁按「✨ 建立新 Bot」，用中文說你想請它做什麼（例如「幫我盯
Airflow 失敗」「每週五整理週報」），回答幾個大按鈕問題（可跳過），
預覽、試跑、建立——不用寫程式。首頁四區（🔔 需要你決定／▶️ 進行中／
⏳ 等待中／🗓️ 已規劃）讓你一眼看完團隊狀態，卡片上直接處理。
詳見 [bot-wizard-home.zh-TW.md](bot-wizard-home.zh-TW.md)。

## 好用的小事

- `herdingcats health` — 一切正常嗎？有沒有需要我處理的？
- `herdingcats preset list` — 依工作一鍵設定（frontend-dev、
  java-dev、data、pm…）：`herdingcats preset use pm`
- `herdingcats inbox list` — 需要你決定的事集中在這裡，
  Bot 不會一直打斷你。
- 在 Git repo 裡，改 code 的任務自動開隔離 worktree，
  不碰你的工作目錄。`herdingcats review <task>` 看 diff。
- 沒裝 Pi？DEMO 模式也能看完整流程，不花 token。
- 第一次先連上 AI：這台電腦已設定好 Pi 的話，點「✅ 使用現有的 Pi 設定（推薦）」一鍵沿用，不用填金鑰、Pi 設定不會被修改；還沒設定 Pi 的話，完成「設定公司 AI 連線」填公司 LiteLLM 網址與金鑰、選模型（[litellm-setup.zh-TW.md](litellm-setup.zh-TW.md)），金鑰只存在這台電腦。隨時可在「⚙️ 設定」切換來源或換模型。
- 同事分享了團隊包？一句搞定：
  `herdingcats import-pack <pack>`，然後 `herdingcats`。
- 同事分享了某個 Bot？首頁按「📥 匯入 Bot」拖放檔案或貼上分享碼，
  先預覽差異，再選建立新的或更新現有（會先備份，可還原）。
  你有好用的 Bot 也一樣：卡片按「📤 分享」，去敏檢查後把檔案或
  分享碼給同事——金鑰、密碼、個人資料不會被分享出去。
- Bot 回覆即時串流（逐字出現＋白話進度＋計時），可隨時中止；
- 「👥 團隊協作」：給一群 Bot 一個目標（例如開發監控頁面），它們自己分工平行做、互相交接，你看任務板就好，隨時 @某位 Bot 插話
- 首頁有「🌅 今日建議」：Bot 會主動巡視並提案，你點頭才做；任務完成後按 👍/👎 或「🎓 存成技能」，Bot 就會越用越懂你（記憶都在 Bot 卡片「🧠 個性與記憶」看得到、改得動）
  太久沒消息會跳卡住提醒，一鍵繼續等/輕推/換 Bot 接手/快速模型
  重跑/中止，永遠不會自己殺掉 Bot。耐心程度在網頁設定或
  `herdingcats patience fast|normal|patient` 調整。終端機
  `ask/chat/run --stream` 也即時顯示（tty 預設開）。
- `herdingcats tour` — 2 分鐘導覽。

預設都開好了：巡邏檢查、預算守門、自動重試、supervised 信任等級。
不用設定，除非你想。

## 🎯 目標模式與對話記憶

交代成果就好（🎯 目標頁籤）：Bot 先列驗收條件和計畫給你確認，執行中只在需要你決定或超過預算時才找你，完成後逐項附證據驗收。對話聊再久也不會變笨：系統自動整理交接摘要、開新段落，你不用重新交代。詳見 docs/context-goal.zh-TW.md

## 📦 成果庫、🧪 評測、💰 成本、🧭 統籌

Bot 做完的東西都在「📦 成果庫」：版本化保存，可預覽、比較、回復，
或交給另一位 Bot 審查改進。Bot 卡片「🧪 評測」可驗證 Bot 品質，
匯入同事 Bot 前先在本機驗證再更新。「💰 成本中心」看本週額度與
各 Bot 用量，金額不猜。不想管理 Bot 就按「🧭 交給統籌分派」，
統籌分派專家並彙整晨報。詳見 artifacts-eval-cost.zh-TW.md。
