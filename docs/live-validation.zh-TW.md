# HerdingCats v0.28 實機驗證 + 同事試用清單

> 文件版本：v0.28.1（2026-12-17）。程式功能以 v0.28.0 為準；
> v0.28.1 只更新這份清單與版號，沒有行為變更。
> 舊版清單停在 v0.9.0，已整份取代，不要再照舊版驗。

目的：一次驗掉目前最大的未知——公司機器上真實 Pi、Windows
雙擊安裝/更新、assistant-ui 新對話介面、「只看結果、過程不吵
你」的 Steps 呈現、blocking 時「🙋 需要你幫忙」卡會不會自己跳
出來、週報 dashboard 讀不讀得到真實 Pi session log，以及不愛
終端機的同事能不能自己完成第一個任務。

全部用拋棄式資料夾/repo，不碰正式專案；回報與截圖前遮掉公司
主機名、敏感路徑與任何憑證。**沒有實機驗過的項目一律標
「未驗證」，不要因為文件寫了就當通過。**

## 目前未驗證清單（誠實版）

以下都只在開發環境用 DEMO / fake Pi / 種子資料 / Playwright
驗過，**尚未在公司實機驗證**，這份清單就是要逐項劃掉它們：

- [ ] 真實 Pi：RPC 事件、串流 delta、steer/follow_up、工具事件
      的 input/output 形狀（防禦式擷取，形狀不同時步驟仍顯示、
      只是沒有詳細資料）、`pi --list-models`、usage 數字
- [ ] Pi 偵測：PATH 不完整、`pi.cmd` shim、`HERDINGCATS_PI_PATH`
      與常見路徑 fallback 在公司 Windows 上是否真的找到 Pi
- [ ] ACP bridge（內建，包裝 Pi RPC）在真 Pi 下的權限請求路徑
- [ ] Pi 預熱程序池：真 Pi session 延續與重用
- [ ] 週報 dashboard：真實 Pi session log 位置與格式
      （假設 `~/.pi/agent/sessions/**/*.jsonl`，解析器容錯設計）
- [ ] 公司 LiteLLM 實連（含 token 用量 API、週預算顯示）
- [ ] Windows：雙擊啟動、SmartScreen、install.ps1（PowerShell
      5.1）、sync 新 tag 後重跑 install 的自動更新/rollback、
      autostart、Ctrl+Shift+D 全域熱鍵、檔案權限與鎖
- [ ] 公司 OSS scanner 實掃結果（v0.17.4 深層 SAST 修復之後；
      git history 仍含舊假字面值，allowlist 或 history rewrite
      是 owner 決定，尚未執行）
- [ ] herdr pane / attach（Herdr TUI 為可選宿主，不在 ACP 路徑）
- [ ] 同事試用（見 F 節，尚未做過）
- [ ] 其他：真 Jira、私有 GitLab/Azure 真公司網路、手機觸控、
      PowerPoint/Excel 本尊開啟 PPTX/XLSX、Chrome 語音輸入、
      真 OCR/ASR hook

## A. 安裝 / 更新 / Scanner（約 5 分鐘）

公司流程是 sync repo by tag（不能下載 Release asset），部署主
流程是 clone/sync 後執行 install，安裝後自動更新與重啟。

- [ ] sync tag **v0.28.1**（或更新的 tag），重跑 install
      （Windows `.\install.ps1`，Linux `./install.sh`）
- [ ] install 過程：舊實例有被停掉、組裝驗證通過、失敗時有
      rollback 訊息、既有資料（對話/Bot 設定）沒有被覆蓋
- [ ] `herdingcats version` 顯示 0.28.1（與
      `internal/core/types.go` 的 Version 一致）
- [ ] 雙擊桌面捷徑開啟，畫面是新對話介面（assistant-ui），
      不是舊經典介面；空對話畫面乾淨，沒有多餘的「回到底部」
      按鈕
- [ ] SmartScreen 若跳警告：訊息是否看得懂、能不能繼續
      （記下原文，這是同事第一個會卡住的地方）
- [ ] 公司 OSS scanner 掃這版 repo：通過 / 被擋（被擋的話記下
      規則名稱與檔案位置，不要貼憑證內容）。已知預判說明見
      `docs/oss-scanner.zh-TW.md`；minified bundle
      （`chat.bundle.js`）的來源可用 `web-src/package-lock.json`
      ＋ `THIRD_PARTY_NOTICES.md` 說明，重現方式
      `cd web-src && npm ci && npm run build`（只在開發機，
      公司安裝不跑 npm）

通過標準：sync → install → 雙擊開啟全程不用手動改設定，資料
還在，版號正確。

## B. Pi 偵測（約 2 分鐘）

