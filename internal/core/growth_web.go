package core

// Web API for Bot growth: briefing/suggestions, memory candidates,
// per-Bot soul+memory, feedback, teach-once skills, growth settings.
// Token auth is enforced by ws.api before dispatch here.

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

func decodeBody(r *http.Request, v any) {
	json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}

func (ws *webServer) growthAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	parts := strings.Split(strings.Trim(path, "/"), "/")
	// Async execution paths manage their own locking.
	if path == "growth/suggestions/approve" || strings.HasPrefix(path, "skills/") && strings.HasSuffix(path, "/run") {
		ws.growthExecAPI(w, r, path, parts)
		return
	}
	if path == "growth/briefing" && r.Method == "GET" {
		// lookAround scans git/Jira and writes suggestions: never run it
		// inside the request. Serve known suggestions now, refresh in a
		// background goroutine at most once a minute.
		ws.briefingMu.Lock()
		stale := time.Since(ws.briefingAt) > time.Minute && !ws.briefingRun
		if stale {
			ws.briefingRun = true
		}
		ws.briefingMu.Unlock()
		if stale {
			started := a.spawn(func() {
				a.mu.Lock()
				a.lookAround(time.Now())
				a.mu.Unlock()
				ws.briefingMu.Lock()
				ws.briefingAt = time.Now()
				ws.briefingRun = false
				ws.briefingMu.Unlock()
			})
			if !started { // shutting down: don't leave briefingRun stuck
				ws.briefingMu.Lock()
				ws.briefingRun = false
				ws.briefingMu.Unlock()
			}
		}
		a.mu.Lock()
		suggestions := a.openSuggestions()
		candidates := a.pendingCandidates("")
		settings := *a.growthSettings() // copy: marshaled after unlock
		a.mu.Unlock()
		writeJSON(w, 200, map[string]any{
			"suggestions": suggestions,
			"candidates":  candidates,
			"settings":    settings,
			"refreshing":  stale,
		})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case path == "growth/candidates" && r.Method == "GET":
		writeJSON(w, 200, a.pendingCandidates(r.URL.Query().Get("bot")))
	case len(parts) == 3 && parts[0] == "growth" && parts[1] == "candidates" && r.Method == "POST":
		var body struct {
			Action string `json:"action"`
			Fact   string `json:"fact"`
		}
		decodeBody(r, &body)
		c, err := a.decideCandidate(parts[2], body.Action, body.Fact)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "candidate": c})
	case len(parts) == 4 && parts[0] == "growth" && parts[1] == "suggestions" && r.Method == "POST":
		// dismiss | snooze (approve goes through growthExecAPI)
		s, err := a.decideSuggestion(parts[2], parts[3])
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "suggestion": s})
	case path == "growth/feedback" && r.Method == "POST":
		var body struct {
			Bot        string `json:"bot"`
			TaskID     string `json:"task_id"`
			Verdict    string `json:"verdict"`
			Correction string `json:"correction"`
		}
		decodeBody(r, &body)
		bot, err := FindBot(a.store.Home, body.Bot)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": "找不到這位 Bot"})
			return
		}
		c, err := a.recordFeedback(bot, body.TaskID, body.Verdict, body.Correction)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "candidate": c,
			"message": "謝謝回饋，Bot 會學起來（記憶待你確認）"})
	case path == "growth/settings" && r.Method == "POST":
		var body struct {
			MemoryAutoSave *bool  `json:"memory_auto_save"`
			LookFrequency  string `json:"look_frequency"`
			QuietStart     *int   `json:"quiet_start"`
			QuietEnd       *int   `json:"quiet_end"`
		}
		decodeBody(r, &body)
		g := a.growthSettings()
		if body.MemoryAutoSave != nil {
			g.MemoryAutoSave = *body.MemoryAutoSave
		}
		if body.LookFrequency != "" {
			g.LookFrequency = body.LookFrequency
		}
		if body.QuietStart != nil && body.QuietEnd != nil {
			g.QuietStart, g.QuietEnd, g.QuietSet = *body.QuietStart, *body.QuietEnd, true
		}
		a.store.Save()
		writeJSON(w, 200, map[string]any{"ok": true, "settings": g})
	case len(parts) >= 3 && parts[0] == "bots" && parts[2] == "growth":
		ws.botGrowthAPI(w, r, parts)
	case path == "skills" && r.Method == "GET":
		skills := a.store.State.LearnedSkills
		if skills == nil {
			skills = []*LearnedSkill{}
		}
		writeJSON(w, 200, skills)
	case path == "skills/match" && r.Method == "GET":
		writeJSON(w, 200, a.matchSkills(r.URL.Query().Get("text")))
	case path == "skills/teach" && r.Method == "POST":
		var body struct {
			TaskID string `json:"task_id"`
		}
		decodeBody(r, &body)
		t := a.store.FindTask(body.TaskID)
		if t == nil || t.Status != "Completed" {
			writeJSON(w, 400, map[string]any{"error": "只有成功的任務能存成技能"})
			return
		}
		bot, err := FindBot(a.store.Home, t.BotID)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"draft": draftSkillFromTask(bot, t)})
	case path == "skills/save" && r.Method == "POST":
		var sk LearnedSkill
		decodeBody(r, &sk)
		saved, err := a.saveSkill(&sk)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "skill": saved})
	default:
		writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
	}
}

