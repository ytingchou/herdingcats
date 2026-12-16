package core

// Daily Habit (v0.15.0): morning briefing, off-work handoff with a
// night queue, and a tray/widget quick-dispatch surface.
//
// Honest limits: night tasks run only while this process (web UI /
// supervisor) is alive and the machine is awake. If the machine sleeps
// or shuts down, queued tasks stay queued and resume on next start;
// running jobs are marked interrupted by the existing recovery path.
// The tray is a compact widget page (stdlib-only Go has no portable
// native tray); autostart registers the supervisor with the OS.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// DailyState is persisted in state.json (field "daily").
type DailyState struct {
	LastMorningDate string       `json:"last_morning_date,omitempty"` // YYYY-MM-DD local
	MorningSeenAt   time.Time    `json:"morning_seen_at,omitempty"`
	OffWork         *OffWork     `json:"offwork,omitempty"`
	NightQueue      []*NightTask `json:"night_queue,omitempty"`
	Autostart       bool         `json:"autostart,omitempty"`
}

type OffWork struct {
	ID        string    `json:"id"`
	Note      string    `json:"note,omitempty"`
	Status    string    `json:"status"` // active|done
	StartedAt time.Time `json:"started_at"`
	EndedAt   time.Time `json:"ended_at,omitempty"`
}

