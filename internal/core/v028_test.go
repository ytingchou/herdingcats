package core

import (
	"strings"
	"testing"
)

// v0.28: Chainlit-style Steps timeline. Tool events carry redacted,
// capped input/output + error flag; conversation API returns persisted
// tool events per message so the timeline survives refresh.
func TestExtractToolDetail(t *testing.T) {
	ev := map[string]any{
		"type": "tool_execution_start", "toolName": "read",
		"toolCallId": "call-1",
		"args":       map[string]any{"path": "README.md"},
	}
	in, out, id := extractToolDetail(ev)
	if id != "call-1" || !strings.Contains(in, "README.md") || out != "" {
		t.Fatalf("start detail: in=%q out=%q id=%q", in, out, id)
	}
	ev = map[string]any{
		"type": "tool_execution_end", "toolName": "bash",
		"result": "all tests passed", "isError": false,
	}
	in, out, _ = extractToolDetail(ev)
	if in != "" || out != "all tests passed" {
		t.Fatalf("end detail: in=%q out=%q", in, out)
	}
	// Unknown shape: empty, never invented.
	in, out, id = extractToolDetail(map[string]any{"type": "tool_start"})
	if in != "" || out != "" || id != "" {
		t.Fatalf("unknown shape should be empty: %q %q %q", in, out, id)
	}
	// Oversized output is capped.
	_, out, _ = extractToolDetail(map[string]any{"result": strings.Repeat("x", toolDetailCap*2)})
	if len([]rune(out)) > toolDetailCap+10 || !strings.Contains(out, "已截斷") {
		t.Fatalf("output not capped: %d runes", len([]rune(out)))
	}
}

func TestStepsBundleAndCSS(t *testing.T) {
	for _, want := range []string{"hc-steps", "__hc_steps", "hc-spinner", "hc-needshelp"} {
		if !strings.Contains(chatBundleJS, want) {
			t.Fatalf("bundle missing %q (rebuild: cd web-src && npm run build)", want)
		}
	}
	if !strings.Contains(chatCSS, ".hc-steps-list") || !strings.Contains(chatCSS, "@keyframes hc-spin") || !strings.Contains(chatCSS, ".hc-needshelp") {
		t.Fatal("chat.css missing Steps timeline styles")
	}
}
