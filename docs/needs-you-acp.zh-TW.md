# 需要你調校 + ACP (v0.21)

## 需要你只剩真正卡住的風險決策
- Blocking（會亮徽章）：破壞性刪除/覆寫、對外傳送/發布、花費/預算、憑證、明確 approval/question、ACP 權限請求。
- Informational（不亮徽章、不通知）：任務失敗、卡住提醒、巡視建議、觸發器失敗、會議提案、待確認記憶。只在活動/對話裡看。
- 相同 Bot+種類+標題 1 小時內合併計數；資訊型 7 天、blocking 14 天自動過期。
- 「永遠核准同類」記住 Bot+動作類型，之後自動核准/拒絕；憑證永遠不自動核准。autonomous 信任自動核准一般 approval。

## ACP (Agent Client Protocol)
ACP 是 stdio JSON-RPC 2.0：initialize -> session/new -> session/prompt，
agent 串流 session/update，權限用 session/request_permission 帶 typed options
(allow_once/allow_always/reject_once/reject_always)。
HerdingCats 以 HERDINGCATS_ACP_CMD 設定 ACP agent 指令時啟用 adapter；
未設定就用既有 Pi RPC。唯讀工具自動放行，記住的政策自動回答，
只有風險動作才進需要你。Pi 本身 ACP 支援未實機驗證，不假設。

## v0.22 內建 ACP bridge（不需要 Herdr2）
預設 transport 是 HerdingCats 自己的 ACP bridge：ACP client <-> 內建 ACP server adapter（`herdingcats acp-serve`）<-> Pi RPC。session/prompt/update/request_permission 對應 Pi prompt/串流/extension_ui；權限走政策/需要你。偵測順序：HERDINGCATS_ACP_CMD > 內建 bridge（有 Pi）> Pi RPC（HERDINGCATS_NO_ACP_BRIDGE=1）。原版 Herdr TUI 只是可選 pane 宿主，不在 ACP 路徑上。設定頁顯示目前 transport 與原因，可選 preset（目前 pi 為 live）。
