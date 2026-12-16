package core

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func resetPiGlobals(t *testing.T) {
	t.Helper()
	setConfiguredPiPath("")
	setLastPiRPCError("", time.Time{})
	invalidateCapabilityCache()
	t.Cleanup(func() {
		setConfiguredPiPath("")
		setLastPiRPCError("", time.Time{})
		invalidateCapabilityCache()
	})
}

func writeExec(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPiDiscoveryCommonPathsAndExplicit(t *testing.T) {
	resetPiGlobals(t)
	if runtime.GOOS == "windows" {
		t.Skip("unix fixture")
	}
	home := t.TempDir()
	pi := writeExec(t, filepath.Join(home, ".local", "bin", "pi"), "#!/bin/sh\necho pi 1.0\n")
	noPath := func(string) (string, error) { return "", errors.New("not in PATH") }
	env := func(k string) string { return "" }

	res := resolvePiBinaryIn("", "linux", env, home, noPath)
	if !res.Installed || res.Path != pi || res.Source != "common" {
		t.Fatalf("common discovery: %+v", res)
	}
	if len(res.SearchedPaths) < 2 || res.SearchedPaths[0] != "PATH: pi" {
		t.Fatalf("searched paths: %v", res.SearchedPaths)
	}
	// Explicit directory (config) wins over PATH/common.
	other := writeExec(t, filepath.Join(t.TempDir(), "pi"), "#!/bin/sh\necho other\n")
	res = resolvePiBinaryIn(filepath.Dir(other), "linux", env, home, noPath)
	if !res.Installed || res.Path != other || res.Source != "config" {
		t.Fatalf("config dir: %+v", res)
	}
	// Env wins over config.
	envPi := func(k string) string {
		if k == "HERDINGCATS_PI_PATH" {
			return pi
		}
		return ""
	}
	res = resolvePiBinaryIn(other, "linux", envPi, home, noPath)
	if res.Path != pi || res.Source != "env" {
		t.Fatalf("env priority: %+v", res)
	}
	// Invalid explicit path: precise, no silent fallback.
	res = resolvePiBinaryIn(filepath.Join(home, "nope", "pi"), "linux", env, home, noPath)
	if res.Installed || !strings.Contains(res.Detail, "不存在") {
		t.Fatalf("invalid explicit: %+v", res)
	}
	// Not found anywhere: searched list includes PATH + candidates.
	res = resolvePiBinaryIn("", "linux", env, t.TempDir(), noPath)
	if res.Installed || len(res.SearchedPaths) < 10 || res.SearchedPaths[0] != "PATH: pi" {
		t.Fatalf("not found: %+v", res)
	}
	// Windows candidate generation covers npm/scoop/choco/Program Files.
	winEnv := func(k string) string {
		return map[string]string{
			"LOCALAPPDATA": `C:\Users\u\AppData\Local`,
			"APPDATA":      `C:\Users\u\AppData\Roaming`,
			"ProgramFiles": `C:\Program Files`,
			"ProgramData":  `C:\ProgramData`,
		}[k]
	}
	joined := strings.Join(piCandidatePaths("windows", winEnv, `C:\Users\u`), "|")
	for _, want := range []string{"npm", "scoop", "chocolatey", "Program Files", "Volta", "pnpm", ".bun"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("windows candidates missing %q: %s", want, joined)
		}
	}
	// macOS brew + linux nvm/volta/bun candidates.
	macJoined := strings.Join(piCandidatePaths("darwin", env, home), "|")
	if !strings.Contains(macJoined, "/opt/homebrew/bin") {
		t.Fatalf("darwin candidates: %s", macJoined)
	}
	linuxJoined := strings.Join(piCandidatePaths("linux", env, home), "|")
	for _, want := range []string{".local", "/usr/local/bin", ".volta", ".bun", "pnpm"} {
		if !strings.Contains(linuxJoined, want) {
			t.Fatalf("linux candidates missing %q: %s", want, linuxJoined)
		}
	}
}

