package core

// Audit batch A: cross-process lock, external-change merge, corrupt
// recovery, schema guard, spawn-failure handling, lock-free scans.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func readStateFile(t *testing.T, home string) *State {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(home, "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	st := &State{}
	if err := json.Unmarshal(data, st); err != nil {
		t.Fatalf("state.json invalid: %v", err)
	}
	return st
}

// CLI `patience` while the web process holds state in memory: the CLI
// change must survive the web process's next Save (no lost update),
// and the web's own new job must survive too.
func TestExternalChangeMergePatienceAndJob(t *testing.T) {
	home := t.TempDir()
	web, err := openStoreAt(home)
	if err != nil {
		t.Fatal(err)
	}
	web.State.Patience = "normal"
	if err := web.Save(); err != nil {
		t.Fatal(err)
	}
	cli, err := openStoreAt(home)
	if err != nil {
		t.Fatal(err)
	}
	cli.State.Patience = "fast"
	if err := cli.Save(); err != nil {
		t.Fatal(err)
	}
	// Web (stale in-memory patience=normal) adds a job and saves.
	web.State.Jobs = append(web.State.Jobs, &Job{ID: "job-web-1", Status: "running"})
	if err := web.Save(); err != nil {
		t.Fatal(err)
	}
	st := readStateFile(t, home)
	if st.Patience != "fast" {
		t.Fatalf("CLI patience lost: %q", st.Patience)
	}
	if len(st.Jobs) != 1 || st.Jobs[0].ID != "job-web-1" {
		t.Fatalf("web job lost: %+v", st.Jobs)
	}
	if web.State.Patience != "fast" {
		t.Fatalf("web in-memory patience not merged: %q", web.State.Patience)
	}
}

// Same scenario through the real CLI entry point (Main locks, loads,
// writes) while a "web" store stays open.
func TestMainMemoryWhileWebRunningNotLost(t *testing.T) {
	a, _ := testApp(t)
	if err := a.store.Save(); err != nil {
		t.Fatal(err)
	}
	var out, errw bytes.Buffer
	code := Main([]string{"memory", "add", "cli wrote this"}, strings.NewReader(""), &out, &errw)
	if code != 0 {
		t.Fatalf("memory add exit=%d err=%s", code, errw.String())
	}
	// Web saves a job afterwards; the CLI memory must remain.
	a.mu.Lock()
	a.store.State.Jobs = append(a.store.State.Jobs, &Job{ID: "job-after-cli", Status: "running"})
	err := a.store.Save()
	a.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	st := readStateFile(t, a.store.Home)
	if len(st.Memories) != 1 || st.Memories[0].Body != "cli wrote this" || len(st.Jobs) != 1 {
		t.Fatalf("lost update: memories=%+v jobs=%d", st.Memories, len(st.Jobs))
	}
	// Refresh also surfaces it without a Save.
	a.refreshExternal()
	if len(a.store.State.Memories) != 1 {
		t.Fatalf("refresh memories=%+v", a.store.State.Memories)
	}
}

