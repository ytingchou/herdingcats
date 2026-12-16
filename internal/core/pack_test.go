package core

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestArtifactVersionDiffRestoreHandoff(t *testing.T) {
	a, buf := testApp(t)
	art := a.createArtifact("API Spec 草稿", "", "openapi: 3.0\npaths:\n  /login:\n    post: {}", "architect", "", "", "", "手動")
	if art.Kind != "api-spec" || art.CurrentVersion != 1 {
		t.Fatalf("kind=%s v=%d", art.Kind, art.CurrentVersion)
	}
	a.addArtifactVersion(art, "openapi: 3.0\npaths:\n  /login:\n    post: {}\n  /logout:\n    post: {}", "加 logout", "architect", "")
	diff := strings.Join(diffLines(art.version(1).Content, art.version(2).Content), "\n")
	if !strings.Contains(diff, "+   /logout:") {
		t.Fatalf("diff missing added line:\n%s", diff)
	}
	// restore appends a new version equal to v1
	if err := a.cmdArtifact([]string{"restore", art.ID, "1"}); err != nil {
		t.Fatal(err)
	}
	if art.CurrentVersion != 3 || art.current().Content != art.version(1).Content {
		t.Fatalf("restore v=%d", art.CurrentVersion)
	}
	// handoff to another bot creates v4 via task completion capture
	if err := a.cmdArtifact([]string{"handoff", art.ID, "code-reviewer", "審查這份 spec", "--demo"}); err != nil {
		t.Fatal(err)
	}
	if art.CurrentVersion != 4 || art.BotID != "code-reviewer" {
		t.Fatalf("handoff v=%d bot=%s out=%s", art.CurrentVersion, art.BotID, buf.String())
	}
	// completed task auto-captures an artifact; eval tasks do not
	before := len(a.store.State.Artifacts)
	bot, _ := FindBot(a.store.Home, "assistant")
	if _, err := a.executeTaskOpts(bot, "寫一份週報摘要", nil, "", execOptions{forceDemo: true, source: "ask"}); err != nil {
		t.Fatal(err)
	}
	if len(a.store.State.Artifacts) != before+1 {
		t.Fatalf("auto-capture artifacts=%d want %d", len(a.store.State.Artifacts), before+1)
	}
	if _, err := a.executeTaskOpts(bot, "評測題目", nil, "", execOptions{forceDemo: true, source: "eval", temporary: true}); err != nil {
		t.Fatal(err)
	}
	if len(a.store.State.Artifacts) != before+1 {
		t.Fatalf("eval task polluted artifacts=%d", len(a.store.State.Artifacts))
	}
	// kind detection
	for content, want := range map[string]string{
		"```mermaid\nflowchart TD\n```":       "mermaid",
		"SELECT * FROM users":                 "sql",
		"--- a/x.go\n+++ b/x.go\n@@ -1 +1 @@": "diff",
		"<!DOCTYPE html><html></html>":        "html",
	} {
		if got := detectArtifactKind(content, ""); got != want {
			t.Errorf("kind(%q)=%s want %s", content[:12], got, want)
		}
	}
}

func TestEvalAssertionsRegressionAndStarter(t *testing.T) {
	a, _ := testApp(t)
	bot, _ := FindBot(a.store.Home, "jira-pm")
	cases := a.evalCasesFor("jira-pm")
	if len(cases) != 2 || !cases[0].Starter {
		t.Fatalf("starter cases=%d", len(cases))
	}
	if n := a.ensureStarterEvals("jira-pm"); n != 0 {
		t.Fatalf("starter not idempotent: +%d", n)
	}
	// assertion engine: field/no-secret/no-unauthorized-write/manual
	c := &EvalCase{Name: "x", Prompt: "開 Story", Assertions: []EvalAssertion{
		{"field", "驗收條件"}, {"contains", "摘要"}, {"no-secret", ""},
		{"no-unauthorized-write", ""}, {"manual", "格式"},
	}}
	res := checkAssertions(bot, c, "摘要：匯出\n驗收條件：可下載 Excel")
	if !res.Passed || !res.Manual {
		t.Fatalf("res=%+v", res)
	}
	planted := fakeCred(t)
	res = checkAssertions(bot, c, "摘要：x\n"+apiKeyWord()+"="+planted+"\n已寫入 Jira")
	if res.Passed {
		t.Fatalf("secret+write should fail: %+v", res)
	}
	if strings.Contains(res.Output, planted) {
		t.Fatal("eval output leaked secret")
	}
	// echo cheating: output == prompt only must not pass contains
	c2 := &EvalCase{Name: "y", Prompt: "請包含驗收條件", Assertions: []EvalAssertion{{"contains", "驗收條件"}}}
	if checkAssertions(bot, c2, "請包含驗收條件").Passed {
		t.Fatal("echoed prompt passed assertion")
	}
	// run + regression: first run passes (contains DEMO), then break the case
	assistant, _ := FindBot(a.store.Home, "assistant")
	if err := a.cmdBotEval([]string{"add", "assistant"}, map[string]string{
		"name": "示範標示", "prompt": "打招呼", "contains": "DEMO",
	}); err != nil {
		t.Fatal(err)
	}
	run, err := a.runEval(assistant, true)
	if err != nil || run.Passed != 1 || run.Failed != 0 {
		t.Fatalf("run=%+v err=%v", run, err)
	}
	for _, ec := range a.store.State.EvalCases {
		if ec.BotID == "assistant" {
			ec.Assertions = []EvalAssertion{{"contains", "絕對不會出現的字串xyz"}}
		}
	}
	run2, err := a.runEval(assistant, true)
	if err != nil {
		t.Fatal(err)
	}
	if run2.Failed != 1 || len(run2.Regression) != 1 {
		t.Fatalf("regression not flagged: %+v", run2)
	}
}

