# 📁 專案綁定 + ⚡ 觸發器

不用每次交代 Bot「在哪個資料夾工作」，也不用開口——事情發生就自動派工。

## 📁 專案綁定

**網頁版**：上方「目前專案」旁按「綁定專案」，把資料夾路徑貼上（或拖放），按綁定就好。
**終端機版**：

```bash
herdingcats project add /path/to/my-app        # Windows: project add C:\work\my-app
herdingcats project list                       # 👉 是目前專案，📌 是釘選
herdingcats project use my-app                 # 切換
herdingcats project note my-app "部署前先問我"  # 筆記會進 Bot 上下文
herdingcats project default --bot frontend-engineer   # 專案預設 Bot/Group/模型
```

綁定後：

- 自動偵測 Git 分支/未提交變更、技術棧（Go/Node/Java/Python…）、README 與 AGENTS.md
- `ask` / 對話自動在目前專案工作，進度會顯示「📁 在專案『X』工作」
- Bot 會讀專案規範（AGENTS.md 優先、README 節錄、你的筆記；截斷且自動遮蔽疑似金鑰）
- 改程式的任務在 Git 專案預設開**隔離 worktree**，不碰你的工作目錄；單次可用 `--no-worktree` 關閉、`--no-project` 不用專案、`--project <名稱>` 指定其他專案

## ⚡ 觸發器

五種：**檔案變更 / 排程 / Jira 新票更新 / Git 新 commit・分支 / Webhook**。

```bash
# 檔案改了就跑測試並回報
herdingcats trigger add --name "改了就跑測試" --type file --glob "*.go" \
  --bot verification-engineer --prompt "{{file}} 改了，跑測試並回報"
# 每天早上整理 Jira
herdingcats trigger add --name "早上整理 Jira" --type schedule --cron "0 9 * * 1-5" \
  --bot jira-pm --prompt "整理我的 Jira 待辦，列出今天最重要的三件"
# main 有新 commit 就 review
herdingcats trigger add --name "main review" --type git --branch main \
  --bot code-reviewer --prompt "main 有新 commit {{commit}}，review 並回報風險"
# Jira 新票
herdingcats trigger add --name "新票處理" --type jira \
  --jql "assignee = currentUser() ORDER BY updated DESC" \
  --bot jira-pm --prompt "處理 {{ticket}}：{{summary}}"

herdingcats trigger test <id>     # 試跑（不真的派工，先看模板對不對）
herdingcats trigger enable <id>   # 確認沒問題再啟用（建立後預設停用）
herdingcats trigger history       # 觸發紀錄
herdingcats watch                 # 前景監看（Ctrl+C 停止）
```

網頁版「⚡ 觸發器」頁有範例按鈕和大表單，開關、試跑、紀錄都在那裡。

### 安全設計（放心開）

- **建立後預設停用**，先試跑看模板，再自己啟用
- **冷卻時間**（預設 5 分鐘）+ **每日上限**（預設 20 次）+ 同時最多 2 個觸發任務
- **防迴圈**：Bot 自己改的檔案不會再觸發自己；檔案編輯有 debounce 等你改完
- 檔案監看自動忽略 `.git`、`node_modules`、`dist`、`build` 等
- Jira/Git 第一次只建立基準（現有票/commit 不會一次全派工），之後只處理新的
- 預算與信任核准照常生效；失敗會進「🔔 需要你」通知你
- Webhook token 只顯示一次、本機只存雜湊；`POST /api/webhook/<id>?token=<token>`

### 誠實限制

觸發器在**網頁介面開著**或 `herdingcats watch` 執行中時運作，關閉就停止——
不會偷偷常駐，也還沒有 Windows 系統匣/開機自動啟動。Jira 需要
`HERDINGCATS_JIRA_URL` / `HERDINGCATS_JIRA_TOKEN` 環境變數（唯讀查詢）。
