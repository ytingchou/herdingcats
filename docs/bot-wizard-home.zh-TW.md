# ✨ 建立 Bot 精靈 + 🏠 Bot 首頁四區

不用寫程式、不用懂設定檔：用中文描述工作，回答幾個大按鈕問題，
預覽卡片、試跑一次，就能建立一位專屬 Bot。首頁則一眼看完
「需要我決定什麼、誰在忙、什麼在等、之後會自動跑什麼」。

## 建立 Bot 精靈（網頁）

首頁「Bot 團隊」上方按 **✨ 建立新 Bot**，三步驟：

1. **描述工作**：用中文打一句話，或點範例：
   「幫我盯 Airflow 有沒有失敗的 DAG」「每週五幫我整理週報」
   「幫我 review PR，找 bug 和風險」「盯 Jira 快到期的工單提醒我」
   「幫我寫測試，補齊覆蓋率」。
   系統用本機規則（關鍵字判斷，不花 token）先規劃草稿：名字建議、
   頭像 emoji 選項、語氣（專業／親切／簡潔／幽默）、職責（SOUL）、
   技能與工具、思考深度建議、適合加入的群組、範例任務，
   以及巡邏／觸發器／排程建議（**預設停用**，你啟用才跑）。
   誠實說明：草稿還沒接 Pi 精修，規則判斷不準時預覽可以直接改。
2. **回答 3–5 個問題**（大按鈕，全部可跳過用預設）：
   多久檢查一次？發現問題先通知還是直接修？回報格式？
   工作範圍專案？說話風格？答案會寫進 Bot 的 SOUL「使用者偏好」，
   巡邏／排程節奏也會跟著調整（仍然預設停用）。
3. **預覽與試跑**：卡片就是它之後在首頁的樣子。可以改名字、代號、
   職責、頭像 emoji 與底色、語氣、SOUL 全文。
   按 **🧪 試跑範例任務** 會用範例任務真的跑一次（沒連 AI 時是
   練習模式 DEMO，不花 token；試跑不會建立 Bot）。
   滿意按 **✅ 建立這位 Bot**。

其他建立方式（精靈第 1 步下方）：

- **從範本開始**：點 16 位內建 Bot 任一位，改名字／頭像／語氣就建立。
- **複製現有 Bot**：你自己建立的 Bot 也能複製一份再改。
- **代號重複**：會提醒並建議新代號（例如 `pr-review-bot-2`），
  一鍵用建議代號建立，不會覆蓋舊的。

建立後就是一般的 Bot 資料夾（`bots/<代號>/bot.yaml` + `SOUL.md` +
`AGENTS.md` + `examples.md`），可以分享給同事、進 Git 版控。
頭像 emoji、底色、語氣存在 `bot.yaml` 的 metadata，語氣同時寫進
SOUL，真的會影響回覆風格。分享／匯入也會帶著頭像與語氣。

之後想換頭像：Bot 卡片按 **🎨 頭像**，選 emoji、底色、語氣儲存即可。

## 建立 Bot 精靈（CLI）

```sh
herdingcats bot new "幫我盯 Airflow 有沒有失敗的 DAG"   # 互動訪談
herdingcats bot new "每週五幫我整理週報" --yes          # 全部用預設
herdingcats bot new "盯 Jira 到期" --yes --automation    # 連巡邏一起建（預設停用）
```

互動版依序問：檢查節奏、發現問題怎麼處理、回報格式、工作範圍、
語氣、頭像、名字，最後預覽確認。Enter 都是用預設。

## Bot 首頁四區（網頁）

打開網頁（歡迎畫面之後）首頁就是四區儀表板，每 5 秒自動更新：

| 區 | 內容 | 可以直接做 |
|---|---|---|
| 🔔 需要你決定 | 核准／問題／卡住／失敗、待確認記憶 | 核准、拒絕、回答、記住／不要記 |
| ▶️ 進行中 | 正在跑的工作（含即時進度、Bot 頭像） | 看進度（串流）、中止 |
| ⏳ 等待中 | 排隊、等核准、被中斷、失敗可重試 | 看任務、重試、取消 |
| 🗓️ 已規劃 | 排程／觸發器／巡邏與下次時間 | 找該 Bot 聊聊（啟用在觸發器頁） |

另外還有：Bot 團隊狀態列（🟢 閒置／🟠 忙碌中／🔴 需要你，點頭像直接聊）、
🌅 今日建議、✅ 最近完成、目前專案、AI 連線狀態橫幅
（練習模式 DEMO 會明講）。手機版四區會自動變單欄。

## Bot 首頁四區（CLI）

```sh
herdingcats home          # 四區文字版
herdingcats status        # 摘要 + 四區
herdingcats home --json   # 機器可讀（與 /api/home 相同結構）
```

## API（皆需 token，與其他網頁 API 相同）

- `POST /api/bot-wizard/draft` `{description}` → 草稿＋訪談問題＋範例 chips
- `GET /api/bot-wizard/templates` → 內建範本＋你的 Bot＋chips
- `POST /api/bot-wizard/create` `{draft, mode:""|"suffix", with_automation}`；
  代號重複回 409 與 `suggested_id`
- `POST /api/bot-wizard/clone` / `from-template`
  `{source_id, new_id, name, emoji, color, tone, mode}`
- `POST /api/bot-wizard/test-drive` `{draft, task}` → 非同步 job（SSE 串流）
- `POST /api/bot-wizard/appearance` `{bot_id, emoji, color, tone}`
- `GET /api/home` → 四區＋建議＋最近完成＋團隊狀態＋健康橫幅
- `POST /api/home/action` `{kind:"task"|"job", id, action:"cancel"|"retry"}`
  （核准／回答／記憶／建議／job 動作沿用既有 inbox、growth、jobs API）

## 誠實的限制

- 草稿是本機規則判斷（關鍵字），還沒接 Pi 精修；描述太籠統會落到
  「通用助理」，預覽可全改。
- 巡邏／排程／觸發器建議建立後**預設停用**，要自己到首頁「已規劃」
  確認、再啟用；不會偷偷自動跑。
- 首頁「今日建議」顯示已知的建議；重新巡視在首頁今日建議區載入時發生，
  5 秒輪詢只更新四區，不重跑巡視（避免一直掃 Git）。
- 真實 Pi／Windows 雙擊尚未實機驗證（見 `.agent/STATUS.md`）。
