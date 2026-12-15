# 專案 Skill：讓 Pi / OpenCode / 任何 coding agent 認識 HerdingCats

repo 內附一份 [Agent Skills](https://agentskills.io) 格式的 skill，
讓任何支援 skill 的 coding agent（Pi、OpenCode、Claude Code 等）
知道如何跟 HerdingCats 互動：CLI 指令、Web API、Bot YAML 格式、
分享包格式、安全規則與排解。

## 位置

- `skills/herdingcats/SKILL.md` — 通用版（agentskills.io frontmatter）
- `.pi/skills/herdingcats/SKILL.md` — Pi 專案慣例位置（內容相同）

## 安裝方式

### Pi

在 HerdingCats repo 目錄裡開啟 Pi，`.pi/skills/` 會被自動發現。
要在其他專案也用，複製整個資料夾到 Pi 的 skills 目錄：

```sh
cp -r skills/herdingcats ~/.pi/agent/skills/   # 路徑依你的 Pi 版本為準
```

### OpenCode / 其他支援 Agent Skills 的工具

把 `skills/herdingcats/` 資料夾複製到該工具的 skills 目錄即可，
不需要改內容。frontmatter 只有 `name` 與 `description`，
符合 agentskills.io 規格。

### 不支援 skill 的 agent

直接把 `skills/herdingcats/SKILL.md` 的內容貼進對話，
或讓 agent 先讀這個檔案再開始工作，效果相同。

## Skill 內容涵蓋

- 黃金規則：Bot 定義不放憑證、DEMO 要標示、用量不編造、信任階梯不是 sandbox
- 快速驗證：`doctor` / `health` / `bot list` / `ask` / `open`
- 執行工作：run / chat / team / goal / race / task
- 需要你收件匣：inbox approve/reject/answer、trust
- 建立/分享/匯入 Bot：bot.yaml 格式、去敏預覽、HC-BOT-1 分享碼
- 專案綁定、觸發器、排程（需 Web/watch 開著）
- Web API：loopback + token、async job + SSE、/api/help 貓咪小幫手
- Pi extension 工具清單
- 排解：Bot 卡住、AI 未連線、更新 sync tag

## 維護

功能有增減時，同步更新 `skills/herdingcats/SKILL.md` 與
`.pi/skills/herdingcats/SKILL.md`（兩份內容保持一致），
並跑測試（有檔案存在與 frontmatter 驗證）。
