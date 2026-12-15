package core

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// H4: toast is textContent-only; colors validated; attribute ids escaped.
func TestWebUIToastXSSHardening(t *testing.T) {
	for _, want := range []string{
		"t.textContent=String(text",
		"b.textContent=actionLabel",
		"function safeColor(c,fb)",
		"esc(m)+'\">'",
		"esc(b.ID)",
		"safeColor(b.color",
		"getRandomValues",
		"e.source!==window.parent",
		"/^[0-9a-f]{32}$/",
		"modEnabledCache[name]===false",
		"needs_private_confirm",
	} {
		if !strings.Contains(webHTML, want) {
			t.Errorf("webHTML missing hardening %q", want)
		}
	}
	toastStart := strings.Index(webHTML, "function toast(")
	toastEnd := strings.Index(webHTML[toastStart:], "function closeModal")
	if strings.Contains(webHTML[toastStart:toastStart+toastEnd], "innerHTML") {
		t.Fatal("toast still assigns innerHTML")
	}
}

// H1: classification default-deny + hints + camelCase.
func TestMCPToolClassification(t *testing.T) {
	tr, fa := true, false
	cases := []struct {
		name string
		ann  *mcpToolAnnotations
		want bool // needs approval
	}{
		{"get_file", nil, false},
		{"list_things", nil, false},
		{"search_docs", nil, false},
		{"read_file", nil, false},
		{"echo_text", nil, true}, // unknown verb: default-deny
		{"echo_text", &mcpToolAnnotations{ReadOnlyHint: &tr}, false},
		{"get_delete_status", nil, true}, // destructive token anywhere
		{"deleteFile", nil, true},        // camelCase split
		{"getFile", nil, false},
		{"HTTPRequestDelete", nil, true},
		{"fetch_data", &mcpToolAnnotations{DestructiveHint: &tr}, true},
		{"delete_file", &mcpToolAnnotations{ReadOnlyHint: &tr}, true},
		{"frobnicate", &mcpToolAnnotations{ReadOnlyHint: &fa}, true},
		{"run_query", nil, true},
		{"get", nil, false},
	}
	for _, c := range cases {
		if got := mcpToolNeedsApproval(mcpTool{Name: c.name, Annotations: c.ann}); got != c.want {
			t.Errorf("mcpToolNeedsApproval(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}

// H1: identity required; approval bound to args, single-use, expiring,
// redacted values shown.
func TestMCPIdentityAndApprovalBinding(t *testing.T) {
	a, _ := testApp(t)
	writeFakeMCP(t, a)
	ctx := context.Background()
	if _, err := a.mcpCallTool(ctx, nil, false, "fake", "echo_text", nil, ""); err == nil {
		t.Fatal("omitted bot must not mean human")
	}
	if _, err := a.mcpCallTool(ctx, &Bot{ID: "ghost-bot"}, false, "fake", "echo_text", nil, ""); err == nil {
		t.Fatal("nonexistent bot accepted")
	}
	bot, _ := FindBot(a.store.Home, "assistant")
	if _, err := a.mcpCallTool(ctx, bot, true, "fake", "echo_text", nil, ""); err == nil {
		t.Fatal("bot+human both set accepted")
	}
	args := map[string]any{"path": "/tmp/x", "api_key": "sk-live-secret-value"}
	res, err := a.mcpCallTool(ctx, bot, false, "fake", "delete_file", args, "")
	if err != nil || !res.NeedsApproval {
		t.Fatalf("want approval: %+v %v", res, err)
	}
	var item *InboxItem
	for _, it := range a.store.State.Inbox {
		if it.ID == res.InboxID {
			item = it
		}
	}
	if item == nil || !strings.Contains(item.Body, "/tmp/x") ||
		strings.Contains(item.Body, "sk-live-secret-value") {
		t.Fatalf("approval body must show redacted values: %+v", item)
	}
	item.Status = "approved"
	a.store.Save()
	// Different args than approved: not executed (new approval needed).
	diff, err := a.mcpCallTool(ctx, bot, false, "fake", "delete_file",
		map[string]any{"path": "/etc/passwd"}, res.InboxID)
	if err != nil || diff.OK || !diff.NeedsApproval {
		t.Fatalf("approval reused for different args: %+v %v", diff, err)
	}
	// Exact args: executes once.
	okRes, err := a.mcpCallTool(ctx, bot, false, "fake", "delete_file", args, res.InboxID)
	if err != nil || !okRes.OK {
		t.Fatalf("approved exact call: %+v %v", okRes, err)
	}
	// Single-use: second use blocked again.
	again, _ := a.mcpCallTool(ctx, bot, false, "fake", "delete_file", args, res.InboxID)
	if again.OK || !again.NeedsApproval {
		t.Fatalf("approval not single-use: %+v", again)
	}
	// Expiry: forge an expired approval.
	hash := mcpArgsHash(bot.ID, "fake", "delete_file", args)
	expired := &InboxItem{ID: "inbox-expired", Kind: "mcp-approval", Status: "approved",
		SourceKey: fmt.Sprintf("mcp:%s:fake/delete_file:%s:%d:nonce", bot.ID, hash, time.Now().Add(-time.Minute).Unix())}
	a.store.State.Inbox = append(a.store.State.Inbox, expired)
	a.store.Save()
	expRes, err := a.mcpCallTool(ctx, bot, false, "fake", "delete_file", args, "inbox-expired")
	if err != nil || expRes.OK || !expRes.NeedsApproval {
		t.Fatalf("expired approval accepted: %+v %v", expRes, err)
	}
	if expired.Status != "expired" {
		t.Fatalf("expired approval not marked: %s", expired.Status)
	}
}

// H2: bot export allowlist only; no memory/credentials/scripts.
func TestBotExportAllowlistNoSecrets(t *testing.T) {
	a, _ := testApp(t)
	bot, _ := FindBot(a.store.Home, "assistant")
	os.MkdirAll(filepath.Join(bot.Dir, "memory"), 0o700)
	os.WriteFile(filepath.Join(bot.Dir, "memory", "MEMORY.md"), []byte("private memory fact"), 0o600)
	os.WriteFile(filepath.Join(bot.Dir, "credentials.txt"), []byte("password=hunter2"), 0o600)
	os.WriteFile(filepath.Join(bot.Dir, "evil.sh"), []byte("rm -rf /"), 0o600)
	out := filepath.Join(t.TempDir(), "exported")
	if err := a.cmdBot([]string{"export", "assistant", out}); err != nil {
		t.Fatal(err)
	}
	var entries []os.DirEntry
	filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			entries = append(entries, d)
		}
		return nil
	})
	if len(entries) == 0 {
		t.Fatal("export produced no files")
	}
	for _, e := range entries {
		allowed := false
		for _, n := range botAllowlistFiles {
			allowed = allowed || n == e.Name()
		}
		if !allowed {
			t.Fatalf("export leaked non-allowlist file %s", e.Name())
		}
		data, _ := os.ReadFile(filepath.Join(out, "assistant", e.Name()))
		if strings.Contains(string(data), "private memory") || strings.Contains(string(data), "hunter2") {
			t.Fatalf("export leaked secret in %s", e.Name())
		}
	}
	// Import-pack skips memory/credentials/scripts too.
	packDir := t.TempDir()
	os.MkdirAll(filepath.Join(packDir, "bots", "newbot", "memory"), 0o700)
	os.WriteFile(filepath.Join(packDir, "bots", "newbot", "bot.yaml"),
		[]byte("apiVersion: herdingcats/v1\nkind: Bot\nmetadata:\n  id: newbot\n  name: New\nspec:\n  role: helper\n"), 0o600)
	os.WriteFile(filepath.Join(packDir, "bots", "newbot", "memory", "MEMORY.md"), []byte("smuggled"), 0o600)
	os.WriteFile(filepath.Join(packDir, "bots", "newbot", "credentials.txt"), []byte("password=x"), 0o600)
	b, _ := testApp(t)
	if err := b.cmdImportPack([]string{packDir}); err != nil {
		t.Fatal(err)
	}
	nb, err := FindBot(b.store.Home, "newbot")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(nb.Dir, "credentials.txt")); err == nil {
		t.Fatal("import-pack imported credentials")
	}
	if mem := strings.Join(readBotMemories(nb), " "); strings.Contains(mem, "smuggled") {
		t.Fatal("import-pack imported memory")
	}
}

