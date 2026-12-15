package core

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// --- capability detection: never fake a successful integration ---

type Capability struct {
	Name      string `json:"name"`
	Installed bool   `json:"installed"`
	Path      string `json:"path,omitempty"`
	Version   string `json:"version,omitempty"`
	Detail    string `json:"detail,omitempty"`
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

func PiCapability() Capability {
	c := LookPath("pi")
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

// --- Pi RPC runtime (headless) ---
// Verified contract (docs/integration-contracts.md, live-unverified here):
//   pi --mode rpc [--provider X] [--model pattern] [--name N] [--no-session]
//   strict JSONL (LF framing) on stdin/stdout; commands are JSON objects
//   with optional id correlation; responses {type:response,id,success,...};
//   streaming session events; extension_ui_request/response sub-protocol;
//   close stdin for orderly shutdown; RPC rejects @file args.

type PiOptions struct {
	Binary    string // default "pi" from PATH
	Provider  string
	Model     string // pattern/alias; empty or "inherit" = Pi's own config
	Name      string
	NoSession bool
	Timeout   time.Duration
	WorkDir   string
}

type PiResult struct {
	Text    string
	Events  int
	Usage   *Usage
	ExitErr error
}

func RunPiRPC(prompt string, opts PiOptions) (*PiResult, error) {
	bin := opts.Binary
	if bin == "" {
		c := LookPath("pi")
		if !c.Installed {
			return nil, fmt.Errorf("pi is not installed; cannot run headless Pi worker (demo runtime is used instead when available)")
		}
		bin = c.Path
	}
	args := []string{"--mode", "rpc"}
	if opts.Provider != "" {
		args = append(args, "--provider", opts.Provider)
	}
	if opts.Model != "" && opts.Model != "inherit" {
		args = append(args, "--model", opts.Model)
	}
	if opts.Name != "" {
		args = append(args, "--name", opts.Name)
	}
	if opts.NoSession {
		args = append(args, "--no-session")
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	if opts.WorkDir != "" {
		cmd.Dir = opts.WorkDir
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("starting pi: %w", err)
	}
	send := func(v map[string]any) {
		data, _ := json.Marshal(v)
		stdin.Write(append(data, '\n'))
	}
	send(map[string]any{"id": "herdingcats-1", "type": "prompt", "message": prompt})

	res := &PiResult{Usage: &Usage{Source: "unavailable"}}
	var text strings.Builder
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	done := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var ev map[string]any
		if json.Unmarshal([]byte(line), &ev) != nil {
			continue // tolerate non-JSON noise lines rather than crashing
		}
		res.Events++
		switch ev["type"] {
		case "extension_ui_request":
			// Blocking UI requests cannot be answered headlessly; cancel
			// explicitly so Pi does not hang waiting for a human.
			if id, ok := ev["id"].(string); ok {
				send(map[string]any{"type": "extension_ui_response", "id": id, "cancelled": true})
			}
		case "agent_end", "turn_end":
			collectText(ev, &text)
			if ev["type"] == "agent_end" {
				done = true
			}
		case "response":
			if ok, _ := ev["success"].(bool); !ok && ev["id"] == "herdingcats-1" {
				res.ExitErr = fmt.Errorf("pi rejected prompt: %v", ev["error"])
				done = true
			}
		default:
			collectText(ev, &text)
			collectUsage(ev, res.Usage)
		}
		if done {
			break
		}
	}
	stdin.Close() // orderly shutdown per contract
	waitErr := cmd.Wait()
	if ctx.Err() == context.DeadlineExceeded {
		return res, fmt.Errorf("pi RPC timed out after %s", timeout)
	}
	res.Text = strings.TrimSpace(text.String())
	res.Usage.DurationMS = time.Since(start).Milliseconds()
	if res.ExitErr != nil {
		return res, res.ExitErr
	}
	if waitErr != nil && res.Text == "" {
		return res, fmt.Errorf("pi exited with error: %w", waitErr)
	}
	return res, nil
}

// collectText extracts assistant text deltas from streaming events.
// Field names vary by Pi version; check the documented shapes defensively.
func collectText(ev map[string]any, sb *strings.Builder) {
	if d, ok := ev["delta"].(string); ok {
		sb.WriteString(d)
	}
	if ame, ok := ev["assistantMessageEvent"].(map[string]any); ok {
		if d, ok := ame["delta"].(string); ok {
			sb.WriteString(d)
		}
	}
	if msg, ok := ev["message"].(map[string]any); ok {
		if content, ok := msg["content"].([]any); ok {
			for _, part := range content {
				if p, ok := part.(map[string]any); ok && p["type"] == "text" {
					if t, ok := p["text"].(string); ok && sb.Len() == 0 {
						sb.WriteString(t)
					}
				}
			}
		}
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

// --- SSH transport ---

// SSHResolve parses `ssh -G <target>` (existing user config; no credentials read).
func SSHResolve(target string) (hostname, user, port string, err error) {
	c := LookPath("ssh")
	if !c.Installed {
		return "", "", "", fmt.Errorf("ssh client not found in PATH")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, c.Path, "-G", target).CombinedOutput()
	if err != nil {
		return "", "", "", fmt.Errorf("ssh -G %s: %w", target, err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		switch f[0] {
		case "hostname":
			hostname = f[1]
		case "user":
			user = f[1]
		case "port":
			port = f[1]
		}
	}
	return hostname, user, port, nil
}

// SSHCommand builds an ssh invocation reusing the user's config and keys.
// Host-key verification is preserved (no StrictHostKeyChecking overrides).
func SSHCommand(target, remoteCmd string) []string {
	return []string{"ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=10", target, remoteCmd}
}

const RemoteProbeScript = `echo herdingcats-probe-ok; uname -s 2>/dev/null || ver; command -v herdr || echo no-herdr; command -v pi || echo no-pi; command -v git || echo no-git`

func SSHProbe(target string) (string, error) {
	args := SSHCommand(target, RemoteProbeScript)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, args[0], args[1:]...).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("ssh probe %s failed (host unreachable or auth not configured for BatchMode): %w", target, err)
	}
	return string(out), nil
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
