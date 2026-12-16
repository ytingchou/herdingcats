package core

import (
	"strings"
	"testing"
	"time"
)

func TestStructuredMemoryCaptureSupersedeRecall(t *testing.T) {
	a, _ := testApp(t)
	a.mu.Lock()
	n := a.captureStructuredMemoriesLocked("記住：我偏好回覆先給結論\n專案 HerdingCats 的負責人是 Yuting\n幫我修一個 bug", "chat")
	if n != 2 {
		a.mu.Unlock()
		t.Fatalf("captured=%d want 2", n)
	}
	// Correction with same category+subject supersedes.
	a.upsertStructuredMemoryLocked("preference", "我偏好回覆", "我偏好回覆先給結論再給細節", "correction")
	// The captured preference subject may differ; force same-subject check:
	a.upsertStructuredMemoryLocked("person", "專案 HerdingCats 的負責人", "專案 HerdingCats 的負責人是 Yaochi", "correction")
	ctx := a.structuredMemoryContext("HerdingCats 專案進度如何？")
	a.mu.Unlock()
	if !strings.Contains(ctx, "Yaochi") || strings.Contains(ctx, "負責人是 Yuting") {
		t.Fatalf("recall must use superseding fact only:\n%s", ctx)
	}
	active := 0
	for _, m := range a.store.State.StructuredMemories {
		if m.Status == "active" {
			active++
		}
	}
	if active < 2 {
		t.Fatalf("active=%d", active)
	}
}

func TestProactiveOptInQuietAndScan(t *testing.T) {
	a, _ := testApp(t)
	now := time.Date(2026, 12, 16, 23, 30, 0, 0, time.Local)
	job := &Job{ID: "job-x", BotID: "assistant", Objective: "整理週報", Status: "done"}
	task := &Task{ID: "task-x", BotID: "assistant", Objective: "整理週報", Status: "Completed", Result: "完成"}
	a.mu.Lock()
	// Default opt-in off: nothing queued or delivered.
	a.onJobFinishedProactiveLocked(job, task, followUpSuggestions("整理週報", "完成", "done"), now)
	if len(a.store.State.ProactiveItems) != 0 {
		a.mu.Unlock()
		t.Fatal("proactive must be opt-in")
	}
	s := a.proactiveSettings()
	s.Enabled, s.CompletionNotify, s.FollowUp, s.Reminders = true, true, true, true
	s.QuietStart, s.QuietEnd, s.QuietSet = 22, 8, true
	if !s.inQuiet(now) {
		a.mu.Unlock()
		t.Fatal("23:30 must be quiet")
	}
	a.onJobFinishedProactiveLocked(job, task, followUpSuggestions("整理週報", "完成", "done"), now)
	// Completion queued until quiet end, follow-up due +24h; none delivered.
	if len(a.store.State.ProactiveItems) != 2 {
		a.mu.Unlock()
		t.Fatalf("items=%d want 2", len(a.store.State.ProactiveItems))
	}
	for _, it := range a.store.State.ProactiveItems {
		if it.Status != "pending" {
			a.mu.Unlock()
			t.Fatalf("quiet item delivered early: %+v", it)
		}
	}
	// Stuck reminder + morning scan after quiet delivers due items.
	a.store.State.Tasks = append(a.store.State.Tasks, &Task{
		ID: "task-stuck", BotID: "assistant", Objective: "跑很久的工作",
		Status: "Running", UpdatedAt: now.Add(-3 * time.Hour),
	})
	morning := now.Add(10 * time.Hour) // 09:30 next day
	open := a.scanProactiveLocked(morning)
	a.mu.Unlock()
	delivered := 0
	for _, it := range a.store.State.ProactiveItems {
		if it.Status == "delivered" {
			delivered++
		}
	}
	if delivered < 2 {
		t.Fatalf("delivered=%d open=%d", delivered, len(open))
	}
	found := false
	for _, m := range a.store.State.ChatMessages {
		if strings.Contains(m.Body, "背景工作完成") || strings.Contains(m.Body, "卡住了") {
			found = true
		}
	}
	if !found {
		t.Fatal("proactive notice must land in chat")
	}
	// Morning briefing carries proactive section.
	a.mu.Lock()
	mb := a.buildMorning(morning)
	a.mu.Unlock()
	if mb.Proactive == nil || mb.Summary["proactive"] != len(mb.Proactive) {
		t.Fatalf("morning proactive=%v summary=%v", mb.Proactive, mb.Summary)
	}
}
