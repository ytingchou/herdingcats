package core

// Built-in ACP bridge (v0.22): HerdingCats ships its own ACP server
// adapter wrapping Pi RPC, so no Herdr2/h2 is required. The user only
// runs original Herdr TUI (optional pane host/status via the existing
// herdr adapter); it is NOT in the ACP path.
//
// Translation:
//   ACP initialize/session/new        -> bridge session (Pi spawned lazily)
//   ACP session/prompt                -> Pi RPC prompt (+follow-through)
//   Pi text/tool stream events        -> ACP session/update notifications
//   Pi extension_ui_request           -> ACP session/request_permission
//   ACP permission outcome            -> Pi extension_ui_response
//   ACP session/cancel                -> Pi RPC abort via job control
//
// Exposed as `herdingcats acp-serve` for external ACP clients, and used
// in-process (io.Pipe loopback) as the default transport.

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
)

type acpBridge struct {
	app             *app
	botID           string
	provider        string
	model           string
	piBinary        string
	objective       string
	clientCancelled bool
	ctrl            *jobControl
	// runPi is injectable for tests (fake Pi RPC).
	runPi func(prompt string, opts PiOptions) (*PiResult, error)

	mu      sync.Mutex
	out     io.Writer
	nextID  int
	pending map[int]chan json.RawMessage
	cancel  context.CancelFunc
}

func (b *acpBridge) send(m acpMsg) {
	b.mu.Lock()
	defer b.mu.Unlock()
	m.JSONRPC = "2.0"
	data, _ := json.Marshal(m)
	b.out.Write(append(data, '\n'))
}

func (b *acpBridge) notify(method string, params any) {
	pb, _ := json.Marshal(params)
	b.send(acpMsg{Method: method, Params: pb})
}

// requestPermission asks the ACP client; blocks until it answers.
func (b *acpBridge) requestPermission(sessionID, title, kind string) bool {
	b.mu.Lock()
	b.nextID++
	id := b.nextID + 1000
	ch := make(chan json.RawMessage, 1)
	if b.pending == nil {
		b.pending = map[int]chan json.RawMessage{}
	}
	b.pending[id] = ch
	b.mu.Unlock()
	params := map[string]any{
		"sessionId": sessionID,
		"toolCall":  map[string]any{"toolCallId": fmt.Sprintf("ext-%d", id), "title": title, "kind": kind},
		"options": []map[string]any{
			{"optionId": "allow", "name": "Allow once", "kind": "allow_once"},
			{"optionId": "reject", "name": "Reject once", "kind": "reject_once"},
		},
	}
	pb, _ := json.Marshal(params)
	b.send(acpMsg{ID: &id, Method: "session/request_permission", Params: pb})
	res := <-ch
	var r struct {
		Outcome struct {
			OptionID string `json:"optionId"`
		} `json:"outcome"`
	}
	json.Unmarshal(res, &r)
	return r.Outcome.OptionID == "allow"
}

