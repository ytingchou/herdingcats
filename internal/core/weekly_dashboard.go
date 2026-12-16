package core

// Weekly report dashboard (v0.20.0): during onboarding the weekly
// reporter Bot asks whether to build a weekly-report dashboard Space
// from the user's Pi coding agent session logs. Weeks start on Sunday
// and are labelled W<year last digit><week number>, e.g. W651 for the
// Sunday-start week containing 2026-12-16. The Space lists the last
// four weeks by default; each week shows sessions, projects, tasks
// (user prompts) and highlights. Everything is read locally from
// ~/.pi/agent/sessions, redacted, and never leaves the machine.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// sundayWeekStart returns local midnight of the Sunday starting t's week.
func sundayWeekStart(t time.Time) time.Time {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return d.AddDate(0, 0, -int(d.Weekday()))
}

// weekLabel: W + last digit of the week's year + week number within
// that year, Sunday-start. The year is taken from the week's Saturday
// so the week containing Jan 1 belongs to the new year (W601), and
// 2026-12-16 (week of Sun 12-13) is W651.
func weekLabel(t time.Time) string {
	start := sundayWeekStart(t)
	sat := start.AddDate(0, 0, 6)
	year := sat.Year()
	jan1 := time.Date(year, 1, 1, 0, 0, 0, 0, sat.Location())
	firstSat := jan1.AddDate(0, 0, (6-int(jan1.Weekday())+7)%7)
	week := int(sat.Sub(firstSat).Hours()/(24*7)) + 1
	return fmt.Sprintf("W%d%02d", year%10, week)
}

type piSession struct {
	File     string
	Project  string
	Started  time.Time
	Prompts  []string // user messages (tasks), redacted + truncated
	Messages int
}

func piSessionsDir() string {
	if d := os.Getenv("HERDINGCATS_PI_SESSIONS"); d != "" {
		return d
	}
	return filepath.Join(piAgentDir(), "sessions")
}

// discoverPiSessions parses Pi session JSONL logs tolerantly: unknown
// entry shapes are skipped, never fatal. Honest empty when none exist.
func discoverPiSessions() ([]piSession, string) {
	dir := piSessionsDir()
	var files []string
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".jsonl") && len(files) < 2000 {
			files = append(files, path)
		}
		return nil
	})
	sort.Strings(files)
	var out []piSession
	for _, f := range files {
		if s, ok := parsePiSession(f); ok {
			out = append(out, s)
		}
	}
	return out, dir
}

func parsePiSession(path string) (piSession, bool) {
	fh, err := os.Open(path)
	if err != nil {
		return piSession{}, false
	}
	defer fh.Close()
	s := piSession{File: filepath.Base(path)}
	// Project from parent dir name like --Users-me-proj-- (Pi encoding).
	parent := filepath.Base(filepath.Dir(path))
	s.Project = strings.Trim(parent, "-")
	if parts := strings.Split(s.Project, "-"); len(parts) > 0 {
		s.Project = parts[len(parts)-1]
	}
	sc := bufio.NewScanner(fh)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		var e struct {
			Type      string          `json:"type"`
			Timestamp string          `json:"timestamp"`
			Cwd       string          `json:"cwd"`
			Message   json.RawMessage `json:"message"`
		}
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		if e.Cwd != "" {
			s.Project = filepath.Base(e.Cwd)
		}
		if s.Started.IsZero() && e.Timestamp != "" {
			if ts, err := time.Parse(time.RFC3339, e.Timestamp); err == nil {
				s.Started = ts.Local()
			}
		}
		if len(e.Message) == 0 {
			continue
		}
		var m struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		}
		if json.Unmarshal(e.Message, &m) != nil || m.Role == "" {
			continue
		}
		s.Messages++
		if m.Role == "user" {
			if txt := piContentText(m.Content); txt != "" && len(s.Prompts) < 50 {
				s.Prompts = append(s.Prompts, truncateRunes(Redact(strings.TrimSpace(txt)), 160))
			}
		}
	}
	if s.Started.IsZero() {
		if info, err := os.Stat(path); err == nil {
			s.Started = info.ModTime()
		} else {
			return piSession{}, false
		}
	}
	if s.Project == "" || s.Project == "sessions" {
		s.Project = "（未知專案）"
	}
	return s, true
}

func piContentText(raw json.RawMessage) string {
	var str string
	if json.Unmarshal(raw, &str) == nil {
		return str
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) == nil {
		var out []string
		for _, p := range parts {
			if p.Text != "" {
				out = append(out, p.Text)
			}
		}
		return strings.Join(out, " ")
	}
	return ""
}