// H3/M3: restore validation, YAML injection, color/permission validation.
func TestRestoreAndShareYAMLHardening(t *testing.T) {
	a, _ := testApp(t)
	if _, err := a.restoreBotBackup("../etc"); err == nil {
		t.Fatal("traversal restore accepted")
	}
	if _, err := a.restoreGroupBackup("../../x"); err == nil {
		t.Fatal("traversal group restore accepted")
	}
	// Symlink backup source is never restored.
	bot, _ := FindBot(a.store.Home, "assistant")
	_ = bot
	backupRoot := filepath.Join(a.store.Home, ".backups", "assistant")
	os.MkdirAll(backupRoot, 0o700)
	os.Symlink("/etc", filepath.Join(backupRoot, "20990101-000000.000"))
	if _, err := a.restoreBotBackup("assistant"); err == nil {
		t.Fatal("symlink backup restored")
	}
	// YAML injection stays a scalar; invalid color/perm keys dropped.
	sb := SharedBot{ID: "inj", Name: "x\"\nkind: Group\n#", Role: "r",
		Color: "red;}</style><script>", Permissions: map[string]string{
			"read_files": "allow", "api_key": "sk-x", "bad key!": "allow"}}
	dir := t.TempDir()
	if err := writeSharedBot(dir, sb, "inj", nil); err == nil {
		t.Fatal("invalid color accepted by writeSharedBot")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatal("validate-before-write left files behind")
	}
	sb.Color = sanitizeCSSColor(sb.Color, "")
	// Credential-like / non-identifier permission keys are likewise
	// rejected at write time (export/import pipelines drop them).
	if err := writeSharedBot(dir, sb, "inj", nil); err == nil {
		t.Fatal("credential permission key accepted")
	}
	delete(sb.Permissions, "api_key")
	delete(sb.Permissions, "bad key!")
	if err := writeSharedBot(dir, sb, "inj", nil); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "bot.yaml"))
	parsed, err := ParseBotYAML(raw, dir)
	if err != nil {
		t.Fatalf("generated YAML does not parse: %v\n%s", err, raw)
	}
	if strings.Contains(string(raw), "<script>") || strings.Contains(string(raw), "sk-x") ||
		strings.Contains(string(raw), "bad key") {
		t.Fatalf("unsafe values in shared YAML:\n%s", raw)
	}
	if parsed.Color != "" {
		t.Fatalf("invalid color kept: %q", parsed.Color)
	}
}

