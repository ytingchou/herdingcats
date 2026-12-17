package core

// Bot home page （首頁四區）: one screen that answers "what needs me, what's
// running, what's waiting, what's planned" — aggregated from inbox, jobs,
// tasks, memory candidates, suggestions, schedules, triggers and patrols.
// The web UI polls /api/home every 5s; CLI `home`/`status` print the same
// four zones as text. Inline actions reuse existing APIs (inbox, jobs,
// growth) plus /api/home/action for task cancel/retry.

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

type HomeCard struct {
	Kind       string    `json:"kind"` // inbox|stuck|candidate|suggestion|job|task|schedule|trigger|patrol
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Body       string    `json:"body,omitempty"`
	BotID      string    `json:"bot_id,omitempty"`
	BotName    string    `json:"bot_name,omitempty"`
	Emoji      string    `json:"emoji,omitempty"`
	Color      string    `json:"color,omitempty"`
	Status     string    `json:"status,omitempty"`
	StatusZh   string    `json:"status_zh,omitempty"`
	TaskID     string    `json:"task_id,omitempty"`
	JobID      string    `json:"job_id,omitempty"`
	Progress   string    `json:"progress,omitempty"`
	NextRun    time.Time `json:"next_run,omitempty"`
	NextRunZh  string    `json:"next_run_zh,omitempty"`
	Enabled    bool      `json:"enabled,omitempty"`
	Severity   string    `json:"severity,omitempty"` // blocking (needs-you cards only)
	Actions    []string  `json:"actions,omitempty"` // approve|reject|answer|view|cancel|retry|open-bot|dismiss|snooze
	UpdatedAt  time.Time `json:"updated_at,omitempty"`
	ElapsedSec int       `json:"elapsed_seconds,omitempty"`
}

type HomeBot struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Emoji   string `json:"emoji"`
	Color   string `json:"color"`
	Tone    string `json:"tone,omitempty"`
	State   string `json:"state"` // busy|idle|needs-you
	StateZh string `json:"state_zh"`
	Detail  string `json:"detail,omitempty"`
	// Office click-card data (honest: unknown stays empty/-1, never faked).
	TaskTitle     string `json:"task_title,omitempty"` // current running task snippet
	Model         string `json:"model,omitempty"`      // bot/task model if known, "" = unknown
	ContextPct    int    `json:"context_pct"`          // -1 = no session yet (unknown)
	ContextKnown  bool   `json:"context_known"`
	NeedsID       string `json:"needs_id,omitempty"`   // needs-you card id for this bot
	NeedsKind     string `json:"needs_kind,omitempty"` // inbox|candidate
	NeedsTitle    string `json:"needs_title,omitempty"`
	NeedsBody     string `json:"needs_body,omitempty"`
	HelperFor     string `json:"helper_for,omitempty"` // parent bot id when running a delegated child task
	HelperForName string `json:"helper_for_name,omitempty"`
}

type HomeData struct {
	NeedsYou       []HomeCard      `json:"needs_you"`           // 🔔 需要你決定
	Running        []HomeCard      `json:"running"`             // ▶️ 進行中
	Waiting        []HomeCard      `json:"waiting"`             // ⏳ 等待中
	Planned        []HomeCard      `json:"planned"`             // 🗓️ 已規劃
	Counts         map[string]int  `json:"counts"`              // true totals, even when a zone is capped
	Truncated      map[string]bool `json:"truncated,omitempty"` // zone -> cards capped at homeCardCap
	Suggestions    []HomeCard      `json:"suggestions"`         // 🌅 今日建議 (also in needs-you? no: separate)
	RecentDone     []HomeCard      `json:"recent_done"`
	Bots           []HomeBot       `json:"bots"`
	Meeting        []string        `json:"meeting,omitempty"` // bot ids at the meeting table (active meeting, else team run)
	MeetingGoal    string          `json:"meeting_goal,omitempty"`
	MeetingID      string          `json:"meeting_id,omitempty"` // autonomous meeting id, when one is live
	MeetingSpeaker string          `json:"meeting_speaker,omitempty"`
	MeetingSpeech  string          `json:"meeting_speech,omitempty"` // latest speech snippet for the office bubble
	MeetingPhase   string          `json:"meeting_phase,omitempty"`
	DeskOrder      []string        `json:"desk_order,omitempty"` // office seat order (bot ids)
	Project        string          `json:"project,omitempty"`
	ProjectID      string          `json:"project_id,omitempty"`
	Health         map[string]any  `json:"health"`
	GeneratedAt    time.Time       `json:"generated_at"`
}

