package core

// ACP (Agent Client Protocol, agentclientprotocol.com) client adapter.
// JSON-RPC 2.0 NDJSON over stdio: initialize -> session/new ->
// session/prompt, agent streams session/update notifications and may call
// session/request_permission with typed options. Permission requests only
// become needs-you when policy requires; remembered policies auto-answer.
//
// Capability: enabled only when HERDINGCATS_ACP_CMD is set (explicit agent
// command). Pi ACP support is NOT assumed/invented; without the env the
// existing Pi RPC transport is used. Live Pi ACP is unverified.

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
)

type acpOption struct {
	OptionID string `json:"optionId"`
	Name     string `json:"name"`
	Kind     string `json:"kind"` // allow_once|allow_always|reject_once|reject_always
}

type acpPermissionParams struct {
	SessionID string `json:"sessionId"`
	ToolCall  struct {
		ToolCallID string `json:"toolCallId"`
		Title      string `json:"title"`
		Kind       string `json:"kind"`
	} `json:"toolCall"`
	Options []acpOption `json:"options"`
}

// acpPermissionDecision decides an ACP permission request.
// Returns (optionID, needsHuman). Remembered policy / informational
// (read-only) tool kinds auto-answer; risky kinds need a human unless
// policy remembers allow/deny for this bot+action.
func (a *app) acpPermissionDecision(botID string, p acpPermissionParams) (string, bool) {
	it := &InboxItem{Kind: "acp-permission", BotID: botID,
		Title: p.ToolCall.Title, Body: p.ToolCall.Kind + " " + p.ToolCall.Title}
	sev, action := classifyInbox(it)
	// Read-only / informational tool calls never interrupt.
	if sev == "informational" || containsAny(strings.ToLower(p.ToolCall.Kind), "read", "search", "fetch", "think") {
		if opt := pickACPOption(p.Options, true); opt != "" {
			return opt, false
		}
	}
	if dec := a.policyDecision(botID, action); dec != "" && action != "credential" {
		return pickACPOption(p.Options, dec == "allow"), false
	}
	if a.trustLevel(botID) == "autonomous" && action != "credential" && action != "destructive" {
		return pickACPOption(p.Options, true), false
	}
	// Needs human: record one blocking needs-you item (deduped by caller).
	it.ActionType = action
	it.Severity = "blocking"
	it.SourceKey = "acp:" + p.SessionID + ":" + p.ToolCall.ToolCallID
	a.addInboxItem(it)
	return "", true
}

func pickACPOption(opts []acpOption, allow bool) string {
	want := []string{"allow_once", "allow_always"}
	if !allow {
		want = []string{"reject_once", "reject_always"}
	}
	for _, w := range want {
		for _, o := range opts {
			if o.Kind == w {
				return o.OptionID
			}
		}
	}
	return ""
}

// acpClient is a minimal ACP stdio client.
type acpClient struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
	mu    sync.Mutex
	next  int
	app   *app
	botID string
	// OnUpdate receives session/update params (streaming).
	OnUpdate func(json.RawMessage)
	// PendingHuman is set when a permission request needs a human;
	// the request is answered with the reject option so the agent is
	// never left hanging, and the needs-you item records the decision
	// for the user to allow-and-retry.
	PendingHuman bool
}

func acpCommand() (string, []string, bool) {
	raw := strings.TrimSpace(os.Getenv("HERDINGCATS_ACP_CMD"))
	if raw == "" {
		return "", nil, false
	}
	parts := strings.Fields(raw)
	return parts[0], parts[1:], true
}

// acpAvailable reports whether an ACP agent command is configured.
func acpAvailable() bool {
	_, _, ok := acpCommand()
	return ok
}

type acpMsg struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *acpClient) send(m acpMsg) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	m.JSONRPC = "2.0"
	b, _ := json.Marshal(m)
	_, err := c.stdin.Write(append(b, '\n'))
	return err
}

