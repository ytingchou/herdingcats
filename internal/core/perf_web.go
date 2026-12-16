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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const healthCacheTTL = 30 * time.Second

type healthCache struct {
	snapshot   map[string]any
	snapshotAt time.Time
	// Bot count is slow-changing: TTL-cached, refreshed outside healthMu
	// (singleflight via refreshing). Pi/Herdr/existing-Pi facts live in
	// the shared capability cache below, also used by /api/home.
	capsAt     time.Time
	bots       int
	refreshing chan struct{}
}

// --- Shared capability cache (health + home, one probe per TTL) ---
//
// PiCapability/HerdrCapability exec the real binaries (up to 5s timeout
// each) and detectPiFiles re-probes Pi. Home polls every 5s and health
// polls too, so probing per request meant several execs per poll and
// a.mu/healthMu held across them. Now: one probe per healthCacheTTL for
// the whole process, singleflight (concurrent callers share the probe),
// stale-while-revalidate (an expired snapshot is served immediately and
// refreshed in the background, never under a.mu or healthMu). Only the
// very first probe is synchronous, so first paint is honest.

type capabilitySnapshot struct {
	pi, herdr, existing bool
	at                  time.Time
	key                 string // PATH/HOME/HERDR_ENV the probe ran under
	// Pi discovery facts for the degraded banner (v0.18).
	piPath, piSource, piDetail string
	searchedPaths              []string
	configuredPath, envPath    string
	detConfigured              bool
}

// capCacheKey: installing Pi/Herdr changes PATH (or the Pi home), so a
// snapshot probed under a different environment must not be served.
func capCacheKey() string {
	return strings.Join([]string{os.Getenv("PATH"), os.Getenv("HOME"), os.Getenv("HERDR_ENV"),
		os.Getenv("HERDINGCATS_PI_PATH"), configuredPiPathGlobal(),
		os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA"), os.Getenv("HERDINGCATS_DEMO")}, "\x00")
}

// invalidateCapabilityCache drops the shared snapshot (pi-path changed,
// RPC outcome recorded) so the next health/home poll re-probes.
func invalidateCapabilityCache() {
	sharedCaps.mu.Lock()
	sharedCaps.snap = capabilitySnapshot{}
	sharedCaps.mu.Unlock()
}

// capProbe is a var so tests can count probes. detectPiFiles performs
// the single Pi probe (Installed/Configured); Herdr is probed once.
var capProbe = func() capabilitySnapshot {
	d := detectPiFiles()
	return capabilitySnapshot{pi: d.Installed, existing: d.Configured,
		herdr:  HerdrCapability().Installed,
		piPath: d.Path, piSource: d.Source, piDetail: d.Detail,
		searchedPaths: d.SearchedPaths, configuredPath: d.ConfiguredPath,
		envPath: d.EnvPath, detConfigured: d.Configured}
}

var sharedCaps struct {
	mu       sync.Mutex
	snap     capabilitySnapshot
	inflight chan struct{}
}

func sharedCapabilities() capabilitySnapshot {
	key := capCacheKey()
	sharedCaps.mu.Lock()
	snap := sharedCaps.snap
	if snap.key != key {
		snap = capabilitySnapshot{} // environment changed: re-probe
	}
	if !snap.at.IsZero() && time.Since(snap.at) < healthCacheTTL {
		sharedCaps.mu.Unlock()
		return snap
	}
	if sharedCaps.inflight != nil {
		ch := sharedCaps.inflight
		sharedCaps.mu.Unlock()
		if !snap.at.IsZero() {
			return snap // stale-while-revalidate
		}
		<-ch
		return sharedCapabilities()
	}
	ch := make(chan struct{})
	sharedCaps.inflight = ch
	sharedCaps.mu.Unlock()
	probe := func() capabilitySnapshot {
		fresh := capProbe()
		fresh.at = time.Now()
		fresh.key = key
		sharedCaps.mu.Lock()
		sharedCaps.snap = fresh
		sharedCaps.inflight = nil
		close(ch)
		sharedCaps.mu.Unlock()
		return fresh
	}
	if !snap.at.IsZero() {
		go probe() // refresh outside every lock; serve stale now
		return snap
	}
	return probe()
}

// --- Conditional polling: ETag / If-None-Match -> 304 ---
//
// Poll endpoints (health, home, tasks, layouts/active) send a strong
// ETag + Cache-Control: no-cache, so the browser revalidates and an
// unchanged payload costs a 304 with no body instead of a full JSON
// re-download + re-render every poll tick.

func etagFor(body []byte) string {
	sum := sha256.Sum256(body)
	return `"hc-` + hex.EncodeToString(sum[:12]) + `"`
}

func ifNoneMatch(r *http.Request, etag string) bool {
	h := r.Header.Get("If-None-Match")
	if h == "" {
		return false
	}
	for _, part := range strings.Split(h, ",") {
		part = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(part), "W/"))
		if part == "*" || part == etag || part == strings.Trim(etag, `"`) {
			return true
		}
	}
	return false
}

