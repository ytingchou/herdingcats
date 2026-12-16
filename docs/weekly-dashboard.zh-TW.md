# 每週週報 dashboard（v0.20.0）

新手引導時，週報 Bot 會詢問：是否根據 Pi coding agent 的 session
log 建立每週週報 dashboard 空間？

- 資料來源：本機 `~/.pi/agent/sessions/**/*.jsonl`（可用
  `HERDINGCATS_PI_SESSIONS` 覆寫），只讀本機、內容去敏、不外傳；
  找不到 log 會誠實說明，空間先建好、之後自動長出來。
- 週的定義：**星期天為第一天**。標籤格式 `W`＋西元年個位數＋
  今年第幾週（兩位數），例如 2026 年第 51 週（12/13 週日起）是
  **W651**；含 1/1 的那週是新年 W601。
- 空間預設列出**近四週**週報；點開每一週看 session 數、訊息數、
  專案、任務（你的提問）與重點。
- 自動更新：每週日 09:00 排程＋開啟空間時過期自動刷新。
- 指令：`herdingcats onboarding weekly-dashboard`（`--no` 關閉、
  `refresh` 立即更新）。
