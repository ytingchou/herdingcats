package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWizardDraftIntents(t *testing.T) {
	a, _ := testApp(t)
	cases := []struct {
		desc, intent, id, tone string
		monitor                bool
	}{
		{"幫我盯 Airflow 有沒有失敗的 DAG", "airflow-watch", "airflow-watcher", "簡潔", true},
		{"每週五幫我整理週報", "weekly-report", "weekly-helper", "親切", true},
		{"幫我 review PR，找 bug 和風險", "pr-review", "pr-review-bot", "專業", false},
		{"盯 Jira 快到期的工單提醒我", "jira-watch", "jira-watcher", "簡潔", true},
		{"幫我寫測試，補齊覆蓋率", "write-tests", "test-writer", "專業", false},
		{"幫我整理會議記錄", "general", "my-helper", "親切", false},
	}
	for _, c := range cases {
		d := a.draftFromDescription(c.desc)
		if d.Intent != c.intent || d.ID != c.id || d.Tone != c.tone {
			t.Errorf("%q: intent=%s id=%s tone=%s, want %s/%s/%s", c.desc, d.Intent, d.ID, d.Tone, c.intent, c.id, c.tone)
		}
		if d.Name == "" || d.Emoji == "" || len(d.AvatarChoices) < 3 || len(d.ColorChoices) < 4 {
			t.Errorf("%q: avatar choices missing: %+v", c.desc, d)
		}
		if d.Soul == "" || !strings.Contains(d.Soul, toneInstruction(d.Tone)) {
			t.Errorf("%q: soul missing tone instruction", c.desc)
		}
		if len(d.Skills) == 0 || len(d.Tools) == 0 || len(d.Examples) == 0 {
			t.Errorf("%q: skills/tools/examples missing", c.desc)
		}
		if d.Model != "inherit" || d.Thinking == "" {
			t.Errorf("%q: model/thinking suggestion missing", c.desc)
		}
		if len(d.Questions) < 3 || len(d.Questions) > 5 {
			t.Errorf("%q: questions=%d, want 3-5", c.desc, len(d.Questions))
		}
		for _, q := range d.Questions {
			if q.Default == "" || len(q.Options) < 2 {
				t.Errorf("%q: question %s lacks default/options", c.desc, q.ID)
			}
		}
		if c.monitor && d.Patrol == nil && d.Trigger == nil {
			t.Errorf("%q: monitor intent should suggest patrol/trigger", c.desc)
		}
		if d.Patrol != nil && d.Patrol.Enabled {
			t.Errorf("%q: patrol suggestion must default off", c.desc)
		}
		if d.Trigger != nil && d.Trigger.Enabled {
			t.Errorf("%q: trigger suggestion must default off", c.desc)
		}
	}
	// group suggestion for known intents
	if d := a.draftFromDescription("幫我盯 Airflow 失敗"); d.GroupID != "data-engineering-team" {
		t.Errorf("group suggestion=%q", d.GroupID)
	}
}

func TestWizardInterviewDefaultsAndAnswers(t *testing.T) {
	a, _ := testApp(t)
	d := a.draftFromDescription("幫我盯 Airflow 有沒有失敗的 DAG")
	applyAnswers(d, nil) // skip everything
	if d.Answers["action"] != "notify" || d.Answers["frequency"] != "daily" {
		t.Fatalf("defaults not applied: %v", d.Answers)
	}
	if d.Patrol == nil || d.Patrol.Cron != "0 9 * * 1-5" || d.Patrol.Enabled {
		t.Fatalf("patrol after defaults: %+v", d.Patrol)
	}
	if !strings.Contains(d.Soul, "使用者偏好") || !strings.Contains(d.Soul, "先通知我") {
		t.Fatalf("soul missing preferences:\n%s", d.Soul)
	}
	// explicit answers change cron + tone, idempotent soul
	applyAnswers(d, map[string]string{"frequency": "hourly", "tone": "幽默", "action": "fix"})
	if d.Patrol.Cron != "0 * * * *" || d.Tone != "幽默" {
		t.Fatalf("answers not applied: cron=%s tone=%s", d.Patrol.Cron, d.Tone)
	}
	if strings.Count(d.Soul, "使用者偏好") != 1 {
		t.Fatalf("soul preferences duplicated:\n%s", d.Soul)
	}
}

