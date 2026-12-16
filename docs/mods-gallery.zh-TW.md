# 🛍️ Gallery 與沙箱 Mod（離線內建）

公司 VM 連不到外網/GitHub 也沒關係：Gallery 目錄全部內建在程式裡，
一鍵安裝、零網路。內容是原創受啟發作品（辦公室/看板/聊天頻道/
任務控制/牧場等 layout 類別、agent 卡片/CI 儀表等 mod 類別、
catppuccin/tokyo-night 等主題色系），無第三方素材、程式碼或商標。

## Gallery 目錄（46 個）

- **版面 layout ×12**：辦公室、看板、聊天頻道、任務控制、牧場、
  復古 98、太空站、賽博城市、咖啡館、報紙、聖誕節慶、K-pop Neon
- **Mod ×14**：Bot 卡片、CI 儀表、Git 面板、圖片檢視、規格看板、
  用量儀表、技能分享、會議紀錄、時鐘、筆記、時鐘（類比/多時區）、
  CPU/RAM（`read:system`）、番茄鐘（25/5 可調、提醒、今日顆數）、
  LiteLLM Token 用量（`read:litellm`，週預算預設 US$500 可在成本中心改）
- **主題 theme ×16**：Catppuccin、Tokyo Night、Gruvbox、Solarized、
  Kanagawa、Rosé Pine、Vesper，各含淺色版（原創近似配色），
  加聖誕節慶、K-pop Neon
- **空間 space ×4**：Sprint 看板、會議追蹤、專案儀表板、資料探索器
  （見 [spaces.zh-TW.md](spaces.zh-TW.md)）

## 安裝後截圖（代表項目，示範資料）

| 項目 | 安裝套用後 |
|---|---|
| 版面：看板（團隊任務板＋需要你＋任務） | ![版面：看板（團隊任務板＋需要你＋任務）](screenshots/gallery-layout-board.svg) |
| 版面：聊天頻道（對話＋Bot 卡片 mod＋需要你） | ![版面：聊天頻道（對話＋Bot 卡片 mod＋需要你）](screenshots/gallery-layout-chat.svg) |
| 版面：任務控制（辦公室＋用量 mod＋成本中心） | ![版面：任務控制（辦公室＋用量 mod＋成本中心）](screenshots/gallery-layout-mission.svg) |
| 版面：牧場（辦公室地圖＋首頁四區） | ![版面：牧場（辦公室地圖＋首頁四區）](screenshots/gallery-layout-pasture.svg) |
| 版面：復古 98（懷舊視窗＋時鐘 mod） | ![版面：復古 98（懷舊視窗＋時鐘 mod）](screenshots/gallery-layout-retro98.svg) |
| 版面：太空站（艦橋辦公室＋會議紀錄 mod） | ![版面：太空站（艦橋辦公室＋會議紀錄 mod）](screenshots/gallery-layout-starship.svg) |
| 版面：賽博城市（辦公室＋CI mod＋任務） | ![版面：賽博城市（辦公室＋CI mod＋任務）](screenshots/gallery-layout-cyber-city.svg) |
| Mod：Bot 卡片 | ![Mod：Bot 卡片](screenshots/gallery-mod-agent-cards.svg) |
| Mod：CI 儀表 | ![Mod：CI 儀表](screenshots/gallery-mod-ci-dashboard.svg) |
| Mod：用量儀表 | ![Mod：用量儀表](screenshots/gallery-mod-usage-dashboard.svg) |
| Mod：筆記 | ![Mod：筆記](screenshots/gallery-mod-notes.svg) |
| 主題：Catppuccin | ![主題：Catppuccin](screenshots/gallery-theme-catppuccin.svg) |
| 主題：Tokyo Night | ![主題：Tokyo Night](screenshots/gallery-theme-tokyo-night.svg) |
| 主題：Gruvbox | ![主題：Gruvbox](screenshots/gallery-theme-gruvbox.svg) |
| 空間：Sprint 看板 | ![Bot 空間](screenshots/spaces.svg) |
| Mod：時鐘/CPU-RAM/番茄鐘/LiteLLM 用量 | ![Gallery 新 mod](screenshots/gallery-mods-v010.svg) |
| 主題+版面：聖誕節慶 | ![聖誕節慶首頁](screenshots/christmas.svg) |
| 主題+版面：K-pop Neon | ![K-pop Neon 舞台](screenshots/kpop-neon.svg) |

Web：左側邊欄「🛍️ Gallery」搜尋/分類/預覽/一鍵安裝/移除。
CLI：

