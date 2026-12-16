package core

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContextEstimateAndWindowParse(t *testing.T) {
	if estimateTokens("hello world this is a test") <= 0 {
		t.Fatal("estimate should be positive")
	}
	if estimateTokens("繁體中文測試") < 3 {
		t.Fatal("CJK estimate too low")
	}
	for in, want := range map[string]int64{"200k": 200000, "1M": 1000000, "128000": 128000, "200K tokens": 200000, "": 0, "abc": 0} {
		if got := parseContextWindow(in); got != want {
			t.Fatalf("parseContextWindow(%q)=%d want %d", in, got, want)
		}
	}
	if contextHealthLabel(10) == contextHealthLabel(80) {
		t.Fatal("health labels must differ")
	}
}

func TestContextThresholdsCheckpointRotate(t *testing.T) {
	a, _ := testApp(t)
	t.Setenv("HERDINGCATS_CONTEXT_WINDOW", "1000")
	bot, err := FindBot(a.store.Home, "assistant")
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("決定採用 AG Grid 表格，下一步補 timeout 測試。相關檔案 web_ui.go。還有什麼問題？ ", 30)
	task := &Task{ID: "task-x", BotID: bot.ID, Objective: "幫我做監控頁面 " + long, Status: "Completed"}
	a.recordContextTurn(bot, task, "完成。"+long, nil)
	s := a.activeSession(bot.ID, "")
	if s == nil {
		t.Fatal("session should exist")
	}
	// Either checkpointed or rotated depending on estimate; force rotate path:
	if s.Segment == 1 && sessionPct(s) < 70 {
		// push over rotate threshold with Pi-reported usage
		in := int64(900)
		a.recordContextTurn(bot, task, "繼續", &Usage{InputTokens: &in, Source: "pi"})
		s = a.activeSession(bot.ID, "")
	}
	if s.Segment < 2 {
		t.Fatalf("expected rotation to segment 2, got segment %d pct %d", s.Segment, sessionPct(s))
	}
	if !s.HandoffPending || !strings.Contains(s.HandoffSummary, "交接摘要") {
		t.Fatalf("handoff missing: %+v", s)
	}
	if !strings.Contains(s.HandoffSummary, "AG Grid") || !strings.Contains(s.HandoffSummary, "web_ui.go") {
		t.Fatalf("handoff should carry decisions/files:\n%s", s.HandoffSummary)
	}
	if len(a.store.State.ContextCheckpts) == 0 {
		t.Fatal("checkpoint should be saved")
	}
	hp := a.handoffPrefix(bot.ID, "")
	if !strings.Contains(hp, "交接摘要") {
		t.Fatal("handoff prefix should inject")
	}
	if a.handoffPrefix(bot.ID, "") != "" {
		t.Fatal("handoff should be consumed once")
	}
	// temporary task records nothing
	before := len(a.activeSession(bot.ID, "").Turns)
	a.recordContextTurn(bot, &Task{ID: "t2", BotID: bot.ID, Objective: "秘密", Temporary: true}, "回覆", nil)
	if len(a.activeSession(bot.ID, "").Turns) != before {
		t.Fatal("temporary turn must not be recorded")
	}
}

func TestContextCompactAndLayeredMemory(t *testing.T) {
	a, _ := testApp(t)
	bot, _ := FindBot(a.store.Home, "assistant")
	if _, err := addBotMemory(bot, "週報一律用繁體中文"); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(a.store.Home, "TEAM.md"), []byte("# 團隊規範\n- 前端用 Next.js App Router\n- 表格用 AG Grid\n"), 0o644)
	for i := 0; i < 6; i++ {
		a.recordContextTurn(bot, &Task{ID: "t", BotID: bot.ID, Objective: strings.Repeat("討論架構 ", 50)}, strings.Repeat("回覆內容 ", 50), nil)
	}
	s, cp := a.compactSession(bot, "")
	if cp.Summary == "" || len(s.Turns) > 5 {
		t.Fatalf("compact failed turns=%d", len(s.Turns))
	}
	layers := a.layeredMemory(bot, "")
	if len(layers) != 5 {
		t.Fatalf("want 5 layers got %d", len(layers))
	}
	joined, _ := json.Marshal(layers)
	for _, want := range []string{"working", "personal", "project", "team", "skill", "AG Grid", "繁體中文"} {
		if !strings.Contains(string(joined), want) {
			t.Fatalf("layers missing %q: %s", want, joined)
		}
	}
	// personal layer must not be marked shared
	for _, l := range layers {
		if l["layer"] == "personal" && l["shared"] == true {
			t.Fatal("personal memory must never be shared by default")
		}
	}
}

