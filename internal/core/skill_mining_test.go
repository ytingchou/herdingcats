package core

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func seedTurn(a *app, botID, objective, result string, ago time.Duration) *Task {
	t := &Task{ID: a.store.NextID("task"), BotID: botID, Objective: objective,
		Result: result, Status: "Completed", Source: "web",
		CreatedAt: time.Now().Add(-ago), UpdatedAt: time.Now().Add(-ago)}
	a.store.State.Tasks = append(a.store.State.Tasks, t)
	return t
}

func TestExtractSkillDraftMultiTurn(t *testing.T) {
	a, _ := testApp(t)
	t1 := seedTurn(a, "assistant", "幫我整理「專案 Alpha」的週報，查 Jira PROJ-123 進度",
		"# 本週完成\n- 修好登入 bug\n# 下週計畫\n- 上線新版", 3*time.Hour)
	t2 := seedTurn(a, "assistant", "不對，週報不要用表格，改成條列，格式固定三段",
		"好的，已改成條列三段。", 2*time.Hour)
	t3 := seedTurn(a, "assistant", "再幫我整理「專案 Beta」的週報，查 Jira PROJ-456 進度",
		"# 本週完成\n- 完成 API 串接\n# 下週計畫\n- 壓力測試", time.Hour)
	draft := extractSkillDraft([]*Task{t1, t2, t3}, "mine")
	if draft == nil || draft.Name == "" || draft.WhenToUse == "" {
		t.Fatalf("draft incomplete: %+v", draft)
	}
	if len(draft.Pitfalls) != 1 || !strings.Contains(draft.Pitfalls[0], "不要用表格") {
		t.Fatalf("correction should become pitfall: %v", draft.Pitfalls)
	}
	if len(draft.Examples) < 2 || draft.Examples[0].TaskID != t1.ID {
		t.Fatalf("examples from actual turns expected: %+v", draft.Examples)
	}
	if len(draft.Provenance) != 3 {
		t.Fatalf("provenance should link all turns: %v", draft.Provenance)
	}
	if !strings.Contains(draft.OutputFormat, "段落") {
		t.Fatalf("output format from headings expected: %q", draft.OutputFormat)
	}
	foundTicket, foundTopic := false, false
	for _, in := range draft.Inputs {
		if in.Name == "ticket" {
			foundTicket = true
		}
		if in.Name == "topic" {
			foundTopic = true
		}
	}
	if !foundTicket || !foundTopic {
		t.Fatalf("inputs ticket+topic expected: %+v", draft.Inputs)
	}
	// save + reload fields
	saved, err := a.saveSkill(draft)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Source != "mine" || len(saved.Pitfalls) != 1 {
		t.Fatalf("saved fields lost: %+v", saved)
	}
}

func TestDetectSkillPatterns(t *testing.T) {
	a, _ := testApp(t)
	for i, proj := range []string{"Alpha", "Beta", "Gamma"} {
		seedTurn(a, "assistant", "幫我整理專案 "+proj+" 的週報進度彙整", "週報完成", time.Duration(3-i)*time.Hour)
	}
	seedTurn(a, "assistant", "今天天氣如何", "晴天", time.Hour)
	pats := a.detectSkillPatterns()
	if len(pats) != 1 || pats[0].Count != 3 || len(pats[0].TaskIDs) != 3 {
		t.Fatalf("expected one 3x pattern, got %+v", pats)
	}
	if !strings.Contains(pats[0].Message, "3 次") {
		t.Fatalf("message should say count: %q", pats[0].Message)
	}
	// dismiss stays dismissed
	a.store.State.SkillPatternDismissals = map[string]bool{pats[0].Key: true}
	if got := a.detectSkillPatterns(); len(got) != 0 {
		t.Fatalf("dismissed pattern returned: %+v", got)
	}
	// covered by existing skill: no nag
	a.store.State.SkillPatternDismissals = nil
	a.store.State.LearnedSkills = append(a.store.State.LearnedSkills,
		&LearnedSkill{ID: "weekly", Name: "週報 進度彙整", WhenToUse: "整理週報時", Steps: "1. 查進度"})
	if got := a.detectSkillPatterns(); len(got) != 0 {
		t.Fatalf("covered pattern should not nag: %+v", got)
	}
}

func TestCaptureSpanBecomesDraft(t *testing.T) {
	a, _ := testApp(t)
	c := a.startCapture("assistant", "部署檢查流程")
	if c == nil || !c.Active {
		t.Fatal("capture should be active")
	}
	// tasks created during capture are recorded via prepareTask hook
	bot, err := FindBot(a.store.Home, "assistant")
	if err != nil {
		t.Fatal(err)
	}
	t1, err := a.prepareTask(bot, "部署前先跑全部測試", nil, "", execOptions{source: "web"})
	if err != nil {
		t.Fatal(err)
	}
	t1.Status, t1.Result = "Completed", "- 測試全過\n- 檢查 migration"
	t2, err := a.prepareTask(bot, "不要直接部署正式環境，先上 staging", nil, "", execOptions{source: "web"})
	if err != nil {
		t.Fatal(err)
	}
	t2.Status, t2.Result = "Completed", "已先上 staging 驗證。"
	_, draft, err := a.stopCapture("assistant")
	if err != nil {
		t.Fatal(err)
	}
	if draft.Name != "部署檢查流程" || draft.Source != "capture" {
		t.Fatalf("capture draft wrong: %+v", draft)
	}
	if len(draft.Pitfalls) != 1 || !strings.Contains(draft.Pitfalls[0], "staging") {
		t.Fatalf("correction during capture should be pitfall: %v", draft.Pitfalls)
	}
	if a.activeCapture("assistant") != nil {
		t.Fatal("capture should be stopped")
	}
}

