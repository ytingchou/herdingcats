package core

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// --- capability detection: never fake a successful integration ---

type Capability struct {
	Name           string   `json:"name"`
	Installed      bool     `json:"installed"`
	Path           string   `json:"path,omitempty"`
	Version        string   `json:"version,omitempty"`
	Detail         string   `json:"detail,omitempty"`
	Source         string   `json:"source,omitempty"` // pi: env|config|path|common
	SearchedPaths  []string `json:"searched_paths,omitempty"`
	ConfiguredPath string   `json:"configured_path,omitempty"`
	EnvPath        string   `json:"env_path,omitempty"`
}

func LookPath(name string) Capability {
	p, err := exec.LookPath(name)
	if err != nil {
		return Capability{Name: name, Installed: false, Detail: "not found in PATH"}
	}
	return Capability{Name: name, Installed: true, Path: p}
}

func probeVersion(path string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, args...).CombinedOutput()
	if err != nil && len(out) == 0 {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 {
		return strings.TrimSpace(lines[0])
	}
	return ""
}

// PiCapability resolves Pi via env > saved config (process mirror) >
// PATH > common install locations (see pi_discovery.go), then probes
// the version of the resolved binary.
func PiCapability() Capability { return PiCapabilityConfigured(configuredPiPathGlobal()) }

func PiCapabilityConfigured(configured string) Capability {
	res := resolvePiBinary(configured)
	c := Capability{Name: "pi", Installed: res.Installed, Path: res.Path,
		Source: res.Source, SearchedPaths: res.SearchedPaths,
		ConfiguredPath: res.ConfiguredPath, EnvPath: res.EnvPath, Detail: res.Detail}
	if c.Installed {
		c.Version = probeVersion(c.Path, "--version")
		if c.Version == "" {
			c.Version = probeVersion(c.Path, "--help")
		}
	}
	return c
}

func HerdrCapability() Capability {
	c := LookPath("herdr")
	if c.Installed {
		c.Version = probeVersion(c.Path, "--version")
		groups := HerdrCommandGroups(c.Path)
		if len(groups) > 0 {
			c.Detail = "command groups: " + strings.Join(groups, ", ")
		}
	}
	if os.Getenv("HERDR_ENV") == "1" {
		c.Detail = strings.TrimSpace(c.Detail + " [inside Herdr pane: HERDR_ENV=1, control allowed]")
	} else {
		c.Detail = strings.TrimSpace(c.Detail + " [not inside Herdr pane: control commands refused without --force-external]")
	}
	return c
}

// HerdrCommandGroups probes `herdr --help` for known command groups.
// The installed binary is the authority; we never assume a group exists.
func HerdrCommandGroups(path string) []string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "--help").CombinedOutput()
	if err != nil && len(out) == 0 {
		return nil
	}
	known := []string{"agent", "pane", "workspace", "tab", "worktree", "terminal", "notification", "integration", "session", "machine"}
	var found []string
	text := string(out)
	for _, k := range known {
		if strings.Contains(text, k) {
			found = append(found, k)
		}
	}
	return found
}

