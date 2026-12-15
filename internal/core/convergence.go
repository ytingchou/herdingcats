package core

// Convergence (v0.11): merged entries + deprecated CLI aliases.
// Deprecated commands still work this version, print a warning with the
// migration path, and are hidden from help. Removal is next version.

import (
	"fmt"
	"strings"
)

var deprecatedCommands = map[string]string{
	"tour":      "Web 新手引導與貓咪小幫手已取代終端機導覽；請開 Web 介面看引導",
	"tui":       "Web 介面是主介面；文字版請用 `herdingcats home`",
	"daemon":    "沒有 OS 服務；請用 `herdingcats watch`（前景執行，Ctrl+C 停止）",
	"start":     "沒有 OS 服務；請用 `herdingcats watch`（前景執行，Ctrl+C 停止）",
	"stop":      "沒有背景服務可停；watch 用 Ctrl+C 停止",
	"registry":  "請用 Gallery 私有 pack 匯出/匯入（private GitLab/Azure）",
	"host":      "SSH worker 為 experimental 且未實機驗證；遠端請用 herdr SSH",
	"jira":      "請用 MCP 工具或 Jira 觸發器（自動化頁）",
	"interrupt": "Web 對話的暫停/改派已覆蓋插單；引擎保留，CLI 入口將移除",
	"stack":     "Web 對話的暫停/改派已覆蓋插單；引擎保留，CLI 入口將移除",
	"race":      "多 Bot 平行請用團隊協作，比模型請用 Bot 評測（Bot 卡片）",
	"evidence":  "證據在任務詳情裡看；請用 `herdingcats task show <id>`",
	"patience":  "卡住耐心設定已併入 Web 設定頁",
	"usage":     "用量已併入成本中心；請用 `herdingcats cost`",
	"budget":    "預算已併入成本中心；請用 `herdingcats cost`",
}

// deprecatedWarning returns the warning line for a deprecated command.
func deprecatedWarning(cmd string) (string, bool) {
	hint, ok := deprecatedCommands[cmd]
	if !ok {
		return "", false
	}
	return fmt.Sprintf("⚠️ `herdingcats %s` 已 deprecated，將於下一版移除。遷移：%s。（本次仍照常執行）", cmd, hint), true
}

// migrateAutomation converts legacy schedules and patrols into unified
// automation triggers (schedule = time trigger, patrol = built-in
// template trigger). Idempotent: converted items get stable IDs and the
// legacy records are disabled (kept for rollback, never double-run).
// Returns true if anything changed.
func migrateAutomation(st *State) bool {
	if st == nil {
		return false
	}
	changed := false
	exists := map[string]bool{}
	for _, t := range st.Triggers {
		exists[t.ID] = true
	}
	for _, s := range st.Schedules {
		id := "sched-" + s.ID
		if exists[id] {
			continue
		}
		st.Triggers = append(st.Triggers, &Trigger{
			ID: id, Name: firstNonEmpty(s.Name, "排程 "+s.ID), Type: "schedule",
			Condition: "cron", Cron: s.Cron, Timezone: s.Timezone,
			BotID: s.BotID, Prompt: s.Prompt, Enabled: s.Enabled,
			NextRun: s.NextRun, LastRunAt: s.LastRun, CreatedAt: s.CreatedAt,
		})
		exists[id] = true
		changed = true
	}
	for _, s := range st.Schedules {
		if s.Enabled && exists["sched-"+s.ID] {
			s.Enabled = false // trigger copy is now the live one
			changed = true
		}
	}
	for _, p := range st.Patrols {
		id := "patrol-" + p.ID
		if exists[id] {
			continue
		}
		prompt := fmt.Sprintf("巡邏檢查（%s）：只在異常時回報，正常保持安靜。", p.Check)
		if p.Repo != "" {
			prompt += " Repo：" + p.Repo + "。"
		}
		st.Triggers = append(st.Triggers, &Trigger{
			ID: id, Name: firstNonEmpty(p.Name, "巡邏 "+p.ID), Type: "schedule",
			Condition: "patrol:" + p.Check, Cron: p.Cron, Timezone: p.Timezone,
			BotID: p.BotID, Prompt: prompt, Enabled: p.Enabled,
			NextRun: p.NextRun, LastRunAt: p.LastRun, CreatedAt: p.CreatedAt,
		})
		exists[id] = true
		changed = true
	}
	for _, p := range st.Patrols {
		if p.Enabled && exists["patrol-"+p.ID] {
			p.Enabled = false
			changed = true
		}
	}
	return changed
}

// cmdAutomation is the unified automation entry: triggers (incl.
// migrated schedules/patrols) + today's suggestions as output inbox.
func (a *app) cmdAutomation(args []string) error {
	if len(args) > 0 && args[0] != "list" {
		return usageErr("automation list（建立/啟停請用 trigger 指令或 Web 自動化頁）")
	}
	if a.json {
		a.printJSON(map[string]any{
			"triggers":    a.store.State.Triggers,
			"suggestions": a.store.State.Suggestions,
		})
		return nil
	}
	a.printf("⚡ 自動化（觸發器＝引擎，排程＝時間觸發器，巡邏＝內建範本）")
	if len(a.store.State.Triggers) == 0 {
		a.printf("（尚無自動化；Web「自動化」頁或 `herdingcats trigger add` 建立）")
	}
	for _, t := range a.store.State.Triggers {
		state := "停用"
		if t.Enabled {
			state = "啟用"
		}
		a.printf("- [%s] %s（%s）%s bot=%s", state, t.Name, t.Type, strings.TrimSpace(t.Cron), t.BotID)
	}
	open := 0
	for _, s := range a.store.State.Suggestions {
		if s.Status == "open" {
			open++
		}
	}
	a.printf("🌅 今日建議（自動化產出）：%d 件待看（`herdingcats look`）", open)
	return nil
}
