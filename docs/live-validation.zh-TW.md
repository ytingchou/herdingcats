# HerdingCats v0.2.0 實機驗證清單（Pi + herdr）

目的：一次驗掉目前唯一的大未知——真實 Pi RPC、herdr pane 控制、Pi extension
註冊。約 15 分鐘，全部在拋棄式 repo 做，不碰正式專案、不建 release。

## 0. 前置

```powershell
git clone https://github.com/ytingchou/herdingcats.git
cd herdingcats
.\install.ps1          # 有 Go 就從原始碼建置，自動跑 init + doctor
herdingcats version    # 應為 0.2.0
```

Linux 改用 `./install.sh`。若公司機器沒有 Go、也不能下載 release，
先停在這裡回報，不要改用來路不明的 binary。

## 1. 能力查核（唯讀，先看這三個）

```sh
herdingcats doctor
herdingcats pi doctor
herdingcats herdr doctor
herdingcats herdr status    # 在 herdr pane 裡面跑一次
```

通過標準：pi / herdr 都顯示找到（不是 NOT FOUND、不是 DEMO）。
把這四段輸出整段貼回來（先遮掉任何公司主機名／路徑裡的敏感字串），
我據此記錄驗證過的 Pi / herdr 版本。

## 2. 第一個真實任務（驗 Pi RPC）

```sh
herdingcats run assistant "用一句話介紹你自己，不要用任何工具"
herdingcats task list
herdingcats usage
```

通過標準：回覆不是標示 DEMO 的罐頭文字；usage 若 Pi 有回報 token 就顯示
數字，沒有就顯示 unavailable（不造假）。失敗時貼錯誤訊息原文，
那通常是 RPC 欄位形狀對不上，我改 adapter，不用你猜。

## 3. Worktree + review（驗 v0.2 主線，用拋棄式 repo）

```sh
mkdir hc-test && cd hc-test && git init && echo hi > README.md
git add . && git commit -m init && cd ..

herdingcats run python-engineer --worktree --repo ./hc-test \
  "新增 hello.py，印出 hello herdingcats，並在檔頭寫一行註解"
herdingcats worktree list
herdingcats review <task-id>            # 應看到 hello.py 的真實 diff
herdingcats review <task-id> --commit-message
```

通過標準：diff 有內容（DEMO 時代是空的，真 Pi 動手才有）；主 checkout
`hc-test` 本身沒有被改動。清理等確認完再做：
`herdingcats worktree cleanup <task-id> --yes`（dirty 會被拒絕，那是正確行為）。

## 4. @mention 交棒 + inbox（各一次就好）

```sh
herdingcats group chat engineering-team "請 @code-reviewer 用一句話說你負責什麼"
herdingcats inbox list
```

通過標準：自動產生一筆委派給 code-reviewer 的任務並完成；inbox 沒有
假項目。想順便驗核准流：讓 Bot 用 request_human 工具提問，
項目應出現在 inbox，`herdingcats inbox answer <id> "你的回覆"` 能讓它繼續。

## 5. 回報格式（貼回來我就能收尾）

- pi / herdr 版本（doctor 輸出裡有）
- 第 2、3、4 步各一句：過／不過 + task-id
- 任何錯誤訊息原文（遮敏感資訊）
- usage 有沒有數字

驗完我會把結果寫進 `docs/integration-contracts.md` 與 `.agent/STATUS.md`，
把「live-validation pending」逐項劃掉；哪一步失敗就修哪個 adapter，
不假裝通過。
