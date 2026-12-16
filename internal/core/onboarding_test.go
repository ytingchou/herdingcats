package core

import (
	"strings"
	"testing"
)

func TestDemoFirstResultIdempotentAndLabeled(t *testing.T) {
	a, _ := testApp(t)
	out, err := a.runDemoFirstResult(false)
	if err != nil {
		t.Fatal(err)
	}
	if out["demo"] != true || out["artifact_id"] == "" {
		t.Fatalf("demo payload wrong: %v", out)
	}
	art := a.findArtifact(out["artifact_id"].(string))
	if art == nil || !strings.Contains(art.Title, "DEMO") {
		t.Fatalf("artifact missing/DEMO label: %+v", art)
	}
	content := art.current().Content
	for _, want := range []string{"DEMO", "沒有連 AI", "已決定", "待辦清單", "下一步"} {
		if !strings.Contains(content, want) {
			t.Fatalf("demo content missing %q", want)
		}
	}
	// Idempotent: second click reuses, no duplicate artifact/task.
	out2, err := a.runDemoFirstResult(false)
	if err != nil || out2["reused"] != true || out2["artifact_id"] != out["artifact_id"] {
		t.Fatalf("second demo not reused: %v %v", out2, err)
	}
	if len(a.store.State.Artifacts) != 1 {
		t.Fatalf("artifacts=%d want 1", len(a.store.State.Artifacts))
	}
	// Task record is honestly DEMO-sourced.
	found := false
	for _, tk := range a.store.State.Tasks {
		if tk.Source == "demo" && strings.Contains(tk.Result, "DEMO") {
			found = true
		}
	}
	if !found {
		t.Fatal("demo task record missing")
	}
}

func TestRolePackPreviewApplyUndo(t *testing.T) {
	a, _ := testApp(t)
	a.ensureDefaults()
	// Preview must not mutate.
	before := a.store.State.ActiveLayout
	p := findRolePack("pm")
	if p == nil {
		t.Fatal("pm pack missing")
	}
	prev := a.rolePackPreview(p)
	if prev["applied"] != false || len(prev["changes"].([]string)) < 4 {
		t.Fatalf("preview wrong: %v", prev)
	}
	if a.store.State.ActiveLayout != before || a.onboardingState().RolePack != "" {
		t.Fatal("preview mutated state")
	}
	// Apply: layout, preset, schedule, trust.
	out, err := a.applyRolePack("pm")
	if err != nil {
		t.Fatal(err)
	}
	if out["ok"] != true || a.store.State.ActiveLayout != "board" {
		t.Fatalf("apply wrong: %v layout=%s", out, a.store.State.ActiveLayout)
	}
	st := a.onboardingState()
	if st.RolePack != "pm" || st.CreatedScheduleID == "" {
		t.Fatalf("state wrong: %+v", st)
	}
	// Re-apply idempotent: no duplicate schedule.
	scheds := len(a.store.State.Schedules)
	if _, err := a.applyRolePack("pm"); err != nil {
		t.Fatal(err)
	}
	if len(a.store.State.Schedules) != scheds {
		t.Fatal("re-apply duplicated schedule")
	}
	// Switch pack: old schedule removed, undo snapshot kept.
	if _, err := a.applyRolePack("engineer"); err != nil {
		t.Fatal(err)
	}
	if a.store.State.ActiveLayout != "chat-focus" {
		t.Fatalf("switch layout=%s", a.store.State.ActiveLayout)
	}
	for _, s := range a.store.State.Schedules {
		if strings.HasPrefix(s.Name, "rolepack-pm") {
			t.Fatal("pm schedule not removed on switch")
		}
	}
	// Undo restores pre-pack layout.
	undo, err := a.undoRolePack()
	if err != nil || undo["ok"] != true {
		t.Fatalf("undo: %v %v", undo, err)
	}
	wantLayout := before
	if wantLayout == "" {
		wantLayout = "classic"
	}
	if a.store.State.ActiveLayout != wantLayout {
		t.Fatalf("undo layout=%s want %s", a.store.State.ActiveLayout, wantLayout)
	}
	if a.onboardingState().RolePack != "" {
		t.Fatal("undo did not clear pack")
	}
	// Undo again is a friendly no-op.
	if _, err := a.undoRolePack(); err != nil {
		t.Fatal(err)
	}
}

func TestRolePacksValid(t *testing.T) {
	a, _ := testApp(t)
	a.ensureDefaults()
	if len(rolePacks) != 4 {
		t.Fatalf("packs=%d want 4 (pm/engineer/qa/manager)", len(rolePacks))
	}
	for i := range rolePacks {
		p := &rolePacks[i]
		for _, id := range p.Bots {
			if _, err := FindBot(a.store.Home, id); err != nil {
				t.Fatalf("pack %s bot %s: %v", p.ID, id, err)
			}
		}
		if _, err := FindGroup(a.store.Home, p.Group); err != nil {
			t.Fatalf("pack %s group %s: %v", p.ID, p.Group, err)
		}
		if _, ok := builtinLayout(p.Layout); !ok {
			t.Fatalf("pack %s layout %s not builtin", p.ID, p.Layout)
		}
		if len(p.Examples) < 3 {
			t.Fatalf("pack %s examples=%d", p.ID, len(p.Examples))
		}
	}
	if _, err := a.applyRolePack("nope"); err == nil {
		t.Fatal("unknown pack must error")
	}
}

func TestOnboardingCLI(t *testing.T) {
	a, buf := testApp(t)
	if err := a.cmdOnboarding([]string{"demo"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "DEMO") {
		t.Fatalf("cli demo output: %s", buf.String())
	}
	buf.Reset()
	if err := a.cmdOnboarding([]string{"packs"}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"pm", "engineer", "qa", "manager"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("packs output missing %s: %s", want, buf.String())
		}
	}
	if err := a.cmdOnboarding([]string{"apply", "qa"}); err != nil {
		t.Fatal(err)
	}
	if err := a.cmdOnboarding([]string{"undo"}); err != nil {
		t.Fatal(err)
	}
}
