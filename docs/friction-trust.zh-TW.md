# 降低摩擦＋信任（v0.17.0）

## ⚡ 全域熱鍵快速派工
- 網頁內永遠可用：`Ctrl+Shift+D` 跳出快速派工小視窗，打一句話自動選 Bot。
- Windows：`herdingcats hotkey set ctrl+shift+h` 後開啟介面，自動以
  RegisterHotKey 註冊全域熱鍵，在任何程式按它跳出小工具視窗；
  被其他程式占用會誠實報錯並建議換一組。
- Linux/macOS：stdlib 無跨平台全域熱鍵，不假裝。GNOME 設定 → 鍵盤 →
  自訂快速鍵，指令 `herdingcats quick`；macOS 用 Automator/快速動作綁同一指令。
- `herdingcats quick "一句話"` 直接派工；不帶文字開小工具視窗。

## 📎 拖放派工
把檔案拖到 Bot 卡片或首頁 Bot 名單上 → 先預覽（檔案清單＋可填指示）→
確認才上傳到本機 attachments 並派工。附件路徑嚴格限制在
`~/.herdingcats/attachments` 內。

## ⚠️ 錯誤翻譯＋一鍵修復
常見錯誤（port 被占用、Pi 未裝、LiteLLM 金鑰/連不上、資料損壞、
MCP 失敗、預算、逾時、權限）翻成白話說明＋一鍵修復按鈕
（換 port、開設定、備份還原確認、跳成本中心等），原始訊息收在
「給工程師看」摺疊區，不丟 log 給同事。

## 🏆 Bot 成長週報
左側進階「🏆 Bot 週報」或 `herdingcats weekly`：每位 Bot 本週完成/
失敗、新技能、新記憶、估省時間。省時為保守估算（完成任務×15 分鐘），
明示假設、不是實測。

## 🧱 私有分享牆
左側進階「🧱 私有分享牆」或 `herdingcats wall list|add|import|rate`：
同事的 Bot/技能/空間 pack（分享碼、pack JSON、私有 GitLab/Azure 連結）
貼牆、瀏覽、匯入、1–5 星評分只存本機。不上傳任何外網。
匯入走與 Gallery 匯入相同的同意流程（v0.17.1）：先審查並顯示提醒與
要求權限、你確認後才安裝；私有主機要你明確確認並加入 allowlist
（不會從牆上條目自動信任）；本機路徑來源一律拒絕（避免同事貼的路徑
讓你的電腦讀任意檔案），本機 pack 請用 `gallery import` 親自確認。
Bot pack 一律建立新 Bot、信任重置 supervised。
CLI：`herdingcats wall import <id> [--yes] [--allow-private-host <host>]`。
