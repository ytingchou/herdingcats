# Web UI/UX 重構（v0.6）

目標：Mac 付費軟體等級的好用、好上手、美觀直覺（Things / Raycast /
Linear 的克制），結合 Muse 的經驗：Needs-You triage、串流回覆、
卡片式資訊、主動建議。只重構呈現層，所有既有功能與 API 不變。

## 版面
- 左側邊欄：Logo、指令面板入口、目前專案切換、導覽（首頁/對話/團隊/
  目標/需要你（數量）/任務/專案/觸發器/成果庫/成本/設定）、Bot 團隊
  名冊（狀態點：忙碌/閒置/需要你）、底部健康與 AI 來源、深色切換。
- 主內容置中聚焦，頂欄顯示目前頁面，手機版側邊欄收合為抽屜。
- 右側 Inspector 滑出面板：任務/成果詳情不用跳頁。

## 設計系統
CSS 變數統一色彩/間距/圓角/陰影；淺色暖紙感、深色跟隨系統
（prefers-color-scheme）也可手動切換並記住；尊重
prefers-reduced-motion；focus ring、aria-label、對比度顧及無障礙；
skeleton 載入、友善空狀態、toast 與 modal 系統。

## 鍵盤
- Cmd/Ctrl+K：指令面板，模糊搜尋 Bot/專案/技能/任務/動作。
- ?：快捷鍵說明。Esc：關閉面板。
- g 後按 h/c/i/t/g/a/p/s：跳頁。
- 需要你頁面 j/k 選擇、a 核准、r 拒絕（triage）。

## 不變的保證
zh-TW、注音 IME 組字安全（Enter 不誤送）、串流/附件/@mention、
團隊板、目標、收件匣快速核准、專案、觸發器、成果庫、成本、
LiteLLM/沿用 Pi 精靈、Bot 精靈、記憶/技能、分享/匯入、評測、
Context 儀表全部保留。Go raw string 內禁止雙反斜線、動態 onclick
參數一律 jsa()，回歸測試把關；抽出的 script 通過 node --check。