func TestWriteCommandFailsClearlyWhenLockedStatusStillWorks(t *testing.T) {
	a, _ := testApp(t)
	l, err := acquireFileLock(a.store.Home, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer l.release()
	t.Setenv("HERDINGCATS_LOCK_TIMEOUT_MS", "200")
	var out, errw bytes.Buffer
	code := Main([]string{"cost", "budget", "set", "--per-day", "999"}, strings.NewReader(""), &out, &errw)
	if code == 0 {
		t.Fatal("write command should fail while lock held, not proceed best-effort")
	}
	if !strings.Contains(errw.String(), "pid") {
		t.Fatalf("error should name lock holder: %s", errw.String())
	}
	out.Reset()
	errw.Reset()
	if code := Main([]string{"status"}, strings.NewReader(""), &out, &errw); code != 0 {
		t.Fatalf("read-only status should work while locked: exit=%d err=%s", code, errw.String())
	}
}

func TestLockStaleStealAndOwnerOnlyUnlock(t *testing.T) {
	home := t.TempDir()
	if err := ensureHomeDirs(home); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".lock")
	// Dead pid + old mtime: stealable.
	dead := 999999
	if processAlive(dead) {
		t.Skip("pid 999999 unexpectedly alive")
	}
	info, _ := json.Marshal(lockInfo{PID: dead, Token: fakeHex(8), Started: "x"})
	os.WriteFile(path, info, 0o644)
	old := time.Now().Add(-time.Minute)
	os.Chtimes(path, old, old)
	l, err := acquireFileLock(home, time.Second)
	if err != nil {
		t.Fatalf("stale lock not stolen: %v", err)
	}
	// Replace lock with someone else's: our release must not delete it.
	info, _ = json.Marshal(lockInfo{PID: os.Getpid(), Token: fakeHex(8), Started: "y"})
	os.WriteFile(path, info, 0o644)
	l.release()
	if _, err := os.Stat(path); err != nil {
		t.Fatal("release deleted another owner's lock")
	}
	// Live holder with fresh heartbeat: not stealable.
	if _, err := acquireFileLock(home, 200*time.Millisecond); err == nil {
		t.Fatal("live lock should not be stolen")
	}
}

func TestLockHeartbeatKeepsMtimeFresh(t *testing.T) {
	home := t.TempDir()
	old := lockHeartbeat
	lockHeartbeat = 50 * time.Millisecond
	defer func() { lockHeartbeat = old }()
	l, err := acquireFileLock(home, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer l.release()
	path := filepath.Join(home, ".lock")
	stale := time.Now().Add(-time.Minute)
	os.Chtimes(path, stale, stale)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if fi, err := os.Stat(path); err == nil && time.Since(fi.ModTime()) < 5*time.Second {
			return // heartbeat touched it
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("heartbeat did not refresh lock mtime")
}

func TestCorruptAndMissingStateRecoverFromBak(t *testing.T) {
	home := t.TempDir()
	s, err := openStoreAt(home)
	if err != nil {
		t.Fatal(err)
	}
	s.State.Patience = "fast"
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s.State.Patience = "patient"
	if err := s.Save(); err != nil { // .bak now holds patience=fast
		t.Fatal(err)
	}
	bakBefore, _ := os.ReadFile(filepath.Join(home, "state.json.bak"))
	// Corrupt main file.
	os.WriteFile(filepath.Join(home, "state.json"), []byte("{corrupt"), 0o644)
	s2, err := openStoreAt(home)
	if err != nil {
		t.Fatal(err)
	}
	if !s2.Recovered() || s2.State.Patience != "fast" {
		t.Fatalf("corrupt recovery: recovered=%v patience=%q", s2.Recovered(), s2.State.Patience)
	}
	if err := s2.Save(); err != nil {
		t.Fatal(err)
	}
	bakAfter, _ := os.ReadFile(filepath.Join(home, "state.json.bak"))
	if string(bakBefore) != string(bakAfter) {
		t.Fatal("first save after recovery overwrote the .bak it recovered from")
	}
	if st := readStateFile(t, home); st.Patience != "fast" {
		t.Fatalf("recovered state not persisted: %q", st.Patience)
	}
	// Missing main file, .bak present.
	os.Remove(filepath.Join(home, "state.json"))
	s3, err := openStoreAt(home)
	if err != nil {
		t.Fatal(err)
	}
	if !s3.Recovered() || s3.State.Patience != "fast" {
		t.Fatalf("missing recovery: recovered=%v patience=%q", s3.Recovered(), s3.State.Patience)
	}
}

func TestSchemaVersionGuard(t *testing.T) {
	home := t.TempDir()
	if err := ensureHomeDirs(home); err != nil {
		t.Fatal(err)
	}
	future := []byte(`{"schema_version":999,"seq":1,"patience":"fast"}`)
	os.WriteFile(filepath.Join(home, "state.json"), future, 0o644)
	if _, err := openStoreAt(home); err == nil || !strings.Contains(err.Error(), "schema_version") {
		t.Fatalf("newer schema should refuse load: %v", err)
	}
	// And a store whose in-memory schema is newer refuses to save.
	os.Remove(filepath.Join(home, "state.json"))
	s, err := openStoreAt(home)
	if err != nil {
		t.Fatal(err)
	}
	s.State.SchemaVersion = 999
	s.errLog = &bytes.Buffer{}
	if err := s.Save(); err == nil {
		t.Fatal("newer in-memory schema should refuse save")
	}
	if _, err := os.Stat(filepath.Join(home, "state.json")); !os.IsNotExist(err) {
		t.Fatal("refused save still wrote state.json")
	}
}

func TestSaveCompactAtomicNoTmpLeftovers(t *testing.T) {
	home := t.TempDir()
	s, err := openStoreAt(home)
	if err != nil {
		t.Fatal(err)
	}
	s.State.Patience = "fast"
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s.State.Patience = "patient"
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(home, "state.json"))
	if strings.Contains(string(data), "\n  \"") {
		t.Fatal("state.json should be compact Marshal, not MarshalIndent")
	}
	if _, err := os.Stat(filepath.Join(home, "state.json.bak")); err != nil {
		t.Fatal("state.json.bak missing after second save")
	}
	entries, _ := os.ReadDir(home)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("temp leftover: %s", e.Name())
		}
	}
	if st := readStateFile(t, home); st.SchemaVersion != stateSchemaVersion {
		t.Fatalf("schema_version=%d want %d", st.SchemaVersion, stateSchemaVersion)
	}
}

