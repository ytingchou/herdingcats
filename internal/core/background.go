package core

// Background goroutine lifecycle.
//
// Every fire-and-forget goroutine that can write store state (briefing
// refresh, async jobs, team runs, goal/skill/eval runs, trigger loop)
// goes through spawn/spawnChild so shutdownBackground can stop new work
// and wait for in-flight work. Without this, a background writer could
// recreate files after the owner (web server shutdown, test TempDir
// cleanup) believed everything was finished — the CI flake
// "TempDir RemoveAll cleanup: directory not empty".

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

// interruptChan delivers SIGINT/SIGTERM for graceful shutdown of the
// long-running foreground commands (web/watch). Previously
// Ctrl+C killed the process mid-Save/mid-job with no cleanup; now the
// command stops accepting work, calls shutdownBackground, and exits 0.
// Call stop when done to restore default signal behavior.
func interruptChan() (<-chan os.Signal, func()) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	return ch, func() { signal.Stop(ch) }
}

// bgState is embedded in app; zero value is ready to use.
type bgState struct {
	mu      sync.Mutex
	wg      sync.WaitGroup
	stopped bool
	stopCh  chan struct{}
}

// spawn starts fn as tracked background work. After shutdown it refuses
// (returns false) instead of starting work nobody will wait for.
func (a *app) spawn(fn func()) bool {
	a.bg.mu.Lock()
	if a.bg.stopped {
		a.bg.mu.Unlock()
		return false
	}
	a.bg.wg.Add(1)
	a.bg.mu.Unlock()
	go func() {
		defer a.bg.wg.Done()
		defer func() {
			if rec := recover(); rec != nil {
				a.recordCrash("background", rec)
			}
		}()
		fn()
	}()
	return true
}

// spawnChild starts fn from inside already-tracked background work
// (e.g. team task fan-out). It always runs: the parent holds a WaitGroup
// count while spawning, so the Add is safe even during shutdown, and
// refusing would deadlock the parent waiting for its children.
func (a *app) spawnChild(fn func()) {
	a.bg.wg.Add(1)
	go func() {
		defer a.bg.wg.Done()
		defer func() {
			if rec := recover(); rec != nil {
				a.recordCrash("background-child", rec)
			}
		}()
		fn()
	}()
}

// bgStopChan is closed by shutdownBackground; long-lived loops
// (trigger polling) select on it to exit promptly.
func (a *app) bgStopChan() <-chan struct{} {
	a.bg.mu.Lock()
	defer a.bg.mu.Unlock()
	if a.bg.stopCh == nil {
		a.bg.stopCh = make(chan struct{})
		if a.bg.stopped {
			close(a.bg.stopCh)
		}
	}
	return a.bg.stopCh
}

// shutdownAndSave stops background work, then does a final Save so
// no in-memory change is lost on shutdown.
func (a *app) shutdownAndSave() error {
	a.shutdownBackground()
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.store.Save(); err != nil {
		return fmt.Errorf("關閉時最後儲存失敗: %w", err)
	}
	return nil
}

// shutdownBackground stops new background work, signals loops to exit,
// and waits until every tracked goroutine has finished. After it
// returns, nothing writes store state anymore. Idempotent; must not be
// called while holding a.mu (background work may need it to finish).
func (a *app) shutdownBackground() {
	a.bg.mu.Lock()
	if !a.bg.stopped {
		a.bg.stopped = true
		if a.bg.stopCh == nil {
			a.bg.stopCh = make(chan struct{})
		}
		close(a.bg.stopCh)
	}
	a.bg.mu.Unlock()
	a.stopMCPServers()      // MCP subprocesses/SSE streams must not outlive us
	globalPiPool.closeAll() // pooled Pi processes must not outlive us
	a.bg.wg.Wait()
}
