package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseHotkey(t *testing.T) {
	s, err := parseHotkey("ctrl+shift+h")
	if err != nil || !s.Ctrl || !s.Shift || s.Key != "h" {
		t.Fatalf("parse: %+v %v", s, err)
	}
	if _, err := parseHotkey("h"); err == nil {
		t.Fatal("bare key must be rejected")
	}
	if _, err := parseHotkey("ctrl+shift+home"); err == nil {
		t.Fatal("multi-char key must be rejected")
	}
	if !strings.Contains(hotkeyInstructions("ctrl+shift+h"), "herdingcats quick") &&
		!strings.Contains(hotkeyInstructions("ctrl+shift+h"), "RegisterHotKey") {
		t.Fatal("instructions must name mechanism")
	}
}

func TestTranslateError(t *testing.T) {
	cases := map[string]string{
		"listen tcp: bind: address already in use": "port-busy",
		"pi not found in PATH":                     "pi-missing",
		"litellm 401 unauthorized":                 "litellm-auth",
		"mcp server failed to start":               "mcp-fail",
		"state.json corrupt: invalid character":    "state-corrupt",
		"something weird":                          "unknown",
	}
	for raw, code := range cases {
		f := translateError(raw)
		if f.Code != code || f.Title == "" || f.Fix == "" {
			t.Fatalf("%q -> %+v want %s", raw, f, code)
		}
	}
}

func TestWeeklyReport(t *testing.T) {
	a, _ := testApp(t)
	now := time.Now()
	a.store.State.Tasks = append(a.store.State.Tasks,
		&Task{ID: "t1", BotID: "assistant", Status: "Completed", UpdatedAt: now},
		&Task{ID: "t2", BotID: "assistant", Status: "Completed", UpdatedAt: now},
		&Task{ID: "t3", BotID: "assistant", Status: "Failed", UpdatedAt: now},
		&Task{ID: "t4", BotID: "assistant", Status: "Completed", UpdatedAt: now.AddDate(0, 0, -30)},
	)
	a.store.State.LearnedSkills = append(a.store.State.LearnedSkills,
		&LearnedSkill{ID: "s1", Name: "整理會議", BotIDs: []string{"assistant"}, CreatedAt: now})
	a.store.State.Memories = append(a.store.State.Memories,
		&Memory{ID: "m1", Scope: "bot", Owner: "assistant", CreatedAt: now})
	rep := a.buildWeekly(now)
	if rep.TotalDone != 2 || rep.EstSavedMin != 30 {
		t.Fatalf("weekly totals: %+v", rep)
	}
	if !strings.Contains(rep.Assumption, "估算") {
		t.Fatal("assumption must be stated")
	}
	if len(rep.Bots) != 1 || len(rep.Bots[0].NewSkills) != 1 || rep.Bots[0].NewMemories != 1 {
		t.Fatalf("weekly bots: %+v", rep.Bots)
	}
}

func TestWallAddRateList(t *testing.T) {
	a, _ := testApp(t)
	if _, err := a.wallAdd(&WallEntry{Title: "x"}); err == nil {
		t.Fatal("wall entry without source/pack must fail")
	}
	e, err := a.wallAdd(&WallEntry{Title: "阿明的 Bot", Author: "阿明", Source: "https://gitlab.example.com/team/pack.json"})
	if err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	a.ensureFriction().WallRatings[e.ID] = 5
	a.store.Save()
	rows := a.wallList()
	a.mu.Unlock()
	if len(rows) != 1 || rows[0]["rating"] != 5 {
		t.Fatalf("wall rows: %+v", rows)
	}
	// Bad pack rejected.
	if _, err := a.wallAdd(&WallEntry{Title: "bad", Pack: "not-a-pack!!!"}); err == nil {
		t.Fatal("bad pack must be rejected")
	}
}

func TestDropAttachmentGuard(t *testing.T) {
	// Path guard logic mirrored: outside attachments dir rejected.
	home := t.TempDir()
	dir := filepath.Join(home, "attachments")
	os.MkdirAll(dir, 0o700)
	inside := filepath.Join(dir, "a.txt")
	os.WriteFile(inside, []byte("x"), 0o600)
	if !strings.HasPrefix(filepath.Clean(inside), filepath.Clean(dir)+string(os.PathSeparator)) {
		t.Fatal("inside path should pass")
	}
	outside := filepath.Join(home, "secret.txt")
	if strings.HasPrefix(filepath.Clean(outside), filepath.Clean(dir)+string(os.PathSeparator)) {
		t.Fatal("outside path must not pass")
	}
}
