package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestYAMLParseBot(t *testing.T) {
	data := []byte("apiVersion: herdingcats/v1\nkind: Bot\nmetadata:\n  id: backend-engineer\n  name: Backend Engineer\n  version: 1.0.0\nspec:\n  role: backend\n  runtime:\n    model: inherit\n    thinking: medium\n  skills:\n    - spring-boot\n    - testing\n  collaboration:\n    maxDelegationDepth: 3\n  permissions:\n    read: allow\n    gitPush: ask\n")
	b, err := ParseBotYAML(data, "/tmp/x")
	if err != nil {
		t.Fatal(err)
	}
	if b.ID != "backend-engineer" || b.MaxDelegationDepth != 3 || len(b.Skills) != 2 || b.Permissions["gitPush"] != "ask" {
		t.Fatalf("unexpected bot: %+v", b)
	}
}

func TestYAMLListOfMapsAndInline(t *testing.T) {
	m, err := ParseYAML([]byte("items:\n  - name: a\n    value: 1\n  - name: b\n    value: 2\ntags: [x, y]\nflag: true\n"))
	if err != nil {
		t.Fatal(err)
	}
	items := m["items"].([]any)
	if len(items) != 2 || items[1].(map[string]any)["name"] != "b" {
		t.Fatalf("items=%v", items)
	}
	if len(m["tags"].([]any)) != 2 {
		t.Fatalf("tags=%v", m["tags"])
	}
}

func TestYAMLInvalid(t *testing.T) {
	if _, err := ParseYAML([]byte("a:\n  b: 1\n c: 2\n")); err == nil {
		t.Fatal("expected indent error")
	}
	if _, err := ParseBotYAML([]byte("metadata:\n  name: No ID\n"), ""); err == nil {
		t.Fatal("expected missing id error")
	}
	if _, err := ParseBotYAML([]byte("metadata:\n  id: BAD ID!\n  name: X\n"), ""); err == nil {
		t.Fatal("expected bad id error")
	}
}

func TestCredentialRejection(t *testing.T) {
	bad := "metadata:\n  id: x-bot\n  name: X\nspec:\n  api_key: sk-live-secret\n"
	if _, err := ParseBotYAML([]byte(bad), ""); err == nil || !strings.Contains(err.Error(), "credential") {
		t.Fatalf("expected credential rejection, got %v", err)
	}
	ok := "metadata:\n  id: x-bot\n  name: X\nspec:\n  token: env:MY_TOKEN\n"
	if _, err := ParseBotYAML([]byte(ok), ""); err != nil {
		t.Fatalf("env ref should pass: %v", err)
	}
}

func TestTaskTransitions(t *testing.T) {
	if !CanTransition("Queued", "Running") || !CanTransition("Running", "Completed") {
		t.Fatal("valid transition rejected")
	}
	if CanTransition("Completed", "Running") || CanTransition("Draft", "Completed") || CanTransition("Cancelled", "Queued") {
		t.Fatal("invalid transition allowed")
	}
}

func TestCronNext(t *testing.T) {
	loc, _ := LoadTZ("Asia/Taipei")
	c, err := ParseCron("0 9 * * 5") // Friday 09:00
	if err != nil {
		t.Fatal(err)
	}
	// 2026-12-15 is a Tuesday; next Friday 09:00 Taipei = 2026-12-18
	from := time.Date(2026, 12, 15, 16, 0, 0, 0, loc)
	next := c.Next(from, loc)
	if next.Format("2006-01-02 15:04 Mon") != "2026-12-18 09:00 Fri" {
		t.Fatalf("next=%s", next)
	}
	c2, _ := ParseCron("*/15 * * * *")
	if got := c2.Next(time.Date(2026, 1, 1, 10, 7, 0, 0, loc), loc); got.Minute() != 15 {
		t.Fatalf("step next=%s", got)
	}
	if _, err := ParseCron("61 * * * *"); err == nil {
		t.Fatal("expected range error")
	}
	if _, err := ParseCron("* * * *"); err == nil {
		t.Fatal("expected field count error")
	}
}

func TestStorePersistenceAndRecovery(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HERDINGCATS_HOME", home)
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	s.State.Tasks = append(s.State.Tasks, &Task{ID: "task-1", BotID: "assistant", Status: "Queued"})
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s.State.Tasks[0].Status = "Running"
	if err := s.Save(); err != nil {
		t.Fatal(err)
	} // .bak now holds Queued version
	// corrupt main state; recovery must fall back to backup
	os.WriteFile(filepath.Join(home, "state.json"), []byte("{corrupt"), 0o644)
	s2, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.State.Tasks) != 1 || s2.State.Tasks[0].Status != "Queued" {
		t.Fatalf("recovery failed: %+v", s2.State.Tasks)
	}
}

func TestMessageDedupAndScheduleDuplicate(t *testing.T) {
	s := &Store{State: &State{}}
	m := &Message{ID: "m1", DedupKey: "k1"}
	if _, ins := s.AddMessage(m); !ins {
		t.Fatal("first insert")
	}
	if _, ins := s.AddMessage(&Message{ID: "m2", DedupKey: "k1"}); ins {
		t.Fatal("dup message inserted")
	}
	e := &Execution{ID: "e1", ScheduleID: "s1", ScheduledFor: "2026-12-18T09:00:00+08:00"}
	if !s.TryRecordExecution(e) {
		t.Fatal("first execution")
	}
	if s.TryRecordExecution(&Execution{ID: "e2", ScheduleID: "s1", ScheduledFor: e.ScheduledFor}) {
		t.Fatal("duplicate schedule execution allowed")
	}
}

