package core

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSpacesCreateBridgeVersionPack(t *testing.T) {
	a, _ := testApp(t)
	ws := &webServer{app: a, token: "test-token"}
	sp, problems := a.createSpaceFromPrompt("幫我做一個 sprint 看板", "")
	if problems != nil {
		t.Fatal(problems)
	}
	if sp.Template != "sprint-board" || len(sp.Tables) != 1 {
		t.Fatalf("space=%+v", sp)
	}
	// Human write via bridge, read back.
	res, err := ws.spaceCall(sp.ID, "space.insert", map[string]any{
		"table": "cards", "row": map[string]any{"title": "修登入", "status": "進行中", "owner": "我"}})
	if err != nil {
		t.Fatal(err)
	}
	row := res.(map[string]any)
	if row["id"] == "" {
		t.Fatalf("row missing id: %v", row)
	}
	list, err := ws.spaceCall(sp.ID, "space.list", map[string]any{"table": "cards"})
	if err != nil || len(list.([]map[string]any)) < 3 {
		t.Fatalf("list=%v err=%v", list, err)
	}
	// Bot update via API path replaces rows and snapshots a version.
	if err := a.updateSpaceData(sp.ID, "cards", []map[string]any{
		{"title": "Bot 更新的卡", "status": "完成", "owner": "coder"}}, nil, "coder"); err != nil {
		t.Fatal(err)
	}
	versions := spaceVersionSummaries(a.store.Home, sp.ID)
	if len(versions) == 0 {
		t.Fatalf("versions empty")
	}
	// Permission gate: tasks allowed (declared), inbox denied.
	if _, err := ws.spaceCall(sp.ID, "space.tasks", nil); err != nil {
		t.Fatalf("declared read:tasks should pass: %v", err)
	}
	if _, err := ws.spaceCall(sp.ID, "space.inbox", nil); err == nil {
		t.Fatal("undeclared read:inbox must be denied")
	}
	// Unknown table / column rejected.
	if _, err := ws.spaceCall(sp.ID, "space.insert", map[string]any{
		"table": "cards", "row": map[string]any{"evil": 1}}); err == nil {
		t.Fatal("unknown column must be rejected")
	}
	// Pack export without data, import into same app creates unique copy.
	pf, err := a.exportSpacePack(sp.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	blob, _ := json.Marshal(pf)
	if strings.Contains(string(blob), "Bot 更新的卡") {
		t.Fatal("pack without data leaked rows")
	}
	msg, problems := a.installPack(pf, "test")
	if problems != nil || msg == "" {
		t.Fatalf("install pack msg=%q problems=%v", msg, problems)
	}
	if len(a.spaceList()) != 2 {
		t.Fatalf("spaces=%d want 2", len(a.spaceList()))
	}
	// Artifact -> space.
	art := a.createArtifact("儀表板", "html", "<h1>hi</h1>", "architect", "", "", "", "")
	sp2, problems := a.artifactToSpace(art.ID, "")
	if problems != nil || sp2.Template != "artifact" {
		t.Fatalf("artifact space=%+v problems=%v", sp2, problems)
	}
	// Templates all valid.
	for _, tpl := range spaceTemplates() {
		if _, problems := a.createSpaceFromTemplate(tpl.ID, ""); problems != nil {
			t.Errorf("template %s invalid: %v", tpl.ID, problems)
		}
	}
	// Gallery space install + uninstall.
	e, ok := galleryEntryByID("space-sprint-board")
	if !ok {
		t.Fatal("gallery space missing")
	}
	if _, problems := a.installGalleryEntry(e); problems != nil {
		t.Fatalf("gallery space install: %v", problems)
	}
	if !a.galleryInstalled(e) {
		t.Fatal("gallery space should report installed")
	}
}

func TestSpacesWebAPIAndUIWiring(t *testing.T) {
	a, _ := testApp(t)
	h := (&webServer{app: a, token: "test-token"}).handler()
	rec := webReq(h, "POST", "/api/spaces/create", `{"prompt":"會議追蹤空間"}`, "test-token")
	if rec.Code != 200 {
		t.Fatalf("create code=%d body=%s", rec.Code, rec.Body)
	}
	var payload struct {
		Space SpaceManifest `json:"space"`
	}
	json.Unmarshal(rec.Body.Bytes(), &payload)
	if payload.Space.Template != "meeting-tracker" {
		t.Fatalf("space=%+v", payload.Space)
	}
	rec = webReq(h, "GET", "/api/spaces", "", "test-token")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "templates") {
		t.Fatalf("list code=%d", rec.Code)
	}
	page := webReq(h, "GET", "/", "", "test-token").Body.String()
	for _, needle := range []string{
		`id="view-spaces"`, `id="tab-spaces"`, `id="sideSpaces"`,
		"function loadSpaces", "function mountSpace", "hc-space-call",
		"sandbox','allow-scripts'", "一鍵變空間", "galFilter='space'",
		`id="snowLayer"`, `id="santaClimb"`, `id="reindeerWall"`, `id="kpopLayer"`,
		"effect-christmas", "effect-kpop", "聖誕節風格", "K-pop neon",
		`id="costBudgetUSD"`,
	} {
		if !strings.Contains(page, needle) {
			t.Errorf("UI missing %q", needle)
		}
	}
}

