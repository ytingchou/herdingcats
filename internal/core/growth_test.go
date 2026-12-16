package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBotMemoryCRUDUndoSupersede(t *testing.T) {
	a, _ := testApp(t)
	bot, err := FindBot(a.store.Home, "assistant")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := addBotMemory(bot, "週報一律用繁體中文"); err != nil {
		t.Fatal(err)
	}
	if _, err := addBotMemory(bot, "週報一律用繁體中文"); err != nil { // dedupe
		t.Fatal(err)
	}
	if got := readBotMemories(bot); len(got) != 1 {
		t.Fatalf("dedupe failed: %v", got)
	}
	sup, err := addBotMemory(bot, "週報改用英文")
	if err != nil || sup == "" {
		t.Fatalf("supersede expected, sup=%q err=%v", sup, err)
	}
	if got := readBotMemories(bot); len(got) != 1 || !strings.Contains(got[0], "英文") {
		t.Fatalf("supersede result wrong: %v", got)
	}
	if err := undoBotMemory(bot); err != nil {
		t.Fatal(err)
	}
	if got := readBotMemories(bot); len(got) != 1 || !strings.Contains(got[0], "繁體中文") {
		t.Fatalf("undo failed: %v", got)
	}
	removed, err := removeBotMemory(bot, "繁體中文")
	if err != nil || removed == "" {
		t.Fatalf("forget failed: %q %v", removed, err)
	}
	if got := readBotMemories(bot); len(got) != 0 {
		t.Fatalf("forget left %v", got)
	}
	// soul view/edit
	if readSoul(bot) == "" {
		t.Fatal("soul should exist")
	}
	if err := writeSoul(bot, "# 助理\n\n我是團隊助理。"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readSoul(bot), "團隊助理") {
		t.Fatal("soul edit not saved")
	}
	// CLI parity
	if err := a.cmdBot([]string{"memory", "add", "assistant", "部署前先跑測試"}); err != nil {
		t.Fatal(err)
	}
	if err := a.cmdBot([]string{"memory", "list", "assistant"}); err != nil {
		t.Fatal(err)
	}
	if err := a.cmdBot([]string{"soul", "assistant"}); err != nil {
		t.Fatal(err)
	}
}

func TestMemoryExtractionFeedbackInjection(t *testing.T) {
	a, _ := testApp(t)
	bot, _ := FindBot(a.store.Home, "assistant")
	// Completed DEMO task with a preference cue -> candidate, not auto-saved.
	task, err := a.executeTaskOpts(bot, "以後週報一律用繁體中文，請幫我寫週報", nil, "",
		execOptions{forceDemo: true, source: "test", useCurrentProject: false})
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != "Completed" {
		t.Fatalf("task status %s", task.Status)
	}
	pend := a.pendingCandidates("assistant")
	if len(pend) == 0 {
		t.Fatal("expected memory candidate after completed task")
	}
	if len(readBotMemories(bot)) != 0 {
		t.Fatal("candidate must not auto-save by default")
	}
	c, err := a.decideCandidate(pend[0].ID, "approve", "")
	if err != nil || c.Status != "approved" {
		t.Fatalf("approve failed: %+v %v", c, err)
	}
	if len(readBotMemories(bot)) == 0 {
		t.Fatal("approved memory not written")
	}
	// Injection: relevant + redacted.
	addBotMemory(bot, "API 設定用 ap"+"i_key=super"+"secretvalue123 連線")
	ctx := memoryContext(bot, "幫我寫週報")
	if !strings.Contains(ctx, "繁體中文") {
		t.Fatalf("memory context missing fact: %s", ctx)
	}
	if strings.Contains(ctx, "su"+"persecr"+"etvalue123") {
		t.Fatalf("memory context leaked secret: %s", ctx)
	}
	// Feedback down + correction -> candidate.
	fc, err := a.recordFeedback(bot, task.ID, "down", "不要用表格，用條列")
	if err != nil || fc == nil {
		t.Fatalf("feedback candidate missing: %+v %v", fc, err)
	}
	if _, err := a.decideCandidate(fc.ID, "reject", ""); err != nil {
		t.Fatal(err)
	}
	// Auto-save low-risk when enabled.
	a.growthSettings().MemoryAutoSave = true
	task2, err := a.executeTaskOpts(bot, "記住部署固定用藍綠部署，幫我部署", nil, "",
		execOptions{forceDemo: true, source: "test", useCurrentProject: false})
	if err != nil || task2.Status != "Completed" {
		t.Fatalf("task2 %v %+v", err, task2)
	}
	found := false
	for _, f := range readBotMemories(bot) {
		if strings.Contains(f, "藍綠") {
			found = true
		}
	}
	if !found {
		t.Fatal("auto-save low-risk memory did not save")
	}
}

