package core

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestAutomationMigration(t *testing.T) {
	st := &State{
		Schedules: []*Schedule{{ID: "s1", Name: "週報", Cron: "0 9 * * 5", Timezone: "Asia/Taipei", BotID: "weekly-reporter", Prompt: "寫週報", Enabled: true, CreatedAt: time.Now()}},
		Patrols:   []*Patrol{{ID: "p1", Name: "CI 巡邏", Cron: "*/30 * * * *", Check: "ci", BotID: "qa", Enabled: true, CreatedAt: time.Now()}},
	}
	if !migrateAutomation(st) {
		t.Fatal("expected migration change")
	}
	if len(st.Triggers) != 2 {
		t.Fatalf("triggers=%d want 2", len(st.Triggers))
	}
	byID := map[string]*Trigger{}
	for _, tr := range st.Triggers {
		byID[tr.ID] = tr
		if !tr.Enabled || tr.Type != "schedule" {
			t.Fatalf("migrated trigger not enabled schedule: %+v", tr)
		}
	}
	if byID["sched-s1"].Prompt != "寫週報" || byID["patrol-p1"].Condition != "patrol:ci" {
		t.Fatalf("migration content wrong: %+v", byID)
	}
	if st.Schedules[0].Enabled || st.Patrols[0].Enabled {
		t.Fatal("legacy records must be disabled to avoid double-run")
	}
	if migrateAutomation(st) {
		t.Fatal("migration must be idempotent")
	}
	if len(st.Triggers) != 2 {
		t.Fatal("idempotent migration duplicated triggers")
	}
}

func TestDeprecatedWarningsAndHelpHidden(t *testing.T) {
	for _, cmd := range []string{"tour", "tui", "daemon", "start", "stop", "registry", "host", "jira", "interrupt", "stack", "race", "evidence", "patience", "usage", "budget"} {
		warn, ok := deprecatedWarning(cmd)
		if !ok || !strings.Contains(warn, "deprecated") || !strings.Contains(warn, "遷移") {
			t.Fatalf("%s missing deprecation warning: %q", cmd, warn)
		}
	}
	for _, hidden := range []string{"\n  tour ", "\n  tui ", "\n  race ", "\n  daemon ", "\n  registry ", "\n  host ", "\n  jira ", "\n  usage ", "\n  budget ", "\n  patience ", "\n  evidence ", "\n  interrupt ", "\n  stack "} {
		if strings.Contains(usageText, hidden) {
			t.Fatalf("deprecated command still in help: %q", hidden)
		}
	}
	if !strings.Contains(usageText, "automation list") {
		t.Fatal("automation entry missing from help")
	}
	// Deprecated still works (with warning on stderr).
	a, _ := testApp(t)
	var errBuf bytes.Buffer
	a.errw = &errBuf
	if err := a.dispatch("stop", nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errBuf.String(), "deprecated") {
		t.Fatalf("dispatch must warn: %q", errBuf.String())
	}
	if err := a.dispatch("automation", []string{"list"}); err != nil {
		t.Fatal(err)
	}
}

func TestConvergedNavWiring(t *testing.T) {
	html := webHTML
	for _, want := range []string{
		"每天用", "advNav", "進階", "協作", "成果與技能", "自動化與管理",
		"⚡ 自動化：觸發器、排程、巡邏、今日建議",
		"Gallery 外觀商店", "在技能工坊存成技能",
		"LiteLLM 週預算（已併入成本中心）", "評測分頁", "Context 分頁",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("web UI missing converged entry: %s", want)
		}
	}
	// First layer order: home, chat, inbox, spaces, gallery before advanced.
	first := strings.Index(html, "每天用")
	adv := strings.Index(html, `id="advNav"`)
	for _, id := range []string{"tab-home", "tab-chat", "tab-inbox", "tab-spaces", "tab-gallery"} {
		i := strings.Index(html, `id="`+id+`"`)
		if i < first || i > adv {
			t.Fatalf("%s must be in first layer", id)
		}
	}
	if strings.Contains(html, `\\`) {
		t.Fatal("web_ui raw string must not contain double backslash")
	}
}
