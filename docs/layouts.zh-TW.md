# 🧩 版面檔案（layouts）：窗格樹 JSON，改檔即時生效

版面不是寫死在程式裡的：每個版面是 `~/.herdingcats/layouts/<name>.json`
（`HERDINGCATS_HOME/layouts/`），一份 **row / column / stack / block 窗格樹**。
改完存檔，網頁自動 **hot-reload**（前端每 3 秒輪詢 `/api/layouts/active`
的 etag，變了就原地重排，不用重新整理）。coding agent 可以直接寫新版面檔，
同資料夾的 `README.md` 就是給 agent 的編輯指南（init 時安裝，不覆寫你的修改）。

## 內建版面

| 名稱 | 樣子 |
|---|---|
| `classic` | 目前的樣子：左側邊欄＋首頁四區（辦公室在首頁裡開關） |
| `office-first` | 🏢 辦公室地圖佔主畫面，右邊分頁疊需要你／首頁四區／任務，貓咪小幫手是浮動抽屜 |
| `board` | 📋 團隊任務板＋（需要你／任務）三欄盯進度 |
| `chat-focus` | 💬 對話佔大半，右邊小辦公室＋首頁四區，需要你是浮動抽屜 |
| `retro98` | 🪟 復古視窗風（斜角邊框、青色桌面），文字塊＋辦公室＋首頁四區＋分頁欄 |

切換方式：右上角「🧩 版面」選單、`Ctrl+Shift+L` 輪切、或主題 prompt 打
「使用 office-first layout」「切換版面 board」。啟用中的版面存在 state，
重新開啟還是同一個。

## Schema

```json
{
  "name": "office-big",
  "label": "🏢 辦公室大",
  "description": "一句話說明",
  "version": 1,
  "style": "",
  "root": {"type": "row", "children": [
    {"type": "block", "block": "sidebar", "weight": 1, "min_w": 200},
    {"type": "block", "block": "office", "weight": 3.5},
    {"type": "column", "weight": 1.5, "children": [
      {"type": "block", "block": "inbox", "weight": 1},
      {"type": "block", "block": "tasks", "weight": 1}
    ]}
  ]},
  "floating": {"type": "block", "block": "cat-helper"}
}
```

- 節點：`row`（左右）、`column`（上下）、`stack`（分頁籤）、`block`（區塊）。
- `weight` 是 flex 比例（clamp 0.2–5），`min_w`/`min_h` 是最小尺寸
  （clamp 0–1200 / 0–900）。樹深度 ≤ 6、節點 ≤ 64、子節點 ≤ 8。
- block 加 `"floating": true`，或最外層 `floating` 欄位，會變成右側
  可開關的抽屜（左下角有開關鈕）。
- `style` 目前只有 `""` 或 `"retro98"`。
- 可用 block：`sidebar`、`office`、`home-zones`、`chat`、`team-board`、
  `inbox`、`tasks`、`artifacts`、`cost`、`cat-helper`、`text`。
  除了 `text`，每個 block 只能出現一次（它們是搬移既有 DOM 區塊，
  狀態與事件都保留；不在版面裡的頁面照常從側邊欄開，會暫時回到經典欄位）。
- `text` block：`{"type":"block","block":"text","title":"標題","text":"內文"}`，
  **純文字**。`label`/`title`/`text` 含 `< >` 或 script 字樣會被驗證擋下，
  渲染也只用 `textContent`，版面檔無法注入 HTML/script。

## 寫壞了怎麼辦（不會白畫面）

- 啟用中的版面檔變成不合法：API 自動退回內建 `classic` 並回傳
  `error`（列出所有問題），UI 跳 toast 說明；修好存檔就自動切回來。
- 切換/匯入不合法版面：直接拒絕並列出問題清單，不會套用。
- 逃生門：版面選單「🐱 重置回經典」，或 `POST /api/layouts/reset`。

## API

| Endpoint | 說明 |
|---|---|
| `GET /api/layouts` | 清單（label/valid/builtin/active）＋目前版面 |
| `GET /api/layouts/active` | 目前版面樹＋`etag`/`version`＋`error`（hot-reload 輪詢） |
| `POST /api/layouts/switch` | `{"name":"board"}` |
| `POST /api/layouts/export` | `{"name":"board"}` → 版面 JSON（可分享） |
| `POST /api/layouts/import` | `{"name":"mine","layout":{...}}` 或 `{"content":"<json>"}`，驗證＋clamp 後寫入並套用 |
| `POST /api/layouts/reset` | 回到 `classic` |
| `POST /api/office/desk-order` | `{"order":["bot-id",...]}` 辦公室座位順序 |

## 辦公室補完（canvas）

- **休息區社交**：閒置 Bot 會輪流打瞌睡（Zzz）、喝咖啡、看書，或跟附近
  閒置的 Bot 聊天（繁中閒聊泡泡，deterministic 輪替，不是 AI 發言）。
- **點 Bot 開卡片**（不再直接跳對話）：狀態、目前任務、對話記憶 %、
  模型（不知道就老實寫未知）、需要你決定的事可直接核准／拒絕／回答
  （走既有 inbox API，候選記憶走 growth API）、開對話按鈕。
- **拖曳換座位**：拖 Bot 或桌子到另一張桌子放開就互換座位，
  存進 state 的 `desk_order`，重新整理也一樣。
- **場景裝飾**：cafe（菜單板、吊燈）、starship/space（艦橋／Ready Room、
  星空、艦名）、cyberpunk（霓虹招牌、雨）、retro（CRT 掃描線、98 視窗）、
  holiday（聖誕樹燈、燈串、聖誕帽）等 variant 各有房間名與裝飾；
  主題 prompt 可打「星艦」「賽博龐克霓虹」「節慶小屋」「復古 98」。
- **桌上螢幕**：忙碌顯示任務片段、需要你閃 `APPROVE?`、閒置是螢幕保護圖案。
- **委派幫手**：跑委派子任務（`parent_id`）的 Bot 會站在父任務 Bot 桌邊，
  虛線連回父桌；沒有委派資料時不假裝（會議／團隊仍圍會議桌）。

![版面選單與 office-first（示範資料）](screenshots/layout-switcher.svg)

![辦公室 Bot 卡片（示範資料）](screenshots/office-card.svg)

![休息區社交：打瞌睡、閒聊泡泡（示範資料）](screenshots/office-lounge.svg)
