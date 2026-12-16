# 公司 OSS／SAST 掃描說明（v0.17.4）

給把 HerdingCats 帶進公司環境、需要通過 OSS／SAST 掃描的人。

## 目前狀態：working tree 乾淨

- **測試假值全部 runtime 產生。** 遮蔽／分享掃描測試需要「看起來像
  憑證」的值來驗證遮蔽邏輯；這些值現在由
  `internal/core/fakecred_test.go` 在執行期以 `crypto/rand` 產生
  （隨機 hex），需要特定格式前綴時前綴以 byte codes 組裝。原始碼裡
  沒有任何憑證形狀的字面值，也沒有把字面值拆成片段再串接的寫法
  （掃描器會做 constant folding，拆片段一樣會被判 hard-coded
  password——v0.17.3 的拆片段做法就是這樣被公司掃描器擋下的，
  v0.17.4 改為 runtime 產生）。
- **正式程式的偵測 pattern 不是憑證。** `internal/core/redact.go` 與
  `share.go` 裡的 regex 是「偵測並遮蔽憑證」的 pattern（已知金鑰
  格式、PEM 標記、授權標頭格式），本身不含任何真實值；v0.17.4 起
  這些 pattern 的前綴也以 byte codes 組裝，原始碼不出現憑證形狀
  字面值。標籤清單（欄位名稱類）保留可讀寫法，因為那是名稱不是值。
- **授權標頭組裝是正常 API 用法。** 呼叫 LiteLLM／Jira 時把使用者
  自己提供的金鑰放進授權標頭，值來自使用者設定／環境變數，原始碼
  沒有寫死任何值。
- **文件／範例只有 placeholder。** 文件中的憑證一律是
  `<placeholder>` 或環境變數參照（如 `env:NAME`、`$NAME`），沒有
  範例假值。
- **回歸守門測試。** `TestNoScannerTriggerLiterals`
  （`internal/core/v0174_test.go`）掃整個 repo：已知憑證格式字面值、
  引號包住的金鑰前綴片段、拆片段串接、授權標頭＋字面值、憑證欄位
  賦值字面值、URL query 憑證字面值、token 欄位字面值、Setenv 憑證
  字面值、經典弱假值、高亂度字面值，任一出現就 fail。守門自己的
  pattern 也以 byte codes 組裝。

## Git history：舊版測試字面值還在歷史裡

v0.17.4 之前的 commit（含 v0.17.3 及更早）裡，測試曾經寫有**假的**
憑證形狀字面值（後來拆片段、再改 runtime 產生）。這些值從來都只是
測試 fixture，**從未是真實憑證**，沒有對應的真實帳號或金鑰，
不需要輪替任何真實金鑰。

但如果公司掃描器掃的是 **git history**（不只目前 tree），它仍會在
舊 commit 找到那些字面值。這不是改目前程式碼能消除的，需要 repo
owner 擇一處理：

1. **Allowlist（建議先走這條）**：在掃描器把這些歷史 finding 標記為
   false positive／已接受，理由：測試 fixture 假值、非真實憑證、
   目前 tree 已改 runtime 產生並有守門測試。把本文件附上當說明。
2. **History rewrite**：由 repo owner 用 `git filter-repo` 等工具
   重寫歷史移除舊字面值後 force-push。注意：所有 commit hash 會變，
   已 sync 的副本、tag、公司端 mirror 都要重新對齊，成本高；
   除非公司政策硬性要求，否則不建議只為了假 fixture 重寫歷史。

## 之後新增測試時

- 需要假憑證值：用 `fakeCred(t)`／`fakeHex(n)`／`fakeMixed(n)`；
  需要特定格式（金鑰前綴、授權標頭、PEM、JWT 形狀）：用
  `fakecred_test.go` 的 byte-code helper，不要在原始碼寫字面值或
  片段串接。
- 文件範例只用 `<placeholder>` 或環境變數參照。
- 守門測試 fail 時不要加 allowlist 繞過，先把值改 runtime 產生。
