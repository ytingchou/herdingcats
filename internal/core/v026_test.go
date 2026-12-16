package core

// v0.26.0 speed tests: complexity classifier + routing order, latency
// aggregation p50/p95, context trim/cache, Pi pool reuse (fake Pi) +
// no reuse after error, parallel read-only MCP batch, first-token
// immediate emit, /api/speed + CLI.

import (
	"context"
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

func TestComplexityClassifier(t *testing.T) {
	cases := []struct {
		obj   string
		atts  int
		level string
		route string
	}{
		{"你好", 0, "simple", "cheap-first"},
		{"今天星期幾？", 0, "simple", "cheap-first"},
		{"幫我整理這份週報的重點並摘要", 0, "medium", "cheap-first"},
		{"Please summarize and compare these two reports", 0, "medium", "cheap-first"},
		{"除錯這個 race condition 並重構整個架構", 0, "complex", "strong-first"},
		{"Design the architecture and debug the distributed migration", 0, "complex", "strong-first"},
		{"看一下附件", 3, "medium", "cheap-first"},
		{strings.Repeat("這是一段很長的背景說明。", 200), 0, "medium", "cheap-first"},
		{"步驟如下：\n1. 盤點\n2. 設計\n3. 實作\n4. 測試\n並做資安檢查與效能優化", 0, "complex", "strong-first"},
	}
	for _, c := range cases {
		d := classifyTaskComplexity(c.obj, c.atts)
		if d.Level != c.level || d.Route != c.route {
			t.Errorf("%q atts=%d: got %s/%s score=%d reasons=%v, want %s/%s",
				c.obj, c.atts, d.Level, d.Route, d.Score, d.Reasons, c.level, c.route)
		}
		if len(d.Reasons) == 0 {
			t.Errorf("%q: no reasons recorded", c.obj)
		}
	}
}

func TestRoutingOrder(t *testing.T) {
	if got := routeModelsForComplexity("simple", "cheap", "main", nil); fmt.Sprint(got) != "[cheap main]" {
		t.Fatalf("simple order=%v", got)
	}
	if got := routeModelsForComplexity("medium", "cheap", "main", nil); fmt.Sprint(got) != "[cheap main]" {
		t.Fatalf("medium order=%v", got)
	}
	if got := routeModelsForComplexity("complex", "cheap", "main", nil); fmt.Sprint(got) != "[main cheap]" {
		t.Fatalf("complex order=%v", got)
	}
	if got := routeModelsForComplexity("complex", "", "", []string{"a", "b", "c"}); fmt.Sprint(got) != "[c b a]" {
		t.Fatalf("botModels complex order=%v", got)
	}
	if got := routeModelsForComplexity("simple", "", "", []string{"a", "b"}); fmt.Sprint(got) != "[a b]" {
		t.Fatalf("botModels simple order=%v", got)
	}
	if got := routeModelsForComplexity("simple", "x", "x", nil); fmt.Sprint(got) != "[x]" {
		t.Fatalf("dedupe=%v", got)
	}
}

func TestLatencyAggregation(t *testing.T) {
	mk := func(model string, first *int64, total int64, ok bool) *LatencySample {
		return &LatencySample{Model: model, Mode: "pi-rpc", FirstTokenMS: first, TotalMS: total, Success: ok, At: time.Now()}
	}
	ip := func(v int64) *int64 { return &v }
	var samples []*LatencySample
	for i := int64(1); i <= 20; i++ {
		samples = append(samples, mk("m1", ip(i*10), i*100, i%5 != 0))
	}
	samples = append(samples, mk("m2", nil, 500, false)) // failed before first token
	models := aggregateLatency(samples)
	if len(models) != 2 {
		t.Fatalf("models=%+v", models)
	}
	m1 := models[0]
	if m1.Samples != 20 || m1.Success != 16 || m1.Fail != 4 || m1.FirstTokenSamples != 20 {
		t.Fatalf("m1 counts=%+v", m1)
	}
	// nearest-rank: p50 of 10..200 step10 = 100, p95 = 190
	if *m1.FirstTokenP50MS != 100 || *m1.FirstTokenP95MS != 190 {
		t.Fatalf("first p50/p95=%d/%d", *m1.FirstTokenP50MS, *m1.FirstTokenP95MS)
	}
	if *m1.TotalP50MS != 1000 || *m1.TotalP95MS != 1900 {
		t.Fatalf("total p50/p95=%d/%d", *m1.TotalP50MS, *m1.TotalP95MS)
	}
	m2 := models[1]
	if m2.FirstTokenP50MS != nil || m2.FirstTokenSamples != 0 {
		t.Fatalf("m2 first token must be unavailable: %+v", m2)
	}
	if got := aggregateLatency(nil); len(got) != 0 {
		t.Fatalf("empty aggregation=%v", got)
	}
}

func TestSpeedReportHonestEmptyAndAPI(t *testing.T) {
	a, buf := testApp(t)
	rep := a.buildSpeedReport()
	if rep.Available || rep.SampleCount != 0 || !strings.Contains(rep.Note, "unavailable") {
		t.Fatalf("empty report must be honest unavailable: %+v", rep)
	}
	// CLI text + JSON
	if err := a.cmdSpeed(nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "尚無延遲樣本") {
		t.Fatalf("cli speed empty: %s", buf.String())
	}
	// API through the real handler (token auth included)
	tok := newToken() // runtime-generated, never a literal (SAST guard)
	ws := &webServer{app: a, token: tok}
	req := httptest.NewRequest("GET", "/api/speed?token="+tok, nil)
	rec := httptest.NewRecorder()
	ws.handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("/api/speed code=%d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["available"] != false {
		t.Fatalf("/api/speed body=%s err=%v", rec.Body.String(), err)
	}
	// Record one sample -> available with p50/p95.
	a.mu.Lock()
	ms := int64(42)
	a.recordLatencyLocked(LatencySample{Model: "fast", Mode: "demo", FirstTokenMS: &ms, TotalMS: 100, Success: true})
	a.mu.Unlock()
	rep = a.buildSpeedReport()
	if !rep.Available || len(rep.Models) != 1 || *rep.Models[0].FirstTokenP50MS != 42 {
		t.Fatalf("report after sample: %+v", rep)
	}
	// Bounded history.
	a.mu.Lock()
	for i := 0; i < latencySampleCap+50; i++ {
		a.recordLatencyLocked(LatencySample{Model: "fast", Mode: "demo", TotalMS: 1, Success: true})
	}
	a.mu.Unlock()
	if n := len(a.store.State.LatencySamples); n != latencySampleCap {
		t.Fatalf("latency history=%d want cap %d", n, latencySampleCap)
	}
}

func TestTrimContextSection(t *testing.T) {
	s := strings.Repeat("頭", 500) + strings.Repeat("中", 500) + strings.Repeat("尾", 500)
	out, saved := trimContextSection(s, 300)
	if saved <= 0 || len([]rune(out)) > 300 {
		t.Fatalf("trim len=%d saved=%d", len([]rune(out)), saved)
	}
	if !strings.HasPrefix(out, "頭") || !strings.HasSuffix(out, "尾") {
		t.Fatalf("head/tail not preserved: %.20q...%.20q", out, out[len(out)-20:])
	}
	if !strings.Contains(out, "已修剪") {
		t.Fatalf("trim marker missing")
	}
	short, saved := trimContextSection("短", 300)
	if short != "短" || saved != 0 {
		t.Fatalf("short section changed: %q saved=%d", short, saved)
	}
}

func TestContextAssemblyCacheAndInvalidation(t *testing.T) {
	a, _ := testApp(t)
	bot, err := FindBot(a.store.Home, "assistant")
	if err != nil {
		t.Fatal(err)
	}
	// Long project context forces trimming; assembly caches per
	// bot+objective+fingerprint.
	task := &Task{ID: "task-cache", BotID: bot.ID, Objective: "整理週報",
		ProjectContext: "## 專案\n" + strings.Repeat("專案慣例說明。", 2000)}
	a.mu.Lock()
	prefix1, saved1, hit1 := a.assembleContextPrefix(bot, task, task.Objective)
	prefix2, _, hit2 := a.assembleContextPrefix(bot, task, task.Objective)
	a.mu.Unlock()
	if hit1 || !hit2 {
		t.Fatalf("cache hit flags: first=%v second=%v", hit1, hit2)
	}
	if prefix1 != prefix2 || !strings.HasSuffix(prefix1, "## 任務\n\n") {
		t.Fatalf("cached prefix mismatch")
	}
	if saved1 <= 0 {
		t.Fatalf("expected trimming savings, got %d", saved1)
	}
	stats := a.contextCacheStats()
	if stats["hits"].(int) != 1 || stats["misses"].(int) != 1 || stats["chars_saved"].(int) <= 0 {
		t.Fatalf("cache stats=%v", stats)
	}
	// Memory write invalidates (explicit hook + fingerprint).
	a.mu.Lock()
	a.upsertStructuredMemoryLocked("preference", "週報", "偏好先給結論", "test")
	_, _, hit3 := a.assembleContextPrefix(bot, task, task.Objective)
	a.mu.Unlock()
	if hit3 {
		t.Fatalf("assembly must miss after memory change")
	}
}

func TestFirstTokenImmediateEmit(t *testing.T) {
	var mu sync.Mutex
	var got []string
	c := newDeltaCoalescer(func(se StreamEvent) {
		mu.Lock()
		got = append(got, se.Type+":"+se.Text)
		mu.Unlock()
	})
	c.sink(StreamEvent{Type: "text", Text: "首"})
	mu.Lock()
	if len(got) != 1 || got[0] != "text:首" {
		mu.Unlock()
		t.Fatalf("first delta must emit immediately, got %v", got)
	}
	mu.Unlock()
	c.sink(StreamEvent{Type: "text", Text: "字"})
	c.flush()
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 2 || got[1] != "text:字" {
		t.Fatalf("coalesced second delta: %v", got)
	}
}

func TestParallelBoundedOrderAndLimit(t *testing.T) {
	var inflight, maxInflight atomic.Int32
	items := make([]int, 12)
	for i := range items {
		items[i] = i
	}
	results := make([]int, len(items))
	errs := parallelBounded(items, 3, func(i int) error {
		cur := inflight.Add(1)
		for {
			old := maxInflight.Load()
			if cur <= old || maxInflight.CompareAndSwap(old, cur) {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
		results[i] = i * 2
		inflight.Add(-1)
		return nil
	})
	for i, e := range errs {
		if e != nil || results[i] != i*2 {
			t.Fatalf("i=%d err=%v result=%d", i, e, results[i])
		}
	}
	if maxInflight.Load() > 3 || maxInflight.Load() < 2 {
		t.Fatalf("max inflight=%d want 2..3", maxInflight.Load())
	}
}

func TestMCPBatchReadOnlyParallelVsGatedSequential(t *testing.T) {
	a, _ := testApp(t)
	writeFakeMCP(t, a)
	ctx := context.Background()
	// echo_text is read-only via annotation: batch may parallelize.
	results, parallel, err := a.mcpCallToolsBatch(ctx, nil, true, []mcpBatchCall{
		{Server: "fake", Tool: "echo_text", Args: map[string]any{"msg": "a"}},
		{Server: "fake", Tool: "echo_text", Args: map[string]any{"msg": "b"}},
	})
	if err != nil || !parallel || len(results) != 2 || !results[0].OK || !results[1].OK {
		t.Fatalf("read-only batch parallel=%v err=%v results=%+v", parallel, err, results)
	}
	if !strings.Contains(results[0].Text, "msg=a") || !strings.Contains(results[1].Text, "msg=b") {
		t.Fatalf("batch order/results: %+v", results)
	}
	// A destructive tool in the batch forces sequential gated path.
	bot, err := FindBot(a.store.Home, "assistant")
	if err != nil {
		t.Fatal(err)
	}
	results, parallel, err = a.mcpCallToolsBatch(ctx, bot, false, []mcpBatchCall{
		{Server: "fake", Tool: "echo_text", Args: map[string]any{"msg": "a"}},
		{Server: "fake", Tool: "delete_file", Args: map[string]any{}},
	})
	if err != nil || parallel {
		t.Fatalf("gated batch must be sequential: parallel=%v err=%v", parallel, err)
	}
	if results[1] == nil || !results[1].NeedsApproval {
		t.Fatalf("destructive call must need approval: %+v", results[1])
	}
}

// Fake Pi that counts process starts via a counter file and can be
// told to fail (prompt containing FAILME -> RPC error event).
func writeCountingFakePi(t *testing.T, counter string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "pi")
	script := `#!/bin/sh
echo start >> "` + counter + `"
while IFS= read -r line; do
  case "$line" in
    *FAILME*)
      echo '{"type":"error","error":"boom"}'
      echo '{"type":"agent_end"}'
      ;;
    *'"type":"prompt"'*|*'"type":"follow_up"'*)
      id=$(echo "$line" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')
      echo "{\"type\":\"response\",\"id\":\"$id\",\"success\":true}"
      echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"ok"}}'
      echo '{"type":"agent_end"}'
      ;;
  esac
done
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func countStarts(t *testing.T, counter string) int {
	t.Helper()
	data, _ := os.ReadFile(counter)
	return strings.Count(string(data), "start")
}

func TestPiPoolReuseAndNoReuseAfterError(t *testing.T) {
	counter := filepath.Join(t.TempDir(), "starts")
	bin := writeCountingFakePi(t, counter)
	t.Setenv("HERDINGCATS_PI_POOL", "1")
	globalPiPool.closeAll()
	t.Cleanup(globalPiPool.closeAll)
	opts := PiOptions{Binary: bin, Provider: "p", Model: "m", Name: "herdingcats-assistant",
		WorkDir: t.TempDir(), Timeout: 10 * time.Second}
	// Two successful runs reuse one process.
	for i := 0; i < 2; i++ {
		res, err := RunPiRPC("hello", opts)
		if err != nil || res.Text != "ok" {
			t.Fatalf("run %d: res=%+v err=%v", i, res, err)
		}
	}
	if n := countStarts(t, counter); n != 1 {
		t.Fatalf("pool reuse: starts=%d want 1", n)
	}
	stats := piPoolStats()
	if stats["hits"].(int) < 1 || stats["idle"].(int) != 1 {
		t.Fatalf("pool stats=%v", stats)
	}
	// Error run: process must be discarded, never reused.
	if _, err := RunPiRPC("FAILME please", opts); err == nil {
		t.Fatalf("FAILME run must error")
	}
	if n := countStarts(t, counter); n != 1 {
		t.Fatalf("error run should reuse checkout then discard: starts=%d", n)
	}
	res, err := RunPiRPC("hello again", opts)
	if err != nil || res.Text != "ok" {
		t.Fatalf("post-error run: %+v %v", res, err)
	}
	if n := countStarts(t, counter); n != 2 {
		t.Fatalf("after error a fresh process must spawn: starts=%d want 2", n)
	}
	// Different Bot name = different key = no cross-Bot reuse.
	opts2 := opts
	opts2.Name = "herdingcats-weekly-reporter"
	if _, err := RunPiRPC("hello", opts2); err != nil {
		t.Fatal(err)
	}
	if n := countStarts(t, counter); n != 3 {
		t.Fatalf("different bot must not reuse: starts=%d want 3", n)
	}
	// Pool disabled: spawn every time.
	t.Setenv("HERDINGCATS_PI_POOL", "0")
	globalPiPool.closeAll()
	for i := 0; i < 2; i++ {
		if _, err := RunPiRPC("hello", opts); err != nil {
			t.Fatal(err)
		}
	}
	if n := countStarts(t, counter); n != 5 {
		t.Fatalf("pool disabled spawns each time: starts=%d want 5", n)
	}
	// NoPool (temporary) also spawns fresh even when pool enabled.
	t.Setenv("HERDINGCATS_PI_POOL", "1")
	opts.NoPool = true
	if _, err := RunPiRPC("hello", opts); err != nil {
		t.Fatal(err)
	}
	if n := countStarts(t, counter); n != 6 {
		t.Fatalf("NoPool spawns fresh: starts=%d want 6", n)
	}
}

func TestRunTaskRecordsRouteAndLatency(t *testing.T) {
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "0")
	a, _ := testApp(t)
	bot, err := FindBot(a.store.Home, "assistant")
	if err != nil {
		t.Fatal(err)
	}
	task, err := a.executeTaskOpts(bot, "除錯 race condition 並重構架構", nil, "",
		execOptions{forceDemo: true, source: "test", route: "cheap-first"})
	if err != nil {
		t.Fatal(err)
	}
	if task.Complexity != "complex" || task.RouteDecision == "" || task.RouteReason == "" {
		t.Fatalf("route decision not recorded: %+v", task)
	}
	if task.FirstTokenMS == nil {
		t.Fatalf("first token not measured")
	}
	if len(a.store.State.LatencySamples) == 0 {
		t.Fatalf("latency sample not recorded")
	}
	s := a.store.State.LatencySamples[len(a.store.State.LatencySamples)-1]
	if s.Mode != "demo" || !s.Success || s.Complexity != "complex" {
		t.Fatalf("latency sample=%+v", s)
	}
	// Cat helper FAQ covers speed.
	if ans := matchHelperFAQ("為什麼變慢了"); !strings.Contains(ans, "速度") {
		t.Fatalf("helper FAQ speed answer=%q", ans)
	}
	_ = http.MethodGet
}
