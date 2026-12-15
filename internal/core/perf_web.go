package core

// Performance fix (v0.5.3): approve/health must never queue behind a
// running Pi task.
//
// Root cause was: the web dispatcher held the global a.mu for the whole
// request, and inbox approve synchronously ran the resumed task (a full
// Pi execution) inside cmdInbox under that lock. /api/health, /api/home
// and every other request queued behind it, so health sat pending and
// the approve button appeared to hang for the whole task duration.
//
// Now: inbox decisions apply under a short lock and resume/retry as an
// async streaming Job (response returns immediately with job_id), and
// health is a fast path that TryLocks and otherwise serves a cached
// snapshot. Capability/bot-count/detection results are TTL-cached.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const healthCacheTTL = 30 * time.Second

type healthCache struct {
	snapshot   map[string]any
	snapshotAt time.Time
	// slow-changing capability facts, refreshed at most every TTL
	capsAt   time.Time
	bots     int
	pi       bool
	herdr    bool
	existing bool
}

// healthAPI never blocks behind task execution: if a.mu is busy it
// serves the last snapshot (marked stale) instead of queueing.
func (ws *webServer) healthAPI(w http.ResponseWriter, r *http.Request) {
	a := ws.app
	if !a.mu.TryLock() {
		ws.healthMu.Lock()
		snap := ws.health.snapshot
		ws.healthMu.Unlock()
		if snap == nil {
			snap = map[string]any{"ok": true, "inbox_open": 0, "needs_you": 0, "failed": 0,
				"running": 1, "bots": 0, "pi": false, "herdr": false,
				"ai_source": "", "ai_configured": false, "demo": false,
				"litellm": false, "patience": "normal", "project": "",
				"triggers_enabled": 0}
		}
		out := map[string]any{}
		for k, v := range snap {
			out[k] = v
		}
		out["stale"] = true
		writeJSON(w, 200, out)
		return
	}
	// Lock held briefly: counts from state only, no LoadBots/detect per
	// request (TTL-cached below). needsYouCount syncs inbox derivations
	// (writes only when a genuinely new item appears) so health, badge,
	// home and the inbox page always agree — see needs_you.go.
	open := a.needsYouCount()
	failed, running := 0, 0
	for _, t := range a.store.State.Tasks {
		if t.Status == "Failed" {
			failed++
		}
		if t.Status == "Running" || t.Status == "Queued" {
			running++
		}
	}
	aiSource, aiConfigured := a.aiSource(), a.aiConfigured()
	litellm := false
	if c, _, _ := a.effectiveLiteLLM(); c.Configured() {
		litellm = true
	}
	patience := firstNonEmpty(a.store.State.Patience, "normal")
	project := ""
	if p := a.currentProject(); p != nil {
		project = p.Name
	}
	triggers := 0
	for _, t := range a.store.State.Triggers {
		if t.Enabled {
			triggers++
		}
	}
	a.mu.Unlock()

	ws.healthMu.Lock()
	if time.Since(ws.health.capsAt) > healthCacheTTL || ws.health.capsAt.IsZero() {
		bots, _ := LoadBots(a.store.Home)
		ws.health.bots = len(bots)
		ws.health.pi = PiCapability().Installed
		ws.health.herdr = HerdrCapability().Installed
		ws.health.existing = detectPiFiles().Configured
		ws.health.capsAt = time.Now()
	}
	caps := ws.health
	ws.healthMu.Unlock()

	out := map[string]any{"ok": open == 0 && failed == 0, "inbox_open": open, "needs_you": open,
		"failed": failed, "running": running, "bots": caps.bots,
		"pi": caps.pi, "herdr": caps.herdr,
		"ai_source": aiSource, "ai_configured": aiConfigured,
		"existing_pi_configured": caps.existing,
		"demo":                   !(caps.pi && aiConfigured),
		"litellm":                litellm,
		"patience":               patience,
		"project":                project,
		"triggers_enabled":       triggers}
	ws.healthMu.Lock()
	ws.health.snapshot = out
	ws.health.snapshotAt = time.Now()
	ws.healthMu.Unlock()
	writeJSON(w, 200, out)
}