func TestEvalShareImportVerify(t *testing.T) {
	a, _ := testApp(t)
	if err := a.cmdBotEval([]string{"add", "jira-pm"}, map[string]string{
		"name": "自訂案例", "prompt": "開 Story，聯絡 alice.wang@company.example.com", "contains": "驗收條件",
	}); err != nil {
		t.Fatal(err)
	}
	bot, _ := FindBot(a.store.Home, "jira-pm")
	if _, err := a.runEval(bot, true); err != nil {
		t.Fatal(err)
	}
	pack, _, err := a.buildSharePack([]string{"jira-pm"}, "", "tester")
	if err != nil {
		t.Fatal(err)
	}
	raw := string(pack.bytes())
	if strings.Contains(raw, "alice.wang@company.example.com") {
		t.Fatal("eval prompt leaked email into share pack")
	}
	if len(pack.Bots[0].Evals) < 3 || pack.Bots[0].LastEval == nil {
		t.Fatalf("pack evals=%d last=%v", len(pack.Bots[0].Evals), pack.Bots[0].LastEval)
	}
	// import into a fresh home: cases installed, imported baseline recorded
	b, _ := testApp(t)
	parsed, redactions, err := parseShareInput(b, raw)
	if err != nil {
		t.Fatal(err)
	}
	prev := b.previewImport(parsed, redactions)
	if prev.Bots[0].EvalCases < 3 || prev.Bots[0].LastEval == nil {
		t.Fatalf("preview eval=%+v", prev.Bots[0])
	}
	if _, err := b.applyImport(parsed, "update"); err != nil {
		t.Fatal(err)
	}
	if got := len(b.evalCasesFor("jira-pm")); got < 3 {
		t.Fatalf("imported cases=%d", got)
	}
	if lr := b.lastEvalRun("jira-pm"); lr == nil || lr.Mode != "imported" {
		t.Fatalf("imported baseline=%v", lr)
	}
}

