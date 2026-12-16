# 分享 Bot 給同事（去敏＋快速匯入）

某個 Bot 很好用？把它分享給同事，對方一分鐘內就能在自己電腦上
建立一樣的 Bot，或把現有的同名 Bot 更新成你的版本。
分享前會自動檢查並移除機密與個人資料，**先列給你看，你確認才匯出**。

## 分享（Web 介面，最簡單）

1. 首頁 Bot 卡片按「📤 分享」（或勾選多位，按「分享勾選的 Bot」；
   群組卡片可以「分享群組」，連成員 Bot 一起分享）。
2. 看預覽：會分享什麼、不會分享什麼、去敏移除了什麼。
3. 可填顯示名稱（讓同事知道誰分享的），按「✅ 確認分享」。
4. 「⬇️ 下載分享檔」（`*.herdingcats-bot.json`）或「📋 複製分享碼」
   （`HC-BOT-1:` 開頭的一段文字，貼聊天/Email 都可以）。

## 匯入（Web 介面）

1. 按「📥 匯入 Bot」選檔案，或把分享檔拖進匯入區，
   或直接貼上分享碼（貼上時會自動跳預覽）。
2. 預覽會顯示：Bot 摘要、分享者、校驗碼是否正確、
   與本機現有 Bot 的差異（名稱/模型/技能/提示詞增刪行數）、
   匯入時又移除了什麼。
3. 選一個大按鈕：
   - **➕ 建立新的 Bot**：不覆蓋現有；id 撞名會自動改名（如 `my-helper-2`）。
   - **🔄 更新現有 Bot（先備份）**：更新同 id 的 Bot，更新前自動備份，
     完成後可按「↩️ 還原備份」。
   - 取消：什麼都不做。
4. 完成後按「💬 使用這個 Bot」直接開始聊。

匯入後信任等級一律是 supervised（重要動作需要你核准），
不會建立任何排程；你的記憶、排程、本機私人檔案都不會被動到。

## 終端機版

```bash
# 分享單一 / 多個 / 全部自訂 / 群組
herdingcats bot share my-helper --yes
herdingcats bot share bot-a,bot-b --code --author "小明" --yes
herdingcats bot share --all-custom --out my-bots.herdingcats-bot.json --yes
herdingcats group share engineering-team --yes

# 匯入（先預覽，再選建立或更新）
herdingcats bot import my-helper.herdingcats-bot.json --create
herdingcats bot import 'HC-BOT-1:...' --update

# 還原上次更新前的備份
herdingcats bot restore-backup my-helper
herdingcats group restore-backup engineering-team
```

不加 `--yes` / `--create` / `--update` 時會先印預覽（含去敏清單與差異），
在終端機互動確認；非互動環境會停在預覽，不會直接套用。

## 會分享什麼 / 絕不分享什麼

會分享：Bot 名稱、說明、角色、標籤、提示詞（SOUL/AGENTS）、範例、
技能與權限設定、模型偏好（**只有 provider/model 名稱**）、思考深度、
所屬群組名稱；群組分享另含群組定義與成員。

絕不分享：

- API Key、密碼、權杖、Authorization 標頭、私鑰
- 環境變數的值、MCP server 的 command/args/env/headers
- LiteLLM 網址與金鑰
- 個人記憶、任務與對話歷史、用量紀錄
- 個人路徑（`/home/你/`、`C:\Users\你\`）、email
- 信任等級、排程/巡邏設定
- Bot 資料夾裡的額外檔案（只匯出 SOUL/AGENTS/examples）

## 去敏怎麼運作

兩層防護：

1. **結構性排除**：只匯出已知的定義欄位；未知欄位、env、headers、
   MCP 設定、額外檔案一律不匯出，並在預覽中列出。
2. **機密掃描**：對每個匯出字串掃描 `sk-` 等已知金鑰格式、Bearer、
   credential 等設定、網址內帳密與金鑰參數、私鑰區塊、
   email、個人路徑、高亂度長字串，以及與本機機密設定相同的值；
   命中的內容換成 `[已移除]`，每一項都列在預覽裡（報告本身不含原值）。

匯入時會再掃描一次（防手工竄改的分享包），並驗證校驗碼；
校驗碼不符直接拒絕匯入。`env:變數名` 這種參照（只有名稱、沒有值）
會保留，方便同事在本機對應自己的環境變數。

## 格式

分享檔是版本化 JSON（`schema: herdingcats/bot-share/v1`），含
`exported_at`、選填 `author`、Bot 定義與 SHA-256 `checksum`。
分享碼是同一份 JSON 壓縮後 Base64，加上 `HC-BOT-1:` 前綴。
備份放在 `~/.herdingcats/backups/bots/<id>/<時間>/`。

---

# Bot sharing (English)

Share a good Bot with a colleague: they can create an identical Bot
locally, or update their existing one — after a preview with a diff.
Export is sanitized first (secrets, credentials, env values, MCP
secrets/args, personal paths, emails, memory, tasks, trust level,
schedules and usage never leave your machine), every redaction is
reported, and you confirm before anything is exported.

- Web UI: **Share** on a Bot card (or tick several / share a Group),
  then download the `*.herdingcats-bot.json` file or copy the
  `HC-BOT-1:` share code. Import by drag-drop, file picker, or paste;
  preview always comes first, then **Create new** (auto-renames on id
  collision) or **Update existing** (backs up first, rollback available).
- CLI: `herdingcats bot share <id> [--code] [--yes]`,
  `bot share --all-custom`, `group share <id>`,
  `bot import <file|HC-BOT-1:...> [--create|--update]`,
  `bot restore-backup <id>`.
- Import re-scans for secrets, verifies the SHA-256 checksum (tampered
  packs are rejected), caps trust at supervised-write, creates no
  schedules, and preserves local memory/schedules/private files.

> 安全更新：Bot 記憶**永遠不會**被分享或匯入（舊的 opt-in 旗標也一樣）；
> export / team pack / Gallery pack 只帶 allowlist 定義檔
> （`bot.yaml`、`SOUL.md`、`AGENTS.md`、`examples.md`）並經去敏管線，
> 憑證與 script 永遠不跟著走；匯入會丟棄夾帶的記憶/憑證/script。
