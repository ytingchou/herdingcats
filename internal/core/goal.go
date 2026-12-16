package core

// Goal Mode: long-running outcomes with editable acceptance criteria,
// subtask plan, checkpoints, budget/time limits, no-progress detection,
// alternate-approach retry, per-criterion evidence gates, pause/resume
// across restart, and a final criterion-by-criterion verification report.
// Needs-you only at decisions / over-budget / manual evidence.

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// draftGoalCriteria: rule-based acceptance criteria draft (editable).
func draftGoalCriteria(outcome string) []GoalCriterion {
	low := strings.ToLower(outcome)
	var texts []struct{ text, kind string }
	texts = append(texts, struct{ text, kind string }{"目標成果完成：" + truncateRunes(outcome, 80), "result"})
	if strings.Contains(low, "登入") || strings.Contains(low, "login") || strings.Contains(low, "auth") {
		texts = append(texts,
			struct{ text, kind string }{"登入成功與失敗情境都正確處理（含錯誤訊息）", "manual"},
			struct{ text, kind string }{"未授權存取被拒絕（權限檢查）", "manual"})
	}
	if strings.Contains(low, "api") || strings.Contains(low, "後端") || strings.Contains(low, "backend") {
		texts = append(texts, struct{ text, kind string }{"API 文件更新（端點/參數/範例）", "result"})
	}
	if strings.Contains(low, "前端") || strings.Contains(low, "頁面") || strings.Contains(low, "ui") {
		texts = append(texts, struct{ text, kind string }{"畫面在桌面與手機寬度都可正常操作", "manual"})
	}
	if strings.Contains(low, "修") || strings.Contains(low, "bug") || strings.Contains(low, "錯誤") {
		texts = append(texts, struct{ text, kind string }{"原問題可重現步驟已驗證修復", "manual"})
	}
	texts = append(texts,
		struct{ text, kind string }{"相關測試通過（無新增失敗）", "command"},
		struct{ text, kind string }{"沒有破壞既有功能（回歸檢查）", "result"})
	out := make([]GoalCriterion, 0, len(texts))
	for i, t := range texts {
		out = append(out, GoalCriterion{
			ID: fmt.Sprintf("c%d", i+1), Text: t.text,
			EvidenceKind: t.kind, Status: "pending",
		})
	}
	return out
}

// draftGoalSubtasks: plan reusing group members when available.
func (a *app) draftGoalSubtasks(outcome, botID, groupID string) []GoalSubtask {
	members := []string{}
	if groupID != "" {
		if g, err := FindGroup(a.store.Home, groupID); err == nil {
			members = g.Members
		}
	}
	pick := func(preferred ...string) string {
		for _, p := range preferred {
			for _, m := range members {
				if m == p {
					return p
				}
			}
		}
		if botID != "" {
			return botID
		}
		if len(members) > 0 {
			return members[0]
		}
		return "assistant"
	}
	steps := []struct {
		title string
		bots  []string
	}{
		{"需求分析與計畫：" + truncateRunes(outcome, 60), []string{"jira-pm", "architect", "assistant"}},
		{"實作：" + truncateRunes(outcome, 60), []string{"frontend-engineer", "python-engineer", "java-engineer", "assistant"}},
		{"測試與驗證（附證據）", []string{"verification-engineer", "code-reviewer", "assistant"}},
		{"Review 與彙整成果", []string{"code-reviewer", "architect", "assistant"}},
	}
	out := make([]GoalSubtask, 0, len(steps))
	for i, s := range steps {
		out = append(out, GoalSubtask{
			ID: fmt.Sprintf("s%d", i+1), Title: s.title,
			BotID: pick(s.bots...), Status: "pending",
		})
	}
	return out
}