// homeCardCap bounds each home zone in the 5s poll payload. Counts keep
// the true totals and Truncated flags capped zones, so the UI badge
// stays honest while a runaway queue can't bloat every poll.
const homeCardCap = 50

func capCards(cards []HomeCard) []HomeCard {
	if len(cards) > homeCardCap {
		return cards[:homeCardCap]
	}
	return cards
}

func nextRunZh(t time.Time, enabled bool) string {
	if !enabled {
		return "已停用（啟用後才跑）"
	}
	if t.IsZero() {
		return "下次時間未定"
	}
	loc, _ := LoadTZ("Asia/Taipei")
	if loc != nil {
		t = t.In(loc)
	}
	return "下次：" + t.Format("01/02 15:04")
}

// buildHome aggregates the four zones. Caller holds a.mu (or single-threaded
// CLI). lookAround is NOT called here (it writes suggestions + scans git);
// 今日建議 shows already-known open suggestions — the briefing endpoint
// refreshes them. This keeps 5s polling cheap and side-effect-light.
func (a *app) buildHome() *HomeData {
	a.syncInbox()
	bots, _ := LoadBots(a.store.Home)
	botByID := map[string]*Bot{}
	for _, b := range bots {
		botByID[b.ID] = b
	}
	card := func(c HomeCard) HomeCard {
		if b := botByID[c.BotID]; b != nil {
			c.BotName = b.Name
			c.Emoji = botEmojiFor(b)
			c.Color = botColorFor(b)
		} else if c.Emoji == "" {
			c.Emoji = "🤖"
			c.Color = "#ffe3cc"
		}
		return c
	}
	h := &HomeData{GeneratedAt: time.Now(), Counts: map[string]int{}}
	needsBot := map[string]bool{}
	busyBot := map[string]string{}

	// 🔔 需要你決定： unified definition (open inbox + pending memory
	// candidates) shared with the inbox page, badge and health — see
	// needs_you.go. Suggestions live in their own 今日建議 strip.
	h.NeedsYou = a.needsYouCards(card)
	for _, c := range h.NeedsYou {
		if c.BotID != "" {
			needsBot[c.BotID] = true
		}
	}

	// ▶️ 進行中： running jobs first (live progress), then running tasks
	// without a job. ⏳ 等待中： queued/waiting/blocked tasks + interrupted jobs.
	jobTaskIDs := map[string]bool{}
	for _, j := range a.store.State.Jobs {
		switch j.Status {
		case "running":
			jobTaskIDs[j.TaskID] = true
			h.Running = append(h.Running, card(HomeCard{
				Kind: "job", ID: j.ID, JobID: j.ID, TaskID: j.TaskID,
				Title: truncateRunes(j.Objective, 60), BotID: j.BotID,
				Status: j.Status, StatusZh: "工作中", Progress: j.LastProgress,
				Actions: []string{"view", "cancel"}, UpdatedAt: j.UpdatedAt,
				ElapsedSec: int(time.Since(j.StartedAt).Seconds()),
			}))
			busyBot[j.BotID] = truncateRunes(j.Objective, 40)
		case "interrupted", "error":
			h.Waiting = append(h.Waiting, card(HomeCard{
				Kind: "job", ID: j.ID, JobID: j.ID, TaskID: j.TaskID,
				Title: truncateRunes(j.Objective, 60), BotID: j.BotID,
				Body: j.Error, Status: j.Status,
				StatusZh: map[string]string{"interrupted": "被中斷", "error": "出錯了"}[j.Status],
				Actions:  []string{"view", "retry"}, UpdatedAt: j.UpdatedAt,
			}))
		}
	}
	for _, t := range a.store.State.Tasks {
		switch t.Status {
		case "Running", "Verifying":
			if jobTaskIDs[t.ID] {
				continue
			}
			h.Running = append(h.Running, card(HomeCard{
				Kind: "task", ID: t.ID, TaskID: t.ID, Title: truncateRunes(t.Objective, 60),
				BotID: t.BotID, Status: t.Status, StatusZh: statusZh(t.Status),
				Actions: []string{"view", "cancel"}, UpdatedAt: t.UpdatedAt,
			}))
			busyBot[t.BotID] = truncateRunes(t.Objective, 40)
		case "Queued", "Ready", "Paused", "WaitingForDependency", "WaitingForAgent":
			h.Waiting = append(h.Waiting, card(HomeCard{
				Kind: "task", ID: t.ID, TaskID: t.ID, Title: truncateRunes(t.Objective, 60),
				BotID: t.BotID, Status: t.Status, StatusZh: waitingZh(t.Status),
				Actions: []string{"view", "cancel"}, UpdatedAt: t.UpdatedAt,
			}))
		case "WaitingForHuman":
			// Already in 🔔 via inbox sync; also list under ⏳ only if no
			// open inbox item points at it (avoid double cards).
			found := false
			for _, c := range h.NeedsYou {
				if c.TaskID == t.ID {
					found = true
				}
			}
			if !found {
				h.Waiting = append(h.Waiting, card(HomeCard{
					Kind: "task", ID: t.ID, TaskID: t.ID, Title: truncateRunes(t.Objective, 60),
					BotID: t.BotID, Status: t.Status, StatusZh: "等你核准",
					Actions: []string{"view"}, UpdatedAt: t.UpdatedAt,
				}))
			}
		case "Failed":
			// Failed tasks surface in 🔔 via inbox; keep a retry card in
			// ⏳ only when inbox item already resolved.
			found := false
			for _, c := range h.NeedsYou {
				if c.TaskID == t.ID {
					found = true
				}
			}
			if !found {
				h.Waiting = append(h.Waiting, card(HomeCard{
					Kind: "task", ID: t.ID, TaskID: t.ID, Title: truncateRunes(t.Objective, 60),
					BotID: t.BotID, Body: truncate(t.Error, 200), Status: t.Status,
					StatusZh: "失敗，可重試", Actions: []string{"view", "retry"}, UpdatedAt: t.UpdatedAt,
				}))
			}
		}
	}
	sort.SliceStable(h.Waiting, func(i, j int) bool { return h.Waiting[i].UpdatedAt.After(h.Waiting[j].UpdatedAt) })

	// 🗓️ 已規劃： schedules + triggers + patrols (enabled first, by
	// next run). Legacy schedules/patrols already migrated to a
	// trigger (sched-<id>/patrol-<id>) are skipped — migration
	// disables the legacy copy, and listing both double-counts one
	// automation. Unmigrated legacy entries still show.
	migrated := map[string]bool{}
	for _, tr := range a.store.State.Triggers {
		migrated[tr.ID] = true
	}
	for _, s := range a.store.State.Schedules {
		if migrated["sched-"+s.ID] {
			continue
		}
		h.Planned = append(h.Planned, card(HomeCard{
			Kind: "schedule", ID: s.ID, Title: s.Name, Body: truncateRunes(s.Prompt, 80),
			BotID: s.BotID, Status: s.Cron, Enabled: s.Enabled,
			NextRun: s.NextRun, NextRunZh: nextRunZh(s.NextRun, s.Enabled),
			Actions: []string{"open-bot"}, UpdatedAt: s.CreatedAt,
		}))
	}
	for _, tr := range a.store.State.Triggers {
		h.Planned = append(h.Planned, card(HomeCard{
			Kind: "trigger", ID: tr.ID, Title: tr.Name,
			Body:  firstNonEmpty(tr.LastError, truncateRunes(tr.Prompt, 80)),
			BotID: tr.BotID, Status: tr.Type, Enabled: tr.Enabled,
			NextRun: tr.NextRun, NextRunZh: triggerNextZh(tr),
			Actions: []string{"open-bot"}, UpdatedAt: tr.CreatedAt,
		}))
	}
	for _, p := range a.store.State.Patrols {
		if migrated["patrol-"+p.ID] {
			continue
		}
		h.Planned = append(h.Planned, card(HomeCard{
			Kind: "patrol", ID: p.ID, Title: p.Name, Body: "巡邏：" + p.Check,
			BotID: p.BotID, Status: p.Check, Enabled: p.Enabled,
			NextRun: p.NextRun, NextRunZh: nextRunZh(p.NextRun, p.Enabled),
			Actions: []string{"open-bot"}, UpdatedAt: p.CreatedAt,
		}))
	}
	sort.SliceStable(h.Planned, func(i, j int) bool {
		if h.Planned[i].Enabled != h.Planned[j].Enabled {
			return h.Planned[i].Enabled
		}
		return h.Planned[i].NextRun.Before(h.Planned[j].NextRun)
	})

	// 🌅 今日建議 (open suggestions, priority order, top 5)
	var sugg []*Suggestion
	for _, s := range a.store.State.Suggestions {
		if s.Status == "open" {
			sugg = append(sugg, s)
		}
	}
	sort.SliceStable(sugg, func(i, j int) bool { return sugg[i].Priority > sugg[j].Priority })
	for _, s := range sugg {
		if len(h.Suggestions) >= 5 {
			break
		}
		h.Suggestions = append(h.Suggestions, card(HomeCard{
			Kind: "suggestion", ID: s.ID, Title: s.Title, Body: s.Why,
			BotID: s.BotID, Status: s.Kind, StatusZh: "今日建議",
			Actions: []string{"approve", "snooze", "dismiss"}, UpdatedAt: s.CreatedAt,
		}))
	}

	// Recent completions (newest 5 completed tasks)
	var done []*Task
	for _, t := range a.store.State.Tasks {
		if t.Status == "Completed" {
			done = append(done, t)
		}
	}
	sort.SliceStable(done, func(i, j int) bool { return done[i].UpdatedAt.After(done[j].UpdatedAt) })
	for _, t := range done {
		if len(h.RecentDone) >= 5 {
			break
		}
		h.RecentDone = append(h.RecentDone, card(HomeCard{
			Kind: "task", ID: t.ID, TaskID: t.ID, Title: truncateRunes(t.Objective, 60),
			BotID: t.BotID, Status: t.Status, StatusZh: "完成",
			Actions: []string{"view", "open-bot"}, UpdatedAt: t.UpdatedAt,
		}))
	}

	// Bot roster strip + office card data.
	// Office desks: only known Bots, deduped, never more desks than
	// Bots — a stale/corrupt desk_order can't spawn ghost desks.
	// (Visual overflow with many real Bots is a web_ui layout concern.)
	h.DeskOrder = []string{}
	seenDesk := map[string]bool{}
	for _, id := range a.store.State.DeskOrder {
		if botByID[id] != nil && !seenDesk[id] && len(h.DeskOrder) < len(bots) {
			seenDesk[id] = true
			h.DeskOrder = append(h.DeskOrder, id)
		}
	}
	needsCardByBot := map[string]HomeCard{}
	for _, c := range h.NeedsYou {
		if c.BotID != "" {
			if _, ok := needsCardByBot[c.BotID]; !ok {
				needsCardByBot[c.BotID] = c
			}
		}
	}
	// Delegated helpers: a running child task (ParentID set) stands by the
	// parent task's Bot desk in the office. Real delegation data only.
	taskByID := map[string]*Task{}
	for _, t := range a.store.State.Tasks {
		taskByID[t.ID] = t
	}
	helperFor := map[string]string{}
	taskModel := map[string]string{}
	for _, t := range a.store.State.Tasks {
		if t.Status != "Running" && t.Status != "Verifying" && t.Status != "WaitingForHuman" {
			continue
		}
		if t.Model != "" {
			taskModel[t.BotID] = t.Model
		}
		if t.ParentID != "" {
			if parent := taskByID[t.ParentID]; parent != nil && parent.BotID != "" && parent.BotID != t.BotID {
				helperFor[t.BotID] = parent.BotID
			}
		}
	}
	// Context % from an existing session only — never create one for a card.
	ctxPct := map[string]int{}
	for _, sess := range a.store.State.Sessions {
		if sess.Status == "active" && sess.WindowTokens > 0 {
			ctxPct[sess.BotID] = sessionPct(sess)
		}
	}
	for _, b := range bots {
		hb := HomeBot{ID: b.ID, Name: b.Name, Emoji: botEmojiFor(b), Color: botColorFor(b),
			Tone: b.Tone, State: "idle", StateZh: "閒置", ContextPct: -1,
			Model: firstNonEmpty(taskModel[b.ID], knownModelName(b.Model))}
		if detail, busy := busyBot[b.ID]; busy {
			hb.State, hb.StateZh, hb.Detail, hb.TaskTitle = "busy", "忙碌中", detail, detail
		}
		if needsBot[b.ID] {
			hb.State, hb.StateZh = "needs-you", "需要你"
		}
		if c, ok := needsCardByBot[b.ID]; ok {
			hb.NeedsID, hb.NeedsKind = c.ID, c.Kind
			hb.NeedsTitle, hb.NeedsBody = c.Title, c.Body
		}
		if pct, ok := ctxPct[b.ID]; ok {
			hb.ContextPct, hb.ContextKnown = pct, true
		}
		if parentID, ok := helperFor[b.ID]; ok {
			hb.HelperFor = parentID
			if pb := botByID[parentID]; pb != nil {
				hb.HelperForName = pb.Name
			}
		}
		if botEnabled(a.store.State, b.ID) {
			h.Bots = append(h.Bots, hb)
		}
	}

	// Office mod: a live autonomous meeting sits at the meeting table
	// (participants + chair, current speaker bubble); else team run.
	for _, m := range a.store.State.Meetings {
		if m.Status == "running" {
			h.Meeting = append([]string{m.Chair}, m.Participants...)
			h.MeetingGoal = truncateRunes(m.Topic, 60)
			h.MeetingID = m.ID
			h.MeetingSpeaker = m.CurrentSpeaker
			h.MeetingPhase = meetingPhaseZh(m.Phase)
			if len(m.Speeches) > 0 {
				last := m.Speeches[len(m.Speeches)-1]
				if h.MeetingSpeaker == "" {
					h.MeetingSpeaker = last.BotID
				}
				h.MeetingSpeech = truncateRunes(strings.ReplaceAll(last.Text, "\n", " "), 90)
			}
			break
		}
	}
	if len(h.Meeting) == 0 {
		for _, run := range a.store.State.TeamRuns {
			if run.Status == "running" || run.Status == "needs-you" || run.Status == "paused" {
				h.Meeting = append(h.Meeting, run.Members...)
				h.MeetingGoal = truncateRunes(run.Goal, 60)
				break
			}
		}
	}
	if len(h.Meeting) > 0 {
		seen := map[string]bool{}
		meeting := h.Meeting[:0]
		for _, id := range h.Meeting {
			if botByID[id] != nil && !seen[id] {
				seen[id] = true
				meeting = append(meeting, id)
			}
		}
		h.Meeting = meeting
	}
	if p := a.currentProject(); p != nil {
		h.Project, h.ProjectID = p.Name, p.ID
	}
	failed := 0
	for _, t := range a.store.State.Tasks {
		if t.Status == "Failed" {
			failed++
		}
	}
	// Shared TTL capability cache (same probe as /api/health, at most
	// one per TTL process-wide; stale-while-revalidate so buildHome
	// under a.mu never execs pi/herdr). See perf_web.go.
	caps := sharedCapabilities()
	st := a.piStatusCached(caps, a.aiConfigured(), a.aiSource())
	demo := st.Demo
	banner := homeBanner(demo, a.aiSource(), len(h.NeedsYou))
	if demo && len(h.NeedsYou) == 0 && st.Reason != "" {
		banner = "ℹ️ " + st.Reason
		if st.FixLabel != "" {
			banner += "（" + st.FixLabel + "）"
		}
	} else if !demo && st.ReasonCode != "" && len(h.NeedsYou) == 0 {
		banner = "⚠️ " + st.Reason
	}
	h.Health = map[string]any{
		"ok": len(h.NeedsYou) == 0 && failed == 0, "failed": failed,
		"pi": caps.pi, "herdr": caps.herdr,
		"pi_status": st, "pi_path": st.Path, "pi_source": st.Source,
		"pi_searched_paths": st.SearchedPaths,
		"ai_source":         a.aiSource(), "ai_configured": a.aiConfigured(), "demo": demo,
		"demo_reason_code": st.ReasonCode, "demo_reason": st.Reason,
		"demo_fix_action": st.FixAction, "demo_fix_label": st.FixLabel,
		"bots": len(bots), "banner": banner,
		"quick_actions": quickActions(), "default_bot": "assistant",
	}
	h.Counts = map[string]int{
		"needs_you": len(h.NeedsYou), "running": len(h.Running),
		"waiting": len(h.Waiting), "planned": len(h.Planned),
		"suggestions": len(sugg), "recent_done": len(h.RecentDone), "bots": len(bots),
	}
	h.Truncated = map[string]bool{}
	for zone, cards := range map[string][]HomeCard{
		"needs_you": h.NeedsYou, "running": h.Running,
		"waiting": h.Waiting, "planned": h.Planned,
	} {
		if len(cards) > homeCardCap {
			h.Truncated[zone] = true
		}
	}
	if len(h.Truncated) == 0 {
		h.Truncated = nil
	}
	h.NeedsYou = capCards(h.NeedsYou)
	h.Running = capCards(h.Running)
	h.Waiting = capCards(h.Waiting)
	h.Planned = capCards(h.Planned)
	// nil slices -> empty arrays in JSON
	if h.NeedsYou == nil {
		h.NeedsYou = []HomeCard{}
	}
	if h.Running == nil {
		h.Running = []HomeCard{}
	}
	if h.Waiting == nil {
		h.Waiting = []HomeCard{}
	}
	if h.Planned == nil {
		h.Planned = []HomeCard{}
	}
	if h.Suggestions == nil {
		h.Suggestions = []HomeCard{}
	}
	if h.RecentDone == nil {
		h.RecentDone = []HomeCard{}
	}
	if h.Bots == nil {
		h.Bots = []HomeBot{}
	}
	return h
}

