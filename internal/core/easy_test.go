package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAskRouting(t *testing.T) {
	cases := map[string]string{
		"Jira 有哪些逾期工單":               "jira-pm",
		"產生週報":                       "weekly-reporter",
		"fix this bug in the API":    "architect",
		"設計一個登入介面":                   "uiux-designer",
		"Spring Boot transaction 問題": "java-engineer",
		"FastAPI endpoint 怎麼寫":       "python-engineer",
		"React component 效能":         "frontend-engineer",
		"今天天氣如何":                     "assistant",
	}
	for q, want := range cases {
		if got := routeAsk(q).bot; got != want {
			t.Errorf("routeAsk(%q)=%s want %s", q, got, want)
		}
	}
	a, buf := testApp(t)
	if err := a.cmdAsk([]string{"--demo", "Jira 有哪些逾期工單？"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "jira-pm") {
		t.Fatalf("ask output missing routing: %s", buf.String())
	}
	last := a.store.State.Tasks[len(a.store.State.Tasks)-1]
	if last.BotID != "jira-pm" || last.Source != "ask" || last.Status != "Completed" {
		t.Fatalf("ask task=%+v", last)
	}
}

func TestBareHomeNonTTYAndHealth(t *testing.T) {
	a, buf := testApp(t) // in is strings.Reader: non-tty safe
	if err := a.cmdHome(); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"HerdingCats", "ask", "health", "herdingcats open"} {
		if !strings.Contains(out, want) {
			t.Fatalf("home missing %q: %s", want, out)
		}
	}
	// defaults were turned on
	if len(a.store.State.Patrols) == 0 || len(a.store.State.Budgets) == 0 {
		t.Fatalf("defaults not seeded: patrols=%d budgets=%d", len(a.store.State.Patrols), len(a.store.State.Budgets))
	}
	buf.Reset()
	if err := a.cmdHealth(nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Bots:") {
		t.Fatalf("health output: %s", buf.String())
	}
}

func TestPresetUse(t *testing.T) {
	a, buf := testApp(t)
	if err := a.cmdPreset([]string{"list"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "frontend-dev") {
		t.Fatalf("preset list: %s", buf.String())
	}
	if err := a.cmdPreset([]string{"use", "pm"}); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range a.store.State.Schedules {
		if s.BotID == "weekly-reporter" {
			found = true
		}
	}
	if !found {
		t.Fatal("pm preset did not schedule weekly report")
	}
	// idempotent schedule
	before := len(a.store.State.Schedules)
	if err := a.cmdPreset([]string{"use", "pm"}); err != nil {
		t.Fatal(err)
	}
	if len(a.store.State.Schedules) != before {
		t.Fatal("preset use duplicated schedule")
	}
	if err := a.cmdPreset([]string{"use", "nope"}); err == nil {
		t.Fatal("expected unknown preset error")
	}
}

func TestShareImportPackRoundtrip(t *testing.T) {
	a, _ := testApp(t)
	// custom bot + a secret-looking file that must never be shared
	botDir := filepath.Join(a.store.Home, "bots", "my-bot")
	if err := WriteBotFiles(botDir, "my-bot", "My Bot", "helper", "custom", []string{"general"}, "", ""); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(botDir, "credentials.txt"), []byte("hu"+"n"+"ter2"), 0o644)
	pack := filepath.Join(t.TempDir(), "pack.zip")
	if err := a.cmdShare([]string{pack}); err != nil {
		t.Fatal(err)
	}
	// import into a fresh home
	a2, buf := testApp(t)
	if err := a2.cmdImportPack([]string{pack}); err != nil {
		t.Fatal(err)
	}
	if _, err := FindBot(a2.store.Home, "my-bot"); err != nil {
		t.Fatalf("imported bot not found: %v", err)
	}
	if _, err := os.Stat(filepath.Join(a2.store.Home, "bots", "my-bot", "credentials.txt")); !os.IsNotExist(err) {
		t.Fatal("credential file was shared/imported")
	}
	if !strings.Contains(buf.String(), "my-bot") && !strings.Contains(buf.String(), "Imported") && !strings.Contains(buf.String(), "匯入") {
		t.Fatalf("import output: %s", buf.String())
	}
	// folder pack also works
	folder := filepath.Join(t.TempDir(), "packdir")
	if err := a.cmdShare([]string{folder}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(folder, "manifest.json")); err != nil {
		t.Fatal("folder pack manifest missing")
	}
}
