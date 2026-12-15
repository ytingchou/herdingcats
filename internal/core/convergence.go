package core

// Convergence: merged entries (v0.11) + removed deprecated CLI.
// The commands below were deprecated in v0.11 and are removed now:
// dispatch refuses them with a migration hint instead of running the
// old engine. Their legacy state records (hosts, registries, races,
// checkpoints) are still parsed and preserved verbatim on save —
// removal never deletes user data (see migrateRemovedFeatures).

import (
	"fmt"
	"strings"
	"time"
)

// removedCommands maps a removed CLI command to its migration path.
var removedCommands = map[string]string{
	"tour":      "Web 新手引導與貓咪小幫手已取代終端機導覽；請開 Web 介面看引導（herdingcats open）",
	"tui":       "Web 介面是主介面（herdingcats open）；文字版請用 `herdingcats home`",
	"daemon":    "沒有 OS 服務；請用 `herdingcats watch`（前景執行，Ctrl+C 停止）",
	"start":     "沒有 OS 服務；請用 `herdingcats watch`（前景執行，Ctrl+C 停止）",
	"stop":      "沒有背景服務可停；watch 用 Ctrl+C 停止",
	"registry":  "請用 Gallery 私有 pack 匯出/匯入（private GitLab/Azure）：herdingcats gallery import/export",
	"host":      "SSH worker 已移除；遠端請用 herdr SSH",
	"jira":      "請用 MCP 工具或 Jira 觸發器（Web 自動化頁 / herdingcats trigger add --type jira）",
	"interrupt": "Web 對話的暫停/改派已覆蓋插單；急件直接 herdingcats ask",
	"stack":     "Web 對話的暫停/改派已覆蓋插單；舊 checkpoint 紀錄保留在 state.json",
	"race":      "多 Bot 平行請用團隊協作（herdingcats team run），比模型請用 Bot 評測（herdingcats bot eval）",
	"evidence":  "證據在任務詳情裡看（herdingcats task show <id>）；補證據用 herdingcats task evidence <id> --note \"...\"",
	"patience":  "卡住耐心設定在 Web 設定頁（herdingcats open）",
	"usage":     "用量已併入成本中心；請用 `herdingcats cost`",
	"budget":    "預算已併入成本中心；請用 `herdingcats cost`（護欄：herdingcats cost budget set|show）",
}

// removedCommandHint returns the migration hint for a removed command.
func removedCommandHint(cmd string) (string, bool) {
	hint, ok := removedCommands[cmd]
	if !ok {
		return "", false
	}
	return fmt.Sprintf("`herdingcats %s` 已移除。遷移：%s。", cmd, hint), true
}

// migrateRemovedFeatures cleans up state left by removed engines
// without losing data. Idempotent; called on store load, persisted on
// next Save (same contract as migrateAutomation):
//   - open interrupt checkpoints: the record is kept, marked
//     "migrated", and a task left Paused by the old stack is un-paused
//     to Queued so it is not stranded with no resume entry point;
//   - races still marked "running": kept, marked "migrated" (their
//     tasks/results stay untouched and visible via task show);
//   - hosts/registries/budgets/patience: untouched — parsed and
//     re-saved verbatim (budgets/patience are still enforced/read by
//     the cost center and stuck detection).
func migrateRemovedFeatures(st *State) bool {
	if st == nil {
		return false
	}
	changed := false
	for _, cp := range st.Checkpoints {
		if cp.Status != "pushed" {
			continue
		}
		cp.Status = "migrated"
		cp.PoppedAt = time.Now()
		cp.Progress += "（interrupt/stack 已移除：紀錄保留，任務解除暫停）"
		for _, t := range st.Tasks {
			if t.ID == cp.TaskID && t.Status == "Paused" {
				t.Status = "Queued"
				t.UpdatedAt = time.Now()
			}
		}
		changed = true
	}
	for _, r := range st.Races {
		if r.Status == "running" {
			r.Status = "migrated"
			changed = true
		}
	}
	return changed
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
