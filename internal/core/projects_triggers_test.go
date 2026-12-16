package core

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProjectBindDetectContextAndWorktreeDefault(t *testing.T) {
	a, _ := testApp(t)
	repo := testGitRepo(t)
	os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module x\n"), 0o644)
	planted := fakeCred(t)
	os.WriteFile(filepath.Join(repo, "AGENTS.md"), []byte("# 規範\n跑 go test，"+apiKeyWord()+"="+planted+" 不要外洩\n"), 0o644)
	os.WriteFile(filepath.Join(repo, "README.md"), []byte("# My App\n說明\n"), 0o644)
	p, err := a.addProject(repo, "我的專案")
	if err != nil {
		t.Fatal(err)
	}
	if !p.Git || p.Branch == "" || !p.HasAgents || !p.HasReadme {
		t.Fatalf("detect: %+v", p)
	}
	foundGo := false
	for _, s := range p.Stack {
		if s == "Go" {
			foundGo = true
		}
	}
	if !foundGo || a.currentProject().ID != p.ID {
		t.Fatalf("stack/current: %+v", p)
	}
	p.Notes = append(p.Notes, "部署前先問我")
	ctx := a.projectContext(p)
	if !strings.Contains(ctx, "跑 go test") || !strings.Contains(ctx, "部署前先問我") {
		t.Fatalf("context missing conventions/notes:\n%s", ctx)
	}
	if strings.Contains(ctx, planted) {
		t.Fatal("secret leaked into project context")
	}
	// code-changing ask in git project -> worktree default + project recorded
	bot, _ := FindBot(a.store.Home, "architect")
	task, err := a.executeTaskOpts(bot, "修登入 bug", nil, "", execOptions{source: "ask", useCurrentProject: true})
	if err != nil {
		t.Fatal(err)
	}
	if task.ProjectID != p.ID || task.Worktree == "" || task.WorkDir != task.Worktree {
		t.Fatalf("worktree default: %+v", task)
	}
	// opt-out + non-code task -> cwd = project path
	task2, err := a.executeTaskOpts(bot, "修登入 bug", nil, "", execOptions{source: "ask", useCurrentProject: true, noWorktree: true})
	if err != nil {
		t.Fatal(err)
	}
	if task2.Worktree != "" || task2.WorkDir != p.Path {
		t.Fatalf("opt-out cwd: %+v", task2)
	}
	// invalid paths
	if _, err := a.addProject(filepath.Join(repo, "nope"), ""); err == nil {
		t.Fatal("missing folder should error")
	}
	if _, err := a.addProject(filepath.Join(repo, "go.mod"), ""); err == nil {
		t.Fatal("file path should error")
	}
}

func TestFileTriggerDebounceCooldownIgnoreLoop(t *testing.T) {
	a, _ := testApp(t)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "node_modules"), 0o755)
	p, err := a.addProject(dir, "proj")
	if err != nil {
		t.Fatal(err)
	}
	trig, _, err := a.createTrigger(&Trigger{Name: "改了就測", Type: "file", ProjectID: p.ID,
		Include: []string{"*.go"}, BotID: "verification-engineer",
		Prompt: "{{file}} 改了，跑測試", CooldownSec: 300, DebounceSec: 2, MaxRunsPerDay: 5}, false)
	if err != nil {
		t.Fatal(err)
	}
	if trig.Enabled {
		t.Fatal("trigger must default disabled")
	}
	// dry-run renders template, no task
	before := len(a.store.State.Tasks)
	r, _ := a.fireTrigger(trig, "試跑", map[string]string{"file": "main.go"}, true)
	if r.Status != "dry-run" || !strings.Contains(r.Detail, "main.go 改了") || len(a.store.State.Tasks) != before {
		t.Fatalf("dry-run: %+v", r)
	}
	trig.Enabled = true
	now := time.Now()
	a.pollTriggers(now) // baseline
	// ignored dir change does not fire
	os.WriteFile(filepath.Join(dir, "node_modules", "x.go"), []byte("x"), 0o644)
	if runs := a.pollTriggers(now.Add(10 * time.Second)); len(runs) != 0 {
		t.Fatalf("ignored change fired: %+v", runs)
	}
	// real change: debounce holds, then fires once
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main // v2\n"), 0o644)
	if runs := a.pollTriggers(now.Add(11 * time.Second)); len(runs) != 0 {
		t.Fatalf("debounce should hold: %+v", runs)
	}
	runs := a.pollTriggers(now.Add(14 * time.Second))
	if len(runs) != 1 || runs[0].Status != "completed" || runs[0].TaskID == "" {
		t.Fatalf("file trigger fire: %+v", runs)
	}
	// second change inside cooldown -> skipped (loop protection)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main // v3\n"), 0o644)
	a.pollTriggers(now.Add(15 * time.Second))
	runs = a.pollTriggers(now.Add(18 * time.Second))
	if len(runs) != 1 || runs[0].Status != "skipped" {
		t.Fatalf("cooldown skip: %+v", runs)
	}
}