func homeBanner(demo bool, source string, needs int) string {
	if needs > 0 {
		return fmt.Sprintf("🔔 有 %d 件事需要你決定", needs)
	}
	if demo {
		return "ℹ️ 練習模式（DEMO）：Bot 會示範流程，還不會真的改檔案。到「設定」連上 AI 就能啟用真的 Bot。"
	}
	switch source {
	case "existing-pi":
		return "✅ 已連上你現有的 Pi 設定，Bot 團隊待命中"
	case "litellm":
		return "✅ 已連上公司 AI（LiteLLM），Bot 團隊待命中"
	}
	return "✅ Bot 團隊待命中"
}

func inboxKindZh(kind string) string {
	switch kind {
	case "approval":
		return "等你核准"
	case "question":
		return "Bot 在問你"
	case "stuck":
		return "可能卡住了"
	case "failed":
		return "任務失敗"
	case "budget":
		return "預算守門"
	case "blocked":
		return "被擋住了"
	case "meeting-proposal":
		return "Bot 提議開會"
	case "meeting-escalation":
		return "會議需要你決定"
	case "meeting-action":
		return "會議高風險行動"
	}
	return kind
}

func inboxTitleZh(it *InboxItem) string {
	// Stored titles are partly English (legacy); prefix kind in zh-TW.
	return inboxKindZh(it.Kind) + "：" + truncateRunes(it.Title, 60)
}