// ServeACP serves one ACP client connection until EOF.
func (b *acpBridge) ServeACP(in io.Reader, out io.Writer) {
	b.out = out
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	sessionID := "herdingcats-bridge-1"
	cwd := ""
	for sc.Scan() {
		var m acpMsg
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue
		}
		if m.Method == "" && m.ID != nil { // response to our request
			b.mu.Lock()
			ch := b.pending[*m.ID]
			delete(b.pending, *m.ID)
			b.mu.Unlock()
			if ch != nil {
				ch <- m.Result
			}
			continue
		}
		switch m.Method {
		case "initialize":
			res, _ := json.Marshal(map[string]any{
				"protocolVersion": 1,
				"agentCapabilities": map[string]any{
					"loadSession": false,
				},
				"agentInfo": map[string]any{"name": "HerdingCats ACP bridge (Pi RPC)", "version": Version},
			})
			b.send(acpMsg{ID: m.ID, Result: res})
		case "session/new":
			var p struct {
				Cwd string `json:"cwd"`
			}
			json.Unmarshal(m.Params, &p)
			cwd = p.Cwd
			res, _ := json.Marshal(map[string]any{"sessionId": sessionID})
			b.send(acpMsg{ID: m.ID, Result: res})
		case "session/cancel":
			b.clientCancelled = true
			if b.cancel != nil {
				b.cancel()
			}
		case "session/prompt":
			var p struct {
				SessionID string `json:"sessionId"`
				Prompt    []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"prompt"`
			}
			json.Unmarshal(m.Params, &p)
			var sb strings.Builder
			for _, blk := range p.Prompt {
				if blk.Type == "text" {
					sb.WriteString(blk.Text)
				}
			}
			// Run in goroutine so permission responses can be read.
			go b.runPrompt(m.ID, sessionID, cwd, sb.String())
		}
	}
}

func (b *acpBridge) runPrompt(id *int, sessionID, cwd, prompt string) {
	ctx, cancel := context.WithCancel(context.Background())
	b.cancel = cancel
	defer cancel()
	ctrl := b.ctrl
	if ctrl == nil {
		ctrl = &jobControl{steerCh: make(chan string, 8)}
	}
	go func() {
		<-ctx.Done()
		if b.clientCancelled {
			ctrl.Cancel()
		}
	}()
	if ctrl.done != nil {
		go func() {
			<-ctrl.done
			b.clientCancelled = true
			cancel()
		}()
	}
	run := b.runPi
	if run == nil {
		run = RunPiRPC
	}
	sink := func(ev StreamEvent) {
		switch ev.Type {
		case "text":
			b.notify("session/update", map[string]any{
				"sessionId": sessionID,
				"update": map[string]any{"sessionUpdate": "agent_message_chunk",
					"content": map[string]any{"type": "text", "text": ev.Text}}})
		case "tool", "status":
			label := ev.Label
			if label == "" {
				label = ev.Tool
			}
			b.notify("session/update", map[string]any{
				"sessionId": sessionID,
				"update": map[string]any{"sessionUpdate": "tool_call",
					"title": label, "status": ev.Phase}})
		}
	}
	extUI := func(ev map[string]any) map[string]any {
		title, _ := ev["title"].(string)
		if title == "" {
			title, _ = ev["message"].(string)
		}
		if title == "" {
			title = "Pi extension 需要你的決定"
		}
		kind, _ := ev["kind"].(string)
		if kind == "" {
			// Pi extension_ui method is confirm/select/input, not a
			// tool kind; infer read-only from the title so policy can
			// auto-allow harmless prompts.
			low := strings.ToLower(title)
			kind = "execute"
			for _, w := range []string{"read", "search", "fetch", "讀", "查看", "搜尋"} {
				if strings.Contains(low, w) {
					kind = "read"
					break
				}
			}
		}
		if b.requestPermission(sessionID, title, kind) {
			return map[string]any{"confirmed": true}
		}
		return map[string]any{"cancelled": true}
	}
	res, err := run(prompt, PiOptions{
		Binary: b.piBinary, Provider: b.provider, Model: b.model,
		Name: "herdingcats-" + b.botID, WorkDir: cwd, Sink: sink,
		Control: ctrl, FollowThrough: true, ExtensionUI: extUI, Objective: b.objective,
	})
	stop := "end_turn"
	if err != nil {
		stop = "error"
		b.notify("session/update", map[string]any{
			"sessionId": sessionID,
			"update": map[string]any{"sessionUpdate": "agent_message_chunk",
				"content": map[string]any{"type": "text", "text": "\n⚠️ " + err.Error()}}})
	}
	_ = res
	result := map[string]any{"stopReason": stop}
	if err != nil {
		result["error"] = err.Error()
	}
	out, _ := json.Marshal(result)
	b.send(acpMsg{ID: id, Result: out})
}

// runBuiltinACP: HerdingCats ACP client <-> in-process bridge <-> Pi RPC.
func (a *app) runBuiltinACP(ctx context.Context, botID, cwd, prompt, provider, model, piBinary, objective string, sink func(StreamEvent), ctrl *jobControl) (string, error) {
	clientIn, bridgeOut := io.Pipe()
	bridgeIn, clientOut := io.Pipe()
	bridge := &acpBridge{app: a, botID: botID, provider: provider, model: model, piBinary: piBinary, objective: objective, ctrl: ctrl}
	go bridge.ServeACP(bridgeIn, bridgeOut)
	defer clientOut.Close()
	return a.runACPConn(ctx, botID, cwd, prompt, clientOut, clientIn, sink, ctrl)
}

// cmdACPServe runs the built-in ACP bridge as a stdio ACP server.
func (a *app) cmdACPServe(args []string) error {
	_, flags := parseArgs(args)
	botID := flags["bot"]
	if botID == "" {
		botID = "assistant"
	}
	provider, model := a.piProviderModel("")
	st := a.piStatus(nil)
	bridge := &acpBridge{app: a, botID: botID, provider: provider, model: model, piBinary: st.Path}
	bridge.ServeACP(a.in, a.out)
	return nil
}