// Multi-step fake Pi: first turn only plans, follow_up executes with a
// tool then reports. ALWAYSPLAN never executes.
func writeFollowThroughFakePi(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	script := `#!/bin/sh
if [ "$1" = "--version" ]; then echo 'pi 9.9.9'; exit 0; fi
if [ "$1" = "--list-models" ]; then echo 'anthropic claude-sonnet-4 200k'; exit 0; fi
while IFS= read -r line; do
  case "$line" in
    *'"type":"follow_up"'*|*'"type": "follow_up"'*)
      case "$line" in
        *ALWAYSPLAN*)
          echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"我會繼續規劃步驟如下。"}}'
          echo '{"type":"agent_end"}' ;;
        *)
          echo '{"type":"tool_execution_start","toolName":"bash"}'
          echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"已執行修正，"}}'
          echo '{"type":"tool_execution_end","toolName":"bash"}'
          echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"測試通過。已完成。"}}'
          echo '{"type":"agent_end"}' ;;
      esac ;;
    *'"type":"prompt"'*|*'"type": "prompt"'*)
      echo '{"type":"response","id":"herdingcats-1","success":true}'
      echo '{"type":"message_update","assistantMessageEvent":{"type":"thinking_delta","delta":"secret-thinking"}}'
      echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"好的，我會修這個 bug，計畫如下：先看程式再改。"}}'
      echo '{"type":"agent_end"}' ;;
  esac
done
`
	return writeExec(t, filepath.Join(t.TempDir(), "pi"), script)
}

func TestPiRPCFollowThroughMultiStep(t *testing.T) {
	var events []StreamEvent
	res, err := RunPiRPC("修這個 bug", PiOptions{
		Binary: writeFollowThroughFakePi(t), Timeout: 10 * time.Second,
		Objective: "修這個 bug", FollowThrough: true,
		Sink: func(se StreamEvent) { events = append(events, se) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.FollowUps != 1 || res.ToolCalls != 1 || res.Incomplete {
		t.Fatalf("follow-through result: %+v", res)
	}
	for _, want := range []string{"計畫如下", "已執行修正", "測試通過"} {
		if !strings.Contains(res.Text, want) {
			t.Fatalf("result missing %q: %q", want, res.Text)
		}
	}
	if strings.Contains(res.Text, "secret-thinking") {
		t.Fatalf("thinking leaked into result: %q", res.Text)
	}
	// Streaming: text -> status(follow-through) -> tool -> text, in order.
	var kinds []string
	for _, e := range events {
		if e.Type == "text" && e.Text != "" {
			kinds = append(kinds, "text")
		} else if e.Type == "tool" {
			kinds = append(kinds, "tool:"+e.Phase)
		} else if e.Type == "status" && strings.Contains(e.Label, "實際執行") {
			kinds = append(kinds, "followup-status")
		}
	}
	joined := strings.Join(kinds, ",")
	if !strings.Contains(joined, "text,followup-status,text,tool:start") ||
		!strings.HasSuffix(joined, "text") {
		t.Fatalf("stream order: %s", joined)
	}
}

func TestPiRPCPlanOnlyIsHonestFailure(t *testing.T) {
	res, err := RunPiRPC("ALWAYSPLAN 修這個 bug", PiOptions{
		Binary: writeFollowThroughFakePi(t), Timeout: 10 * time.Second,
		Objective: "ALWAYSPLAN 修這個 bug", FollowThrough: true, MaxFollowUps: 2,
	})
	if err == nil || !strings.Contains(err.Error(), "未實際執行") {
		t.Fatalf("plan-only must fail honestly, err=%v res=%+v", err, res)
	}
	if res == nil || !res.Incomplete || res.FollowUps != 2 {
		t.Fatalf("incomplete flags: %+v", res)
	}
}

func TestPiRPCMultiMessageAndErrorEvent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	script := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    *'"type":"prompt"'*)
      echo '{"type":"response","id":"herdingcats-1","success":true}'
      echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"第一段。"}}'
      echo '{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"第一段。"}]}}'
      echo '{"type":"tool_execution_start","toolName":"read"}'
      echo '{"type":"tool_execution_end","toolName":"read"}'
      echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"第二段，已完成。"}}'
      echo '{"type":"agent_end","messages":[{"role":"assistant","content":[{"type":"text","text":"第二段，已完成。"}]}]}'
      ;;
  esac
done
`
	pi := writeExec(t, filepath.Join(t.TempDir(), "pi"), script)
	res, err := RunPiRPC("整理重點", PiOptions{Binary: pi, Timeout: 10 * time.Second,
		Objective: "整理重點", FollowThrough: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "第一段。第二段，已完成。" || res.ToolCalls != 1 {
		t.Fatalf("multi-message text=%q tools=%d", res.Text, res.ToolCalls)
	}

	// Auth error event: precise failure, not empty-result.
	script2 := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    *'"type":"prompt"'*)
      echo '{"type":"response","id":"herdingcats-1","success":true}'
      echo '{"type":"message_end","message":{"role":"assistant","stopReason":"error","errorMessage":"No API key found for provider anthropic","content":[]}}'
      echo '{"type":"agent_end"}'
      ;;
  esac
done
`
	pi2 := writeExec(t, filepath.Join(t.TempDir(), "pi"), script2)
	_, err = RunPiRPC("hi", PiOptions{Binary: pi2, Timeout: 10 * time.Second})
	if err == nil || !strings.Contains(err.Error(), "No API key") {
		t.Fatalf("auth error not surfaced: %v", err)
	}
	if !looksAuthOrModelError(err.Error()) {
		t.Fatalf("auth classification failed: %v", err)
	}
}