func (ws *webServer) botGrowthAPI(w http.ResponseWriter, r *http.Request, parts []string) {
	a := ws.app
	bot, err := FindBot(a.store.Home, parts[1])
	if err != nil {
		writeJSON(w, 404, map[string]any{"error": "找不到這位 Bot"})
		return
	}
	action := ""
	if len(parts) > 3 {
		action = parts[3]
	}
	switch {
	case action == "" && r.Method == "GET":
		ensureBotMemory(bot)
		writeJSON(w, 200, map[string]any{
			"bot_id": bot.ID, "name": bot.Name, "soul": readSoul(bot),
			"memories": readBotMemories(bot), "candidates": a.pendingCandidates(bot.ID),
		})
	case action == "memory" && r.Method == "POST":
		var body struct {
			Fact string `json:"fact"`
		}
		decodeBody(r, &body)
		sup, err := addBotMemory(bot, body.Fact)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "superseded": sup, "memories": readBotMemories(bot)})
	case action == "forget" && r.Method == "POST":
		var body struct {
			Text string `json:"text"`
		}
		decodeBody(r, &body)
		removed, err := removeBotMemory(bot, body.Text)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "removed": removed, "memories": readBotMemories(bot)})
	case action == "undo" && r.Method == "POST":
		if err := undoBotMemory(bot); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "memories": readBotMemories(bot)})
	case action == "soul" && r.Method == "POST":
		var body struct {
			Soul string `json:"soul"`
		}
		decodeBody(r, &body)
		if err := writeSoul(bot, body.Soul); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
	}
}

// growthExecAPI: approve suggestion / run skill as async streaming jobs.
func (ws *webServer) growthExecAPI(w http.ResponseWriter, r *http.Request, path string, parts []string) {
	a := ws.app
	if path == "growth/suggestions/approve" && r.Method == "POST" {
		var body struct {
			ID string `json:"id"`
		}
		decodeBody(r, &body)
		a.mu.Lock()
		s := a.findSuggestion(body.ID)
		if s == nil {
			a.mu.Unlock()
			writeJSON(w, 404, map[string]any{"error": "找不到這個建議"})
			return
		}
		bot, err := FindBot(a.store.Home, s.BotID)
		if err != nil {
			a.mu.Unlock()
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		a.decideSuggestion(s.ID, "approve")
		prompt, projectID := s.Prompt, s.ProjectID
		a.mu.Unlock()
		job, err := a.startJob(bot, prompt, "", "今日建議", execOptions{
			source: "look", route: "cheap-first", projectID: projectID,
			useCurrentProject: projectID == "",
		}, "")
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		a.mu.Lock()
		s.TaskID = job.TaskID
		a.store.Save()
		a.mu.Unlock()
		writeJSON(w, 200, map[string]any{"ok": true, "job": job})
		return
	}
	// skills/{id}/run
	if len(parts) == 3 && parts[0] == "skills" && parts[2] == "run" && r.Method == "POST" {
		var body struct {
			Bot    string            `json:"bot"`
			Inputs map[string]string `json:"inputs"`
		}
		decodeBody(r, &body)
		a.mu.Lock()
		sk := a.findSkill(parts[1])
		a.mu.Unlock()
		if sk == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這個技能"})
			return
		}
		// Async: return immediately, skill runs in background; result
		// lands in tasks/home. Never block the request on a Pi run.
		a.spawn(func() { _, _ = a.runSkill(sk, body.Bot, body.Inputs, false) })
		writeJSON(w, 202, map[string]any{"ok": true, "accepted": true,
			"message": "🎓 技能執行中，完成後在首頁/任務看結果"})
		return
	}
	writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
}