type NightTask struct {
	ID         string    `json:"id"`
	Objective  string    `json:"objective"`
	BotID      string    `json:"bot_id,omitempty"`
	Status     string    `json:"status"` // queued|running|done|failed|cancelled
	JobID      string    `json:"job_id,omitempty"`
	TaskID     string    `json:"task_id,omitempty"`
	Error      string    `json:"error,omitempty"`
	OffWorkID  string    `json:"offwork_id,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	StartedAt  time.Time `json:"started_at,omitempty"`
	FinishedAt time.Time `json:"finished_at,omitempty"`
}

func (a *app) ensureDaily() *DailyState {
	if a.store.State.Daily == nil {
		a.store.State.Daily = &DailyState{}
	}
	return a.store.State.Daily
}

// reconcileNightLocked syncs night-task status from jobs/tasks.
// Caller holds a.mu. Returns true when something changed.
func (a *app) reconcileNightLocked() bool {
	d := a.ensureDaily()
	changed := false
	jobs := map[string]*Job{}
	for _, j := range a.store.State.Jobs {
		jobs[j.ID] = j
	}
	tasks := map[string]*Task{}
	for _, t := range a.store.State.Tasks {
		tasks[t.ID] = t
	}
	for _, n := range d.NightQueue {
		if n.Status != "running" {
			continue
		}
		if j := jobs[n.JobID]; j != nil {
			switch j.Status {
			case "done":
				n.Status, n.FinishedAt, changed = "done", j.FinishedAt, true
			case "error", "cancelled", "interrupted":
				n.Status, n.Error, n.FinishedAt, changed = "failed", j.Error, j.FinishedAt, true
				if n.Error == "" {
					n.Error = "工作" + j.Status + "（程式可能重啟或機器睡眠）"
				}
			}
			continue
		}
		if t := tasks[n.TaskID]; t != nil {
			switch strings.ToLower(t.Status) {
			case "completed", "done":
				n.Status, n.FinishedAt, changed = "done", t.UpdatedAt, true
			case "failed", "cancelled":
				n.Status, n.Error, n.FinishedAt, changed = "failed", t.Error, t.UpdatedAt, true
			}
		}
	}
	// Bound history: keep newest 100 finished night tasks.
	if len(d.NightQueue) > 120 {
		var kept []*NightTask
		drop := len(d.NightQueue) - 120
		for _, n := range d.NightQueue {
			if drop > 0 && n.Status != "queued" && n.Status != "running" {
				drop--
				continue
			}
			kept = append(kept, n)
		}
		d.NightQueue = kept
		changed = true
	}
	return changed
}

type morningItem struct {
	Kind      string    `json:"kind"`
	ID        string    `json:"id,omitempty"`
	Title     string    `json:"title"`
	Body      string    `json:"body,omitempty"`
	BotID     string    `json:"bot_id,omitempty"`
	BotName   string    `json:"bot_name,omitempty"`
	Status    string    `json:"status,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

type morningBriefing struct {
	Date           string         `json:"date"`
	Greeting       string         `json:"greeting"`
	FirstOpenToday bool           `json:"first_open_today"`
	Summary        map[string]int `json:"summary"`
	Yesterday      []morningItem  `json:"yesterday_results"`
	Night          []morningItem  `json:"night_results"`
	NeedsYou       []HomeCard     `json:"needs_you"`
	Triggers       []morningItem  `json:"trigger_results"`
	Suggestions    []morningItem  `json:"suggestions"`
	Proactive      []morningItem  `json:"proactive"`
	Running        []morningItem  `json:"running"`
	NightQueue     []*NightTask   `json:"night_queue"`
	OffWork        *OffWork       `json:"offwork,omitempty"`
	HonestNote     string         `json:"honest_note"`
}

// buildMorning aggregates one page: yesterday/night results, needs-you,
// trigger/schedule results, today's suggestions. Caller holds a.mu.
func (a *app) buildMorning(now time.Time) morningBriefing {
	a.reconcileNightLocked()
	d := a.ensureDaily()
	loc := now.Location()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	yesterdayStart := todayStart.AddDate(0, 0, -1)
	botName := map[string]string{}
	if bots, _ := LoadBots(a.store.Home); bots != nil {
		for _, b := range bots {
			botName[b.ID] = b.Name
		}
	}
	mb := morningBriefing{
		Date:           now.Format("2006-01-02"),
		FirstOpenToday: d.LastMorningDate != now.Format("2006-01-02"),
		Summary:        map[string]int{},
		Yesterday:      []morningItem{}, Night: []morningItem{},
		Triggers: []morningItem{}, Suggestions: []morningItem{}, Running: []morningItem{}, Proactive: []morningItem{},
		NightQueue: d.NightQueue, OffWork: d.OffWork,
		HonestNote: "夜間任務只在這台電腦開著、HerdingCats 執行中時進行；機器睡眠/關機時會停在佇列，下次啟動自動續跑。",
	}
	if mb.NightQueue == nil {
		mb.NightQueue = []*NightTask{}
	}
	hour := now.Hour()
	switch {
	case hour < 12:
		mb.Greeting = "🌅 早安！這是今天的晨報"
	case hour < 18:
		mb.Greeting = "☀️ 午安！這是今天的進度簡報"
	default:
		mb.Greeting = "🌙 晚安！這是今天的進度簡報"
	}
	nightSince := time.Time{}
	if d.OffWork != nil {
		nightSince = d.OffWork.StartedAt
	}
	for _, t := range a.store.State.Tasks {
		item := morningItem{Kind: "task", ID: t.ID, Title: truncate(t.Objective, 120),
			Body: truncate(firstNonEmpty(t.Result, t.Error), 300), BotID: t.BotID,
			BotName: botName[t.BotID], Status: t.Status, UpdatedAt: t.UpdatedAt}
		switch st := strings.ToLower(t.Status); {
		case st == "running" || st == "in_progress" || st == "queued":
			mb.Running = append(mb.Running, item)
		case !t.UpdatedAt.Before(yesterdayStart) && (st == "completed" || st == "done" || st == "failed"):
			if !nightSince.IsZero() && !t.UpdatedAt.Before(nightSince) && t.Source == "night" {
				mb.Night = append(mb.Night, item)
			} else {
				mb.Yesterday = append(mb.Yesterday, item)
			}
		}
	}
	for _, n := range d.NightQueue {
		if n.Status == "queued" || n.Status == "running" {
			mb.Running = append(mb.Running, morningItem{Kind: "night", ID: n.ID,
				Title: "🌙 " + truncate(n.Objective, 120), BotID: n.BotID,
				BotName: botName[n.BotID], Status: n.Status, UpdatedAt: n.CreatedAt})
		}
	}
	trigName := map[string]string{}
	for _, tr := range a.store.State.Triggers {
		trigName[tr.ID] = tr.Name
	}
	for _, r := range a.store.State.TriggerRuns {
		if r.CreatedAt.Before(yesterdayStart) {
			continue
		}
		mb.Triggers = append(mb.Triggers, morningItem{Kind: "trigger", ID: r.ID,
			Title: firstNonEmpty(trigName[r.TriggerID], r.TriggerID), Body: truncate(firstNonEmpty(r.Detail, r.Reason), 300),
			Status: r.Status, UpdatedAt: r.CreatedAt})
	}
	for _, s := range a.store.State.Suggestions {
		if s.Status != "open" {
			continue
		}
		mb.Suggestions = append(mb.Suggestions, morningItem{Kind: "suggestion", ID: s.ID,
			Title: s.Title, Body: truncate(s.Why, 300), BotID: s.BotID,
			BotName: botName[s.BotID], Status: s.Status, UpdatedAt: s.UpdatedAt})
	}
	for _, it := range a.scanProactiveLocked(now) {
		mb.Proactive = append(mb.Proactive, morningItem{Kind: "proactive", ID: it.ID,
			Title: it.Title, Body: truncate(it.Body, 300), BotID: it.BotID,
			BotName: botName[it.BotID], Status: it.Status, UpdatedAt: it.DueAt})
	}
	mb.NeedsYou = a.needsYouCards(nil)
	for _, list := range [][]morningItem{mb.Yesterday, mb.Night, mb.Triggers, mb.Suggestions, mb.Running} {
		sort.SliceStable(list, func(i, j int) bool { return list[i].UpdatedAt.After(list[j].UpdatedAt) })
	}
	mb.Yesterday = capItems(mb.Yesterday, 20)
	mb.Night = capItems(mb.Night, 20)
	mb.Triggers = capItems(mb.Triggers, 20)
	mb.Suggestions = capItems(mb.Suggestions, 10)
	mb.Running = capItems(mb.Running, 20)
	mb.Summary["yesterday_done"] = len(mb.Yesterday)
	mb.Summary["night_done"] = len(mb.Night)
	mb.Summary["needs_you"] = len(mb.NeedsYou)
	mb.Summary["trigger_runs"] = len(mb.Triggers)
	mb.Summary["suggestions"] = len(mb.Suggestions)
	mb.Summary["running"] = len(mb.Running)
	mb.Summary["proactive"] = len(mb.Proactive)
	return mb
}

func capItems(in []morningItem, n int) []morningItem {
	if len(in) > n {
		return in[:n]
	}
	return in
}

// markMorningSeen records today's briefing as seen (first-open gate).
func (a *app) markMorningSeen(now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d := a.ensureDaily()
	d.LastMorningDate = now.Format("2006-01-02")
	d.MorningSeenAt = now
	a.store.Save()
}

// queueNight adds a night task (does not launch). Caller holds no lock.
func (a *app) queueNight(objective, botID string) (*NightTask, error) {
	objective = strings.TrimSpace(objective)
	if objective == "" {
		return nil, fmt.Errorf("夜間任務內容不能空白")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	d := a.ensureDaily()
	n := &NightTask{ID: a.store.NextID("night"), Objective: objective, BotID: botID,
		Status: "queued", CreatedAt: time.Now()}
	if d.OffWork != nil && d.OffWork.Status == "active" {
		n.OffWorkID = d.OffWork.ID
	}
	d.NightQueue = append(d.NightQueue, n)
	a.store.Save()
	return n, nil
}

// dispatchNight launches queued night tasks as async jobs. Safe to call
// repeatedly (dispatcher loop + API). Only runs while process is alive.
func (a *app) dispatchNight() int {
	a.mu.Lock()
	a.reconcileNightLocked()
	d := a.ensureDaily()
	var queued []*NightTask
	for _, n := range d.NightQueue {
		if n.Status == "queued" {
			n.Status = "running"
			n.StartedAt = time.Now()
			queued = append(queued, n)
		}
	}
	if len(queued) > 0 {
		a.store.Save()
	}
	a.mu.Unlock()
	launched := 0
	for _, n := range queued {
		botID := n.BotID
		if botID == "" {
			botID = routeAsk(n.Objective).bot
		}
		bot, err := FindBot(a.store.Home, botID)
		if err != nil {
			bot, err = FindBot(a.store.Home, "chief-of-staff")
		}
		if err != nil {
			a.mu.Lock()
			n.Status, n.Error, n.FinishedAt = "failed", "找不到 Bot："+botID, time.Now()
			a.store.Save()
			a.mu.Unlock()
			continue
		}
		job, err := a.startJob(bot, n.Objective, "", "🌙 夜間任務", execOptions{source: "night", useCurrentProject: true}, "")
		a.mu.Lock()
		if err != nil {
			n.Status, n.Error, n.FinishedAt = "failed", err.Error(), time.Now()
		} else {
			n.JobID, n.TaskID, n.BotID = job.ID, job.TaskID, bot.ID
			launched++
		}
		a.store.Save()
		a.mu.Unlock()
	}
	return launched
}

// startNightDispatcher polls the queue while the web server runs, so
// CLI-queued tasks and post-sleep resumes are picked up automatically.
func (a *app) startNightDispatcher() {
	stop := a.bgStopChan()
	a.spawn(func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		a.dispatchNight()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				a.dispatchNight()
			}
		}
	})
}