// M1: gallery export name validation.
func TestGalleryExportNameValidation(t *testing.T) {
	a, _ := testApp(t)
	for _, name := range []string{"../etc", "a/b", "..", "-bad", "UPPER", ""} {
		if _, err := a.exportPack("mod", name); err == nil {
			t.Errorf("exportPack mod %q accepted", name)
		}
		if _, err := a.exportPack("layout", name); err == nil {
			t.Errorf("exportPack layout %q accepted", name)
		}
	}
	if _, err := a.exportPack("theme", "../../x"); err == nil {
		t.Fatal("theme traversal accepted")
	}
}

// H5: SSRF policy with injected DNS.
func TestSSRFPolicy(t *testing.T) {
	lookup := func(host string) func(context.Context, string) ([]net.IP, error) {
		return func(context.Context, string) ([]net.IP, error) {
			return []net.IP{net.ParseIP(host)}, nil
		}
	}
	ctx := context.Background()
	for _, ip := range []string{"127.0.0.1", "10.0.0.5", "192.168.1.1", "169.254.169.254",
		"172.16.0.1", "::1", "fe80::1", "100.64.0.1", "0.0.0.0"} {
		p := &ssrfPolicy{lookup: lookup(ip)}
		if err := p.checkURL(ctx, "https://example.com/pack.json"); err == nil {
			t.Errorf("SSRF allowed %s", ip)
		}
	}
	// Public allowed.
	p := &ssrfPolicy{lookup: lookup("93.184.216.34")}
	if err := p.checkURL(ctx, "https://example.com/pack.json"); err != nil {
		t.Fatalf("public blocked: %v", err)
	}
	// Private needs BOTH allowlist and confirmation.
	p = &ssrfPolicy{lookup: lookup("10.0.0.5"), allowPrivate: map[string]bool{"gitlab.corp": true}}
	if err := p.checkURL(ctx, "https://gitlab.corp/pack.json"); err == nil {
		t.Fatal("private allowed without confirmation")
	}
	p.confirmed = true
	if err := p.checkURL(ctx, "https://gitlab.corp/pack.json"); err != nil {
		t.Fatalf("confirmed+allowlisted private blocked: %v", err)
	}
	if err := p.checkURL(ctx, "https://other.corp/pack.json"); err == nil {
		t.Fatal("private allowed for non-allowlisted host")
	}
	// Metadata never allowed, even confirmed+allowlisted.
	p = &ssrfPolicy{lookup: lookup("169.254.169.254"), confirmed: true,
		allowPrivate: map[string]bool{"metadata.corp": true}}
	if err := p.checkURL(ctx, "https://metadata.corp/"); err == nil {
		t.Fatal("metadata endpoint allowed")
	}
	// Redirect to private re-validated.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://127.0.0.1:9/secret", http.StatusFound)
	}))
	defer srv.Close()
	// srv itself is loopback: allowlist+confirm it, redirect target differs.
	host := strings.TrimPrefix(srv.URL, "http://")
	p = &ssrfPolicy{confirmed: true, allowPrivate: map[string]bool{strings.Split(host, ":")[0]: true}}
	resp, err := p.httpClient(5 * time.Second).Get(srv.URL)
	if err == nil {
		resp.Body.Close()
		t.Fatal("redirect to loopback not blocked")
	}
}