func TestPiStatusReasonsAndSetupPiPath(t *testing.T) {
	resetPiGlobals(t)
	a, _, _ := setupTestApp(t)
	t.Setenv("HERDINGCATS_DEMO", "")
	t.Setenv("HERDINGCATS_PI_PATH", "")
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	for _, k := range knownProviderEnvKeys {
		t.Setenv(k, "")
	}
	st := a.piStatus(nil)
	if !st.Demo || st.ReasonCode != "pi_not_found" || len(st.SearchedPaths) < 5 || st.FixAction != "set_pi_path" {
		t.Fatalf("not-found status: %+v", st)
	}
	// Invalid explicit path via CLI: rejected, not saved.
	if err := a.cmdSetup([]string{"pi-path", filepath.Join(t.TempDir(), "nope")}); err == nil {
		t.Fatal("invalid pi-path accepted")
	}
	if a.store.State.PiPath != "" {
		t.Fatalf("invalid path saved: %q", a.store.State.PiPath)
	}
	// Valid fake pi: saved, but auth/model missing -> precise demo reason.
	pi := writeFollowThroughFakePi(t)
	if err := a.cmdSetup([]string{"pi-path", pi}); err != nil {
		t.Fatal(err)
	}
	if a.store.State.PiPath != pi {
		t.Fatalf("pi path not saved: %q", a.store.State.PiPath)
	}
	st = a.piStatus(nil)
	if !st.Installed || st.Path != pi || st.Source != "config" ||
		st.ReasonCode != "pi_auth_or_model_missing" || !st.Demo {
		t.Fatalf("auth-missing status: %+v", st)
	}
	// Configure AI + record RPC failure -> pi_rpc_failed / auth variant.
	a.store.State.AISource = "existing-pi"
	a.store.State.ExistingPi = &ExistingPiSelection{Provider: "anthropic", Model: "claude-sonnet-4"}
	a.recordPiRPCResult(errors.New("connection refused by provider"))
	st = a.piStatus(nil)
	if st.Demo || st.ReasonCode != "pi_rpc_failed" || !strings.Contains(st.Reason, "connection refused") {
		t.Fatalf("rpc-failed status: %+v", st)
	}
	a.recordPiRPCResult(errors.New("401 unauthorized: invalid api key"))
	if st = a.piStatus(nil); st.ReasonCode != "pi_auth_or_model_missing" {
		t.Fatalf("rpc auth status: %+v", st)
	}
	a.recordPiRPCResult(nil)
	if st = a.piStatus(nil); st.Demo || st.ReasonCode != "" {
		t.Fatalf("ready status: %+v", st)
	}
	// Clear restores auto-detection.
	if err := a.cmdSetup([]string{"pi-path", "clear"}); err != nil {
		t.Fatal(err)
	}
	if a.store.State.PiPath != "" {
		t.Fatal("pi-path clear failed")
	}
}

