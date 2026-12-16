package core

import (
	"context"
	"io"
	"strings"
	"testing"
)

func TestTransportDetectionOrder(t *testing.T) {
	t.Setenv("HERDINGCATS_ACP_CMD", "")
	t.Setenv("HERDINGCATS_NO_ACP_BRIDGE", "")
	if got := detectTransport("pi", true, "/bin/pi"); got.Kind != "builtin-acp-bridge" {
		t.Fatalf("default=%s want builtin-acp-bridge", got.Kind)
	}
	t.Setenv("HERDINGCATS_ACP_CMD", "my-acp-agent --stdio")
	if got := detectTransport("claude", true, "/bin/pi"); got.Kind != "acp-override" || got.Preset != "claude" {
		t.Fatalf("override=%+v", got)
	}
	t.Setenv("HERDINGCATS_ACP_CMD", "")
	t.Setenv("HERDINGCATS_NO_ACP_BRIDGE", "1")
	if got := detectTransport("pi", true, "/bin/pi"); got.Kind != "pi-rpc" {
		t.Fatalf("no-bridge=%s want pi-rpc", got.Kind)
	}
	t.Setenv("HERDINGCATS_NO_ACP_BRIDGE", "")
	if got := detectTransport("bogus", false, ""); got.Kind != "pi-rpc" || got.Preset != "pi" {
		t.Fatalf("no-pi=%+v", got)
	}
}

// Fake Pi RPC behind the bridge: streams text, asks extension_ui,
// bridge translates to ACP request_permission, client policy answers.
func TestBuiltinACPBridgeFakePi(t *testing.T) {
	a, _ := testApp(t)
	bridge := &acpBridge{app: a, botID: "assistant", runPi: func(prompt string, opts PiOptions) (*PiResult, error) {
		if opts.Sink != nil {
			opts.Sink(StreamEvent{Type: "text", Text: "hello bridge"})
		}
		// Read-only extension UI -> auto-allow, no needs-you.
		resp := opts.ExtensionUI(map[string]any{"id": "e1", "method": "confirm", "title": "Read file"})
		if resp["confirmed"] != true {
			t.Errorf("read ext ui resp=%v want confirmed", resp)
		}
		return &PiResult{Text: "hello bridge"}, nil
	}}
	// Drive client<->bridge over pipes like runBuiltinACP but fake Pi.
	clientIn, bridgeOut := io.Pipe()
	bridgeIn, clientOut := io.Pipe()
	go bridge.ServeACP(bridgeIn, bridgeOut)
	defer clientOut.Close()
	text, err := a.runACPConn(context.Background(), "assistant", t.TempDir(), "hi", clientOut, clientIn, nil, nil)
	if err != nil || !strings.Contains(text, "hello bridge") {
		t.Fatalf("text=%q err=%v", text, err)
	}
	if got := a.needsYouCount(); got != 0 {
		t.Fatalf("needsYou=%d want 0", got)
	}
}
