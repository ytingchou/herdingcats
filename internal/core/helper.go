package core

// 貓咪小幫手 (cat-helper): floating help panel backend.
//
// POST /api/help {text, page}:
//   - Rule-based FAQ match answers instantly, even before AI is set up
//     (source "faq") — the helper must help during setup, not after it.
//   - No FAQ match + AI configured: stream via the existing async job
//     API to the cat-helper Bot (source "ai", job included).
//   - No FAQ match + no AI: honest fallback listing what it can answer
//     offline and how to connect AI (source "faq").

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

type faqEntry struct {
	keys   []string
	answer string
}

var helperFAQ = []faqEntry{
	{[]string{"pi 路徑", "pi path", "找不到 pi", "demo 原因", "降級", "path 不完整"},
		"找不到 Pi 時不再只看 PATH 喵 🔎 系統會找常見安裝位置（npm/scoop/choco/nvm/bun/volta/brew），DEMO 橫幅會寫出真正原因（找不到 Pi/缺模型或授權/RPC 失敗）。手動指定：橫幅或設定頁填 Pi 路徑，或指令 herdingcats setup pi-path <路徑>，或環境變數 HERDINGCATS_PI_PATH 喵。"},
	{[]string{"通用助理", "assistant", "預設 bot", "聊天首頁"},
		"通用助理是預設 Bot 喵 💬 首頁直接聊天：串流回覆、白話工具進度、追問建議、回覆中可插話引導或停止、複製/重新產生、附件內嵌、快速動作 chips。長訊息送出後自動折疊，點按展開喵。"},
	{[]string{"新介面", "assistant-ui", "舊版介面", "ui=old"},
		"對話介面換新了喵 💬 用 assistant-ui 重構：串流、工具卡片、附件、編輯/重新產生都更順。想用舊版在網址加 ?ui=old，或設 HERDINGCATS_OLD_UI=1 喵。"},
	{[]string{"經典版面", "版面不見", "layout 不見", "只剩經典"},
		"v0.18 起專注 Bot 本身，只保留經典版面喵：其他版面入口隱藏、舊版面自動遷移回經典，資料不受影響。辦公室與會議仍可從導覽進入喵。"},
	{[]string{"會議結果", "開會成果", "會議速覽"},
		"會議結束上方有「⚡ 會議結果速覽」喵：決策、票數、行動項目一次看；歷史會議點「快速看結果」。即時過程只顯示 Bot 對話（像 Slack），內部細節摺疊喵。"},
	{[]string{"deprecated", "指令不見", "功能去哪", "導覽變了", "收斂", "自動化頁", "race", "tour"},
		"介面收斂了喵 🧹 左側第一層只剩每天用的五個：首頁、對話、需要你、空間、Gallery；其他收進「▸ 進階」（協作/成果與技能/自動化/專案/任務/成本/設定），⌘K 還是搜得到全部。\n技能建立統一在「🎓 技能工坊」；外觀統一在 Gallery 商店；成本/預算/LiteLLM 用量統一在成本中心；觸發器/排程/巡邏/今日建議統一在「⚡ 自動化」頁，舊排程巡邏已自動遷移不會重複跑。\n舊指令 tour/tui/daemon/registry/host/jira/race/usage/budget/evidence/patience/interrupt/stack 已移除：打舊指令會直接告訴你遷移路徑喵（例如 usage/budget→herdingcats cost、evidence→task show、daemon→watch）。"},
	{[]string{"怎麼開始", "如何開始", "第一次", "上手", "入門", "getting started", "start", "第一個成果", "30 秒", "30秒"},
		"喵，歡迎來到 HerdingCats！三步驟就上手：\n1. 首頁歡迎卡按「🎉 30 秒拿第一個成果」：不用設定，先看一份 DEMO 成果（本機示範整理範例會議記錄，不連 AI、不花 token）\n2. 選職務範本包（PM/工程師/QA/主管）：先預覽、一鍵套用團隊＋版面＋範例任務，不喜歡可復原\n3. 連上 AI：有現成 Pi 設定選「使用現有的 Pi 設定」，或填公司 LiteLLM 網址＋API Key；之後用中文打一句話派工，例如「幫我修登入逾時的 bug」\n指令版：herdingcats onboarding demo / packs / apply <id> / undo 喵。"},
	{[]string{"職務範本", "範本包", "role pack", "我是 pm", "我是工程師", "我是 qa", "我是主管", "套用範本", "復原範本"},
		"職務範本包喵 🧰 首頁歡迎卡有四包：📋 PM（任務板＋週五自動週報）、🛠️ 工程師（對話專注）、🔍 QA（任務板）、🧭 主管（辦公室優先＋週五彙整）。\n每包先按「預覽」看會改什麼（Bot 團隊、群組、版面、範例任務、排程），確認再一鍵套用；範例任務點了只填入輸入框，不會自動執行。\n不喜歡按「復原」就回到套用前的版面與設定，範本包的排程會移除，Bot 與資料都保留喵。指令：herdingcats onboarding packs|preview|apply|undo。"},
	{[]string{"空間", "space", "小 app", "看板空間", "sprint 看板"},
		"Bot 空間是住在側邊欄的互動小 app 喵 🪟 左側「🪟 空間」打一句話建立（例如「幫我做一個 sprint 看板」），或點範本：Sprint 看板、會議追蹤、專案儀表板、資料探索器。\n資料表持久化存本機，你和 Bot 都能讀寫；Bot 用 herdingcats space update-data 或 Pi 工具 update_space_data 更新。空間跑在沙箱裡不能連網/讀檔，權限要宣告。成果庫任何成果可「一鍵變空間」；分享走匯出 pack 放 private GitLab/Azure，同事在 Gallery 私有匯入。版本歷史可還原喵。"},
	{[]string{"時鐘", "番茄", "pomodoro", "cpu", "ram", "記憶體用量", "系統資源"},
		"Gallery 內建離線 mod 喵：🕐 時鐘（類比+數位+多時區）、💻 CPU/RAM（即時系統資源，需 read:system 權限）、🍅 番茄鐘（25/5 可調、完成提醒、今日顆數）。到「🛍️ Gallery」一鍵安裝，在版面用 mod:clock / mod:cpu-ram / mod:pomodoro 放進窗格，或在 mod 架開啟喵。"},
	{[]string{"token 用量", "litellm 用量", "週預算", "budget", "花了多少", "剩多少額度"},
		"LiteLLM 用量 mod 喵 📊 Gallery 安裝「LiteLLM 用量」，它用你已設定的 LiteLLM 連線（金鑰只在 server 端、不進畫面）抓 /spend/logs 與 /key/info，顯示本週已用/剩餘/進度條與依模型分解，超過 80% 會警告。週預算預設 US$500，在「成本中心」可改（公司之後調整就改這裡）。抓不到會老實顯示錯誤，不編數字喵。"},
	{[]string{"聖誕", "christmas", "下雪", "kpop", "k-pop", "霓虹舞台"},
		"節慶風格一句話喵 🎄 首頁「🎨 換個樣子」打「聖誕節風格」：下雪（打「大雪/小雪」調密度）、聖誕老人爬側邊欄牆揮手、麋鹿巴著卡片邊緣鼻子發光、辦公室聖誕樹彩燈禮物、Bot 戴聖誕帽、拐杖糖按鈕、貓咪小幫手長麋鹿角。打「K-pop neon 風格」：粉紫青霓虹舞台、應援棒粒子愛心星星、小卡式卡片、辦公室聚光燈。Gallery 也有對應版面+主題。動畫太多打「不要動畫」或開系統減少動態就會關喵。"},
	{[]string{"連不上", "連線失敗", "ai 連", "litellm", "api key", "apikey", "金鑰", "設定 ai", "模型"},
		"別擔心，連線問題很常見喵。請依序檢查：\n1. 「設定」頁二選一：已有 Pi 設定就選「使用現有的 Pi 設定（推薦）」，不用填任何金鑰\n2. 用公司 LiteLLM：確認網址正確（通常以 /v1 結尾）、API Key 貼在密碼欄位，點「測試連線」看能不能撈到模型清單\n3. 選好模型後點「測試訊息」，收到回覆就是通了\n4. 公司網路擋住時，確認你在公司網路/VPN 內再試\nAPI Key 只存在 Pi 自己的設定裡，不會進 HerdingCats、也不會出現在分享檔，放心喵。"},
	{[]string{"分享", "share", "匯入", "import", "分享碼"},
		"分享 Bot 給同事這樣做喵：\n1. 在 Bot 卡片點「📤 分享」（可勾選多隻或分享整個群組）\n2. 先看去敏預覽：系統會列出移除了什麼（金鑰、私人欄位），確認後才匯出\n3. 把檔案給同事，或複製 HC-BOT-1: 開頭的分享碼貼給他\n4. 同事匯入時會先預覽差異，選「建立新 Bot」或「更新現有」（自動備份、可還原）\n預設不帶記憶、信任重置為 supervised，所以同事拿到的是乾淨的 Bot 喵。"},
	{[]string{"成果和空間", "成果 vs 空間", "交付物是什麼", "artifact space"},
		"分工很簡單喵：📦 成果＝一次性靜態交付物（報告/文件/程式，可預覽下載、版本化）；🪟 空間＝活的看板/儀表板/追蹤工具，資料持續更新、反覆使用。助理會自己判斷：要追蹤/管理/每天更新就主動做成空間並說明理由，一次性產出存成果，一般聊天只留對話紀錄。兩邊可互轉：成果一鍵變空間、空間存成成果快照喵。預設只啟用通用助理、週報 Bot、貓咪小幫手，其他 Bot 在「設定」可重新啟用喵。"},
	{[]string{"對話紀錄", "重新整理", "聊天消失", "歷史對話", "封存對話", "草稿"},
		"對話會一直留著喵 💬 重新整理或重開 HerdingCats 都會回到同一段對話，進行中的回覆會自動接回，打到一半的草稿也會還原。對話頁上方可以切換舊對話、搜尋、開新對話或封存；太長的對話會分頁載入，點「載入更早的訊息」往回看喵。"},
	{[]string{"卡住", "沒反應", "stuck", "等很久", "不動"},
		"Bot 卡住先別急喵，畫面會分級提醒你，而且永遠不會自己把 Bot 殺掉。你可以選：\n1. 繼續等（模型思考中或工具跑比較久）\n2. 輕推一下（送一則提醒訊息）\n3. 換一隻 Bot 接手\n4. 換快速模型重跑\n5. 中止這件工作\n如果整個畫面都沒反應，先重新整理頁面；進行中的工作會自動接回來喵。"},
	{[]string{"快捷鍵", "shortcut", "鍵盤", "cmd+k", "ctrl+k"},
		"好用的快捷鍵喵：\n• ⌘K / Ctrl+K：命令面板，搜尋 Bot、專案、技能、任務\n• ?：快捷鍵說明\n• Esc：關閉面板\n• g 再按 h/c/i/t：跳首頁/對話/需要你/團隊\n• 需要你頁面：j/k 上下選、a 核准、r 拒絕\n• Enter 送出（注音選字時不會誤送）、Shift+Enter 換行"},
	{[]string{"建立技能", "存成技能", "技能工坊", "錄製技能", "萃取技能", "教技能", "skill"},
		"建立技能有三種方式喵，技能藏在連續對話裡，不用只靠一句回覆：\n1. 🎓 技能工坊（左側邊欄）：載入對話時間軸，勾選多輪對話（Shift+點選連續選一段），按「萃取成技能草稿」，檢查步驟/陷阱/範例，試跑滿意再存\n2. ⏺️ 錄製技能：聊天時按「開始錄製技能」，自然地跟 Bot 做完一件事（糾正會自動變成陷阱提醒），按停止就整理成草稿\n3. 💡 系統發現你重複問同類問題 3 次以上，會在首頁建議一鍵存成技能\n用技能：在對話打 /skill 技能名稱 輸入，或點技能 chips；也可以分享給同事喵。"},
	{[]string{"acp", "transport", "herdr2", "h2", "bridge"},
		"不用裝 Herdr2 喵 🔌 預設 transport 是 HerdingCats 自己的 ACP bridge 包 Pi RPC：權限請求走 ACP 政策/需要你，唯讀自動放行。原版 Herdr TUI 只是可選的 pane 宿主。設定頁看得到目前 transport 和原因；指令 herdingcats setup transport 可查看/切換 preset。"},
	{[]string{"核准", "approve", "需要你", "收件匣", "inbox"},
		"「需要你」是所有要你決定的事的收件匣喵：核准、拒絕或打字回答都可以。\n點核准會立刻反應，Bot 在背景繼續執行，不用等它跑完。\n鍵盤更快：j/k 選一件、a 核准、r 拒絕。\n為什麼要核准？因為這隻 Bot 的信任等級是 supervised，重要動作先問你；信任它之後可以在 Bot 設定調高信任等級喵。"},
	{[]string{"版面檔案", "layout", "切換版面", "layouts", "office-first", "chat-focus", "retro98", "抽屜版面"},
		"版面是檔案，可以自己改喵 🧩\n1. 右上角「🧩 版面」選單或 Ctrl+Shift+L 輪切：經典／辦公室優先／任務板／對話專注／復古 98\n2. 版面檔在 ~/.herdingcats/layouts/*.json，是 row/column/stack/block 的窗格樹，改完存檔網頁自動 hot-reload，不用重新整理\n3. 同資料夾有 README.md 教 coding agent 怎麼寫新版面；也可以在選單匯出/匯入 JSON 分享\n4. 寫壞不會白畫面：會退回經典並告訴你哪裡有問題；選單「重置回經典」是逃生門\n5. 主題 prompt 也能打「使用 office-first layout」或「切換版面 board」喵。辦公室裡點 Bot 看卡片（需要你可以直接核准/拒絕/回答），拖 Bot 到另一張桌子換座位，會存起來喵。"},
	{[]string{"gallery", "市集", "安裝 mod", "mod 安裝", "私有 git", "gitlab", "azure", "離線安裝", "pack"},
		"Gallery 全部內建離線喵 🛍️ 左側邊欄「🛍️ Gallery」有版面、mod、主題、空間四類（辦公室/看板/聊天頻道/任務控制/牧場、Bot 卡片/CI 儀表/Git 面板/筆記、catppuccin/tokyo-night 等主題），一鍵安裝不用連外網、不用 GitHub，公司 VM 離線也能用。\nmod 跑在沙箱裡：不能連網、不能讀檔、不能執行程式，只能用安裝時你核准的權限（例如讀 Bot 名單、存筆記）。安裝前會列出權限，啟用/停用/移除都在 Gallery 下方 mod 架。\n同事分享：mod 架點「📦 匯出 pack」下載 JSON，commit 到公司私有 GitLab/Azure；對方在 Gallery 下方貼私有網址或本機路徑，先審查權限與程式碼提醒，確認才安裝。指令版：herdingcats gallery list/install、mod list/check/enable、gallery import/export 喵。"},
	{[]string{"換版面", "主題", "辦公室", "外觀", "風格", "預設版面", "theme", "customize"},
		"換首頁版面超簡單喵，一句話就好：\n1. 首頁上方「🎨 換個樣子」打一句 prompt，例如「深海夜晚、卡片大一點、辦公室場景」，按套用立刻變\n2. 或點「Gallery 外觀商店」：貓咪咖啡館、太空站、春日手帳、報紙編輯室、遊戲任務板，還有風格包「使用 Muse 風格」「使用 Grok Bot 風格」「使用 Orca 風格」「使用 herdr app 風格」，每個都有對應 prompt 可以改了再套\n3. 辦公室場景是俯視地圖：Bot 會走動，忙碌回座位打字、閒置去休息區/茶水間、需要你時舉手、開會走進會議室圍桌發言；可拖曳平移、滾輪縮放，點 Bot 直接聊、點會議室看即時會議\n4. 不喜歡按「↩️ 復原」或「重置」；喜歡就「💾 存主題」，還能匯出 mod 包分享給同事\n第一次用可以點「？引導」跟我走 3 步喵！"},
	{[]string{"bot 會議", "開會", "自主會議", "會議室", "meeting"},
		"Bot 可以自己開會喵 🗣️ 左側邊欄「🗣️ Bot 會議」輸入議題（參加者留空會自動挑相關 Bot，主席預設統籌），按開始就能即時看：主席開場 → 各自提案 → 互相批判 → 修訂 → 投票 → 決策。\n你可以隨時插話（下一位 Bot 會回應）、停止或否決決策。低風險行動會自動建立任務執行；刪除/花費/對外這類高風險行動會先進「需要你」等你核准。會議紀錄自動存成果庫，過去的會議可以重播。Bot 也能提議開會，先進「需要你」等你點頭才開始喵。指令版：herdingcats meeting start \"議題\" / meeting watch <id>。"},
	{[]string{"建立 bot", "新 bot", "create bot", "自己的 bot", "客製"},
		"建立自己的 Bot 很簡單喵：點右上角「✨ 新 Bot」，用中文描述你想要的 Bot（例如「幫我整理會議記錄的 Bot」），回答幾個訪談問題，預覽試跑滿意後就建立完成。\n之後還可以教它技能、編輯它的 SOUL.md（個性）和 MEMORY.md（記憶），越用越懂你喵。"},
	{[]string{"觸發器", "trigger", "自動派工", "自動開工", "排程", "jira"},
		"觸發器讓 Bot 自動開工喵：支援檔案變更、排程、Jira、Git、webhook 五種。\n在「⚡ 自動化」頁建立，預設是停用的，先 dry-run 試跑確認沒問題再啟用；有冷卻時間和每日上限，不會暴走。\n注意：觸發器需要 Web 介面開著才會跑（目前沒有背景常駐服務），這點我誠實告訴你喵。"},
	{[]string{"demo", "練習模式", "示範"},
		"練習模式（DEMO）是還沒連上 AI 時的示範流程喵：Bot 的回覆是示範內容，不花 token、不是真的 AI 在回答。\n到「設定」連上 AI（沿用 Pi 設定或 LiteLLM）之後，DEMO 標示就會消失，變成真的喵。"},
	{[]string{"怎麼更新", "更新程式", "更新版本", "update", "新版", "sync", "升級", "tag", "回退", "rollback"},
		"更新 HerdingCats 喵：1) sync 新版 tag（例如 v0.16.0）到資料夾 2) 關掉舊視窗 3) 雙擊 start.bat / HerdingCats.desktop——會自動偵測新版、重新組裝、驗證後啟動，失敗自動退回上一版。\nBot/記憶/設定都在 ~/.herdingcats，不會被覆蓋。回退：sync 舊 tag 再雙擊即可。詳細看 docs/updating.zh-TW.md 喵。"},
	{[]string{"熱鍵", "快速派工", "hotkey", "快捷鍵派工"},
		"快速派工喵 ⚡：網頁內按 Ctrl+Shift+D 打一句話就派工。Windows 可設全域熱鍵：herdingcats hotkey set ctrl+shift+h，開啟介面後在任何程式按它跳小視窗；Linux/macOS 把桌面自訂快速鍵綁 herdingcats quick 喵。"},
	{[]string{"拖放", "拖檔案", "拖到bot"},
		"拖放派工喵 📎：把檔案拖到 Bot 卡片或首頁 Bot 名單上，先預覽確認才上傳派工，不會直接執行喵。"},
	{[]string{"週報 dashboard", "週報空間", "W651", "session log 週報", "每週週報"},
		"週報 dashboard 喵 📊：新手引導時週報 Bot 會問要不要根據 Pi session log 自動建每週週報空間。週日為一週開始、W651 格式（W＋年份個位數＋週次）、預設近四週、每週日自動更新，只讀本機並去敏。指令：herdingcats onboarding weekly-dashboard 喵。"},
	{[]string{"週報", "成長", "省了多少", "戰績"},
		"Bot 週報喵 🏆：左側進階「🏆 Bot 週報」看每位 Bot 本週完成、新技能、新記憶與估省時間（保守估算、不是實測）。指令：herdingcats weekly 喵。"},
	{[]string{"分享牆", "同事的bot", "抄作業", "wall"},
		"私有分享牆喵 🧱：左側進階「🧱 私有分享牆」貼同事的 pack/私有連結、匯入、評分（只存本機，不上外網）。指令：herdingcats wall list 喵。"},
	{[]string{"看不懂錯誤", "錯誤訊息", "error"},
		"錯誤翻譯喵 ⚠️：常見錯誤會翻成白話＋一鍵修復按鈕，原始訊息收在摺疊區。看不懂就把原始訊息貼給我喵。"},
	{[]string{"脈絡記憶", "記住我", "偏好記憶", "主動跟進", "完成通知", "安靜時段"},
		"脈絡記憶喵 🧠：對助理說「記住：我偏好…」或「專案 X 的負責人是…」，會存成結構化記憶（偏好/專案/人物/決策），之後自動帶入相關對話；更正同主題會取代舊的。設定頁「🧠 脈絡記憶與主動跟進」可檢視編輯刪除，只存本機。主動跟進預設關，開啟後完成通知、後續建議、卡住提醒會進對話與晨報，安靜時段（預設 22:00-08:00）先排隊不吵你喵。"},
	{[]string{"晨報", "早安", "morning", "今天進度", "昨日成果"},
		"晨報喵 🌅：左側「🌅 晨報」一頁看完昨日/夜間成果、需要你決定、排程結果、今日建議和進行中。每天第一次打開會自動先顯示晨報。指令：herdingcats morning 喵。"},
	{[]string{"下班", "夜間任務", "offwork", "交接", "我下班了"},
		"下班交接喵 🌙：左側「🌙 下班交接」排夜間任務、按「我下班了」，Bot 在電腦開著、HerdingCats 執行中時繼續跑，明天晨報彙整。誠實提醒：電腦睡眠/關機時任務停在佇列，下次啟動自動續跑，不會假裝完成。指令：herdingcats offwork add \"<任務>\" 喵。"},
	{[]string{"系統匣", "小工具", "tray", "widget", "快速派工", "開機自動啟動", "autostart"},
		"小工具喵 🐱：下班交接頁按「開小工具視窗」，小窗顯示需要你幾件、打一句話快速派工（stdlib 沒有跨平台原生系統匣，這是誠實的 fallback）。開機自動啟動：herdingcats autostart on，或 install 時加 --autostart 喵。"},
	{[]string{"missing closing", "亂碼", "install.ps1", "powershell 5", "編碼", "解析錯誤"},
		"這是 Windows PowerShell 5.1 的編碼問題喵：它讀沒有 BOM 的 .ps1 會當 ANSI，中文亂碼後引號/大括號跟著壞，就出現 missing closing }。v0.17.2 起 install.ps1/start.bat 已改 ASCII-only（英文訊息）＋保留 BOM，PowerShell 5.1 和 7 都能正確解析。sync v0.17.2 以上重跑 install 就好，不要用記事本另存改編碼喵。"},
	{[]string{"crash", "當機", "閃退", "崩潰", "自動重啟", "watchdog", "壞掉"},
		"有 auto-healing 喵 🛡️：單一請求或 Bot 工作出錯只會復原那一件、程式不倒；真的結束時 start.bat/start.sh 會自動重啟（退避等待、連續失敗才停下來請你看訊息）；port 被占用自動換 port；狀態檔損壞自動從備份還原；中斷的工作會標 interrupted 讓你一鍵重試。\n崩潰紀錄在本機 crash-reports.log（自動輪替、不上傳），回報問題時附上它最有幫助喵。"},
	{[]string{"綁定專案", "綁專案", "專案綁定", "project", "綁定", "資料夾"},
		"綁定專案喵：左側邊欄「綁定專案」選你的工作資料夾，系統自動偵測 git 和技術棧，之後 Bot 會在正確的目錄工作、改 code 用 git worktree 隔離，不會弄亂你正在用的分支。\n每個專案可以設預設 Bot/群組喵。"},
	{[]string{"信任", "trust", "權限", "supervised"},
		"信任階梯喵：supervised（重要動作先問你核准）、trusted（可自動執行）、propose-only（只提案不動手）。\n新匯入的 Bot 一律從 supervised 開始，合作順利再調高。\n提醒：這是流程把關，不是 sandbox 隔離，Bot 還是在你的電腦上執行喵。"},
	{[]string{"速度", "變慢", "很慢", "首字", "延遲", "latency", "speed", "快速模型", "預熱"},
		"速度優化喵 ⚡：簡單/中等任務先用快速模型、複雜任務（架構/除錯/重構/多步驟）直接用主力模型，對話開頭會顯示判斷理由；首字立刻送出不等緩衝；網頁啟動會預熱一個 Pi 程序（HERDINGCATS_PI_POOL=0 可停用）。到「成本中心」看 ⚡ 速度儀表：各模型首字/總時 p50/p95 都是本機實測，沒跑過就老實顯示無資料；指令 herdingcats speed 喵。"},
	{[]string{"成本", "cost", "額度", "用量", "token"},
		"成本中心喵：左側「成本中心」看每週額度、用量和各 Bot 花費，超額會警告，也能開智慧路由（簡單問題用快速模型省錢）。\n查不到的用量會老實顯示查不到，不會編數字喵。"},
	{[]string{"mcp", "外部工具", "工具池", "連接工具"},
		"MCP 讓所有 Bot 共用外部工具喵（檔案、資料庫、GitHub、公司系統都可以）：\n1. 到「設定」頁的 MCP 區加入 server：本機程式填指令（例如 npx + 套件名），遠端填 URL\n2. 金鑰用 $環境變數 引用（例如 AP" + "I_KEY=$MY_K" + "EY），不要寫明文\n3. 按「測試連線」看工具清單；預設所有 Bot 都能用，也可以在同一頁勾選每位 Bot 能用的工具\n4. 刪除/寫入/執行這類工具，Bot 呼叫前會先到「需要你」等你核准（autonomous 信任除外）\n也可以用指令：herdingcats mcp list / test / tools / call 喵。"},
	{[]string{"語音輸入", "麥克風", "speech", "看圖", "視覺模型", "ocr", "圖片辨識", "音訊轉文字", "錄音轉文字", "pptx", "xlsx", "匯出簡報", "匯出試算表", "交付物產生", "deliverable"},
		"多模態與交付物喵 🎤📽️：\n• 圖片：貼上/附加後小卡會標示「👁️ 視覺模型」或「📎 僅路徑」——依 Pi 模型清單的 images 欄位判讀，查不到就老實標未知，Bot 看不到時不會假裝。OCR 需自己設定外部工具環境變數 HERDINGCATS_OCR_CMD，沒設定就不做辨識喵。\n• 語音輸入：composer 的 🎤 按鈕用瀏覽器辨識（zh-TW、即時進輸入框），音訊不經 HerdingCats 上傳；Firefox 不支援會明說。\n• 音訊附件：可附加錄音，轉文字需設定 HERDINGCATS_TRANSCRIBE_CMD 外部工具，沒設定會老實說無法轉。\n• 交付物：成果庫每份成果可匯出 PPTX 簡報/XLSX 試算表/HTML/Markdown/CSV（存成新成果可下載）；指令 herdingcats deliverable create --kind slides|sheet|report --title \"...\" --input file.json，deliverable templates 看範本喵。"},
	{[]string{"附加", "貼上圖片", "貼圖", "上傳檔案", "attachment", "@"},
		"對話裡可以附加檔案和圖片喵：首頁和 Bot 對話頁都有「📎 附加檔案/圖片」按鈕，也可以直接 Ctrl+V 貼上圖片、或把檔案拖進來，附件會變成小卡片、可以移除，送出時一起交給 Bot。\n打 @ 會跳出 Bot 清單（中文名或英文 id 都能搜尋），選了就交棒給那位 Bot。\n小提醒：圖片以檔案路徑交給 Bot，模型要支援視覺才真的看得到圖，不支援時 Bot 會老實說看不到喵。"},
	{[]string{"自動重試", "重試", "失敗了", "出錯", "證據", "假完成"},
		"Bot 出錯會先自己恢復喵：連線/服務暫時問題自動重試（最多 2 次、對話裡看得到）；原路徑失敗改替代模型；宣稱完成卻沒證據會被追問補證據，補不出來不會假裝完成。最後真的失敗，錯誤訊息會附白話診斷和下一步建議喵。"},
	{[]string{"你是誰", "你好", "哈囉", "hello", "hi"},
		"喵！我是貓咪小幫手，HerdingCats 的駐點小幫手 🐱\n上手、連 AI、分享 Bot、Bot 卡住、快捷鍵……使用這個程式的任何問題都可以問我。\n還沒連 AI 時我先用內建常見問題回答；連上 AI 後我會更聰明喵！"},
}

