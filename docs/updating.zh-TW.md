# 更新 HerdingCats（每次新版怎麼做）

## 部署與更新流程（clone → install）
首次：`git clone`（或 sync tag）→ Windows 跑 `.\install.ps1`、
Linux/macOS 跑 `sh install.sh`。安裝會組裝、建桌面捷徑與
supervisor/watchdog 入口、啟動並驗證。

更新新版：`git pull`（或 sync 新 tag）→ **重跑同一個 install 腳本**。
它會自動：偵測正在跑的實例（`~/.herdingcats/server.json`）→
優雅停止 → 重新組裝 → 新版驗證 → 保留上一版 `.prev` → 換版 →
以 supervisor 重新啟動 → 健康驗證（server.json 版本吻合）→
失敗自動退回上一版重啟。資料在 `~/.herdingcats` 不受影響。

## 自動升級做了什麼
1. 偵測原始碼版本（`internal/core/types.go`）與現有程式版本
2. 版本不同或原始碼較新 → 自動重新組裝（有 Go 時）
3. 新版先驗證能跑（`version` 自檢），上一版保留為
   `herdingcats.prev` / `herdingcats.exe.prev`
4. 驗證失敗或組裝失敗 → 自動退回上一版開啟，不會開不起來
5. 你的資料在 `~/.herdingcats`（Bot、記憶、設定、任務），
   更新不覆蓋；新版內建 Bot 自動補進

## Windows PowerShell 5.1 編碼注意（v0.17.2 起已修正）
Windows 內建的 PowerShell 5.1 讀沒有 BOM 的 `.ps1` 會當 ANSI，
中文變亂碼後引號/大括號也跟著壞，出現 `missing closing }` 解析錯誤。
v0.17.2 起 `install.ps1`、`start.bat` 改為 **ASCII-only**（英文訊息，
桌面捷徑中文名用 Unicode code point 組出），有沒有 BOM、哪種
codepage 都能正確解析；`install.ps1` 另外保留 UTF-8 BOM。
看到舊版亂碼錯誤時，sync v0.17.2 以上再重跑 install 即可，
不要自己用記事本另存改編碼。

## 沒有 Go 的電腦
請同事給你對應架構的 `herdingcats-windows-amd64.exe`（或 arm64 /
linux 版）放進資料夾再雙擊；版本不符時畫面會明說，不會默默跑舊版。

## 回退到上一版
- 快：把 `herdingcats.prev` 改名回 `herdingcats`（Windows：
  `herdingcats.exe.prev` → `herdingcats.exe`）再雙擊
- 正式：sync 舊 tag 後雙擊，自動組裝舊版
- 資料相容：狀態檔有 schema 版本保護，太新的資料舊版會拒絕覆寫
  並明說，不會弄壞

## Auto-healing（不用你管的部分）
- 單一請求/Bot 工作出錯：只復原那一件，程式不倒，紀錄在
  `~/.herdingcats/crash-reports.log`（本機、自動輪替、不上傳）
- 程式異常結束：`start.bat`/`start.sh` watchdog 自動重啟
  （2→8→18→30 秒退避；跑超過 60 秒才崩潰不算連續失敗；
  連續 5 次才停下來請你看訊息）。停用：`HERDINGCATS_NO_WATCHDOG=1`
- port 被占用（舊實例還在）：自動換 free port 開
- 狀態檔損壞：自動從備份還原；中斷的工作標 interrupted 可重試
- 健康檢查：`GET /api/version`（版本/uptime/goroutines/記憶體/
  已復原崩潰數）；`GET /api/debug/pprof/` 需 token、本機限定

## 回報問題時附什麼
版本（畫面或 `herdingcats version`）、`crash-reports.log` 最後一段、
你做了什麼。不要附 API Key——紀錄已自動去敏，但也別自己貼金鑰。
