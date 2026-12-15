package core

// Team collaboration: group chat room with a shared task board and
// parallel division of labor. A coordinator decomposes the goal into a
// dependency DAG (rule-based planner; honest about not being an LLM plan),
// independent tasks run in parallel (bounded), dependent tasks wait for
// handoffs (summary + artifacts + evidence on the board, not endless
// bot-to-bot chat). Safety rails: max rounds, fan-out cap, duplicate-work
// detection, file-conflict serialization + per-task worktree isolation,
// per-run token budget with pre-confirmation, pause/resume/cancel,
// @bot interjection, reassignment, synthesis into the inbox.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type TeamTask struct {
	ID         string    `json:"id"` // t1, t2, ... within the run
	Title      string    `json:"title"`
	BotID      string    `json:"bot_id"`
	DependsOn  []string  `json:"depends_on,omitempty"`
	Status     string    `json:"status"` // todo|running|waiting|done|failed|needs-you|cancelled|skipped
	Objective  string    `json:"objective"`
	Notes      []string  `json:"notes,omitempty"` // user interjections applied to this task
	Files      []string  `json:"files,omitempty"` // declared files (conflict serialization)
	TaskID     string    `json:"task_id,omitempty"`
	Summary    string    `json:"summary,omitempty"`
	Artifacts  []string  `json:"artifacts,omitempty"`
	Evidence   []string  `json:"evidence,omitempty"`
	Changed    []string  `json:"changed_files,omitempty"` // worktree diff files, when known
	Attempts   int       `json:"attempts,omitempty"`
	StartedAt  time.Time `json:"started_at,omitempty"`
	FinishedAt time.Time `json:"finished_at,omitempty"`
}

type TeamMessage struct {
	Seq    int64     `json:"seq"`
	From   string    `json:"from"` // user | bot id | system
	To     string    `json:"to,omitempty"`
	Kind   string    `json:"kind"` // user|bot|system|handoff|constraint|progress|summary
	Text   string    `json:"text"`
	TaskID string    `json:"task_id,omitempty"` // team task id
	At     time.Time `json:"at"`
}