type weekReport struct {
	Label      string   `json:"label"`
	Range      string   `json:"range"`
	Start      string   `json:"start"`
	Sessions   int      `json:"sessions"`
	Messages   int      `json:"messages"`
	Projects   []string `json:"projects"`
	Tasks      []string `json:"tasks"`
	Highlights []string `json:"highlights"`
}

// buildWeekReports returns the last n Sunday-start weeks (newest
// first), including empty weeks so the dashboard always shows 4.
func buildWeekReports(sessions []piSession, now time.Time, n int) []weekReport {
	cur := sundayWeekStart(now)
	var out []weekReport
	for i := 0; i < n; i++ {
		start := cur.AddDate(0, 0, -7*i)
		end := start.AddDate(0, 0, 7)
		rep := weekReport{
			Label: weekLabel(start), Start: start.Format("2006-01-02"),
			Range:    start.Format("01/02") + " – " + start.AddDate(0, 0, 6).Format("01/02"),
			Projects: []string{}, Tasks: []string{}, Highlights: []string{},
		}
		projSeen := map[string]bool{}
		for _, s := range sessions {
			if s.Started.Before(start) || !s.Started.Before(end) {
				continue
			}
			rep.Sessions++
			rep.Messages += s.Messages
			if !projSeen[s.Project] {
				projSeen[s.Project] = true
				rep.Projects = append(rep.Projects, s.Project)
			}
			rep.Tasks = append(rep.Tasks, s.Prompts...)
		}
		sort.Strings(rep.Projects)
		if len(rep.Tasks) > 30 {
			rep.Tasks = rep.Tasks[:30]
		}
		hl := rep.Tasks
		if len(hl) > 5 {
			hl = hl[:5]
		}
		rep.Highlights = append(rep.Highlights, hl...)
		out = append(out, rep)
	}
	return out
}

const weeklySpaceID = "weekly-report-dashboard"

func weeklySpaceHTML() string {
	return `<!doctype html><html lang="zh-Hant"><head><meta charset="utf-8">
<style>body{font-family:-apple-system,"PingFang TC","Microsoft JhengHei",sans-serif;margin:16px;color:#1d1d1f;background:#f5f5f7}
h1{font-size:20px}.card{background:#fff;border:1px solid #e5e5ea;border-radius:14px;padding:14px 16px;margin:10px 0;cursor:pointer}
.label{font-size:22px;font-weight:700}.range{color:#6e6e73}.meta{color:#6e6e73;font-size:13px;margin-top:4px}
.detail{display:none;margin-top:10px;font-size:14px;line-height:1.6}.card.open .detail{display:block}
.chip{display:inline-block;background:#eef2ff;border-radius:999px;padding:2px 10px;margin:2px;font-size:12px}
.empty{color:#6e6e73}</style></head><body>
<h1>📊 每週週報</h1><p class="meta">週日為一週開始 · 近四週 · 資料來自本機 Pi session log（已去敏，不外傳）</p>
<div id="list">載入中…</div>
<script>
function esc(s){return String(s==null?'':s).replace(/[&<>"']/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]})}
hc.space.list('weeks').then(function(rows){
 document.getElementById('list').innerHTML=rows.map(function(r,i){
  var tasks=[];try{tasks=JSON.parse(r.tasks||'[]')}catch(e){}
  var hl=[];try{hl=JSON.parse(r.highlights||'[]')}catch(e){}
  var proj=String(r.projects||'').split(',').filter(Boolean);
  return '<div class="card'+(i===0?' open':'')+'" onclick="this.classList.toggle(\'open\')">'
  +'<span class="label">'+esc(r.label)+'</span> <span class="range">'+esc(r.range)+'</span>'
  +'<div class="meta">'+esc(r.sessions)+' 個 session · '+esc(r.messages)+' 則訊息 · '+proj.length+' 個專案</div>'
  +'<div class="detail">'+(proj.length?proj.map(function(p){return '<span class="chip">'+esc(p)+'</span>'}).join(''):'<span class="empty">這週沒有 Pi session 紀錄</span>')
  +(hl.length?'<div><b>重點</b><ul>'+hl.map(function(t){return '<li>'+esc(t)+'</li>'}).join('')+'</ul></div>':'')
  +(tasks.length>hl.length?'<div><b>全部任務（'+tasks.length+'）</b><ul>'+tasks.map(function(t){return '<li>'+esc(t)+'</li>'}).join('')+'</ul></div>':'')
  +'</div></div>'}).join('')||'<p class="empty">尚無週報</p>';
}).catch(function(e){document.getElementById('list').textContent=e.message});
</script></body></html>`
}