// startOffWork begins 我下班了 mode and queues+dispatches tasks.
func (a *app) startOffWork(note string, tasks []nightInput, dispatch bool) (*OffWork, []*NightTask, error) {
	a.mu.Lock()
	d := a.ensureDaily()
	ow := &OffWork{ID: a.store.NextID("offwork"), Note: note, Status: "active", StartedAt: time.Now()}
	d.OffWork = ow
	a.store.Save()
	a.mu.Unlock()
	var queued []*NightTask
	for _, in := range tasks {
		n, err := a.queueNight(in.Objective, in.Bot)
		if err != nil {
			return ow, queued, err
		}
		queued = append(queued, n)
	}
	if dispatch {
		a.dispatchNight()
	}
	return ow, queued, nil
}

type nightInput struct {
	Objective string `json:"objective"`
	Bot       string `json:"bot"`
}

func (a *app) endOffWork() {
	a.mu.Lock()
	defer a.mu.Unlock()
	d := a.ensureDaily()
	if d.OffWork != nil && d.OffWork.Status == "active" {
		d.OffWork.Status = "done"
		d.OffWork.EndedAt = time.Now()
		a.store.Save()
	}
}

// --- Tray / widget + autostart ---

func (a *app) trayPayload() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.reconcileNightLocked()
	running := 0
	for _, j := range a.store.State.Jobs {
		if j.Status == "running" {
			running++
		}
	}
	d := a.ensureDaily()
	queued := 0
	for _, n := range d.NightQueue {
		if n.Status == "queued" {
			queued++
		}
	}
	return map[string]any{
		"needs_you": a.needsYouCount(), "running": running, "night_queued": queued,
		"offwork_active": d.OffWork != nil && d.OffWork.Status == "active",
		"version":        Version,
		"note":           "小工具視窗（stdlib 無跨平台原生系統匣）；開機自動啟動用 herdingcats autostart on",
	}
}

