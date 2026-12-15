# Context 管理＋Goal Mode

## 為什麼需要 Context 管理？

跟 Bot 聊太久，對話塞滿工具輸出和舊訊息，Bot 會開始變笨、忘記重點
（所謂 Dumb Zone）。HerdingCats 自動管理，你永遠跟同一位 Bot 聊，
不用重新交代背景。

## 對話記憶儀表

打開任一 Bot 的對話，上方會顯示：

> 🧠 對話記憶：第 2 段 · 18 輪 · 約 62,000 / 200,000 tokens（31%，🟢 健康，估算值）

- 用量優先用 Pi 回報的數字；拿不到時用字數估算，並明寫「估算值」，
  絕不假裝是實測。
- Context 大小優先讀 `pi --list-models` 的模型資訊，否則用預設 200k，
  也可在設定或 `context show <bot> --window 1000000` 調整。

## 自動門檻（不用你操心）

| 使用率 | 系統自動做什麼 |
|---|---|
| 40% | 清理舊的工具輸出與過長回覆 |
| 60% | 整理交接摘要：決策、相關檔案、未解問題、下一步 |
| 70% | 自動開新段落，把交接摘要帶進下一句對話 |

開新段落時只會有一行小提示，你可以按「📜 看交接摘要」檢查 Bot
記住了什麼。門檻可在設定調整（預設 40/60/70，之後依模型實測微調）。

## 手動按鈕

- **🧹 整理記憶**：立刻把舊對話濃縮成交接摘要。
- **🌱 開新段落**：換新對話段落，重點自動帶過去。
- **🕶️ 暫時對話**：這段對話不寫入記憶、不產生待確認記憶。
  CLI：`herdingcats chat <bot> "..." --temporary`
- **📜 看交接摘要**：查看 Bot 目前記住的重點。

CLI：`herdingcats context show|compact|rotate|handoff <bot>`

## 五層記憶

在 Bot 的「個性與記憶」與 `context show` 可以看到五層標籤：

| 層 | 內容 | 分享 |
|---|---|---|
| 🧵 工作記憶 | 當前對話段落與交接摘要 | 不分享 |
| 🔒 個人記憶 | 這位 Bot 記住的你的偏好 | **預設永不分享** |
| 📁 專案記憶 | 專案筆記，同專案所有 Bot 共用 | 同專案共用 |
| 👥 團隊記憶 | `~/.herdingcats/TEAM.md`（一行一條規範，自己建立才生效） | opt-in |
| 🎓 技能記憶 | 教一次就會的已驗證流程 | 分享 Bot 時可選 |

例如在 TEAM.md 寫「前端都用 Next.js App Router、表格用 AG Grid」，
之後新建的 Frontend Bot 也會知道。

對話段落依 Bot＋專案保存；程式重新啟動後段落保留，中斷的工作會
誠實標示並可直接續聊或重跑。

---

# Goal Mode（目標模式）

交代成果，Bot 自己做到驗收：

> 在這個 Repo 建立登入功能，完成前後端整合、單元測試及 API 文件。

## 流程

1. **建立草稿**（網頁 🎯 目標頁籤，或 CLI）：
   `herdingcats goal new "建立登入功能…" --bot assistant --run`
   系統先列**驗收條件**（可編輯）和**子任務計畫**
   （需求分析 → 實作 → 測試驗證 → Review），你確認後才開始。
2. **執行**：子任務逐一進行，每步留 checkpoint。只在需要你決定、
   超過 Token 預算或時間上限時才找你（進「需要你」收件匣）。
3. **失敗換做法**：子任務失敗會自動換一位 Bot（或快速模型）重試一次，
   先分析上次失敗原因；再失敗才請你決定。
4. **無進展偵測**：子任務跑太久會通知你，但不會自動殺掉。
5. **暫停/續跑**：隨時暫停；程式重啟後目標誠實標為暫停，可續跑。
6. **驗收報告**：逐項 ✅/❌ 附證據——驗證指令的 exit code 與輸出、
   diff、或你的親自確認。沒有證據的條件不會假裝通過，會請你確認。

## 驗收條件與證據

- `--criteria "登入功能完成;測試通過"` 自訂條件（分號分隔）。
- `--evidence-cmd "go test ./..."` 指定驗證指令，第一項條件以指令
  結果為證據。
- 需要人工確認的條件（例如畫面操作），完成後按「確認通過」，
  或 `herdingcats goal confirm <goal-id> <criterion-id>`。

## 預算與時間

- `--budget-tokens 500000`：超過預算先停下來問你，不會默默燒額度。
- `--time-limit 120`：時間上限（分鐘），超過先問你。
- Token 用量優先用 Pi 回報，否則估算並標示。

## CLI 一覽

```
herdingcats goal new "<成果>" [--bot X] [--group Y] [--budget-tokens N]
                              [--time-limit 分鐘] [--criteria "a;b"]
                              [--evidence-cmd "..."] [--run]
herdingcats goal list | show <id> | report <id>
herdingcats goal run|resume <id> [--budget-tokens N] [--time-limit 分鐘]
herdingcats goal pause|cancel <id>
herdingcats goal confirm <id> <criterion-id>
```

## 誠實限制

- 真實 Pi 的 usage 欄位形狀尚未實機驗證；拿不到時用量為估算值並標示。
- 交接摘要是規則式整理（不額外花模型 token），隱晦的決策可能抓不到，
  可用「記住這件事」手動補進個人記憶。
- Goal 子任務目前循序執行（平行分工請用團隊協作任務板）。