func waitingZh(status string) string {
	switch status {
	case "Queued", "Ready":
		return "排隊中"
	case "Paused":
		return "已暫停"
	case "WaitingForDependency":
		return "等其他任務"
	case "WaitingForAgent":
		return "等其他 Bot"
	}
	return statusZh(status)
}

func triggerNextZh(tr *Trigger) string {
	if !tr.Enabled {
		return "已停用（啟用後才跑）"
	}
	if tr.Type == "schedule" && !tr.NextRun.IsZero() {
		return nextRunZh(tr.NextRun, true)
	}
	return "條件發生就跑（" + tr.Type + "）"
}

// ---------- Web API ----------

func (ws *webServer) homeAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	rest := strings.Trim(strings.TrimPrefix(path, "home"), "/")
	switch {
	case rest == "" && r.Method == "GET":
		a.mu.Lock()
		h := a.buildHome()
		a.mu.Unlock()
		// Conditional poll: hash a copy without volatile fields so an
		// unchanged home answers 304 instead of the full payload.
		hashCopy := *h
		hashCopy.GeneratedAt = time.Time{}
		zeroElapsed := func(cards []HomeCard) []HomeCard {
			if cards == nil {
				return nil
			}
			out := make([]HomeCard, len(cards))
			copy(out, cards)
			for i := range out {
				out[i].ElapsedSec = 0
			}
			return out
		}
		hashCopy.NeedsYou = zeroElapsed(h.NeedsYou)
		hashCopy.Running = zeroElapsed(h.Running)
		hashCopy.Waiting = zeroElapsed(h.Waiting)
		hashCopy.Planned = zeroElapsed(h.Planned)
		writeJSONETag(w, r, h, &hashCopy)
	case rest == "action" && r.Method == "POST":
		// Inline card actions that don't already have an endpoint:
		// task cancel / retry. Inbox, candidate, suggestion and job
		// actions reuse /api/inbox, /api/growth/*, /api/jobs/*/action.
		var body struct {
			Kind   string `json:"kind"` // task|job
			ID     string `json:"id"`
			Action string `json:"action"` // cancel|retry
		}
		decodeBody(r, &body)
		if body.Kind == "job" {
			next, err := a.jobAction(body.ID, body.Action, "", "")
			if err != nil {
				writeJSON(w, 400, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "job": a.jobView(next)})
			return
		}
		a.mu.Lock()
		t := a.store.FindTask(body.ID)
		if t == nil {
			a.mu.Unlock()
			writeJSON(w, 404, map[string]any{"error": "找不到這個任務"})
			return
		}
		switch body.Action {
		case "cancel":
			if err := a.store.Transition(t, "Cancelled"); err != nil {
				a.mu.Unlock()
				writeJSON(w, 400, map[string]any{"error": "這個任務現在不能取消（" + statusZh(t.Status) + "）"})
				return
			}
			a.store.Audit("task.cancel.home", t.ID)
			a.store.Save()
			a.mu.Unlock()
			writeJSON(w, 200, map[string]any{"ok": true, "message": "已取消這個任務"})
		case "retry":
			if t.Status != "Failed" && t.Status != "Cancelled" {
				a.mu.Unlock()
				writeJSON(w, 400, map[string]any{"error": "只有失敗或已取消的任務能重試"})
				return
			}
			bot, err := FindBot(a.store.Home, t.BotID)
			if err != nil {
				a.mu.Unlock()
				writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
				return
			}
			objective, groupID := t.Objective, t.GroupID
			a.mu.Unlock()
			job, err := a.startJob(bot, objective, groupID, bot.Name,
				execOptions{source: "home-retry", route: "cheap-first", useCurrentProject: true}, "")
			if err != nil {
				writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "job": a.jobView(job), "message": "🔁 已重新派工"})
		default:
			a.mu.Unlock()
			writeJSON(w, 400, map[string]any{"error": "不認識的動作：" + body.Action})
		}
	default:
		writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
	}
}