func TestDelegationLimits(t *testing.T) {
	s := &Store{Home: t.TempDir(), State: &State{}}
	arch := &Bot{ID: "architect", MaxDelegationDepth: 3}
	rev := &Bot{ID: "code-reviewer", MaxDelegationDepth: 3}
	parent := &Task{ID: "task-root", RootID: "task-root", BotID: "architect", Status: "Running", Chain: []string{"architect"}}
	s.State.Tasks = append(s.State.Tasks, parent)
	child, err := Delegate(s, arch, rev, parent, "review this", 3, 10)
	if err != nil {
		t.Fatal(err)
	}
	if child.Depth != 1 || child.ParentID != parent.ID {
		t.Fatalf("child=%+v", child)
	}
	// duplicate delegation suppressed
	if _, err := Delegate(s, arch, rev, parent, "review this", 3, 10); err == nil {
		t.Fatal("duplicate delegation allowed")
	}
	// cycle: reviewer delegating back to architect (in chain)
	if _, err := Delegate(s, rev, arch, child, "back to you", 3, 10); err == nil || !strings.Contains(err.Error(), "circular") {
		t.Fatalf("cycle not detected: %v", err)
	}
	// depth limit
	deep := &Task{ID: "task-deep", RootID: "task-root", BotID: "x", Depth: 3, Chain: []string{"a", "b", "c", "x"}}
	s.State.Tasks = append(s.State.Tasks, deep)
	if _, err := Delegate(s, &Bot{ID: "x"}, &Bot{ID: "y-bot", MaxDelegationDepth: 3}, deep, "too deep", 3, 10); err == nil {
		t.Fatal("depth limit not enforced")
	}
	// fan-out limit
	if _, err := Delegate(s, arch, &Bot{ID: "other-bot", MaxDelegationDepth: 3}, parent, "another", 3, 2); err == nil {
		t.Fatal("fan-out limit not enforced")
	}
}

func TestRedact(t *testing.T) {
	in := "api_key=sk-1234567890abcdef and Bearer abcdefghij and ghp_1234567890"
	out := Redact(in)
	if strings.Contains(out, "sk-1234") || strings.Contains(out, "ghp_") {
		t.Fatalf("not redacted: %s", out)
	}
}

func TestTemplatesInstall16And6(t *testing.T) {
	home := t.TempDir()
	if _, _, err := InstallTemplates(home); err != nil {
		t.Fatal(err)
	}
	bots, errs := LoadBots(home)
	if len(errs) > 0 {
		t.Fatalf("bot errors: %v", errs)
	}
	if len(bots) != 17 {
		t.Fatalf("want 17 bots, got %d", len(bots))
	}
	groups, errs := LoadGroups(home)
	if len(errs) > 0 {
		t.Fatalf("group errors: %v", errs)
	}
	if len(groups) != 6 {
		t.Fatalf("want 6 groups, got %d", len(groups))
	}
	want := map[string]bool{"assistant": true, "architect": true, "uiux-designer": true, "frontend-engineer": true, "python-engineer": true, "java-engineer": true, "airflow-engineer": true, "jira-pm": true, "weekly-reporter": true, "code-reviewer": true, "verification-engineer": true, "automation": true, "chief-of-staff": true, "incident-doctor": true, "meeting-assistant": true, "pr-reviewer": true, "cat-helper": true}
	for _, b := range bots {
		if !want[b.ID] {
			t.Fatalf("unexpected bot %s", b.ID)
		}
		for _, f := range []string{"bot.yaml", "SOUL.md", "AGENTS.md", "examples.md"} {
			if _, err := os.Stat(filepath.Join(b.Dir, f)); err != nil {
				t.Fatalf("bot %s missing %s", b.ID, f)
			}
		}
	}
}

func TestRegistryLocalScan(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "bots", "team-bot")
	if err := WriteBotFiles(dir, "team-bot", "Team Bot", "custom", "desc", nil, "", ""); err != nil {
		t.Fatal(err)
	}
	bots := scanRegistryBots(root)
	if len(bots) != 1 || bots[0].ID != "team-bot" {
		t.Fatalf("scan=%v", bots)
	}
}

func TestHerdrRefusesOutsidePane(t *testing.T) {
	t.Setenv("HERDR_ENV", "")
	if _, err := HerdrControl([]string{"workspace", "list"}, false); err == nil {
		t.Fatal("expected refusal outside Herdr pane (or herdr missing)")
	}
	if err := func() error { _, e := HerdrStartAgent("Bad Name!", "pi", "w1:p1", nil, true); return e }(); err == nil {
		t.Fatal("expected agent name validation error")
	}
}

func TestSSHCommandPreservesHostKeyChecking(t *testing.T) {
	args := strings.Join(SSHCommand("myhost", "echo hi"), " ")
	if strings.Contains(args, "StrictHostKeyChecking=no") {
		t.Fatal("host key checking disabled")
	}
	if !strings.Contains(args, "BatchMode=yes") {
		t.Fatal("BatchMode missing")
	}
}
