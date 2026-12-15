package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInterruptPushPopResume(t *testing.T) {
	a, buf := testApp(t)
	arch, _ := FindBot(a.store.Home, "architect")
	current, err := a.prepareTask(arch, "long design work", nil, "", execOptions{source: "run"})
	if err != nil {
		t.Fatal(err)
	}
	a.store.Save()
	if err := a.cmdInterrupt([]string{"architect", "--demo", "urgent: prod is down"}); err != nil {
		t.Fatal(err)
	}
	if len(a.store.State.Checkpoints) != 1 {
		t.Fatalf("checkpoints=%d", len(a.store.State.Checkpoints))
	}
	cp := a.store.State.Checkpoints[0]
	if cp.Status != "popped" || cp.TaskID != current.ID || cp.UrgentTaskID == "" {
		t.Fatalf("checkpoint=%+v", cp)
	}
	if current.Status != "Completed" || current.Attempts < 2 || !strings.Contains(current.Objective, "Resumed after interrupt") {
		t.Fatalf("resumed task status=%s attempts=%d objective=%q", current.Status, current.Attempts, current.Objective)
	}
	out := buf.String()
	if !strings.Contains(out, "stack push") || !strings.Contains(out, "stack pop") {
		t.Fatalf("push/pop not reported: %s", out)
	}
	// no running task: urgent only, says so
	buf.Reset()
	if err := a.cmdInterrupt([]string{"assistant", "--demo", "quick question"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "no running task") {
		t.Fatalf("expected no-running-task note: %s", buf.String())
	}
	// depth limit: seed 5 pushed checkpoints
	for i := 0; i < 5; i++ {
		a.store.State.Checkpoints = append(a.store.State.Checkpoints, &Checkpoint{
			ID: a.store.NextID("ckpt"), BotID: "architect", TaskID: "task-x", Status: "pushed", Depth: i + 1})
	}
	another, _ := a.prepareTask(arch, "more work", nil, "", execOptions{source: "run"})
	_ = another
	if err := a.cmdInterrupt([]string{"architect", "--demo", "one too many"}); err == nil ||
		!strings.Contains(err.Error(), "depth limit") {
		t.Fatalf("expected depth limit refusal, got %v", err)
	}
}

func TestTrustPromoteDemoteRevokeGate(t *testing.T) {
	a, _ := testApp(t)
	arch, _ := FindBot(a.store.Home, "architect")
	if got := a.trustLevel("architect"); got != "supervised-write" {
		t.Fatalf("default trust=%s want supervised-write", got)
	}
	// 3 approvals promote supervised -> autonomous
	for i := 0; i < 3; i++ {
		task, err := a.executeTask(arch, "design piece", nil, "", true)
		if err != nil {
			t.Fatal(err)
		}
		if err := a.cmdTrust([]string{"approve", task.ID}); err != nil {
			t.Fatal(err)
		}
	}
	if got := a.trustLevel("architect"); got != "autonomous" {
		t.Fatalf("after 3 approvals trust=%s want autonomous", got)
	}
	// reject demotes one level
	task, _ := a.executeTask(arch, "risky piece", nil, "", true)
	if err := a.cmdTrust([]string{"reject", task.ID}); err != nil {
		t.Fatal(err)
	}
	if got := a.trustLevel("architect"); got != "supervised-write" {
		t.Fatalf("after reject trust=%s", got)
	}
	// revoke -> propose-only; worktree task needs approval + prefix gate fields
	if err := a.cmdTrust([]string{"revoke", "architect"}); err != nil {
		t.Fatal(err)
	}
	repo := testGitRepo(t)
	wt, err := a.executeTaskOpts(arch, "change code", nil, "", execOptions{
		forceDemo: true, worktree: true, repo: repo, waiveEvidence: "demo"})
	if err != nil {
		t.Fatal(err)
	}
	if wt.TrustLevel != "propose-only" || !wt.NeedsApproval {
		t.Fatalf("propose-only gate not applied: %+v", wt)
	}
	a.syncInbox()
	found := false
	for _, it := range a.store.State.Inbox {
		if it.TaskID == wt.ID && it.Kind == "approval" && it.Status == "open" {
			found = true
		}
	}
	if !found {
		t.Fatal("needs-approval inbox item missing")
	}
	if err := a.cmdTrust([]string{"approve", wt.ID}); err != nil {
		t.Fatal(err)
	}
	if wt.NeedsApproval || !wt.Approved {
		t.Fatalf("approval did not clear gate: %+v", wt)
	}
	// double verdict refused
	if err := a.cmdTrust([]string{"approve", wt.ID}); err == nil {
		t.Fatal("expected double-verdict refusal")
	}
}

func TestEvidenceGatePassFailWaiver(t *testing.T) {
	a, _ := testApp(t)
	bot, _ := FindBot(a.store.Home, "python-engineer")
	repo := testGitRepo(t)
	// passing evidence command
	okTask, err := a.executeTaskOpts(bot, "add feature", nil, "", execOptions{
		forceDemo: true, worktree: true, repo: repo, evidenceCmd: "true"})
	if err != nil || okTask.Status != "Completed" || evidenceLabel(okTask) != "command" {
		t.Fatalf("evidence pass: status=%s label=%s err=%v", okTask.Status, evidenceLabel(okTask), err)
	}
	// failing evidence command -> Failed with evidence attached
	failTask, _ := a.executeTaskOpts(bot, "add broken feature", nil, "", execOptions{
		forceDemo: true, worktree: true, repo: repo, evidenceCmd: "echo tests failed; false"})
	if failTask.Status != "Failed" || len(failTask.Evidence) == 0 ||
		!strings.Contains(failTask.Evidence[0].Detail, "tests failed") {
		t.Fatalf("evidence fail: status=%s evidence=%+v", failTask.Status, failTask.Evidence)
	}
	// no diff, no cmd, no waiver -> WaitingForHuman, then evidence add completes
	waitTask, _ := a.executeTaskOpts(bot, "change nothing", nil, "", execOptions{
		forceDemo: true, worktree: true, repo: repo})
	if waitTask.Status != "WaitingForHuman" || evidenceLabel(waitTask) != "missing" {
		t.Fatalf("missing evidence: status=%s label=%s", waitTask.Status, evidenceLabel(waitTask))
	}
	if err := a.cmdEvidence([]string{"add", waitTask.ID, "--note", "manually verified, no code change needed"}); err != nil {
		t.Fatal(err)
	}
	if waitTask.Status != "Completed" || evidenceLabel(waitTask) != "note" {
		t.Fatalf("after evidence add: status=%s label=%s", waitTask.Status, evidenceLabel(waitTask))
	}
	// waiver recorded
	waived, err := a.executeTaskOpts(bot, "docs only", nil, "", execOptions{
		forceDemo: true, worktree: true, repo: repo, waiveEvidence: "docs only, not tested"})
	if err != nil || waived.Status != "Completed" || evidenceLabel(waived) != "waiver" {
		t.Fatalf("waiver: status=%s label=%s err=%v", waived.Status, evidenceLabel(waived), err)
	}
	// conversational task records result evidence
	chat, err := a.executeTask(bot, "explain recursion", nil, "", true)
	if err != nil || evidenceLabel(chat) != "result" {
		t.Fatalf("chat evidence label=%s err=%v", evidenceLabel(chat), err)
	}
}

func TestBudgetRefuseAndRoutingFallback(t *testing.T) {
	a, _ := testApp(t)
	t.Setenv("HERDINGCATS_DEMO_TOKENS", "600")
	bot, _ := FindBot(a.store.Home, "assistant")
	if err := a.cmdBudget([]string{"set", "--per-day", "1000", "--per-task", "10000"}); err != nil {
		t.Fatal(err)
	}
	// first task uses 600, second 600 (today 1200), third refused before running
	for i := 0; i < 2; i++ {
		task, err := a.executeTask(bot, "question", nil, "", true)
		if err != nil || task.Status != "Completed" {
			t.Fatalf("task %d status=%s err=%v", i, task.Status, err)
		}
		if task.Usage == nil || task.Usage.Source != "demo-simulated" {
			t.Fatalf("demo usage not labeled simulated: %+v", task.Usage)
		}
	}
	refused, err := a.executeTask(bot, "one too many", nil, "", true)
	if err == nil || !strings.Contains(err.Error(), "budget exceeded") {
		t.Fatalf("expected budget refusal, got task=%+v err=%v", refused, err)
	}
	found := false
	for _, it := range a.store.State.Inbox {
		if it.Kind == "budget" && it.TaskID == refused.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("budget inbox item missing")
	}
	// per-task budget: fresh app, tiny per-task limit
	a2, _ := testApp(t)
	if err := a2.cmdBudget([]string{"set", "--per-task", "100"}); err != nil {
		t.Fatal(err)
	}
	over, _ := a2.executeTask(bot, "expensive", nil, "", true)
	if over.Status != "Failed" || !strings.Contains(over.Error, "per-task") {
		t.Fatalf("per-task budget: status=%s error=%q", over.Status, over.Error)
	}
	// routing: cheap model fails (simulated), expensive succeeds
	a3, _ := testApp(t)
	t.Setenv("HERDINGCATS_DEMO_FAIL_MODELS", "cheap-model")
	routed := &Bot{ID: "assistant", Name: "Assistant", Model: "cheap-model",
		Models: []string{"cheap-model", "expensive-model"}}
	task, err := a3.executeTaskOpts(routed, "hard question", nil, "", execOptions{forceDemo: true, route: "cheap-first"})
	if err != nil || task.Status != "Completed" || task.Model != "expensive-model" || len(task.ModelAttempts) != 2 {
		t.Fatalf("routing: status=%s model=%s attempts=%+v err=%v", task.Status, task.Model, task.ModelAttempts, err)
	}
	// bot.yaml model list parsing
	b, err := ParseBotYAML([]byte("apiVersion: herdingcats/v1\nkind: Bot\nmetadata:\n  id: x-bot\n  name: X\nspec:\n  runtime:\n    model: [cheap, expensive]\n"), "")
	if err != nil || len(b.Models) != 2 || b.Model != "cheap" {
		t.Fatalf("model list parse: %+v err=%v", b, err)
	}
}

func TestPatrolSilentVsAnomaly(t *testing.T) {
	a, buf := testApp(t)
	if err := a.cmdPatrol([]string{"create", "--name", "morning", "--cron", "0 9 * * 1-5", "--check", "failed-tasks"}); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	if err := a.cmdPatrol([]string{"run", "morning"}); err != nil {
		t.Fatal(err)
	}
	if len(a.store.State.PatrolRuns) != 1 || a.store.State.PatrolRuns[0].Result != "ok" {
		t.Fatalf("patrol runs=%+v", a.store.State.PatrolRuns)
	}
	if len(a.store.State.Inbox) != 0 {
		t.Fatalf("silent patrol created inbox items: %+v", a.store.State.Inbox)
	}
	// anomaly: a failed task appears, patrol with investigator bot
	failed := &Task{ID: a.store.NextID("task"), BotID: "architect", Objective: "boom",
		Status: "Failed", Error: "kaboom", Attempts: 1, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	a.store.State.Tasks = append(a.store.State.Tasks, failed)
	if err := a.cmdPatrol([]string{"create", "--name", "watcher", "--cron", "0 * * * *", "--check", "failed-tasks", "--bot", "assistant"}); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	if err := a.cmdPatrol([]string{"run", "watcher", "--demo"}); err != nil {
		t.Fatal(err)
	}
	run := a.store.State.PatrolRuns[len(a.store.State.PatrolRuns)-1]
	if run.Result != "anomaly" || run.InboxID == "" || run.TaskID == "" {
		t.Fatalf("anomaly run=%+v", run)
	}
	// stale branches check on a real repo (fresh branch = ok)
	repo := testGitRepo(t)
	if err := a.cmdPatrol([]string{"create", "--name", "branches", "--cron", "0 9 * * 1", "--check", "git-stale-branches", "--repo", repo, "--days", "3650"}); err != nil {
		t.Fatal(err)
	}
	if err := a.cmdPatrol([]string{"run", "branches"}); err != nil {
		t.Fatal(err)
	}
	last := a.store.State.PatrolRuns[len(a.store.State.PatrolRuns)-1]
	if last.Result != "ok" {
		t.Fatalf("stale branches run=%+v", last)
	}
	// jira-overdue without config = error, capability-checked
	os.Unsetenv("HERDINGCATS_JIRA_URL")
	if err := a.cmdPatrol([]string{"create", "--name", "jira", "--cron", "0 9 * * 1-5", "--check", "jira-overdue"}); err != nil {
		t.Fatal(err)
	}
	if err := a.cmdPatrol([]string{"run", "jira"}); err != nil {
		t.Fatal(err)
	}
	last = a.store.State.PatrolRuns[len(a.store.State.PatrolRuns)-1]
	if last.Result != "error" {
		t.Fatalf("jira patrol run=%+v", last)
	}
	_ = filepath.Join
}
