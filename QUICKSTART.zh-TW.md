# 🐱 HerdingCats 快速上手（同事版，開箱即用）

不用終端機、不用懂 Go、不用管理 Bot。**雙擊、用中文打字、點按鈕**，就這樣。
Windows 和 Linux 都一樣三步驟。

## 三步驟

### 1️⃣ 雙擊開啟（Windows / Linux 一樣簡單）

| | Windows | Linux |
|---|---|---|
| 雙擊這個 | **`start.bat`** | **`HerdingCats.desktop`** |
| 第一次 | 自動組裝（約一分鐘），之後雙擊就直接開 | 同左 |
| 缺少免費工具 Go | 中文說明後問你要不要自動安裝（winget），按 Enter 同意 | 中文說明後問你要不要自動安裝（apt/dnf/pacman/zypper/brew），按 Enter 同意，會需要你的密碼 |
| 雙擊沒反應 | 看黑色視窗中文說明（不會自己消失） | 在資料夾右鍵「在終端機開啟」，打 `sh start.sh`（不用執行權限） |

> Linux 小提醒：第一次雙擊 `.desktop` 檔案，有些桌面環境會先問，
> 在檔案上按右鍵選「允許啟動 / Allow Launching」之後就能雙擊了。
> macOS：執行 `sh start.sh`。
>
> 已經安裝過的同事：雙擊桌面「HerdingCats 貓咪團隊」捷徑就好
> （Windows / Linux 都有，Linux 也能在應用程式選單搜尋 HerdingCats）。

**Windows 第一次開啟可能跳出的畫面（都是正常的）：**
- **SmartScreen「Windows 已保護您的電腦」**：因為程式還沒買數位簽章。
  點「其他資訊」→「仍要執行」就好，只需要做一次。
- **防毒軟體提醒**：自己組裝的新程式偶爾會被誤判。確認資料夾是同事給的
  官方版本後，選「允許 / 保留」；不放心就先問提供資料夾的同事。
- **PowerShell 執行原則**：用 `start.bat` 完全不需要改任何設定。
  只有自己跑 `install.ps1` 被擋時，才需要
  `powershell -ExecutionPolicy Bypass -File .\install.ps1`。
- **ARM64 電腦**（少數筆電）：組裝會自動產生對應版本；若同事給你現成
  exe，請確認檔名是 `herdingcats-windows-arm64.exe`，一般電腦是 amd64。

### 2️⃣ 瀏覽器會自動打開貓咪團隊介面
第一次會看到歡迎卡：
0. 連上 AI（二選一）：**這台電腦已經設定好 Pi 的話**，歡迎卡會出現「✅ 使用現有的 Pi 設定（推薦）」，點下去就好，不用填金鑰、也不會修改你的 Pi 設定。還沒設定 Pi 的話，點「🔌 設定公司 AI 連線」，填公司 LiteLLM 網址和金鑰、選模型（約一分鐘，網址金鑰向 IT 索取；金鑰只存在這台電腦）。
1. 再點你的工作（前端 / Java / Python / 資料 / PM / 全團隊），團隊自動設定好。
2. 點一個範例（修 bug、寫週報、查 Jira…），或直接用中文打你想請 Bot 幫忙的事。
3. 按「送出」。

> 瀏覽器沒自動打開？視窗會印出連結（`http://127.0.0.1:…`），
> 複製貼到瀏覽器就好。透過 SSH 連到 Linux 主機的同事，視窗會教你
> 怎麼把連結轉到自己電腦的瀏覽器，照著做就好。

### 3️⃣ 需要你決定時，點按鈕就好
Bot 需要核准或回答時，上面會出現「🔔 需要你」，點進去按 ✅ 核准 / ✖ 拒絕 / 💬 回答。
其他事（巡邏檢查、預算守門、失敗重試、記憶）全部自動，不用你管。

## 中文輸入小提醒
- **注音/拼音選字時按 Enter 不會誤送**，選完字再按 Enter 才是送出。
- Shift+Enter 換行。
- 打 `@` 會跳出 Bot 清單，點一位就能交棒給他。
- 檔案可以直接拖進來，或複製圖片貼上。

## 疑難排解

| 狀況 | 怎麼辦 |
|---|---|
| 雙擊沒反應（Windows） | 看黑色視窗的中文說明（它不會自己消失）；把訊息截圖給提供資料夾的同事 |
| 雙擊沒反應（Linux） | 右鍵 `.desktop` 選「允許啟動 / Allow Launching」；或在終端機打 `sh start.sh` |
| 說缺少 Go | 按 Enter 同意自動安裝；公司網路擋住的話，請同事給你組裝好的程式放進資料夾，再雙擊 |
| 瀏覽器沒自動打開 | 複製視窗印出的 `http://127.0.0.1:…` 連結貼到瀏覽器（Linux 可能已自動複製到剪貼簿） |
| SmartScreen 擋住 | 「其他資訊」→「仍要執行」，只需要一次 |
| 注音按 Enter 就送出了 | 不會的——選字中 Enter 是選字，選完再按一次才是送出 |
| 畫面說「練習模式（DEMO）」 | 還沒裝 Pi 或還沒選擇 AI 連線。先在「⚙️ 設定」沿用現有 Pi 或完成 LiteLLM 設定（見 [docs/litellm-setup.zh-TW.md](docs/litellm-setup.zh-TW.md)）；沒裝 Pi 請同事協助，裝好重新雙擊就好 |
| 設定連線失敗（401/404/逾時） | 401 是金鑰問題、404 是網址問題、逾時先確認公司網路/VPN。詳見 [docs/litellm-setup.zh-TW.md](docs/litellm-setup.zh-TW.md) |
| 公司網路連不上 | HerdingCats 本身只在本機跑，不需要網路；只有真的 Bot 要連模型服務時才需要 |
| 黑色視窗可以關嗎 | 開著代表團隊在運作；關掉就停止，下次雙擊再開，任務和記憶都還在 |

## 常見問題
- **我要學指令嗎？** 不用。想用終端機的人可以打 `herdingcats ask "…"`，效果一樣。
- **Bot 會亂改我的檔案嗎？** 改 code 的任務在隔離的 worktree 裡做，不碰你正在用的檔案；重要動作要你核准。
- **我的資料會上傳嗎？** 任務、記憶、設定都存在你電腦的 `~/.herdingcats`。
- **怎麼分享給其他同事？** 把整個資料夾給他，Windows 叫他雙擊 `start.bat`、Linux 雙擊 `HerdingCats.desktop`。進階：`herdingcats share` 匯出你的團隊設定。

更完整的說明：[docs/for-colleagues.zh-TW.md](docs/for-colleagues.zh-TW.md)