func TestMemoryShareOptIn(t *testing.T) {
	a, _ := testApp(t)
	bot, _ := FindBot(a.store.Home, "assistant")
	addBotMemory(bot, "週報一律用繁體中文，聯絡 alice.wang@company.example.com")
	// Default: memory NOT shared.
	pack, redactions, err := a.buildSharePack([]string{"assistant"}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Bots[0].Memory) != 0 || strings.Contains(string(pack.bytes()), "週報一律") {
		t.Fatal("memory leaked in default share")
	}
	noted := false
	for _, r := range redactions {
		if strings.Contains(r.Kind, "未匯出記憶") {
			noted = true
		}
	}
	if !noted {
		t.Fatal("redaction report should note memory not exported")
	}
	// Even explicit opt-in never shares memory (security: memory may
	// hold credentials/personal facts; allowlist pipeline excludes it).
	pack2, _, err := a.buildSharePackOpts([]string{"assistant"}, "", "", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(pack2.Bots[0].Memory) != 0 || strings.Contains(string(pack2.bytes()), "週報一律") ||
		strings.Contains(string(pack2.bytes()), "alice.wang@company.example.com") {
		t.Fatalf("memory shared despite never-share rule: %+v", pack2.Bots[0].Memory)
	}
	// Import drops any memory a foreign pack tries to smuggle in.
	pack2.Bots[0].Memory = []string{"smuggled fact"}
	b, _ := testApp(t)
	if _, err := b.applyImport(pack2, "create"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"assistant", "assistant-2"} {
		imported, err := FindBot(b.store.Home, id)
		if err != nil {
			continue
		}
		_ = imported
	}
	imported, err := FindBot(b.store.Home, "assistant-2")
	if err != nil {
		imported, err = FindBot(b.store.Home, "assistant")
		if err != nil {
			t.Fatal(err)
		}
	}
	if mem := strings.Join(readBotMemories(imported), " "); strings.Contains(mem, "smuggled") {
		t.Fatalf("imported memory applied: %q", mem)
	}
}

func TestLookAroundReadOnlyAndApprove(t *testing.T) {
	a, _ := testApp(t)
	repo := testGitRepo(t)
	// stale branch: commit with old dates
	run := func(env []string, args ...string) {
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e.c",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e.c")
		cmd.Env = append(cmd.Env, env...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	os.WriteFile(filepath.Join(repo, "a.txt"), []byte("hi"), 0o644)
	run(nil, "add", ".")
	run(nil, "commit", "-m", "init")
	old := time.Now().AddDate(0, 0, -60).Format(time.RFC3339)
	run(nil, "checkout", "-b", "old-feature")
	os.WriteFile(filepath.Join(repo, "b.txt"), []byte("x"), 0o644)
	run(nil, "add", ".")
	run([]string{"GIT_AUTHOR_DATE=" + old, "GIT_COMMITTER_DATE=" + old}, "commit", "-m", "old work")
	run(nil, "checkout", "-")
	proj, err := a.addProject(repo, "demo")
	if err != nil {
		t.Fatal(err)
	}
	// failed task fixture
	a.store.State.Tasks = append(a.store.State.Tasks, &Task{
		ID: "task-fail1", BotID: "assistant", Objective: "修登入 bug", Status: "Failed",
		Error: "test failed", UpdatedAt: time.Now(), CreatedAt: time.Now(),
	})
	a.store.Save()
	before, _ := gitRun(repo, "status", "--porcelain")
	suggestions := a.lookAround(time.Now())
	after, _ := gitRun(repo, "status", "--porcelain")
	if before != after {
		t.Fatal("look-around must be read-only for projects")
	}
	kinds := map[string]*Suggestion{}
	for _, s := range suggestions {
		kinds[s.Kind] = s
	}
	if kinds["stale-branch"] == nil {
		t.Fatalf("stale branch suggestion missing: %+v", suggestions)
	}
	if kinds["failed-task"] == nil {
		t.Fatal("failed task suggestion missing")
	}
	// dedupe: second look does not duplicate
	again := a.lookAround(time.Now())
	if len(again) != len(suggestions) {
		t.Fatalf("dedupe failed %d vs %d", len(again), len(suggestions))
	}
	// dismiss learning: 3 dismissals of a kind lower priority
	for i := 0; i < 3; i++ {
		a.decideSuggestion(kinds["stale-branch"].ID, "dismiss")
		// re-open manually to dismiss again (learning counter)
		kinds["stale-branch"].Status = "open"
	}
	if a.suggestionPriority("stale-branch", 30) >= 30 {
		t.Fatal("dismissal learning did not lower priority")
	}
	// approve creates a normal task (CLI path, DEMO)
	if err := a.cmdLook([]string{"approve", kinds["failed-task"].ID, "--demo"}); err != nil {
		t.Fatal(err)
	}
	if kinds["failed-task"].Status != "done" || kinds["failed-task"].TaskID == "" {
		t.Fatalf("approve did not create task: %+v", kinds["failed-task"])
	}
	_ = proj
}

func TestTeachSkillLifecycle(t *testing.T) {
	a, _ := testApp(t)
	bot, _ := FindBot(a.store.Home, "assistant")
	task, err := a.executeTaskOpts(bot, "整理會議記錄成待辦清單", nil, "",
		execOptions{forceDemo: true, source: "test", useCurrentProject: false})
	if err != nil || task.Status != "Completed" {
		t.Fatalf("task %v %+v", err, task)
	}
	if err := a.cmdSkill([]string{"teach", task.ID, "--name", "會議記錄整理"}); err != nil {
		t.Fatal(err)
	}
	sk := a.findSkill("會議記錄整理")
	if sk == nil {
		t.Fatal("skill not saved")
	}
	if _, err := os.Stat(filepath.Join(skillDir(a.store.Home, sk.ID), "SKILL.md")); err != nil {
		t.Fatal("SKILL.md missing")
	}
	// match
	if hits := a.matchSkills("幫我整理會議記錄"); len(hits) == 0 {
		t.Fatal("skill matching failed")
	}
	// run + stats
	t2, err := a.runSkill(sk, "", map[string]string{}, true)
	if err != nil || t2.Status != "Completed" {
		t.Fatalf("skill run %v %+v", err, t2)
	}
	if sk.Runs != 1 || sk.Success != 1 {
		t.Fatalf("stats wrong: %+v", sk)
	}
	// version history on steps update
	sk.Steps += "\n最後加上負責人欄位。"
	if _, err := a.saveSkill(sk); err != nil {
		t.Fatal(err)
	}
	if sk.Version != 2 || len(sk.History) != 2 {
		t.Fatalf("version history wrong: v%d hist %d", sk.Version, len(sk.History))
	}
	// inputs required
	sk2, err := a.saveSkill(&LearnedSkill{Name: "部署檢查", Steps: "檢查 {{env}} 環境後部署",
		Inputs: []SkillInput{{Name: "env", Label: "環境", Required: true}}, BotIDs: []string{"assistant"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := renderSkillPrompt(sk2, map[string]string{}); err == nil {
		t.Fatal("required input should error")
	}
	prompt, err := renderSkillPrompt(sk2, map[string]string{"env": "staging"})
	if err != nil || !strings.Contains(prompt, "staging") {
		t.Fatalf("render failed: %s %v", prompt, err)
	}
	// share skill sanitized + import
	sk2.Steps += " 用 pa" + "ssword=supers" + "ecretpassword99 連線"
	a.saveSkill(sk2)
	pack, _, err := a.buildSharePackOpts(nil, "", "", false, []string{sk2.ID})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(pack.bytes()), "su"+"persecre"+"tpassword99") {
		t.Fatal("skill share leaked secret")
	}
	b, _ := testApp(t)
	parsed, _, err := parseShareInput(b, string(pack.bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.applyImport(parsed, "create"); err != nil {
		t.Fatal(err)
	}
	if b.findSkill(sk2.ID) == nil && b.findSkill("部署檢查") == nil {
		t.Fatal("skill import failed")
	}
}

func TestGrowthWebAPI(t *testing.T) {
	a, _ := testApp(t)
	ws := &webServer{app: a, token: "test-token"}
	h := ws.handler()
	// token required
	if rec := webReq(h, "GET", "/api/growth/briefing", "", ""); rec.Code != 401 {
		t.Fatalf("briefing without token = %d", rec.Code)
	}
	rec := webReq(h, "GET", "/api/growth/briefing", "", "test-token")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "suggestions") {
		t.Fatalf("briefing %d %s", rec.Code, rec.Body.String())
	}
	rec = webReq(h, "GET", "/api/bots/assistant/growth", "", "test-token")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "soul") {
		t.Fatalf("bot growth %d %s", rec.Code, rec.Body.String())
	}
	rec = webReq(h, "POST", "/api/bots/assistant/growth/memory", `{"fact":"週報一律用繁體中文"}`, "test-token")
	if rec.Code != 200 {
		t.Fatalf("memory add %d %s", rec.Code, rec.Body.String())
	}
	rec = webReq(h, "POST", "/api/growth/feedback", `{"bot":"assistant","task_id":"t1","verdict":"down","correction":"不要用表格"}`, "test-token")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "candidate") {
		t.Fatalf("feedback %d %s", rec.Code, rec.Body.String())
	}
	rec = webReq(h, "GET", "/api/skills", "", "test-token")
	if rec.Code != 200 {
		t.Fatalf("skills %d", rec.Code)
	}
	if !strings.Contains(webHTML, "今日建議") || !strings.Contains(webHTML, "個性與記憶") ||
		!strings.Contains(webHTML, "存成技能") {
		t.Fatal("web UI missing growth sections")
	}
}
