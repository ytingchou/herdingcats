# 每日習慣：晨報 / 下班交接 / 小工具（v0.15.0）

讓同事每天願意打開的三件事：早上先看晨報、下班一鍵交接、小工具快速派工。

## 🌅 晨報

左側「🌅 晨報」一頁看完：

- 🔔 需要你決定（與「需要你」頁同一份清單）
- 🌙 夜間成果（下班模式期間完成的夜間任務）
- ✅ 昨日至今成果
- ⏰ 排程/觸發結果
- 💡 今日建議（主動巡視，只看不動）
- ▶️ 進行中

每天第一次打開 HerdingCats 會自動先顯示晨報（歡迎/設定畫面優先）。
指令版：`herdingcats morning`（`--json` 給程式用）。

## 🌙 下班交接

左側「🌙 下班交接」：

1. 把夜間任務逐條加入佇列（例如「整理今天會議記錄成週報草稿」）
2. 按「🌙 我下班了」進入下班模式，Bot 立刻開始跑佇列
3. 明天打開先看晨報彙整

指令版：

```sh
herdingcats offwork add "整理週報草稿" --bot weekly-reporter
herdingcats offwork start
herdingcats offwork status
herdingcats offwork end
```

**誠實限制**：夜間任務只在這台電腦開著、HerdingCats（網頁/supervisor）
執行中時進行。電腦睡眠或關機時，任務停在佇列（不會假裝完成），
下次啟動自動續跑；執行到一半被中斷的工作會標記失敗/中斷並出現在晨報。
想讓它整夜跑，請讓電腦不要睡眠（插電、關閉自動睡眠）。

## 🐱 小工具 / 系統匣 fallback

stdlib-only Go 沒有跨平台原生系統匣，所以提供誠實的 fallback：
下班交接頁按「開小工具視窗」，或開 `/widget?token=<open 連結裡的 token>`。
小窗即時顯示「需要你幾件」、進行中與夜間佇列，打一句話快速派工。

## ⏰ 開機自動啟動

```sh
herdingcats autostart on     # Windows: Startup 資料夾 / Linux: XDG autostart / macOS: LaunchAgent
herdingcats autostart status
herdingcats autostart off
```

安裝時也可以直接加：`sh install.sh --autostart` 或 `.\install.ps1 -Autostart`。