// writeJSONETag marshals v, sets ETag, and answers 304 (no body) when
// the client's If-None-Match already has this exact payload. hashOf, if
// non-nil, is marshaled for the ETag instead of v (home zeroes volatile
// generated_at/elapsed so an unchanged home actually 304s).
func writeJSONETag(w http.ResponseWriter, r *http.Request, v any, hashOf any) {
	body, err := json.Marshal(v)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": "回應編碼失敗"})
		return
	}
	hashBody := body
	if hashOf != nil {
		if hb, herr := json.Marshal(hashOf); herr == nil {
			hashBody = hb
		}
	}
	etag := etagFor(hashBody)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, no-cache")
	if ifNoneMatch(r, etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(200)
	w.Write(body)
	w.Write([]byte("\n"))
}

// layoutActiveAPI is GET /api/layouts/active with conditional polling:
// same payload as layoutAPI's case, plus If-None-Match -> 304 so the
// hot-reload poll is free while the layout file is unchanged. (Kept in
// perf_web.go; web.go dispatches here before layoutAPI.)
func (ws *webServer) layoutActiveAPI(w http.ResponseWriter, r *http.Request) {
	a := ws.app
	a.mu.Lock()
	layout, active, effective, etag, errText := a.activeLayout()
	a.mu.Unlock()
	quoted := `"` + etag + `"`
	w.Header().Set("ETag", quoted)
	w.Header().Set("Cache-Control", "private, no-cache")
	if ifNoneMatch(r, quoted) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	writeJSON(w, 200, map[string]any{
		"active": active, "effective": effective, "layout": layout,
		"etag": etag, "version": etag, "error": errText,
	})
}

// --- Tasks list: summary + pagination (was: every task, full bodies) ---
//
// Default response stays a JSON array (web UI + palette expect it) but
// capped and summarized: newest first, objective/result/error truncated,
// heavy fields (project_context, evidence, model attempts) omitted —
// GET /api/tasks/<id> still returns the full task. Query params:
// ?limit= (default 100, max 500) &offset= &status= &bot_id=.
// Totals ride in X-Total-Count / X-Limit / X-Offset headers.

const (
	tasksDefaultLimit = 100
	tasksMaxLimit     = 500
)

