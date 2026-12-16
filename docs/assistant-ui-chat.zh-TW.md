# assistant-ui 對話體驗（v0.27.0）

對話介面用 [assistant-ui](https://github.com/assistant-ui/assistant-ui)
（MIT License，© AgentbaseAI Inc.）的 React primitives 重構：
Thread / Message / Composer / ThreadList / ActionBar。

## 架構（離線約束）

- 前端原始碼在 `web-src/`（`src/main.jsx`），開發機上
  `cd web-src && npm install && npm run build` 產出預建 bundle
  `internal/core/assets/chat.bundle.js`，**bundle 已 commit 進 repo
  並 go:embed**。
- 公司安裝（clone + `install.sh`/`install.ps1`）只跑 Go build，
  **不安裝 npm、不連外網、不用 CDN**。
- 自訂 ExternalStore runtime adapter 接既有 API：
  `/api/conversations`（對話串持久化）、`POST /api/jobs`（送出）、
  `/api/jobs/<id>/events` SSE（串流文字/工具/狀態）、
  `/api/jobs/<id>/action`（取消/重新產生）、`/api/upload`（附件）、
  `/api/inbox`（核准卡 inline 顯示）。
- 預設只啟用通用助理、週報 Bot、貓咪小幫手；週報/成果/空間/
  需要你/設定連到經典介面對應頁。

## 功能

串流回覆與自動捲動、工具呼叫 generative-UI 卡片、inline 核准、
附件上傳、Markdown/程式碼區塊、編輯/重新產生/複製、語音輸入
（瀏覽器 SpeechRecognition，不支援時誠實 fallback）、對話串列表
與封存、重新整理還原對話與串流重連。

## Fallback

新介面載入失敗會提示改用舊版；也可手動 `?ui=old` 或設定
`HERDINGCATS_OLD_UI=1` 回到經典介面。