// Two processes saving concurrently: both sides' additions survive.
func TestConcurrentStoresMerge(t *testing.T) {
	home := t.TempDir()
	a, _ := openStoreAt(home)
	b, _ := openStoreAt(home)
	a.State.Patience = "normal"
	a.Save()
	b.Refresh()
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			a.mu.Lock()
			a.State.Jobs = append(a.State.Jobs, &Job{ID: fmt.Sprintf("job-a-%d", i), Status: "done"})
			a.mu.Unlock()
			a.Save()
		}(i)
		go func(i int) {
			defer wg.Done()
			b.mu.Lock()
			b.State.Tasks = append(b.State.Tasks, &Task{ID: fmt.Sprintf("task-b-%d", i), Status: "Completed"})
			b.mu.Unlock()
			b.Save()
		}(i)
	}
	wg.Wait()
	a.Save()
	b.Save()
	st := readStateFile(t, home)
	if len(st.Jobs) != 10 || len(st.Tasks) != 10 {
		t.Fatalf("concurrent merge lost entities: jobs=%d tasks=%d tombstones=%v aTasks=%d bTasks=%d aJobs=%d bJobs=%d", len(st.Jobs), len(st.Tasks), st.Tombstones, len(a.State.Tasks), len(b.State.Tasks), len(a.State.Jobs), len(b.State.Jobs))
	}
}

// Explicit deletion in one process must not resurrect via union merge
// in a stale process; tombstones carry the deletion.
func TestTombstoneDeletionSurvivesMerge(t *testing.T) {
	home := t.TempDir()
	a, _ := openStoreAt(home)
	a.State.Triggers = append(a.State.Triggers, &Trigger{ID: "trig-1", Name: "x"})
	a.Save()
	b, _ := openStoreAt(home) // stale process with trig-1
	a.State.Triggers = nil    // explicit delete
	a.Save()
	b.State.Patience = "fast" // unrelated stale save
	b.Save()
	st := readStateFile(t, home)
	if len(st.Triggers) != 0 {
		t.Fatalf("deleted trigger resurrected: %+v", st.Triggers)
	}
	if st.Patience != "fast" {
		t.Fatalf("stale save lost: %q", st.Patience)
	}
}

