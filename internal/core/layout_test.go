package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuiltinLayoutsValid(t *testing.T) {
	builtins := builtinLayouts()
	if len(builtins) != 5 {
		t.Fatalf("builtins=%d want 5", len(builtins))
	}
	names := map[string]bool{}
	for _, l := range builtins {
		names[l.Name] = true
		if problems := validateLayout(l); len(problems) > 0 {
			t.Fatalf("builtin %s invalid: %v", l.Name, problems)
		}
		raw, _ := json.Marshal(l)
		if _, problems := parseLayoutBytes(raw); len(problems) > 0 {
			t.Fatalf("builtin %s roundtrip invalid: %v", l.Name, problems)
		}
	}
	for _, want := range []string{"classic", "office-first", "board", "chat-focus", "retro98"} {
		if !names[want] {
			t.Fatalf("missing builtin %s", want)
		}
	}
}

func TestLayoutValidationHonestProblems(t *testing.T) {
	bad := LayoutFile{Name: "Bad Name!", Style: "evil", Root: &LayoutNode{
		Type: "row", Children: []*LayoutNode{
			{Type: "block", Block: "nope"},
			{Type: "block", Block: "inbox"},
			{Type: "block", Block: "inbox"},
			{Type: "block", Block: "text", Title: "<script>alert(1)</script>", Text: "hi <b>there</b>"},
			{Type: "diagonal"},
		}}}
	problems := validateLayout(bad)
	joined := strings.Join(problems, "；")
	for _, want := range []string{"name", "style", "nope", "超過一次", "純文字", "diagonal"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("problems missing %q: %v", want, problems)
		}
	}
	if _, problems := parseLayoutBytes([]byte("{not json")); len(problems) == 0 {
		t.Fatal("broken JSON must report problems")
	}
	// Clamp: extreme weights/mins are clamped, not rejected.
	l, problems := parseLayoutBytes([]byte(
		`{"name":"mine","root":{"type":"row","children":[{"type":"block","block":"office","weight":99,"min_w":99999,"min_h":-5}]}}`))
	if len(problems) > 0 {
		t.Fatalf("clamp case problems=%v", problems)
	}
	leaf := l.Root.Children[0]
	if leaf.Weight != 5 || leaf.MinW != 1200 || leaf.MinH != 0 {
		t.Fatalf("not clamped: %+v", leaf)
	}
}

