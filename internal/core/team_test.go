package core

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func teamMembers(t *testing.T, a *app, ids ...string) []*Bot {
	t.Helper()
	var out []*Bot
	for _, id := range ids {
		b, err := FindBot(a.store.Home, id)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, b)
	}
	return out
}

func TestTeamPlannerDAGParallelStages(t *testing.T) {
	a, _ := testApp(t)
	members := teamMembers(t, a, "architect", "uiux-designer", "frontend-engineer", "java-engineer", "verification-engineer", "code-reviewer")
	tasks, _ := planTeam("開發 Airflow DAG 執行狀態監控頁面，前端 Next.js，後端 Spring Boot", members, "architect")
	if err := validateTeamDAG(tasks); err != nil {
		t.Fatal(err)
	}
	byBot := map[string]*TeamTask{}
	for _, tk := range tasks {
		byBot[tk.BotID] = tk
	}
	arch, design := byBot["architect"], byBot["uiux-designer"]
	fe, be := byBot["frontend-engineer"], byBot["java-engineer"]
	qa, rev := byBot["verification-engineer"], byBot["code-reviewer"]
	if arch == nil || design == nil || fe == nil || be == nil || qa == nil || rev == nil {
		t.Fatalf("missing stage tasks: %+v", byBot)
	}
	// arch + design parallel: neither depends on the other.
	for _, d := range arch.DependsOn {
		if d == design.ID {
			t.Fatal("arch must not depend on design (parallel stage)")
		}
	}
	// impl depends on both design stages; qa+review depend on impl, parallel.
	for _, impl := range []*TeamTask{fe, be} {
		deps := strings.Join(impl.DependsOn, ",")
		if !strings.Contains(deps, arch.ID) || !strings.Contains(deps, design.ID) {
			t.Fatalf("impl %s deps=%v want arch+design", impl.ID, impl.DependsOn)
		}
	}
	for _, d := range qa.DependsOn {
		if d == rev.ID {
			t.Fatal("qa and review should be parallel")
		}
	}
	for _, tk := range tasks {
		for _, f := range tk.Files {
			if f == "Next.js" {
				t.Fatal("tech name Next.js must not be treated as a file")
			}
		}
	}
	if len(qa.DependsOn) != 2 || len(rev.DependsOn) != 2 {
		t.Fatalf("qa deps=%v review deps=%v want both impls", qa.DependsOn, rev.DependsOn)
	}
}

func TestTeamRunParallelCompletesWithSynthesis(t *testing.T) {
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "0")
	a, _ := testApp(t)
	run, err := a.startTeamRun("開發監控頁面，前端 Next.js，後端 Spring Boot", "engineering-team", nil,
		teamOptions{parallel: 3, forceDemo: true})
	if err != nil {
		t.Fatal(err)
	}
	run = a.waitTeam(run.ID, 60*time.Second)
	if run.Status != "completed" {
		t.Fatalf("status=%s tasks=%+v", run.Status, run.Tasks)
	}
	for _, tk := range run.Tasks {
		if tk.Status != "done" || tk.TaskID == "" {
			t.Fatalf("task %s status=%s taskID=%s", tk.ID, tk.Status, tk.TaskID)
		}
		// dependent tasks finished after their dependencies
		for _, d := range tk.DependsOn {
			dep := teamTaskByID(run, d)
			if dep.FinishedAt.After(tk.StartedAt) && !dep.FinishedAt.Equal(tk.StartedAt) {
				t.Fatalf("task %s started before dep %s finished", tk.ID, d)
			}
		}
	}
	if !strings.Contains(run.Summary, "團隊彙整") || !strings.Contains(run.Summary, "DEMO") {
		t.Fatalf("summary missing synthesis/demo label:\n%s", run.Summary)
	}
	handoffs := 0
	for _, m := range run.Messages {
		if m.Kind == "handoff" {
			handoffs++
		}
	}
	if handoffs != len(run.Tasks) {
		t.Fatalf("handoffs=%d tasks=%d", handoffs, len(run.Tasks))
	}
}

