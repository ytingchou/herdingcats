# 🔌 MCP 工具整合

MCP（Model Context Protocol）讓**所有 Bot** 共用外部工具：檔案系統、資料庫、
GitHub、公司內部系統……只要有 MCP server，加入後整個 Bot 團隊都能用。

## 快速開始（不用終端機）

1. 開 Web 介面 →「設定」→「🔌 MCP 工具」區
2. 填名稱（英文小寫）與類型：
   - **本機程式（stdio）**：指令＋參數（一行一個），例如 `npx` ＋
     `-y`、`@modelcontextprotocol/server-filesystem`、`/你的資料夾`
   - **遠端 HTTP / SSE**：填 URL 與 Headers
3. 按「加入並測試」— 連線成功會列出工具清單，Bot 立刻能用

## 設定檔 mcp.json

設定存在 `~/.herdingcats/mcp.json`（權限 0600），與 Claude Desktop 相容：

```json
{
  "mcpServers": {
    "files": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem", "/data"],
      "env": { "API_KEY": "$MY_API_KEY" }
    },
    "remote": {
      "url": "https://example.com/mcp",
      "headers": { "Authorization": "Bearer $MY_TOKEN" }
    },
    "legacy": { "url": "https://example.com/sse", "type": "sse" }
  }
}
```

- 支援三種 transport：**stdio** 子程序、**streamable HTTP**、**legacy HTTP+SSE**
- `disabled: true` 停用；`timeout_sec` 自訂逾時（預設 60 秒）

## 金鑰安全

- 金鑰一律用 `$環境變數` 引用（`$VAR` 或 `${VAR}`），執行時才展開
- 展開後的值**不會**出現在 log、audit、分享包或 Web API 回應
- 設定頁顯示時，明文字面值會遮罩成 `•••`（`$` 引用可安全顯示）
- 缺少環境變數時，啟動會明確報出缺哪個變數名（不報值）

## 每位 Bot 能用的工具（白名單）

預設所有 Bot 能用全部工具。限制方式二選一：

1. **設定頁**：MCP 區選 Bot → 勾選工具 → 儲存（存本機
   `mcp-bot-tools.json` 覆寫；「全部可用」清除限制）
2. **bot.yaml**：在 `spec` 寫 `mcp_tools`（跟著 Bot 分享）：

```yaml
spec:
  mcp_tools: [files/read_file, "github/*"]
```

Pattern：`server/tool`、`server/*`、`tool`、`*`。

## 核准門（安全）

預設把關（default-deny）：只有「第一個詞是明確唯讀動詞（get/list/read/
search…）且名稱不含破壞性詞」或 server 標 `readOnlyHint` 且無破壞性詞的
工具免核准；`destructiveHint: true`、名稱含 delete/write/exec/run/send/
pay 等（camelCase 也拆，如 `deleteFile`）、以及未知動詞一律需要人類核准，
除非該 Bot 信任等級是 `autonomous`：

1. Bot 呼叫 → 回傳 `needs_approval` ＋ inbox id，**不執行**
2. 你在「🔔 需要你」核准（顯示去敏後的參數值；機密欄位遮罩）
3. Bot 帶 `approved_id` 以**相同參數**重新呼叫才執行；核准綁定參數
   hash、單次有效、30 分鐘過期，換參數需重新核准

身分：省略 bot **不等於**人類。Pi extension 必須傳 bot（server 驗證存在）；
只有 CLI（`--human`）/ 網頁內部路徑可明確標示人類呼叫，人類呼叫不需核准。
所有呼叫都寫 audit（只記 bot/server/tool，不記參數值）。
stdio server 只拿到最小環境變數＋設定宣告的 `env`；SSE endpoint 必須同來源。

## Bot 怎麼呼叫

Pi extension bridge 提供兩個工具，任務提示也會自動告訴 Bot 有哪些 MCP server：

- `mcp_list {bot}` — 看這位 Bot 能用的工具（已套白名單）
- `mcp_call {bot, server, tool, args, approved_id?}` — 呼叫工具

## CLI

```sh
herdingcats mcp list
herdingcats mcp add files --command npx --args-json '["-y","@modelcontextprotocol/server-filesystem","/data"]'
herdingcats mcp add remote --url https://example.com/mcp --headers-json '{"Authorization":"Bearer $MY_TOKEN"}'
herdingcats mcp test files
herdingcats mcp tools --bot assistant        # 或 --human（人類自己看）
herdingcats mcp call files read_file --bot assistant --args-json '{"path":"/data/a.txt"}'
herdingcats mcp disable|enable|remove files
```

全部支援 `--json`。

## 誠實限制

- 真實第三方 MCP server 尚未逐一實機驗證；協定以 initialize /
  tools/list / tools/call（2024-11-05）實作，假 server 測試覆蓋三種 transport
- MCP resources / prompts 尚未支援（只有 tools）
- 核准判斷是工具名稱啟發式，不是 sandbox；不信任的 server 不要加入
- stdio server 以你的使用者權限執行，請只加入可信來源
