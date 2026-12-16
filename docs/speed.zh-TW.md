# 速度優化（v0.26.0）

## 任務複雜度分類與路由

每個任務先用透明規則分類（不是模型判斷）：任務長度、行數、程式碼區塊、
編號步驟、問題數、架構/除錯/重構/遷移/效能/資安/多步驟等關鍵字（中英）、
附件數。結果分 simple / medium / complex，理由記錄在 task/job 上，
對話開頭與任務詳情都看得到。

- simple / medium：快速/便宜模型先跑，失敗自動升級主力模型（cheap-first）。
- complex：主力模型先跑，失敗才退快速模型（strong-first）——複雜任務
  不先浪費一輪便宜模型。
- 沒設定快速模型時單一模型執行，理由會明說；bot.yaml 的 models 清單
  （便宜→貴）複雜任務會反轉順序。

## 延遲量測（誠實數字）

每次模型嘗試量測首字時間（第一個文字 delta）與總時間，存最近 500 筆
樣本（state.json）。`herdingcats speed`、成本中心「⚡ 速度儀表」卡、
`GET /api/speed` 顯示各模型 p50/p95 首字/總時、樣本數、成功/失敗。
沒有樣本就顯示「尚無延遲樣本（unavailable）」，不編數字；DEMO 嘗試
標 mode=demo，不冒充真模型速度。失敗在首字之前時首字欄位是無資料，
不是 0。

## Context 修剪與快取

注入的 context 分段設上限（對話 6000、交接 3000、結構化記憶 1600、
Bot 記憶 1600、專案 4500、MCP 提示 1200、Bot 指令 9000 字），超限時
保留開頭 60% + 結尾 40%，中間標示省下字數；使用者自己的任務文字
永遠不修剪。組裝結果以 Bot + 任務雜湊 + 脈絡指紋（對話輪數/交接狀態/
記憶數量與更新時間/MEMORY.md 狀態/專案 context 雜湊）快取 60 秒；
記憶一寫入就主動失效，指紋變更也會自動失效。速度儀表顯示快取
命中/未命中與修剪省下字數（本次執行統計）。

## 平行執行（安全規則）

只有「確定唯讀且彼此獨立」的工作才平行（bounded errgroup-style，
stdlib 實作）：

- MCP tools/list 跨 server 平行查詢（上限 4）。
- MCP 批次呼叫 `POST /api/mcp/call-batch`：全部呼叫都確定唯讀
  （與核准門同一套 default-deny 分類，含 server annotations）才平行
  （上限 4）；只要有一個破壞性/未知工具，整批循序走核准門，
  平行永遠不繞過或重排需要核准的工作。同一個 stdio server 的呼叫
  仍被 client mutex 序列化，平行收益在跨 server。
- 會議投票階段平行（上限 3）：每位投票者拿到同一份脈絡快照
  （提案/批判/修訂，不含其他人的票），發言仍依參與者順序記錄。
  其他會議階段循序，因為發言彼此承接；會議行動循序，因為可能寫檔。
- 團隊任務原本就是 bounded 平行 + 檔案衝突序列化（team.go）。

## Pi 程序預熱池

網頁啟動時背景預熱 Pi RPC 程序（通用助理、主力模型；池大小 ≥2 時
也預熱快速模型），第一則訊息免付程序啟動成本。池 key =
binary+provider+model+workdir+session 名（herdingcats-<bot>）：
Pi 程序保留對話，所以只重用給同一位 Bot、同一目錄，永遠不跨 Bot，
暫時對話（temporary）完全不用池。

- `HERDINGCATS_PI_POOL=0` 停用；預設 1 = 每個 key 最多 1 個 idle
  程序（總 idle 上限 4 倍）；idle 5 分鐘過期
  （`HERDINGCATS_PI_POOL_IDLE_SEC` 可調）。
- checkout 做健康檢查（程序存活）；不健康/過期就丟棄並新 spawn。
- 只有乾淨 agent_end 且無錯誤才回池；錯誤/取消/逾時/未完成一律
  關閉程序、永不重用。池中程序閒置死亡時，prompt 未送出前會
  自動 fallback 新 spawn。
- 關閉網頁時池中程序一起關閉，不留孤兒程序。
- 誠實 partial：真 Pi 重用行為（同一 session 連續 prompt）在此環境
  無 Pi 可驗證，以 fake Pi fixture 測試（重用次數、錯誤後不重用、
  跨 Bot 不重用、停用/NoPool 各自 spawn）。

## 首字串流

- job 一開始就送出「思考中…（複雜度 · 路由：模型）」狀態。
- 第一個文字 delta 立刻送出，不等 30ms coalescing；後續 delta 才
  合併（512 字或 30ms flush，非文字事件立即 flush）。
- SSE 每個事件都 flush（X-Accel-Buffering: no）；前端繪製以
  requestAnimationFrame 批次 + 長回覆只畫尾段，避免 DOM 熱點。

## UI 效能

- 重型 view（空間/專案/技能）改為第一次開啟才載入（lazy），啟動只
  預載首頁 briefing；原本啟動 900ms 後五個 API 全打。
- 輪詢維持既有節制：health 30 秒、home 15 秒（只在首頁）、layout
  15 秒（只在非 legacy layout），全部 document.hidden 時暫停；
  對話 DOM 上限 240 個 bubble + content-visibility。
