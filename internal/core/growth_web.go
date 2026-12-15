package core

// Web API for Bot growth: briefing/suggestions, memory candidates,
// per-Bot soul+memory, feedback, teach-once skills, growth settings.
// Token auth is enforced by ws.api before dispatch here.

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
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
	if path == "growth/suggestions/approve" || path == "skills/mine" || path == "skills/draft/test" ||
		strings.HasPrefix(path, "skills/") && strings.HasSuffix(path, "/run") {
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
				a.lookAround(time.Now()) // scans unlocked, merges under a.mu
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
		writeJSON(w, 200, map[string]any{"ok": true, "candidate": deepCopy(c)})
	case len(parts) == 4 && parts[0] == "growth" && parts[1] == "suggestions" && r.Method == "POST":
		// dismiss | snooze (approve goes through growthExecAPI)
		s, err := a.decideSuggestion(parts[2], parts[3])
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "suggestion": deepCopy(s)})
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
		writeJSON(w, 200, map[string]any{"ok": true, "settings": deepCopy(g)})
	case len(parts) >= 3 && parts[0] == "bots" && parts[2] == "growth":
		ws.botGrowthAPI(w, r, parts)
	case path == "skills" && r.Method == "GET":
		q := strings.ToLower(r.URL.Query().Get("q"))
		skills := []*LearnedSkill{}
		for _, sk := range a.store.State.LearnedSkills {
			if q == "" || strings.Contains(strings.ToLower(sk.Name+" "+sk.WhenToUse+" "+sk.Steps), q) {
				skills = append(skills, sk)
			}
		}
		writeJSON(w, 200, deepCopy(skills))
	case path == "skills/match" && r.Method == "GET":
		writeJSON(w, 200, deepCopy(a.matchSkills(r.URL.Query().Get("text"))))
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
	case path == "skills/timeline" && r.Method == "GET":
		days, _ := strconv.Atoi(r.URL.Query().Get("days"))
		writeJSON(w, 200, a.conversationTimeline(r.URL.Query().Get("bot"), r.URL.Query().Get("topic"), days))
	case path == "skills/suggestions" && r.Method == "GET":
		writeJSON(w, 200, a.detectSkillPatterns())
	case path == "skills/suggestions/dismiss" && r.Method == "POST":
		var body struct {
			Key string `json:"key"`
		}
		decodeBody(r, &body)
		if a.store.State.SkillPatternDismissals == nil {
			a.store.State.SkillPatternDismissals = map[string]bool{}
		}
		a.store.State.SkillPatternDismissals[body.Key] = true
		a.store.Save()
		writeJSON(w, 200, map[string]any{"ok": true})
	case path == "skills/capture/status" && r.Method == "GET":
		c := a.activeCapture(r.URL.Query().Get("bot"))
		writeJSON(w, 200, map[string]any{"active": c != nil, "capture": deepCopy(c)})
	case path == "skills/capture/start" && r.Method == "POST":
		var body struct {
			Bot   string `json:"bot"`
			Label string `json:"label"`
		}
		decodeBody(r, &body)
		if body.Bot == "" {
			writeJSON(w, 400, map[string]any{"error": "先選一位 Bot 再開始錄製"})
			return
		}
		c := a.startCapture(body.Bot, body.Label)
		writeJSON(w, 200, map[string]any{"ok": true, "capture": deepCopy(c),
			"message": "🔴 錄製中：自然地跟 Bot 做完這件事，糾正也會被記成陷阱。完成後按停止。"})
	case path == "skills/capture/stop" && r.Method == "POST":
		var body struct {
			Bot string `json:"bot"`
		}
		decodeBody(r, &body)
		c, draft, err := a.stopCapture(body.Bot)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error(), "capture": deepCopy(c)})
			return
		}
		similar, score, diff := a.similarSkill(draft)
		writeJSON(w, 200, map[string]any{"ok": true, "capture": deepCopy(c), "draft": draft,
			"similar": similar, "similar_score": score, "diff": diff})
	case path == "skills/merge" && r.Method == "POST":
		var body struct {
			ExistingID string       `json:"existing_id"`
			Draft      LearnedSkill `json:"draft"`
		}
		decodeBody(r, &body)
		ex := a.findSkill(body.ExistingID)
		if ex == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到要合併的技能"})
			return
		}
		merged := mergeSkillDraft(ex, &body.Draft)
		saved, err := a.saveSkill(merged)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "skill": saved,
			"message": "🎓 已合併進技能「" + saved.Name + "」v" + strconv.Itoa(saved.Version)})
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
	// skills/mine: extract a draft from selected turns / topic / range.
	// Rule draft returns immediately; optional model refinement runs as
	// an async job and the UI swaps it in only if it parses as JSON.
	if path == "skills/mine" && r.Method == "POST" {
		var body struct {
			TaskIDs  []string `json:"task_ids"`
			Bot      string   `json:"bot"`
			Topic    string   `json:"topic"`
			Days     int      `json:"days"`
			UseModel bool     `json:"use_model"`
			Source   string   `json:"source"`
		}
		decodeBody(r, &body)
		a.mu.Lock()
		var turns []*Task
		if len(body.TaskIDs) > 0 {
			turns = a.turnsByIDs(body.TaskIDs)
		} else {
			for _, turn := range a.conversationTimeline(body.Bot, body.Topic, body.Days) {
				if t := a.store.FindTask(turn.TaskID); t != nil {
					turns = append(turns, t)
				}
			}
			if len(turns) > 30 {
				turns = turns[len(turns)-30:]
			}
		}
		source := body.Source
		if source == "" {
			source = "mine"
		}
		draft := extractSkillDraft(turns, source)
		var similar *LearnedSkill
		var score float64
		var diff []string
		if draft != nil {
			similar, score, diff = a.similarSkill(draft)
		}
		aiOK := a.aiConfigured()
		a.mu.Unlock()
		if draft == nil {
			writeJSON(w, 400, map[string]any{"error": "沒有選到對話。先勾選幾輪對話，或放寬主題/天數。"})
			return
		}
		resp := map[string]any{"draft": draft, "similar": similar,
			"similar_score": score, "diff": diff, "turns": len(turns),
			"method": "rule", "ai_configured": aiOK}
		if body.UseModel && aiOK && len(turns) > 0 {
			botID := turns[len(turns)-1].BotID
			if bot, err := FindBot(a.store.Home, botID); err == nil {
				job, err := a.startJob(bot, modelRefinePrompt(draft, turns), "", "技能萃取",
					execOptions{source: "skill-mine", route: "cheap-first"}, "")
				if err == nil {
					resp["job_id"] = job.ID
					resp["method"] = "rule+model-pending"
					resp["message"] = "規則草稿先給你看，AI 精修中，完成會自動換上（失敗就用規則版）。"
				}
			}
		} else if body.UseModel && !aiOK {
			resp["message"] = "還沒連 AI，先用規則萃取草稿（連上 AI 後可以再精修）。"
		}
		writeJSON(w, 200, resp)
		return
	}
	// skills/draft/test: test-run an unsaved draft on a sample input.
	if path == "skills/draft/test" && r.Method == "POST" {
		var body struct {
			Draft  LearnedSkill      `json:"draft"`
			Bot    string            `json:"bot"`
			Sample string            `json:"sample"`
			Inputs map[string]string `json:"inputs"`
		}
		decodeBody(r, &body)
		inputs := body.Inputs
		if inputs == nil {
			inputs = map[string]string{}
		}
		if body.Sample != "" {
			inputs["input"] = body.Sample
			inputs["topic"] = body.Sample
		}
		for _, in := range body.Draft.Inputs {
			if inputs[in.Name] == "" {
				inputs[in.Name] = body.Sample
			}
		}
		prompt, err := renderSkillPrompt(&body.Draft, inputs)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		botID := body.Bot
		if botID == "" && len(body.Draft.BotIDs) > 0 {
			botID = body.Draft.BotIDs[0]
		}
		if botID == "" {
			botID = "assistant"
		}
		bot, err := FindBot(a.store.Home, botID)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		job, err := a.startJob(bot, prompt, "", "技能試跑",
			execOptions{source: "skill-test", useCurrentProject: true}, "")
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 202, map[string]any{"ok": true, "job_id": job.ID,
			"message": "🧪 試跑中，完成後顯示結果，滿意再存。"})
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
		var skSnap *LearnedSkill
		if sk != nil {
			skSnap = deepCopy(sk)
		}
		a.mu.Unlock()
		if sk == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這個技能"})
			return
		}
		// Async: return immediately, skill runs in background; result
		// lands in tasks/home. Never block the request on a Pi run.
		// Stats are recorded on the live skill inside runSkill via ID
		// lookup under a.mu; the snapshot carries the prompt fields.
		if !a.spawn(func() { _, _ = a.runSkill(skSnap, body.Bot, body.Inputs, false) }) {
			writeJSON(w, 503, map[string]any{"error": "程式正在關閉，技能未開始執行"})
			return
		}
		writeJSON(w, 202, map[string]any{"ok": true, "accepted": true,
			"message": "🎓 技能執行中，完成後在首頁/任務看結果"})
		return
	}
	writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
}