func TestWizardCreateFlowAPI(t *testing.T) {
	ws, h := testWeb(t)
	// no token
	if rec := webReq(h, "POST", "/api/bot-wizard/draft", `{"description":"盯 Airflow"}`, ""); rec.Code != 401 {
		t.Fatalf("draft no token code=%d", rec.Code)
	}
	rec := webReq(h, "POST", "/api/bot-wizard/draft", `{"description":"幫我盯 Airflow 有沒有失敗的 DAG"}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("draft code=%d body=%s", rec.Code, rec.Body)
	}
	var dr struct {
		Draft BotDraft `json:"draft"`
		Chips []string `json:"chips"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &dr); err != nil || dr.Draft.Intent != "airflow-watch" || len(dr.Chips) == 0 {
		t.Fatalf("draft resp err=%v intent=%s", err, dr.Draft.Intent)
	}
	d := dr.Draft
	d.Answers = map[string]string{"frequency": "hourly"}
	body, _ := json.Marshal(map[string]any{"draft": d, "with_automation": true})
	rec = webReq(h, "POST", "/api/bot-wizard/create", string(body), testWebToken)
	if rec.Code != 200 {
		t.Fatalf("create code=%d body=%s", rec.Code, rec.Body)
	}
	bot, err := FindBot(ws.app.store.Home, "airflow-watcher")
	if err != nil {
		t.Fatal(err)
	}
	if bot.Emoji != d.Emoji || bot.Color != d.Color || bot.Tone != d.Tone {
		t.Fatalf("appearance not persisted: %+v", bot)
	}
	soul, _ := os.ReadFile(filepath.Join(bot.Dir, "SOUL.md"))
	if !strings.Contains(string(soul), "使用者偏好") {
		t.Fatalf("soul preferences missing:\n%s", soul)
	}
	// automation created disabled
	found := false
	for _, p := range ws.app.store.State.Patrols {
		if p.BotID == bot.ID {
			found = true
			if p.Enabled || p.Cron != "0 * * * *" {
				t.Fatalf("patrol enabled=%v cron=%s, want disabled hourly", p.Enabled, p.Cron)
			}
		}
	}
	if !found {
		t.Fatal("patrol not created")
	}
	// templates list
	rec = webReq(h, "GET", "/api/bot-wizard/templates", "", testWebToken)
	var tr struct {
		Templates []map[string]any `json:"templates"`
		Bots      []map[string]any `json:"bots"`
	}
	json.Unmarshal(rec.Body.Bytes(), &tr)
	if len(tr.Templates) != 17 || len(tr.Bots) != 1 {
		t.Fatalf("templates=%d bots=%d", len(tr.Templates), len(tr.Bots))
	}
}