type TeamRun struct {
	ID           string        `json:"id"`
	Goal         string        `json:"goal"`
	GroupID      string        `json:"group_id,omitempty"`
	Coordinator  string        `json:"coordinator"`
	Members      []string      `json:"members"`
	Status       string        `json:"status"` // running|paused|needs-you|completed|failed|cancelled
	Parallel     int           `json:"parallel"`
	BudgetTokens int64         `json:"budget_tokens,omitempty"`
	UsedTokens   int64         `json:"used_tokens,omitempty"`
	BudgetNote   string        `json:"budget_note,omitempty"`
	MaxRounds    int           `json:"max_rounds"`
	Round        int           `json:"round,omitempty"`
	Constraints  []string      `json:"constraints,omitempty"`
	Warnings     []string      `json:"warnings,omitempty"`
	Tasks        []*TeamTask   `json:"tasks"`
	Messages     []TeamMessage `json:"messages,omitempty"`
	Summary      string        `json:"summary,omitempty"`
	Demo         bool          `json:"demo,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	FinishedAt   time.Time     `json:"finished_at,omitempty"`
}

type TeamEvent struct {
	Seq    int64        `json:"seq"`
	RunID  string       `json:"run_id"`
	Type   string       `json:"type"` // message|board|done|heartbeat
	Msg    *TeamMessage `json:"message,omitempty"`
	Status string       `json:"status,omitempty"`
	At     time.Time    `json:"at"`
}

type teamOptions struct {
	parallel    int
	budget      int64
	maxRounds   int
	forceDemo   bool
	startPaused bool
}

type teamRuntime struct {
	mu              sync.Mutex
	paused          bool
	cancelled       bool
	budgetConfirmed bool
	controls        map[string]*jobControl // team task id -> control
	subs            map[chan TeamEvent]bool
	events          []TeamEvent
	seq             int64
	done            chan struct{}
}

const (
	teamMaxTasks    = 12 // fan-out cap
	teamMaxMembers  = 12
	teamMaxParallel = 8
)

func (a *app) teamRT(id string) *teamRuntime {
	a.teamMu.Lock()
	defer a.teamMu.Unlock()
	if a.teamRTs == nil {
		return nil
	}
	return a.teamRTs[id]
}

func (a *app) findTeamRun(id string) *TeamRun {
	for _, r := range a.store.State.TeamRuns {
		if r.ID == id {
			return r
		}
	}
	return nil
}

// ---------- planner ----------

func botKind(b *Bot) string {
	s := strings.ToLower(b.ID + " " + b.Role + " " + strings.Join(b.Tags, " "))
	switch {
	case strings.Contains(s, "architect"):
		return "architect"
	case strings.Contains(s, "uiux") || strings.Contains(s, "ui/ux") || strings.Contains(s, "designer"):
		return "design"
	case strings.Contains(s, "frontend"):
		return "frontend"
	case strings.Contains(s, "airflow"):
		return "airflow"
	case strings.Contains(s, "java"):
		return "java"
	case strings.Contains(s, "python"):
		return "python"
	case strings.Contains(s, "verification") || strings.Contains(s, "qa"):
		return "verify"
	case strings.Contains(s, "reviewer") || strings.Contains(s, "review"):
		return "review"
	case strings.Contains(s, "jira") || strings.Contains(s, "pm") || strings.Contains(s, "project"):
		return "pm"
	case strings.Contains(s, "automation"):
		return "automation"
	case strings.Contains(s, "weekly") || strings.Contains(s, "reporter"):
		return "reporter"
	default:
		return "general"
	}
}

var teamFileRe = regexp.MustCompile(`[\w./-]+\.(?:go|ts|tsx|js|jsx|py|java|md|yaml|yml|json|sql|css|html)`)

func goalHas(goal string, words ...string) bool {
	g := strings.ToLower(goal)
	for _, w := range words {
		if strings.Contains(g, strings.ToLower(w)) {
			return true
		}
	}
	return false
}

// planTeam decomposes a goal into a DAG using member roles + goal keywords.
// Rule-based and labeled as such; never claims to be a model-generated plan.
func planTeam(goal string, members []*Bot, coordinator string) ([]*TeamTask, []string) {
	byKind := map[string]*Bot{}
	for _, b := range members {
		k := botKind(b)
		if _, ok := byKind[k]; !ok {
			byKind[k] = b
		}
	}
	coord := byKind["pm"]
	if coord == nil {
		for _, b := range members {
			if b.ID == coordinator {
				coord = b
			}
		}
	}
	if coord == nil && len(members) > 0 {
		coord = members[0]
	}
	var tasks []*TeamTask
	add := func(title string, bot *Bot, deps ...string) string {
		if bot == nil || len(tasks) >= teamMaxTasks {
			return ""
		}
		id := fmt.Sprintf("t%d", len(tasks)+1)
		tasks = append(tasks, &TeamTask{ID: id, Title: title, BotID: bot.ID, DependsOn: deps, Status: "todo",
			Objective: title + "\n\n團隊目標：" + goal})
		return id
	}
	complex := goalHas(goal, "開發", "建立", "功能", "系統", "頁面", "監控", "整合", "build", "implement", "feature")
	var analysisID string
	if complex && coord != nil {
		analysisID = add("拆解需求與驗收條件", coord)
	}
	var designDeps []string
	if analysisID != "" {
		designDeps = []string{analysisID}
	}
	var archID, designID string
	if b := byKind["architect"]; b != nil && goalHas(goal, "架構", "api", "後端", "系統", "功能", "開發", "資料", "backend") {
		archID = add("設計架構與介面（API/資料流）", b, designDeps...)
	}
	if b := byKind["design"]; b != nil && goalHas(goal, "頁面", "畫面", "ui", "ux", "前端", "介面", "dashboard", "監控") {
		designID = add("設計畫面與互動流程", b, designDeps...)
	}
	implDeps := []string{}
	for _, d := range []string{archID, designID, analysisID} {
		if d != "" {
			implDeps = append(implDeps, d)
			if d == archID || d == designID {
				// impl waits for design stages, not directly for analysis
			}
		}
	}
	if archID != "" || designID != "" {
		implDeps = implDeps[:0]
		if archID != "" {
			implDeps = append(implDeps, archID)
		}
		if designID != "" {
			implDeps = append(implDeps, designID)
		}
	}
	var files []string
	for _, f := range teamFileRe.FindAllString(goal, -1) {
		// Skip tech names that look like files (Next.js, Node.js, Vue.js...).
		base := f[strings.LastIndex(f, "/")+1:]
		if len(base) > 0 && base[0] >= 'A' && base[0] <= 'Z' && !strings.Contains(f, "/") {
			continue
		}
		files = append(files, f)
	}
	var implIDs []string
	impl := func(title string, bot *Bot) {
		if id := add(title, bot, implDeps...); id != "" {
			implIDs = append(implIDs, id)
			if len(files) > 0 {
				tasks[len(tasks)-1].Files = append([]string{}, files...)
			}
		}
	}
	if b := byKind["frontend"]; b != nil && goalHas(goal, "前端", "頁面", "畫面", "ui", "next", "react", "vue", "dashboard", "監控") {
		impl("實作前端頁面與互動", b)
	}
	backendWanted := goalHas(goal, "後端", "api", "spring", "java", "python", "fastapi", "服務", "資料庫", "backend")
	if backendWanted {
		switch {
		case goalHas(goal, "spring", "java") && byKind["java"] != nil:
			impl("實作後端 API 與服務（Java/Spring）", byKind["java"])
		case goalHas(goal, "python", "fastapi") && byKind["python"] != nil:
			impl("實作後端 API 與服務（Python）", byKind["python"])
		case byKind["python"] != nil:
			impl("實作後端 API 與服務", byKind["python"])
		case byKind["java"] != nil:
			impl("實作後端 API 與服務", byKind["java"])
		}
	}
	if b := byKind["airflow"]; b != nil && goalHas(goal, "airflow", "dag", "排程", "etl") {
		impl("實作/檢查 Airflow DAG 與排程", b)
	}
	if b := byKind["automation"]; b != nil && goalHas(goal, "自動化", "腳本", "script", "批次") {
		impl("實作自動化腳本", b)
	}
	if len(implIDs) == 0 {
		// Generic split: every non-coordinator, non-review/verify member
		// takes a parallel slice; coordinator synthesizes at the end.
		for _, b := range members {
			k := botKind(b)
			if coord != nil && b.ID == coord.ID {
				continue
			}
			if k == "review" || k == "verify" {
				continue
			}
			impl("負責「"+b.Name+"」專業部分："+goal, b)
		}
		if len(implIDs) == 0 && coord != nil {
			impl("完成目標："+goal, coord)
		}
	}
	if b := byKind["verify"]; b != nil && len(implIDs) > 0 {
		add("整合驗證與測試（附證據）", b, implIDs...)
	}
	if b := byKind["review"]; b != nil && len(implIDs) > 0 {
		add("Code review 與風險檢查", b, implIDs...)
	}
	tasks, warnings := dedupeTeamTasks(tasks)
	return tasks, warnings
}

// titleSimilarity is token-overlap (Jaccard) over CJK chars + latin words.
func titleTokens(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return r == ' ' || r == '、' || r == '，' || r == ',' || r == '/' || r == '（' || r == '）'
	}) {
		if w != "" {
			out[w] = true
		}
	}
	for _, r := range s {
		if r >= 0x4e00 && r <= 0x9fff {
			out[string(r)] = true
		}
	}
	return out
}

func titleSimilarity(a, b string) float64 {
	ta, tb := titleTokens(a), titleTokens(b)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	inter := 0
	for k := range ta {
		if tb[k] {
			inter++
		}
	}
	union := len(ta) + len(tb) - inter
	return float64(inter) / float64(union)
}

// dedupeTeamTasks drops near-duplicate work (same bot + very similar title)
// and warns about similar work assigned to different bots.
func dedupeTeamTasks(tasks []*TeamTask) ([]*TeamTask, []string) {
	var warnings []string
	kept := tasks[:0]
	remap := map[string]string{}
	for _, t := range tasks {
		dup := ""
		for _, k := range kept {
			sim := titleSimilarity(t.Title, k.Title)
			if sim >= 0.85 && t.BotID == k.BotID {
				dup = k.ID
				break
			}
			if sim >= 0.7 && t.BotID != k.BotID {
				warnings = append(warnings, fmt.Sprintf("⚠️ 可能重複工作：「%s」（%s）與「%s」（%s）很像，請確認分工", t.Title, t.BotID, k.Title, k.BotID))
			}
		}
		if dup != "" {
			remap[t.ID] = dup
			warnings = append(warnings, fmt.Sprintf("🧹 已移除重複任務「%s」（與 %s 相同）", t.Title, dup))
			continue
		}
		kept = append(kept, t)
	}
	for _, t := range kept {
		var deps []string
		seen := map[string]bool{}
		for _, d := range t.DependsOn {
			if r, ok := remap[d]; ok {
				d = r
			}
			if d != t.ID && !seen[d] {
				seen[d] = true
				deps = append(deps, d)
			}
		}
		t.DependsOn = deps
	}
	return kept, warnings
}

// validateTeamDAG detects dependency cycles / unknown deps (loop protection).
func validateTeamDAG(tasks []*TeamTask) error {
	ids := map[string]*TeamTask{}
	for _, t := range tasks {
		ids[t.ID] = t
	}
	state := map[string]int{} // 0 unvisited 1 visiting 2 done
	var visit func(t *TeamTask) error
	visit = func(t *TeamTask) error {
		if state[t.ID] == 1 {
			return fmt.Errorf("任務依賴成環（loop）：%s", t.ID)
		}
		if state[t.ID] == 2 {
			return nil
		}
		state[t.ID] = 1
		for _, d := range t.DependsOn {
			dep, ok := ids[d]
			if !ok {
				return fmt.Errorf("任務 %s 依賴不存在的 %s", t.ID, d)
			}
			if err := visit(dep); err != nil {
				return err
			}
		}
		state[t.ID] = 2
		return nil
	}
	for _, t := range tasks {
		if err := visit(t); err != nil {
			return err
		}
	}
	return nil
}

// filesConflict reports whether two tasks declare overlapping files.
func filesConflict(a, b *TeamTask) []string {
	set := map[string]bool{}
	for _, f := range a.Files {
		set[f] = true
	}
	var out []string
	for _, f := range b.Files {
		if set[f] {
			out = append(out, f)
		}
	}
	return out
}

// ---------- run lifecycle ----------

func (a *app) startTeamRun(goal, groupID string, memberIDs []string, opts teamOptions) (*TeamRun, error) {
	goal = strings.TrimSpace(goal)
	if goal == "" {
		return nil, fmt.Errorf("請輸入團隊目標")
	}
	coordinator := ""
	if groupID != "" {
		g, err := FindGroup(a.store.Home, groupID)
		if err != nil {
			return nil, err
		}
		if len(memberIDs) == 0 {
			memberIDs = g.Members
		}
		coordinator = g.Coordinator
		if opts.parallel <= 0 && g.MaxConcurrentWorkers > 0 {
			opts.parallel = g.MaxConcurrentWorkers
		}
	}
	if len(memberIDs) == 0 {
		return nil, fmt.Errorf("請選擇團隊（--group 或 --bots）")
	}
	if len(memberIDs) > teamMaxMembers {
		return nil, fmt.Errorf("團隊成員上限 %d 位 Bot（fan-out 上限）", teamMaxMembers)
	}
	var members []*Bot
	seen := map[string]bool{}
	for _, id := range memberIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		b, err := FindBot(a.store.Home, id)
		if err != nil {
			return nil, err
		}
		members = append(members, b)
	}
	if coordinator == "" {
		// Prefer a PM-ish bot, else first member.
		coordinator = members[0].ID
		for _, b := range members {
			if botKind(b) == "pm" {
				coordinator = b.ID
				break
			}
		}
	}
	if opts.parallel <= 0 {
		opts.parallel = 3
	}
	if opts.parallel > teamMaxParallel {
		opts.parallel = teamMaxParallel
	}
	if opts.maxRounds <= 0 {
		opts.maxRounds = 10
	}
	tasks, warnings := planTeam(goal, members, coordinator)
	if err := validateTeamDAG(tasks); err != nil {
		return nil, err
	}
	_, _, mode, _ := a.runtimeMode(opts.forceDemo)
	now := time.Now()
	a.mu.Lock()
	run := &TeamRun{
		ID: a.store.NextID("team"), Goal: goal, GroupID: groupID, Coordinator: coordinator,
		Members: memberIDs, Status: "running", Parallel: opts.parallel,
		BudgetTokens: opts.budget, MaxRounds: opts.maxRounds,
		Warnings: warnings, Tasks: tasks, Demo: mode == "demo",
		CreatedAt: now, UpdatedAt: now,
	}
	if opts.startPaused {
		run.Status = "paused"
	}
	a.store.State.TeamRuns = append(a.store.State.TeamRuns, run)
	if len(a.store.State.TeamRuns) > 50 {
		a.store.State.TeamRuns = a.store.State.TeamRuns[len(a.store.State.TeamRuns)-50:]
	}
	a.store.Save()
	a.mu.Unlock()

	rt := &teamRuntime{paused: opts.startPaused, controls: map[string]*jobControl{},
		subs: map[chan TeamEvent]bool{}, done: make(chan struct{})}
	a.teamMu.Lock()
	if a.teamRTs == nil {
		a.teamRTs = map[string]*teamRuntime{}
	}
	a.teamRTs[run.ID] = rt
	a.teamMu.Unlock()

	label := ""
	if run.Demo {
		label = "（DEMO 練習模式：平行示範，不會真的改檔案）"
	}
	a.teamSay(run, rt, "user", "", "user", goal, "")
	a.teamSay(run, rt, coordinator, "", "system",
		fmt.Sprintf("我把目標拆成 %d 個任務放上共享任務板，獨立的會平行進行%s。隨時可以 @某位 Bot 插話調整。", len(tasks), label), "")
	for _, w := range warnings {
		a.teamSay(run, rt, "system", "", "system", w, "")
	}
	if !a.spawn(func() { a.runTeam(run, rt, opts) }) {
		close(rt.done)
		a.mu.Lock()
		run.Status = "cancelled"
		run.FinishedAt = time.Now()
		run.UpdatedAt = run.FinishedAt
		for _, t := range run.Tasks {
			if t.Status == "todo" || t.Status == "running" {
				t.Status = "cancelled"
			}
		}
		a.store.Save()
		a.mu.Unlock()
		return run, fmt.Errorf("程式正在關閉，團隊任務未開始")
	}
	return run, nil
}

func (a *app) teamSay(run *TeamRun, rt *teamRuntime, from, to, kind, text, taskID string) {
	a.mu.Lock()
	seq := int64(len(run.Messages) + 1)
	msg := TeamMessage{Seq: seq, From: from, To: to, Kind: kind, Text: text, TaskID: taskID, At: time.Now()}
	run.Messages = append(run.Messages, msg)
	if len(run.Messages) > 500 {
		run.Messages = run.Messages[len(run.Messages)-500:]
	}
	run.UpdatedAt = time.Now()
	status := run.Status
	a.store.Save()
	a.mu.Unlock()
	if rt != nil {
		rt.mu.Lock()
		rt.seq++
		ev := TeamEvent{Seq: rt.seq, RunID: run.ID, Type: "message", Msg: &msg, Status: status, At: time.Now()}
		rt.events = append(rt.events, ev)
		for ch := range rt.subs {
			select {
			case ch <- ev:
			default:
			}
		}
		rt.mu.Unlock()
	}
}

func (a *app) teamBoardEvent(run *TeamRun, rt *teamRuntime) {
	if rt == nil {
		return
	}
	a.mu.Lock()
	status, runID := run.Status, run.ID
	a.mu.Unlock()
	rt.mu.Lock()
	rt.seq++
	ev := TeamEvent{Seq: rt.seq, RunID: runID, Type: "board", Status: status, At: time.Now()}
	rt.events = append(rt.events, ev)
	for ch := range rt.subs {
		select {
		case ch <- ev:
		default:
		}
	}
	rt.mu.Unlock()
}

func teamTaskByID(run *TeamRun, id string) *TeamTask {
	for _, t := range run.Tasks {
		if t.ID == id {
			return t
		}
	}
	return nil
}

func (a *app) runTeam(run *TeamRun, rt *teamRuntime, opts teamOptions) {
	defer close(rt.done)
	type completion struct{ tt *TeamTask }
	doneCh := make(chan completion, teamMaxTasks)
	running := map[string]bool{}

	finish := func(status string) {
		a.mu.Lock()
		run.Status = status
		run.FinishedAt = time.Now()
		run.UpdatedAt = time.Now()
		run.Summary = a.teamSynthesis(run)
		a.store.Save()
		a.mu.Unlock()
		a.teamSay(run, rt, run.Coordinator, "", "summary", run.Summary, "")
		// Unresolved items go to the needs-you inbox.
		a.mu.Lock()
		for _, t := range run.Tasks {
			if t.Status == "failed" || t.Status == "needs-you" {
				a.addInboxItem(&InboxItem{Kind: "team", BotID: t.BotID,
					Title:     "團隊任務需要你：" + t.Title,
					Body:      fmt.Sprintf("團隊 %s 的任務 %s（%s）狀態 %s。%s", run.ID, t.ID, t.BotID, t.Status, t.Summary),
					SourceKey: "team:" + run.ID + ":" + t.ID})
			}
		}
		a.store.Save()
		a.mu.Unlock()
		a.teamBoardEvent(run, rt)
	}

	for {
		rt.mu.Lock()
		paused, cancelled := rt.paused, rt.cancelled
		rt.mu.Unlock()
		if cancelled {
			a.mu.Lock()
			for _, t := range run.Tasks {
				if t.Status == "todo" || t.Status == "waiting" {
					t.Status = "cancelled"
				}
			}
			a.mu.Unlock()
			// Wait briefly for running tasks to observe cancellation.
			for len(running) > 0 {
				c := <-doneCh
				delete(running, c.tt.ID)
			}
			finish("cancelled")
			return
		}
		if paused {
			a.mu.Lock()
			if run.Status == "running" {
				run.Status = "paused"
				a.store.Save()
			}
			a.mu.Unlock()
			select {
			case c := <-doneCh:
				delete(running, c.tt.ID)
			case <-time.After(100 * time.Millisecond):
			}
			continue
		}
		a.mu.Lock()
		if run.Status == "paused" || run.Status == "needs-you" {
			run.Status = "running"
			a.store.Save()
		}
		// a.mu stays held across scan/launch so board state never races
		// with API snapshots or store.Save marshaling; released before waits.

		// Mark tasks whose dependency failed/was cancelled as waiting->skipped.
		progress := false
		for _, t := range run.Tasks {
			if t.Status != "todo" {
				continue
			}
			for _, d := range t.DependsOn {
				dep := teamTaskByID(run, d)
				if dep != nil && (dep.Status == "failed" || dep.Status == "cancelled" || dep.Status == "skipped") {
					t.Status = "waiting"
					progress = true
				}
			}
		}
		// Budget gate: pre-confirm before spending more.
		if run.BudgetTokens > 0 && run.UsedTokens >= run.BudgetTokens {
			rt.mu.Lock()
			confirmed := rt.budgetConfirmed
			rt.mu.Unlock()
			if !confirmed && len(running) == 0 {
				a.mu.Lock()
				run.Status = "needs-you"
				run.BudgetNote = fmt.Sprintf("已用 %d tokens，達到預算 %d。需要你確認後才繼續。", run.UsedTokens, run.BudgetTokens)
				a.addInboxItem(&InboxItem{Kind: "budget", BotID: run.Coordinator,
					Title: "團隊預算需要你確認", Body: run.BudgetNote + "（團隊 " + run.ID + "）",
					SourceKey: "team-budget:" + run.ID})
				a.store.Save()
				a.mu.Unlock()
				a.teamSay(run, rt, "system", "", "system", "💰 "+run.BudgetNote+" 按「繼續（確認預算）」才會往下跑。", "")
				rt.mu.Lock()
				rt.paused = true
				rt.mu.Unlock()
				a.mu.Unlock()
				continue
			}
		}

		// Launch ready tasks up to parallel bound, serializing file conflicts.
		launched := false
		for _, t := range run.Tasks {
			if len(running) >= run.Parallel {
				break
			}
			if t.Status != "todo" {
				continue
			}
			ready := true
			for _, d := range t.DependsOn {
				if dep := teamTaskByID(run, d); dep == nil || dep.Status != "done" {
					ready = false
					break
				}
			}
			if !ready {
				continue
			}
			conflict := ""
			for rid := range running {
				if rt2 := teamTaskByID(run, rid); rt2 != nil {
					if cf := filesConflict(t, rt2); len(cf) > 0 {
						conflict = strings.Join(cf, ", ")
					}
				}
			}
			if conflict != "" {
				key := "conflict:" + t.ID
				found := false
				for _, w := range run.Warnings {
					if strings.Contains(w, key) {
						found = true
					}
				}
				if !found {
					msg := fmt.Sprintf("⚠️ 檔案衝突序列化 [%s]：「%s」與進行中任務都碰 %s，先等對方完成（各自 worktree 隔離）。", key, t.Title, conflict)
					run.Warnings = append(run.Warnings, msg)
					a.teamSay(run, rt, "system", "", "system", msg, t.ID)
				}
				continue
			}
			t.Status = "running"
			t.StartedAt = time.Now()
			t.Attempts++
			running[t.ID] = true
			launched = true
			progress = true
			run.Round++
			if run.Round > run.MaxRounds*teamMaxTasks {
				// Loop protection: absurd number of launches.
				rt.mu.Lock()
				rt.paused = true
				rt.mu.Unlock()
				a.teamSay(run, rt, "system", "", "system", "🛑 達到最大協作輪數上限，先暫停等你確認（防無限迴圈）。", "")
				break
			}
			a.mu.Lock()
			a.store.Save()
			a.mu.Unlock()
			a.teamBoardEvent(run, rt)
			tt := t
			a.spawnChild(func() {
				a.execTeamTask(run, rt, tt, opts)
				doneCh <- completion{tt}
			})
		}

		allTerminal := true
		for _, t := range run.Tasks {
			switch t.Status {
			case "done", "failed", "needs-you", "cancelled", "skipped", "waiting":
			default:
				allTerminal = false
			}
		}
		if allTerminal && len(running) == 0 {
			status := "completed"
			for _, t := range run.Tasks {
				if t.Status == "failed" || t.Status == "needs-you" || t.Status == "waiting" {
					status = "needs-you"
				}
			}
			a.mu.Unlock()
			finish(status)
			return
		}
		if len(running) == 0 && !launched && !progress {
			// Nothing can move (e.g. deps waiting on needs-you): finish as needs-you.
			a.mu.Unlock()
			finish("needs-you")
			return
		}
		a.mu.Unlock()
		if len(running) > 0 {
			c := <-doneCh
			delete(running, c.tt.ID)
		} else {
			time.Sleep(50 * time.Millisecond)
		}
	}
}

func (a *app) execTeamTask(run *TeamRun, rt *teamRuntime, tt *TeamTask, opts teamOptions) {
	bot, err := FindBot(a.store.Home, tt.BotID)
	if err != nil {
		tt.Status = "failed"
		tt.Summary = err.Error()
		tt.FinishedAt = time.Now()
		return
	}
	// Build objective with handoffs from dependencies + constraints + notes.
	var sb strings.Builder
	sb.WriteString(tt.Objective)
	if len(run.Constraints) > 0 {
		sb.WriteString("\n\n## 使用者中途調整（必須遵守）\n")
		for _, c := range run.Constraints {
			sb.WriteString("- " + c + "\n")
		}
	}
	if len(tt.Notes) > 0 {
		sb.WriteString("\n\n## 給你的插話指示\n")
		for _, n := range tt.Notes {
			sb.WriteString("- " + n + "\n")
		}
	}
	for _, d := range tt.DependsOn {
		dep := teamTaskByID(run, d)
		if dep == nil {
			continue
		}
		sb.WriteString(fmt.Sprintf("\n\n## 交接（handoff）來自 %s「%s」\n%s\n", dep.BotID, dep.Title, truncate(dep.Summary, 3000)))
		if len(dep.Artifacts) > 0 {
			sb.WriteString("成果：" + strings.Join(dep.Artifacts, ", ") + "\n")
		}
		if len(dep.Evidence) > 0 {
			sb.WriteString("證據：" + strings.Join(dep.Evidence, "；") + "\n")
		}
	}
	sb.WriteString("\n\n完成後請簡短回報：做了什麼、證據（測試/diff）、還有什麼需要人決定。")
	ctrl := newJobControl()
	rt.mu.Lock()
	rt.controls[tt.ID] = ctrl
	cancelled := rt.cancelled
	rt.mu.Unlock()
	if cancelled {
		ctrl.Cancel()
	}
	a.teamSay(run, rt, tt.BotID, "", "bot", "▶️ 開始「"+tt.Title+"」", tt.ID)
	lastLabel := ""
	sink := func(se StreamEvent) {
		if se.Label != "" && se.Label != lastLabel {
			lastLabel = se.Label
			a.teamSay(run, rt, tt.BotID, "", "progress", se.Label, tt.ID)
		}
	}
	task, runErr := a.executeTaskOpts(bot, sb.String(), nil, run.GroupID, execOptions{
		forceDemo: opts.forceDemo, source: "team", route: "cheap-first",
		useCurrentProject: true, sink: sink, control: ctrl,
	})
	a.mu.Lock()
	if task != nil {
		tt.TaskID = task.ID
		tt.Artifacts = task.Artifacts
		for _, e := range task.Evidence {
			tt.Evidence = append(tt.Evidence, e.Kind+": "+e.Summary)
		}
		if task.Worktree != "" {
			tt.Evidence = append(tt.Evidence, "worktree: "+task.Worktree+" branch "+task.Branch)
			if diff, derr := gitRun(task.Worktree, "diff", "--name-only", task.BaseCommit); derr == nil {
				for _, f := range strings.Split(strings.TrimSpace(diff), "\n") {
					if strings.TrimSpace(f) != "" {
						tt.Changed = append(tt.Changed, strings.TrimSpace(f))
					}
				}
			}
		}
		if toks, ok := usageTokens(task.Usage); ok {
			run.UsedTokens += toks
		}
		switch {
		case ctrl.cancelled.Load():
			tt.Status = "cancelled"
			tt.Summary = "已取消"
		case task.Status == "Completed":
			tt.Status = "done"
			tt.Summary = truncate(strings.TrimSpace(task.Result), 2000)
		case task.Status == "WaitingForHuman":
			tt.Status = "needs-you"
			tt.Summary = firstNonEmpty(task.Error, truncate(strings.TrimSpace(task.Result), 1000))
		default:
			tt.Status = "failed"
			tt.Summary = firstNonEmpty(task.Error, errString(runErr))
		}
	} else {
		tt.Status = "failed"
		tt.Summary = errString(runErr)
	}
	tt.FinishedAt = time.Now()
	// Post-hoc file conflict: overlapping changed files need merge review.
	if len(tt.Changed) > 0 {
		for _, other := range run.Tasks {
			if other.ID == tt.ID || len(other.Changed) == 0 {
				continue
			}
			set := map[string]bool{}
			for _, f := range other.Changed {
				set[f] = true
			}
			for _, f := range tt.Changed {
				if set[f] {
					msg := fmt.Sprintf("⚠️ 合併檢查：%s 與 %s 都改了 %s（各自 worktree），合併前需要 review。", tt.BotID, other.BotID, f)
					run.Warnings = append(run.Warnings, msg)
					a.addInboxItem(&InboxItem{Kind: "team", BotID: tt.BotID, Title: "團隊合併需要 review",
						Body: msg + "（團隊 " + run.ID + "）", SourceKey: "team-merge:" + run.ID + ":" + f})
				}
			}
		}
	}
	a.store.Save()
	a.mu.Unlock()
	icon := map[string]string{"done": "✅", "failed": "❌", "needs-you": "🔔", "cancelled": "🛑"}[tt.Status]
	a.teamSay(run, rt, tt.BotID, run.Coordinator, "handoff",
		fmt.Sprintf("%s「%s」%s。%s", icon, tt.Title, teamStatusZh(tt.Status), truncate(tt.Summary, 600)), tt.ID)
	a.teamBoardEvent(run, rt)
}

func teamStatusZh(s string) string {
	switch s {
	case "todo":
		return "待辦"
	case "running":
		return "進行中"
	case "waiting":
		return "等待"
	case "done":
		return "完成"
	case "failed":
		return "失敗"
	case "needs-you":
		return "需要你"
	case "cancelled":
		return "已取消"
	case "skipped":
		return "略過"
	case "paused":
		return "已暫停"
	case "completed":
		return "已完成"
	}
	return s
}

func (a *app) teamSynthesis(run *TeamRun) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("## 團隊彙整（%s）\n目標：%s\n", run.ID, run.Goal))
	if run.Demo {
		sb.WriteString("（DEMO 練習模式）\n")
	}
	byBot := map[string][]*TeamTask{}
	for _, t := range run.Tasks {
		byBot[t.BotID] = append(byBot[t.BotID], t)
	}
	bots := make([]string, 0, len(byBot))
	for b := range byBot {
		bots = append(bots, b)
	}
	sort.Strings(bots)
	for _, b := range bots {
		sb.WriteString(fmt.Sprintf("\n### %s\n", b))
		for _, t := range byBot[b] {
			sb.WriteString(fmt.Sprintf("- [%s] %s（任務 %s）%s\n", teamStatusZh(t.Status), t.Title, firstNonEmpty(t.TaskID, t.ID), ""))
			if t.Summary != "" {
				sb.WriteString("  " + truncate(strings.ReplaceAll(t.Summary, "\n", " "), 300) + "\n")
			}
			if len(t.Evidence) > 0 {
				sb.WriteString("  證據：" + strings.Join(t.Evidence, "；") + "\n")
			}
		}
	}
	unresolved := 0
	for _, t := range run.Tasks {
		if t.Status == "failed" || t.Status == "needs-you" || t.Status == "waiting" {
			unresolved++
		}
	}
	if unresolved > 0 {
		sb.WriteString(fmt.Sprintf("\n🔔 有 %d 件未解決，已放進「需要你」收件匣。\n", unresolved))
	} else {
		sb.WriteString("\n✅ 全部完成，沒有需要你決定的事。\n")
	}
	if run.BudgetTokens > 0 {
		sb.WriteString(fmt.Sprintf("預算：已用 %d / %d tokens。\n", run.UsedTokens, run.BudgetTokens))
	}
	return sb.String()
}

// teamAction: pause|resume|cancel|cancel-task|reassign
func (a *app) teamAction(runID, action, taskID, botID string, confirmBudget bool) (*TeamRun, error) {
	a.mu.Lock()
	run := a.findTeamRun(runID)
	a.mu.Unlock()
	if run == nil {
		return nil, fmt.Errorf("找不到團隊 %s", runID)
	}
	rt := a.teamRT(runID)
	switch action {
	case "pause":
		if rt != nil {
			rt.mu.Lock()
			rt.paused = true
			rt.mu.Unlock()
		}
		a.mu.Lock()
		if run.Status == "running" {
			run.Status = "paused"
		}
		a.store.Save()
		a.mu.Unlock()
	case "resume":
		if rt != nil {
			rt.mu.Lock()
			rt.paused = false
			if confirmBudget {
				rt.budgetConfirmed = true
			}
			rt.mu.Unlock()
		}
		a.mu.Lock()
		if run.Status == "paused" || run.Status == "needs-you" {
			run.Status = "running"
		}
		a.store.Save()
		a.mu.Unlock()
	case "cancel":
		if rt != nil {
			rt.mu.Lock()
			rt.cancelled = true
			rt.paused = false
			for _, c := range rt.controls {
				c.Cancel()
			}
			rt.mu.Unlock()
		} else {
			a.mu.Lock()
			run.Status = "cancelled"
			a.store.Save()
			a.mu.Unlock()
		}
	case "cancel-task":
		a.mu.Lock()
		t := teamTaskByID(run, taskID)
		a.mu.Unlock()
		if t == nil {
			return nil, fmt.Errorf("找不到任務 %s", taskID)
		}
		if rt != nil {
			rt.mu.Lock()
			if c := rt.controls[taskID]; c != nil {
				c.Cancel()
			}
			rt.mu.Unlock()
		}
		a.mu.Lock()
		if t.Status == "todo" || t.Status == "waiting" {
			t.Status = "cancelled"
		}
		a.store.Save()
		a.mu.Unlock()
	case "reassign":
		a.mu.Lock()
		t := teamTaskByID(run, taskID)
		var tStatus string
		if t != nil {
			tStatus = t.Status
		}
		a.mu.Unlock()
		if t == nil {
			return nil, fmt.Errorf("找不到任務 %s", taskID)
		}
		if tStatus == "running" || tStatus == "done" {
			return nil, fmt.Errorf("任務 %s 已經在進行/完成，不能改派", taskID)
		}
		if _, err := FindBot(a.store.Home, botID); err != nil {
			return nil, err
		}
		a.mu.Lock()
		old, title := t.BotID, t.Title
		t.BotID = botID
		if t.Status == "waiting" || t.Status == "failed" || t.Status == "needs-you" {
			t.Status = "todo"
		}
		a.store.Save()
		a.mu.Unlock()
		a.teamSay(run, rt, "user", botID, "constraint", fmt.Sprintf("任務「%s」改派：%s → %s", title, old, botID), taskID)
	default:
		return nil, fmt.Errorf("不認識的動作 %q", action)
	}
	a.teamBoardEvent(run, rt)
	return run, nil
}

// teamInterject handles user @bot messages during a run.
func (a *app) teamInterject(runID, text string) (*TeamRun, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("請輸入訊息")
	}
	a.mu.Lock()
	run := a.findTeamRun(runID)
	a.mu.Unlock()
	if run == nil {
		return nil, fmt.Errorf("找不到團隊 %s", runID)
	}
	rt := a.teamRT(runID)
	// Find @mention among members (id or name).
	mentioned := ""
	for _, id := range run.Members {
		if strings.Contains(text, "@"+id) {
			mentioned = id
			break
		}
		if b, err := FindBot(a.store.Home, id); err == nil && strings.Contains(text, "@"+b.Name) {
			mentioned = id
			break
		}
	}
	a.teamSay(run, rt, "user", mentioned, "user", text, "")
	if mentioned == "" {
		a.mu.Lock()
		run.Constraints = append(run.Constraints, text)
		a.store.Save()
		a.mu.Unlock()
		a.teamSay(run, rt, run.Coordinator, "", "constraint", "收到，已把這條調整套用到還沒開始的任務："+text, "")
		return run, nil
	}
	// Add-task interjection: 「@bot 新增/加一個 ...」
	if goalHas(text, "新增", "加一個", "另外做", "add task") {
		a.mu.Lock()
		if len(run.Tasks) >= teamMaxTasks {
			a.mu.Unlock()
			return nil, fmt.Errorf("任務數已達上限 %d（fan-out 上限）", teamMaxTasks)
		}
		nt := &TeamTask{ID: fmt.Sprintf("t%d", len(run.Tasks)+1), Title: truncate(text, 60),
			BotID: mentioned, Status: "todo", Objective: text + "\n\n團隊目標：" + run.Goal}
		run.Tasks = append(run.Tasks, nt)
		a.store.Save()
		a.mu.Unlock()
		a.teamSay(run, rt, run.Coordinator, mentioned, "constraint", "已新增任務給 @"+mentioned+"："+nt.Title, nt.ID)
		a.teamBoardEvent(run, rt)
		return run, nil
	}
	// Steer running task of that bot; note pending tasks.
	steered := false
	if rt != nil {
		for _, t := range run.Tasks {
			if t.BotID == mentioned && t.Status == "running" {
				rt.mu.Lock()
				if c := rt.controls[t.ID]; c != nil {
					c.Steer(text)
					steered = true
				}
				rt.mu.Unlock()
			}
		}
	}
	a.mu.Lock()
	for _, t := range run.Tasks {
		if t.BotID == mentioned && (t.Status == "todo" || t.Status == "waiting") {
			t.Notes = append(t.Notes, text)
		}
	}
	run.Constraints = append(run.Constraints, "@"+mentioned+" "+text)
	a.store.Save()
	a.mu.Unlock()
	how := "已記下，會套用到 @" + mentioned + " 還沒開始的任務"
	if steered {
		how = "已即時傳給正在工作的 @" + mentioned + "（steer），未開始的任務也會遵守"
	}
	a.teamSay(run, rt, run.Coordinator, mentioned, "constraint", how+"："+text, "")
	return run, nil
}

func (a *app) waitTeam(runID string, timeout time.Duration) *TeamRun {
	rt := a.teamRT(runID)
	if rt == nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.findTeamRun(runID)
	}
	select {
	case <-rt.done:
	case <-time.After(timeout):
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.findTeamRun(runID)
}

// ---------- CLI ----------

func (a *app) cmdTeam(args []string) error {
	if len(args) == 0 {
		return usageErr("team run \"<goal>\" --group <id> [--bots a,b] [--parallel N] [--budget tokens] | board <run> | list | pause|resume|cancel <run> | say <run> \"@bot ...\"")
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "run":
		if len(pos) == 0 {
			return usageErr("team run \"<goal>\" --group <id>")
		}
		var bots []string
		if flags["bots"] != "" {
			bots = strings.Split(flags["bots"], ",")
		}
		parallel, _ := strconv.Atoi(flags["parallel"])
		budget, _ := strconv.ParseInt(flags["budget"], 10, 64)
		run, err := a.startTeamRun(strings.Join(pos, " "), flags["group"], bots, teamOptions{
			parallel: parallel, budget: budget, forceDemo: flags["demo"] == "true",
			startPaused: flags["plan"] == "true",
		})
		if err != nil {
			return err
		}
		if flags["plan"] == "true" {
			a.printTeamBoard(run)
			a.printf("（--plan：只拆解不執行；team resume %s 開始）", run.ID)
			return nil
		}
		if flags["async"] == "true" {
			a.printf("團隊 %s 已開始（team board %s 看進度）", run.ID, run.ID)
			return nil
		}
		run = a.waitTeam(run.ID, 30*time.Minute)
		if a.json {
			a.printJSON(run)
			return nil
		}
		a.printTeamBoard(run)
		a.printf("\n%s", run.Summary)
		return nil
	case "board", "show":
		if len(pos) == 0 {
			return usageErr("team board <run-id>")
		}
		a.mu.Lock()
		run := a.findTeamRun(pos[0])
		a.mu.Unlock()
		if run == nil {
			return fmt.Errorf("找不到團隊 %s", pos[0])
		}
		if a.json {
			a.printJSON(run)
			return nil
		}
		a.printTeamBoard(run)
		if run.Summary != "" {
			a.printf("\n%s", run.Summary)
		}
		return nil
	case "list":
		a.mu.Lock()
		runs := a.store.State.TeamRuns
		a.mu.Unlock()
		if a.json {
			a.printJSON(runs)
			return nil
		}
		if len(runs) == 0 {
			a.printf("還沒有團隊執行紀錄。team run \"<目標>\" --group engineering-team 試試。")
			return nil
		}
		for _, r := range runs {
			a.printf("%s [%s] %s（%d 任務）", r.ID, teamStatusZh(r.Status), truncate(r.Goal, 60), len(r.Tasks))
		}
		return nil
	case "pause", "resume", "cancel":
		if len(pos) == 0 {
			return usageErr("team %s <run-id>", args[0])
		}
		run, err := a.teamAction(pos[0], args[0], "", "", flags["confirm-budget"] == "true")
		if err != nil {
			return err
		}
		a.printf("團隊 %s：%s", run.ID, teamStatusZh(run.Status))
		return nil
	case "say":
		if len(pos) < 2 {
			return usageErr("team say <run-id> \"@bot 指示\"")
		}
		_, err := a.teamInterject(pos[0], strings.Join(pos[1:], " "))
		if err == nil {
			a.printf("已傳達。")
		}
		return err
	case "reassign":
		if len(pos) < 3 {
			return usageErr("team reassign <run-id> <task-id> <bot-id>")
		}
		_, err := a.teamAction(pos[0], "reassign", pos[1], pos[2], false)
		if err == nil {
			a.printf("已改派。")
		}
		return err
	}
	return usageErr("team run|board|list|pause|resume|cancel|say|reassign")
}

func (a *app) printTeamBoard(run *TeamRun) {
	a.printf("👥 團隊 %s [%s] 目標：%s", run.ID, teamStatusZh(run.Status), run.Goal)
	a.printf("協調者 %s · 成員 %s · 平行上限 %d", run.Coordinator, strings.Join(run.Members, ", "), run.Parallel)
	for _, w := range run.Warnings {
		a.printf("%s", w)
	}
	for _, t := range run.Tasks {
		deps := ""
		if len(t.DependsOn) > 0 {
			deps = "（等 " + strings.Join(t.DependsOn, ",") + "）"
		}
		a.printf("  %s [%s] %s → %s%s", t.ID, teamStatusZh(t.Status), t.Title, t.BotID, deps)
	}
}

// ---------- Web API ----------

func copyTeamRun(a *app, run *TeamRun) *TeamRun {
	a.mu.Lock()
	defer a.mu.Unlock()
	data, _ := json.Marshal(run)
	var cp TeamRun
	json.Unmarshal(data, &cp)
	return &cp
}

func (a *app) teamRunView(run *TeamRun) map[string]any {
	cp := copyTeamRun(a, run)
	counts := map[string]int{}
	for _, t := range cp.Tasks {
		counts[t.Status]++
	}
	return map[string]any{"run": cp, "counts": counts}
}

func (ws *webServer) teamAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	rest := strings.Trim(strings.TrimPrefix(path, "team"), "/")
	switch {
	case rest == "" && r.Method == "GET":
		a.mu.Lock()
		var runs []*TeamRun
		for _, r := range a.store.State.TeamRuns {
			data, _ := json.Marshal(r)
			var cp TeamRun
			json.Unmarshal(data, &cp)
			runs = append(runs, &cp)
		}
		a.mu.Unlock()
		if runs == nil {
			runs = []*TeamRun{}
		}
		writeJSON(w, 200, runs)
	case rest == "" && r.Method == "POST":
		var body struct {
			Goal     string   `json:"goal"`
			Group    string   `json:"group"`
			Bots     []string `json:"bots"`
			Parallel int      `json:"parallel"`
			Budget   int64    `json:"budget"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": "格式錯誤"})
			return
		}
		run, err := a.startTeamRun(body.Goal, body.Group, body.Bots, teamOptions{parallel: body.Parallel, budget: body.Budget})
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, a.teamRunView(run))
	default:
		parts := strings.Split(rest, "/")
		a.mu.Lock()
		run := a.findTeamRun(parts[0])
		a.mu.Unlock()
		if run == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這個團隊"})
			return
		}
		switch {
		case len(parts) == 1 && r.Method == "GET":
			writeJSON(w, 200, a.teamRunView(run))
		case len(parts) == 2 && parts[1] == "events" && r.Method == "GET":
			ws.teamEvents(w, r, run)
		case len(parts) == 2 && parts[1] == "message" && r.Method == "POST":
			var body struct {
				Text string `json:"text"`
			}
			json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
			if _, err := a.teamInterject(run.ID, body.Text); err != nil {
				writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
				return
			}
			writeJSON(w, 200, a.teamRunView(run))
		case len(parts) == 2 && parts[1] == "action" && r.Method == "POST":
			var body struct {
				Action        string `json:"action"`
				Task          string `json:"task"`
				Bot           string `json:"bot"`
				ConfirmBudget bool   `json:"confirm_budget"`
			}
			json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
			if _, err := a.teamAction(run.ID, body.Action, body.Task, body.Bot, body.ConfirmBudget); err != nil {
				writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
				return
			}
			writeJSON(w, 200, a.teamRunView(run))
		default:
			writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
		}
	}
}

