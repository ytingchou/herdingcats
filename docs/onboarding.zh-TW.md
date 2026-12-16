# 新手上手：30 秒第一個成果＋職務範本包（v0.16.0）

目標：新同事不用先搞懂設定，打開就能看到成果、選好團隊，再連 AI。

## 1. 30 秒第一個成果（DEMO，不用設定）

首頁歡迎卡第一步按「🎉 30 秒拿第一個成果（DEMO）」：

- 貓咪小幫手用內建範例會議記錄，在本機以規則整理出「決定事項／待辦清單／風險」，
  存進成果庫，任務紀錄標示 DEMO。
- **誠實標示**：這是 DEMO 示範，沒有連 AI、沒有花 token、沒有動你的任何檔案。
  連上公司 AI 後，Bot 才能對你的真實文件做同樣的事。
- 重複點不會產生重複成果（冪等）；成果可從歡迎卡或成果庫開啟預覽、編輯、變空間。
- 指令版：`herdingcats onboarding demo`（`--force` 重新產生一份）。

## 2. 職務範本包（預覽 → 套用 → 復原）

| 範本包 | Bot 團隊 | 版面 | 額外 |
|---|---|---|---|
| 📋 PM 專案經理 `pm` | jira-pm、meeting-assistant、weekly-reporter、assistant | 📋 任務板 | 週五 09:00 自動週報 |
| 🛠️ 工程師 `engineer` | architect、frontend-engineer、python-engineer、code-reviewer、verification-engineer | 💬 對話專注 | — |
| 🔍 QA 驗證 `qa` | verification-engineer、code-reviewer、pr-reviewer、incident-doctor | 📋 任務板 | — |
| 🧭 主管 `manager` | chief-of-staff、meeting-assistant、weekly-reporter、jira-pm | 🏢 辦公室優先 | 週五 09:00 自動週報 |

- **預覽**：套用前先看會改什麼（Bot、群組、版面、範例任務、排程），預覽不改任何設定。
- **套用**：一鍵設定團隊（信任 supervised，重要動作先問你）＋版面＋範例任務。
  範例任務點了只填入輸入框，**不會自動執行**。
- **復原**：一鍵回到套用前的版面與 preset，並移除範本包自己建立的排程；
  Bot、記憶、成果都保留。切換範本包也會先移除舊包的排程。
- 指令版：`herdingcats onboarding packs|preview <id>|apply <id>|undo`（支援 `--json`）。
- API：`GET /api/onboarding`、`POST /api/onboarding/demo|apply|undo`。

## 3. 連上 AI（約一分鐘）

歡迎卡第三步：已有 Pi 設定選「使用現有的 Pi 設定（推薦）」（不填金鑰、不改 Pi 設定），
或到「設定」填公司 LiteLLM 網址＋金鑰選模型。連好後 DEMO 標示消失，開始真實派工。

## 誠實 partial

- DEMO 成果是本機規則整理範例文件，不是 AI 摘要；真實文件整理需連 AI。
- 範本包的範例任務是建議清單，不會自動建立任務或執行。
- 真 Windows／Pi／公司 LiteLLM 未實機驗證。
