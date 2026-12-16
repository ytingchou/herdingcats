# HerdingCats 功能收斂 Review

> 狀態：**已執行並完成移除（v0.11 deprecated → 本版移除，Yuting 核准含 race）**。
> 合併入口與導覽分層已上線；deprecated 指令（tour/tui/daemon/start/stop/
> registry/host/jira 直連/interrupt/stack/race/evidence/patience/usage/
> budget）已刪除引擎與 dispatch，打舊指令回遷移提示（exit 2）。
> evidence 併入 `task evidence`、budget 併入 `cost budget`、patience 在
> Web 設定、usage 併入成本中心；證據門/預算護欄/Jira 觸發器引擎保留。
> 自動化 state 自動遷移（舊排程/巡邏停用保留）；hosts/registries/races/
> checkpoints 等舊紀錄仍解析並原樣保存不刪，open checkpoint 標
> migrated 並解除任務暫停。舊主題 Gallery 入口由平行工作處理。
> 證據來源：`internal/core/*.go` 行數、CLI dispatch（`cli.go`）、
> Web view 清單（`web_ui.go`）、`docs/`、`ROADMAP.md`。盤點日期 2026-12-16。

## 一句話結論

功能不是太多，是**入口太多、同一件事有兩三個名字**。
核心（派工、需要你、Bot 團隊、分享）很健康；重疊集中在四處：
技能建立（舊單一對話 vs 技能工坊）、外觀（主題預設 vs 風格包 vs
Gallery 主題 vs Layout）、成本（成本中心 vs budget vs Token Mod）、
自動化（觸發器 vs 排程 vs 巡邏 vs 今日建議）。
收斂方向是**合併入口、保留引擎**，真正建議廢棄的只有少數
從未實機驗證、且已有替代路徑的舊入口。

## 盤點數字

| 指標 | 數量 |
|---|---|
| Go 核心程式（非測試） | 約 38,000 行 / 57 檔 |
| 最大單檔 | `web_ui.go` 3,620 行（整個 Web UI） |
| 次大 | `meeting.go` 1,905、`share.go` 1,819、`mcp.go` 1,740、`team.go` 1,545 |
| CLI 子指令 | 約 45 個（`cli.go` dispatch） |
| Web view | 15 個（home/chat/team/meetings/goals/inbox/tasks/projects/triggers/artifacts/spaces/skills/gallery/cost/settings） |
| 內建 Bot / Group | 17 / 6 |
| 測試 | 191 個 |
| 文件 | `docs/` 40+ 份 |

判讀：程式量本身可維護（stdlib-only、單一 package），
維護成本主要來自**概念數量**——同事要學的名詞太多：
Bot、Group、Team、Meeting、Goal、Space、Mod、Layout、Theme、
Gallery、Skill、Trigger、Patrol、Preset、Wizard、Artifact、Eval…
光名詞就 16 個以上。不愛終端機的同事只需要懂 5 個：
**Bot、需要你、對話、空間、Gallery**。其餘應收進進階或自動化。

## 功能分級表

評分：價值＝對不愛終端機同事的實際幫助；成本＝程式行數＋概念負擔＋未驗證風險。

### 🟢 保留（核心，不動）

| 功能 | 規模 | 理由 |
|---|---|---|
| 派工/對話（ask/chat、串流、@mention、附件） | jobs 1,021＋web | 產品本體 |
| 需要你 inbox（統一計數） | needs_you 71＋v02 部分 | 信任模型核心，實機驗證過痛點 |
| Bot 模板 17＋Group 6＋presets | templates＋easy 817 | 開箱即用關鍵 |
| Bot 精靈＋主頁四區 | wizard 1,007＋home 720 | 同事上手路徑 |
| 貓咪小幫手 | helper 167 | 第一線支援，成本低價值高 |
| 分享/匯入 Bot（去敏預覽） | share 1,819 | 公司內傳播路徑；大但值得 |
| Setup 精靈（LiteLLM/沿用 Pi） | setup 861＋pi_detect 499 | 沒它同事開不了機 |
| 專案綁定 | projects 437 | 派工正確性的基礎 |
| 記憶（SOUL/MEMORY＋候選確認） | growth 959 部分 | Bot 養成感來源 |
| 信任階梯＋證據門 | v03 874 部分 | 安全敘事，不可砍 |
| MCP | mcp 1,740 | 生態整合點；大但單一職責 |
| 團隊協作（任務板 DAG） | team 1,545 | 與會議分工不同（執行 vs 決策） |
| 辦公室場景 | web_ui 內 | 差異化賣點，使用者明確要求 Gather 風 |

### 🟡 合併入口（引擎保留，入口收斂）

