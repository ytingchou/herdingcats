# Bot 空間（Spaces）

空間是住在側邊欄的互動小 app：Bot 或你一句話建立，資料表持久化存本機，
人和 Bot 都能讀寫，Bot 之後可持續更新。它是「成果庫版本 + mod 沙箱權限 +
版面承載 + Gallery 離線分享」的合體。

## 建立

- Web：左側「🪟 空間」打一句話（例如「幫我做一個 sprint 看板」），或點範本：
  Sprint 看板、會議追蹤、專案儀表板、資料探索器（貼 CSV 匯入）。
- 成果庫：任何成果點「🪟 一鍵變空間」（預設不給 `action:chat`；要讓空間請 Bot 做事，CLI 加 `--allow-chat` 明確開啟，v0.17.1）。
- Gallery：「🪟 空間」分類一鍵安裝範本（離線）。
- CLI：`herdingcats space create "一句話"`、`space template <id>`、
  `space from-artifact <artifact-id>`。
- Pi 工具：`create_space`、`read_space`、`update_space_data`。

## 資料與權限

- 空間宣告資料表（名稱/標籤/欄位）；自己的資料不用宣告權限。
- 額外權限要宣告：`read:tasks`、`read:inbox`、`action:chat`，server 端強制。
- 儲存：`~/.herdingcats/spaces/<id>/{space.json,index.html,data.json,versions.json}`。
- 上限：HTML 512KB、資料表 ≤12、欄位 ≤24、每表 ≤2000 列、單列 ≤32KB、kv ≤200 key；橋接速率上限 askBot 10/分鐘、寫入 60/分鐘、讀取 120/分鐘（v0.17.1）；
  未宣告欄位會被拒絕。
- 版本：每次資料更新前自動 snapshot（保留 20 版），Web「🕘 版本」可還原，
  還原前也會先備份目前狀態。CLI `space restore <id> <version>`。

## 沙箱橋

空間跑在 `sandbox="allow-scripts"` iframe（null origin、CSP
`connect-src 'none'`）：不能連網、讀檔、執行程式。唯一出口是
`window.hc.space.*`，host 驗證訊息來源 iframe，server 再驗權限：

- `tables()`、`list(table)`、`insert(table,row)`、`update(table,id,patch)`、
  `remove(table,id)`、`kvGet(key)`、`kvSet(key,value)`
- `tasks()`（需 `read:tasks`）、`inbox()`（需 `read:inbox`）、
  `askBot(bot,prompt)`（需 `action:chat`）

Bot 更新資料：CLI `space update-data <id> --table t --rows-json '[...]'`、
Web API `POST /api/spaces/<id>/data`，或 Pi 工具 `update_space_data`。

## 版面與分享

- 版面區塊 `"space:<id>"` 可把空間放進任何 layout 窗格。
- 分享：Web「📦 匯出 pack」（預設不含資料；含資料會先掃描機密，疑似機密擋下），
  存成 JSON commit 到公司私有 GitLab/Azure；同事在 Gallery 私有匯入區貼
  私有網址或選本機檔案/資料夾/.zip，先審查權限再安裝。公司 VM 不需連外網。
- CLI：`space list|show|data|delete|export [--with-data] [--yes]`（匯出機密掃描擋下時，確認後加 `--yes`）。

## API

`GET /api/spaces`、`POST /api/spaces/create|from-artifact`、
`GET /api/spaces/<id>|<id>/code|<id>/versions`、
`POST /api/spaces/<id>/call|data|restore|delete|export`。

## 誠實限制

v1 不做即時多人協作、雲端同步、連外網、任意後端程式碼；一句話建立是
關鍵字選範本（規則式），不是模型生成任意 app。含資料匯出的機密掃描是
pattern-based，不保證自創格式機密。