// H6: stored key only for same host.
func TestSetupStoredKeySameHostOnly(t *testing.T) {
	a, _ := testApp(t)
	piDir := t.TempDir()
	t.Setenv("PI_CODING_AGENT_DIR", piDir)
	t.Setenv("LITELLM_API_KEY", "")
	os.WriteFile(filepath.Join(piDir, "models.json"), []byte(
		`{"providers":{"litellm":{"baseUrl":"https://litellm.corp.example/v1","apiKey":"sk-stored"}}}`), 0o600)
	if got := a.resolveSetupKey("", "https://litellm.corp.example"); got != "sk-stored" {
		t.Fatalf("same-host stored key not reused: %q", got)
	}
	if got := a.resolveSetupKey("", "https://evil.example"); got != "" {
		t.Fatalf("stored key leaked to other host: %q", got)
	}
	if got := a.resolveSetupKey("", "http://litellm.corp.example"); got != "" {
		t.Fatalf("stored key leaked on scheme downgrade: %q", got)
	}
	if got := a.resolveSetupKey("sk-provided", "https://evil.example"); got != "sk-provided" {
		t.Fatal("explicitly provided key should be usable")
	}
	// Saving a new host without a key must not preserve the old key.
	if err := a.saveLiteLLM(&LiteLLMConfig{BaseURL: "https://other.corp.example", Model: "m"}, ""); err == nil {
		t.Fatal("saveLiteLLM preserved stored key for different host")
	}
}

// M2: mod cannot approve own triggered work; rate limit; disabled mod;
// read permissions warn.
func TestModSecurity(t *testing.T) {
	a, _ := testApp(t)
	ws := &webServer{app: a, token: "test-token"}
	// Install a mod with approve + chat permissions.
	dir := filepath.Join(modsDir(a.store.Home), "secmod")
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "mod.json"), []byte(
		`{"name":"secmod","version":"1","permissions":["action:approve","action:chat","read:inbox"]}`), 0o600)
	os.WriteFile(filepath.Join(dir, "main.js"), []byte("document.body.textContent='x'"), 0o600)
	if a.store.State.ModEnabled == nil {
		a.store.State.ModEnabled = map[string]bool{}
	}
	a.store.State.ModEnabled["secmod"] = true
	// Task triggered by this mod + its inbox item.
	task := &Task{ID: "task-mod-1", BotID: "assistant", Objective: "x", Source: "mod:secmod", Status: "needs-approval"}
	a.store.State.Tasks = append(a.store.State.Tasks, task)
	a.store.State.Inbox = append(a.store.State.Inbox, &InboxItem{
		ID: "inbox-mod-1", Kind: "task-approval", TaskID: task.ID, Status: "open"})
	a.store.Save()
	if _, err := ws.modCall("secmod", "approve", map[string]any{"id": "inbox-mod-1", "action": "approve"}); err == nil ||
		!strings.Contains(err.Error(), "不能核准自己觸發") {
		t.Fatalf("mod approved own triggered work: %v", err)
	}
	// Read permissions produce audit warnings.
	warns := modPermissionWarnings([]string{"read:inbox", "read:cost"})
	if len(warns) != 2 {
		t.Fatalf("read perms not warned: %v", warns)
	}
	// Rate limiter.
	rl := newRateLimiter(3, time.Minute)
	for i := 0; i < 3; i++ {
		if !rl.allow("k") {
			t.Fatal("limiter blocked early")
		}
	}
	if rl.allow("k") {
		t.Fatal("limiter did not trip")
	}
	// Disabled mod code is not served (not mounted).
	a.store.State.ModEnabled["secmod"] = false
	a.store.Save()
	rec := webReq(ws.handler(), "GET", "/api/mods/secmod/code", "", "test-token")
	if rec.Code != 403 {
		t.Fatalf("disabled mod code served: %d %s", rec.Code, rec.Body)
	}
}