// matchHelperFAQ returns the FAQ answer for text, or "".
//
// ASCII keys match on word boundaries only: plain substring matching made
// "hi" fire on "this page is blank", "tag" on "stage", and so on, so the
// cat answered greetings instead of letting the AI handle the question.
// CJK keys keep substring matching (no word boundaries to anchor on).
func matchHelperFAQ(text string) string {
	t := strings.ToLower(strings.TrimSpace(text))
	if t == "" {
		return ""
	}
	for _, e := range helperFAQ {
		for _, k := range e.keys {
			if faqKeyMatches(t, strings.ToLower(k)) {
				return e.answer
			}
		}
	}
	return ""
}

func faqKeyMatches(t, k string) bool {
	ascii := true
	for _, r := range k {
		if r > 127 {
			ascii = false
			break
		}
	}
	if !ascii {
		return strings.Contains(t, k)
	}
	for from := 0; ; {
		i := strings.Index(t[from:], k)
		if i < 0 {
			return false
		}
		i += from
		beforeOK := i == 0 || !isASCIIWordByte(t[i-1])
		end := i + len(k)
		afterOK := end == len(t) || !isASCIIWordByte(t[end])
		if beforeOK && afterOK {
			return true
		}
		from = i + 1
	}
}

func isASCIIWordByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b == '_'
}