func TestLayoutInstallSwitchPersistHotReloadFallback(t *testing.T) {
	a, _ := testApp(t)
	a.ensureLayoutFiles()
	dir := layoutsDir(a.store.Home)
	for _, name := range []string{"classic", "office-first", "board", "chat-focus", "retro98"} {
		if _, err := os.Stat(filepath.Join(dir, name+".json")); err != nil {
			t.Fatalf("builtin %s not installed: %v", name, err)
		}
	}
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil || !strings.Contains(string(readme), "office-first") ||
		!strings.Contains(string(readme), "hot-reload") {
		t.Fatalf("layouts README missing/incomplete: %v", err)
	}
	// User edits are never overwritten by reinstall.
	custom := []byte(`{"name":"board","label":"我的看板","root":{"type":"block","block":"tasks"}}`)
	if err := os.WriteFile(filepath.Join(dir, "board.json"), custom, 0o644); err != nil {
		t.Fatal(err)
	}
	a.ensureLayoutFiles()
	got, _ := os.ReadFile(filepath.Join(dir, "board.json"))
	if string(got) != string(custom) {
		t.Fatal("ensureLayoutFiles overwrote a user edit")
	}

	// Switch + persist across store reopen.
	a.mu.Lock()
	payload, problems := a.switchLayoutLocked("office-first")
	a.mu.Unlock()
	if problems != nil || payload["active"] != "office-first" {
		t.Fatalf("switch payload=%v problems=%v", payload, problems)
	}
	s2, err := OpenStore()
	if err != nil || s2.State.ActiveLayout != "office-first" {
		t.Fatalf("active layout not persisted: %v %+v", err, s2.State.ActiveLayout)
	}

	// Hot-reload: editing the active file changes the etag + tree.
	a.mu.Lock()
	_, _, _, etag1, errText := a.activeLayout()
	a.mu.Unlock()
	if errText != "" {
		t.Fatalf("unexpected layout error: %s", errText)
	}
	edited := []byte(`{"name":"office-first","label":"改過的","root":{"type":"row","children":[{"type":"block","block":"office","weight":2},{"type":"block","block":"text","title":"嗨","text":"hot reload 測試"}]}}`)
	path := filepath.Join(dir, "office-first.json")
	if err := os.WriteFile(path, edited, 0o644); err != nil {
		t.Fatal(err)
	}
	// Force a distinct mtime even on coarse filesystems.
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(path, future, future)
	a.mu.Lock()
	layout, _, effective, etag2, _ := a.activeLayout()
	a.mu.Unlock()
	if etag2 == etag1 || effective != "office-first" || layout.Label != "改過的" {
		t.Fatalf("hot-reload not picked up: etag %q->%q layout=%+v", etag1, etag2, layout)
	}

	// Invalid active file falls back to classic with an honest error.
	if err := os.WriteFile(path, []byte(`{"name":"office-first","root":{"type":"block","block":"evil"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	layout, active, effective, _, errText := a.activeLayout()
	a.mu.Unlock()
	if active != "office-first" || effective != "classic" || layout.Name != "classic" ||
		!strings.Contains(errText, "退回經典") || !strings.Contains(errText, "evil") {
		t.Fatalf("fallback wrong: active=%s effective=%s layout=%s err=%q", active, effective, layout.Name, errText)
	}
	// Switching to an invalid layout is refused with problems.
	a.mu.Lock()
	_, problems = a.switchLayoutLocked("office-first")
	a.mu.Unlock()
	if len(problems) == 0 {
		t.Fatal("switch to invalid layout must be refused")
	}
}

func TestLayoutAPIExportImportReset(t *testing.T) {
	_, h := testWeb(t)
	rec := webReq(h, "GET", "/api/layouts", "", testWebToken)
	if rec.Code != 200 {
		t.Fatalf("list code=%d body=%s", rec.Code, rec.Body)
	}
	var list struct {
		Active  string           `json:"active"`
		Layouts []map[string]any `json:"layouts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list.Layouts) != 5 {
		t.Fatalf("list=%+v err=%v", list, err)
	}
	rec = webReq(h, "POST", "/api/layouts/switch", `{"name":"board"}`, testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"active":"board"`) {
		t.Fatalf("switch code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "GET", "/api/layouts/active", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"etag"`) ||
		!strings.Contains(rec.Body.String(), "team-board") {
		t.Fatalf("active code=%d body=%s", rec.Code, rec.Body)
	}
	// Import with clamp + injection attempt rejected.
	rec = webReq(h, "POST", "/api/layouts/import",
		`{"content":"{\"name\":\"mine\",\"root\":{\"type\":\"block\",\"block\":\"text\",\"text\":\"<script>x</script>\"}}"}`, testWebToken)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "純文字") {
		t.Fatalf("injection import code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "POST", "/api/layouts/import",
		`{"name":"mine","layout":{"name":"mine","label":"我的","root":{"type":"row","children":[{"type":"block","block":"sidebar"},{"type":"block","block":"office","weight":99}]}}}`, testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"active":"mine"`) ||
		!strings.Contains(rec.Body.String(), `"weight":5`) {
		t.Fatalf("import code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "POST", "/api/layouts/export", `{"name":"mine"}`, testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "mine.json") {
		t.Fatalf("export code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "POST", "/api/layouts/reset", `{}`, testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"active":"classic"`) {
		t.Fatalf("reset code=%d body=%s", rec.Code, rec.Body)
	}
	// Theme prompt switches layouts too.
	rec = webReq(h, "POST", "/api/theme/prompt", `{"prompt":"使用 office-first layout"}`, testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "office-first") ||
		!strings.Contains(rec.Body.String(), "切換版面") {
		t.Fatalf("prompt layout code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "POST", "/api/theme/prompt", `{"prompt":"切換版面 board"}`, testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"active":"board"`) {
		t.Fatalf("prompt board code=%d body=%s", rec.Code, rec.Body)
	}
}

func TestParseLayoutPrompt(t *testing.T) {
	cases := map[string]string{
		"使用 office-first layout": "office-first",
		"切換版面 board":             "board",
		"換成 chat-focus 版面":       "chat-focus",
		"使用復古98 layout":          "retro98",
		"切換版面 經典":                "classic",
		"使用 my-custom layout":    "my-custom",
	}
	for prompt, want := range cases {
		got, ok := parseLayoutPrompt(prompt)
		if !ok || got != want {
			t.Fatalf("parseLayoutPrompt(%q)=%q,%v want %q", prompt, got, ok, want)
		}
	}
	if _, ok := parseLayoutPrompt("深海夜晚、辦公室場景"); ok {
		t.Fatal("theme-only prompt must not switch layouts")
	}
}

func TestOfficeDeskOrderPersistAndCardData(t *testing.T) {
	a, _ := testApp(t)
	ws := &webServer{app: a, token: testWebToken}
	h := ws.handler()
	bots, _ := LoadBots(a.store.Home)
	a.store.State.EnabledBots = map[string]bool{}
	for _, b := range bots {
		a.store.State.EnabledBots[b.ID] = true
	}
	if len(bots) < 3 {
		t.Fatalf("bots=%d", len(bots))
	}
	order := []string{bots[2].ID, bots[0].ID, bots[1].ID, "no-such-bot", bots[0].ID}
	body, _ := json.Marshal(map[string]any{"order": order})
	rec := webReq(h, "POST", "/api/office/desk-order", string(body), testWebToken)
	if rec.Code != 200 {
		t.Fatalf("desk-order code=%d body=%s", rec.Code, rec.Body)
	}
	s2, err := OpenStore()
	if err != nil || len(s2.State.DeskOrder) != 3 || s2.State.DeskOrder[0] != bots[2].ID {
		t.Fatalf("desk order not persisted/filtered: %v %v", err, s2.State.DeskOrder)
	}
	// Card data: needs-you + running parent/child + session context.
	a.store.State.DeskOrder = s2.State.DeskOrder
	parent := &Task{ID: "task-parent", BotID: bots[0].ID, Objective: "父任務", Status: "Running"}
	child := &Task{ID: "task-child", ParentID: parent.ID, BotID: bots[1].ID,
		Objective: "子任務幫忙", Status: "Running", Model: "test-model-x"}
	a.store.State.Tasks = append(a.store.State.Tasks, parent, child)
	a.store.State.Inbox = append(a.store.State.Inbox, &InboxItem{
		ID: "inbox-card-1", Kind: "approval", BotID: bots[2].ID, TaskID: "task-x",
		Title: "要核准嗎", Body: "請決定", Status: "open", CreatedAt: time.Now()})
	a.store.State.Sessions = append(a.store.State.Sessions, &BotSession{
		ID: "sess-1", BotID: bots[1].ID, Status: "active", Segment: 1,
		UsedTokens: 50000, WindowTokens: 200000})
	home := a.buildHome()
	if len(home.DeskOrder) != 3 {
		t.Fatalf("home desk_order=%v", home.DeskOrder)
	}
	byID := map[string]HomeBot{}
	for _, b := range home.Bots {
		byID[b.ID] = b
	}
	needs := byID[bots[2].ID]
	if needs.State != "needs-you" || needs.NeedsID != "inbox-card-1" ||
		needs.NeedsKind != "inbox" || !strings.Contains(needs.NeedsTitle, "要核准嗎") {
		t.Fatalf("needs card data wrong: %+v", needs)
	}
	helper := byID[bots[1].ID]
	if helper.HelperFor != bots[0].ID || helper.HelperForName == "" ||
		helper.Model != "test-model-x" || !helper.ContextKnown || helper.ContextPct != 25 {
		t.Fatalf("helper card data wrong: %+v", helper)
	}
	idle := byID[bots[3].ID]
	if idle.ContextKnown || idle.ContextPct != -1 {
		t.Fatalf("unknown context must stay honest: %+v", idle)
	}
}

func TestLayoutOfficeUIWiring(t *testing.T) {
	for _, want := range []string{
		"layoutBtn", "layoutMenu", "layoutRoot", "layoutDrawer",
		"function renderLayout", "function switchLayout", "function cycleLayout",
		"function layoutFirstView", "function layoutShowAfterSwitch",
		"layoutOrig[block].el", "sceneEl.parentNode.removeChild(sceneEl)",
		"function pollLayout", "Ctrl+Shift+L", "layouts/active",
		"function openOfficeCard", "officeCardAct", "office/desk-order",
		"officeSocialLine", "officeSmallTalk", "Z z z", "officeDecor",
		"艦橋", "Ready Room", "APPROVE?", "officeMonitor", "screensaver",
		"helper_for", "dragBot", "放開換座位", "cyberpunk", "holiday",
		"starship", "retro", "textContent=node.text",
	} {
		if !strings.Contains(webHTML, want) {
			t.Fatalf("webHTML missing wiring %q", want)
		}
	}
	if strings.Contains(webHTML, `\\`) {
		t.Fatal("webHTML contains double backslash (raw string bug)")
	}
	// Dynamic onclick args must go through jsa().
	if !strings.Contains(webHTML, "onclick=\"switchLayout('+jsa(l.name)+')\"") {
		t.Fatal("layout switch onclick must use jsa()")
	}
	if !strings.Contains(webHTML, "officeCardAct(this,'+jsa(b.needs_id)") {
		t.Fatal("office card actions must use jsa()")
	}
	// Cat FAQ knows layouts + office card.
	if ans := matchHelperFAQ("怎麼切換版面 layout"); !strings.Contains(ans, "hot-reload") {
		t.Fatalf("cat FAQ layout answer missing: %q", ans)
	}
}