// refreshWeeklyDashboard (re)builds the Space from current Pi logs.
// Caller holds a.mu (web) or is a single CLI process.
func (a *app) refreshWeeklyDashboard(now time.Time) (map[string]any, error) {
	sessions, dir := discoverPiSessions()
	reports := buildWeekReports(sessions, now, 4)
	rows := []map[string]any{}
	for _, r := range reports {
		tasks, _ := json.Marshal(r.Tasks)
		hl, _ := json.Marshal(r.Highlights)
		rows = append(rows, map[string]any{
			"label": r.Label, "range": r.Range, "start": r.Start,
			"sessions": r.Sessions, "messages": r.Messages,
			"projects": strings.Join(r.Projects, ","), "tasks": string(tasks),
			"highlights": string(hl),
		})
	}
	m := SpaceManifest{
		ID: weeklySpaceID, Name: "每週週報", Emoji: "📊", AuthorBot: "weekly-reporter",
		Description: "Pi session log 自動整理的近四週週報（週日開始，W651 格式）",
		Tables: []SpaceTable{{Name: "weeks", Label: "週報",
			Columns: []string{"label", "range", "start", "sessions", "messages", "projects", "tasks", "highlights"}}},
	}
	data := SpaceData{Tables: map[string][]map[string]any{"weeks": rows},
		KV: map[string]any{"updated_at": now.Format(time.RFC3339), "sessions_found": len(sessions)}}
	if _, problems := a.installSpace(m, weeklySpaceHTML(), &data, "weekly-dashboard"); len(problems) > 0 {
		return nil, fmt.Errorf("建立週報空間失敗：%s", strings.Join(problems, "；"))
	}
	st := a.onboardingState()
	st.WeeklyDashboardEnabled = true
	st.WeeklyDashboardAsked = true
	st.WeeklySpaceID = weeklySpaceID
	st.WeeklyUpdatedAt = now
	a.ensureWeeklySchedule(now)
	a.store.Audit("onboarding.weekly_dashboard", fmt.Sprintf("sessions=%d", len(sessions)))
	if err := a.store.Save(); err != nil {
		return nil, err
	}
	return map[string]any{
		"ok": true, "space_id": weeklySpaceID, "sessions_found": len(sessions),
		"sessions_dir": dir, "weeks": reports,
		"note": map[bool]string{true: "已建立週報空間，預設列出近四週，每週日自動更新。",
			false: "已建立週報空間，但還沒找到 Pi session log（" + dir + "）；之後用 Pi 工作，週報會自動長出來。"}[len(sessions) > 0],
	}, nil
}

// ensureWeeklySchedule adds a Sunday 09:00 refresh reminder schedule
// for the weekly reporter (idempotent).
func (a *app) ensureWeeklySchedule(now time.Time) {
	for _, s := range a.store.State.Schedules {
		if s.ID == "weekly-dashboard-refresh" {
			s.Enabled = true
			return
		}
	}
	a.store.State.Schedules = append(a.store.State.Schedules, &Schedule{
		ID: "weekly-dashboard-refresh", Name: "週報 dashboard 每週更新",
		Cron: "0 9 * * 0", Timezone: "Asia/Taipei", BotID: "weekly-reporter",
		Prompt:  "更新每週週報 dashboard（herdingcats onboarding weekly-dashboard refresh）",
		Enabled: true, CreatedAt: now,
	})
}

// maybeRefreshWeeklyDashboard auto-updates on open when stale (>1h),
// so a new Sunday week appears without manual action.
func (a *app) maybeRefreshWeeklyDashboard(now time.Time) {
	st := a.onboardingState()
	if st.WeeklyDashboardEnabled && now.Sub(st.WeeklyUpdatedAt) > time.Hour {
		a.refreshWeeklyDashboard(now)
	}
}

func (a *app) weeklyDashboardPayload() map[string]any {
	st := a.onboardingState()
	sessions, dir := discoverPiSessions()
	return map[string]any{
		"asked": st.WeeklyDashboardAsked, "enabled": st.WeeklyDashboardEnabled,
		"space_id": st.WeeklySpaceID, "sessions_found": len(sessions),
		"sessions_dir": dir, "current_label": weekLabel(time.Now()),
		"question": "📊 週報 Bot 問你：要我根據 Pi coding agent 的 session log，自動建立每週週報 dashboard 嗎？週日為一週開始（例如 " +
			weekLabel(time.Now()) + "），預設列出近四週，只讀本機紀錄並去敏。",
	}
}

func (a *app) answerWeeklyDashboard(enable bool, now time.Time) (map[string]any, error) {
	st := a.onboardingState()
	st.WeeklyDashboardAsked = true
	if !enable {
		st.WeeklyDashboardEnabled = false
		if err := a.store.Save(); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "enabled": false,
			"message": "好，先不建立。之後想開隨時說「建立週報 dashboard」或執行 herdingcats onboarding weekly-dashboard。"}, nil
	}
	return a.refreshWeeklyDashboard(now)
}
