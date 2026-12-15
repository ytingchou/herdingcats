# 成果庫預覽與協作（v0.13）

成果庫每份成果可即時預覽：Markdown 渲染、HTML 沙箱 iframe（無 script 權限）、
CSV 表格＋數值長條圖、JSON 格式化、圖表資料長條圖、版本差異彩色 diff。

協作：
- **就地編輯**：改完存成新版，歷史不消失。
- **請 Bot 改版**：輸入指示，Bot 非同步產出新版。
- **留言**：成果留言串，Bot 改版時可參考。
- **匯出**：Markdown/原始檔下載、HTML 匯出、列印/PDF（瀏覽器列印）。
- **一鍵變空間**、交給其他 Bot 審查、分享 pack 沿用既有功能。

API：`POST /api/artifacts/edit`、`POST /api/artifacts/comment`、
`GET /api/artifacts/<id>/download?format=html|print`。