type taskSummary struct {
	ID        string    `json:"id"`
	ParentID  string    `json:"parent_id,omitempty"`
	BotID     string    `json:"bot_id"`
	GroupID   string    `json:"group_id,omitempty"`
	Objective string    `json:"objective"`
	Status    string    `json:"status"`
	Priority  int       `json:"priority,omitempty"`
	Attempts  int       `json:"attempts"`
	Model     string    `json:"model,omitempty"`
	Result    string    `json:"result,omitempty"`
	Error     string    `json:"error,omitempty"`
	Source    string    `json:"source,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func summarizeTask(t *Task) taskSummary {
	return taskSummary{
		ID: t.ID, ParentID: t.ParentID, BotID: t.BotID, GroupID: t.GroupID,
		Objective: truncateRunes(t.Objective, 200), Status: t.Status,
		Priority: t.Priority, Attempts: t.Attempts, Model: t.Model,
		Result: truncateRunes(t.Result, 300), Error: truncateRunes(t.Error, 300),
		Source: t.Source, CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}

func (ws *webServer) tasksAPI(w http.ResponseWriter, r *http.Request) {
	a := ws.app
	q := r.URL.Query()
	limit := tasksDefaultLimit
	if n, err := strconv.Atoi(q.Get("limit")); err == nil && n > 0 {
		limit = n
	}
	if limit > tasksMaxLimit {
		limit = tasksMaxLimit
	}
	offset := 0
	if n, err := strconv.Atoi(q.Get("offset")); err == nil && n > 0 {
		offset = n
	}
	status, botID := q.Get("status"), q.Get("bot_id")

	a.mu.Lock()
	var matched []*Task
	for _, t := range a.store.State.Tasks {
		if status != "" && t.Status != status {
			continue
		}
		if botID != "" && t.BotID != botID {
			continue
		}
		matched = append(matched, t)
	}
	// Newest first (the UI used to reverse the full array client-side).
	sort.SliceStable(matched, func(i, j int) bool {
		return matched[i].UpdatedAt.After(matched[j].UpdatedAt)
	})
	total := len(matched)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	page := make([]taskSummary, 0, end-offset)
	for _, t := range matched[offset:end] {
		page = append(page, summarizeTask(t))
	}
	a.mu.Unlock()

	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	w.Header().Set("X-Limit", strconv.Itoa(limit))
	w.Header().Set("X-Offset", strconv.Itoa(offset))
	writeJSONETag(w, r, page, nil)
}

// healthBotCount returns the TTL-cached bot count. Refresh runs
// LoadBots outside healthMu, singleflight; expired values are served
// stale while one background refresh runs (first call is synchronous).
func (ws *webServer) healthBotCount() int {
	ws.healthMu.Lock()
	bots, at := ws.health.bots, ws.health.capsAt
	if !at.IsZero() && time.Since(at) < healthCacheTTL {
		ws.healthMu.Unlock()
		return bots
	}
	if ws.health.refreshing != nil {
		ch := ws.health.refreshing
		ws.healthMu.Unlock()
		if !at.IsZero() {
			return bots
		}
		<-ch
		return ws.healthBotCount()
	}
	ch := make(chan struct{})
	ws.health.refreshing = ch
	ws.healthMu.Unlock()
	refresh := func() int {
		loaded, _ := LoadBots(ws.app.store.Home) // outside healthMu
		ws.healthMu.Lock()
		ws.health.bots = len(loaded)
		ws.health.capsAt = time.Now()
		ws.health.refreshing = nil
		close(ch)
		ws.healthMu.Unlock()
		return len(loaded)
	}
	if !at.IsZero() {
		go refresh()
		return bots
	}
	return refresh()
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
				"pi_status":        PiStatus{Demo: false, ReasonCode: "stale", Reason: "狀態更新中…"},
				"demo_reason_code": "stale", "demo_reason": "狀態更新中…",
				"litellm": false, "patience": "normal", "project": "",
				"triggers_enabled": 0}
		}
		out := map[string]any{}
		for k, v := range snap {
			out[k] = v
		}
		out["stale"] = true
		writeJSONETag(w, r, out, nil)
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

	// Capability facts: shared TTL cache with /api/home, refreshed
	// outside healthMu + a.mu, singleflight, stale-while-revalidate.
	caps := sharedCapabilities()
	botCount := ws.healthBotCount()
	st := a.piStatusCached(caps, aiConfigured, aiSource)

	out := map[string]any{"ok": open == 0 && failed == 0, "inbox_open": open, "needs_you": open,
		"failed": failed, "running": running, "bots": botCount,
		"pi": caps.pi, "herdr": caps.herdr,
		"pi_status": st, "pi_path": st.Path, "pi_source": st.Source,
		"pi_configured_path": st.ConfiguredPath, "pi_env_path": st.EnvPath,
		"pi_searched_paths": st.SearchedPaths,
		"ai_source":         aiSource, "ai_configured": aiConfigured,
		"existing_pi_configured": caps.existing,
		"demo":                   st.Demo, "demo_reason_code": st.ReasonCode, "demo_reason": st.Reason,
		"demo_fix_action": st.FixAction, "demo_fix_label": st.FixLabel,
		"litellm":          litellm,
		"patience":         patience,
		"project":          project,
		"triggers_enabled": triggers}
	ws.healthMu.Lock()
	ws.health.snapshot = out
	ws.health.snapshotAt = time.Now()
	ws.healthMu.Unlock()
	writeJSONETag(w, r, out, nil)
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
	case "approve-always", "reject-always":
		dec := "allow"
		if action == "reject-always" {
			dec = "deny"
		}
		_, act := classifyInbox(it)
		a.rememberPolicy(it.BotID, act, dec)
		if dec == "allow" {
			it.Status = "approved"
		} else {
			it.Status = "rejected"
		}
		it.ResolvedAt = time.Now()
		message = "✅ 已記住：之後同類動作自動" + map[string]string{"allow": "核准", "deny": "拒絕"}[dec]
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