func (a *app) createGoal(outcome, botID, groupID, projectID string, budgetTokens int64, timeLimitMin int, criteriaText, evidenceCmd string) (*Goal, error) {
	now := time.Now()
	g := &Goal{
		ID: a.store.NextID("goal"), Title: truncateRunes(outcome, 60),
		Outcome: outcome, BotID: botID, GroupID: groupID, ProjectID: projectID,
		Status: "draft", BudgetTokens: budgetTokens, TimeLimitMin: timeLimitMin,
		TokensSource: "estimate", CreatedAt: now, UpdatedAt: now,
	}
	if strings.TrimSpace(criteriaText) != "" {
		for i, part := range strings.Split(criteriaText, ";") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			kind := "result"
			if evidenceCmd != "" && i == 0 {
				kind = "command"
			}
			g.Criteria = append(g.Criteria, GoalCriterion{
				ID: fmt.Sprintf("c%d", len(g.Criteria)+1), Text: part,
				EvidenceKind: kind, Status: "pending",
			})
		}
	} else {
		g.Criteria = draftGoalCriteria(outcome)
	}
	if evidenceCmd != "" {
		for i := range g.Criteria {
			if g.Criteria[i].EvidenceKind == "command" {
				g.Criteria[i].EvidenceCmd = evidenceCmd
			}
		}
	}
	g.Subtasks = a.draftGoalSubtasks(outcome, botID, groupID)
	a.store.State.Goals = append(a.store.State.Goals, g)
	a.store.Audit("goal.create", g.ID+" "+outcome)
	if err := a.store.Save(); err != nil {
		return nil, fmt.Errorf("目標已建立但儲存失敗: %w", err)
	}
	return g, nil
}

func (a *app) findGoal(id string) *Goal {
	for _, g := range a.store.State.Goals {
		if g.ID == id {
			return g
		}
	}
	return nil
}

func (g *Goal) checkpoint(subtaskID, note string) {
	g.Checkpoints = append(g.Checkpoints, GoalCheckpoint{At: time.Now(), SubtaskID: subtaskID, Note: note})
	g.UpdatedAt = time.Now()
}

// goalNeedsYou pauses the goal and puts one decision in the inbox.
func (a *app) goalNeedsYou(g *Goal, title, body string) {
	g.Status = "needs-you"
	g.Note = title
	g.checkpoint("", "需要你決定："+title)
	a.addInboxItem(&InboxItem{
		Kind: "goal", BotID: g.BotID, Title: "🎯 目標「" + g.Title + "」：" + title,
		Body: body, SourceKey: fmt.Sprintf("goal:%s:%s:%d", g.ID, title, len(g.Checkpoints)),
	})
	a.store.Save()
}

