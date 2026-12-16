package core

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Regression (v0.5.3): approve must return immediately and health/home
// must not queue behind a running Pi task. Previously the dispatcher
// held a.mu for the whole request and approve ran the full task sync.
func TestApproveAsyncAndHealthFastDuringSlowTask(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	fakePi := writeStreamingFakePi(t) // SLEEPLONG sleeps 30s
	t.Setenv("PATH", filepath.Dir(fakePi)+":"+os.Getenv("PATH"))
	a, _ := testApp(t)
	ws := &webServer{app: a, token: testWebToken}
	h := ws.handler()

	task, _ := a.prepareTask(mustBot(t, a, "architect"), "SLEEPLONG deploy?", nil, "", execOptions{source: "run"})
	a.store.Transition(task, "WaitingForHuman")
	a.syncInbox()
	var item *InboxItem
	for _, it := range a.store.State.Inbox {
		if it.TaskID == task.ID && it.Status == "open" {
			item = it
		}
	}
	if item == nil {
		t.Fatal("inbox item missing")
	}
	// Warm health cache.
	if rec := webReq(h, "GET", "/api/health", "", testWebToken); rec.Code != 200 {
		t.Fatalf("warm health code=%d", rec.Code)
	}

	start := time.Now()
	rec := webReq(h, "POST", "/api/inbox/"+item.ID+"/approve", `{}`, testWebToken)
	approveDur := time.Since(start)
	if rec.Code != 200 {
		t.Fatalf("approve code=%d body=%s", rec.Code, rec.Body)
	}
	var resp map[string]any
	json.Unmarshal(rec.Body.Bytes(), &resp)
	jobID, _ := resp["job_id"].(string)
	if jobID == "" {
		t.Fatalf("approve response missing job_id: %s", rec.Body)
	}
	if item.Status != "approved" {
		t.Fatalf("item status=%s", item.Status)
	}
	t.Logf("approve returned in %s (task still running)", approveDur)
	if approveDur > 2*time.Second {
		t.Fatalf("approve blocked for %s; must return immediately", approveDur)
	}

	// While the slow task runs, health/home/inbox must respond fast.
	for _, path := range []string{"/api/health", "/api/home", "/api/inbox", "/api/bots"} {
		start = time.Now()
		rec = webReq(h, "GET", path, "", testWebToken)
		dur := time.Since(start)
		t.Logf("%s during slow task: %s code=%d", path, dur, rec.Code)
		if rec.Code != 200 {
			t.Fatalf("%s code=%d body=%s", path, rec.Code, rec.Body)
		}
		if dur > 2*time.Second {
			t.Fatalf("%s blocked for %s behind running task", path, dur)
		}
	}

	// Cancel the job; it must finish promptly, task not stuck Running.
	if _, err := a.jobAction(jobID, "cancel", "", ""); err != nil {
		t.Fatal(err)
	}
	rt := a.jobRT(jobID)
	select {
	case <-rt.done:
	case <-time.After(10 * time.Second):
		t.Fatal("cancelled job did not finish")
	}
}

