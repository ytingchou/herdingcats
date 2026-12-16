package core

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// Fake Pi emitting tool events + text deltas; waits for steer when the
// prompt contains WAITSTEER, sleeps when it contains SLEEPLONG.
func writeStreamingFakePi(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "pi")
	script := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    *'"type":"steer"'*|*'"type": "steer"'*)
      echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"收到輕推，繼續完成。"}}'
      echo '{"type":"agent_end"}'
      ;;
    *'"type":"prompt"'*|*'"type": "prompt"'*)
      echo '{"type":"response","id":"herdingcats-1","success":true}'
      echo '{"type":"tool_execution_start","toolName":"read"}'
      echo '{"type":"message_update","assistantMessageEvent":{"type":"thinking_delta","delta":"hmm"}}'
      echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"正在處理"}}'
      echo '{"type":"tool_execution_end","toolName":"read"}'
      case "$line" in
        *WAITSTEER*) echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"（等輕推）"}}' ;;
        *SLEEPLONG*) sleep 30 ;;
        *) echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"，完成了。"}}'
           echo '{"type":"agent_end"}' ;;
      esac
      ;;
  esac
done
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPiRPCStreamingToolAndSteer(t *testing.T) {
	var mu sync.Mutex
	var events []StreamEvent
	ctrl := newJobControl()
	done := make(chan error, 1)
	go func() {
		_, err := RunPiRPC("WAITSTEER please", PiOptions{
			Binary: writeStreamingFakePi(t), Timeout: 10 * time.Second, Control: ctrl,
			Sink: func(se StreamEvent) { mu.Lock(); events = append(events, se); mu.Unlock() },
		})
		done <- err
	}()
	time.Sleep(300 * time.Millisecond)
	ctrl.Steer("請回報進度")
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("steer did not unblock fake pi")
	}
	mu.Lock()
	defer mu.Unlock()
	var text, labels string
	toolStart := false
	for _, e := range events {
		text += e.Text
		labels += e.Label + "|"
		if e.Type == "tool" && e.Phase == "start" && e.Tool == "read" {
			toolStart = true
		}
	}
	if !strings.Contains(text, "正在處理") || !strings.Contains(text, "收到輕推") {
		t.Fatalf("streamed text=%q events=%v", text, events)
	}
	if !toolStart || !strings.Contains(labels, "正在讀檔案") || !strings.Contains(labels, "思考中") {
		t.Fatalf("tool/thinking labels=%q toolStart=%v", labels, toolStart)
	}
}

func TestDemoStreamingReassembles(t *testing.T) {
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "0")
	a, _ := testApp(t)
	bot := mustBot(t, a, "assistant")
	var chunks []string
	full, err := RunDemoStream(bot, "幫我寫週報", func(se StreamEvent) {
		if se.Type == "text" {
			chunks = append(chunks, se.Text)
		}
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) < 5 || strings.Join(chunks, "") != full {
		t.Fatalf("chunks=%d reassembled mismatch", len(chunks))
	}
	if !strings.Contains(full, "DEMO") {
		t.Fatalf("demo label missing: %q", full[:80])
	}
}