// HerdrControl runs a Herdr control command. Per verified contract, control
// is only supported inside a Herdr pane (HERDR_ENV=1); outside, refuse
// unless explicitly forced with a warning.
func HerdrControl(args []string, forceExternal bool) (string, error) {
	c := LookPath("herdr")
	if !c.Installed {
		return "", fmt.Errorf("herdr is not installed; install Herdr first (herdingcats doctor shows status)")
	}
	if os.Getenv("HERDR_ENV") != "1" && !forceExternal {
		return "", fmt.Errorf("refusing Herdr control outside a Herdr pane (HERDR_ENV!=1); run inside Herdr or pass --force-external")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, c.Path, args...).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("herdr %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// HerdrStartAgent builds/runs: herdr agent start <name> --kind <kind> --pane <id> [-- args...]
// Agent names must match [a-z][a-z0-9_-]{0,31}.
func HerdrStartAgent(name, kind, pane string, extra []string, forceExternal bool) (string, error) {
	if !ValidID(name) || len(name) > 32 {
		return "", fmt.Errorf("herdr agent name %q must match [a-z][a-z0-9_-]{0,31}", name)
	}
	args := []string{"agent", "start", name, "--kind", kind, "--pane", pane}
	if len(extra) > 0 {
		args = append(args, "--")
		args = append(args, extra...)
	}
	return HerdrControl(args, forceExternal)
}

// --- Fake / demo runtime: deterministic, clearly labeled, no tokens ---

// RunDemoWithReason labels the demo with the precise degraded reason so
// users never mistake an echoed plan for real work.
func RunDemoWithReason(bot *Bot, objective, reason string) string {
	if reason == "" {
		return RunDemo(bot, objective)
	}
	return "[DEMO 練習模式 — " + reason + "]\n\n" + RunDemo(bot, objective)
}

func RunDemo(bot *Bot, objective string) string {
	return fmt.Sprintf(`[DEMO runtime — Pi not used, no model tokens consumed]
Bot: %s (%s, role: %s)
Objective: %s

Demo execution plan:
1. Interpret the objective against the Bot's SOUL.md/AGENTS.md boundaries.
2. Gather evidence (files, Git, tools) before acting.
3. Execute the smallest complete slice; delegate to other Bots when useful.
4. Verify against acceptance criteria and report evidence.

This is a deterministic offline demonstration. Install Pi Coding Agent and
re-run to execute with a real model; HerdingCats will detect it automatically
(herdingcats doctor). Task history, delegation, and scheduling work identically
in demo mode so you can evaluate the workflow without consuming tokens.`,
		bot.Name, bot.ID, bot.Role, objective)
}

// StreamEvent is one live progress/text update from a runtime execution.
type StreamEvent struct {
	Type  string // text|tool|status
	Text  string
	Label string // plain zh-TW progress label
	Tool  string
	Phase string // start|update|end
	ToolID string
	Input string // redacted, capped
	Output string // redacted, capped
	IsError bool
}

// jobControl lets the UI cancel or steer a running execution.
// Cancel kills the Pi process / stops demo streaming; Steer sends a Pi
// RPC steer command when supported, else records a queued note.
type jobControl struct {
	cancel    context.CancelFunc
	cancelled atomic.Bool
	steerCh   chan string
	done      chan struct{}
	mu        sync.Mutex
	notes     []string
}

func newJobControl() *jobControl {
	return &jobControl{steerCh: make(chan string, 8), done: make(chan struct{})}
}

// registerCancel attaches the runtime context cancel func race-safely:
// if Cancel already happened, it fires immediately.
func (c *jobControl) registerCancel(f context.CancelFunc) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.cancel = f
	already := c.cancelled.Load()
	c.mu.Unlock()
	if already && f != nil {
		f()
	}
}

func (c *jobControl) Cancel() {
	if c == nil {
		return
	}
	if c.cancelled.Swap(true) {
		return // idempotent
	}
	c.mu.Lock()
	f := c.cancel
	if c.done != nil {
		close(c.done)
	}
	c.mu.Unlock()
	if f != nil {
		f()
	}
}

func (c *jobControl) Steer(msg string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.notes = append(c.notes, msg)
	c.mu.Unlock()
	select {
	case c.steerCh <- msg:
	default:
	}
}

func (c *jobControl) Notes() []string {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string{}, c.notes...)
}

var errCancelled = fmt.Errorf("已中止（使用者取消）")

// RunDemoStream streams the labeled demo reply word-by-word so colleagues
// see live typing instead of a frozen screen. Delay is small and
// configurable (HERDINGCATS_DEMO_STREAM_MS, 0 in tests).
func RunDemoStream(bot *Bot, objective string, sink func(StreamEvent), ctrl *jobControl) (string, error) {
	return RunDemoStreamWithReason(bot, objective, "", sink, ctrl)
}

func RunDemoStreamWithReason(bot *Bot, objective, reason string, sink func(StreamEvent), ctrl *jobControl) (string, error) {
	full := RunDemoWithReason(bot, objective, reason)
	if sink == nil {
		return full, nil
	}
	delay := 10 * time.Millisecond
	if v := os.Getenv("HERDINGCATS_DEMO_STREAM_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			delay = time.Duration(n) * time.Millisecond
		}
	}
	sink(StreamEvent{Type: "status", Label: "🤔 思考中…（練習模式 DEMO）"})
	for _, chunk := range chunkWords(full) {
		if ctrl != nil && ctrl.cancelled.Load() {
			return "", errCancelled
		}
		sink(StreamEvent{Type: "text", Text: chunk})
		if delay > 0 {
			time.Sleep(delay)
		}
	}
	return full, nil
}