// teamEvents streams SSE; finished/previous-process runs replay persisted
// messages (run history replay) then close.
func (ws *webServer) teamEvents(w http.ResponseWriter, r *http.Request, run *TeamRun) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, 500, map[string]any{"error": "這個伺服器不支援串流"})
		return
	}
	after := int64(0)
	if v := r.Header.Get("Last-Event-ID"); v != "" {
		after, _ = strconv.ParseInt(v, 10, 64)
	}
	if v := r.URL.Query().Get("after"); v != "" {
		after, _ = strconv.ParseInt(v, 10, 64)
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	send := func(ev TeamEvent) bool {
		data, _ := json.Marshal(ev)
		if _, err := fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", ev.Seq, ev.Type, data); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}
	ws.app.mu.Lock()
	run = deepCopy(run) // snapshot: runTeam mutates the live run under a.mu
	ws.app.mu.Unlock()
	rt := ws.app.teamRT(run.ID)
	if rt == nil {
		seq := after
		for i := range run.Messages {
			m := run.Messages[i]
			if m.Seq > after {
				if !send(TeamEvent{Seq: m.Seq, RunID: run.ID, Type: "message", Msg: &m, Status: run.Status, At: m.At}) {
					return
				}
				seq = m.Seq
			}
		}
		send(TeamEvent{Seq: seq + 1, RunID: run.ID, Type: "done", Status: run.Status, At: time.Now()})
		return
	}
	ch := make(chan TeamEvent, 64)
	rt.mu.Lock()
	var replay []TeamEvent
	for _, ev := range rt.events {
		if ev.Seq > after {
			replay = append(replay, ev)
		}
	}
	rt.subs[ch] = true
	rt.mu.Unlock()
	defer func() {
		rt.mu.Lock()
		delete(rt.subs, ch)
		rt.mu.Unlock()
	}()
	for _, ev := range replay {
		if !send(ev) {
			return
		}
	}
	heartbeat := 5 * time.Second
	if v := os.Getenv("HERDINGCATS_SSE_HEARTBEAT_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			heartbeat = time.Duration(n) * time.Millisecond
		}
	}
	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-rt.done:
			// Drain remaining events then close.
			for {
				select {
				case ev := <-ch:
					if !send(ev) {
						return
					}
				default:
					send(TeamEvent{Seq: rt.seq + 1, RunID: run.ID, Type: "done", Status: run.Status, At: time.Now()})
					return
				}
			}
		case ev := <-ch:
			if !send(ev) {
				return
			}
		case <-ticker.C:
			rt.mu.Lock()
			seq := rt.seq
			rt.mu.Unlock()
			if !send(TeamEvent{Seq: seq, RunID: run.ID, Type: "heartbeat", Status: run.Status, At: time.Now()}) {
				return
			}
		}
	}
}