func waitJob(t *testing.T, a *app, id string, timeout time.Duration) *Job {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		a.mu.Lock()
		j := a.findJob(id)
		status := ""
		if j != nil {
			status = j.Status
		}
		a.mu.Unlock()
		if status != "" && status != "running" {
			return j
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("job %s did not finish in %s", id, timeout)
	return nil
}

func TestJobSSESequenceAndReplay(t *testing.T) {
	t.Setenv("HERDINGCATS_DEMO", "1")
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "0")
	t.Setenv("HERDINGCATS_SSE_HEARTBEAT_MS", "100")
	ws, h := testWeb(t)
	srv := httptest.NewServer(h)
	defer srv.Close()
	_ = ws
	req, _ := http.NewRequest("POST", srv.URL+"/api/jobs", strings.NewReader(`{"text":"幫我寫週報","bot":"weekly-reporter"}`))
	req.Header.Set("X-HC-Token", testWebToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var created map[string]any
	json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	job := created["job"].(map[string]any)
	jobID := job["id"].(string)

	readEvents := func(url string, headers map[string]string) []JobEvent {
		r, _ := http.NewRequest("GET", url, nil)
		r.Header.Set("X-HC-Token", testWebToken)
		for k, v := range headers {
			r.Header.Set(k, v)
		}
		rs, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer rs.Body.Close()
		if ct := rs.Header.Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
			t.Fatalf("content-type=%s", ct)
		}
		var evs []JobEvent
		sc := bufio.NewScanner(rs.Body)
		sc.Buffer(make([]byte, 64*1024), 1<<20)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "data: ") {
				var ev JobEvent
				if json.Unmarshal([]byte(line[6:]), &ev) == nil {
					evs = append(evs, ev)
					if ev.Type == "done" || ev.Type == "error" {
						break
					}
				}
			}
		}
		return evs
	}
	evs := readEvents(srv.URL+"/api/jobs/"+jobID+"/events", nil)
	var text string
	sawStatus, sawDone := false, false
	var lastSeq int64
	for _, ev := range evs {
		if ev.Seq <= lastSeq && ev.Type != "heartbeat" {
			t.Fatalf("seq not increasing: %d after %d", ev.Seq, lastSeq)
		}
		if ev.Seq > lastSeq {
			lastSeq = ev.Seq
		}
		text += ev.Text
		if ev.Type == "status" {
			sawStatus = true
		}
		if ev.Type == "done" {
			sawDone = true
		}
	}
	if !sawStatus || !sawDone || !strings.Contains(text, "DEMO") {
		t.Fatalf("status=%v done=%v text=%.80q evs=%d", sawStatus, sawDone, text, len(evs))
	}
	// Replay from Last-Event-ID: only later events, still ends with done.
	replay := readEvents(srv.URL+"/api/jobs/"+jobID+"/events", map[string]string{"Last-Event-ID": "2"})
	for _, ev := range replay {
		if ev.Seq <= 2 {
			t.Fatalf("replay included old seq %d", ev.Seq)
		}
	}
	if len(replay) == 0 || replay[len(replay)-1].Type != "done" {
		t.Fatalf("replay=%v", replay)
	}
	// Token required for SSE too.
	r, _ := http.NewRequest("GET", srv.URL+"/api/jobs/"+jobID+"/events", nil)
	rs, _ := http.DefaultClient.Do(r)
	rs.Body.Close()
	if rs.StatusCode != 401 {
		t.Fatalf("no-token SSE code=%d", rs.StatusCode)
	}
}

func TestStuckWatchdogFakeClock(t *testing.T) {
	a, _ := testApp(t)
	now := time.Now()
	job := &Job{ID: "job-test", BotID: "assistant", TaskID: "task-x", Status: "running",
		Objective: "x", StartedAt: now, UpdatedAt: now}
	a.store.State.Jobs = append(a.store.State.Jobs, job)
	rt := &jobRuntime{job: job, control: newJobControl(), subs: map[chan JobEvent]bool{},
		done: make(chan struct{}), lastEventAt: now, notified: map[string]bool{},
		nowFn: func() time.Time { return now }}
	a.registerJobRT(rt)
	th := stuckThresholds{Idle: 45 * time.Second, LongTool: 3 * time.Minute, LongTotal: 15 * time.Minute}

	now = now.Add(30 * time.Second)
	a.checkStuck(rt, th)
	if len(rt.buffer) != 0 {
		t.Fatalf("noticed too early: %v", rt.buffer)
	}
	now = now.Add(30 * time.Second) // 60s idle
	a.checkStuck(rt, th)
	if len(rt.buffer) != 1 || rt.buffer[0].Type != "notice" || rt.buffer[0].Level != "idle" {
		t.Fatalf("idle notice=%v", rt.buffer)
	}
	if !strings.Contains(rt.buffer[0].Label, "可能卡住了") {
		t.Fatalf("label=%q", rt.buffer[0].Label)
	}
	// No repeat notice for same episode; inbox item created.
	a.checkStuck(rt, th)
	if len(rt.buffer) != 1 {
		t.Fatalf("repeat notice: %v", rt.buffer)
	}
	foundInbox := false
	for _, it := range a.store.State.Inbox {
		if it.Kind == "stuck" {
			foundInbox = true
		}
	}
	if !foundInbox {
		t.Fatal("stuck inbox item missing")
	}
	// Progress resets idle; long tool notices separately.
	a.emit(rt, JobEvent{Type: "tool", Tool: "bash", Phase: "start", Label: toolLabelZh("bash"), At: now})
	now = now.Add(4 * time.Minute)
	rt.lastEventAt = now // tool updates keep arriving but tool never ends
	a.checkStuck(rt, th)
	last := rt.buffer[len(rt.buffer)-1]
	if last.Level != "long-tool" {
		t.Fatalf("long-tool notice=%+v", last)
	}
	// Long total escalates.
	now = job.StartedAt.Add(16 * time.Minute)
	rt.lastEventAt = now
	rt.toolSince = time.Time{}
	a.checkStuck(rt, th)
	if rt.buffer[len(rt.buffer)-1].Level != "long-total" {
		t.Fatalf("long-total=%+v", rt.buffer[len(rt.buffer)-1])
	}
	if job.Status != "running" {
		t.Fatal("watchdog must never auto-kill")
	}
}

