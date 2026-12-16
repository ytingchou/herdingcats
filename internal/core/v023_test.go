package core

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestClassifyAndDiagnose(t *testing.T) {
	cases := map[string]errClass{
		"pi RPC timed out after 10m": errTransient,
		"429 rate limit":             errTransient,
		"pi RPC 串流中斷：EOF":            errTransient,
		"Bot 只回覆了計畫/重述任務，未實際執行":      errIncomplete,
		"401 unauthorized":           errPermanent,
		"找不到 Pi（not found）":          errPermanent,
	}
	for msg, want := range cases {
		if got := classifyRunError(fmt.Errorf("%s", msg)); got != want {
			t.Fatalf("%q class=%s want %s", msg, got, want)
		}
		if diagnoseError(fmt.Errorf("%s", msg)) == "" {
			t.Fatalf("%q no diagnosis", msg)
		}
	}
	if classifyRunError(errCancelled) != errCancelledC {
		t.Fatal("cancelled class")
	}
}

func TestCompletionEvidence(t *testing.T) {
	if completionEvidenceOK("幫我修 bug", "已完成。", 0) {
		t.Fatal("bare done-claim must fail evidence")
	}
	if !completionEvidenceOK("幫我修 bug", "已完成，修改了 main.go，測試通過。", 1) {
		t.Fatal("evidence marker must pass")
	}
	if !completionEvidenceOK("什麼是 ACP？", "ACP 是協定。", 0) {
		t.Fatal("Q&A must pass")
	}
	if !completionEvidenceOK("幫我寫報告", strings.Repeat("內容", 400), 0) {
		t.Fatal("substantive deliverable must pass")
	}
}

func TestDeltaCoalescer(t *testing.T) {
	var got []StreamEvent
	c := newDeltaCoalescer(func(se StreamEvent) { got = append(got, se) })
	// v0.26: first delta emits immediately (first-token), later
	// deltas coalesce and flush before non-text events.
	c.sink(StreamEvent{Type: "text", Text: "a"})
	if len(got) != 1 || got[0].Text != "a" {
		t.Fatalf("first delta must emit immediately: %+v", got)
	}
	c.sink(StreamEvent{Type: "text", Text: "b"})
	c.sink(StreamEvent{Type: "text", Text: "c"})
	c.sink(StreamEvent{Type: "status", Label: "x"}) // flushes first
	if len(got) != 3 || got[1].Text != "bc" || got[2].Type != "status" {
		t.Fatalf("coalesced=%+v", got)
	}
}

// Fake Pi: tool fails, claims done without evidence, then on follow_up
// provides evidence. Must end Completed with ToolErrors counted.
func writeFakePiToolFail(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	path := filepath.Join(t.TempDir(), "pi")
	script := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    *'"type":"prompt"'*)
      echo '{"type":"tool_execution_start","toolName":"bash"}'
      echo '{"type":"tool_execution_end","toolName":"bash","isError":true}'
      echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"已完成。"}}'
      echo '{"type":"agent_end"}'
      ;;
    *follow_up*)
      echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"補上證據：修改了 main.go，go test 測試通過。"}}'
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

func TestToolErrorEvidenceFollowUp(t *testing.T) {
	res, err := RunPiRPC("prompt", PiOptions{Binary: writeFakePiToolFail(t),
		Timeout: 10 * time.Second, Objective: "幫我修 bug", FollowThrough: true})
	if err != nil {
		t.Fatalf("err=%v text=%q", err, res.Text)
	}
	if res.ToolErrors != 1 || res.FollowUps != 1 {
		t.Fatalf("toolErrors=%d followUps=%d", res.ToolErrors, res.FollowUps)
	}
	if !strings.Contains(res.Text, "測試通過") {
		t.Fatalf("text=%q", res.Text)
	}
}

// Transient demo failure retries with backoff and honest diagnosis;
// permanent failure does not blind-retry.
func TestTransientRetryDiagnosis(t *testing.T) {
	t.Setenv("HERDINGCATS_RETRY_BACKOFF_MS", "1")
	t.Setenv("HERDINGCATS_DEMO_FAIL_MODELS", "flaky-model")
	a, _ := testApp(t)
	bot := &Bot{ID: "assistant", Name: "Assistant", Model: "flaky-model"}
	// demo failure message is permanent-class; attempts stay bounded and
	// error carries a diagnosis next-step.
	task, _ := a.executeTaskOpts(bot, "hello", nil, "", execOptions{forceDemo: true})
	if task.Status != "Failed" || !strings.Contains(task.Error, "💡") {
		t.Fatalf("status=%s error=%q", task.Status, task.Error)
	}
	if task.Attempts > 3 {
		t.Fatalf("unbounded attempts=%d", task.Attempts)
	}
}

// Regression v0.22 CI: cancel through ACP bridge hung 30s because the
// fake Pi's sleep child held stdout open. Cancel must kill the process
// group and unblock reads immediately.
func TestCancelKillsSleepingChildPromptly(t *testing.T) {
	ctrl := newJobControl()
	done := make(chan error, 1)
	go func() {
		_, err := RunPiRPC("SLEEPLONG", PiOptions{
			Binary: writeStreamingFakePi(t), Timeout: time.Minute, Control: ctrl})
		done <- err
	}()
	time.Sleep(400 * time.Millisecond)
	start := time.Now()
	ctrl.Cancel()
	select {
	case err := <-done:
		if err != errCancelled {
			t.Fatalf("err=%v want cancelled", err)
		}
		if d := time.Since(start); d > 5*time.Second {
			t.Fatalf("cancel took %s", d)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("cancel did not finish (sleep child held stdout)")
	}
	ctrl.Cancel() // idempotent, no double-close panic
}