func (ws *webServer) helpAPI(w http.ResponseWriter, r *http.Request) {
	a := ws.app
	if r.Method != "POST" {
		writeJSON(w, 405, map[string]any{"error": "POST only"})
		return
	}
	var req struct {
		Text string `json:"text"`
		Page string `json:"page"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil || strings.TrimSpace(req.Text) == "" {
		writeJSON(w, 400, map[string]any{"error": "請輸入想問貓咪小幫手的問題"})
		return
	}
	if ans := matchHelperFAQ(req.Text); ans != "" {
		writeJSON(w, 200, map[string]any{"source": "faq", "answer": ans})
		return
	}
	if !a.aiConfigured() {
		writeJSON(w, 200, map[string]any{"source": "faq", "answer": "喵，這題我需要連上 AI 才能好好回答你。\n先到「設定」連 AI：「使用現有的 Pi 設定」一鍵完成，或填公司 LiteLLM 網址＋API Key。\n在那之前，這些我可以立刻回答：怎麼開始、連不上 AI、怎麼分享 Bot、Bot 卡住了、快捷鍵——點下面的建議問題試試喵！"})
		return
	}
	bot, err := FindBot(a.store.Home, "cat-helper")
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": "找不到貓咪小幫手 Bot，請重新開啟程式讓它自動安裝"})
		return
	}
	objective := req.Text
	if req.Page != "" {
		objective = "[使用者目前在 Web 介面的「" + req.Page + "」頁面]\n" + objective
	}
	job, err := a.startJob(bot, objective, "", "貓咪小幫手", execOptions{source: "web-help", route: "cheap-first"}, "")
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
		return
	}
	writeJSON(w, 200, map[string]any{"source": "ai", "job": a.jobView(job)})
}