func TestTeamInterjectReassignPauseResume(t *testing.T) {
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "0")
	a, _ := testApp(t)
	run, err := a.startTeamRun("開發監控頁面，前端 Next.js，後端 Spring Boot", "engineering-team", nil,
		teamOptions{parallel: 2, forceDemo: true, startPaused: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.teamInterject(run.ID, "@frontend-engineer 表格改成 AG Grid"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.teamInterject(run.ID, "先不要引入 Redis"); err != nil {
		t.Fatal(err)
	}
	// reassign a pending task
	var target *TeamTask
	for _, tk := range run.Tasks {
		if tk.BotID == "java-engineer" {
			target = tk
		}
	}
	if target == nil {
		t.Fatal("no java task to reassign")
	}
	if _, err := a.teamAction(run.ID, "reassign", target.ID, "python-engineer", false); err != nil {
		t.Fatal(err)
	}
	if target.BotID != "python-engineer" {
		t.Fatalf("reassign failed: %s", target.BotID)
	}
	// add-task interjection
	before := len(run.Tasks)
	if _, err := a.teamInterject(run.ID, "@code-reviewer 新增檢查 timeout 處理"); err != nil {
		t.Fatal(err)
	}
	if len(run.Tasks) != before+1 {
		t.Fatalf("add-task interjection: tasks %d -> %d", before, len(run.Tasks))
	}
	foundNote := false
	for _, tk := range run.Tasks {
		for _, n := range tk.Notes {
			if strings.Contains(n, "AG Grid") {
				foundNote = true
			}
		}
	}
	if !foundNote {
		t.Fatal("@bot interjection not applied to pending task notes")
	}
	if _, err := a.teamAction(run.ID, "resume", "", "", false); err != nil {
		t.Fatal(err)
	}
	run = a.waitTeam(run.ID, 60*time.Second)
	if run.Status != "completed" {
		t.Fatalf("status=%s", run.Status)
	}
}

func TestTeamCancelAndBudgetGate(t *testing.T) {
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "0")
	a, _ := testApp(t)
	run, err := a.startTeamRun("開發監控頁面，前端 Next.js", "engineering-team", nil,
		teamOptions{parallel: 2, forceDemo: true, startPaused: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.teamAction(run.ID, "cancel", "", "", false); err != nil {
		t.Fatal(err)
	}
	run = a.waitTeam(run.ID, 30*time.Second)
	if run.Status != "cancelled" {
		t.Fatalf("cancel status=%s", run.Status)
	}

	// Budget: demo tokens 100/task, budget 50, parallel 1 -> gate after task 1.
	t.Setenv("HERDINGCATS_DEMO_TOKENS", "100")
	a2, _ := testApp(t)
	run2, err := a2.startTeamRun("開發監控頁面，前端 Next.js，後端 Spring Boot", "engineering-team", nil,
		teamOptions{parallel: 1, budget: 50, forceDemo: true})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		a2.mu.Lock()
		st := run2.Status
		a2.mu.Unlock()
		if st == "needs-you" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if run2.Status != "needs-you" {
		t.Fatalf("budget gate status=%s used=%d", run2.Status, run2.UsedTokens)
	}
	if _, err := a2.teamAction(run2.ID, "resume", "", "", true); err != nil {
		t.Fatal(err)
	}
	run2 = a2.waitTeam(run2.ID, 60*time.Second)
	if run2.Status != "completed" {
		t.Fatalf("after budget confirm status=%s", run2.Status)
	}
}

func TestTeamDuplicateLoopConflictDetection(t *testing.T) {
	tasks := []*TeamTask{
		{ID: "t1", Title: "實作前端頁面與互動", BotID: "frontend-engineer", Status: "todo"},
		{ID: "t2", Title: "實作前端頁面與互動", BotID: "frontend-engineer", Status: "todo"},
		{ID: "t3", Title: "整合驗證與測試", BotID: "verification-engineer", Status: "todo", DependsOn: []string{"t2"}},
	}
	kept, warnings := dedupeTeamTasks(tasks)
	if len(kept) != 2 || len(warnings) == 0 {
		t.Fatalf("dedupe kept=%d warnings=%v", len(kept), warnings)
	}
	if kept[1].DependsOn[0] != "t1" {
		t.Fatalf("dep remap failed: %v", kept[1].DependsOn)
	}
	cycle := []*TeamTask{
		{ID: "a", DependsOn: []string{"b"}},
		{ID: "b", DependsOn: []string{"a"}},
	}
	if err := validateTeamDAG(cycle); err == nil {
		t.Fatal("cycle not detected")
	}
	x := &TeamTask{ID: "x", Files: []string{"main.go", "api.go"}}
	y := &TeamTask{ID: "y", Files: []string{"api.go"}}
	if cf := filesConflict(x, y); len(cf) != 1 || cf[0] != "api.go" {
		t.Fatalf("file conflict=%v", cf)
	}
}

func TestTeamWebAPIAndSSE(t *testing.T) {
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "0")
	ws, h := testWeb(t)
	if rec := webReq(h, "GET", "/api/team", "", ""); rec.Code != 401 {
		t.Fatalf("team no-token code=%d", rec.Code)
	}
	rec := webReq(h, "POST", "/api/team",
		`{"goal":"開發監控頁面，前端 Next.js，後端 Spring Boot","group":"engineering-team","parallel":3}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("create team code=%d body=%s", rec.Code, rec.Body)
	}
	var resp struct {
		Run *TeamRun `json:"run"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.Run == nil {
		t.Fatalf("resp err=%v body=%s", err, rec.Body)
	}
	run := ws.app.waitTeam(resp.Run.ID, 60*time.Second)
	if run.Status != "completed" {
		t.Fatalf("web team status=%s", run.Status)
	}
	// board + history replay via SSE (finished run replays persisted messages)
	rec = webReq(h, "GET", "/api/team/"+run.ID, "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "團隊彙整") {
		t.Fatalf("board code=%d", rec.Code)
	}
	rec = webReq(h, "GET", "/api/team/"+run.ID+"/events", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "event: message") ||
		!strings.Contains(rec.Body.String(), "event: done") {
		t.Fatalf("sse replay code=%d body=%.200s", rec.Code, rec.Body)
	}
	// page contains team tab
	rec = webReq(h, "GET", "/?ui=old&token="+testWebToken, "", "")
	if !strings.Contains(rec.Body.String(), "團隊協作") || !strings.Contains(rec.Body.String(), "共享任務板") {
		t.Fatal("team UI missing from page")
	}
}
