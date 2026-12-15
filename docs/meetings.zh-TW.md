# Bot 自主會議（Meetings）

給一個議題，Bot 們自己開會討論、投票、做決策，並把決策變成真的任務。
你可以在會議室即時觀看、隨時插話、停止或否決。

![Bot 會議即時觀看](screenshots/meeting-live.png)

## 怎麼開一場會議

### Web 介面（推薦）

左側邊欄「🗣️ Bot 會議」：輸入議題，參加者留空會依議題關鍵字/角色自動挑
相關 Bot（主席預設統籌 Chief of Staff），按「🚀 開始會議」就進會議室即時看：

- 座位列：每位 Bot 的頭像，發言中的會高亮（🎤 發言中）
- 階段列：📋 議程 → 💡 提案 → 🔍 批判 → ✏️ 修訂 → 🗳️ 投票 → ⚖️ 決策
- 提案卡、票數（贊成/反對/棄權）、發言泡泡即時串流（SSE）
- 插話框：下一位發言的 Bot 會看到並回應
- 🛑 停止會議／🚫 否決決策行動
- 過去的會議可以點開重播完整紀錄
- 首頁辦公室場景中，開會中的 Bot 會圍在會議桌，桌上顯示目前發言者與
  發言泡泡，點會議桌直接進會議室

### CLI

```sh
herdingcats meeting start "要不要把登入逾時改成 8 小時"
herdingcats meeting start "前端改版方案" --bots architect,frontend-engineer,verification-engineer --chair chief-of-staff
herdingcats meeting start "議題" --agenda "背景;方案;決策" --max-rounds 2 --budget 200000 --time-limit 1800
herdingcats meeting start "議題" --async        # 背景跑，watch 看
herdingcats meeting list
herdingcats meeting show <meeting-id>
herdingcats meeting watch <meeting-id>          # 即時印發言（跨程序也可，讀 state）
herdingcats meeting interject <meeting-id> "預算不能超過一萬元"
herdingcats meeting stop <meeting-id>
herdingcats meeting veto <meeting-id>
```

## 會議流程

1. **議程**：主席開場，說明議題、議程與決策方式。
2. **提案**：每位參加者提出方案，附「行動：…（負責：bot-id）」。
3. **批判**：互相指出風險、缺漏、錯誤假設（可多輪，`--max-rounds` 1–3）。
4. **修訂**：依批判修訂提案與行動。
5. **投票**：每位參加者贊成/反對/棄權（`VOTE: approve|reject|abstain`，
   中英文關鍵字都可解析；解析不出來算棄權，不亂猜）。
6. **決策**：多數決。平手時主席裁決發言；主席棄權、或平手且含高風險
   行動時，升級到「🔔 需要你」等你決定，核准前不執行任何行動。

每一次發言都是一件真的 Bot 任務（source=`meeting`），有完整的任務紀錄；
發言上下文包含議題、議程、先前發言摘要與你的插話。

## 決策行動與風險分級

通過的決策會把提案中的「行動：」項目變成任務（上限 6 個），依風險分級：

| 風險 | 判斷 | 處理 |
| --- | --- | --- |
| 低風險 | 一般整理、驗證、實作、回報 | 自動建立並執行任務 |
| 高風險 | 破壞性（刪除/清空/drop…）、花費/付款、對外/正式環境、憑證/權限關鍵字 | 建立任務但先擱置（WaitingForHuman），進「需要你」核准後才執行 |

核准高風險行動：Web「需要你」按核准，或 `herdingcats inbox approve <id>`。
否決（veto）會取消尚未執行的行動任務；已完成的行動不會自動還原。

會議紀錄（議程、發言、提案、投票、決策、行動、插話）自動存進成果庫，
是版本化的 artifact，升級決策核准後會再加一個版本。

## Bot 提議開會

Bot（巡邏/今日建議等路徑）可以提議開會，但不會自己開始：

```sh
herdingcats meeting propose "要不要加快取" --by architect --bots architect,code-reviewer
# 或 API：POST /api/meetings/propose {topic, participants, chair, by, reason}
```

提議會進「需要你」收件匣；核准（`inbox approve <id>` 或 Web 按核准）才開始
會議，拒絕就取消。

## 安全上限

- 參加者上限 8 位；批判/修訂最多 3 輪；發言次數有上限（依人數/輪數計算，
  硬上限 120）；預設時間上限 30 分鐘（`--time-limit` 秒）。
- `--budget <tokens>`：用量有回報時強制停止；provider 沒回報用量時，
  會議會老實標示「預算無法強制」，改以發言/時間上限把關，不編數字。
- 同一位 Bot 連續重複同一段發言 3 次會判定迴圈並停止。
- 你隨時可以插話、停止、否決。停止會取消目前發言的執行。

## DEMO 練習模式

還沒連上 AI 時，會議照常跑完整流程讓你熟悉操作：發言是標示
`[DEMO 模擬發言]` 的模擬內容，投票與決策照規則走，低風險行動會建立
DEMO 任務。連上 AI（Pi/LiteLLM）後自動變成真實 Bot 發言。

## API

全部在 `/api/` 下，需要 token（`X-HC-Token` header；SSE 可用 `?token=`）：

- `GET meetings` — 會議清單
- `POST meetings {topic, participants?, chair?, agenda?, max_rounds?, budget_tokens?, time_limit_sec?}` — 開始會議
- `POST meetings/propose {topic, participants?, chair?, by?, reason?}` — Bot 提議（進需要你）
- `GET meetings/<id>` — 會議詳情（含 bots meta、tally）
- `GET meetings/<id>/events` — SSE：連上先重播已存發言/投票/決策，再即時
  串流 `speech|phase|vote|decision|action|interjection|heartbeat|done`
- `POST meetings/<id>/interject {text}` / `stop` / `veto`

## 誠實的限制

- 會議在啟動它的程序裡執行（Web 介面開著，或 CLI `meeting start`）。
  跨程序 `meeting watch` 可以看（讀 state），但跨程序 stop/veto 是
  best-effort：紀錄會寫入，正在跑的程序不會即時收到。
- 風險分級是關鍵字規則，不是語意判斷；不確定時請用插話/否決把關，
  高風險關鍵字清單在 `internal/core/meeting.go` 的 `meetingHighRiskRules`。
- 真實 Pi 發言品質取決於模型；投票解析不出來一律算棄權。