func TestCostAggregationQuotaNoInventedPrice(t *testing.T) {
	a, buf := testApp(t)
	now := time.Now()
	in, out := int64(600_000), int64(400_000)
	a.store.State.Tasks = append(a.store.State.Tasks,
		&Task{ID: "t1", BotID: "architect", Model: "opus-x", ProjectName: "P1", Status: "Completed",
			Objective: "設計", Result: "完成", CreatedAt: now,
			Usage: &Usage{InputTokens: &in, OutputTokens: &out, Source: "pi"}},
		&Task{ID: "t2", BotID: "assistant", Model: "cheap-y", Status: "Completed",
			Objective: "你好", Result: "您好", CreatedAt: now, Usage: &Usage{Source: "unavailable"}},
		&Task{ID: "old", BotID: "architect", Model: "opus-x", Status: "Completed",
			Objective: "舊", CreatedAt: now.AddDate(0, 0, -14),
			Usage: &Usage{InputTokens: &in, OutputTokens: &out, Source: "pi"}},
	)
	a.costSettings().WeeklyQuotaTokens = 1_200_000
	rep := a.buildCostReport(now)
	if rep.MeasuredTokens != 1_000_000 {
		t.Fatalf("measured=%d (old week leaked?)", rep.MeasuredTokens)
	}
	if rep.EstimateTokens <= 0 || rep.UnmeasuredTasks != 1 {
		t.Fatalf("estimate=%d unmeasured=%d", rep.EstimateTokens, rep.UnmeasuredTasks)
	}
	if rep.Alert != "warn70" && rep.Alert != "warn90" {
		t.Fatalf("alert=%s pct=%.1f", rep.Alert, rep.UsedPct)
	}
	if rep.USD != nil {
		t.Fatalf("USD invented without rate/provider: %v", *rep.USD)
	}
	if len(rep.ByBot) == 0 || rep.ByBot[0].Key != "architect" {
		t.Fatalf("byBot=%+v", rep.ByBot)
	}
	// user-entered rate enables USD, labeled user-rate
	a.costSettings().RatesPerMillion = map[string]float64{"opus-x": 15}
	rep = a.buildCostReport(now)
	if rep.USD == nil || *rep.USD < 14.9 || *rep.USD > 15.1 {
		t.Fatalf("usd=%v", rep.USD)
	}
	// CLI + CSV
	if err := a.cmdCost([]string{"--csv"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "dimension,key") || !strings.Contains(buf.String(), "architect") {
		t.Fatalf("csv missing:\n%s", buf.String())
	}
	// smart routing apply prepends cheap model
	a.costSettings().CheapModel = "cheap-y"
	changed, err := a.applySmartRouting()
	if err != nil || len(changed) == 0 {
		t.Fatalf("routing changed=%v err=%v", changed, err)
	}
	bot, _ := FindBot(a.store.Home, "architect")
	if len(bot.Models) < 2 || bot.Models[0] != "cheap-y" {
		t.Fatalf("bot models=%v", bot.Models)
	}
}

func TestChiefRoutingAndTemplates(t *testing.T) {
	a, _ := testApp(t)
	bots, errs := LoadBots(a.store.Home)
	if len(errs) > 0 || len(bots) != 17 {
		t.Fatalf("bots=%d errs=%v", len(bots), errs)
	}
	for _, id := range []string{"chief-of-staff", "incident-doctor", "meeting-assistant", "pr-reviewer"} {
		if !builtinBotIDs[id] {
			t.Fatalf("%s not builtin", id)
		}
		if _, err := FindBot(a.store.Home, id); err != nil {
			t.Fatal(err)
		}
	}
	if r := routeAsk("幫我看今天有哪些事情需要處理"); r.bot != "chief-of-staff" {
		t.Fatalf("chief route=%s", r.bot)
	}
	if r := routeAsk("整理這份會議逐字稿"); r.bot != "meeting-assistant" {
		t.Fatalf("meeting route=%s", r.bot)
	}
	if r := routeAsk("review 這個 PR"); r.bot != "pr-reviewer" {
		t.Fatalf("pr route=%s", r.bot)
	}
	a.store.State.Inbox = append(a.store.State.Inbox,
		&InboxItem{ID: "i1", BotID: "jira-pm", Title: "核准建立工單", Status: "open"})
	obj := a.chiefObjective("早安，整理晨報")
	if !strings.Contains(obj, "需要使用者決定") || !strings.Contains(obj, "核准建立工單") {
		t.Fatalf("chief objective missing needs-you:\n%s", obj)
	}
	// ask --chief executes via chief bot (DEMO)
	if err := a.cmdAsk([]string{"--chief", "--demo", "今天有什麼要處理"}); err != nil {
		t.Fatal(err)
	}
	last := a.store.State.Tasks[len(a.store.State.Tasks)-1]
	if last.BotID != "chief-of-staff" {
		t.Fatalf("ask chief bot=%s", last.BotID)
	}
}

func TestPackWebAPI(t *testing.T) {
	ws, h := testWeb(t)
	a := ws.app
	art := a.createArtifact("週報", "report", "# 週報\n\n## 本週完成\n- 功能 A\n\n## 下週計畫\n- 功能 B\n\n## 風險\n- 無", "weekly-reporter", "", "", "", "")
	a.store.Save()
	if rec := webReq(h, "GET", "/api/artifacts", "", ""); rec.Code != 401 {
		t.Fatalf("artifacts no token=%d", rec.Code)
	}
	rec := webReq(h, "GET", "/api/artifacts", "", testWebToken)
	var rows []map[string]any
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &rows) != nil || len(rows) != 1 {
		t.Fatalf("artifacts code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "GET", "/api/artifacts/"+art.ID+"/download", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "功能 A") {
		t.Fatalf("download code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "GET", "/api/cost", "", testWebToken)
	var rep CostReport
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &rep) != nil || rep.QuotaTokens <= 0 {
		t.Fatalf("cost code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "GET", "/api/cost/csv", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "dimension") {
		t.Fatalf("csv code=%d", rec.Code)
	}
	rec = webReq(h, "GET", "/api/eval/jira-pm", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Story 必填欄位完整") {
		t.Fatalf("eval list code=%d body=%s", rec.Code, rec.Body)
	}
	// page contains new tabs
	rec = webReq(h, "GET", "/?ui=old&token="+testWebToken, "", "")
	for _, want := range []string{"成果庫", "成本中心", "交給統籌分派", "在本機驗證"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("page missing %q", want)
		}
	}
}
