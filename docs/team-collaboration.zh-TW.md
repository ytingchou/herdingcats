# 團隊協作：共享任務板＋平行分工

給一群 Bot 一個目標，它們自己分工：協調者把目標拆成任務放上**共享任務板**，
獨立的任務**平行進行**，相依的任務等前一位 Bot 交接（摘要＋成果＋證據）後再開始。
你不用逐一派工，也不用在 Bot 之間複製貼上。

## 怎麼用（網頁）

1. 點上方「👥 團隊協作」分頁，選團隊（例如 Engineering Team）。
2. 用中文打目標，例如：「開發 Airflow DAG 執行狀態監控頁面，前端 Next.js，後端 Spring Boot」。
3. 按「🚀 開始團隊協作」。任務板即時顯示每位 Bot 的任務狀態
   （待辦／進行中／等待／完成／失敗／需要你），聊天室即時串流每位 Bot 的進度與交接。
4. 隨時插話：
   - `@frontend-engineer 表格改成 AG Grid` — 只調整這位 Bot（正在跑的即時傳達，
     還沒開始的任務會遵守）。
   - `先不要引入 Redis` — 全隊調整，套用到未開始的任務。
   - `@code-reviewer 新增檢查 timeout 處理` — 新增一個任務給這位 Bot。
5. 可暫停／繼續／取消全部、取消單一任務、把未開始的任務改派給另一位 Bot。
6. 完成後協調者彙整：每位 Bot 的貢獻、證據、未解決事項（自動進「🔔 需要你」收件匣）。
   歷史執行可隨時點開重看任務板與聊天紀錄。

## 怎麼用（CLI）

```bash
herdingcats team run "開發監控頁面，前端 Next.js，後端 Spring Boot" --group engineering-team
herdingcats team run "<目標>" --bots architect,frontend-engineer,python-engineer --parallel 3 --budget 200000
herdingcats team run "<目標>" --group engineering-team --plan   # 只拆解看任務板，不執行
herdingcats team board <run-id>        # 看共享任務板
herdingcats team list                  # 歷史執行
herdingcats team pause|resume|cancel <run-id>
herdingcats team say <run-id> "@frontend-engineer 表格改成 AG Grid"
herdingcats team reassign <run-id> <task-id> <bot-id>
```

## 分工怎麼拆

拆解是**規則式**（依成員角色＋目標關鍵字），不是假裝模型規劃：

- 複雜目標先由協調者拆解需求與驗收條件。
- 架構設計與畫面設計**平行**；前端／後端實作等兩者交接後**平行**進行；
  整合驗證與 Code review 等實作完成後**平行**。
- 自訂 Bot 團隊：每位成員負責自己專業部分平行進行，協調者最後彙整。

## 安全上限（程式強制）

- 平行上限（預設 3，最多 8）、任務上限 12、成員上限 12、最大協作輪數（防無限迴圈）。
- **重複工作偵測**：很像的任務會警告；同一位 Bot 的重複任務自動移除。
- **檔案衝突**：宣告碰同一檔案的任務不會同時跑（序列化＋警告）；在 Git 專案裡
  每個任務各自開 worktree 隔離；若兩位 Bot 都改了同一檔案，合併前會進收件匣要求 review。
- **預算**：`--budget <tokens>` 達到上限先暫停進收件匣，你確認後才繼續花。
  （用量只計 Pi 回報的數字；DEMO 模式不編造用量。）
- 信任階梯、證據門、卡住偵測照常適用於每個子任務。
- Bot 之間只透過任務板交接（摘要＋成果＋證據），不會無限互聊燒額度。

## 誠實限制

- 拆解是規則式；目標寫得越具體（前端/後端/技術棧），分工越準。
- 暫停／插話／改派在**同一個程序**（網頁開著時）即時生效；從另一個終端機
  下 `team pause` 只會更新紀錄狀態，不會中斷網頁程序裡正在跑的任務。
- DEMO 練習模式會平行示範全流程並明確標示，不會真的改檔案。
- 真實 Pi 平行執行尚未實機驗證（事件形狀為防禦式解析）。