func TestWizardDuplicateAndClone(t *testing.T) {
	ws, h := testWeb(t)
	a := ws.app
	d := a.draftFromDescription("幫我 review PR")
	if _, _, err := a.createBotFromDraft(d, "", false); err != nil {
		t.Fatal(err)
	}
	// duplicate: 409 + suggested id via API
	body, _ := json.Marshal(map[string]any{"draft": a.draftFromDescription("幫我 review PR")})
	rec := webReq(h, "POST", "/api/bot-wizard/create", string(body), testWebToken)
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), "suggested_id") {
		t.Fatalf("duplicate code=%d body=%s", rec.Code, rec.Body)
	}
	// suffix mode auto-renames
	d2 := a.draftFromDescription("幫我 review PR")
	bot2, _, err := a.createBotFromDraft(d2, "suffix", false)
	if err != nil || bot2.ID != "pr-review-bot-2" {
		t.Fatalf("suffix bot=%v err=%v", bot2, err)
	}
	// clone existing + from template, with appearance
	clone, err := a.cloneBotWizard("code-reviewer", "my-reviewer", "我的審查員", "🦊", "#f3e8ff", "幽默", "")
	if err != nil {
		t.Fatal(err)
	}
	if clone.Name != "我的審查員" || clone.Emoji != "🦊" || clone.Color != "#f3e8ff" || clone.Tone != "幽默" {
		t.Fatalf("clone appearance: %+v", clone)
	}
	if _, err := a.cloneBotWizard("code-reviewer", "my-reviewer", "", "", "", "", ""); err == nil {
		t.Fatal("clone duplicate should error")
	}
	rec = webReq(h, "POST", "/api/bot-wizard/from-template",
		`{"source_id":"weekly-reporter","name":"週報二號","emoji":"🐰","tone":"親切"}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("from-template code=%d body=%s", rec.Code, rec.Body)
	}
	// appearance edit persists + soul tone sync
	upd, err := a.updateBotAppearance("my-reviewer", "🦉", "#dbeafe", "簡潔")
	if err != nil || upd.Emoji != "🦉" || upd.Tone != "簡潔" {
		t.Fatalf("appearance update: %+v err=%v", upd, err)
	}
	soul, _ := os.ReadFile(filepath.Join(upd.Dir, "SOUL.md"))
	if !strings.Contains(string(soul), "語氣（簡潔）") {
		t.Fatalf("soul tone not synced:\n%s", soul)
	}
}

func TestWizardTestDriveAPI(t *testing.T) {
	ws, h := testWeb(t)
	d := ws.app.draftFromDescription("幫我寫測試")
	body, _ := json.Marshal(map[string]any{"draft": d, "task": d.Examples[0]})
	rec := webReq(h, "POST", "/api/bot-wizard/test-drive", string(body), testWebToken)
	if rec.Code != 200 {
		t.Fatalf("test-drive code=%d body=%s", rec.Code, rec.Body)
	}
	var resp struct {
		Job  map[string]any `json:"job"`
		Demo bool           `json:"demo"`
	}
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Job["id"] == nil || !resp.Demo {
		t.Fatalf("test-drive resp=%s", rec.Body)
	}
	// job completes via demo runtime; bot not created yet
	jobID := resp.Job["id"].(string)
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		ws.app.mu.Lock()
		j := ws.app.findJob(jobID)
		status := ""
		if j != nil {
			status = j.Status
		}
		ws.app.mu.Unlock()
		if status == "done" || status == "error" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, err := FindBot(ws.app.store.Home, d.ID); err == nil {
		t.Fatal("test-drive must not create the bot")
	}
}

func TestHomeAggregationCounts(t *testing.T) {
	a, _ := testApp(t)
	a.store.State.EnabledBots = map[string]bool{"assistant": true, "weekly-reporter": true, "cat-helper": true, "architect": true, "python-engineer": true}
	now := time.Now()
	// needs-you: open inbox + pending candidate
	a.store.State.Inbox = append(a.store.State.Inbox, &InboxItem{
		ID: "inbox-1", Kind: "approval", BotID: "architect", Title: "deploy?",
		Status: "open", CreatedAt: now})
	a.store.State.MemoryCandidates = append(a.store.State.MemoryCandidates, &MemoryCandidate{
		ID: "cand-1", BotID: "assistant", Fact: "週報用繁體中文", Status: "pending", CreatedAt: now})
	// running job + waiting queued task + failed resolved-inbox task
	a.store.State.Jobs = append(a.store.State.Jobs, &Job{
		ID: "job-1", TaskID: "task-run", BotID: "python-engineer", Objective: "修 bug",
		Status: "running", LastProgress: "🤔 思考中…", StartedAt: now, UpdatedAt: now})
	a.store.State.Tasks = append(a.store.State.Tasks,
		&Task{ID: "task-run", BotID: "python-engineer", Objective: "修 bug", Status: "Running", CreatedAt: now, UpdatedAt: now},
		&Task{ID: "task-q", BotID: "assistant", Objective: "排隊的事", Status: "Queued", CreatedAt: now, UpdatedAt: now},
		&Task{ID: "task-done", BotID: "assistant", Objective: "做完了", Status: "Completed", CreatedAt: now, UpdatedAt: now},
	)
	// planned: schedule enabled, trigger disabled, patrol enabled
	a.store.State.Schedules = append(a.store.State.Schedules, &Schedule{
		ID: "sched-1", Name: "週五週報", Cron: "0 9 * * 5", BotID: "weekly-reporter",
		Prompt: "寫週報", Enabled: true, NextRun: now.Add(24 * time.Hour), CreatedAt: now})
	a.store.State.Triggers = append(a.store.State.Triggers, &Trigger{
		ID: "trig-1", Name: "改了就測", Type: "file", BotID: "verification-engineer",
		Prompt: "跑測試", Enabled: false, CreatedAt: now})
	a.store.State.Patrols = append(a.store.State.Patrols, &Patrol{
		ID: "patrol-1", Name: "morning", Cron: "0 9 * * 1-5", Check: "failed-tasks",
		Enabled: true, NextRun: now.Add(time.Hour), CreatedAt: now})
	a.store.State.Suggestions = append(a.store.State.Suggestions, &Suggestion{
		ID: "sugg-1", Key: "k", Kind: "failed-task", Title: "處理失敗任務", Why: "原因",
		BotID: "assistant", Prompt: "重做", Priority: 70, Status: "open", CreatedAt: now})
	a.store.Save()

	h := a.buildHome()
	if h.Counts["needs_you"] != 2 || h.Counts["running"] != 1 || h.Counts["waiting"] != 1 || h.Counts["planned"] != 3 {
		t.Fatalf("counts=%v needs=%v running=%v waiting=%v planned=%v",
			h.Counts, h.NeedsYou, h.Running, h.Waiting, h.Planned)
	}
	if len(h.Suggestions) != 1 || len(h.RecentDone) != 1 {
		t.Fatalf("suggestions=%d recent=%d", len(h.Suggestions), len(h.RecentDone))
	}
	if h.Running[0].Emoji == "" || h.Running[0].BotName == "" || h.Running[0].Progress == "" {
		t.Fatalf("running card missing avatar/progress: %+v", h.Running[0])
	}
	// planned: enabled first, disabled labeled
	if !h.Planned[0].Enabled || h.Planned[2].Enabled || !strings.Contains(h.Planned[2].NextRunZh, "停用") {
		t.Fatalf("planned order/labels: %+v", h.Planned)
	}
	// roster states
	states := map[string]string{}
	for _, b := range h.Bots {
		states[b.ID] = b.State
	}
	if states["python-engineer"] != "busy" || states["architect"] != "needs-you" || states["assistant"] != "needs-you" {
		t.Fatalf("roster states=%v", states)
	}
	if h.Health["banner"] == "" || h.Health["demo"] != true {
		t.Fatalf("health=%v", h.Health)
	}
}

func TestHomeInlineActionsAPI(t *testing.T) {
	ws, h := testWeb(t)
	a := ws.app
	now := time.Now()
	a.store.State.Tasks = append(a.store.State.Tasks,
		&Task{ID: "task-q", BotID: "assistant", Objective: "排隊", Status: "Queued", CreatedAt: now, UpdatedAt: now},
		&Task{ID: "task-f", BotID: "assistant", Objective: "失敗的事", Status: "Failed", Error: "boom", CreatedAt: now, UpdatedAt: now})
	a.store.Save()
	if rec := webReq(h, "GET", "/api/home", "", ""); rec.Code != 401 {
		t.Fatalf("home no token code=%d", rec.Code)
	}
	rec := webReq(h, "GET", "/api/home", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"needs_you"`) {
		t.Fatalf("home code=%d body=%s", rec.Code, rec.Body)
	}
	// cancel queued task inline
	rec = webReq(h, "POST", "/api/home/action", `{"kind":"task","id":"task-q","action":"cancel"}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("cancel code=%d body=%s", rec.Code, rec.Body)
	}
	if a.store.FindTask("task-q").Status != "Cancelled" {
		t.Fatalf("task-q status=%s", a.store.FindTask("task-q").Status)
	}
	// retry failed task inline -> new job
	rec = webReq(h, "POST", "/api/home/action", `{"kind":"task","id":"task-f","action":"retry"}`, testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"job"`) {
		t.Fatalf("retry code=%d body=%s", rec.Code, rec.Body)
	}
	// Wait for the retry job so state setup below doesn't race it.
	for _, j := range a.store.State.Jobs {
		if rt := a.jobRT(j.ID); rt != nil {
			<-rt.done
		}
	}
	// inbox approve inline still works through existing API
	a.mu.Lock()
	task, _ := a.prepareTask(mustBot(t, a, "architect"), "deploy?", nil, "", execOptions{source: "run"})
	a.store.Transition(task, "WaitingForHuman")
	a.syncInbox()
	a.mu.Unlock()
	var item *InboxItem
	for _, it := range a.store.State.Inbox {
		if it.TaskID == task.ID && it.Status == "open" {
			item = it
		}
	}
	rec = webReq(h, "POST", "/api/inbox/"+item.ID+"/approve", `{}`, testWebToken)
	if rec.Code != 200 || item.Status != "approved" {
		t.Fatalf("inbox approve code=%d status=%s", rec.Code, item.Status)
	}
	// Approve resumes async (v0.5.3): wait so no goroutine writes into
	// the temp home during cleanup.
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		a.mu.Lock()
		done := task.Status == "Completed"
		a.mu.Unlock()
		if done {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestCLIHomeAndBotNew(t *testing.T) {
	a, buf := testApp(t)
	a.in = strings.NewReader("")
	if err := a.cmdBotNew([]string{"幫我盯 Jira 快到期的工單"}, map[string]string{"yes": "true", "automation": "true"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Jira 守護員") || !strings.Contains(buf.String(), "建立好了") {
		t.Fatalf("bot new output:\n%s", buf.String())
	}
	if _, err := FindBot(a.store.Home, "jira-watcher"); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	if err := a.cmdHomeDashboard(); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"需要你決定", "進行中", "等待中", "已規劃", "Bot 團隊", "Jira 守護員"} {
		if !strings.Contains(out, want) {
			t.Errorf("CLI home missing %q:\n%s", want, out)
		}
	}
	// interactive bot new via piped answers (Enter defaults + name)
	a2, buf2 := testApp(t)
	a2.in = strings.NewReader("\n\n\n\n\n\n\n") // questions, avatar, name, confirm
	if err := a2.cmdBotNew([]string{"幫我整理週報"}, map[string]string{}); err != nil {
		t.Fatal(err)
	}
	if _, err := FindBot(a2.store.Home, "weekly-helper"); err != nil {
		t.Fatalf("interactive bot new: %v\n%s", err, buf2.String())
	}
	// status includes zones
	buf.Reset()
	if err := a.cmdStatus(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "需要你決定") {
		t.Fatalf("status missing zones:\n%s", buf.String())
	}
}

func TestHomeWizardUIStrings(t *testing.T) {
	for _, want := range []string{
		"需要你決定", "進行中", "等待中", "已規劃", "最近完成",
		"建立新 Bot", "幫我盯 Airflow", "試跑範例任務", "全部跳過用預設",
		"回答幾個問題", "全部跳過用預設", "loadHome", "bot-wizard/draft",
		"bot-wizard/create", "bot-wizard/test-drive", "home/action",
		"setInterval", "5000", "avatarHTML", "openAppearance",
	} {
		if !strings.Contains(webHTML, want) {
			t.Errorf("web UI missing %q", want)
		}
	}
}