func goalNoProgressThreshold() time.Duration {
	if v := os.Getenv("HERDINGCATS_GOAL_NOPROGRESS_SEC"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return 20 * time.Minute
}

// runGoal executes pending subtasks sequentially with checkpoints.
// Safe to call in a goroutine; store mutations lock a.mu in segments via
// executeTaskOpts. Pause is honored between subtasks.
func (a *app) runGoal(g *Goal, forceDemo bool) error {
	a.mu.Lock()
	if g.Status == "completed" || g.Status == "cancelled" {
		a.mu.Unlock()
		return fmt.Errorf("目標已%s，不能再跑", g.Status)
	}
	g.Status = "running"
	if g.StartedAt.IsZero() {
		g.StartedAt = time.Now()
	}
	g.checkpoint("", "開始/續跑目標")
	a.store.Save()
	a.mu.Unlock()

	for i := range g.Subtasks {
		a.mu.Lock()
		if g.Status == "paused" || g.Status == "cancelled" {
			g.checkpoint("", "已暫停，可隨時續跑")
			a.store.Save()
			a.mu.Unlock()
			return nil
		}
		if g.TimeLimitMin > 0 && time.Since(g.StartedAt) > time.Duration(g.TimeLimitMin)*time.Minute {
			a.goalNeedsYou(g, "超過時間上限", fmt.Sprintf("已跑 %s，上限 %d 分鐘。核准後可續跑（goal run %s），或取消目標。", time.Since(g.StartedAt).Round(time.Minute), g.TimeLimitMin, g.ID))
			a.mu.Unlock()
			return nil
		}
		if g.BudgetTokens > 0 && g.TokensUsed >= g.BudgetTokens {
			a.goalNeedsYou(g, "超過 Token 預算", fmt.Sprintf("已用約 %d tokens（%s），預算 %d。核准提高預算後續跑，或取消。", g.TokensUsed, g.TokensSource, g.BudgetTokens))
			a.mu.Unlock()
			return nil
		}
		st := &g.Subtasks[i]
		if st.Status == "completed" || st.Status == "skipped" {
			a.mu.Unlock()
			continue
		}
		st.Status = "running"
		st.Attempts++
		botID, title := st.BotID, st.Title
		a.store.Save()
		a.mu.Unlock()

		err := a.runGoalSubtask(g, i, botID, title, forceDemo, "")
		if err != nil {
			// Alternate approach once: different Bot (or cheap model).
			alt := a.alternateBot(botID, g)
			a.mu.Lock()
			g.checkpoint(st.ID, fmt.Sprintf("子任務失敗（%v），換 %s 用不同做法重試一次", err, alt))
			st.Attempts++
			a.store.Save()
			a.mu.Unlock()
			err = a.runGoalSubtask(g, i, alt, title+"（換做法重試：先分析上次失敗原因再動手）", forceDemo, "cheap")
			if err != nil {
				a.mu.Lock()
				st.Status = "failed"
				a.goalNeedsYou(g, "子任務兩次都失敗", fmt.Sprintf("「%s」失敗：%v。請決定：手動處理後 goal run 續跑，或取消目標。", title, err))
				a.store.Save()
				a.mu.Unlock()
				return err
			}
		}
	}
	return a.verifyGoal(g)
}

func (a *app) alternateBot(current string, g *Goal) string {
	if g.GroupID != "" {
		if grp, err := FindGroup(a.store.Home, g.GroupID); err == nil {
			for _, m := range grp.Members {
				if m != current {
					return m
				}
			}
		}
	}
	if current != "assistant" {
		return "assistant"
	}
	return "architect"
}

func (a *app) runGoalSubtask(g *Goal, idx int, botID, title string, forceDemo bool, route string) error {
	bot, err := FindBot(a.store.Home, botID)
	if err != nil {
		return err
	}
	objective := fmt.Sprintf("🎯 目標：%s\n子任務：%s\n驗收條件：\n", g.Outcome, title)
	for _, c := range g.Criteria {
		objective += "- " + c.Text + "\n"
	}
	started := time.Now()
	t, err := a.executeTaskOpts(bot, objective, nil, g.GroupID, execOptions{
		forceDemo: forceDemo, source: "goal", route: route,
		projectID: g.ProjectID, useCurrentProject: g.ProjectID == "", goalID: g.ID,
	})
	dur := time.Since(started)
	a.mu.Lock()
	defer a.mu.Unlock()
	st := &g.Subtasks[idx]
	if t != nil {
		st.TaskID = t.ID
		st.Result = truncateRunes(t.Result, 600)
		if t.Usage != nil && t.Usage.InputTokens != nil {
			g.TokensUsed += *t.Usage.InputTokens
			if t.Usage.OutputTokens != nil {
				g.TokensUsed += *t.Usage.OutputTokens
			}
			g.TokensSource = "pi"
		} else {
			g.TokensUsed += estimateTokens(objective) + estimateTokens(t.Result)
		}
	}
	if dur > goalNoProgressThreshold() {
		a.addInboxItem(&InboxItem{
			Kind: "goal", BotID: botID,
			Title:     "🎯 目標子任務跑很久：" + title,
			Body:      fmt.Sprintf("已跑 %s（無進展門檻 %s）。Bot 沒有被自動中止；可查看任務或暫停目標。", dur.Round(time.Second), goalNoProgressThreshold()),
			SourceKey: fmt.Sprintf("goal-noprogress:%s:%s:%d", g.ID, st.ID, st.Attempts),
		})
	}
	if err != nil || t == nil || t.Status != "Completed" {
		if err == nil {
			err = fmt.Errorf("task status %s", t.Status)
		}
		g.checkpoint(st.ID, "子任務未完成："+err.Error())
		a.store.Save()
		return err
	}
	st.Status = "completed"
	st.BotID = botID
	g.checkpoint(st.ID, "子任務完成："+title)
	a.store.Save()
	return nil
}

// verifyGoal checks each criterion's evidence gate and writes the report.
func (a *app) verifyGoal(g *Goal) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	allDone := true
	for _, st := range g.Subtasks {
		if st.Status != "completed" && st.Status != "skipped" {
			allDone = false
		}
	}
	workDir := ""
	if p := a.findProject(g.ProjectID); p != nil {
		workDir = p.Path
	}
	needsConfirm := false
	for i := range g.Criteria {
		c := &g.Criteria[i]
		if c.Status == "passed" {
			continue
		}
		switch c.EvidenceKind {
		case "command":
			if c.EvidenceCmd == "" {
				// No command configured: honest manual confirm, never fake pass.
				c.Status = "needs-confirm"
				c.Evidence = "未設定驗證指令，需要你確認（或 goal confirm）"
				needsConfirm = true
				continue
			}
			dir := workDir
			if dir == "" {
				dir, _ = os.Getwd()
			}
			out, code := runShellCommand(dir, c.EvidenceCmd)
			c.Evidence = fmt.Sprintf("指令 %q exit=%d\n%s", c.EvidenceCmd, code, truncateRunes(out, 800))
			if code == 0 {
				c.Status = "passed"
			} else {
				c.Status = "failed"
			}
		case "diff":
			hasDiff := false
			for _, st := range g.Subtasks {
				for _, t := range a.store.State.Tasks {
					if t.ID == st.TaskID && len(t.Evidence) > 0 {
						hasDiff = true
						c.Evidence = t.Evidence[0].Summary
					}
				}
			}
			if hasDiff {
				c.Status = "passed"
			} else {
				c.Status = "needs-confirm"
				c.Evidence = "找不到 diff 證據，需要你確認"
				needsConfirm = true
			}
		case "manual":
			c.Status = "needs-confirm"
			c.Evidence = "需要你親自確認"
			needsConfirm = true
		default: // result
			if allDone {
				c.Status = "passed"
				c.Evidence = "所有子任務完成，成果已保留在任務紀錄"
			} else {
				c.Status = "failed"
				c.Evidence = "子任務未全部完成"
			}
		}
	}
	g.Report = goalReport(g)
	if needsConfirm {
		a.goalNeedsYou(g, "驗收需要你確認", "有驗收條件需要你親自確認，確認後用 goal confirm 逐項通過，目標就會完成。\n\n"+g.Report)
		return nil
	}
	failed := 0
	for _, c := range g.Criteria {
		if c.Status != "passed" {
			failed++
		}
	}
	if failed == 0 && allDone {
		g.Status = "completed"
		g.checkpoint("", "目標完成，驗收全數通過")
	} else {
		g.Status = "failed"
		g.checkpoint("", fmt.Sprintf("驗收未全數通過（%d 項）", failed))
	}
	g.UpdatedAt = time.Now()
	a.store.Audit("goal.verify", g.ID+" status="+g.Status)
	a.store.Save()
	return nil
}