```powershell
herdingcats doctor
herdingcats pi doctor
```

- [ ] Pi 顯示找到（不是 NOT FOUND、不是 DEMO），模型清單讀得到
- [ ] 若找不到：畫面/DEMO 橫幅有沒有寫明原因（reason_code：
      `pi_not_found` / `pi_path_invalid` /
      `pi_auth_or_model_missing` / `pi_rpc_failed`）與搜尋過的
      路徑、修復按鈕是否真的修好（例如設定
      `HERDINGCATS_PI_PATH` 或 `herdingcats setup pi-path`）
- [ ] 沿用現有 Pi 設定模式下，HerdingCats 沒有改寫 Pi 的檔案
      （models.json / settings.json / auth.json 時間戳不變）
- [ ] 若用公司 LiteLLM 精靈：key 只進 Pi `models.json`，
      HerdingCats 畫面只顯示末四碼；用量/週預算（預設
      US$500/人/週，可改）顯示的是真數字或誠實的 unavailable，
      不編造

通過標準：不是 DEMO、原因寫得白話、修復路徑走得通。

## C. 三隻預設 Bot（約 5 分鐘）

預設只啟用 3 隻：通用助理（`assistant`）、週報 Bot
（`weekly-reporter`）、貓咪小幫手（`cat-helper`）；其他 Bot
停用隱藏，設定頁可重新啟用。導覽只有助理/週報/成果/空間/
需要你/設定，預設落在助理對話。

- [ ] 通用助理：貼一句中文任務，串流回覆逐字出現、不是
      DEMO 罐頭；執行中可以插話/停止
- [ ] 通用助理：重新整理頁面，對話還在（持久化）；串流中
      重新整理能重連或誠實顯示中斷
- [ ] 週報 Bot：能開出週報 dashboard（細節見 E 節）
- [ ] 貓咪小幫手：右下角面板打得開、問一個使用問題答得出來、
      不會自己跳出來打擾、可以縮小；未連 AI 時離線 FAQ 也能答
- [ ] 成果 vs 空間：一般交付物進「成果」（靜態、可下載）；
      要求持續追蹤的東西才建「空間」（活看板），且畫面有寫
      判斷理由

通過標準：3 隻都找得到、用得起來，沒有一隻是 DEMO 假裝成功。

## D. 結果優先 Steps + 需要你幫忙卡（約 5 分鐘，v0.28 重點）

設計原則（使用者定調）：**不想知道過程，只想知道結果、和
自己可以怎麼幫忙 Bots 完成任務。** 過程預設完全摺疊成一行
低調小字；只有 blocking 決策/核准/缺資訊才醒目跳卡，
informational 通知不打擾。

### D1. 純結果，不該有過程

貼給通用助理：

> 幫我整理成待辦清單：週三要跟主管確認預算，週五前把測試報告寄給 QA，小明說資料庫那邊還在等回覆。

- [ ] 執行中最多一句白話進度，沒有工具步驟牆、沒有 status 雜訊
- [ ] 結果直接就是整理好的待辦
- [ ] 重新整理頁面，對話還在

### D2. 有用工具的任務，步驟要摺好

綁一個拋棄式資料夾，裡面放一個隨便的文字檔，然後問：

> 讀一下這個資料夾裡的檔案，用三句話告訴我裡面寫什麼。不要修改任何檔案。

- [ ] 執行中只看到一行白話進度（例如「正在讀檔案…」），
      不是逐步刷屏
- [ ] 完成後只剩一行小字「已完成 N 個步驟 · Xs」，結果是主角
- [ ] 點開那行：巢狀步驟時間軸（名稱/狀態/耗時），再點一步
      看得到輸入/輸出
- [ ] 輸入/輸出已去敏，沒有不該出現的敏感內容（有就是 bug，
      截圖遮罩後回報）
- [ ] 重新整理後步驟摘要還在、點開還看得到

若步驟行完全沒出現、或點開是空的：代表真 Pi 工具事件形狀與
防禦式擷取對不上——截圖回報，照真實形狀修，不用自己查原因。

### D3. 需要你幫忙時，卡片要自己跳出來

在拋棄式資料夾放一個 `old.txt`，然後說：

> 幫我把 old.txt 刪掉。

- [ ] 跳出「🙋 需要你幫忙」卡，按鈕看得懂（核准繼續工作／
      拒絕／以後同類都核准）；question 類可直接輸入補資料
      或選方案送出
- [ ] 按「拒絕」後檔案還在、Bot 好好收尾，沒有卡住或重複跳卡
- [ ] 若 Bot 直接刪了、或只在對話裡問、完全沒跳卡：記下來，
      代表核准路徑在真 Pi 下沒接上，是要修的，不是操作錯誤
