package core

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPanicRecoveryMiddleware(t *testing.T) {
	a, _ := testApp(t)
	ws := &webServer{app: a, token: testWebToken}
	h := ws.recoverMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom-" + fakeHex(8))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/x", nil))
	if rec.Code != 500 {
		t.Fatalf("code %d", rec.Code)
	}
	data, err := os.ReadFile(filepath.Join(a.store.Home, "crash-reports.log"))
	if err != nil || !strings.Contains(string(data), "boom") {
		t.Fatalf("crash report missing: %v", err)
	}
}

func TestSpawnPanicDoesNotKill(t *testing.T) {
	a, _ := testApp(t)
	a.spawn(func() { panic("bg boom") })
	a.spawn(func() {})
	a.shutdownBackground() // must return, not crash
}

func TestCompactStateBounds(t *testing.T) {
	st := &State{}
	for i := 0; i < 5000; i++ {
		st.Executions = append(st.Executions, &Execution{})
		st.TriggerRuns = append(st.TriggerRuns, &TriggerRun{})
	}
	for i := 0; i < 500; i++ {
		st.Jobs = append(st.Jobs, &Job{Status: "done"})
	}
	st.Jobs = append(st.Jobs, &Job{Status: "running"})
	compactState(st)
	if len(st.Executions) != 2000 || len(st.TriggerRuns) != 500 {
		t.Fatalf("bounds: %d %d", len(st.Executions), len(st.TriggerRuns))
	}
	running := 0
	for _, j := range st.Jobs {
		if j.Status == "running" {
			running++
		}
	}
	if running != 1 || len(st.Jobs) != 201 {
		t.Fatalf("jobs kept %d running %d", len(st.Jobs), running)
	}
}

func TestBoundedLogRotation(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.log")
	for i := 0; i < 50; i++ {
		appendBoundedLog(p, strings.Repeat("x", 100), 1000)
	}
	st, _ := os.Stat(p)
	if st.Size() > 1200 {
		t.Fatalf("log unbounded %d", st.Size())
	}
	if _, err := os.Stat(p + ".1"); err != nil {
		t.Fatal("rotation file missing")
	}
}

func TestJobRTEvictionAndPartialCap(t *testing.T) {
	a, _ := testApp(t)
	for i := 0; i < 200; i++ {
		a.registerJobRT(&jobRuntime{job: &Job{ID: string(rune(i)) + "-job", Status: "done"}})
	}
	if len(a.jobRTs) > 65 {
		t.Fatalf("jobRTs unbounded %d", len(a.jobRTs))
	}
	if got := capPartialText(strings.Repeat("a", 300<<10)); len(got) > maxPartialText+100 {
		t.Fatalf("partial cap %d", len(got))
	}
}

func TestGoroutineLeakSpawn(t *testing.T) {
	a, _ := testApp(t)
	before := runtime.NumGoroutine()
	for i := 0; i < 100; i++ {
		a.spawn(func() { time.Sleep(time.Millisecond) })
	}
	a.shutdownBackground()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && runtime.NumGoroutine() > before+2 {
		time.Sleep(10 * time.Millisecond)
	}
	if runtime.NumGoroutine() > before+2 {
		t.Fatalf("goroutines leaked: before %d now %d", before, runtime.NumGoroutine())
	}
}

func BenchmarkCompactState(b *testing.B) {
	st := &State{}
	for i := 0; i < 5000; i++ {
		st.Executions = append(st.Executions, &Execution{})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cp := *st
		cp.Executions = append([]*Execution{}, st.Executions...)
		compactState(&cp)
	}
}

func BenchmarkCapPartialText(b *testing.B) {
	s := strings.Repeat("a", 300<<10)
	for i := 0; i < b.N; i++ {
		capPartialText(s)
	}
}