```sh
herdingcats gallery list [--kind layout|mod|theme|space]
herdingcats gallery install <id>      # 例如 mod-agent-cards
herdingcats gallery uninstall <id>
```

## Mod 沙箱與權限

Mod 是 `~/.herdingcats/mods/<name>/` 資料夾：`mod.json`（manifest）+
`main.js`。和 herdr app 的無沙箱 mod 不同，HerdingCats mod 跑在
`sandbox="allow-scripts"` iframe（null origin）+ CSP `connect-src 'none'`：

- **不能**連網、讀檔、執行程式、讀 cookie/localStorage、碰父頁面
- 唯一出口是 `window.hc.call(method, params)` 權限橋；host 驗證
  訊息來自該 mod 的 iframe，server 再依 manifest 宣告權限檢查一次
- 安裝前列出權限讓你核准；隨時可停用/移除；改 main.js 自動 hot-reload
- 放進版面：在 layout JSON 加 `{"type":"block","block":"mod:agent-cards"}`

權限：`read:bots`、`read:tasks`、`read:inbox`、`read:cost`、
`read:meetings`、`read:artifacts`、`read:skills`、`read:system`
（CPU/RAM/Go runtime）、`read:litellm`（LiteLLM 用量，金鑰只在
server 端）、`action:approve`、`action:chat`、`action:meeting`、
`storage`（每 mod 獨立小空間）。

寫自己的 mod：

```json
// mods/hello/mod.json
{"name":"hello","label":"哈囉","emoji":"👋","version":"1.0.0",
 "permissions":["read:bots"],"height":240}
```

```js
// mods/hello/main.js — #app 是你的畫布，hc.call 是唯一出口
hc.call('bots').then(function (bots) {
  document.getElementById('app').textContent =
    '團隊有 ' + bots.length + ' 位 Bot 👋';
});
```

```sh
herdingcats mod list|check [name]|enable|disable|remove <name>
```

## 公司私有 Git 分享（GitLab/Azure）

匯出 pack JSON，commit 到公司私有 repo；同事用網址或檔案匯入。
安裝前一定先審查：宣告權限、JS 警告（fetch/eval/parent 存取等）、
來源；有風險提醒時要明確確認才安裝。永遠不需要 GitHub/外網。

```sh
herdingcats gallery export mod agent-cards > agent-cards.pack.json
herdingcats gallery import https://gitlab.company.local/team/packs/-/raw/main/agent-cards.pack.json
herdingcats gallery import C:\packs\my-mod        # 本機資料夾
herdingcats gallery import ./my-mod.zip --yes     # zip：mod.json+main.js
herdingcats mod install ./my-mod                  # 只裝 mod 的捷徑
```

Pack 格式（`herdingcats-pack`）：`{format, kind: mod|layout|theme, name,
manifest, files:{"main.js": "..."}}`，layout/theme 則帶 `layout`/`theme`
欄位。Zip 匯入擋路徑穿越（`..`、絕對路徑）、檔案數與大小上限；
雲端 metadata 網址直接拒絕。

## API

- `GET /api/gallery`、`POST /api/gallery/install|uninstall|import|export`
- `GET /api/mods`、`GET /api/mods/<name>/code|check`
- `POST /api/mods/<name>/call|enable|disable|remove`

誠實 partial：JS 審查是啟發式掃描（沙箱+CSP+server 權限檢查才是
真正邊界）；mod 不能連網，所以天氣類 mod 只顯示時鐘並明講離線無資料。

## 安全（匯入/匯出/mod）

- 私有 GitLab/Azure 網址匯入：私有/loopback/link-local 位址預設拒絕
  （SSRF 防護，DNS 解析後檢查、redirect 逐跳重驗）；確認信任該主機後，
  以 `--yes --allow-private-host <host>`（或網頁確認對話框）只放行該主機。
  Metadata endpoint 永遠拒絕。
- `gallery export` 名稱必須是合法 id（主題名不可含路徑字元）。
- Pack 匯出（mod/layout/theme/space）會跑分享機密掃描（v0.17.1）：
  疑似機密（密碼標籤、DB 連線字串、hex 金鑰、sig/auth 網址參數等）
  先擋下並列出類型，清理或明確確認（CLI `--yes`、Web confirm）才匯出。
- Mod 不能核准自己觸發的工作；bridge 呼叫有速率上限；停用的 mod
  不會被載入/掛載；讀取權限（`read:*`）安裝時和動作權限一樣會警告確認。