func TestSetupPiPathAPIAndAssistantEndpoints(t *testing.T) {
	resetPiGlobals(t)
	a, _, _ := setupTestApp(t)
	t.Setenv("HERDINGCATS_DEMO", "")
	t.Setenv("HERDINGCATS_PI_PATH", "")
	ws := &webServer{app: a, token: testWebToken}
	h := ws.handler()
	pi := writeFollowThroughFakePi(t)
	rec := webReq(h, "POST", "/api/setup/pi-path", `{"path":"`+pi+`"}`, testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"pi_status"`) ||
		!strings.Contains(rec.Body.String(), pi) {
		t.Fatalf("pi-path API code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "POST", "/api/setup/pi-path", `{"path":"/no/such/pi"}`, testWebToken)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "不存在") {
		t.Fatalf("invalid pi-path API code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "GET", "/api/setup", "", testWebToken)
	for _, want := range []string{`"pi_status"`, `"pi_searched_paths"`, `"demo_reason_code"`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("setup GET missing %s: %s", want, rec.Body)
		}
	}
	rec = webReq(h, "GET", "/api/assistant", "", testWebToken)
	for _, want := range []string{`"default_bot":"assistant"`, `"quick_actions"`, `"conversation"`, `"pi_status"`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("assistant API missing %s: %s", want, rec.Body)
		}
	}
	rec = webReq(h, "GET", "/api/quick-actions", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "整理重點") {
		t.Fatalf("quick-actions code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "GET", "/api/health", "", testWebToken)
	for _, want := range []string{`"pi_status"`, `"demo_reason_code"`, `"pi_searched_paths"`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("health missing %s: %s", want, rec.Body)
		}
	}
}

func TestAssistantEnsureMemoryAndJobActions(t *testing.T) {
	resetPiGlobals(t)
	a, _ := testApp(t) // DEMO forced: job flow without Pi
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "0")
	// Delete assistant: ensure + default routing recreate it.
	if err := os.RemoveAll(filepath.Join(a.store.Home, "bots", "assistant")); err != nil {
		t.Fatal(err)
	}
	bot, err := a.ensureAssistantBot()
	if err != nil || bot.ID != "assistant" {
		t.Fatalf("ensure assistant: %v %+v", err, bot)
	}
	if rule := routeAsk("幫我寫一首詩"); rule.bot != "assistant" {
		t.Fatalf("default route: %+v", rule)
	}
	// Conversation memory: completed turn is injected next time.
	task := &Task{ID: "task-mem-1", BotID: "assistant", Objective: "我叫小明，喜歡貓", Status: "Completed"}
	a.mu.Lock()
	a.recordContextTurn(bot, task, "記住了，小明喜歡貓。", nil)
	prefix := a.conversationPrefix("assistant", "", "task-next")
	a.mu.Unlock()
	if !strings.Contains(prefix, "小明") || !strings.Contains(prefix, "先前對話") {
		t.Fatalf("conversation prefix: %q", prefix)
	}
	// Job + regenerate / follow-up / suggestions.
	job, err := a.startJob(bot, "幫我整理會議重點", "", bot.Name, execOptions{source: "web"}, "")
	if err != nil {
		t.Fatal(err)
	}
	done := waitJob(t, a, job.ID, 10*time.Second)
	if done.Status != "done" {
		t.Fatalf("job status=%s err=%s", done.Status, done.Error)
	}
	view := a.jobView(done)
	sug, _ := view["follow_up_suggestions"].([]FollowUpSuggestion)
	if len(sug) == 0 {
		t.Fatalf("no follow-up suggestions: %v", view)
	}
	regen, err := a.jobAction(job.ID, "regenerate", "", "")
	if err != nil || regen.ParentJobID != job.ID || regen.Objective != job.Objective {
		t.Fatalf("regenerate: %v %+v", err, regen)
	}
	waitJob(t, a, regen.ID, 10*time.Second)
	follow, err := a.jobAction(job.ID, "follow-up", "", "把剛才的重點精簡成三行")
	if err != nil || follow.Objective != "把剛才的重點精簡成三行" || follow.ParentJobID != job.ID {
		t.Fatalf("follow-up: %v %+v", err, follow)
	}
	waitJob(t, a, follow.ID, 10*time.Second)
	if _, err := a.jobAction(job.ID, "follow-up", "", "  "); err == nil {
		t.Fatal("empty follow-up accepted")
	}
	// Interrupt alias cancels a running job.
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "30")
	slow, err := a.startJob(bot, "寫一篇很長的報告慢慢寫", "", bot.Name, execOptions{source: "web"}, "")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(120 * time.Millisecond)
	if _, err := a.jobAction(slow.ID, "interrupt", "", ""); err != nil {
		t.Fatal(err)
	}
	if done := waitJob(t, a, slow.ID, 10*time.Second); done.Status != "cancelled" {
		t.Fatalf("interrupt status=%s", done.Status)
	}
}

func TestJobHonestFailureWithFakePi(t *testing.T) {
	resetPiGlobals(t)
	a, _, _ := setupTestApp(t)
	t.Setenv("HERDINGCATS_DEMO", "")
	t.Setenv("HERDINGCATS_PI_PATH", writeFollowThroughFakePi(t))
	t.Setenv("HERDINGCATS_NO_AUTO_RETRY", "1")
	a.store.State.AISource = "existing-pi"
	a.store.State.ExistingPi = &ExistingPiSelection{Provider: "anthropic", Model: "claude-sonnet-4"}
	bot := mustBot(t, a, "assistant")
	job, err := a.startJob(bot, "ALWAYSPLAN 修這個 bug", "", bot.Name, execOptions{source: "web"}, "")
	if err != nil {
		t.Fatal(err)
	}
	done := waitJob(t, a, job.ID, 15*time.Second)
	if done.Status != "error" || !strings.Contains(done.Error, "未實際執行") {
		t.Fatalf("plan-only job must be error, got status=%s err=%q progress=%q",
			done.Status, done.Error, done.LastProgress)
	}
	// RPC failure recorded for banner.
	if a.store.State.LastPiRPCError == "" {
		t.Fatal("last RPC error not recorded")
	}
}