func TestSimilarSkillMerge(t *testing.T) {
	a, _ := testApp(t)
	existing := &LearnedSkill{Name: "週報整理流程", WhenToUse: "當使用者提到週報、進度時",
		Steps: "1. 查 Jira 進度\n2. 整理週報\n3. 回報", Pitfalls: []string{"不要用表格"},
		BotIDs: []string{"assistant"}}
	saved, err := a.saveSkill(existing)
	if err != nil {
		t.Fatal(err)
	}
	draft := &LearnedSkill{Name: "週報進度彙整流程", WhenToUse: "當使用者提到週報、進度彙整時",
		Steps:    "1. 查 Jira 進度\n2. 整理週報三段\n3. 附上風險\n4. 回報結果與證據",
		Pitfalls: []string{"不要用表格", "不要漏掉風險段"}, Provenance: []string{"task-x"}}
	similar, score, diff := a.similarSkill(draft)
	if similar == nil || similar.ID != saved.ID || score < 0.25 {
		t.Fatalf("similar skill not found: %v %.2f", similar, score)
	}
	if len(diff) == 0 {
		t.Fatal("diff should show new lines")
	}
	merged := mergeSkillDraft(similar, draft)
	if len(merged.Pitfalls) != 2 || !strings.Contains(merged.Steps, "風險") {
		t.Fatalf("merge wrong: %+v", merged)
	}
	before := saved.Version
	out, err := a.saveSkill(merged)
	if err != nil {
		t.Fatal(err)
	}
	if out.Version != before+1 {
		t.Fatalf("merge should bump version: %d -> %d", before, out.Version)
	}
}

func TestSkillMiningWebAPI(t *testing.T) {
	a, _ := testApp(t)
	t1 := seedTurn(a, "assistant", "幫我整理「專案 Alpha」的週報進度", "# 本週完成\n- A\n# 下週計畫\n- B", 2*time.Hour)
	t2 := seedTurn(a, "assistant", "幫我整理「專案 Beta」的週報進度", "# 本週完成\n- C\n# 下週計畫\n- D", time.Hour)
	seedTurn(a, "assistant", "幫我整理「專案 Gamma」的週報進度", "# 本週完成\n- E\n# 下週計畫\n- F", 30*time.Minute)
	a.store.Save()
	h := (&webServer{app: a, token: testWebToken}).handler()

	rec := webReq(h, "GET", "/api/skills/timeline?bot=assistant&topic=週報", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), t1.ID) {
		t.Fatalf("timeline code=%d body=%s", rec.Code, rec.Body)
	}
	body, _ := json.Marshal(map[string]any{"task_ids": []string{t1.ID, t2.ID}})
	rec = webReq(h, "POST", "/api/skills/mine", string(body), testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "\"draft\"") ||
		!strings.Contains(rec.Body.String(), "\"provenance\"") {
		t.Fatalf("mine code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "GET", "/api/skills/suggestions", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "3 次") {
		t.Fatalf("suggestions code=%d body=%s", rec.Code, rec.Body)
	}
	// capture start/status/stop (no turns -> honest error)
	rec = webReq(h, "POST", "/api/skills/capture/start", `{"bot":"assistant"}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("capture start code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "GET", "/api/skills/capture/status?bot=assistant", "", testWebToken)
	if !strings.Contains(rec.Body.String(), "\"active\":true") {
		t.Fatalf("capture status body=%s", rec.Body)
	}
	rec = webReq(h, "POST", "/api/skills/capture/stop", `{"bot":"assistant"}`, testWebToken)
	if rec.Code != 400 {
		t.Fatalf("empty capture stop should error honestly, code=%d", rec.Code)
	}
	// draft test-run returns a job (DEMO runtime)
	draft := extractSkillDraft([]*Task{t1, t2}, "mine")
	dbody, _ := json.Marshal(map[string]any{"draft": draft, "sample": "專案 Delta"})
	rec = webReq(h, "POST", "/api/skills/draft/test", string(dbody), testWebToken)
	if rec.Code != 202 || !strings.Contains(rec.Body.String(), "job_id") {
		t.Fatalf("draft test code=%d body=%s", rec.Code, rec.Body)
	}
	// library search
	if _, err := a.saveSkill(draft); err != nil {
		t.Fatal(err)
	}
	rec = webReq(h, "GET", "/api/skills?q=週報", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), draft.Name) {
		t.Fatalf("library search code=%d body=%s", rec.Code, rec.Body)
	}
	var _ = http.MethodGet
}

func TestSkillMiningUIWiring(t *testing.T) {
	for _, want := range []string{"view-skills", "技能工坊", "loadTimeline", "minePickClick",
		"toggleCapture", "開始錄製技能", "openSkillDraft", "mergeSkillDraft",
		"testSkillDraft", "loadSkillPatterns", "applySkillChip", "skillSearch"} {
		if !strings.Contains(webHTML, want) {
			t.Fatalf("web UI missing %q", want)
		}
	}
	if strings.Index(webHTML, "function loadSkillsView") < strings.Index(webHTML, "<script>") {
		t.Fatal("skill mining JS must be inside the script block, not CSS")
	}
	if strings.Contains(webHTML, "\\\\") {
		t.Fatal("web HTML must not contain double backslash")
	}
}