func goalReport(g *Goal) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## 🎯 目標驗收報告：%s\n\n狀態：%s　Token：約 %d（%s）\n\n### 子任務\n", g.Title, g.Status, g.TokensUsed, g.TokensSource)
	for _, st := range g.Subtasks {
		icon := map[string]string{"completed": "✅", "running": "🔵", "failed": "❌", "skipped": "⏭️"}[st.Status]
		if icon == "" {
			icon = "⏳"
		}
		fmt.Fprintf(&b, "- %s %s（%s）\n", icon, st.Title, st.BotID)
	}
	b.WriteString("\n### 驗收條件\n")
	for _, c := range g.Criteria {
		icon := "⏳"
		if c.Status == "passed" {
			icon = "✅"
		} else if c.Status == "failed" {
			icon = "❌"
		} else if c.Status == "needs-confirm" {
			icon = "🔔"
		}
		fmt.Fprintf(&b, "- %s %s\n  證據（%s）：%s\n", icon, c.Text, c.EvidenceKind, truncateRunes(strings.ReplaceAll(c.Evidence, "\n", " "), 300))
	}
	return b.String()
}

// markInterruptedGoals: running goals after restart become paused (honest,
// resumable), never faked as completed.
func (a *app) markInterruptedGoals() {
	for _, g := range a.store.State.Goals {
		if g.Status == "running" {
			g.Status = "paused"
			g.Note = "程式重新啟動，目標已暫停，可續跑（goal run " + g.ID + "）"
			g.checkpoint("", "中斷後暫停，等待續跑")
			a.store.Audit("goal.interrupted", g.ID)
		}
	}
}