// runACPOnce runs one prompt turn over an external ACP command.
func (a *app) runACPOnce(ctx context.Context, botID, cwd, prompt string) (string, error) {
	name, args, ok := acpCommandFor(a.transport())
	if !ok {
		return "", fmt.Errorf("ACP not configured (HERDINGCATS_ACP_CMD unset); using Pi RPC")
	}
	cmd := exec.CommandContext(ctx, name, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	defer func() { stdin.Close(); cmd.Wait() }()
	return a.runACPConn(ctx, botID, cwd, prompt, stdin, stdout, nil, nil)
}

// runACPConn is the ACP client over any stdio-like connection
// (external command or the built-in bridge loopback).
func (a *app) runACPConn(ctx context.Context, botID, cwd, prompt string, stdin io.WriteCloser, stdout io.Reader, sink func(StreamEvent), ctrl *jobControl) (string, error) {
	c := &acpClient{stdin: stdin, app: a, botID: botID}
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	// Interruptible reads: cancel must not wait for the agent to speak.
	lineCh := make(chan []byte, 64)
	go func() {
		for sc.Scan() {
			lineCh <- append([]byte{}, sc.Bytes()...)
		}
		close(lineCh)
	}()
	var ctrlDone chan struct{}
	if ctrl != nil {
		ctrlDone = ctrl.done
	}
	sessionIDForCancel := ""
	// Job cancel -> ACP session/cancel notification (bridge aborts Pi).
	if ctrlDone != nil {
		go func() {
			<-ctrlDone
			pb, _ := json.Marshal(map[string]any{"sessionId": sessionIDForCancel})
			c.send(acpMsg{Method: "session/cancel", Params: pb})
		}()
	}

	call := func(method string, params any) (json.RawMessage, error) {
		c.next++
		id := c.next
		pb, _ := json.Marshal(params)
		if err := c.send(acpMsg{ID: &id, Method: method, Params: pb}); err != nil {
			return nil, err
		}
		for {
			var raw []byte
			select {
			case <-ctrlDone:
				return nil, errCancelled
			case <-ctx.Done():
				return nil, ctx.Err()
			case l, ok := <-lineCh:
				if !ok {
					return nil, fmt.Errorf("ACP agent closed during %s", method)
				}
				raw = l
			}
			var m acpMsg
			if json.Unmarshal(raw, &m) != nil {
				continue
			}
			if m.Method == "session/update" {
				if c.OnUpdate != nil {
					c.OnUpdate(m.Params)
				}
				continue
			}
			if m.Method == "session/request_permission" && m.ID != nil {
				var p acpPermissionParams
				json.Unmarshal(m.Params, &p)
				opt, needsHuman := a.acpPermissionDecision(botID, p)
				if needsHuman {
					c.PendingHuman = true
					opt = pickACPOption(p.Options, false)
				}
				outcome := map[string]any{"outcome": map[string]any{"outcome": "selected", "optionId": opt}}
				ob, _ := json.Marshal(outcome)
				c.send(acpMsg{ID: m.ID, Result: ob})
				continue
			}
			if m.ID != nil && *m.ID == id {
				if m.Error != nil {
					return nil, fmt.Errorf("ACP %s error %d: %s", method, m.Error.Code, m.Error.Message)
				}
				return m.Result, nil
			}
		}
	}

	if _, err := call("initialize", map[string]any{
		"protocolVersion":    1,
		"clientCapabilities": map[string]any{},
		"clientInfo":         map[string]any{"name": "HerdingCats", "version": Version},
	}); err != nil {
		return "", err
	}
	res, err := call("session/new", map[string]any{"cwd": cwd, "mcpServers": []any{}})
	if err != nil {
		return "", err
	}
	var sess struct {
		SessionID string `json:"sessionId"`
	}
	json.Unmarshal(res, &sess)
	sessionIDForCancel = sess.SessionID
	var text strings.Builder
	c.OnUpdate = func(raw json.RawMessage) {
		var u struct {
			Update struct {
				SessionUpdate string `json:"sessionUpdate"`
				Content       struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			} `json:"update"`
		}
		if json.Unmarshal(raw, &u) == nil && u.Update.SessionUpdate == "agent_message_chunk" {
			text.WriteString(u.Update.Content.Text)
			if sink != nil && u.Update.Content.Text != "" {
				sink(StreamEvent{Type: "text", Text: u.Update.Content.Text})
			}
		}
	}
	res, err = call("session/prompt", map[string]any{
		"sessionId": sess.SessionID,
		"prompt":    []map[string]any{{"type": "text", "text": prompt}},
	})
	if err != nil {
		return text.String(), err
	}
	var stop struct {
		StopReason string `json:"stopReason"`
		Error      string `json:"error"`
	}
	json.Unmarshal(res, &stop)
	if stop.StopReason == "error" {
		if stop.Error == "" {
			stop.Error = "ACP agent error"
		}
		return text.String(), fmt.Errorf("%s", stop.Error)
	}
	if c.PendingHuman {
		return text.String(), fmt.Errorf("ACP permission needs human decision (see needs-you); agent was told reject for now")
	}
	return text.String(), nil
}