func TestJobSwitchBotCarriesContextAndCheapRerun(t *testing.T) {
	t.Setenv("HERDINGCATS_DEMO", "1")
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "0")
	a, _ := testApp(t)
	orig := &Job{ID: "job-orig", BotID: "assistant", Status: "error",
		Objective: "修登入逾時 bug", PartialText: "已找到 session 過期邏輯在 auth.go",
		LastProgress: "📖 正在讀檔案…", StartedAt: time.Now()}
	a.store.State.Jobs = append(a.store.State.Jobs, orig)
	next, err := a.jobAction(orig.ID, "switch", "architect", "")
	if err != nil {
		t.Fatal(err)
	}
	if next.BotID != "architect" || next.ParentJobID != orig.ID {
		t.Fatalf("switch job=%+v", next)
	}
	for _, want := range []string{"修登入逾時 bug", "auth.go", "接手"} {
		if !strings.Contains(next.Objective, want) {
			t.Fatalf("carried objective missing %q: %s", want, next.Objective)
		}
	}
	done := waitJob(t, a, next.ID, 10*time.Second)
	if done.Status != "done" || done.PartialText == "" {
		t.Fatalf("switched job status=%s", done.Status)
	}
	// Cheap rerun needs a configured cheap model.
	if _, err := a.jobAction(orig.ID, "cheap", "", ""); err == nil ||
		!strings.Contains(err.Error(), "快速") {
		t.Fatalf("cheap without config err=%v", err)
	}
	a.store.State.AISource = "existing-pi"
	a.store.State.ExistingPi = &ExistingPiSelection{Provider: "anthropic", Model: "big",
		CheapProvider: "anthropic", CheapModel: "small-fast"}
	cheapJob, err := a.jobAction(orig.ID, "cheap", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if cheapJob.Model != "anthropic/small-fast" {
		t.Fatalf("cheap model=%q", cheapJob.Model)
	}
	waitJob(t, a, cheapJob.ID, 10*time.Second)
}

func TestJobCancelAndInterruptedMarking(t *testing.T) {
	t.Setenv("HERDINGCATS_DEMO", "1")
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "30")
	a, _ := testApp(t)
	bot := mustBot(t, a, "assistant")
	job, err := a.startJob(bot, "寫一篇很長很長的報告，慢慢寫", "", bot.Name, execOptions{source: "web"}, "")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	if _, err := a.jobAction(job.ID, "cancel", "", ""); err != nil {
		t.Fatal(err)
	}
	done := waitJob(t, a, job.ID, 10*time.Second)
	if done.Status != "cancelled" {
		t.Fatalf("status=%s err=%s", done.Status, done.Error)
	}
	// Restart marking: running job with no runtime -> interrupted, retryable.
	ghost := &Job{ID: "job-ghost", BotID: "assistant", Status: "running",
		Objective: "被中斷的工作", PartialText: "寫到一半", StartedAt: time.Now()}
	a.store.State.Jobs = append(a.store.State.Jobs, ghost)
	if n := a.markInterruptedJobs(); n != 1 || ghost.Status != "interrupted" {
		t.Fatalf("interrupted n=%d status=%s", n, ghost.Status)
	}
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "0")
	retry, err := a.jobAction(ghost.ID, "retry", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(retry.Objective, "寫到一半") {
		t.Fatalf("retry objective lost partial: %s", retry.Objective)
	}
	waitJob(t, a, retry.ID, 10*time.Second)
}

func TestPatienceSettingsAPI(t *testing.T) {
	_, h := testWeb(t)
	rec := webReq(h, "POST", "/api/settings/patience", `{"patience":"fast"}`, testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "快速提醒") {
		t.Fatalf("set patience code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "GET", "/api/settings/patience", "", testWebToken)
	if !strings.Contains(rec.Body.String(), `"idle_seconds":20`) {
		t.Fatalf("get patience body=%s", rec.Body)
	}
	rec = webReq(h, "POST", "/api/settings/patience", `{"patience":"bogus"}`, testWebToken)
	if rec.Code != 400 {
		t.Fatalf("bogus patience code=%d", rec.Code)
	}
}