func (a *app) cmdGoal(args []string) error {
	pos, flags := parseArgs(args)
	if len(pos) < 1 {
		return usageErr("goal new \"<目標>\" [--bot X] [--group Y] [--budget-tokens N] [--time-limit 分鐘] [--criteria \"a;b\"] [--evidence-cmd \"...\"] [--run] | list | show <id> | run <id> | pause <id> | resume <id> | cancel <id> | confirm <id> <criterion> | report <id>")
	}
	switch pos[0] {
	case "new":
		if len(pos) < 2 {
			return usageErr("goal new \"<目標>\"")
		}
		budget, _ := strconv.ParseInt(flags["budget-tokens"], 10, 64)
		tlimit, _ := strconv.Atoi(flags["time-limit"])
		projectID := flags["project"]
		if projectID == "" {
			if p := a.currentProject(); p != nil {
				projectID = p.ID
			}
		}
		g, err := a.createGoal(strings.Join(pos[1:], " "), flags["bot"], flags["group"], projectID, budget, tlimit, flags["criteria"], flags["evidence-cmd"])
		if err != nil {
			return err
		}
		if a.json && flags["run"] != "true" {
			a.printJSON(g)
			return nil
		}
		a.printf("🎯 目標草稿 %s：%s", g.ID, g.Title)
		a.printf("驗收條件（可編輯，goal show 看完整）：")
		for _, c := range g.Criteria {
			a.printf("  - [%s] %s（證據：%s）", c.ID, c.Text, c.EvidenceKind)
		}
		a.printf("子任務計畫：")
		for _, st := range g.Subtasks {
			a.printf("  - %s → %s", st.Title, st.BotID)
		}
		if flags["run"] == "true" || flags["yes"] == "true" {
			return a.runGoalAndReport(g, flags["demo"] == "true")
		}
		a.printf("確認後執行：herdingcats goal run %s", g.ID)
		return nil
	case "list":
		if a.json {
			a.printJSON(a.store.State.Goals)
			return nil
		}
		if len(a.store.State.Goals) == 0 {
			a.printf("還沒有目標。goal new \"在這個 Repo 建立登入功能…\" --run")
			return nil
		}
		for _, g := range a.store.State.Goals {
			a.printf("%s [%s] %s（約 %d tokens）", g.ID, g.Status, g.Title, g.TokensUsed)
		}
		return nil
	case "show", "report":
		if len(pos) < 2 {
			return usageErr("goal show <id>")
		}
		g := a.findGoal(pos[1])
		if g == nil {
			return fmt.Errorf("找不到目標 %q", pos[1])
		}
		if a.json {
			a.printJSON(g)
			return nil
		}
		a.printf("%s", goalReport(g))
		if g.Note != "" {
			a.printf("💡 %s", g.Note)
		}
		return nil
	case "run", "resume":
		if len(pos) < 2 {
			return usageErr("goal run <id>")
		}
		g := a.findGoal(pos[1])
		if g == nil {
			return fmt.Errorf("找不到目標 %q", pos[1])
		}
		if flags["budget-tokens"] != "" {
			if n, err := strconv.ParseInt(flags["budget-tokens"], 10, 64); err == nil {
				g.BudgetTokens = n
			}
		}
		if flags["time-limit"] != "" {
			if n, err := strconv.Atoi(flags["time-limit"]); err == nil {
				g.TimeLimitMin = n
				g.StartedAt = time.Now() // renewed window after approval
			}
		}
		return a.runGoalAndReport(g, flags["demo"] == "true")
	case "pause":
		g := a.findGoal(pos[1])
		if g == nil {
			return fmt.Errorf("找不到目標 %q", pos[1])
		}
		g.Status = "paused"
		g.checkpoint("", "使用者暫停")
		a.store.Save()
		a.printf("⏸️ 已暫停 %s，goal run %s 可續跑", g.ID, g.ID)
		return nil
	case "cancel":
		g := a.findGoal(pos[1])
		if g == nil {
			return fmt.Errorf("找不到目標 %q", pos[1])
		}
		g.Status = "cancelled"
		g.checkpoint("", "使用者取消")
		a.store.Save()
		a.printf("🛑 已取消 %s", g.ID)
		return nil
	case "confirm":
		if len(pos) < 3 {
			return usageErr("goal confirm <id> <criterion-id>")
		}
		g := a.findGoal(pos[1])
		if g == nil {
			return fmt.Errorf("找不到目標 %q", pos[1])
		}
		for i := range g.Criteria {
			if g.Criteria[i].ID == pos[2] {
				g.Criteria[i].Status = "passed"
				g.Criteria[i].Evidence = "使用者親自確認通過"
			}
		}
		a.store.Save()
		return a.verifyGoal(g)
	}
	return usageErr("goal new|list|show|run|pause|resume|cancel|confirm|report")
}

func (a *app) runGoalAndReport(g *Goal, forceDemo bool) error {
	err := a.runGoal(g, forceDemo)
	if a.json {
		a.printJSON(g)
		return err
	}
	a.printf("%s", goalReport(g))
	if g.Status == "needs-you" {
		a.printf("🔔 需要你決定：%s（看 inbox，或 goal confirm / goal run %s）", g.Note, g.ID)
	}
	return err
}