// inboxActionAPI applies an approve/reject/answer decision under a short
// lock and resumes/retries the task as an async Job. It returns in
// milliseconds with job_id; the browser follows progress via SSE.
// (CLI `inbox approve` keeps its synchronous terminal behavior.)
func (ws *webServer) inboxActionAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	parts := strings.Split(strings.TrimPrefix(path, "inbox/"), "/")
	if len(parts) != 2 {
		writeJSON(w, 400, map[string]any{"error": "格式錯誤"})
		return
	}
	action, id := parts[1], parts[0]
	var body struct {
		Answer string `json:"answer"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
	if action == "answer" && strings.TrimSpace(body.Answer) == "" {
		writeJSON(w, 400, map[string]any{"error": "請輸入回答"})
		return
	}

	a.mu.Lock()
	a.syncInbox()
	it := a.findInbox(id)
	if it == nil {
		a.mu.Unlock()
		writeJSON(w, 404, map[string]any{"error": "找不到這個待決事項"})
		return
	}
	if it.Status != "open" {
		a.mu.Unlock()
		writeJSON(w, 400, map[string]any{"error": fmt.Sprintf("這個事項已經處理過了（%s）", it.Status)})
		return
	}
	if it.Kind == "meeting-proposal" || it.Kind == "meeting-escalation" {
		a.mu.Unlock()
		handled, m, msg, herr := a.handleMeetingInbox(it, action, true)
		if handled {
			if herr != nil {
				writeJSON(w, 400, map[string]any{"error": friendlyError(herr)})
				return
			}
			out := map[string]any{"ok": true, "message": msg}
			if m != nil {
				out["meeting_id"] = m.ID
			}
			writeJSON(w, 200, out)
			return
		}
		a.mu.Lock()
	}
	var task *Task
	if it.TaskID != "" {
		task = a.store.FindTask(it.TaskID)
	}
	botID := it.BotID
	if task != nil {
		botID = task.BotID
	}
	bot, err := FindBot(a.store.Home, botID)
	if err != nil {
		a.mu.Unlock()
		writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
		return
	}

	var resume *Task // existing task to run as a job
	var message string
	switch action {
	case "approve":
		if task != nil && task.NeedsApproval {
			task.Approved = true
			task.NeedsApproval = false
		}
		it.Status = "approved"
		it.ResolvedAt = time.Now()
		a.store.Audit("inbox.approve", it.ID)
		switch {
		case task != nil && task.Status == "WaitingForHuman":
			if err := a.store.Transition(task, "Running"); err != nil {
				a.mu.Unlock()
				writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
				return
			}
			resume = task
			message = "✅ 已核准，Bot 執行中"
		case task != nil && task.Status == "Failed":
			if err := a.store.Transition(task, "Queued"); err != nil {
				a.mu.Unlock()
				writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
				return
			}
			task.Attempts++
			task.Error = ""
			resume = task
			message = "✅ 已核准，Bot 重新執行中"
		default:
			message = "✅ 已核准"
		}
	case "reject":
		it.Status = "rejected"
		it.ResolvedAt = time.Now()
		a.store.Audit("inbox.reject", it.ID)
		if task != nil && task.Status == "WaitingForHuman" {
			if err := a.store.Transition(task, "Cancelled"); err != nil {
				a.mu.Unlock()
				writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
				return
			}
			message = "已拒絕，等待中的任務已取消"
		} else {
			message = "已拒絕"
		}
	case "answer":
		answer := strings.TrimSpace(body.Answer)
		it.Status = "answered"
		it.Answer = answer
		it.ResolvedAt = time.Now()
		a.store.Audit("inbox.answer", it.ID)
		if task != nil && task.Status == "WaitingForHuman" {
			task.Objective += "\n\nHuman answer: " + answer
			if err := a.store.Transition(task, "Running"); err != nil {
				a.mu.Unlock()
				writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
				return
			}
			resume = task
			message = "✅ 已回答，Bot 執行中"
		} else {
			objective := fmt.Sprintf("Human answer to inbox item %s (%s): %s\n\nContext: %s %s",
				it.ID, it.Kind, answer, it.Title, it.Body)
			var child *Task
			var perr error
			if task != nil {
				child, perr = a.prepareTask(bot, objective, task, task.GroupID,
					execOptions{source: "inbox", waiveEvidence: task.EvidenceWaiver})
				if perr == nil {
					child.Repo, child.BaseCommit, child.Branch, child.Worktree =
						task.Repo, task.BaseCommit, task.Branch, task.Worktree
				}
			} else {
				child, perr = a.prepareTask(bot, objective, nil, "",
					execOptions{source: "inbox", useCurrentProject: true})
			}
			if perr != nil {
				a.mu.Unlock()
				writeJSON(w, 400, map[string]any{"error": friendlyError(perr)})
				return
			}
			resume = child
			message = "✅ 已回答，Bot 執行中"
		}
	default:
		a.mu.Unlock()
		writeJSON(w, 400, map[string]any{"error": "不認識的動作：" + action})
		return
	}
	a.store.Save()
	a.mu.Unlock()

	out := map[string]any{"ok": true, "message": message}
	if resume != nil {
		job, jerr := a.startJobForTask(bot, resume, bot.Name+"（核准後繼續）",
			execOptions{source: "inbox", route: "cheap-first"})
		if jerr != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(jerr)})
			return
		}
		out["job_id"] = job.ID
		out["job"] = a.jobView(job)
		out["task_id"] = resume.ID
	}
	writeJSON(w, 200, out)
}
