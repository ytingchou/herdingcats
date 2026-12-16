package core

// Web API for context management + Goal Mode. Token auth enforced by
// ws.api before dispatch. Goal run executes in a goroutine (poll GET).

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// saveOr500 persists and reports failure instead of claiming success
// for state that never reached disk (e.g. lock contention).
func saveOr500(w http.ResponseWriter, a *app) bool {
	if err := a.store.Save(); err != nil {
		writeJSON(w, 500, map[string]any{"error": "儲存失敗，變更未寫入磁碟：" + err.Error()})
		return false
	}
	return true
}

func (ws *webServer) contextGoalAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	parts := strings.Split(strings.Trim(path, "/"), "/")

	// Goal run: async, manages own locking.
	if len(parts) == 3 && parts[0] == "goals" && parts[2] == "run" && r.Method == "POST" {
		var body struct {
			BudgetTokens int64 `json:"budget_tokens"`
			TimeLimitMin int   `json:"time_limit_min"`
		}
		decodeBody(r, &body)
		a.mu.Lock()
		g := a.findGoal(parts[1])
		if g == nil {
			a.mu.Unlock()
			writeJSON(w, 404, map[string]any{"error": "找不到這個目標"})
			return
		}
		if body.BudgetTokens > 0 {
			g.BudgetTokens = body.BudgetTokens
		}
		if body.TimeLimitMin > 0 {
			g.TimeLimitMin = body.TimeLimitMin
			g.StartedAt = g.CreatedAt // renewed below in runGoal if zero-ish; keep simple
		}
		goalSnap := deepCopy(g)
		a.mu.Unlock()
		if !a.spawn(func() { _ = a.runGoal(g, false) }) {
			a.mu.Lock()
			if g.Status == "running" || g.Status == "draft" {
				g.Status = "paused"
				g.Note = "程式正在關閉，目標未開始；重新開啟後可續跑"
				g.UpdatedAt = time.Now()
				if err := a.store.Save(); err != nil {
					a.mu.Unlock()
					writeJSON(w, 500, map[string]any{"error": "儲存失敗：" + err.Error()})
					return
				}
			}
			a.mu.Unlock()
			writeJSON(w, 503, map[string]any{"error": "程式正在關閉，目標未開始"})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "goal": goalSnap, "message": "🎯 目標開始執行，只在需要你決定時才會找你"})
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	// ---- context ----
	case len(parts) == 2 && parts[0] == "context" && r.Method == "GET":
		bot, err := FindBot(a.store.Home, parts[1])
		if err != nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這位 Bot"})
			return
		}
		writeJSON(w, 200, a.contextStatus(bot, r.URL.Query().Get("project")))
	case len(parts) == 3 && parts[0] == "context" && r.Method == "POST":
		bot, err := FindBot(a.store.Home, parts[1])
		if err != nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這位 Bot"})
			return
		}
		var body struct {
			Project string `json:"project"`
			Window  int64  `json:"window_tokens"`
		}
		decodeBody(r, &body)
		if body.Window > 0 {
			a.contextSettings().WindowTokens = body.Window
		}
		switch parts[2] {
		case "compact":
			s, cp := a.compactSession(bot, body.Project)
			if !saveOr500(w, a) {
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "status": a.contextStatus(bot, body.Project),
				"summary": cp.Summary, "message": s.LastNotice})
		case "rotate":
			s := a.ensureSession(bot, body.Project)
			ns := a.rotateSession(bot, s, "manual")
			if !saveOr500(w, a) {
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "status": a.contextStatus(bot, body.Project),
				"summary": ns.HandoffSummary, "message": ns.LastNotice})
		case "temporary":
			// Toggle temporary mode on the active segment: turns are not
			// recorded and no memory candidates are extracted.
			s := a.ensureSession(bot, body.Project)
			s.Temporary = !s.Temporary
			if s.Temporary {
				s.LastNotice = "暫時對話開啟：這段對話不會寫入記憶。"
			} else {
				s.LastNotice = "暫時對話關閉：恢復正常記憶。"
			}
			if !saveOr500(w, a) {
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "temporary": s.Temporary, "message": s.LastNotice})
		case "handoff":
			s := a.activeSession(bot.ID, body.Project)
			summary := ""
			if s != nil {
				summary = s.HandoffSummary
			}
			if summary == "" {
				for i := len(a.store.State.ContextCheckpts) - 1; i >= 0; i-- {
					if a.store.State.ContextCheckpts[i].BotID == bot.ID {
						summary = a.store.State.ContextCheckpts[i].Summary
						break
					}
				}
			}
			writeJSON(w, 200, map[string]any{"ok": true, "summary": summary})
		default:
			writeJSON(w, 404, map[string]any{"error": "未知操作"})
		}
	// ---- goals ----
	case path == "goals" && r.Method == "GET":
		goals := a.store.State.Goals
		if goals == nil {
			goals = []*Goal{}
		}
		writeJSON(w, 200, deepCopy(goals))
	case path == "goals" && r.Method == "POST":
		var body struct {
			Outcome      string `json:"outcome"`
			Bot          string `json:"bot"`
			Group        string `json:"group"`
			Project      string `json:"project"`
			BudgetTokens int64  `json:"budget_tokens"`
			TimeLimitMin int    `json:"time_limit_min"`
			Criteria     string `json:"criteria"`
			EvidenceCmd  string `json:"evidence_cmd"`
		}
		decodeBody(r, &body)
		if strings.TrimSpace(body.Outcome) == "" {
			writeJSON(w, 400, map[string]any{"error": "請先描述你想要的成果"})
			return
		}
		if body.Project == "" {
			if p := a.currentProject(); p != nil {
				body.Project = p.ID
			}
		}
		g, err := a.createGoal(body.Outcome, body.Bot, body.Group, body.Project,
			body.BudgetTokens, body.TimeLimitMin, body.Criteria, body.EvidenceCmd)
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "goal": deepCopy(g),
			"message": "🎯 目標草稿好了，確認驗收條件後按開始"})
	case len(parts) == 2 && parts[0] == "goals" && r.Method == "GET":
		g := a.findGoal(parts[1])
		if g == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這個目標"})
			return
		}
		writeJSON(w, 200, map[string]any{"goal": deepCopy(g), "report": goalReport(g)})
	case len(parts) == 3 && parts[0] == "goals" && r.Method == "POST":
		g := a.findGoal(parts[1])
		if g == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這個目標"})
			return
		}
		switch parts[2] {
		case "pause":
			g.Status = "paused"
			g.checkpoint("", "使用者暫停")
		case "cancel":
			g.Status = "cancelled"
			g.checkpoint("", "使用者取消")
		case "criteria":
			// Edit criteria draft: replace texts (semicolon/newline separated)
			var body struct {
				Criteria    string `json:"criteria"`
				EvidenceCmd string `json:"evidence_cmd"`
			}
			decodeBody(r, &body)
			var crit []GoalCriterion
			for _, part := range strings.FieldsFunc(body.Criteria, func(r rune) bool { return r == ';' || r == '\n' }) {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				kind := "result"
				if body.EvidenceCmd != "" && len(crit) == 0 {
					kind = "command"
				}
				c := GoalCriterion{ID: "c" + strconv.Itoa(len(crit)+1), Text: part, EvidenceKind: kind, Status: "pending"}
				if kind == "command" {
					c.EvidenceCmd = body.EvidenceCmd
				}
				crit = append(crit, c)
			}
			if len(crit) > 0 {
				g.Criteria = crit
			}
		default:
			writeJSON(w, 404, map[string]any{"error": "未知操作"})
			return
		}
		if !saveOr500(w, a) {
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "goal": deepCopy(g), "report": goalReport(g)})
	case len(parts) == 4 && parts[0] == "goals" && parts[2] == "confirm" && r.Method == "POST":
		g := a.findGoal(parts[1])
		if g == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這個目標"})
			return
		}
		for i := range g.Criteria {
			if g.Criteria[i].ID == parts[3] {
				g.Criteria[i].Status = "passed"
				g.Criteria[i].Evidence = "使用者親自確認通過"
			}
		}
		if !saveOr500(w, a) {
			return
		}
		// verifyGoal locks a.mu itself — release first via goroutine-free path:
		// we already hold the lock, so inline the completion check.
		needs := false
		failed := 0
		for _, c := range g.Criteria {
			if c.Status == "needs-confirm" || c.Status == "pending" {
				needs = true
			}
			if c.Status == "failed" {
				failed++
			}
		}
		if !needs && failed == 0 {
			g.Status = "completed"
			g.checkpoint("", "目標完成，驗收全數通過")
		} else if !needs {
			g.Status = "failed"
		}
		g.Report = goalReport(g)
		if !saveOr500(w, a) {
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "goal": deepCopy(g), "report": g.Report})
	default:
		writeJSON(w, 404, map[string]any{"error": "未知路徑"})
	}
}