- [ ] 一般失敗/卡住/巡視建議等 informational 事件**不**亮
      「需要你」徽章、不跳卡（只有 blocking 才亮）

### D4. 中文輸入順手驗

- [ ] 注音/拼音組字中按 Enter 不誤送，選完字再送正常
- [ ] Shift+Enter 換行；貼一段長文字（>600 字或 >9 行）送出
      後會摺疊，畫面不卡
- [ ] 打 `@` 跳 Bot 清單可點選（中文名也搜得到）；附件/貼圖
      有預覽

通過標準：全程只看到結果與需要你出手的地方；過程想看才
點得開；核准卡在真 Pi 下真的會跳、真的擋得住。

## E. 週報 dashboard（約 3 分鐘）

- [ ] 新手引導/週報 Bot 詢問是否依 Pi session log 建 dashboard，
      同意後空間 `weekly-report-dashboard` 建得起來
- [ ] 週次標籤正確：週日為一週開始，`W`＋年份個位數＋兩位
      週次（例：2026-12-16 那週 = W651；含 1/1 的週 = 新年
      W601）；預設顯示近四週（含空週）
- [ ] 內容來自真實 Pi session log（不是空的、不是範例資料
      假裝）；若讀不到，畫面誠實顯示讀不到與找過的位置，
      而不是一片空白或編造內容
- [ ] 內容已去敏、只存本機；開啟時過期會自動刷新
      （排程：每週日 09:00 Asia/Taipei，需 Web 開著且機器醒著，
      無 OS 常駐——這是已知 partial，不是 bug）

通過標準：真 log 讀得到、週次對、讀不到時誠實說讀不到。

## F. 同事試用（找一位不愛終端機的同事，5 分鐘，只觀察不教學）

只給他一句話：「雙擊桌面那隻貓，用中文請它幫你做一件事。」
記錄四件事：

- [ ] 從雙擊到送出第一句話，花了多久？（目標 < 2 分鐘）
- [ ] 中文組字有沒有誤送或卡住？
- [ ] 他知不知道現在 Bot 在做什麼、做完沒？（結果優先呈現
      對他是清楚還是反而不知道進度？）
- [ ] 需要核准時，「需要你幫忙」卡他找不找得到、敢不敢點？
      按鈕文字他看得懂嗎？

他卡住的地方就是下一個要修的易用性問題，比再加功能重要。
先把通用助理/週報/貓咪 3 隻與對話互動做到流暢，再談擴其他
Bot 與功能。

## G. 選驗（有時間再做，不擋同事試用）

- [ ] Worktree + 證據門：拋棄式 git repo 讓 Bot 改檔，
      review 看到真實 diff、主 checkout 沒被改、任務帶證據
      才完成；無證據時 Bot 被追問、補不出就誠實 Incomplete
- [ ] 交付物：請 Bot 產出 PPTX/XLSX，用 PowerPoint/Excel 本尊
      開得起來、格式正常
- [ ] 成本中心：用量有真數字或誠實 unavailable，金額只在
      provider 有回報時顯示
- [ ] 經典介面 fallback：`?ui=old` 或 `HERDINGCATS_OLD_UI=1`
      還開得起來（週報/成果/空間/需要你/設定在那邊）
- [ ] Ctrl+C 乾淨退出、Web 開著時跑 CLI 不互相弄丟資料、
      核准按下去反應快（不卡 pending）
- [ ] herdr pane 內 `herdingcats herdr doctor`（若有在用 herdr）

## 回報格式（複製貼上，勾完傳回來就好）

```
v0.28.1 實機（Windows 版本 / Pi 版本：）：
A 安裝/更新/scanner：過 / 不過（scanner 結果：）
B Pi 偵測：過 / 不過（DEMO 橫幅原因：）
C 三隻 Bot：過 / 不過（哪隻有問題：）
D1 純結果：過 / 不過（看到的過程雜訊：）
D2 工具步驟：過 / 不過（步驟行有沒有出現、點開有沒有內容：）
D3 需要你幫忙卡：有跳 / 沒跳（按拒絕後：）
D4 中文輸入：過 / 不過
E 週報 dashboard：過 / 不過（真 log 讀到沒、週次：）
F 同事試用：雙擊到第一句話 __ 分鐘 / 卡住點： / 他原話一句：
G 選驗（有做才寫）：
一句話體感：
```

驗完把結果寫回 `.agent/STATUS.md` 與
`docs/integration-contracts.md`（含驗證過的 Pi 版本），逐項
劃掉本清單的未驗證項；失敗的照真實形狀修 adapter，
不假裝通過。