// chunkWords splits after whitespace so streamed text reassembles exactly.
func chunkWords(s string) []string {
	var out []string
	start := 0
	for i, r := range s {
		if r == ' ' || r == '\n' || r == '。' || r == '，' {
			end := i + len(string(r))
			out = append(out, s[start:end])
			start = end
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

// toolLabelZh maps a Pi tool name to plain zh-TW progress for colleagues.
func toolLabelZh(tool string) string {
	t := strings.ToLower(tool)
	switch {
	case strings.Contains(t, "read") || strings.Contains(t, "cat") || strings.Contains(t, "view") || strings.Contains(t, "open"):
		return "📖 正在讀檔案…"
	case strings.Contains(t, "edit") || strings.Contains(t, "write") || strings.Contains(t, "patch") || strings.Contains(t, "create"):
		return "✏️ 正在修改檔案…"
	case strings.Contains(t, "bash") || strings.Contains(t, "shell") || strings.Contains(t, "exec") || strings.Contains(t, "command") || strings.Contains(t, "run"):
		return "⚙️ 正在跑指令…"
	case strings.Contains(t, "grep") || strings.Contains(t, "search") || strings.Contains(t, "find") || strings.Contains(t, "glob"):
		return "🔍 正在搜尋…"
	case strings.Contains(t, "test"):
		return "🧪 正在跑測試…"
	case strings.Contains(t, "web") || strings.Contains(t, "fetch") || strings.Contains(t, "http"):
		return "🌐 正在查網路…"
	case tool != "":
		return "🛠️ 正在使用工具（" + tool + "）…"
	}
	return "🛠️ 工作中…"
}

// --- Pi RPC runtime (headless) ---
// Verified contract (docs/integration-contracts.md, live-unverified here):
//   pi --mode rpc [--provider X] [--model pattern] [--name N] [--no-session]
//   strict JSONL (LF framing) on stdin/stdout; commands are JSON objects
//   with optional id correlation; responses {type:response,id,success,...};
//   streaming session events; extension_ui_request/response sub-protocol;
//   close stdin for orderly shutdown; RPC rejects @file args.

type PiOptions struct {
	Binary    string // resolved pi path; empty = resolve (env/config/PATH/common)
	Provider  string
	Model     string // pattern/alias; empty or "inherit" = Pi's own config
	Name      string
	NoSession bool
	Timeout   time.Duration
	WorkDir   string
	Sink      func(StreamEvent) // live text/tool/status updates (optional)
	Control   *jobControl       // cancel/steer (optional)
	// Objective is the user's task text (without Bot instructions), used
	// by the run-to-completion follow-through heuristic.
	Objective string
	// FollowThrough: when Pi ends a turn having only restated/planned
	// the task (no tool use, no deliverable), send a follow-up in the
	// same RPC session telling it to actually execute, up to
	// MaxFollowUps times. Still plan-only after that = honest failure,
	// never a fake Completed.
	// ExtensionUI, when set, answers Pi extension_ui_request events
	// (ACP bridge maps them to session/request_permission). Return the
	// extension_ui_response fields (without type/id) or nil to cancel.
	ExtensionUI   func(ev map[string]any) map[string]any
	FollowThrough bool
	MaxFollowUps  int // default 2 when FollowThrough
	// NoPool: never check out of / return to the prewarm pool
	// (temporary chats; pi_pool.go). NoSession implies NoPool.
	NoPool bool
}

type PiResult struct {
	Text       string
	Events     int
	Usage      *Usage
	ExitErr    error
	ToolCalls  int  // tool start events observed
	ToolErrors int  // tool error/end-with-error events observed
	Turns      int  // agent_end/turn_end count
	FollowUps  int  // follow-through prompts sent
	Incomplete bool // ended plan-only/echo-only despite follow-ups
	Pooled     bool // process came from / returned to the prewarm pool
}

// piRPCSession is one live `pi --mode rpc` process. It may serve several
// sequential prompts when pooled (same Bot/workdir/model only, see
// pi_pool.go); after any error/cancel/timeout it is closed and never
// reused.
type piRPCSession struct {
	key       piPoolKey
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	stdout    io.ReadCloser
	lineCh    chan string
	scanErr   error // written before lineCh closes
	stderrBuf *strings.Builder
	sendMu    sync.Mutex
	promptSeq int
	lastUsed  time.Time
	dead      atomic.Bool
	closeOnce sync.Once
	waitErr   error
}

func startPiSession(bin string, args []string, workdir string, key piPoolKey) (*piRPCSession, error) {
	cmd := exec.Command(bin, args...)
	cmd.WaitDelay = 2 * time.Second // never hang on pipes held by children
	setProcessGroup(cmd)
	if workdir != "" {
		cmd.Dir = workdir
	}
	// Capture stderr (bounded) so an RPC failure reports Pi's own words
	// instead of a bare exit code. Never streamed as assistant text.
	var stderrBuf strings.Builder
	cmd.Stderr = &boundedWriter{w: &stderrBuf, max: 4096}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("starting pi (%s): %w", bin, err)
	}
	sess := &piRPCSession{key: key, cmd: cmd, stdin: stdin, stdout: stdout,
		lineCh: make(chan string, 64), stderrBuf: &stderrBuf, lastUsed: time.Now()}
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	go func() {
		for scanner.Scan() {
			sess.lineCh <- scanner.Text()
		}
		sess.scanErr = scanner.Err()
		close(sess.lineCh)
	}()
	return sess, nil
}

func (s *piRPCSession) healthy() bool {
	if s == nil || s.dead.Load() || s.cmd == nil || s.cmd.Process == nil {
		return false
	}
	if s.cmd.ProcessState != nil {
		return false
	}
	return processAlive(s.cmd.Process.Pid)
}

// close shuts the process down (stdin EOF, then wait; kill group if
// it lingers). Idempotent; returns the wait error.
func (s *piRPCSession) close() error {
	s.closeOnce.Do(func() {
		s.dead.Store(true)
		s.stdin.Close()
		done := make(chan error, 1)
		go func() { done <- s.cmd.Wait() }()
		select {
		case s.waitErr = <-done:
		case <-time.After(3 * time.Second):
			killProcessGroup(s.cmd)
			s.waitErr = <-done
		}
	})
	return s.waitErr
}

func (s *piRPCSession) send(v map[string]any) {
	data, _ := json.Marshal(v)
	s.sendMu.Lock()
	s.stdin.Write(append(data, '\n'))
	s.sendMu.Unlock()
}

var errPiSessionDeadBeforePrompt = fmt.Errorf("pooled pi session died before prompt")

func RunPiRPC(prompt string, opts PiOptions) (*PiResult, error) {
	bin := opts.Binary
	if bin == "" {
		res := resolvePiBinary(configuredPiPathGlobal())
		if !res.Installed {
			return nil, fmt.Errorf("找不到 Pi（%s）；請安裝 Pi 或用 herdingcats setup pi-path <路徑> 指定", res.Detail)
		}
		bin = res.Path
	}
	args := piRPCArgs(opts.Provider, opts.Model, opts.Name, opts.NoSession)
	key := piPoolKey{binary: bin, provider: opts.Provider, model: opts.Model,
		workdir: opts.WorkDir, name: opts.Name}
	pooled := !opts.NoPool && !opts.NoSession && piPoolSize() > 0
	var sess *piRPCSession
	fromPool := false
	if pooled {
		sess = globalPiPool.checkout(key)
		fromPool = sess != nil
	}
	if sess == nil {
		var err error
		sess, err = startPiSession(bin, args, opts.WorkDir, key)
		if err != nil {
			return nil, err
		}
	}
	res, err, reusable := sess.run(prompt, opts)
	if err == errPiSessionDeadBeforePrompt && fromPool {
		// Pooled process died while idle; prompt was never sent, so
		// a fresh spawn is a safe fallback (counted as a discard).
		sess.close()
		globalPiPool.mu.Lock()
		globalPiPool.discards++
		globalPiPool.mu.Unlock()
		sess, err = startPiSession(bin, args, opts.WorkDir, key)
		if err != nil {
			return nil, err
		}
		res, err, reusable = sess.run(prompt, opts)
	}
	if res != nil {
		res.Pooled = fromPool || (pooled && reusable)
	}
	if pooled && reusable && err == nil {
		globalPiPool.checkin(sess)
	} else {
		// Error/cancel/timeout/incomplete or pooling off: never reuse.
		sess.close()
	}
	return res, err
}

// run sends one prompt and streams until agent_end. reusable=true
// only on a clean agent_end with no error.
func (s *piRPCSession) run(prompt string, opts PiOptions) (res *PiResult, runErr error, reusable bool) {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if opts.Control != nil {
		opts.Control.registerCancel(cancel)
	}
	// Drain stale events from a previous pooled turn; a closed line
	// channel here means the process died idle (prompt not sent yet).
drain:
	for {
		select {
		case _, ok := <-s.lineCh:
			if !ok {
				s.dead.Store(true)
				return nil, errPiSessionDeadBeforePrompt, false
			}
		default:
			break drain
		}
	}
	runDone := make(chan struct{})
	defer close(runDone)
	go func() {
		select {
		case <-ctx.Done():
			// Cancel/timeout: unblock the scanner even if a child
			// holds stdout open. A clean finish closes runDone
			// first, so pooled sessions survive their own ctx.
			select {
			case <-runDone:
			case <-time.After(500 * time.Millisecond):
				s.stdout.Close()
			}
		case <-runDone:
		}
	}()
	start := time.Now()
	stderrAtStart := s.stderrBuf.Len()
	s.promptSeq++
	promptID := fmt.Sprintf("herdingcats-%d", s.promptSeq)
	s.send(map[string]any{"id": promptID, "type": "prompt", "message": prompt})
	steerDone := make(chan struct{})
	defer close(steerDone)
	if opts.Control != nil {
		go func() {
			for {
				select {
				case msg := <-opts.Control.steerCh:
					s.send(map[string]any{"type": "steer", "message": msg})
				case <-steerDone:
					return
				}
			}
		}()
	}

	res = &PiResult{Usage: &Usage{Source: "unavailable"}}
	var text strings.Builder
	segmentStart := 0 // byte offset where current turn's text begins
	sawDelta := false
	sawAgentEnd := false
	channelClosed := false
	maxFollowUps := opts.MaxFollowUps
	if opts.FollowThrough && maxFollowUps <= 0 {
		maxFollowUps = 2
	}
	emit := func(ev StreamEvent) {
		if opts.Sink != nil {
			opts.Sink(ev)
		}
	}
	// appendText collects + streams one chunk, de-duplicated by caller.
	appendText := func(chunk string) {
		if chunk == "" {
			return
		}
		text.WriteString(chunk)
		sawDelta = true
		emit(StreamEvent{Type: "text", Text: chunk})
	}
	done := false
	for !done {
		var rawLine string
		select {
		case <-ctx.Done():
			done = true
			continue
		case l, ok := <-s.lineCh:
			if !ok {
				channelClosed = true
				done = true
				continue
			}
			rawLine = l
		}
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		var ev map[string]any
		if json.Unmarshal([]byte(line), &ev) != nil {
			continue
		}
		res.Events++
		collectUsage(ev, res.Usage)
		if d := extractDelta(ev); d != "" {
			appendText(d)
		}
		if isThinkingEvent(ev) {
			emit(StreamEvent{Type: "status", Label: "🤔 思考中…"})
		}
		if tool, phase, ok := extractToolEvent(ev); ok {
			if phase == "start" {
				res.ToolCalls++
			}
			if phase == "end" && toolEventIsError(ev) {
				res.ToolErrors++
				emit(StreamEvent{Type: "status", Label: "⚠️ 工具「" + tool + "」失敗，Bot 應換方法繼續…"})
			}
			input, output, toolID := extractToolDetail(ev)
			emit(StreamEvent{Type: "tool", Tool: tool, Phase: phase, Label: toolLabelZh(tool), ToolID: toolID, Input: input, Output: output, IsError: phase == "end" && toolEventIsError(ev)})
		}
		if errText := extractRPCError(ev); errText != "" && res.ExitErr == nil {
			res.ExitErr = fmt.Errorf("pi RPC 錯誤：%s", errText)
		}
		switch ev["type"] {
		case "extension_ui_request":
			if id, ok := ev["id"].(string); ok {
				resp := map[string]any{"type": "extension_ui_response", "id": id, "cancelled": true}
				if opts.ExtensionUI != nil {
					if r := opts.ExtensionUI(ev); r != nil {
						resp = r
						resp["type"] = "extension_ui_response"
						resp["id"] = id
					}
				}
				s.send(resp)
			}
		case "agent_end", "turn_end", "message_end":
			// Final-message text may arrive here instead of (or in
			// addition to) deltas; merge only the not-yet-seen part so
			// multi-step replies (text -> tool -> more text) survive.
			if final := extractFinalText(ev); final != "" {
				if extra := unseenSuffix(text.String()[segmentStart:], final); extra != "" {
					appendText(extra)
				}
			}
			if ev["type"] == "message_end" {
				// A new assistant message may follow (after tools);
				// its deltas append after a separator.
				if text.Len() > segmentStart {
					segmentStart = text.Len()
				}
			}
			if ev["type"] == "turn_end" {
				res.Turns++
			}
			if ev["type"] == "agent_end" {
				res.Turns++
				sawAgentEnd = true
				// Run-to-completion follow-through.
				segment := text.String()[segmentStart:]
				evidenceGap := opts.FollowThrough && res.ExitErr == nil &&
					!needsFollowThrough(opts.Objective, segment, text.String(), res.ToolCalls) &&
					!completionEvidenceOK(opts.Objective, segment, res.ToolCalls)
				if opts.FollowThrough && res.ExitErr == nil &&
					(needsFollowThrough(opts.Objective, segment, text.String(), res.ToolCalls) || evidenceGap) {
					if res.FollowUps < maxFollowUps {
						res.FollowUps++
						emit(StreamEvent{Type: "status",
							Label: "🔁 Bot 只回覆了計畫/重述任務，正在請它實際執行…"})
						if text.Len() > 0 && !strings.HasSuffix(text.String(), "\n") {
							appendText("\n\n")
						}
						segmentStart = text.Len()
						sawAgentEnd = false
						s.promptSeq++
						promptID = fmt.Sprintf("herdingcats-followup-%d", s.promptSeq)
						// follow_up is a documented RPC command; after
						// agent_end Pi treats it as the next user turn
						// in the same session (live-unverified shape,
						// same as prompt/steer).
						msg := followThroughPrompt(opts.Objective, res.FollowUps)
						if evidenceGap {
							msg = evidenceFollowUpPrompt(opts.Objective)
						}
						s.send(map[string]any{"id": promptID, "type": "follow_up", "message": msg})
						continue
					}
					res.Incomplete = true
					if evidenceGap {
						res.ExitErr = fmt.Errorf("Bot 宣稱完成但沒有可驗證證據（已追問 %d 次、工具呼叫 %d 次、工具失敗 %d 次）；不標記完成，可重跑或換 Bot", res.FollowUps, res.ToolCalls, res.ToolErrors)
					} else {
						res.ExitErr = fmt.Errorf("Bot 只回覆了計畫/重述任務，未實際執行（已追問 %d 次、工具呼叫 %d 次）；任務未完成，可重跑或換 Bot", res.FollowUps, res.ToolCalls)
					}
				}
				done = true
			}
		case "response":
			if ok, _ := ev["success"].(bool); !ok && ev["id"] == promptID {
				res.ExitErr = fmt.Errorf("pi rejected prompt: %v", ev["error"])
				done = true
			}
		}
	}
	var scanErr error
	if channelClosed {
		scanErr = s.scanErr
	}
	if ctx.Err() != nil {
		scanErr = nil // cancel/timeout handled below, not a stream error
		killProcessGroup(s.cmd)
		s.dead.Store(true)
	}
	if !sawDelta && text.Len() > 0 {
		emit(StreamEvent{Type: "text", Text: text.String()})
	}
	res.Text = strings.TrimSpace(text.String())
	res.Usage.DurationMS = time.Since(start).Milliseconds()
	s.lastUsed = time.Now()
	stderrDetail := ""
	if s.stderrBuf.Len() > stderrAtStart {
		stderrDetail = strings.TrimSpace(s.stderrBuf.String()[stderrAtStart:])
	}
	if opts.Control != nil && opts.Control.cancelled.Load() {
		return res, errCancelled, false
	}
	if ctx.Err() == context.DeadlineExceeded {
		return res, fmt.Errorf("pi RPC timed out after %s", timeout), false
	}
	if res.ExitErr != nil {
		return res, res.ExitErr, false
	}
	if scanErr != nil {
		return res, fmt.Errorf("pi RPC 串流中斷：%w", scanErr), false
	}
	if !sawAgentEnd {
		// EOF/exit before agent_end: Pi died or closed mid-task.
		// Partial text is NOT a completed result.
		waitErr := s.close()
		if waitErr != nil {
			return res, fmt.Errorf("pi 在完成前結束（未收到 agent_end）：%v%s", waitErr, stderrSuffix(stderrDetail)), false
		}
		return res, fmt.Errorf("pi RPC 連線在完成前結束（未收到 agent_end）%s", stderrSuffix(stderrDetail)), false
	}
	return res, nil, true
}

type boundedWriter struct {
	w   *strings.Builder
	max int
}

func (b *boundedWriter) Write(p []byte) (int, error) {
	if b.w.Len() < b.max {
		room := b.max - b.w.Len()
		if len(p) > room {
			b.w.Write(p[:room])
		} else {
			b.w.Write(p)
		}
	}
	return len(p), nil
}

func stderrSuffix(s string) string {
	if s == "" {
		return ""
	}
	return "；pi stderr：" + truncate(Redact(s), 300)
}

// extractFinalText pulls assistant text from message_end/turn_end/
// agent_end shapes: {message:{content:[{type:text,text}]}}, {messages:[...]}
// (last assistant message), {message:{content:"..."}}.
func extractFinalText(ev map[string]any) string {
	if msg, ok := ev["message"].(map[string]any); ok {
		if t := messageText(msg); t != "" {
			return t
		}
	}
	if msgs, ok := ev["messages"].([]any); ok {
		for i := len(msgs) - 1; i >= 0; i-- {
			if m, ok := msgs[i].(map[string]any); ok {
				if role, _ := m["role"].(string); role == "" || role == "assistant" {
					if t := messageText(m); t != "" {
						return t
					}
				}
			}
		}
	}
	return ""
}

func messageText(msg map[string]any) string {
	switch c := msg["content"].(type) {
	case string:
		return c
	case []any:
		var b strings.Builder
		for _, part := range c {
			if p, ok := part.(map[string]any); ok && p["type"] == "text" {
				if t, ok := p["text"].(string); ok {
					b.WriteString(t)
				}
			}
		}
		return b.String()
	}
	return ""
}

// unseenSuffix returns the part of final not already in collected
// segment text (deltas usually already delivered it).
func unseenSuffix(collected, final string) string {
	if final == "" || strings.HasSuffix(collected, final) {
		return ""
	}
	if strings.HasPrefix(final, collected) && collected != "" {
		return final[len(collected):]
	}
	if collected == "" {
		return final
	}
	// Different wording entirely (e.g. summary at agent_end): append
	// only if it is not already contained.
	if strings.Contains(collected, final) {
		return ""
	}
	return "\n" + final
}

// extractRPCError recognizes error shapes defensively: {type:"error",
// error|message}, assistant message stopReason=error/aborted with
// errorMessage. Returns "" when none.
func extractRPCError(ev map[string]any) string {
	t, _ := ev["type"].(string)
	if t == "error" || t == "agent_error" || t == "rpc_error" {
		for _, k := range []string{"errorMessage", "error_message", "message", "error"} {
			switch v := ev[k].(type) {
			case string:
				if v != "" {
					return v
				}
			case map[string]any:
				if m, ok := v["message"].(string); ok && m != "" {
					return m
				}
			}
		}
		return "unknown pi error event"
	}
	if msg, ok := ev["message"].(map[string]any); ok {
		if sr, _ := msg["stopReason"].(string); sr == "error" || sr == "aborted" {
			if em, ok := msg["errorMessage"].(string); ok && em != "" {
				return em
			}
			return "pi stopped: " + sr
		}
	}
	return ""
}

// needsFollowThrough decides whether an agent_end segment is an
// echo/plan-only non-execution of an action task. Conservative: pure
// Q&A / writing deliverables (no plan markers) never trigger it.
func needsFollowThrough(objective, segment, full string, toolCalls int) bool {
	obj := strings.TrimSpace(objective)
	seg := strings.TrimSpace(segment)
	if seg == "" {
		return isActionObjective(obj) // ended with no reply at all
	}
	if !isActionObjective(obj) {
		return false
	}
	if hasCompletionMarker(seg) {
		return false
	}
	// Echo: segment mostly restates the objective.
	if echoRatio(obj, seg) > 0.6 && len([]rune(seg)) < len([]rune(obj))*2+120 {
		return true
	}
	if hasPlanOnlyMarker(seg) {
		// Plan + no tools = definitely not executed. Plan after tools
		// with a short tail = stopped mid-task ("接下來我會…").
		if toolCalls == 0 {
			return true
		}
		return len([]rune(seg)) < 400
	}
	// Very short acknowledgement of an action task, no tools.
	if toolCalls == 0 && len([]rune(seg)) < 60 && hasAckMarker(seg) {
		return true
	}
	return false
}

func isActionObjective(obj string) bool {
	if obj == "" {
		return false
	}
	lower := strings.ToLower(obj)
	for _, kw := range []string{
		"fix", "implement", "create", "write", "edit", "update", "run ",
		"test", "build", "add ", "remove", "refactor", "generate", "make ",
		"check", "search", "find ", "analyze", "analyse", "review",
		"修", "做", "寫", "建立", "新增", "修改", "執行", "跑", "測試",
		"產生", "整理", "查", "找", "分析", "檢查", "處理", "完成", "幫我",
		"翻譯", "摘要", "總結", "列出", "規劃並", "實作", "開發", "部署",
	} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func hasPlanOnlyMarker(seg string) bool {
	lower := strings.ToLower(seg)
	for _, kw := range []string{
		"我會", "我將", "接下來我", "下一步我", "計畫如下", "計劃如下",
		"步驟如下", "首先我", "我打算", "準備開始", "即將開始",
		"i will ", "i'll ", "let me ", "plan:", "steps:", "first, i",
		"here's my plan", "here is my plan", "going to ",
	} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func hasCompletionMarker(seg string) bool {
	lower := strings.ToLower(seg)
	for _, kw := range []string{
		"已完成", "完成了", "已修改", "已建立", "已新增", "已執行",
		"測試通過", "tests pass", "test passed", "done.", "completed",
		"結果如下", "```",
	} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func hasAckMarker(seg string) bool {
	lower := strings.ToLower(seg)
	for _, kw := range []string{"好的", "收到", "了解", "沒問題", "ok", "sure", "got it", "understood"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// echoRatio: fraction of objective's word-runes present in segment.
func echoRatio(objective, segment string) float64 {
	obj := normalizeForEcho(objective)
	seg := normalizeForEcho(segment)
	if len(obj) < 8 {
		return 0
	}
	// Longest common substring ratio (objectives are short).
	best := 0
	for i := 0; i < len(obj); i++ {
		for j := i + best + 1; j <= len(obj); j++ {
			if strings.Contains(seg, obj[i:j]) {
				best = j - i
			} else {
				break
			}
		}
	}
	return float64(best) / float64(len(obj))
}

func normalizeForEcho(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r == ' ' || r == '\n' || r == '\t' || r == '。' || r == '，' || r == ',' || r == '.' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func followThroughPrompt(objective string, attempt int) string {
	return fmt.Sprintf("你剛才只回覆了計畫或重述任務，還沒有實際執行（第 %d 次提醒）。"+
		"請現在就用工具實際完成下面的任務，不要再描述計畫、不要只說「我會…」：\n\n%s\n\n"+
		"完成後回報：做了什麼、證據（檔案/指令輸出/測試結果）、還有什麼未完成。"+
		"如果真的被擋住（缺權限/缺資訊），明確說出卡在哪裡、需要使用者提供什麼，不要假裝完成。",
		attempt, objective)
}

// extractDelta returns a text delta from documented streaming shapes:
// {delta:"…"} or {assistantMessageEvent:{type:"text_delta",delta:"…"}}.
func extractDelta(ev map[string]any) string {
	if ame, ok := ev["assistantMessageEvent"].(map[string]any); ok {
		if t, _ := ame["type"].(string); t == "text_delta" || t == "" {
			if d, ok := ame["delta"].(string); ok {
				return d
			}
		}
		return ""
	}
	if ev["type"] == "message_update" || ev["type"] == "text_delta" {
		if d, ok := ev["delta"].(string); ok {
			return d
		}
	}
	return ""
}

func isThinkingEvent(ev map[string]any) bool {
	if ame, ok := ev["assistantMessageEvent"].(map[string]any); ok {
		t, _ := ame["type"].(string)
		return strings.Contains(t, "thinking")
	}
	t, _ := ev["type"].(string)
	return strings.Contains(t, "thinking")
}

// extractToolEvent defensively recognizes tool lifecycle events:
// type containing "tool" with start/update/end, tool name in
// toolName/tool_name/name/tool.name. Unknown shapes are ignored.
func extractToolEvent(ev map[string]any) (tool, phase string, ok bool) {
	t, _ := ev["type"].(string)
	if !strings.Contains(t, "tool") {
		return "", "", false
	}
	for _, k := range []string{"toolName", "tool_name", "name"} {
		if v, isStr := ev[k].(string); isStr && v != "" {
			tool = v
			break
		}
	}
	if tool == "" {
		if tm, isMap := ev["tool"].(map[string]any); isMap {
			tool, _ = tm["name"].(string)
		}
	}
	switch {
	case strings.Contains(t, "start") || strings.Contains(t, "call"):
		phase = "start"
	case strings.Contains(t, "end") || strings.Contains(t, "result") || strings.Contains(t, "complete"):
		phase = "end"
	default:
		phase = "update"
	}
	return tool, phase, true
}

// collectText extracts assistant text from one event (compat helper;
// RunPiRPC uses extractDelta/extractFinalText directly). Thinking
// deltas are never collected; ame delta wins over top-level delta so
// the same chunk is not counted twice.
func collectText(ev map[string]any, sb *strings.Builder) {
	if d := extractDelta(ev); d != "" {
		sb.WriteString(d)
		return
	}
	if t := extractFinalText(ev); t != "" && sb.Len() == 0 {
		sb.WriteString(t)
	}
}

func collectUsage(ev map[string]any, u *Usage) {
	usage, ok := ev["usage"].(map[string]any)
	if !ok {
		if msg, ok := ev["message"].(map[string]any); ok {
			usage, ok = msg["usage"].(map[string]any)
		}
	}
	if !ok {
		return
	}
	get := func(keys ...string) *int64 {
		for _, k := range keys {
			if v, ok := usage[k].(float64); ok {
				n := int64(v)
				return &n
			}
		}
		return nil
	}
	if v := get("input", "inputTokens", "input_tokens"); v != nil {
		u.InputTokens = v
	}
	if v := get("output", "outputTokens", "output_tokens"); v != nil {
		u.OutputTokens = v
	}
	if v := get("cacheRead", "cache_read_tokens"); v != nil {
		u.CacheReadTokens = v
	}
	if v := get("cacheWrite", "cache_write_tokens"); v != nil {
		u.CacheWriteTokens = v
	}
	if u.InputTokens != nil || u.OutputTokens != nil {
		u.Source = "pi"
	}
	if cost, ok := usage["cost"].(map[string]any); ok {
		if total, ok := cost["total"].(float64); ok {
			u.CostUSD = &total
			u.Source = "pi"
		}
	}
}

// EnsureWorktree creates a Git worktree for a task branch (spec section 16).
// Never overwrites uncommitted changes: git itself refuses conflicting paths.
func EnsureWorktree(repo, branch, dir string) error {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		return nil
	}
	cmd := exec.Command("git", "-C", repo, "worktree", "add", "-b", branch, dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// branch may already exist; try attaching to it
		cmd2 := exec.Command("git", "-C", repo, "worktree", "add", dir, branch)
		out2, err2 := cmd2.CombinedOutput()
		if err2 != nil {
			return fmt.Errorf("git worktree add: %s / %s", strings.TrimSpace(string(out)), strings.TrimSpace(string(out2)))
		}
	}
	return nil
}

// extractToolDetail defensively pulls tool input/output/id for the
// Steps timeline. Unknown shapes yield empty strings (never invented);
// values are redacted and capped so state.json stays bounded.
func extractToolDetail(ev map[string]any) (input, output, toolID string) {
	for _, k := range []string{"toolCallId", "tool_call_id", "callId", "id"} {
		if v, ok := ev[k].(string); ok && v != "" {
			toolID = v
			break
		}
	}
	pick := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := ev[k]; ok && v != nil {
				return capToolDetail(stringifyToolValue(v))
			}
		}
		if tm, ok := ev["tool"].(map[string]any); ok {
			for _, k := range keys {
				if v, ok := tm[k]; ok && v != nil {
					return capToolDetail(stringifyToolValue(v))
				}
			}
		}
		return ""
	}
	input = pick("args", "arguments", "input", "params", "parameters")
	output = pick("result", "output", "content")
	return input, output, toolID
}

func stringifyToolValue(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

const toolDetailCap = 4000

func capToolDetail(s string) string {
	s = Redact(strings.TrimSpace(s))
	r := []rune(s)
	if len(r) > toolDetailCap {
		return string(r[:toolDetailCap]) + "…（已截斷）"
	}
	return s
}

// toolEventIsError: defensive tool-result error shapes.
func toolEventIsError(ev map[string]any) bool {
	for _, k := range []string{"isError", "is_error", "error"} {
		switch v := ev[k].(type) {
		case bool:
			if v {
				return true
			}
		case string:
			if v != "" {
				return true
			}
		case map[string]any:
			if len(v) > 0 {
				return true
			}
		}
	}
	if r, ok := ev["result"].(map[string]any); ok {
		if v, _ := r["isError"].(bool); v {
			return true
		}
	}
	return false
}