// ---------- CLI: home / status four zones ----------

func (a *app) printHomeZones(h *HomeData) {
	zone := func(title, empty string, cards []HomeCard, total int) {
		a.printf("")
		if total > len(cards) {
			a.printf("%s（%d，顯示前 %d）", title, total, len(cards))
		} else {
			a.printf("%s（%d）", title, len(cards))
		}
		if len(cards) == 0 {
			a.printf("  %s", empty)
			return
		}
		for _, c := range cards {
			line := fmt.Sprintf("  %s %s", c.Emoji, c.Title)
			if c.BotName != "" {
				line += " — " + c.BotName
			}
			if c.StatusZh != "" {
				line += " [" + c.StatusZh + "]"
			}
			if c.Progress != "" {
				line += " " + c.Progress
			}
			if c.NextRunZh != "" {
				line += " · " + c.NextRunZh
			}
			a.printf("%s", line)
		}
	}
	if banner, _ := h.Health["banner"].(string); banner != "" {
		a.printf("%s", banner)
	}
	if h.Project != "" {
		a.printf("📁 目前專案：%s", h.Project)
	}
	zone("🔔 需要你決定", "✅ 沒有需要你決定的事，安心。", h.NeedsYou, h.Counts["needs_you"])
	zone("▶️ 進行中", "目前沒有 Bot 在忙。派工：herdingcats ask \"你想做的事\"", h.Running, h.Counts["running"])
	zone("⏳ 等待中", "沒有排隊或卡住的任務。", h.Waiting, h.Counts["waiting"])
	zone("🗓️ 已規劃", "還沒有排程/巡邏/觸發器。建立 Bot 時可以一起規劃（預設停用）。", h.Planned, h.Counts["planned"])
	if len(h.Suggestions) > 0 {
		zone("🌅 今日建議", "", h.Suggestions, len(h.Suggestions))
	}
	if len(h.RecentDone) > 0 {
		zone("✅ 最近完成", "", h.RecentDone, len(h.RecentDone))
	}
	a.printf("")
	var roster []string
	for _, b := range h.Bots {
		roster = append(roster, fmt.Sprintf("%s %s（%s）", b.Emoji, b.Name, b.StateZh))
	}
	a.printf("Bot 團隊：%s", strings.Join(roster, "、"))
	a.printf("建立新 Bot：herdingcats bot new \"用中文描述工作\"　·　網頁首頁：herdingcats open")
}

// cmdHomeDashboard is `herdingcats home`: the four-zone text dashboard.
// (Bare `herdingcats` keeps the friendly interactive home screen.)
func (a *app) cmdHomeDashboard() error {
	a.ensureDefaults()
	h := a.buildHome()
	if a.json {
		a.printJSON(h)
		return nil
	}
	a.printf("🐱 HerdingCats 首頁")
	a.printHomeZones(h)
	return nil
}

// knownModelName: bot.yaml "inherit" means "use the configured default" —
// not a model name, so the office card shows it as unknown instead.
func knownModelName(m string) string {
	if m == "inherit" {
		return ""
	}
	return m
}