// M4: MCP redaction + SSE same-origin + stdio env minimal.
func TestMCPRedactionAndEnv(t *testing.T) {
	cfg := &MCPServerConfig{
		Command: "/opt/tools/server --token sk-abcdefghijklmnop",
		Args:    []string{"--api-key=sk-abcdefghijklmnop", "--safe", "$MY_TOKEN"},
		URL:     "https://user:pass123@example.com/mcp?api_key=sk-abcdefghijklmnop",
		Env:     map[string]string{"K": "plaintext"},
		Headers: map[string]string{"Authorization": "Bearer abcdefghijklmnop"},
	}
	red := redactedMCPConfig(cfg)
	blob := fmt.Sprintf("%+v", red)
	for _, secret := range []string{"sk-abcdefghijklmnop", "pass123", "plaintext", "Bearer abcdefghijklmnop"} {
		if strings.Contains(blob, secret) {
			t.Fatalf("redacted config leaks %q: %s", secret, blob)
		}
	}
	if !strings.Contains(blob, "$MY_TOKEN") {
		t.Fatal("$VAR reference should stay visible")
	}
	// Stdio env: unrelated secrets not inherited, declared env present.
	t.Setenv("HC_UNRELATED_SECRET", "should-not-pass")
	env := minimalStdioEnv()
	joined := strings.Join(env, "\n")
	if strings.Contains(joined, "should-not-pass") {
		t.Fatalf("stdio env inherits unrelated secret: %v", env)
	}
	// SSE cross-origin endpoint rejected.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "event: endpoint\ndata: https://evil.example/message\n\n")
		w.(http.Flusher).Flush()
		time.Sleep(200 * time.Millisecond)
	}))
	defer srv.Close()
	cl := &mcpClient{name: "x", cfg: &MCPServerConfig{URL: srv.URL + "/sse", Type: "sse"},
		httpClient: &http.Client{Timeout: 5 * time.Second}}
	err := cl.startSSE(context.Background())
	if err == nil || !strings.Contains(err.Error(), "不同來源") {
		t.Fatalf("cross-origin SSE endpoint accepted: %v", err)
	}
}

// M5/M6: upload cap, zip caps, headers, token compare.
func TestUploadZipHeadersToken(t *testing.T) {
	a, _ := testApp(t)
	ws := &webServer{app: a, token: "test-token"}
	h := ws.handler()
	rec := webReq(h, "GET", "/?token=test-token", "", "")
	if rec.Code != 200 {
		t.Fatalf("page: %d", rec.Code)
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatalf("page CSP missing: %q", csp)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("nosniff missing")
	}
	rec = webReq(h, "GET", "/api/state", "", "test-token")
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") {
		t.Fatalf("api CSP missing: %q", csp)
	}
	if tokenEqual("abc", "abd") || !tokenEqual("abc", "abc") || tokenEqual("", "abc") {
		t.Fatal("tokenEqual wrong")
	}
	// Oversized body rejected by MaxBytesReader (upload route cap).
	var buf bytes.Buffer
	buf.WriteString(strings.Repeat("x", maxUploadBytes+(2<<20)))
	req := httptest.NewRequest("POST", "/api/upload", &buf)
	req.Header.Set("X-HC-Token", "test-token")
	req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req)
	if rec2.Code == 200 {
		t.Fatal("oversized upload accepted")
	}
	// Zip: symlink + count + traversal entries rejected by pack parser.
	mkZip := func(entries map[string]string, symlink bool) []byte {
		var b bytes.Buffer
		zw := zip.NewWriter(&b)
		for name, content := range entries {
			hdr := &zip.FileHeader{Name: name, Method: zip.Deflate}
			if symlink {
				hdr.SetMode(os.ModeSymlink | 0o777)
			}
			w, _ := zw.CreateHeader(hdr)
			w.Write([]byte(content))
		}
		zw.Close()
		return b.Bytes()
	}
	if _, err := parsePackZip(mkZip(map[string]string{"mod.json": "{}", "main.js": "x"}, true)); err == nil {
		t.Fatal("zip symlink accepted")
	}
	many := map[string]string{}
	for i := 0; i < maxZipFiles+1; i++ {
		many[fmt.Sprintf("f%d.txt", i)] = "x"
	}
	if _, err := parsePackZip(mkZip(many, false)); err == nil {
		t.Fatal("zip file count not capped")
	}
}

