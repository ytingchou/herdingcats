# 快速開始

## 安裝

```sh
git clone <repository-url> && cd herdingcats
./install.sh          # Linux
.\install.ps1         # Windows PowerShell
```

企業／離線環境：從內部 Git mirror clone，或 sync `dist-v<version>` tag
（只含預編譯 binary + README + SHA256SUMS）。執行前先驗證 checksum。

## 第一次執行

```sh
herdingcats init     # 建立 ~/.herdingcats，安裝 12 個 Bot + 6 個群組
herdingcats doctor   # 實際檢查 Git、Herdr、Pi、SSH，不假裝成功
herdingcats bot list
herdingcats chat assistant "你好"
```

若未安裝 Pi，chat/run 使用明確標示的 **DEMO runtime**（不消耗 token）。
安裝 Pi 後 HerdingCats 會自動偵測，並沿用你既有的 Pi provider／model 設定，
絕不要求重複輸入憑證。模型預設 `inherit`；可在
`~/.herdingcats/config.yaml` 或各 Bot 的 `bot.yaml` 設定別名，HerdingCats 不寫死
model ID。

## 資料位置

`HERDINGCATS_HOME`（預設 `~/.herdingcats`）：`bots/`、`groups/`、`config.yaml`、
`state.json`（含 `.bak`）、`audit.jsonl`、`memory/`、`registries/`。
備份就是複製整個資料夾。

下一步：[建立你的第一個 Bot](create-your-first-bot.zh-TW.md)
