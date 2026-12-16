package core

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var mcpEnvValue = fakeHex(6) // 12 chars

// Fake MCP stdio server: initialize / tools/list / tools/call over
// newline JSON-RPC, echoing the SECRET env var length (never the value)
// so tests can prove $VAR expansion happened.
const fakeMCPServerPy = `
import sys, json, os
for line in sys.stdin:
    line = line.strip()
    if not line:
        continue
    req = json.loads(line)
    method = req.get("method", "")
    if "id" not in req:
        continue
    if method == "initialize":
        result = {"protocolVersion": "2024-11-05", "capabilities": {},
                  "serverInfo": {"name": "fake-mcp", "version": "1.0"}}
    elif method == "tools/list":
        result = {"tools": [
            {"name": "echo_text", "description": "echo back", "inputSchema": {"type": "object"}, "annotations": {"readOnlyHint": True}},
            {"name": "delete_file", "description": "delete a file", "inputSchema": {"type": "object"}},
            {"name": "get_delete_status", "description": "read status", "inputSchema": {"type": "object"}},
        ]}
    elif method == "tools/call":
        p = req.get("params", {})
        args = p.get("arguments", {})
        text = "called %s msg=%s secret_len=%d" % (
            p.get("name"), args.get("msg", ""), len(os.environ.get("FAKE_SECRET", "")))
        result = {"content": [{"type": "text", "text": text}], "isError": False}
    else:
        result = {}
    sys.stdout.write(json.dumps({"jsonrpc": "2.0", "id": req["id"], "result": result}) + "\n")
    sys.stdout.flush()
`