// M7: permissions + redaction breadth.
func TestPermissionsAndRedaction(t *testing.T) {
	a, _ := testApp(t)
	a.store.Save()
	a.store.Audit("test", "token=sk-abcdefghijklmnop")
	if runtime.GOOS != "windows" {
		for path, want := range map[string]os.FileMode{
			a.store.Home: 0o700,
			filepath.Join(a.store.Home, "state.json"):  0o600,
			filepath.Join(a.store.Home, "audit.jsonl"): 0o600,
		} {
			fi, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if fi.Mode().Perm() != want {
				t.Errorf("%s mode %o, want %o", path, fi.Mode().Perm(), want)
			}
		}
	}
	audit, _ := os.ReadFile(filepath.Join(a.store.Home, "audit.jsonl"))
	if strings.Contains(string(audit), "sk-abcdefghijklmnop") {
		t.Fatal("audit leaked secret")
	}
	for in, secret := range map[string]string{
		"Authorization: Bearer abcdefghijklmnop":                 "abcdefghijklmnop",
		"https://user:pass123@host/x?token=abc123":               "pass123",
		"api_key=sk-abcdefghijklmnop":                            "sk-abcdefghijklmnop",
		"mail alice.wang@company.example.com":                    "alice.wang@company.example.com",
		"path /home/alice/project":                               "/home/alice",
		"jwt eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.signaturepart": "eyJhbGciOiJIUzI1NiJ9",
	} {
		if out := Redact(in); strings.Contains(out, secret) {
			t.Errorf("Redact(%q) leaked %q -> %q", in, secret, out)
		}
	}
}

// M8: registry name/source validation.
func TestRegistryValidation(t *testing.T) {
	for _, src := range []string{
		"ext::sh -c id", "fd::0", "--upload-pack=touch /tmp/x",
		"-c protocol.ext.allow=always", "ftp://host/repo", "https://host/re po",
		"file:///etc/passwd",
	} {
		if err := validateGitSource(src); err == nil {
			t.Errorf("dangerous git source accepted: %q", src)
		}
	}
	for _, src := range []string{
		"https://gitlab.corp/team/bots.git", "git@gitlab.corp:team/bots.git",
		"/home/user/team-bots", "../team-bots", "ssh://git@host/repo.git",
	} {
		if err := validateGitSource(src); err != nil {
			t.Errorf("legit git source rejected %q: %v", src, err)
		}
	}
	a, _ := testApp(t)
	if err := a.cmdRegistry([]string{"add", "../evil", "https://example.com/x.git"}); err == nil {
		t.Fatal("traversal registry name accepted")
	}
	if err := a.cmdRegistry([]string{"add", "ok-name", "ext::sh -c id"}); err == nil {
		t.Fatal("ext:: registry accepted via CLI")
	}
}

// Containment helper.
func TestContainedJoin(t *testing.T) {
	root := t.TempDir()
	if _, err := containedJoin(root, "..", "etc"); err == nil {
		t.Fatal("traversal accepted")
	}
	if p, err := containedJoin(root, "/etc/passwd"); err != nil || !strings.HasPrefix(p, root) {
		t.Fatalf("absolute element must stay contained: %s %v", p, err)
	}
	os.MkdirAll(filepath.Join(root, "sub"), 0o700)
	os.Symlink("/etc", filepath.Join(root, "sub", "link"))
	if _, err := containedJoin(root, "sub", "link", "passwd"); err == nil {
		t.Fatal("symlink escape accepted")
	}
	// Root that does not exist yet (folder-pack export dest).
	if _, err := containedJoin(filepath.Join(root, "newdir"), "bots", "x", "bot.yaml"); err != nil {
		t.Fatalf("nonexistent root join failed: %v", err)
	}
	if p, err := containedJoin(root, "sub", "file.txt"); err != nil || !strings.HasPrefix(p, root) {
		t.Fatalf("legit join failed: %s %v", p, err)
	}
}
