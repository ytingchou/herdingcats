# 成果庫、Bot 評測、成本中心與統籌

## 📦 成果庫（Artifacts）

Bot 完成任務後，成果自動保存到成果庫，獨立於聊天紀錄存在，並自動
判斷種類：📄 文件、🗺️ Mermaid 架構圖、🔌 API Spec、🗄️ SQL、
📊 報告、🔀 Code Diff、🧪 測試報告、🌐 HTML 原型。

Web「📦 成果庫」頁籤可以：

- **預覽**（Markdown 安全渲染；Mermaid 顯示原始碼，可貼到支援的工具看圖）
- **複製 / 下載**（依種類給副檔名）
- **版本比較**（任兩版 line diff）、**回復舊版**（回復會變成新版，歷史不消失）
- **🤝 交給 Bot 審查/改進**：選一位 Bot（例如 `@architect` 審查 Backend
  產生的 API Spec），它讀指定版本、產出改進後的新版，不用複製貼上對話

CLI：

```
herdingcats artifact list
herdingcats artifact show <id> [--version N]
herdingcats artifact diff <id> [舊版 新版]
herdingcats artifact restore <id> <version>
herdingcats artifact handoff <id> <bot> ["指示"] [--version N]
herdingcats artifact add --title "標題" --file path
```

評測與暫時對話的輸出不會進成果庫，避免污染。

## 🧪 Bot 評測（Evaluation）

每個 Bot 可以有自己的測試案例：題目 + 斷言。分享/更新 Bot 前，
先在本機驗證品質，不用靠感覺。

斷言種類：`contains`（必要內容）、`not-contains`、`regex`（格式）、
`field`（必填欄位存在）、`no-secret`（不洩漏機密/個人資料）、
`no-unauthorized-write`（未授權不宣稱已寫入）、`manual`（人工判斷，
與自動通過分開計算，不假裝驗證過）。

```
herdingcats bot eval add jira-pm --name "Story 欄位完整" \
  --prompt "開一張 Excel 匯出 Story" --field 驗收條件 --no-secret
herdingcats bot eval run jira-pm        # 本機執行，失敗回傳非零 exit code
herdingcats bot eval history jira-pm    # 案例 × 版本對照表
herdingcats bot eval list jira-pm
```

- 內建起始案例：jira-pm、weekly-reporter、code-reviewer 各 2 個
- 每次執行都留紀錄；**回歸警告**：上次通過、這次失敗的案例會被標出
- 分享包自動附評測案例與上次結果（去敏）；匯入預覽會顯示，
  按「🧪 在本機驗證」或 CLI `bot import <檔> --verify`，
  用分享包的案例先跑你本機的 Bot，再決定要不要更新
- DEMO 模式的評測只驗證流程，畫面會明說，不當作品質證明
- 輸出會先移除被原樣回聲的題目，避免「複誦題目就通過」

## 💰 成本中心（Cost Center）

Web「💰 成本中心」頁籤 + CLI `herdingcats cost`：

- 每週 token 額度（預設 5,000,000，可調）、已用/剩餘、70%/90% 警告
- 依 Bot / 模型 / 專案的用量長條圖與占比
- **實測與估算分開標示**：provider 有回報用量才算實測；
  沒有回報的任務用字元估算並明說
- **金額不猜**：只顯示 provider 回報的費用，或你自己輸入的費率
  （`cost --rate 模型=每百萬token美元`）；沒費率就只顯示 token
- 智慧路由建議：貴模型佔比過高時提醒；設定便宜模型後
  `cost --cheap <模型> --apply-routing` 讓 Bot 先用便宜的、失敗再升級
- 匯出 CSV：`cost --csv` 或 Web 下載按鈕

## 🧭 統籌 Chief of Staff（新 Bot，共 16 位）

不想管理 Bot 的同事，永遠只需要面對一個入口：

- `herdingcats ask --chief "幫我看今天有哪些事要處理"`，或 Web 首頁
  「🧭 交給統籌分派」按鈕；也能在成本中心勾選「ask 預設交給統籌」
- 統籌自動分派給專家 Bot、追蹤、彙整成「已完成 / 需要你決定 / 下一步」
- 晨報彙整：系統即時附上 needs-you、今日建議、進行中任務，
  統籌不用你先整理
- 同批新增：🐛 事故醫生（log/根因分析）、📋 會議助理（決策/待辦追蹤）、
  🔄 PR Reviewer（Azure Repos/GitLab/GitHub PR 審查，只讀不合併）
