package core

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMorningBriefingAggregation(t *testing.T) {
	a, _ := testApp(t)
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	a.mu.Lock()
	a.store.State.Tasks = append(a.store.State.Tasks,
		&Task{ID: "t1", BotID: "assistant", Objective: "昨日任務", Status: "completed", Result: "完成", UpdatedAt: yesterday},
		&Task{ID: "t2", BotID: "assistant", Objective: "夜間任務", Status: "completed", Source: "night", UpdatedAt: now},
		&Task{ID: "t3", BotID: "assistant", Objective: "進行中任務", Status: "running", UpdatedAt: now},
	)
	a.store.State.TriggerRuns = append(a.store.State.TriggerRuns,
		&TriggerRun{ID: "r1", TriggerID: "tr1", Status: "completed", CreatedAt: yesterday})
	a.store.State.Suggestions = append(a.store.State.Suggestions,
		&Suggestion{ID: "s1", Title: "今日建議一", Status: "open", UpdatedAt: now})
	a.store.State.Inbox = append(a.store.State.Inbox,
		&InboxItem{ID: "i1", Kind: "approval", Title: "核准我", Status: "open", CreatedAt: now})
	d := a.ensureDaily()
	d.OffWork = &OffWork{ID: "ow1", Status: "active", StartedAt: now.Add(-time.Hour)}
	mb := a.buildMorning(now)
	a.mu.Unlock()
	if !mb.FirstOpenToday {
		t.Fatal("first open should be true before seen")
	}
	if len(mb.Yesterday) != 1 || len(mb.Night) != 1 || len(mb.Triggers) != 1 ||
		len(mb.Suggestions) != 1 || len(mb.NeedsYou) != 1 || len(mb.Running) != 1 {
		t.Fatalf("aggregation wrong: %+v summary=%v", mb, mb.Summary)
	}
	a.markMorningSeen(now)
	a.mu.Lock()
	mb2 := a.buildMorning(now)
	a.mu.Unlock()
	if mb2.FirstOpenToday {
		t.Fatal("after seen, first_open_today must be false")
	}
}

func TestOffWorkNightQueueAndReconcile(t *testing.T) {
	a, _ := testApp(t)
	ow, queued, err := a.startOffWork("下班", []nightInput{{Objective: "整理週報", Bot: "assistant"}}, true)
	if err != nil || ow.Status != "active" || len(queued) != 1 {
		t.Fatalf("startOffWork: %v %+v", err, ow)
	}
	// DEMO job should finish; wait for reconcile to done/failed terminal.
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		a.mu.Lock()
		a.reconcileNightLocked()
		st := a.ensureDaily().NightQueue[0].Status
		a.mu.Unlock()
		if st == "done" || st == "failed" {
			if st != "done" {
				t.Fatalf("night task status=%s", st)
			}
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	a.endOffWork()
	a.mu.Lock()
	if a.ensureDaily().OffWork.Status != "done" {
		t.Fatal("offwork not ended")
	}
	a.mu.Unlock()
	if _, err := a.queueNight("  ", ""); err == nil {
		t.Fatal("empty night task must error")
	}
}

func TestDailyAPIAndTrayAndWidget(t *testing.T) {
	a, _ := testApp(t)
	ws := &webServer{app: a, token: testWebToken}
	srv := httptest.NewServer(ws.handler())
	defer srv.Close()
	do := func(method, path, body string) (int, map[string]any) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		req.Header.Set("X-HC-Token", testWebToken)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}
	code, mb := do("GET", "/api/daily/morning", "")
	if code != 200 || mb["greeting"] == nil || mb["first_open_today"] != true {
		t.Fatalf("morning code=%d body=%v", code, mb)
	}
	code, tray := do("GET", "/api/daily/tray", "")
	if code != 200 || tray["needs_you"] == nil {
		t.Fatalf("tray code=%d body=%v", code, tray)
	}
	code, r := do("POST", "/api/daily/offwork/start", `{"note":"下班","tasks":[{"objective":"夜間整理","bot":"assistant"}]}`)
	if code != 200 || r["offwork"] == nil {
		t.Fatalf("offwork start code=%d body=%v", code, r)
	}
	code, r = do("POST", "/api/daily/dispatch", `{"objective":"快速派工測試","bot":"assistant"}`)
	if code != 200 || r["job_id"] == nil {
		t.Fatalf("dispatch code=%d body=%v", code, r)
	}
	// Widget page requires token, serves compact HTML.
	resp, err := http.Get(srv.URL + "/widget?token=" + testWebToken)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("widget: %v %v", err, resp)
	}
	resp.Body.Close()
	resp, _ = http.Get(srv.URL + "/widget")
	if resp.StatusCode != 401 {
		t.Fatalf("widget without token = %d, want 401", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestAutostartEntry(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("HOME-based path is unix in tests")
	}
	a, _ := testApp(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	p, err := a.setAutostart(true, "/tmp/herdingcats")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(data), "herdingcats") {
		t.Fatalf("autostart file: %v %s", err, data)
	}
	if _, err := a.setAutostart(false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal("autostart file should be removed")
	}
}