func TestTriggerScheduleJiraGitDedupeAndLimits(t *testing.T) {
	a, _ := testApp(t)
	repo := testGitRepo(t)
	p, _ := a.addProject(repo, "repo")
	// schedule due
	st, _, err := a.createTrigger(&Trigger{Name: "早上整理", Type: "schedule", Cron: "0 9 * * *",
		BotID: "assistant", Prompt: "整理待辦", CooldownSec: 1}, true)
	if err != nil {
		t.Fatal(err)
	}
	st.NextRun = time.Now().Add(-time.Minute)
	runs := a.pollTriggers(time.Now())
	if len(runs) != 1 || runs[0].Status != "completed" || !st.NextRun.After(time.Now()) {
		t.Fatalf("schedule trigger: %+v next=%v", runs, st.NextRun)
	}
	// jira baseline then update dedupe
	issues := []JiraIssue{{Key: "PROJ-1", Summary: "舊票", Updated: "2026-12-15T01:00"}}
	oldFn := jiraSearchFn
	jiraSearchFn = func(string) ([]JiraIssue, error) { return issues, nil }
	defer func() { jiraSearchFn = oldFn }()
	_, _, err = a.createTrigger(&Trigger{Name: "Jira", Type: "jira", Condition: "assignee=currentUser()",
		BotID: "jira-pm", Prompt: "處理 {{ticket}} {{summary}}", CooldownSec: 1}, true)
	if err != nil {
		t.Fatal(err)
	}
	if runs := a.pollTriggers(time.Now()); len(runs) != 0 {
		t.Fatalf("jira baseline should not flood: %+v", runs)
	}
	issues = []JiraIssue{{Key: "PROJ-1", Summary: "舊票", Updated: "2026-12-15T02:00"},
		{Key: "PROJ-2", Summary: "新票", Updated: "2026-12-15T02:00"}}
	runs = a.pollTriggers(time.Now())
	if len(runs) != 2 {
		t.Fatalf("jira new/updated: %+v", runs)
	}
	if runs := a.pollTriggers(time.Now()); len(runs) != 0 {
		t.Fatalf("jira dedupe: %+v", runs)
	}
	// git baseline then new commit
	gt, _, err := a.createTrigger(&Trigger{Name: "Git", Type: "git", ProjectID: p.ID,
		BotID: "code-reviewer", Prompt: "review {{branch}} {{commit}}", CooldownSec: 1}, true)
	if err != nil {
		t.Fatal(err)
	}
	a.pollTriggers(time.Now())
	os.WriteFile(filepath.Join(repo, "new.txt"), []byte("hi\n"), 0o644)
	gitRun(repo, "add", ".")
	// commit with env identity
	os.Setenv("GIT_AUTHOR_NAME", "t")
	os.Setenv("GIT_AUTHOR_EMAIL", "t@e.c")
	os.Setenv("GIT_COMMITTER_NAME", "t")
	os.Setenv("GIT_COMMITTER_EMAIL", "t@e.c")
	if _, err := gitRun(repo, "commit", "-qm", "second"); err != nil {
		t.Fatal(err)
	}
	runs = a.pollTriggers(time.Now())
	found := false
	for _, r := range runs {
		if r.TriggerID == gt.ID && r.Status == "completed" {
			found = true
		}
	}
	if !found {
		t.Fatalf("git trigger: %+v", runs)
	}
	// max runs/day
	mt, _, _ := a.createTrigger(&Trigger{Name: "限次", Type: "webhook", BotID: "assistant",
		Prompt: "hi", CooldownSec: 1, MaxRunsPerDay: 1}, true)
	mt.LastRunAt = time.Now().Add(-time.Hour)
	r1, _ := a.fireTrigger(mt, "webhook", nil, false)
	mt.LastRunAt = time.Now().Add(-time.Hour)
	r2, _ := a.fireTrigger(mt, "webhook", nil, false)
	if r1.Status != "completed" || r2.Status != "skipped" {
		t.Fatalf("max/day: %v %v", r1.Status, r2.Status)
	}
}

func TestProjectsTriggersWebAPI(t *testing.T) {
	a, _ := testApp(t)
	ws := &webServer{app: a, token: testWebToken}
	srv := httptest.NewServer(ws.handler())
	defer srv.Close()
	do := func(method, path, body, token string) (int, map[string]any) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("X-HC-Token", token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}
	if code, _ := do("GET", "/api/projects", "", ""); code != 401 {
		t.Fatalf("projects token required, got %d", code)
	}
	dir := t.TempDir()
	code, out := do("POST", "/api/projects", `{"path":`+jsonStr(dir)+`,"name":"webproj"}`, testWebToken)
	if code != 200 {
		t.Fatalf("add project: %d %v", code, out)
	}
	code, out = do("POST", "/api/triggers",
		`{"name":"webhook測","type":"webhook","bot_id":"assistant","prompt":"收到 {{msg}}"}`, testWebToken)
	if code != 200 {
		t.Fatalf("create trigger: %d %v", code, out)
	}
	plain, _ := out["webhook_token_once"].(string)
	trig, _ := out["trigger"].(map[string]any)
	id, _ := trig["id"].(string)
	if plain == "" || id == "" || trig["enabled"] != false {
		t.Fatalf("webhook trigger defaults: %v", out)
	}
	// webhook wrong token, disabled, then enabled
	if code, _ := do("POST", "/api/webhook/"+id+"?token="+fakeHex(8), `{"msg":"hi"}`, ""); code != 401 {
		t.Fatalf("webhook bad token: %d", code)
	}
	if code, _ := do("POST", "/api/webhook/"+id+"?token="+plain, `{"msg":"hi"}`, ""); code != 409 {
		t.Fatalf("webhook disabled: %d", code)
	}
	do("POST", "/api/triggers/"+id+"/enable", `{}`, testWebToken)
	code, out = do("POST", "/api/webhook/"+id+"?token="+plain, `{"msg":"hi"}`, "")
	if code != 200 {
		t.Fatalf("webhook fire: %d %v", code, out)
	}
	if !strings.Contains(webHTML, "view-projects") || !strings.Contains(webHTML, "view-triggers") ||
		!strings.Contains(webHTML, "檔案改了就跑測試") {
		t.Fatal("UI sections missing")
	}
}

func jsonStr(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