func TestSpawnFalseMarksCancelled(t *testing.T) {
	a, _ := testApp(t)
	bot, err := FindBot(a.store.Home, "assistant")
	if err != nil {
		t.Fatal(err)
	}
	a.shutdownBackground() // spawn now refuses
	job, err := a.startJob(bot, "hi", "", "test", execOptions{forceDemo: true}, "")
	if err == nil {
		t.Fatal("startJob during shutdown should error")
	}
	if job == nil || job.Status != "cancelled" {
		t.Fatalf("job should be cancelled, got %+v", job)
	}
	rt := a.jobRT(job.ID)
	select {
	case <-rt.done:
	default:
		t.Fatal("job done channel not closed on spawn failure")
	}
	// Team run likewise.
	run, err := a.startTeamRun("做一件事", "", []string{"assistant", "architect"}, teamOptions{forceDemo: true})
	if err == nil || run == nil || run.Status != "cancelled" {
		t.Fatalf("team spawn failure: run=%+v err=%v", run, err)
	}
	a.teamMu.Lock()
	trt := a.teamRTs[run.ID]
	a.teamMu.Unlock()
	select {
	case <-trt.done:
	default:
		t.Fatal("team done channel not closed on spawn failure")
	}
	// Goal/skill/eval web endpoints return 503, not fake-accepted.
	a.mu.Lock()
	g := &Goal{ID: "goal-1", Title: "g", Outcome: "o", Status: "draft"}
	a.store.State.Goals = append(a.store.State.Goals, g)
	sk := &LearnedSkill{ID: "skill-1", Name: "技能", Steps: "步驟", BotIDs: []string{"assistant"}}
	a.store.State.LearnedSkills = append(a.store.State.LearnedSkills, sk)
	a.store.Save()
	a.mu.Unlock()
	h := (&webServer{app: a, token: testWebToken}).handler()
	if rec := webReq(h, "POST", "/api/goals/goal-1/run", `{}`, testWebToken); rec.Code != 503 {
		t.Fatalf("goal run spawn failure code=%d body=%s", rec.Code, rec.Body)
	}
	if g.Status != "paused" {
		t.Fatalf("goal should be paused after spawn failure, got %q", g.Status)
	}
	if rec := webReq(h, "POST", "/api/skills/skill-1/run", `{"bot":"assistant"}`, testWebToken); rec.Code != 503 {
		t.Fatalf("skill run spawn failure code=%d body=%s", rec.Code, rec.Body)
	}
	if rec := webReq(h, "POST", "/api/eval/assistant/run", `{}`, testWebToken); rec.Code != 503 {
		t.Fatalf("eval run spawn failure code=%d body=%s", rec.Code, rec.Body)
	}
}

// lookAround must not hold a.mu while git runs: a slow fake git in PATH
// proves other goroutines can take the lock during the scan.
func TestLookAroundScanDoesNotHoldLock(t *testing.T) {
	a, _ := testApp(t)
	bin := t.TempDir()
	script := "#!/bin/sh\nsleep 1\nexit 0\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	a.mu.Lock()
	a.store.State.Projects = append(a.store.State.Projects,
		&Project{ID: "proj-1", Name: "p", Path: t.TempDir(), Git: true})
	a.store.Save()
	a.mu.Unlock()
	done := make(chan struct{})
	go func() {
		a.lookAround(time.Now())
		close(done)
	}()
	// During the ~2s of fake git calls, a.mu must be acquirable.
	deadline := time.Now().Add(900 * time.Millisecond)
	acquired := false
	for time.Now().Before(deadline) {
		if a.mu.TryLock() {
			acquired = true
			a.mu.Unlock()
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !acquired {
		t.Fatal("a.mu held during lookAround git scan")
	}
	<-done
}