| 重疊組 | 現況 | 合併方案 | 風險 |
|---|---|---|---|
| 技能建立 ×3 | 舊單一對話「存成技能」、技能工坊萃取、錄製模式 | 技能工坊為唯一頁面；舊入口改成工坊內的捷徑按鈕（已共用審查 modal） | 低 |
| 外觀 ×4 | 主題預設、風格包（Muse/Grok/Orca/herdr）、Gallery 主題 14、Layout 檔案 | Gallery 為唯一外觀商店；風格包/預設變成 Gallery 條目；「一句 prompt」保留為 Gallery 搜尋/套用入口；Layout 保留檔案格式但 UI 只在 Gallery＋設定出現 | 中：prompt 解析與主題 state 需對齊 |
| 成本 ×3 | 成本中心頁、budget 指令、Token Usage Mod（LiteLLM 週預算） | 成本中心吸收 Token Mod 資料（週預算 US$500 可調）；Mod 保留為桌面小工具；`budget` CLI 併入 `cost` | 低 |
| 自動化 ×4 | 觸發器、schedule、巡邏 patrol、今日建議 briefing | 統一「自動化」頁：觸發器為引擎，排程＝時間觸發器，巡邏＝內建觸發器範本，今日建議＝自動化產出收件匣；CLI 保留別名 | 中：state 遷移 |
| 會議 vs 團隊 vs Goal | 三者都有多 Bot 協作 | 不合併引擎，但導覽收成「協作」一組，首頁只露出進行中的；文件講清分工（決策/執行/驗收） | 低 |
| Artifacts vs Spaces | 成果庫版本化、空間互動 app | 成果一鍵變空間（已規劃）；導覽合併為「成果與空間」 | 低 |
| Eval | pack_web 284＋eval 430，藏在成果區 | 併入 Bot 卡片「評測」分頁，不佔導覽 | 低 |
| Context 管理 | context 552＋儀表 | 純自動化＋對話頁小儀表，移除獨立概念說明 | 低 |
| Report/週報 | report_tui 146＋weekly-reporter Bot | 保留 Bot，CLI `report` 併入 `artifact` 產生 | 低 |

### 🟠 Deprecated 候選（先標記隱藏，下一版移除）

| 功能 | 規模 | 理由 | 遷移路徑 |
|---|---|---|---|
| `tour` CLI 導覽 | easy 內 | Web 新手引導＋貓咪小幫手已取代；終端機導覽同事不會用 | 文件指向 Web 引導 |
| `tui` 指令 | cli/report_tui | 從未做成全螢幕 TUI，名不符實；Web 是主介面 | 保留 `home` 文字版，`tui` 印 deprecation 提示 |
| `daemon/start/stop` | cli | 無 OS 服務實作，觸發器需 Web/watch 開著（已知 partial）；名字造成誤解 | 改名 `watch` 為唯一入口，文件誠實標示 |
| `registry`（Git registry） | cli2 內 | 公司只能 private GitLab/Azure，Gallery pack 匯出匯入已覆蓋；pinning/rollback 從未完成 | 指向 Gallery 私有 pack 流程 |
| `host`/SSH worker | cli2 內 | 遠端生命週期未完成、未實機驗證；herdr SSH 是更成熟路徑 | 文件標 experimental，UI 不露出 |
| `jira` CLI 直連 | jira 156 | 觸發器＋MCP 已能接 Jira；直連唯讀價值低 | 指向 MCP/觸發器 |
| 舊主題預設頁入口 | theme 759 部分 | 與 Gallery 重疊（見合併表） | Gallery 條目取代 |
| `interrupt/stack` CLI | v03 部分 | 插單堆疊概念好，但 CLI 入口同事不用；Web 暫停/改派已覆蓋 | 保留引擎，CLI 標 deprecated |

### 🔴 移除候選（確認後才動）

| 功能 | 理由 | 風險 |
|---|---|---|
| `race`（agent race） | v02 內；團隊平行分工＋評測已覆蓋「多 Bot 比賽」需求；使用情境窄 | 中：有人可能拿來比模型，建議先 deprecated 一版觀察 |
| `evidence` CLI 獨立指令 | 證據門保留，但獨立指令與 task detail 重疊 | 低 |
| `patience` 獨立指令 | 卡住耐心設定併入設定頁即可 | 低 |
| `usage` 與 `cost` 雙指令 | 同一件事兩個名字 | 低，留別名一版 |

### ⚪ 明確不砍（即使看起來小）

- `doctor/health`：同事自救與支援排查的命脈。
- `worktree/review`：工程師同事的真需求，Orca 對照的核心。
- `goal`：與會議/團隊分工清楚，驗收證據是差異化。
- 節慶/舞台主題（聖誕、K-pop Neon）：成本低、傳播價值高，屬 Gallery 內容不是功能負擔。
- 時鐘/CPU/RAM/番茄鐘 Mod：Gallery 內容，沙箱隔離，維護成本近零。

## 導覽簡化提案

現況側邊欄 15 個 view。提案收斂為兩層：

**第一層（同事每天用）**：首頁（辦公室）、對話、需要你、空間、Gallery
**第二層（進階，收合）**：協作（團隊/會議/目標）、成果與技能（成果庫/技能工坊/評測）、
自動化（觸發器/巡邏/排程）、專案、任務、成本、設定（MCP/版面/Mod）

名詞從 16+ 降到第一層 5 個；功能一個不少，只是分層。
⌘K 命令面板維持全功能搜尋，進階使用者不受影響。

## 執行節奏（等確認）

1. **v0.10.x**：導覽分層＋合併入口（技能/外觀/成本/自動化），deprecated 標記＋UI 隱藏。
2. **v0.11**：移除已 deprecated 一版的 CLI 入口（tour/tui/registry/host/jira 直連），state 遷移自動化。
3. 每步附遷移說明進 CHANGELOG 與貓咪小幫手 FAQ；skill 同步。

## 待 Yuting 決定

1. `race` 直接 deprecated，還是保留給比模型用？
2. SSH host/registry 是標 experimental 留著，還是砍？
3. 導覽分層的第一層五個（首頁/對話/需要你/空間/Gallery）對嗎？
4. 自動化合併的 state 遷移可以接受嗎（觸發器設定自動轉換）？