// Approve with a fast DEMO task: job completes and task resumes.
func TestApproveJobCompletesTask(t *testing.T) {
	t.Setenv("HERDINGCATS_DEMO", "1")
	a, _ := testApp(t)
	ws := &webServer{app: a, token: testWebToken}
	h := ws.handler()
	task, _ := a.prepareTask(mustBot(t, a, "architect"), "deploy?", nil, "", execOptions{source: "run"})
	a.store.Transition(task, "WaitingForHuman")
	a.syncInbox()
	var item *InboxItem
	for _, it := range a.store.State.Inbox {
		if it.TaskID == task.ID && it.Status == "open" {
			item = it
		}
	}
	rec := webReq(h, "POST", "/api/inbox/"+item.ID+"/approve", `{}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("approve code=%d body=%s", rec.Code, rec.Body)
	}
	var resp map[string]any
	json.Unmarshal(rec.Body.Bytes(), &resp)
	jobID, _ := resp["job_id"].(string)
	rt := a.jobRT(jobID)
	if rt == nil {
		t.Fatal("job runtime missing")
	}
	select {
	case <-rt.done:
	case <-time.After(15 * time.Second):
		t.Fatal("approve job did not complete")
	}
	if task.Status != "Completed" {
		t.Fatalf("task status=%s want Completed", task.Status)
	}
}

// Batch C: one capability probe per TTL, shared by health+home,
// singleflight under concurrency, stale-while-revalidate after expiry.
func TestSharedCapabilitiesSingleflightAndSWR(t *testing.T) {
	var probes atomic.Int32
	oldProbe := capProbe
	capProbe = func() capabilitySnapshot {
		n := probes.Add(1)
		time.Sleep(50 * time.Millisecond)
		return capabilitySnapshot{pi: n > 1, herdr: true}
	}
	sharedCaps.mu.Lock()
	sharedCaps.snap = capabilitySnapshot{}
	sharedCaps.inflight = nil
	sharedCaps.mu.Unlock()
	t.Cleanup(func() {
		capProbe = oldProbe
		sharedCaps.mu.Lock()
		sharedCaps.snap = capabilitySnapshot{}
		sharedCaps.inflight = nil
		sharedCaps.mu.Unlock()
	})

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); sharedCapabilities() }()
	}
	wg.Wait()
	if got := probes.Load(); got != 1 {
		t.Fatalf("concurrent first probe: %d probes, want 1 (singleflight)", got)
	}
	// Fresh snapshot: no new probe.
	sharedCapabilities()
	if got := probes.Load(); got != 1 {
		t.Fatalf("fresh cache probed again: %d", got)
	}
	// Expire it: caller gets stale immediately, one background refresh.
	sharedCaps.mu.Lock()
	sharedCaps.snap.at = time.Now().Add(-2 * healthCacheTTL)
	sharedCaps.mu.Unlock()
	start := time.Now()
	stale := sharedCapabilities()
	if time.Since(start) > 40*time.Millisecond {
		t.Fatalf("stale-while-revalidate blocked for %s", time.Since(start))
	}
	if stale.pi {
		t.Fatalf("expected stale snapshot (pi=false), got %+v", stale)
	}
	deadline := time.Now().Add(2 * time.Second)
	for probes.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	// Wait for the refresh to land, then fresh value is served.
	for time.Now().Before(deadline) {
		if sharedCapabilities().pi {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !sharedCapabilities().pi {
		t.Fatal("background refresh never landed")
	}
	if got := probes.Load(); got != 2 {
		t.Fatalf("probes=%d want exactly 2", got)
	}
}

func webReqETag(h http.Handler, path, token, etag string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	r.Header.Set("X-HC-Token", token)
	if etag != "" {
		r.Header.Set("If-None-Match", etag)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

// Batch C: polling endpoints answer 304 to If-None-Match.
func TestPollingETag304(t *testing.T) {
	a, _ := testApp(t)
	ws := &webServer{app: a, token: testWebToken}
	h := ws.handler()
	for _, path := range []string{"/api/health", "/api/home", "/api/tasks", "/api/layouts/active"} {
		rec := webReqETag(h, path, testWebToken, "")
		if rec.Code != 200 {
			t.Fatalf("%s code=%d body=%s", path, rec.Code, rec.Body)
		}
		etag := rec.Header().Get("ETag")
		if etag == "" {
			t.Fatalf("%s missing ETag", path)
		}
		rec2 := webReqETag(h, path, testWebToken, etag)
		if rec2.Code != http.StatusNotModified {
			t.Fatalf("%s If-None-Match: code=%d want 304 body=%s", path, rec2.Code, rec2.Body)
		}
		if rec2.Body.Len() != 0 {
			t.Fatalf("%s 304 must have no body, got %d bytes", path, rec2.Body.Len())
		}
		// Weak validator + unquoted forms also match.
		if rec3 := webReqETag(h, path, testWebToken, "W/"+etag); rec3.Code != 304 {
			t.Fatalf("%s weak etag code=%d want 304", path, rec3.Code)
		}
	}
}

// Batch C: /api/tasks is summarized + paginated, newest first.
func TestTasksAPISummaryPagination(t *testing.T) {
	a, _ := testApp(t)
	base := time.Now().Add(-time.Hour)
	for i := 0; i < 5; i++ {
		status := "Completed"
		if i == 4 {
			status = "Failed"
		}
		a.store.State.Tasks = append(a.store.State.Tasks, &Task{
			ID: fmt.Sprintf("task-%d", i), BotID: "assistant", Status: status,
			Objective: strings.Repeat("目", 500), Result: strings.Repeat("果", 500),
			ProjectContext: strings.Repeat("x", 5000),
			CreatedAt:      base, UpdatedAt: base.Add(time.Duration(i) * time.Minute),
		})
	}
	ws := &webServer{app: a, token: testWebToken}
	h := ws.handler()

	rec := webReq(h, "GET", "/api/tasks?limit=2&offset=1", "", testWebToken)
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	if got := rec.Header().Get("X-Total-Count"); got != "5" {
		t.Fatalf("X-Total-Count=%q want 5", got)
	}
	var page []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page) != 2 || page[0]["id"] != "task-3" || page[1]["id"] != "task-2" {
		t.Fatalf("page=%v want [task-3 task-2] (newest first, offset 1)", page)
	}
	if _, leaked := page[0]["project_context"]; leaked {
		t.Fatal("summary leaked project_context")
	}
	if n := len([]rune(page[0]["objective"].(string))); n > 201 {
		t.Fatalf("objective not truncated: %d runes", n)
	}
	// Status filter + limit clamp.
	rec = webReq(h, "GET", "/api/tasks?status=Failed&limit=99999", "", testWebToken)
	json.Unmarshal(rec.Body.Bytes(), &page)
	if len(page) != 1 || page[0]["id"] != "task-4" {
		t.Fatalf("status filter page=%v", page)
	}
	if got := rec.Header().Get("X-Limit"); got != "500" {
		t.Fatalf("X-Limit=%q want clamped 500", got)
	}
	// Default page is capped too.
	rec = webReq(h, "GET", "/api/tasks", "", testWebToken)
	json.Unmarshal(rec.Body.Bytes(), &page)
	if len(page) != 5 {
		t.Fatalf("default page len=%d want 5", len(page))
	}
}

// Batch C: home zones capped, counts keep true totals, desk order sanitized.
func TestHomeCardsCapAndDeskSanitize(t *testing.T) {
	a, _ := testApp(t)
	for i := 0; i < homeCardCap+10; i++ {
		a.store.State.Tasks = append(a.store.State.Tasks, &Task{
			ID: fmt.Sprintf("q-%d", i), BotID: "assistant", Status: "Queued",
			Objective: "排隊", UpdatedAt: time.Now(),
		})
	}
	a.store.State.DeskOrder = []string{"assistant", "assistant", "ghost-bot", "architect"}
	h := a.buildHome()
	if h.Counts["waiting"] != homeCardCap+10 {
		t.Fatalf("counts.waiting=%d want true total %d", h.Counts["waiting"], homeCardCap+10)
	}
	if len(h.Waiting) != homeCardCap || !h.Truncated["waiting"] {
		t.Fatalf("waiting len=%d truncated=%v want %d/true", len(h.Waiting), h.Truncated, homeCardCap)
	}
	if len(h.DeskOrder) != 2 || h.DeskOrder[0] != "assistant" || h.DeskOrder[1] != "architect" {
		t.Fatalf("desk_order=%v want [assistant architect] (deduped, ghosts dropped)", h.DeskOrder)
	}
}