func TestSystemStatsAndModPermissions(t *testing.T) {
	stats := systemStats()
	for _, key := range []string{"cpus", "goroutines", "go_heap_mb", "os", "source"} {
		if _, ok := stats[key]; !ok {
			t.Errorf("systemStats missing %s: %v", key, stats)
		}
	}
	a, _ := testApp(t)
	// Mod without read:system is denied; with it, allowed.
	ws := &webServer{app: a, token: "test-token"}
	manifest := ModManifest{Name: "probe", Label: "probe", Version: "1.0.0",
		Permissions: []string{"storage"}}
	if problems := a.installModFiles(manifest, "document.body.textContent='x'", ""); problems != nil {
		t.Fatal(problems)
	}
	if _, err := ws.modCall("probe", "system", nil); err == nil {
		t.Fatal("system without read:system must be denied")
	}
	if _, err := ws.modCall("probe", "litellm.usage", nil); err == nil {
		t.Fatal("litellm.usage without read:litellm must be denied")
	}
	e, ok := galleryEntryByID("mod-cpu-ram")
	if !ok {
		t.Fatal("cpu-ram mod missing")
	}
	if _, problems := a.installGalleryEntry(e); problems != nil {
		t.Fatal(problems)
	}
	res, err := ws.modCall("cpu-ram", "system", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := res.(map[string]any)["cpus"]; !ok {
		t.Fatalf("system result=%v", res)
	}
	for _, id := range []string{"mod-clock", "mod-pomodoro", "mod-litellm-usage"} {
		if _, ok := galleryEntryByID(id); !ok {
			t.Errorf("gallery mod %s missing", id)
		}
	}
}

func TestLiteLLMUsageReport(t *testing.T) {
	a, _ := testApp(t)
	// Unconfigured: honest error, default budget 500, no fabricated used.
	t.Setenv("PI_CODING_AGENT_DIR", t.TempDir())
	rep := a.litellmUsageReport(true)
	if rep["budget_usd"] != 500.0 || rep["used_usd"] != nil {
		t.Fatalf("unconfigured rep=%v", rep)
	}
	if len(rep["errors"].([]string)) == 0 {
		t.Fatal("unconfigured must report error")
	}
	// Fake LiteLLM.
	const fakeValue = "sk" + "-test-secr" + "et-1234567890"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+fakeValue {
			w.WriteHeader(401)
			fmt.Fprint(w, `{"error":"bad key"}`)
			return
		}
		switch {
		case strings.HasPrefix(r.URL.Path, "/spend/logs"):
			fmt.Fprint(w, `[{"spend":300,"total_tokens":1000,"model":"gpt-x"},{"spend":150,"total_tokens":500,"model":"gpt-y"}]`)
		case r.URL.Path == "/key/info":
			fmt.Fprint(w, `{"info":{"spend":999,"max_budget":500,"budget_duration":"7d","models":["gpt-x"]}}`)
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	agentDir := t.TempDir()
	t.Setenv("PI_CODING_AGENT_DIR", agentDir)
	models := fmt.Sprintf(`{"providers":{"litellm":{"baseUrl":%q,"apiKey":%q,"models":[{"id":"gpt-x"}]}}}`,
		srv.URL+"/v1", fakeValue)
	if err := os.WriteFile(filepath.Join(agentDir, "models.json"), []byte(models), 0o600); err != nil {
		t.Fatal(err)
	}
	rep = a.litellmUsageReport(true)
	if rep["used_usd"] != 450.0 || rep["remaining_usd"] != 50.0 {
		t.Fatalf("rep used/remaining=%v/%v", rep["used_usd"], rep["remaining_usd"])
	}
	if rep["near_limit"] != true {
		t.Fatalf("450/500 should warn near limit: %v", rep)
	}
	if len(rep["by_model"].([]map[string]any)) != 2 {
		t.Fatalf("by_model=%v", rep["by_model"])
	}
	blob, _ := json.Marshal(rep)
	if strings.Contains(string(blob), fakeValue) {
		t.Fatal("report leaked API key")
	}
	// Configurable budget.
	a.store.State.Cost = &CostSettings{WeeklyBudgetUSD: 1000}
	if got := a.weeklyBudgetUSD(); got != 1000 {
		t.Fatalf("budget=%v want 1000", got)
	}
	rep = a.litellmUsageReport(true)
	if rep["remaining_usd"] != 550.0 || rep["near_limit"] != false {
		t.Fatalf("custom budget rep=%v", rep)
	}
}

func TestChristmasAndKpopThemes(t *testing.T) {
	theme, matched := parseThemePrompt("聖誕節風格", classicTheme())
	if theme.Effect != "christmas" || theme.SceneVariant != "christmas" || theme.Snow == 0 {
		t.Fatalf("christmas theme=%+v matched=%v", theme, matched)
	}
	theme2, _ := parseThemePrompt("大雪", theme)
	if theme2.Snow <= theme.Snow {
		t.Fatalf("snow should increase: %d -> %d", theme.Snow, theme2.Snow)
	}
	kpop, matched := parseThemePrompt("K-pop neon 風格", classicTheme())
	if kpop.Effect != "kpop" || kpop.SceneVariant != "kpop" {
		t.Fatalf("kpop theme=%+v matched=%v", kpop, matched)
	}
	// Normalize clamps hostile effect/snow.
	bad := normalizeTheme(Theme{Effect: "evil", Snow: 9999, SceneVariant: "christmas"})
	if bad.Effect != "" || bad.Snow != 120 {
		t.Fatalf("normalize=%+v", bad)
	}
	// Gallery entries exist and install.
	a, _ := testApp(t)
	for _, id := range []string{"layout-christmas", "layout-kpop-neon", "theme-christmas", "theme-kpop-neon"} {
		e, ok := galleryEntryByID(id)
		if !ok {
			t.Fatalf("gallery %s missing", id)
		}
		if _, problems := a.installGalleryEntry(e); problems != nil {
			t.Fatalf("install %s: %v", id, problems)
		}
	}
	if a.currentTheme().Effect != "kpop" {
		t.Fatalf("theme effect=%q want kpop (last installed)", a.currentTheme().Effect)
	}
	// Cat FAQ answers new topics offline.
	for q, needle := range map[string]string{
		"Bot 空間怎麼用": "空間", "聖誕節風格": "聖誕老人",
		"LiteLLM 用量": "US$500", "番茄鐘": "番茄鐘",
	} {
		if ans := matchHelperFAQ(q); !strings.Contains(ans, needle) {
			t.Errorf("FAQ %q missing %q: %q", q, needle, ans)
		}
	}
}
