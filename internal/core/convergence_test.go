package core

import (
	"bytes"
	"encoding/json"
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

func TestRemovedCommandsGiveMigrationHint(t *testing.T) {
	removed := []string{"tour", "tui", "daemon", "start", "stop", "registry", "host", "jira", "interrupt", "stack", "race", "evidence", "patience", "usage", "budget"}
	for _, cmd := range removed {
		hint, ok := removedCommandHint(cmd)
		if !ok || !strings.Contains(hint, "已移除") || !strings.Contains(hint, "遷移") {
			t.Fatalf("%s missing removal migration hint: %q", cmd, hint)
		}
	}
	for _, hidden := range []string{"\n  tour ", "\n  tui ", "\n  race ", "\n  daemon ", "\n  registry ", "\n  host ", "\n  jira ", "\n  usage ", "\n  budget ", "\n  patience ", "\n  evidence ", "\n  interrupt ", "\n  stack "} {
		if strings.Contains(usageText, hidden) {
			t.Fatalf("removed command still in help: %q", hidden)
		}
	}
	if !strings.Contains(usageText, "automation list") || !strings.Contains(usageText, "task evidence") || !strings.Contains(usageText, "cost budget") {
		t.Fatal("merged entries missing from help")
	}
	// Removed commands refuse with the hint and do not run the old engine.
	a, _ := testApp(t)
	for _, cmd := range removed {
		err := a.dispatch(cmd, nil)
		if err == nil || !strings.Contains(err.Error(), "遷移") {
			t.Fatalf("dispatch %s must refuse with migration hint, got %v", cmd, err)
		}
	}
	// Main short-circuits removed commands: exit 2, hint on stderr,
	// before touching the store.
	var outBuf, errBuf bytes.Buffer
	if code := Main([]string{"race", "--bots", "a,b", "x"}, strings.NewReader(""), &outBuf, &errBuf); code != 2 {
		t.Fatalf("Main removed exit=%d want 2 (stderr=%q)", code, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "已移除") || !strings.Contains(errBuf.String(), "team run") {
		t.Fatalf("Main removed hint missing: %q", errBuf.String())
	}
	if err := a.dispatch("automation", []string{"list"}); err != nil {
		t.Fatal(err)
	}
	// bot/group install (registry dependents) also refuse with a hint.
	if err := a.cmdBot([]string{"install", "team/bot"}); err == nil || !strings.Contains(err.Error(), "遷移") {
		t.Fatalf("bot install must refuse with migration hint, got %v", err)
	}
	if err := a.cmdGroup([]string{"install"}); err == nil || !strings.Contains(err.Error(), "遷移") {
		t.Fatalf("group install must refuse with migration hint, got %v", err)
	}
}

// Legacy state from removed engines must parse and re-save without
// data loss; open checkpoints/races are marked migrated and a
// stack-paused task is un-paused instead of stranded.
func TestLegacyRemovedStatePreserved(t *testing.T) {
	st := &State{
		Tasks:       []*Task{{ID: "task-1", BotID: "architect", Objective: "long work", Status: "Paused", RaceID: "race-1", RaceOutcome: "winner", Host: "linux-vm"}},
		Hosts:       []*Host{{Name: "linux-vm", SSHTarget: "my-alias", Hostname: "vm.corp", Capabilities: []string{"git"}}},
		Registries:  []*Registry{{Name: "team", Source: "https://gitlab.corp/team/bots.git", Path: "/home/u/.herdingcats/registries/team", Type: "git"}},
		Races:       []*Race{{ID: "race-1", Objective: "design", BotIDs: []string{"architect", "code-reviewer"}, TaskIDs: []string{"task-1"}, Status: "running"}},
		Checkpoints: []*Checkpoint{{ID: "ckpt-1", BotID: "architect", TaskID: "task-1", Objective: "long work", Status: "pushed", Depth: 1}},
		Budgets:     []*Budget{{PerDayTokens: 1000, PerTaskTokens: 100}},
		Patience:    "patient",
	}
	if !migrateRemovedFeatures(st) {
		t.Fatal("expected migration change")
	}
	if st.Checkpoints[0].Status != "migrated" || st.Races[0].Status != "migrated" {
		t.Fatalf("legacy records not marked migrated: cp=%+v race=%+v", st.Checkpoints[0], st.Races[0])
	}
	if st.Tasks[0].Status != "Queued" {
		t.Fatalf("stack-paused task stranded: %s", st.Tasks[0].Status)
	}
	if migrateRemovedFeatures(st) {
		t.Fatal("migration must be idempotent")
	}
	// Round-trip through JSON: nothing dropped.
	data, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	var back State
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if len(back.Hosts) != 1 || back.Hosts[0].SSHTarget != "my-alias" ||
		len(back.Registries) != 1 || back.Registries[0].Source == "" ||
		len(back.Races) != 1 || len(back.Checkpoints) != 1 ||
		len(back.Budgets) != 1 || back.Budgets[0].PerDayTokens != 1000 ||
		back.Patience != "patient" || back.Tasks[0].RaceID != "race-1" || back.Tasks[0].Host != "linux-vm" {
		t.Fatalf("legacy state lost in round-trip: %+v", back)
	}
}

func TestConvergedNavWiring(t *testing.T) {
	html := webHTML
	// Minimal nav (v0.19): assistant/weekly/artifacts/spaces/needs-you/settings
	// visible; everything else retained but hidden.
	for _, want := range []string{
		"tab-assistant", "tab-weekly-main", "tab-artifacts-main", "tab-spaces-main",
		"tab-inbox", "tab-settings-main", "advNav",
		"⚡ 自動化：觸發器、排程、巡邏、今日建議",
		"Gallery 外觀商店", "存成技能",
		"LiteLLM 週預算（已併入成本中心）", "評測分頁", "Context 分頁",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("web UI missing minimal entry: %s", want)
		}
	}
	for _, id := range []string{"tab-home", "tab-gallery", "tab-team", "tab-meetings"} {
		i := strings.Index(html, `id="`+id+`"`)
		if i < 0 || !strings.Contains(html[i:i+120], "display:none") {
			t.Fatalf("%s must be hidden in minimal nav", id)
		}
	}
	if strings.Contains(html, `\\`) {
		t.Fatal("web_ui raw string must not contain double backslash")
	}
}
