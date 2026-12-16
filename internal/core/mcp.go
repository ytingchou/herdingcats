package core

// MCP (Model Context Protocol) integration: every Bot can use tools from
// configured MCP servers through one shared pool.
//
// Config lives at $HERDINGCATS_HOME/mcp.json in the Claude-Desktop shape:
//
//	{"mcpServers": {
//	  "files": {"command": "npx", "args": ["-y", "@modelcontextprotocol/server-filesystem", "/data"],
//	            "env": {"API_KEY": "$MY_KEY"}},
//	  "remote": {"url": "https://example.com/mcp", "headers": {"Authorization": "Bearer $TOKEN"}}
//	}}
//
// Secrets are referenced as $VAR / ${VAR} and expanded only at runtime;
// expanded values never enter logs, audit, share packs, or API responses.
// Client: JSON-RPC 2.0 initialize/tools/list/tools/call over stdio
// subprocess, streamable HTTP, and legacy HTTP+SSE. Stdlib only.

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const mcpProtocolVersion = "2024-11-05"

type MCPServerConfig struct {
	Command    string            `json:"command,omitempty"`
	Args       []string          `json:"args,omitempty"`
	Env        map[string]string `json:"env,omitempty"`
	URL        string            `json:"url,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	Type       string            `json:"type,omitempty"` // stdio|http|sse (inferred when empty)
	Disabled   bool              `json:"disabled,omitempty"`
	TimeoutSec int               `json:"timeout_sec,omitempty"`
}

func (c *MCPServerConfig) transport() string {
	if c.Type != "" {
		return strings.ToLower(c.Type)
	}
	if c.URL != "" {
		return "http"
	}
	return "stdio"
}

func (c *MCPServerConfig) timeout() time.Duration {
	if c.TimeoutSec > 0 {
		return time.Duration(c.TimeoutSec) * time.Second
	}
	return 60 * time.Second
}

func (c *MCPServerConfig) validate(name string) error {
	if !ValidID(name) {
		return fmt.Errorf("MCP server 名稱 %q 必須符合 [a-z][a-z0-9_-]*", name)
	}
	switch c.transport() {
	case "stdio":
		if strings.TrimSpace(c.Command) == "" {
			return fmt.Errorf("MCP server %s: stdio 需要 command", name)
		}
	case "http", "sse", "streamable-http":
		if !strings.HasPrefix(c.URL, "http://") && !strings.HasPrefix(c.URL, "https://") {
			return fmt.Errorf("MCP server %s: url 必須是 http(s):// 開頭", name)
		}
	default:
		return fmt.Errorf("MCP server %s: 不支援的 type %q（stdio/http/sse）", name, c.Type)
	}
	return nil
}

type mcpConfigFile struct {
	MCPServers map[string]*MCPServerConfig `json:"mcpServers"`
}

func mcpConfigPath(home string) string { return filepath.Join(home, "mcp.json") }

func loadMCPConfig(home string) (*mcpConfigFile, error) {
	cfg := &mcpConfigFile{MCPServers: map[string]*MCPServerConfig{}}
	data, err := os.ReadFile(mcpConfigPath(home))
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("mcp.json 解析失敗: %w", err)
	}
	if cfg.MCPServers == nil {
		cfg.MCPServers = map[string]*MCPServerConfig{}
	}
	return cfg, nil
}

func saveMCPConfig(home string, cfg *mcpConfigFile) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	// 0600: config may reference secret env vars; keep it owner-only.
	return os.WriteFile(mcpConfigPath(home), append(data, '\n'), 0o600)
}

var envRefRe = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}|\$([A-Za-z_][A-Za-z0-9_]*)`)

// expandEnvRefs expands $VAR/${VAR} from the process environment. Missing
// variables expand to empty and are reported by name (never by value).
func expandEnvRefs(s string) (string, []string) {
	var missing []string
	out := envRefRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := envRefRe.FindStringSubmatch(m)
		name := sub[1]
		if name == "" {
			name = sub[2]
		}
		v, ok := os.LookupEnv(name)
		if !ok {
			missing = append(missing, name)
			return ""
		}
		return v
	})
	return out, missing
}

// redactMCPValue masks literal secret-looking values for display; $VAR
// references are safe to show (they reveal no secret).
func redactMCPValue(v string) string {
	if strings.Contains(v, "$") {
		return v
	}
	if v == "" {
		return ""
	}
	return "•••"
}

func redactedMCPConfig(c *MCPServerConfig) *MCPServerConfig {
	cp := *c
	cp.Command = redactArgForDisplay(c.Command)
	cp.URL = redactURLForDisplay(c.URL)
	if c.Args != nil {
		cp.Args = make([]string, len(c.Args))
		for i, a := range c.Args {
			cp.Args[i] = redactArgForDisplay(a)
		}
	}
	if c.Env != nil {
		cp.Env = map[string]string{}
		for k, v := range c.Env {
			cp.Env[k] = redactMCPValue(v)
		}
	}
	if c.Headers != nil {
		cp.Headers = map[string]string{}
		for k, v := range c.Headers {
			cp.Headers[k] = redactMCPValue(v)
		}
	}
	return &cp
}

// ---------- JSON-RPC client ----------

// mcpToolAnnotations mirrors the MCP spec tool annotations. Hints are
// untrusted server claims: destructiveHint=true always gates, and
// readOnlyHint only helps when the name carries no destructive token.
type mcpToolAnnotations struct {
	Title           string `json:"title,omitempty"`
	ReadOnlyHint    *bool  `json:"readOnlyHint,omitempty"`
	DestructiveHint *bool  `json:"destructiveHint,omitempty"`
	IdempotentHint  *bool  `json:"idempotentHint,omitempty"`
	OpenWorldHint   *bool  `json:"openWorldHint,omitempty"`
}