// autostartPath returns the OS autostart entry path for this user.
func autostartPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch runtime.GOOS {
	case "windows":
		appdata := os.Getenv("APPDATA")
		if appdata == "" {
			appdata = filepath.Join(home, "AppData", "Roaming")
		}
		return filepath.Join(appdata, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "HerdingCats.bat"), nil
	case "darwin":
		return filepath.Join(home, "Library", "LaunchAgents", "com.herdingcats.supervisor.plist"), nil
	default:
		return filepath.Join(home, ".config", "autostart", "herdingcats.desktop"), nil
	}
}

// setAutostart writes/removes the OS autostart entry pointing at exe.
func (a *app) setAutostart(on bool, exe string) (string, error) {
	path, err := autostartPath()
	if err != nil {
		return "", err
	}
	if !on {
		os.Remove(path)
		a.mu.Lock()
		a.ensureDaily().Autostart = false
		a.store.Save()
		a.mu.Unlock()
		return path, nil
	}
	if exe == "" {
		exe, _ = os.Executable()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	var content string
	switch runtime.GOOS {
	case "windows":
		content = "@echo off\r\nstart \"HerdingCats\" /min \"" + exe + "\" open\r\n"
	case "darwin":
		content = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>com.herdingcats.supervisor</string>
<key>ProgramArguments</key><array><string>` + exe + `</string><string>open</string></array>
<key>RunAtLoad</key><true/><key>KeepAlive</key><false/>
</dict></plist>
`
	default:
		content = "[Desktop Entry]\nType=Application\nName=HerdingCats 貓咪團隊\nExec=\"" + exe + "\" open\nTerminal=false\nX-GNOME-Autostart-enabled=true\n"
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	a.mu.Lock()
	a.ensureDaily().Autostart = true
	a.store.Save()
	a.mu.Unlock()
	return path, nil
}

// --- Web API ---

func (ws *webServer) dailyAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	switch {
	case path == "daily/morning" && r.Method == "GET":
		a.mu.Lock()
		mb := a.buildMorning(time.Now())
		a.mu.Unlock()
		writeJSON(w, 200, mb)
	case path == "daily/morning/seen" && r.Method == "POST":
		a.markMorningSeen(time.Now())
		writeJSON(w, 200, map[string]any{"ok": true})
	case path == "daily/tray" && r.Method == "GET":
		writeJSON(w, 200, a.trayPayload())
	case path == "daily/offwork" && r.Method == "GET":
		a.mu.Lock()
		a.reconcileNightLocked()
		d := a.ensureDaily()
		out := map[string]any{"offwork": d.OffWork, "night_queue": d.NightQueue,
			"honest_note": "夜間任務只在電腦開著、HerdingCats 執行中時進行；睡眠/關機會停在佇列，下次啟動續跑。"}
		if d.NightQueue == nil {
			out["night_queue"] = []*NightTask{}
		}
		a.mu.Unlock()
		writeJSON(w, 200, out)
	case path == "daily/offwork/start" && r.Method == "POST":
		var req struct {
			Note  string       `json:"note"`
			Tasks []nightInput `json:"tasks"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		ow, queued, err := a.startOffWork(req.Note, req.Tasks, true)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"offwork": ow, "queued": queued,
			"message": "🌙 已進入下班模式，Bot 會繼續跑夜間任務；明天打開先看晨報。電腦睡眠/關機時任務會停在佇列。"})
	case path == "daily/offwork/end" && r.Method == "POST":
		a.endOffWork()
		writeJSON(w, 200, map[string]any{"ok": true, "message": "☀️ 已結束下班模式"})
	case path == "daily/night" && r.Method == "POST":
		var req nightInput
		json.NewDecoder(r.Body).Decode(&req)
		n, err := a.queueNight(req.Objective, req.Bot)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		a.dispatchNight()
		writeJSON(w, 200, map[string]any{"night_task": n})
	case path == "daily/night/cancel" && r.Method == "POST":
		var req struct {
			ID string `json:"id"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		a.mu.Lock()
		found := false
		for _, n := range a.ensureDaily().NightQueue {
			if n.ID == req.ID && n.Status == "queued" {
				n.Status, n.FinishedAt, found = "cancelled", time.Now(), true
			}
		}
		a.store.Save()
		a.mu.Unlock()
		writeJSON(w, 200, map[string]any{"ok": found})
	case path == "daily/dispatch" && r.Method == "POST":
		var req nightInput
		json.NewDecoder(r.Body).Decode(&req)
		if strings.TrimSpace(req.Objective) == "" {
			writeJSON(w, 400, map[string]any{"error": "內容不能空白"})
			return
		}
		botID := req.Bot
		if botID == "" {
			botID = routeAsk(req.Objective).bot
		}
		bot, err := FindBot(a.store.Home, botID)
		if err != nil {
			bot, err = FindBot(a.store.Home, "chief-of-staff")
		}
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": "找不到 Bot：" + botID})
			return
		}
		job, err := a.startJob(bot, req.Objective, "", "⚡ 快速派工", execOptions{source: "tray", useCurrentProject: true}, "")
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"job_id": job.ID, "bot": bot.ID, "message": "✅ 已派給 " + bot.Name})
	case path == "daily/autostart" && r.Method == "POST":
		var req struct {
			On bool `json:"on"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		p, err := a.setAutostart(req.On, "")
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "path": p, "on": req.On})
	default:
		writeJSON(w, 404, map[string]any{"error": "unknown daily route"})
	}
}

