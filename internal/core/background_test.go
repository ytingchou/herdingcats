package core

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Regression: background writers (briefing refresh etc.) outliving the
// test made TempDir RemoveAll fail with "directory not empty" in CI.
// shutdownBackground must wait for in-flight work and refuse new work.
func TestShutdownBackgroundWaitsAndRefusesNewWork(t *testing.T) {
	a, _ := testApp(t)
	done := make(chan struct{})
	if !a.spawn(func() {
		time.Sleep(50 * time.Millisecond)
		// Simulate lookAround writing state late.
		os.WriteFile(filepath.Join(a.store.Home, "late-write"), []byte("x"), 0o600)
		close(done)
	}) {
		t.Fatal("spawn refused before shutdown")
	}
	a.shutdownBackground()
	select {
	case <-done:
	default:
		t.Fatal("shutdown returned before background work finished")
	}
	if _, err := os.Stat(filepath.Join(a.store.Home, "late-write")); err != nil {
		t.Fatalf("late write missing after shutdown: %v", err)
	}
	if a.spawn(func() { t.Error("work ran after shutdown") }) {
		t.Fatal("spawn accepted after shutdown")
	}
	a.shutdownBackground() // idempotent
}

// The trigger loop must exit on shutdown instead of polling forever.
func TestTriggerLoopStopsOnShutdown(t *testing.T) {
	a, _ := testApp(t)
	a.startTriggerLoop()
	time.Sleep(20 * time.Millisecond)
	finished := make(chan struct{})
	go func() { a.shutdownBackground(); close(finished) }()
	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown hung: trigger loop did not stop")
	}
}