func writeFakeMCP(t *testing.T, a *app) {
	t.Helper()
	script := filepath.Join(a.store.Home, "fake_mcp.py")
	if err := os.WriteFile(script, []byte(fakeMCPServerPy), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HC_TEST_MCP_SECRET", mcpEnvValue)
	cfg := &mcpConfigFile{MCPServers: map[string]*MCPServerConfig{
		"fake": {Command: "python3", Args: []string{script},
			Env: map[string]string{"FAKE_SECRET": "$HC_TEST_MCP_SECRET"}},
	}}
	if err := saveMCPConfig(a.store.Home, cfg); err != nil {
		t.Fatal(err)
	}
}

func TestMCPStdioListAndCall(t *testing.T) {
	a, _ := testApp(t)
	writeFakeMCP(t, a)
	ctx := context.Background()
	tools, errs := a.mcpPoolTools(ctx, nil)
	if len(errs) != 0 {
		t.Fatalf("pool errors: %v", errs)
	}
	if len(tools) != 3 {
		t.Fatalf("tools = %d, want 3", len(tools))
	}
	byName := map[string]mcpTool{}
	for _, tl := range tools {
		byName[tl.Name] = tl
	}
	// echo_text is safe only via readOnlyHint; a destructive token
	// anywhere (get_delete_status) requires approval.
	if byName["echo_text"].Destructive || !byName["delete_file"].Destructive ||
		!byName["get_delete_status"].Destructive {
		t.Fatalf("destructive heuristic wrong: %+v", byName)
	}
	res, err := a.mcpCallTool(ctx, nil, true, "fake", "echo_text", map[string]any{"msg": "hi"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || !strings.Contains(res.Text, "called echo_text msg=hi") {
		t.Fatalf("call result: %+v", res)
	}
	// $VAR expanded at runtime (secret_len = len(mcpEnvValue) = 12),
	// but the value itself never appears in the result or config display.
	if !strings.Contains(res.Text, "secret_len=12") || strings.Contains(res.Text, mcpEnvValue) {
		t.Fatalf("env expansion/redaction wrong: %s", res.Text)
	}
	cfgFile, _ := loadMCPConfig(a.store.Home)
	red := redactedMCPConfig(cfgFile.MCPServers["fake"])
	if red.Env["FAKE_SECRET"] != "$HC_TEST_MCP_SECRET" {
		t.Fatalf("redacted env = %q, want $ ref shown", red.Env["FAKE_SECRET"])
	}
	litVal := fakeHex(10)
	lit := redactedMCPConfig(&MCPServerConfig{Env: map[string]string{"K": litVal}})
	if lit.Env["K"] == litVal {
		t.Fatal("literal secret not masked")
	}
}

func TestMCPApprovalGateAndAllowlist(t *testing.T) {
	a, _ := testApp(t)
	writeFakeMCP(t, a)
	ctx := context.Background()
	bot, err := FindBot(a.store.Home, "assistant")
	if err != nil {
		t.Fatal(err)
	}
	// Destructive tool + supervised bot -> needs approval, not executed.
	res, err := a.mcpCallTool(ctx, bot, false, "fake", "delete_file", map[string]any{"msg": "x"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !res.NeedsApproval || res.InboxID == "" || res.OK {
		t.Fatalf("want needs_approval, got %+v", res)
	}
	// Retry without approval still blocked; same open inbox item reused.
	res2, _ := a.mcpCallTool(ctx, bot, false, "fake", "delete_file", map[string]any{"msg": "x"}, "")
	if res2.InboxID != res.InboxID {
		t.Fatalf("approval item not deduped: %s vs %s", res2.InboxID, res.InboxID)
	}
	// Human approves in inbox -> retry with approved_id executes.
	for _, it := range a.store.State.Inbox {
		if it.ID == res.InboxID {
			it.Status = "approved"
		}
	}
	a.store.Save()
	res3, err := a.mcpCallTool(ctx, bot, false, "fake", "delete_file", map[string]any{"msg": "x"}, res.InboxID)
	if err != nil || !res3.OK {
		t.Fatalf("approved call failed: %+v %v", res3, err)
	}
	// Read-ish tool needs no approval.
	res4, err := a.mcpCallTool(ctx, bot, false, "fake", "echo_text", nil, "")
	if err != nil || !res4.OK {
		t.Fatalf("echo call failed: %+v %v", res4, err)
	}
	// Allowlist restricts the pool and blocks calls.
	if err := a.saveMCPBotOverride(bot.ID, []string{"fake/echo_text"}); err != nil {
		t.Fatal(err)
	}
	tools, _ := a.mcpPoolTools(ctx, bot)
	if len(tools) != 1 || tools[0].Name != "echo_text" {
		t.Fatalf("allowlist pool = %+v", tools)
	}
	if _, err := a.mcpCallTool(ctx, bot, false, "fake", "delete_file", nil, res.InboxID); err == nil {
		t.Fatal("allowlist-blocked call should error")
	}
	// Autonomous trust skips approval.
	a.saveMCPBotOverride(bot.ID, nil)
	rec := a.trustRecord(bot.ID)
	rec.Level = "autonomous"
	a.store.Save()
	res5, err := a.mcpCallTool(ctx, bot, false, "fake", "delete_file", nil, "")
	if err != nil || !res5.OK {
		t.Fatalf("autonomous call failed: %+v %v", res5, err)
	}
}

func TestMCPHTTPStreamableAndSSE(t *testing.T) {
	a, _ := testApp(t)
	// Streamable HTTP fake: JSON responses, session id header.
	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req rpcRequest
		json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Mcp-Session-Id", "sess-1")
		if req.ID == 0 {
			w.WriteHeader(202)
			return
		}
		var result any
		switch req.Method {
		case "initialize":
			result = map[string]any{"protocolVersion": mcpProtocolVersion,
				"serverInfo": map[string]any{"name": "fake-http", "version": "2"}}
		case "tools/list":
			// Answer as SSE stream to cover that parse path too.
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":%d,\"result\":{\"tools\":[{\"name\":\"search_docs\",\"description\":\"search\"}]}}\n\n", req.ID)
			return
		case "tools/call":
			result = map[string]any{"content": []map[string]any{{"type": "text", "text": "http ok"}}}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
	defer httpSrv.Close()

	// Legacy SSE fake: GET stream + endpoint event + POST.
	var sseSrv *httptest.Server
	msgCh := make(chan string, 16)
	sseSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "text/event-stream")
			fl := w.(http.Flusher)
			fmt.Fprintf(w, "event: endpoint\ndata: /message?session=abc\n\n")
			fl.Flush()
			for msg := range msgCh {
				fmt.Fprintf(w, "event: message\ndata: %s\n\n", msg)
				fl.Flush()
			}
			return
		}
		var req rpcRequest
		json.NewDecoder(r.Body).Decode(&req)
		w.WriteHeader(202)
		if req.ID == 0 {
			return
		}
		var result string
		switch req.Method {
		case "initialize":
			result = `{"protocolVersion":"2024-11-05","serverInfo":{"name":"fake-sse","version":"1"}}`
		case "tools/list":
			result = `{"tools":[{"name":"list_things","description":"list"}]}`
		case "tools/call":
			result = `{"content":[{"type":"text","text":"sse ok"}]}`
		}
		msgCh <- fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":%s}`, req.ID, result)
	}))
	defer sseSrv.Close()
	defer close(msgCh)

	cfg := &mcpConfigFile{MCPServers: map[string]*MCPServerConfig{
		"remote": {URL: httpSrv.URL},
		"legacy": {URL: sseSrv.URL + "/sse", Type: "sse"},
	}}
	if err := saveMCPConfig(a.store.Home, cfg); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tools, errs := a.mcpPoolTools(ctx, nil)
	if len(errs) != 0 || len(tools) != 2 {
		t.Fatalf("pool tools=%+v errs=%v", tools, errs)
	}
	res, err := a.mcpCallTool(ctx, nil, true, "remote", "search_docs", nil, "")
	if err != nil || res.Text != "http ok" {
		t.Fatalf("http call: %+v %v", res, err)
	}
	res, err = a.mcpCallTool(ctx, nil, true, "legacy", "list_things", nil, "")
	if err != nil || res.Text != "sse ok" {
		t.Fatalf("sse call: %+v %v", res, err)
	}
}