func TestGoalLifecycleEvidenceReport(t *testing.T) {
	a, _ := testApp(t)
	t.Setenv("HERDINGCATS_DEMO", "1")
	g, _ := a.createGoal("建立登入功能並完成測試", "assistant", "", "", 0, 0, "登入功能完成;測試通過", "true")
	if len(g.Criteria) != 2 || len(g.Subtasks) != 4 {
		t.Fatalf("draft wrong: %+v", g)
	}
	if err := a.runGoal(g, true); err != nil {
		t.Fatal(err)
	}
	if g.Status != "completed" {
		t.Fatalf("goal status=%s report=\n%s", g.Status, g.Report)
	}
	if !strings.Contains(g.Report, "✅") || len(g.Checkpoints) < 4 {
		t.Fatalf("report/checkpoints missing:\n%s", g.Report)
	}
	for _, c := range g.Criteria {
		if c.Status != "passed" || c.Evidence == "" {
			t.Fatalf("criterion not passed with evidence: %+v", c)
		}
	}
}

func TestGoalManualConfirmAndBudget(t *testing.T) {
	a, _ := testApp(t)
	t.Setenv("HERDINGCATS_DEMO", "1")
	g, _ := a.createGoal("建立登入功能", "assistant", "", "", 0, 0, "", "")
	if err := a.runGoal(g, true); err != nil {
		t.Fatal(err)
	}
	if g.Status != "needs-you" {
		t.Fatalf("manual criteria should need confirm, status=%s", g.Status)
	}
	for _, c := range g.Criteria {
		if c.Status == "needs-confirm" {
			if err := a.cmdGoal([]string{"confirm", g.ID, c.ID}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if g.Status != "completed" {
		t.Fatalf("after confirm status=%s\n%s", g.Status, g.Report)
	}
	// budget gate
	g2, _ := a.createGoal("大目標", "assistant", "", "", 1, 0, "完成", "")
	g2.TokensUsed = 10
	if err := a.runGoal(g2, true); err != nil {
		t.Fatal(err)
	}
	if g2.Status != "needs-you" {
		t.Fatalf("over-budget should pause needs-you, got %s", g2.Status)
	}
	// pause/resume + interrupted recovery
	g3, _ := a.createGoal("續跑目標", "assistant", "", "", 0, 0, "完成", "")
	g3.Status = "running"
	a.markInterruptedGoals()
	if g3.Status != "paused" {
		t.Fatalf("interrupted goal should pause, got %s", g3.Status)
	}
	if err := a.runGoal(g3, true); err != nil {
		t.Fatal(err)
	}
	if g3.Status != "completed" {
		t.Fatalf("resumed goal status=%s", g3.Status)
	}
}

func TestContextGoalWebAPI(t *testing.T) {
	a, _ := testApp(t)
	t.Setenv("HERDINGCATS_DEMO", "1")
	ws := &webServer{app: a, token: "test-token"}
	srv := httptest.NewServer(ws.handler())
	defer srv.Close()
	do := func(method, path, body string) (int, map[string]any) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		req.Header.Set("X-HC-Token", "test-token")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}
	code, st := do("GET", "/api/context/assistant", "")
	if code != 200 || st["health"] == nil || st["layers"] == nil {
		t.Fatalf("context status code=%d body=%v", code, st)
	}
	code, r := do("POST", "/api/context/assistant/rotate", "{}")
	if code != 200 || r["summary"] == nil {
		t.Fatalf("rotate code=%d body=%v", code, r)
	}
	code, r = do("POST", "/api/goals", `{"outcome":"建立登入功能","bot":"assistant","criteria":"功能完成"}`)
	if code != 200 || r["goal"] == nil {
		t.Fatalf("create goal code=%d body=%v", code, r)
	}
	goal := r["goal"].(map[string]any)
	id := goal["id"].(string)
	code, r = do("POST", "/api/goals/"+id+"/run", "{}")
	if code != 200 {
		t.Fatalf("run goal code=%d body=%v", code, r)
	}
	// poll until completed (DEMO is fast)
	for i := 0; i < 100; i++ {
		_, r = do("GET", "/api/goals/"+id, "")
		if g, ok := r["goal"].(map[string]any); ok && g["status"] == "completed" {
			if !strings.Contains(r["report"].(string), "✅") {
				t.Fatal("report missing checkmarks")
			}
			return
		}
	}
	t.Fatalf("goal did not complete: %v", r)
}