type mcpTool struct {
	Name        string              `json:"name"`
	Description string              `json:"description,omitempty"`
	InputSchema json.RawMessage     `json:"inputSchema,omitempty"`
	Annotations *mcpToolAnnotations `json:"annotations,omitempty"`
	Server      string              `json:"server,omitempty"` // filled by pool
	Destructive bool                `json:"destructive,omitempty"`
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int64          `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type mcpClient struct {
	name string
	cfg  *MCPServerConfig

	mu      sync.Mutex
	nextID  int64
	started bool
	tools   []mcpTool
	lastErr string
	server  string // serverInfo name/version after initialize

	// stdio
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader
	stderr *bytes.Buffer

	// http
	httpClient *http.Client
	sessionID  string

	// legacy sse
	sseCancel context.CancelFunc
	ssePost   string
	sseMu     sync.Mutex
	sseWait   map[int64]chan *rpcResponse
}

func newMCPClient(name string, cfg *MCPServerConfig) *mcpClient {
	return &mcpClient{name: name, cfg: cfg, httpClient: &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("MCP server %s 重新導向太多次", name)
			}
			// Never forward configured headers (may carry secrets) to a
			// different origin via redirect.
			if !sameOrigin(cfg.URL, req.URL.String()) {
				return fmt.Errorf("MCP server %s 重新導向到不同來源，已拒絕", name)
			}
			return nil
		},
	}}
}

func sameOrigin(a, b string) bool {
	ua, err1 := url.Parse(a)
	ub, err2 := url.Parse(b)
	if err1 != nil || err2 != nil {
		return false
	}
	return strings.EqualFold(ua.Scheme, ub.Scheme) && strings.EqualFold(ua.Host, ub.Host)
}

func (c *mcpClient) close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closeLocked()
}

func (c *mcpClient) closeLocked() {
	if c.sseCancel != nil {
		c.sseCancel()
		c.sseCancel = nil
	}
	if c.stdin != nil {
		c.stdin.Close()
		c.stdin = nil
	}
	if c.cmd != nil && c.cmd.Process != nil {
		c.cmd.Process.Kill()
		c.cmd.Wait()
		c.cmd = nil
	}
	c.started = false
	c.sessionID = ""
	c.ssePost = ""
}

// callLocked performs one JSON-RPC round trip. Caller holds c.mu, so
// requests to one server are serialized (stdio has no other framing).
func (c *mcpClient) callLocked(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.nextID++
	id := c.nextID
	req := rpcRequest{JSONRPC: "2.0", ID: id, Method: method, Params: params}
	switch c.cfg.transport() {
	case "stdio":
		return c.stdioRoundTrip(ctx, req)
	case "sse":
		return c.sseRoundTrip(ctx, req)
	default:
		return c.httpRoundTrip(ctx, req)
	}
}

func (c *mcpClient) notifyLocked(ctx context.Context, method string) {
	req := rpcRequest{JSONRPC: "2.0", Method: method}
	switch c.cfg.transport() {
	case "stdio":
		data, _ := json.Marshal(req)
		c.stdin.Write(append(data, '\n'))
	case "sse":
		c.sseSend(ctx, req)
	default:
		c.httpSend(ctx, req)
	}
}

func rpcResult(resp *rpcResponse) (json.RawMessage, error) {
	if resp.Error != nil {
		return nil, fmt.Errorf("MCP error %d: %s", resp.Error.Code, resp.Error.Message)
	}
	return resp.Result, nil
}

// ensureStartedLocked starts transport + initialize handshake once.
func (c *mcpClient) ensureStartedLocked(ctx context.Context) error {
	if c.started {
		return nil
	}
	if err := c.cfg.validate(c.name); err != nil {
		return err
	}
	switch c.cfg.transport() {
	case "stdio":
		if err := c.startStdio(); err != nil {
			c.lastErr = err.Error()
			return err
		}
	case "sse":
		if err := c.startSSE(ctx); err != nil {
			c.lastErr = err.Error()
			return err
		}
	}
	params := map[string]any{
		"protocolVersion": mcpProtocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "herdingcats", "version": Version},
	}
	raw, err := c.callLocked(ctx, "initialize", params)
	if err != nil {
		c.lastErr = err.Error()
		c.closeLocked()
		return fmt.Errorf("MCP server %s initialize 失敗: %w", c.name, err)
	}
	var init struct {
		ServerInfo struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	json.Unmarshal(raw, &init)
	c.server = strings.TrimSpace(init.ServerInfo.Name + " " + init.ServerInfo.Version)
	c.notifyLocked(ctx, "notifications/initialized")
	c.started = true
	c.lastErr = ""
	return nil
}

func (c *mcpClient) startStdio() error {
	args := make([]string, len(c.cfg.Args))
	for i, a := range c.cfg.Args {
		args[i], _ = expandEnvRefs(a)
	}
	cmd := exec.Command(c.cfg.Command, args...)
	// Minimal environment: a stdio MCP server must not inherit every
	// secret in the parent process. Only a small allowlist passes
	// through, plus whatever the config explicitly declares in env.
	env := minimalStdioEnv()
	var missing []string
	for k, v := range c.cfg.Env {
		ev, miss := expandEnvRefs(v)
		missing = append(missing, miss...)
		env = append(env, k+"="+ev)
	}
	if len(missing) > 0 {
		return fmt.Errorf("MCP server %s 缺少環境變數: %s（請先設定再啟動）", c.name, strings.Join(missing, ", "))
	}
	cmd.Env = env
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	c.stderr = &bytes.Buffer{}
	cmd.Stderr = &limitedWriter{buf: c.stderr, max: 8192}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("啟動 MCP server %s 失敗 (%s): %w", c.name, redactArgForDisplay(c.cfg.Command), err)
	}
	c.cmd, c.stdin = cmd, stdin
	c.stdout = bufio.NewReaderSize(stdout, 64*1024)
	return nil
}

var stdioEnvAllowlist = []string{
	"PATH", "HOME", "USER", "LOGNAME", "LANG", "LC_ALL", "LC_CTYPE",
	"TERM", "TMPDIR", "TEMP", "TMP", "TZ",
	"SystemRoot", "WINDIR", "PATHEXT", "COMSPEC", "APPDATA",
	"LOCALAPPDATA", "USERPROFILE", "ProgramFiles", "ProgramData",
}

func minimalStdioEnv() []string {
	var env []string
	for _, k := range stdioEnvAllowlist {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	return env
}

type limitedWriter struct {
	buf *bytes.Buffer
	max int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.buf.Len() < w.max {
		w.buf.Write(p)
	}
	return len(p), nil
}

func (c *mcpClient) stdioRoundTrip(ctx context.Context, req rpcRequest) (json.RawMessage, error) {
	data, _ := json.Marshal(req)
	if _, err := c.stdin.Write(append(data, '\n')); err != nil {
		return nil, fmt.Errorf("寫入 MCP server %s 失敗: %w", c.name, err)
	}
	type res struct {
		raw json.RawMessage
		err error
	}
	ch := make(chan res, 1)
	go func() {
		for {
			line, err := c.stdout.ReadBytes('\n')
			if err != nil {
				msg := strings.TrimSpace(c.stderr.String())
				if msg != "" {
					ch <- res{nil, fmt.Errorf("MCP server %s 已結束: %s", c.name, truncate(msg, 300))}
				} else {
					ch <- res{nil, fmt.Errorf("MCP server %s 已結束: %w", c.name, err)}
				}
				return
			}
			line = bytes.TrimSpace(line)
			if len(line) == 0 {
				continue
			}
			var resp rpcResponse
			if json.Unmarshal(line, &resp) != nil || resp.ID == nil {
				continue // notification or noise; keep reading
			}
			if *resp.ID != req.ID {
				continue
			}
			raw, rerr := rpcResult(&resp)
			ch <- res{raw, rerr}
			return
		}
	}()
	select {
	case r := <-ch:
		return r.raw, r.err
	case <-ctx.Done():
		c.closeLocked()
		return nil, fmt.Errorf("MCP server %s 回應逾時（%s）", c.name, c.cfg.timeout())
	}
}

func (c *mcpClient) httpHeaders(req *http.Request) error {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if c.sessionID != "" {
		req.Header.Set("Mcp-Session-Id", c.sessionID)
	}
	var missing []string
	for k, v := range c.cfg.Headers {
		ev, miss := expandEnvRefs(v)
		missing = append(missing, miss...)
		req.Header.Set(k, ev)
	}
	if len(missing) > 0 {
		return fmt.Errorf("MCP server %s 缺少環境變數: %s", c.name, strings.Join(missing, ", "))
	}
	return nil
}

func (c *mcpClient) httpSend(ctx context.Context, req rpcRequest) (*http.Response, error) {
	data, _ := json.Marshal(req)
	hreq, err := http.NewRequestWithContext(ctx, "POST", c.cfg.URL, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if err := c.httpHeaders(hreq); err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(hreq)
	if err != nil {
		return nil, fmt.Errorf("連線 MCP server %s 失敗: %w", c.name, err)
	}
	if sid := resp.Header.Get("Mcp-Session-Id"); sid != "" {
		c.sessionID = sid
	}
	return resp, nil
}

func (c *mcpClient) httpRoundTrip(ctx context.Context, req rpcRequest) (json.RawMessage, error) {
	resp, err := c.httpSend(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("MCP server %s HTTP %d: %s", c.name, resp.StatusCode, truncate(strings.TrimSpace(string(body)), 300))
	}
	ct := resp.Header.Get("Content-Type")
	if strings.Contains(ct, "text/event-stream") {
		for _, line := range strings.Split(string(body), "\n") {
			line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "data:"))
			if line == "" {
				continue
			}
			var r rpcResponse
			if json.Unmarshal([]byte(line), &r) == nil && r.ID != nil && *r.ID == req.ID {
				return rpcResult(&r)
			}
		}
		return nil, fmt.Errorf("MCP server %s SSE 回應中找不到 id=%d 的結果", c.name, req.ID)
	}
	var r rpcResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("MCP server %s 回應不是 JSON-RPC: %s", c.name, truncate(string(body), 200))
	}
	return rpcResult(&r)
}

// Legacy HTTP+SSE transport: GET event stream, first "endpoint" event gives
// the POST URL; responses arrive as "message" events on the stream.
func (c *mcpClient) startSSE(ctx context.Context) error {
	sctx, cancel := context.WithCancel(context.Background())
	c.sseCancel = cancel
	c.sseWait = map[int64]chan *rpcResponse{}
	hreq, err := http.NewRequestWithContext(sctx, "GET", c.cfg.URL, nil)
	if err != nil {
		cancel()
		return err
	}
	hreq.Header.Set("Accept", "text/event-stream")
	var missing []string
	for k, v := range c.cfg.Headers {
		ev, miss := expandEnvRefs(v)
		missing = append(missing, miss...)
		hreq.Header.Set(k, ev)
	}
	if len(missing) > 0 {
		cancel()
		return fmt.Errorf("MCP server %s 缺少環境變數: %s", c.name, strings.Join(missing, ", "))
	}
	resp, err := c.httpClient.Do(hreq)
	if err != nil {
		cancel()
		return fmt.Errorf("連線 MCP server %s (SSE) 失敗: %w", c.name, err)
	}
	if resp.StatusCode >= 400 {
		resp.Body.Close()
		cancel()
		return fmt.Errorf("MCP server %s (SSE) HTTP %d", c.name, resp.StatusCode)
	}
	endpointCh := make(chan string, 1)
	go func() {
		defer resp.Body.Close()
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 64*1024), 4<<20)
		event := ""
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "event:") {
				event = strings.TrimSpace(line[len("event:"):])
				continue
			}
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			data := strings.TrimSpace(line[len("data:"):])
			if event == "endpoint" {
				select {
				case endpointCh <- data:
				default:
				}
				continue
			}
			var r rpcResponse
			if json.Unmarshal([]byte(data), &r) == nil && r.ID != nil {
				c.sseMu.Lock()
				ch := c.sseWait[*r.ID]
				c.sseMu.Unlock()
				if ch != nil {
					ch <- &r
				}
			}
		}
	}()
	select {
	case ep := <-endpointCh:
		base, err := url.Parse(c.cfg.URL)
		if err != nil {
			cancel()
			return fmt.Errorf("MCP server %s (SSE) URL 不合法", c.name)
		}
		ref, err := url.Parse(ep)
		if err != nil {
			cancel()
			return fmt.Errorf("MCP server %s (SSE) endpoint 不合法", c.name)
		}
		resolved := base.ResolveReference(ref)
		// The endpoint event is server-controlled: it must stay on the
		// configured origin, otherwise configured headers (secrets)
		// would be POSTed to an attacker-chosen host.
		if !sameOrigin(c.cfg.URL, resolved.String()) {
			cancel()
			return fmt.Errorf("MCP server %s (SSE) endpoint 指向不同來源（%s），已拒絕", c.name, redactURLForDisplay(resolved.String()))
		}
		c.ssePost = resolved.String()
		return nil
	case <-ctx.Done():
		cancel()
		return fmt.Errorf("MCP server %s (SSE) 等待 endpoint 逾時", c.name)
	}
}

func (c *mcpClient) sseSend(ctx context.Context, req rpcRequest) error {
	data, _ := json.Marshal(req)
	hreq, err := http.NewRequestWithContext(ctx, "POST", c.ssePost, bytes.NewReader(data))
	if err != nil {
		return err
	}
	if err := c.httpHeaders(hreq); err != nil {
		return err
	}
	resp, err := c.httpClient.Do(hreq)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("MCP server %s (SSE) POST HTTP %d", c.name, resp.StatusCode)
	}
	return nil
}

func (c *mcpClient) sseRoundTrip(ctx context.Context, req rpcRequest) (json.RawMessage, error) {
	ch := make(chan *rpcResponse, 1)
	c.sseMu.Lock()
	c.sseWait[req.ID] = ch
	c.sseMu.Unlock()
	defer func() {
		c.sseMu.Lock()
		delete(c.sseWait, req.ID)
		c.sseMu.Unlock()
	}()
	if err := c.sseSend(ctx, req); err != nil {
		return nil, err
	}
	select {
	case r := <-ch:
		return rpcResult(r)
	case <-ctx.Done():
		return nil, fmt.Errorf("MCP server %s 回應逾時（%s）", c.name, c.cfg.timeout())
	}
}

// listTools starts the server if needed and returns its tools (cached).
func (c *mcpClient) listTools(ctx context.Context) ([]mcpTool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, c.cfg.timeout())
	defer cancel()
	if err := c.ensureStartedLocked(ctx); err != nil {
		return nil, err
	}
	var tools []mcpTool
	cursor := ""
	for {
		params := map[string]any{}
		if cursor != "" {
			params["cursor"] = cursor
		}
		raw, err := c.callLocked(ctx, "tools/list", params)
		if err != nil {
			c.lastErr = err.Error()
			return nil, err
		}
		var page struct {
			Tools      []mcpTool `json:"tools"`
			NextCursor string    `json:"nextCursor"`
		}
		if err := json.Unmarshal(raw, &page); err != nil {
			return nil, fmt.Errorf("MCP server %s tools/list 解析失敗: %w", c.name, err)
		}
		for _, t := range page.Tools {
			t.Server = c.name
			t.Destructive = mcpToolNeedsApproval(t)
			tools = append(tools, t)
		}
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	c.tools = tools
	c.lastErr = ""
	return tools, nil
}

func (c *mcpClient) callTool(ctx context.Context, tool string, args map[string]any) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, c.cfg.timeout())
	defer cancel()
	if err := c.ensureStartedLocked(ctx); err != nil {
		return nil, err
	}
	if args == nil {
		args = map[string]any{}
	}
	raw, err := c.callLocked(ctx, "tools/call", map[string]any{"name": tool, "arguments": args})
	if err != nil {
		c.lastErr = err.Error()
	}
	return raw, err
}

func (c *mcpClient) status() map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	return map[string]any{
		"running": c.started, "server_info": c.server,
		"tools": len(c.tools), "last_error": c.lastErr,
	}
}

// ---------- destructive heuristic + approval ----------
//
// Default-deny: a Bot call needs human approval unless the tool is
// positively read-only. Positive evidence is either (a) an exact
// read-verb first token with no destructive token anywhere in the name,
// or (b) readOnlyHint=true with no destructive token and no
// destructiveHint. Unknown verbs (echo, process, handle, sync, ...)
// gate. destructiveHint=true always gates, even for read-looking names.

var destructiveTokens = map[string]bool{
	"delete": true, "remove": true, "destroy": true, "drop": true,
	"truncate": true, "write": true, "exec": true, "execute": true,
	"run": true, "shell": true, "command": true, "create": true,
	"update": true, "edit": true, "modify": true, "send": true,
	"pay": true, "payment": true, "transfer": true, "move": true,
	"rename": true, "upload": true, "publish": true, "deploy": true,
	"kill": true, "stop": true, "restart": true, "set": true,
	"insert": true, "push": true, "merge": true, "approve": true,
	"add": true, "append": true, "clear": true, "purge": true,
	"wipe": true, "reset": true, "cancel": true, "revoke": true,
	"grant": true, "invite": true, "archive": true, "close": true,
	"post": true, "put": true, "patch": true, "import": true,
	"export": true, "download": true, "share": true, "assign": true,
	"submit": true, "apply": true, "install": true, "uninstall": true,
	"enable": true, "disable": true, "start": true, "trigger": true,
}

var readVerbTokens = map[string]bool{
	"get": true, "list": true, "read": true, "search": true,
	"fetch": true, "query": true, "describe": true, "show": true,
	"view": true, "check": true, "find": true, "count": true,
	"status": true, "health": true, "lookup": true, "inspect": true,
	"exists": true, "is": true, "has": true, "can": true,
}

// mcpNameTokens splits snake/kebab/dot names and camelCase humps:
// deleteFile -> [delete file], HTTPRequestDelete -> [http request delete].
func mcpNameTokens(name string) []string {
	var spaced strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextLower) {
				spaced.WriteRune(' ')
			}
		}
		spaced.WriteRune(r)
	}
	return strings.FieldsFunc(strings.ToLower(spaced.String()), func(r rune) bool {
		return r == '_' || r == '-' || r == '.' || r == '/' || r == ' ' || r == ':'
	})
}

func mcpToolNeedsApproval(t mcpTool) bool {
	if t.Annotations != nil && t.Annotations.DestructiveHint != nil && *t.Annotations.DestructiveHint {
		return true
	}
	toks := mcpNameTokens(t.Name)
	if len(toks) == 0 {
		return true
	}
	for _, tok := range toks {
		if destructiveTokens[tok] {
			return true
		}
	}
	if readVerbTokens[toks[0]] {
		return false
	}
	if t.Annotations != nil && t.Annotations.ReadOnlyHint != nil && *t.Annotations.ReadOnlyHint &&
		(t.Annotations.DestructiveHint == nil || !*t.Annotations.DestructiveHint) {
		return false
	}
	return true // unknown verb: default-deny
}

// mcpToolDestructive kept for name-only checks; same default-deny rule.
func mcpToolDestructive(name string) bool {
	return mcpToolNeedsApproval(mcpTool{Name: name})
}

// ---------- manager / pool ----------

type mcpManager struct {
	mu      sync.Mutex
	clients map[string]*mcpClient
}

func (a *app) mcpMgr() *mcpManager {
	a.mcpMu.Lock()
	defer a.mcpMu.Unlock()
	if a.mcp == nil {
		a.mcp = &mcpManager{clients: map[string]*mcpClient{}}
	}
	return a.mcp
}

func (a *app) stopMCPServers() {
	a.mcpMu.Lock()
	m := a.mcp
	a.mcpMu.Unlock()
	if m == nil {
		return
	}
	m.mu.Lock()
	clients := m.clients
	m.clients = map[string]*mcpClient{}
	m.mu.Unlock()
	for _, c := range clients {
		c.close()
	}
}

func (a *app) mcpClientFor(name string) (*mcpClient, *MCPServerConfig, error) {
	cfgFile, err := loadMCPConfig(a.store.Home)
	if err != nil {
		return nil, nil, err
	}
	cfg, ok := cfgFile.MCPServers[name]
	if !ok {
		return nil, nil, fmt.Errorf("找不到 MCP server %q（先用 herdingcats mcp add 新增，或在設定頁加入）", name)
	}
	if cfg.Disabled {
		return nil, cfg, fmt.Errorf("MCP server %s 已停用（herdingcats mcp enable %s 啟用）", name, name)
	}
	m := a.mcpMgr()
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.clients[name]; ok {
		// Config changed under a running client: restart with new config.
		old, _ := json.Marshal(c.cfg)
		newB, _ := json.Marshal(cfg)
		if string(old) == string(newB) {
			return c, cfg, nil
		}
		c.close()
	}
	c := newMCPClient(name, cfg)
	m.clients[name] = c
	return c, cfg, nil
}

// mcpBotAllowlist: effective allowlist for a bot. Web UI override file wins,
// else bot.yaml spec.mcp_tools, else nil = all tools.
func (a *app) mcpBotAllowlist(bot *Bot) []string {
	if bot == nil {
		return nil
	}
	if ov := a.loadMCPBotOverrides(); ov != nil {
		if list, ok := ov[bot.ID]; ok {
			return list
		}
	}
	return bot.MCPTools
}

func mcpBotOverridesPath(home string) string {
	return filepath.Join(home, "mcp-bot-tools.json")
}

func (a *app) loadMCPBotOverrides() map[string][]string {
	data, err := os.ReadFile(mcpBotOverridesPath(a.store.Home))
	if err != nil {
		return nil
	}
	var m map[string][]string
	if json.Unmarshal(data, &m) != nil {
		return nil
	}
	return m
}

func (a *app) saveMCPBotOverride(botID string, tools []string) error {
	m := a.loadMCPBotOverrides()
	if m == nil {
		m = map[string][]string{}
	}
	if tools == nil {
		delete(m, botID)
	} else {
		m[botID] = tools
	}
	data, _ := json.MarshalIndent(m, "", "  ")
	return os.WriteFile(mcpBotOverridesPath(a.store.Home), append(data, '\n'), 0o600)
}

// mcpAllowed: allowlist patterns "server/tool", "server/*", "tool", "*".
// Empty allowlist = everything allowed.
func mcpAllowed(allow []string, server, tool string) bool {
	if len(allow) == 0 {
		return true
	}
	for _, p := range allow {
		p = strings.TrimSpace(p)
		switch {
		case p == "*" || p == tool || p == server+"/"+tool || p == server+"/*":
			return true
		}
	}
	return false
}

// mcpPoolTools lists tools from all enabled servers, filtered for bot
// (nil bot = human view, everything). Per-server errors are reported, not
// fatal: one broken server must not hide the rest of the pool.
func (a *app) mcpPoolTools(ctx context.Context, bot *Bot) ([]mcpTool, map[string]string) {
	cfgFile, err := loadMCPConfig(a.store.Home)
	if err != nil {
		return nil, map[string]string{"config": err.Error()}
	}
	allow := a.mcpBotAllowlist(bot)
	names := make([]string, 0, len(cfgFile.MCPServers))
	for n := range cfgFile.MCPServers {
		if !cfgFile.MCPServers[n].Disabled {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	// tools/list is positively read-only and independent per server:
	// query servers in bounded parallel (v0.26), preserving the
	// sorted-server order in the merged result.
	type serverTools struct {
		tools []mcpTool
		err   string
	}
	results := make([]serverTools, len(names))
	idx := make([]int, len(names))
	for i := range idx {
		idx[i] = i
	}
	parallelBounded(idx, 4, func(i int) error {
		name := names[i]
		c, _, err := a.mcpClientFor(name)
		if err != nil {
			results[i].err = err.Error()
			return nil
		}
		tools, err := c.listTools(ctx)
		if err != nil {
			results[i].err = err.Error()
			return nil
		}
		results[i].tools = tools
		return nil
	})
	var out []mcpTool
	errs := map[string]string{}
	for i, name := range names {
		if results[i].err != "" {
			errs[name] = results[i].err
			continue
		}
		for _, t := range results[i].tools {
			if mcpAllowed(allow, name, t.Name) {
				out = append(out, t)
			}
		}
	}
	return out, errs
}

// mcpBatchCall is one entry of a batch MCP invocation.
type mcpBatchCall struct {
	Server     string         `json:"server"`
	Tool       string         `json:"tool"`
	Args       map[string]any `json:"args"`
	ApprovedID string         `json:"approved_id,omitempty"`
}

// mcpCallToolsBatch executes a batch of MCP calls. SAFETY RULE
// (v0.26): calls run in bounded parallel ONLY when every call is
// positively read-only (same default-deny classification as the
// approval gate, using server annotations when available). If any
// call is destructive/unknown, the whole batch runs sequentially
// through the normal approval gate — parallelism never bypasses or
// reorders gated work. Note the per-server client mutex still
// serializes calls to the same stdio server; parallelism wins
// across servers (and HTTP servers).
func (a *app) mcpCallToolsBatch(ctx context.Context, bot *Bot, human bool, calls []mcpBatchCall) ([]*mcpCallResult, bool, error) {
	if len(calls) == 0 {
		return nil, false, fmt.Errorf("batch 至少需要一個呼叫")
	}
	if len(calls) > 16 {
		return nil, false, fmt.Errorf("batch 最多 16 個呼叫")
	}
	allReadOnly := true
	for _, c := range calls {
		if a.mcpToolNeedsApprovalFor(ctx, c.Server, c.Tool) {
			allReadOnly = false
			break
		}
	}
	results := make([]*mcpCallResult, len(calls))
	errs := make([]error, len(calls))
	run := func(i int) error {
		results[i], errs[i] = a.mcpCallTool(ctx, bot, human, calls[i].Server, calls[i].Tool, calls[i].Args, calls[i].ApprovedID)
		return errs[i]
	}
	if allReadOnly && len(calls) > 1 {
		idx := make([]int, len(calls))
		for i := range idx {
			idx[i] = i
		}
		parallelBounded(idx, 4, run)
		return results, true, firstErr(errs)
	}
	for i := range calls {
		run(i)
	}
	return results, false, firstErr(errs)
}

func firstErr(errs []error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

// mcpToolNeedsApprovalFor classifies one tool with server annotations
// when the tool list is fetchable, else name-only default-deny.
func (a *app) mcpToolNeedsApprovalFor(ctx context.Context, server, tool string) bool {
	needs := mcpToolDestructive(tool)
	if c, _, err := a.mcpClientFor(server); err == nil {
		if tools, lerr := c.listTools(ctx); lerr == nil {
			for _, t := range tools {
				if t.Name == tool {
					return mcpToolNeedsApproval(t)
				}
			}
		}
	}
	return needs
}

type mcpCallResult struct {
	OK            bool            `json:"ok"`
	Server        string          `json:"server"`
	Tool          string          `json:"tool"`
	Result        json.RawMessage `json:"result,omitempty"`
	Text          string          `json:"text,omitempty"`
	NeedsApproval bool            `json:"needs_approval,omitempty"`
	InboxID       string          `json:"inbox_id,omitempty"`
	Message       string          `json:"message,omitempty"`
}

// mcpApprovalKey identifies one pending destructive call in the inbox.
// The full SourceKey is key + ":" + argsHash + ":" + expiryUnix + ":" +
// nonce, binding the approval to the exact arguments, single use, with
// an expiry. Approving one call never approves different arguments.
func mcpApprovalKey(botID, server, tool string) string {
	return "mcp:" + botID + ":" + server + "/" + tool
}

const mcpApprovalTTL = 30 * time.Minute

func mcpArgsHash(botID, server, tool string, args map[string]any) string {
	if args == nil {
		args = map[string]any{}
	}
	data, _ := json.Marshal(map[string]any{
		"bot": botID, "server": server, "tool": tool, "args": args,
	})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// redactArgsForApproval renders argument VALUES for the human approver
// with secrets masked: secret-named keys are fully redacted, other
// values pass through the share sanitizer + Redact.
func (a *app) redactArgsForApproval(args map[string]any) string {
	if len(args) == 0 {
		return "（無參數）"
	}
	san := a.shareSanitizer()
	var clean func(v any, key string) any
	clean = func(v any, key string) any {
		if key != "" && credKeyRe.MatchString(key) {
			return "[已移除]"
		}
		switch t := v.(type) {
		case string:
			return Redact(san.clean("mcp.args", t))
		case map[string]any:
			out := map[string]any{}
			for k, e := range t {
				out[k] = clean(e, k)
			}
			return out
		case []any:
			out := make([]any, len(t))
			for i, e := range t {
				out[i] = clean(e, "")
			}
			return out
		default:
			return v
		}
	}
	data, _ := json.MarshalIndent(clean(args, ""), "", "  ")
	return truncate(string(data), 800)
}

// mcpCallTool is the single gate every MCP invocation goes through:
// identity -> allowlist -> destructive approval (bot callers below
// autonomous trust) -> execute -> audit (server/tool/bot only, never
// argument values). Identity is explicit: either a validated Bot, or
// human=true from an internal CLI/web path. Omitting the bot is NOT
// treated as human (that let the Pi extension bypass approval).
func (a *app) mcpCallTool(ctx context.Context, bot *Bot, human bool, server, tool string, args map[string]any, approvedID string) (*mcpCallResult, error) {
	if bot == nil && !human {
		return nil, fmt.Errorf("MCP 呼叫必須指定 Bot 身分（--bot <id>）；省略 Bot 不會被當成人類。Extension/自動化路徑請帶 bot，人類操作請用 --human 明確宣告")
	}
	if bot != nil && human {
		return nil, fmt.Errorf("MCP 呼叫身分衝突：Bot 與 --human 只能選一個")
	}
	if bot != nil {
		// Server-side existence validation: the claimed bot must exist.
		if _, err := FindBot(a.store.Home, bot.ID); err != nil {
			return nil, fmt.Errorf("MCP 呼叫的 Bot 身分不合法：%w", err)
		}
	}
	if args == nil {
		args = map[string]any{}
	}
	if bot != nil && !mcpAllowed(a.mcpBotAllowlist(bot), server, tool) {
		return nil, fmt.Errorf("Bot %s 的 MCP 白名單不包含 %s/%s（在設定頁 MCP 區或 bot.yaml mcp_tools 調整）", bot.ID, server, tool)
	}
	c, _, err := a.mcpClientFor(server)
	if err != nil {
		return nil, err
	}
	if bot != nil && a.trustLevel(bot.ID) != "autonomous" {
		// Classify with the server's annotations when available. If the
		// tool list cannot be fetched, fall back to name-only
		// default-deny classification.
		needs := a.mcpToolNeedsApprovalFor(ctx, server, tool)
		if needs {
			if !a.mcpConsumeApproval(bot.ID, server, tool, args, approvedID) {
				id := a.mcpRequestApproval(bot, server, tool, args)
				return &mcpCallResult{
					OK: false, Server: server, Tool: tool,
					NeedsApproval: true, InboxID: id,
					Message: fmt.Sprintf("⚠️ %s/%s 需要人類核准（破壞性/未知工具預設把關），Bot %s 信任等級 %s。已送到「需要你」收件匣（%s），核准綁定這次的參數、30 分鐘內單次有效；核准後用 approved_id=%s 以相同參數重新呼叫。", server, tool, bot.ID, a.trustLevel(bot.ID), id, id),
				}, nil
			}
		}
	}
	raw, err := c.callTool(ctx, tool, args)
	botID := "human"
	if bot != nil {
		botID = bot.ID
	}
	if err != nil {
		a.store.Audit("mcp.call.error", fmt.Sprintf("bot=%s server=%s tool=%s", botID, server, tool))
		return nil, err
	}
	a.store.Audit("mcp.call", fmt.Sprintf("bot=%s server=%s tool=%s", botID, server, tool))
	return &mcpCallResult{OK: true, Server: server, Tool: tool, Result: raw, Text: mcpResultText(raw)}, nil
}

func mcpResultText(raw json.RawMessage) string {
	var r struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if json.Unmarshal(raw, &r) != nil {
		return string(raw)
	}
	var parts []string
	for _, c := range r.Content {
		if c.Type == "text" {
			parts = append(parts, c.Text)
		} else {
			parts = append(parts, "["+c.Type+" content]")
		}
	}
	if len(parts) == 0 {
		return string(raw)
	}
	return strings.Join(parts, "\n")
}

func (a *app) mcpRequestApproval(bot *Bot, server, tool string, args map[string]any) string {
	hash := mcpArgsHash(bot.ID, server, tool, args)
	a.mu.Lock()
	defer a.mu.Unlock()
	key := mcpApprovalKey(bot.ID, server, tool) + ":" + hash
	for _, it := range a.store.State.Inbox {
		if strings.HasPrefix(it.SourceKey, key+":") && it.Status == "open" {
			// Same exact call already pending; check it has not expired.
			if exp, ok := mcpApprovalExpiry(it.SourceKey); ok && time.Now().Unix() <= exp {
				return it.ID
			}
			it.Status = "expired"
		}
	}
	expiry := time.Now().Add(mcpApprovalTTL).Unix()
	fullKey := key + ":" + strconv.FormatInt(expiry, 10) + ":" +
		strconv.FormatInt(time.Now().UnixNano(), 36)
	it := &InboxItem{
		Kind: "approval", BotID: bot.ID, SourceKey: fullKey,
		Title: fmt.Sprintf("🔌 MCP 核准：%s 想呼叫 %s/%s", bot.Name, server, tool),
		Body: fmt.Sprintf("Bot %s（信任 %s）想呼叫 MCP 工具 %s/%s。\n參數（機密已遮罩）：\n%s\n核准綁定以上參數、30 分鐘內單次有效；參數不同或逾時需重新核准。拒絕則不會執行。",
			bot.ID, a.trustLevel(bot.ID), server, tool, a.redactArgsForApproval(args)),
	}
	a.addInboxItem(it)
	a.store.Save()
	return it.ID
}

func mcpApprovalExpiry(sourceKey string) (int64, bool) {
	parts := strings.Split(sourceKey, ":")
	// mcp:<bot>:<server>/<tool>:<hash>:<expiry>:<nonce>
	if len(parts) < 6 {
		return 0, false
	}
	exp, err := strconv.ParseInt(parts[len(parts)-2], 10, 64)
	return exp, err == nil
}

// mcpConsumeApproval verifies and consumes (single-use) an approved
// inbox item bound to these exact arguments. Expired approvals are
// marked expired and refused.
func (a *app) mcpConsumeApproval(botID, server, tool string, args map[string]any, approvedID string) bool {
	if approvedID == "" {
		return false
	}
	hash := mcpArgsHash(botID, server, tool, args)
	wantPrefix := mcpApprovalKey(botID, server, tool) + ":" + hash + ":"
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, it := range a.store.State.Inbox {
		if it.ID != approvedID {
			continue
		}
		if it.Status != "approved" || !strings.HasPrefix(it.SourceKey, wantPrefix) {
			return false
		}
		if exp, ok := mcpApprovalExpiry(it.SourceKey); !ok || time.Now().Unix() > exp {
			it.Status = "expired"
			a.store.Save()
			return false
		}
		it.Status = "consumed"
		it.Answer = "MCP approval consumed (single-use)"
		a.store.Save()
		return true
	}
	return false
}

// mcpPromptHint tells a Bot which MCP servers exist and how to call them
// (via the Pi extension bridge tools). Empty when nothing is configured.
func (a *app) mcpPromptHint(bot *Bot) string {
	cfgFile, err := loadMCPConfig(a.store.Home)
	if err != nil || len(cfgFile.MCPServers) == 0 {
		return ""
	}
	var names []string
	for n, c := range cfgFile.MCPServers {
		if !c.Disabled {
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return fmt.Sprintf("## MCP 工具\n你可以使用 MCP server（%s）的工具。先用 mcp_list 工具（參數 bot=%q）看你能用的工具清單，再用 mcp_call（參數 bot=%q, server, tool, args）呼叫。看起來會改變外部狀態的工具（刪除/寫入/執行等）需要人類核准：若回傳 needs_approval，請告訴使用者去「需要你」核准，核准後帶 approved_id 重新呼叫，不要繞過。\n\n",
		strings.Join(names, ", "), bot.ID, bot.ID)
}

// ---------- CLI ----------

func (a *app) cmdMCP(args []string) error {
	pos, flags := parseArgs(args)
	if len(pos) == 0 {
		return usageErr("mcp list|add <name>|remove <name>|enable <name>|disable <name>|test <name>|tools [server]|call <server> <tool>")
	}
	ctx := context.Background()
	switch pos[0] {
	case "list":
		cfgFile, err := loadMCPConfig(a.store.Home)
		if err != nil {
			return err
		}
		names := sortedKeys(cfgFile.MCPServers)
		if a.json {
			rows := []map[string]any{}
			for _, n := range names {
				c := cfgFile.MCPServers[n]
				row := map[string]any{"name": n, "transport": c.transport(), "disabled": c.Disabled, "config": redactedMCPConfig(c)}
				if mgr := a.mcpMgr(); mgr != nil {
					mgr.mu.Lock()
					if cl, ok := mgr.clients[n]; ok {
						row["status"] = cl.status()
					}
					mgr.mu.Unlock()
				}
				rows = append(rows, row)
			}
			a.printJSON(rows)
			return nil
		}
		if len(names) == 0 {
			a.printf("還沒有 MCP server。新增：herdingcats mcp add <name> --command npx --args-json '[\"-y\",\"@modelcontextprotocol/server-filesystem\",\".\"]'，或到設定頁 MCP 區加入。")
			return nil
		}
		for _, n := range names {
			c := cfgFile.MCPServers[n]
			state := "啟用"
			if c.Disabled {
				state = "停用"
			}
			red := redactedMCPConfig(c)
			target := red.Command + " " + strings.Join(red.Args, " ")
			if c.URL != "" {
				target = red.URL
			}
			a.printf("🔌 %s [%s/%s] %s", n, c.transport(), state, strings.TrimSpace(target))
		}
		return nil
	case "add":
		if len(pos) < 2 {
			return usageErr("mcp add <name> --command <cmd> [--args-json '[...]'] [--env-json '{\"K\":\"$VAR\"}'] | --url <url> [--type http|sse] [--headers-json '{...}']")
		}
		name := pos[1]
		cfg := &MCPServerConfig{
			Command: flags["command"], URL: flags["url"], Type: flags["type"],
		}
		if v := flags["args-json"]; v != "" {
			if err := json.Unmarshal([]byte(v), &cfg.Args); err != nil {
				return fmt.Errorf("--args-json 不是 JSON 陣列: %w", err)
			}
		} else if v := flags["args"]; v != "" {
			cfg.Args = strings.Split(v, ",")
		}
		if v := flags["env-json"]; v != "" {
			if err := json.Unmarshal([]byte(v), &cfg.Env); err != nil {
				return fmt.Errorf("--env-json 不是 JSON 物件: %w", err)
			}
		}
		if v := flags["headers-json"]; v != "" {
			if err := json.Unmarshal([]byte(v), &cfg.Headers); err != nil {
				return fmt.Errorf("--headers-json 不是 JSON 物件: %w", err)
			}
		}
		if v := flags["timeout"]; v != "" {
			cfg.TimeoutSec, _ = strconv.Atoi(v)
		}
		if err := cfg.validate(name); err != nil {
			return err
		}
		cfgFile, err := loadMCPConfig(a.store.Home)
		if err != nil {
			return err
		}
		cfgFile.MCPServers[name] = cfg
		if err := saveMCPConfig(a.store.Home, cfgFile); err != nil {
			return err
		}
		a.stopMCPServer(name)
		a.store.Audit("mcp.add", name)
		a.printf("✅ 已加入 MCP server %s（%s）。測試：herdingcats mcp test %s", name, cfg.transport(), name)
		return nil
	case "remove", "enable", "disable":
		if len(pos) < 2 {
			return usageErr("mcp %s <name>", pos[0])
		}
		name := pos[1]
		cfgFile, err := loadMCPConfig(a.store.Home)
		if err != nil {
			return err
		}
		cfg, ok := cfgFile.MCPServers[name]
		if !ok {
			return fmt.Errorf("找不到 MCP server %q", name)
		}
		switch pos[0] {
		case "remove":
			delete(cfgFile.MCPServers, name)
		case "enable":
			cfg.Disabled = false
		case "disable":
			cfg.Disabled = true
		}
		if err := saveMCPConfig(a.store.Home, cfgFile); err != nil {
			return err
		}
		a.stopMCPServer(name)
		a.store.Audit("mcp."+pos[0], name)
		a.printf("✅ MCP server %s 已%s", name, map[string]string{"remove": "移除", "enable": "啟用", "disable": "停用"}[pos[0]])
		return nil
	case "test":
		if len(pos) < 2 {
			return usageErr("mcp test <name>")
		}
		c, _, err := a.mcpClientFor(pos[1])
		if err != nil {
			return err
		}
		tools, err := c.listTools(ctx)
		if err != nil {
			if a.json {
				a.printJSON(map[string]any{"ok": false, "server": pos[1], "error": err.Error()})
				return nil
			}
			return err
		}
		if a.json {
			a.printJSON(map[string]any{"ok": true, "server": pos[1], "server_info": c.server, "tools": tools})
			return nil
		}
		a.printf("✅ MCP server %s 連線正常（%s），%d 個工具：", pos[1], c.server, len(tools))
		for _, t := range tools {
			a.printf("  - %s%s %s", t.Name, map[bool]string{true: " ⚠️需核准", false: ""}[t.Destructive], t.Description)
		}
		return nil
	case "tools":
		var bot *Bot
		if flags["bot"] != "" && flags["human"] == "true" {
			return usageErr("mcp tools --bot <id> 與 --human 只能選一個")
		}
		if flags["bot"] == "" && flags["human"] != "true" {
			return usageErr("mcp tools 需要身分：--bot <id>（Bot 視角）或 --human（人類明確宣告）；省略 Bot 不會被當成人類")
		}
		if flags["bot"] != "" {
			b, err := FindBot(a.store.Home, flags["bot"])
			if err != nil {
				return err
			}
			bot = b
		}
		var tools []mcpTool
		var errs map[string]string
		if len(pos) > 1 {
			c, _, err := a.mcpClientFor(pos[1])
			if err != nil {
				return err
			}
			all, err := c.listTools(ctx)
			if err != nil {
				return err
			}
			allow := a.mcpBotAllowlist(bot)
			for _, t := range all {
				if mcpAllowed(allow, pos[1], t.Name) {
					tools = append(tools, t)
				}
			}
		} else {
			tools, errs = a.mcpPoolTools(ctx, bot)
		}
		if a.json {
			a.printJSON(map[string]any{"tools": tools, "errors": errs})
			return nil
		}
		if len(tools) == 0 {
			a.printf("目前沒有可用的 MCP 工具（先 mcp add 加入 server，再 mcp test 確認）。")
		}
		for _, t := range tools {
			a.printf("🔌 %s/%s%s %s", t.Server, t.Name, map[bool]string{true: " ⚠️需核准", false: ""}[t.Destructive], t.Description)
		}
		for n, e := range errs {
			a.printf("⚠️ %s: %s", n, e)
		}
		return nil
	case "call":
		if len(pos) < 3 {
			return usageErr("mcp call <server> <tool> (--bot <id>|--human) [--args-json '{...}'] [--approved <inbox-id>]")
		}
		if flags["bot"] != "" && flags["human"] == "true" {
			return usageErr("mcp call --bot <id> 與 --human 只能選一個")
		}
		if flags["bot"] == "" && flags["human"] != "true" {
			return usageErr("mcp call 需要身分：--bot <id>（Extension/Bot 路徑必填）或 --human（人類在終端機明確宣告）；省略 Bot 不會被當成人類")
		}
		var bot *Bot
		if flags["bot"] != "" {
			b, err := FindBot(a.store.Home, flags["bot"])
			if err != nil {
				return err
			}
			bot = b
		}
		callArgs := map[string]any{}
		if v := flags["args-json"]; v != "" {
			if err := json.Unmarshal([]byte(v), &callArgs); err != nil {
				return fmt.Errorf("--args-json 不是 JSON 物件: %w", err)
			}
		}
		res, err := a.mcpCallTool(ctx, bot, flags["human"] == "true", pos[1], pos[2], callArgs, flags["approved"])
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(res)
			return nil
		}
		if res.NeedsApproval {
			a.printf("%s", res.Message)
			return nil
		}
		a.printf("%s", res.Text)
		return nil
	}
	return usageErr("mcp list|add|remove|enable|disable|test|tools|call")
}

func (a *app) stopMCPServer(name string) {
	m := a.mcpMgr()
	m.mu.Lock()
	c, ok := m.clients[name]
	if ok {
		delete(m.clients, name)
	}
	m.mu.Unlock()
	if ok {
		c.close()
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ---------- Web API (own locking; never hold a.mu during MCP I/O) ----------

func (ws *webServer) mcpAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	ctx := r.Context()
	switch {
	case path == "mcp" && r.Method == "GET":
		cfgFile, err := loadMCPConfig(a.store.Home)
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		rows := []map[string]any{}
		for _, n := range sortedKeys(cfgFile.MCPServers) {
			c := cfgFile.MCPServers[n]
			row := map[string]any{"name": n, "transport": c.transport(), "disabled": c.Disabled, "config": redactedMCPConfig(c)}
			mgr := a.mcpMgr()
			mgr.mu.Lock()
			if cl, ok := mgr.clients[n]; ok {
				row["status"] = cl.status()
				cl.mu.Lock()
				row["tools"] = cl.tools
				cl.mu.Unlock()
			}
			mgr.mu.Unlock()
			rows = append(rows, row)
		}
		bots, _ := LoadBots(a.store.Home)
		botRows := []map[string]any{}
		for _, b := range bots {
			botRows = append(botRows, map[string]any{
				"id": b.ID, "name": b.Name, "emoji": botEmojiFor(b),
				"allowlist": a.mcpBotAllowlist(b), "trust": a.trustLevel(b.ID),
			})
		}
		writeJSON(w, 200, map[string]any{"servers": rows, "bots": botRows})
	case path == "mcp/servers" && r.Method == "POST":
		var body struct {
			Name   string           `json:"name"`
			Config *MCPServerConfig `json:"config"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body) != nil || body.Config == nil {
			writeJSON(w, 400, map[string]any{"error": "需要 name 與 config"})
			return
		}
		if err := body.Config.validate(body.Name); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		// Preserve masked secrets on edit: ••• means "keep existing value".
		cfgFile, err := loadMCPConfig(a.store.Home)
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		if old, ok := cfgFile.MCPServers[body.Name]; ok {
			for k, v := range body.Config.Env {
				if v == "•••" {
					body.Config.Env[k] = old.Env[k]
				}
			}
			for k, v := range body.Config.Headers {
				if v == "•••" {
					body.Config.Headers[k] = old.Headers[k]
				}
			}
		}
		cfgFile.MCPServers[body.Name] = body.Config
		if err := saveMCPConfig(a.store.Home, cfgFile); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		a.stopMCPServer(body.Name)
		a.store.Audit("mcp.add.web", body.Name)
		writeJSON(w, 200, map[string]any{"ok": true, "name": body.Name})
	case strings.HasPrefix(path, "mcp/servers/") && r.Method == "POST":
		rest := strings.TrimPrefix(path, "mcp/servers/")
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) != 2 {
			writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
			return
		}
		name, action := parts[0], parts[1]
		switch action {
		case "test":
			c, _, err := a.mcpClientFor(name)
			if err != nil {
				writeJSON(w, 200, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			tools, err := c.listTools(ctx)
			if err != nil {
				writeJSON(w, 200, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "server_info": c.server, "tools": tools})
		case "enable", "disable", "delete":
			cfgFile, err := loadMCPConfig(a.store.Home)
			if err != nil {
				writeJSON(w, 500, map[string]any{"error": err.Error()})
				return
			}
			cfg, ok := cfgFile.MCPServers[name]
			if !ok {
				writeJSON(w, 404, map[string]any{"error": "找不到 MCP server " + name})
				return
			}
			switch action {
			case "enable":
				cfg.Disabled = false
			case "disable":
				cfg.Disabled = true
			case "delete":
				delete(cfgFile.MCPServers, name)
			}
			if err := saveMCPConfig(a.store.Home, cfgFile); err != nil {
				writeJSON(w, 500, map[string]any{"error": err.Error()})
				return
			}
			a.stopMCPServer(name)
			a.store.Audit("mcp."+action+".web", name)
			writeJSON(w, 200, map[string]any{"ok": true})
		default:
			writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
		}
	case path == "mcp/tools" && r.Method == "GET":
		var bot *Bot
		if r.URL.Query().Get("bot") == "" && r.URL.Query().Get("human") != "true" {
			writeJSON(w, 400, map[string]any{"error": "需要身分：bot=<id> 或 human=true（省略 Bot 不會被當成人類）"})
			return
		}
		if id := r.URL.Query().Get("bot"); id != "" {
			b, err := FindBot(a.store.Home, id)
			if err != nil {
				writeJSON(w, 400, map[string]any{"error": err.Error()})
				return
			}
			bot = b
		}
		tools, errs := a.mcpPoolTools(ctx, bot)
		writeJSON(w, 200, map[string]any{"tools": tools, "errors": errs})
	case path == "mcp/call" && r.Method == "POST":
		var body struct {
			Server     string         `json:"server"`
			Tool       string         `json:"tool"`
			Args       map[string]any `json:"args"`
			Bot        string         `json:"bot"`
			Human      bool           `json:"human"`
			ApprovedID string         `json:"approved_id"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body) != nil || body.Server == "" || body.Tool == "" {
			writeJSON(w, 400, map[string]any{"error": "需要 server 與 tool"})
			return
		}
		if body.Bot == "" && !body.Human {
			writeJSON(w, 400, map[string]any{"error": "需要身分：bot=<id> 或 human=true（省略 Bot 不會被當成人類）"})
			return
		}
		if body.Bot != "" && body.Human {
			writeJSON(w, 400, map[string]any{"error": "bot 與 human 只能選一個"})
			return
		}
		var bot *Bot
		if body.Bot != "" {
			b, err := FindBot(a.store.Home, body.Bot)
			if err != nil {
				writeJSON(w, 400, map[string]any{"error": err.Error()})
				return
			}
			bot = b
		}
		res, err := a.mcpCallTool(ctx, bot, body.Human, body.Server, body.Tool, body.Args, body.ApprovedID)
		if err != nil {
			writeJSON(w, 200, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	case path == "mcp/call-batch" && r.Method == "POST":
		var body struct {
			Calls []mcpBatchCall `json:"calls"`
			Bot   string         `json:"bot"`
			Human bool           `json:"human"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body) != nil || len(body.Calls) == 0 {
			writeJSON(w, 400, map[string]any{"error": "需要 calls 陣列"})
			return
		}
		if body.Bot == "" && !body.Human {
			writeJSON(w, 400, map[string]any{"error": "需要身分：bot=<id> 或 human=true（省略 Bot 不會被當成人類）"})
			return
		}
		if body.Bot != "" && body.Human {
			writeJSON(w, 400, map[string]any{"error": "bot 與 human 只能選一個"})
			return
		}
		var bot *Bot
		if body.Bot != "" {
			b, err := FindBot(a.store.Home, body.Bot)
			if err != nil {
				writeJSON(w, 400, map[string]any{"error": err.Error()})
				return
			}
			bot = b
		}
		results, parallel, err := a.mcpCallToolsBatch(ctx, bot, body.Human, body.Calls)
		resp := map[string]any{"results": results, "parallel": parallel}
		if err != nil {
			resp["error"] = err.Error()
		}
		writeJSON(w, 200, resp)
	case path == "mcp/bot-tools" && r.Method == "POST":
		var body struct {
			Bot   string   `json:"bot"`
			Tools []string `json:"tools"` // null = clear override (all tools)
		}
		if json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body) != nil || body.Bot == "" {
			writeJSON(w, 400, map[string]any{"error": "需要 bot"})
			return
		}
		if _, err := FindBot(a.store.Home, body.Bot); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		if err := a.saveMCPBotOverride(body.Bot, body.Tools); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		a.store.Audit("mcp.bot_tools.web", body.Bot)
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
	}
}