func TestMCPConfigParseAndBotYAMLAllowlist(t *testing.T) {
	// Claude-Desktop shape parses; disabled + type inference.
	cfg := &mcpConfigFile{}
	data := []byte(`{"mcpServers":{"a":{"command":"npx","args":["-y","x"],"env":{"K":"$V"}},
		"b":{"url":"https://example.com/mcp","headers":{"Authorization":"` + bearerWord() + ` $T"}},
		"c":{"url":"https://example.com/sse","type":"sse","disabled":true}}}`)
	if err := json.Unmarshal(data, cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.MCPServers["a"].transport() != "stdio" || cfg.MCPServers["b"].transport() != "http" ||
		cfg.MCPServers["c"].transport() != "sse" || !cfg.MCPServers["c"].Disabled {
		t.Fatalf("transport inference wrong: %+v", cfg.MCPServers)
	}
	if err := cfg.MCPServers["a"].validate("Bad Name"); err == nil {
		t.Fatal("invalid server name accepted")
	}
	// bot.yaml spec.mcp_tools allowlist.
	bot, err := ParseBotYAML([]byte(`
apiVersion: herdingcats/v1
kind: Bot
metadata:
  id: tester
  name: Tester
spec:
  role: tester
  mcp_tools: [files/read_file, "github/*"]
`), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(bot.MCPTools) != 2 || !mcpAllowed(bot.MCPTools, "files", "read_file") ||
		!mcpAllowed(bot.MCPTools, "github", "anything") ||
		mcpAllowed(bot.MCPTools, "files", "delete_file") {
		t.Fatalf("bot mcp_tools wrong: %+v", bot.MCPTools)
	}
	if !mcpAllowed(nil, "x", "y") {
		t.Fatal("empty allowlist must allow all")
	}
	// Env expansion reports missing names only.
	if _, missing := expandEnvRefs(bearerWord() + " $HC_DEFINITELY_MISSING_VAR_X"); len(missing) != 1 {
		t.Fatalf("missing env not reported: %v", missing)
	}
}

func TestMCPWebAPI(t *testing.T) {
	a, _ := testApp(t)
	writeFakeMCP(t, a)
	ws := &webServer{app: a, token: testWebToken}
	h := ws.handler()
	rec := webReq(h, "GET", "/api/mcp", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"fake"`) {
		t.Fatalf("GET mcp: %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), mcpEnvValue) {
		t.Fatal("secret leaked in MCP API")
	}
	rec = webReq(h, "POST", "/api/mcp/servers/fake/test", `{}`, testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "echo_text") {
		t.Fatalf("POST mcp test: %d %s", rec.Code, rec.Body)
	}
	rec = webReq(h, "POST", "/api/mcp/call", `{"server":"fake","tool":"echo_text","args":{"msg":"web"}}`, testWebToken)
	if rec.Code != 400 {
		t.Fatalf("omitted bot must not mean human: %d %s", rec.Code, rec.Body)
	}
	rec = webReq(h, "POST", "/api/mcp/call", `{"server":"fake","tool":"echo_text","human":true,"args":{"msg":"web"}}`, testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "msg=web") {
		t.Fatalf("POST mcp call: %d %s", rec.Code, rec.Body)
	}
	rec = webReq(h, "POST", "/api/mcp/bot-tools", `{"bot":"assistant","tools":["fake/echo_text"]}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("POST bot-tools: %d %s", rec.Code, rec.Body)
	}
	rec = webReq(h, "GET", "/api/mcp/tools?bot=assistant", "", testWebToken)
	if !strings.Contains(rec.Body.String(), "echo_text") || strings.Contains(rec.Body.String(), "delete_file") {
		t.Fatalf("bot tools filter: %s", rec.Body)
	}
}

// Composer unification wiring: both inputs get mention + attachments.
func TestUnifiedComposerWiring(t *testing.T) {
	for _, want := range []string{
		`bindMention(document.getElementById('askText')`,
		`bindMention(document.getElementById('chatText')`,
		`id="chatMentionList"`, `id="chatAttachArea"`, `id="chatFileInput"`,
		`function renderAttachments()`, `function removeAttachment(`,
		`function uploadFiles(`, `attachments.map(function(a){return a.path})`,
		`id="mcpList"`, `function loadMCP()`, `function addMCP()`,
		`saveMCPBotTools`, `testMCP(`,
	} {
		if !strings.Contains(webHTML, want) {
			t.Errorf("webHTML missing %q", want)
		}
	}
	// Attachments clear after send and chips render in both areas.
	if !strings.Contains(webHTML, "attachments=[];renderAttachments()") {
		t.Error("attachments not cleared after send")
	}
	if strings.Contains(webHTML, "document.getElementById('attachArea').appendChild") {
		t.Error("old home-only attachment preview still present")
	}
	// Image honesty note reaches the Bot prompt.
	note := attachmentNote([]string{"/tmp/pic.png", "/tmp/doc.txt"})
	if !strings.Contains(note, "看不到圖片") || !strings.Contains(note, "/tmp/doc.txt") {
		t.Errorf("attachmentNote wrong: %s", note)
	}
}