// widgetHTML is the compact tray-fallback mini window.
const widgetHTML = `<!DOCTYPE html><html lang="zh-TW"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>🐱 HerdingCats 小工具</title>
<style>body{font-family:system-ui,sans-serif;margin:0;padding:16px;background:#f5f5f7;color:#1d1d1f}
.card{background:#fff;border-radius:16px;padding:16px;box-shadow:0 4px 20px rgba(0,0,0,.08)}
.big{font-size:34px;font-weight:800}.row{display:flex;gap:12px;align-items:center}
input{flex:1;padding:12px;border-radius:10px;border:1px solid #d2d2d7;font-size:16px}
button{padding:12px 18px;border:0;border-radius:10px;background:#c2511f;color:#fff;font-size:16px;cursor:pointer}
.hint{color:#6e6e73;font-size:13px;margin-top:10px}</style></head><body>
<div class="card"><div class="row"><span style="font-size:30px">🐱</span><div>
<div class="big"><span id="needs">–</span> 件需要你</div>
<div id="sub" class="hint">載入中…</div></div></div>
<div class="row" style="margin-top:14px"><input id="q" placeholder="快速派工：用中文打一句話" aria-label="快速派工">
<button onclick="send()">派工 ➤</button></div><div id="msg" class="hint"></div>
<div class="hint">小工具視窗：需要你件數即時更新。完整介面請開 HerdingCats 首頁。</div></div>
<script>
var token=new URLSearchParams(location.search).get('token')||'';
function api(p,m,b){return fetch('/api/'+p,{method:m||'GET',headers:{'X-HC-Token':token,'Content-Type':'application/json'},body:b?JSON.stringify(b):undefined}).then(function(r){return r.json()})}
function load(){api('daily/tray').then(function(t){document.getElementById('needs').textContent=t.needs_you;
document.getElementById('sub').textContent='進行中 '+t.running+' · 夜間佇列 '+t.night_queued+(t.offwork_active?' · 🌙 下班模式中':'')})}
function send(){var v=document.getElementById('q').value.trim();if(!v)return;
api('daily/dispatch','POST',{objective:v}).then(function(r){document.getElementById('msg').textContent=r.message||r.error||'';
document.getElementById('q').value='';load()})}
document.getElementById('q').addEventListener('keydown',function(e){if(e.key==='Enter'&&!e.isComposing)send()});
load();setInterval(function(){if(!document.hidden)load()},5000);
</script></body></html>`

