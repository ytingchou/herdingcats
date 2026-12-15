# Bot 養成：記憶＋主動巡視＋教一次就會

Bot 越用越懂你，靠三件事：記得你的偏好、主動發現值得做的事、把成功做法存成技能。

## 🧠 個性與記憶

每個 Bot 有看得見、改得動的檔案（在 Bot 資料夾裡）：

- `SOUL.md`：它是誰、職責是什麼（第一段最重要）
- `MEMORY.md`：它記得的事，一行一件事
- `memory/`：主題記憶與還原快照

Web 介面點 Bot 卡片「🧠 個性與記憶」就能看和改；CLI：

```bash
herdingcats bot memory list assistant
herdingcats bot memory add assistant "週報一律用繁體中文"
herdingcats bot memory forget assistant "繁體中文"
herdingcats bot memory undo assistant
herdingcats bot soul assistant
```

**自動學習（先問你）**：任務完成後，Bot 會從對話裡找出值得記的事（偏好、決策、慣例、糾正），變成「待確認記憶」卡片出現在首頁，你按「記住」才真的存。按 👎 並寫一句哪裡不對，也會變成候選記憶。想省事可以開低風險自動儲存：`bot memory auto on`。

新記憶跟舊的衝突時（例如「週報用中文」→「週報改用英文」）會標示取代關係，確認後舊的自動移除；任何記憶變更都能 undo 還原。

工作前 Bot 只讀相關的記憶（最多 8 條），機密樣式會先遮罩。

**分享記憶**：預設不分享。分享 Bot 時勾選「包含記憶」才會帶上，而且一樣經過去敏掃描（金鑰、email、個人路徑會被移除並列在預覽）。

## 🌅 主動巡視（今日建議）

Bot 團隊會定期唯讀巡視，發現值得處理的事就列成「今日建議」：

- 放太久的 git 分支、改了很久沒提交的檔案
- 失敗還沒處理的任務、疑似 flaky 的任務
- 待你決定的事項堆積、失敗的觸發器、舊 worktree
- Jira 三天內到期的工單（有設定 Jira 時）

巡視**只看不動**：不會改檔案、不會動 Jira。你按「就這樣做」才會建立正常任務（信任與預算門檻照常）。「忽略」會讓同類建議降低優先（忽略 3 次同類就很少再出現），「稍後」延後一天。

```bash
herdingcats look                 # 今日建議
herdingcats look approve <id>    # 就這樣做
herdingcats look dismiss <id>    # 忽略
herdingcats look settings --frequency daily --quiet 22-8
```

頻率預設每天一次（Web 介面開著時執行），可設安靜時段。

## 🎓 教一次就會（技能）

任務成功後按「🎓 存成技能」，Bot 把這次做法整理成技能（名稱、什麼時候用、步驟、輸入、驗證），你改好存檔。下次同類的事：

- 首頁「學會的技能」一鍵執行（有輸入欄位時會跳表單）
- `ask` 時會主動提示「你有現成技能可能適用」
- 技能可以掛到多位 Bot、排程/觸發器也能呼叫、可以分享給同事（去敏後）

```bash
herdingcats skill teach <task-id> --name "會議記錄整理"
herdingcats skill list
herdingcats skill run <skill-id> --input env=staging
herdingcats skill share <skill-id> --code
herdingcats skill attach <skill-id> <bot-id>
```

技能有版本歷史與成功/失敗統計，改步驟自動升版。

## 誠實說明

- 記憶萃取目前是規則式（關鍵句型）＋你的回饋，不會為了萃取多花模型 token；太隱晦的偏好可能抓不到，你可以直接教它記。
- 巡視在 HerdingCats 開著（Web 介面或 watch）時執行；電腦關機時不會巡視。
- 技能步驟是從任務結果整理出來的草稿，存檔前請看一眼再確認。
