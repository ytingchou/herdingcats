# HerdingCats v0.9.0 實機驗證 + 同事試用清單

目的：一次驗掉大未知——真實 Pi/herdr、Windows 雙擊 Web UI、
中文輸入、同事不用終端機能不能自己完成第一個任務。
全部用拋棄式 repo，不碰正式專案、不建 release。

> 注意：目前還沒有 release / dist tag，安裝方式是 clone repo +
> 用 Go 建置；文件與 install 腳本已如此標示。

## A. 你自己先驗（約 15 分鐘）

```powershell
git clone https://github.com/ytingchou/herdingcats.git
cd herdingcats
.\install.ps1
herdingcats version    # 應為 0.9.0（與 internal/core/types.go 的 Version 一致）
herdingcats doctor
herdingcats pi doctor
herdingcats herdr doctor
```

通過：pi / herdr 都顯示找到，不是 NOT FOUND、不是 DEMO。

### A1. 真實 Pi 任務
```sh
herdingcats run assistant "用一句話介紹你自己，不要用任何工具"
herdingcats cost
```
通過：回覆不是 DEMO 罐頭；成本中心用量有數字或誠實顯示 unavailable。

### A2. Worktree + 證據門（拋棄式 repo）
```sh
mkdir hc-test && cd hc-test && git init && echo hi > README.md
git add . && git commit -m init && cd ..
herdingcats run python-engineer --worktree --repo ./hc-test "新增 hello.py，印出 hello herdingcats"
herdingcats review <task-id>
```
通過：review 看到真實 diff、主 checkout 沒被改、任務帶證據才完成。

### A3. Web UI + 中文（重點）
1. 雙擊桌面「HerdingCats 貓咪團隊」，或 `herdingcats open`
2. 用注音/拼音打一句中文，組字中按 Enter——不應誤送；選完字再送
3. Shift+Enter 換行；打 `@` 應跳 Bot 清單可點選
4. 點一個範例按鈕、點一張 Bot 卡片各聊一句
5. 貼上或拖一個檔案，看是否出現附件預覽
6. 看 health banner 與 inbox 頁面是否白話、按鈕好點

通過：全程不用終端機、中文不誤送、回覆不是 DEMO。

### A4. 成果庫 / 評測 / 成本 / 統籌
```sh
herdingcats bot list | tail -1        # 應為 (17 bots)
herdingcats ask --chief "幫我看今天有哪些事情需要處理"
herdingcats artifact list             # 剛完成的任務應自動進成果庫
herdingcats bot eval run jira-pm      # 起始案例；真 Pi 下應多數通過
herdingcats cost                      # 本週用量；金額有 provider 回報才顯示
```
Web：📦 成果庫預覽/交給 Bot 改進變新版、💰 成本中心長條圖、
Bot 卡片 🧪 評測、匯入預覽「在本機驗證」。
通過：成果版本遞增、評測結果誠實（DEMO 明標）、成本不編造金額。

## B. 同事試用腳本（找一位不愛終端機的同事，5 分鐘，你只觀察不教學）

只給他一句話：「雙擊桌面那隻貓，用中文請它幫你做一件事。」
記錄四件事：
- [ ] 從雙擊到送出第一句話，花了多久？（目標 < 2 分鐘）
- [ ] 中文組字有沒有誤送或卡住？
- [ ] 他知不知道現在 Bot 在做什麼、做完沒？
- [ ] 需要核准時，他找不找得到 inbox、敢不敢點？

他卡住的地方就是下一個要修的易用性問題，比再加功能重要。

## C. 回報格式（貼回來我收尾）
- pi / herdr 版本、doctor 輸出（遮公司主機名與敏感路徑）
- A1/A2/A3 各一句：過／不過 + task-id 或錯誤原文
- 同事試用四項結果 + 他原話一句
- usage 有沒有數字

驗完我把結果寫進 docs/integration-contracts.md 與 .agent/STATUS.md，
逐項劃掉 pending；失敗的就修 adapter，不假裝通過。