// --- CLI ---

func (a *app) cmdMorning(args []string) error {
	a.mu.Lock()
	mb := a.buildMorning(time.Now())
	a.mu.Unlock()
	if a.json {
		a.printJSON(mb)
		return nil
	}
	a.printf("%s（%s）", mb.Greeting, mb.Date)
	a.printf("需要你決定：%d 件 · 進行中：%d · 昨日至今完成：%d · 夜間完成：%d · 排程/觸發結果：%d · 今日建議：%d",
		mb.Summary["needs_you"], mb.Summary["running"], mb.Summary["yesterday_done"],
		mb.Summary["night_done"], mb.Summary["trigger_runs"], mb.Summary["suggestions"])
	for _, it := range mb.NeedsYou {
		a.printf("🔔 %s", it.Title)
	}
	for _, it := range mb.Night {
		a.printf("🌙 夜間完成：%s", it.Title)
	}
	for _, it := range mb.Yesterday {
		a.printf("✅ %s（%s）", it.Title, it.Status)
	}
	for _, it := range mb.Suggestions {
		a.printf("💡 今日建議：%s", it.Title)
	}
	a.printf("（%s）", mb.HonestNote)
	a.markMorningSeen(time.Now())
	return nil
}

func (a *app) cmdOffWork(args []string) error {
	pos, flags := parseArgs(args)
	sub := "status"
	if len(pos) > 0 {
		sub = pos[0]
	}
	switch sub {
	case "add":
		if len(pos) < 2 {
			return usageErr("用法：herdingcats offwork add \"<夜間任務>\" [--bot <id>]")
		}
		n, err := a.queueNight(strings.Join(pos[1:], " "), flags["bot"])
		if err != nil {
			return err
		}
		a.printf("🌙 已加入夜間佇列：%s（%s）", n.Objective, n.ID)
		a.printf("（HerdingCats 網頁/supervisor 開著時自動執行；電腦睡眠/關機會停在佇列，下次啟動續跑）")
		return nil
	case "start":
		note := strings.Join(pos[1:], " ")
		ow, _, err := a.startOffWork(note, nil, false) // CLI exits: queue only, web/supervisor dispatcher runs it
		if err != nil {
			return err
		}
		a.printf("🌙 已進入下班模式（%s）。夜間佇列會在 HerdingCats 執行中時繼續跑，明天先看 herdingcats morning。", ow.ID)
		return nil
	case "end":
		a.endOffWork()
		a.printf("☀️ 已結束下班模式")
		return nil
	default: // status
		a.mu.Lock()
		a.reconcileNightLocked()
		d := a.ensureDaily()
		if a.json {
			out := map[string]any{"offwork": d.OffWork, "night_queue": d.NightQueue}
			a.mu.Unlock()
			a.printJSON(out)
			return nil
		}
		if d.OffWork != nil && d.OffWork.Status == "active" {
			a.printf("🌙 下班模式中（自 %s）", d.OffWork.StartedAt.Format("01/02 15:04"))
		} else {
			a.printf("☀️ 目前不在下班模式（herdingcats offwork start 開始）")
		}
		for _, n := range d.NightQueue {
			a.printf("  [%s] %s", n.Status, n.Objective)
		}
		a.mu.Unlock()
		return nil
	}
}

func (a *app) cmdTray(args []string) error {
	if a.json {
		a.printJSON(a.trayPayload())
		return nil
	}
	t := a.trayPayload()
	a.printf("🐱 需要你：%v 件 · 進行中：%v · 夜間佇列：%v", t["needs_you"], t["running"], t["night_queued"])
	a.printf("小工具視窗：herdingcats open 後開 /widget?token=<連結裡的 token>（stdlib 無跨平台原生系統匣，這是誠實的 fallback）")
	return nil
}

func (a *app) cmdAutostart(args []string) error {
	sub := "status"
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "on", "off":
		p, err := a.setAutostart(sub == "on", "")
		if err != nil {
			return err
		}
		if sub == "on" {
			a.printf("✅ 已設定開機自動啟動：%s", p)
		} else {
			a.printf("✅ 已取消開機自動啟動（移除 %s）", p)
		}
		return nil
	default:
		p, _ := autostartPath()
		_, err := os.Stat(p)
		a.printf("開機自動啟動：%v（%s）", err == nil, p)
		return nil
	}
}
