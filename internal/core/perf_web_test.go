package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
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
	ws := &webServer{app: a, token: "test-token"}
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
	if rec := webReq(h, "GET", "/api/health", "", "test-token"); rec.Code != 200 {
		t.Fatalf("warm health code=%d", rec.Code)
	}

	start := time.Now()
	rec := webReq(h, "POST", "/api/inbox/"+item.ID+"/approve", `{}`, "test-token")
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
		rec = webReq(h, "GET", path, "", "test-token")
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
	ws := &webServer{app: a, token: "test-token"}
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
	rec := webReq(h, "POST", "/api/inbox/"+item.ID+"/approve", `{}`, "test-token")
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
