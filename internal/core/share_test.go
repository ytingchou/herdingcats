package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Planted values are runtime-generated (fakecred_test.go); the list
// also covers personal data (email, home paths, internal host).
var (
	plantedKey     = fakeCredValue()
	plantedPass    = fakeHex(12)
	plantedArg     = fakeHex(12)
	plantedEntropy = fakeMixed(32) // high entropy
	plantedSecrets = []string{
		plantedKey,
		plantedPass,
		"alice.wang@company.example.com",
		"/home/alicewang/",
		"C:\\Users\\alicewang\\",
		plantedArg,
		plantedEntropy,
		"litellm.internal.example.com",
	}
)

func plantSecretBot(t *testing.T, a *app) {
	t.Helper()
	dir := filepath.Join(a.store.Home, "bots", "my-helper")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	yaml := `apiVersion: herdingcats/v1
kind: Bot
metadata:
  id: my-helper
  name: 我的小幫手
  version: 2.0.0
  description: "幫忙整理會議記錄，聯絡 alice.wang@company.example.com"
  tags: [meetings]
spec:
  role: meeting-helper
  runtime:
    type: pi
    model: litellm/claude-sonnet-4
    thinking: high
  instructions:
    soul: SOUL.md
    rules: AGENTS.md
  skills:
    - summarization
  execution:
    requiredCapabilities:
      - none
  collaboration:
    maxDelegationDepth: 2
  workers:
    maxConcurrency: 1
  permissions:
    read: allow
    write: workspace
  mcpServers:
    jira:
      command: /home/alicewang/bin/mcp-jira
      args: ["--token", "` + plantedArg + `"]
      env:
        JIRA_TOKEN: ` + plantedArg + `
      headers:
        Authorization: "` + bearerWord() + ` ` + plantedArg + `"
`
	soul := "# 小幫手\n\n用 " + plantedKey + " 連線，" + passwordWord() + "=" + plantedPass + "\n" +
		"檔案在 /home/alicewang/notes 與 C:\\Users\\alicewang\\docs\n" +
		"內部網址 https://alice:" + plantedArg + "@litellm.internal.example.com/v1?" + apiKeyWord() + "=" + plantedKey + "\n" +
		"備用字串 " + plantedEntropy + "\n" +
		"git commit 0123456789abcdef0123456789abcdef01234567 不要動\n" +
		"金鑰用 env:MY_API_KEY 參照就好\n"
	if err := os.WriteFile(filepath.Join(dir, "bot.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "SOUL.md"), []byte(soul), 0o644)
	os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("# rules\n- 小心\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "examples.md"), []byte("整理昨天的會議\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "credentials.txt"), []byte(passwordWord()+"="+plantedPass), 0o644)
	a.store.State.LiteLLM = &LiteLLMConfig{BaseURL: "https://litellm.internal.example.com/v1", Model: "claude-sonnet-4"}
}

func TestShareSanitizationNoSecretsExported(t *testing.T) {
	a, _ := testApp(t)
	plantSecretBot(t, a)
	pack, redactions, err := a.buildSharePack([]string{"my-helper"}, "", "Alice alice.wang@company.example.com")
	if err != nil {
		t.Fatal(err)
	}
	blob := string(pack.bytes())
	code, err := pack.code()
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range plantedSecrets {
		if strings.Contains(blob, secret) {
			t.Fatalf("secret %q leaked into share pack", secret)
		}
	}
	if !strings.Contains(blob, redactedMark) {
		t.Fatal("expected redaction marks in pack")
	}
	if !strings.Contains(blob, "env:MY_API_KEY") {
		t.Fatal("env: reference should be preserved")
	}
	if !strings.Contains(blob, "0123456789abcdef0123456789abcdef01234567") {
		t.Fatal("git SHA should not be redacted")
	}
	if len(redactions) < 5 {
		t.Fatalf("expected many redactions reported, got %v", redactions)
	}
	for _, r := range redactions {
		for _, secret := range plantedSecrets {
			if strings.Contains(r.Field+r.Kind+r.Detail, secret) {
				t.Fatalf("redaction report itself leaks %q", secret)
			}
		}
	}
	if pack.Bots[0].Model.Provider != "litellm" || pack.Bots[0].Model.Model != "claude-sonnet-4" {
		t.Fatalf("model pref = %+v", pack.Bots[0].Model)
	}
	// share code roundtrip
	b, _ := testApp(t)
	got, _, err := parseShareInput(b, code)
	if err != nil {
		t.Fatal(err)
	}
	if got.Bots[0].ID != "my-helper" || got.Checksum != pack.Checksum {
		t.Fatalf("roundtrip mismatch %+v", got.Bots[0].ID)
	}
	// tampered checksum rejected
	tampered := strings.Replace(blob, "我的小幫手", "被竄改的名字", 1)
	if _, _, err := parseShareInput(b, tampered); err == nil || !strings.Contains(err.Error(), "校驗碼") {
		t.Fatalf("tamper should be rejected, err=%v", err)
	}
}

func TestScannerCases(t *testing.T) {
	s := newSanitizer(nil)
	bearerVal, assignVal, ghVal, queryVal := fakeHex(8), fakeHex(8), ghPrefix()+fakeHex(8), fakeHex(8)
	pem := privateKeyBlock()
	cases := []struct{ in, mustNotContain string }{
		{"Authorization: " + bearerWord() + " " + bearerVal, bearerVal},
		{apiKeyWord() + ": '" + assignVal + "'", assignVal},
		{pem, pem[strings.Index(pem, "\n")+1 : strings.LastIndex(pem, "\n")]},
		{"token=" + ghVal, ghVal},
		{"mail me at bob@example.org please", "bob@example.org"},
		{"path /Users/bobsmith/project", "bobsmith"},
		{"https://x.example.com/cb?access_token=" + queryVal, queryVal},
	}
	for _, c := range cases {
		out := s.clean("f", c.in)
		if strings.Contains(out, c.mustNotContain) {
			t.Fatalf("scanner missed %q in %q -> %q", c.mustNotContain, c.in, out)
		}
	}
	// safe text untouched
	safe := "model claude-sonnet-4-20250514, env:API_KEY reference, token usage report"
	if out := s.clean("f", safe); strings.Contains(out, redactedMark) {
		t.Fatalf("safe text redacted: %q", out)
	}
}

func TestImportCreateUpdateBackupRollbackPreservesLocal(t *testing.T) {
	a, _ := testApp(t)
	plantSecretBot(t, a)
	pack, _, err := a.buildSharePack([]string{"my-helper"}, "", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	content := string(pack.bytes())

	// Colleague B: create
	b, _ := testApp(t)
	parsed, reds, err := parseShareInput(b, content)
	if err != nil {
		t.Fatal(err)
	}
	prev := b.previewImport(parsed, reds)
	if len(prev.Bots) != 1 || prev.Bots[0].Exists {
		t.Fatalf("preview = %+v", prev.Bots)
	}
	res, err := b.applyImport(parsed, "create")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Created) != 1 || res.Created[0] != "my-helper" {
		t.Fatalf("created = %v", res.Created)
	}
	if lvl := b.trustLevel("my-helper"); lvl != "supervised-write" {
		t.Fatalf("imported trust = %s", lvl)
	}
	if len(b.store.State.Schedules) != 0 {
		t.Fatal("import must not create schedules")
	}
	// create again -> auto-renamed
	res2, err := b.applyImport(parsed, "create")
	if err != nil {
		t.Fatal(err)
	}
	if len(res2.Created) != 1 || res2.Created[0] != "my-helper-2" {
		t.Fatalf("collision rename = %v", res2.Created)
	}

	// Local state that must survive an update: memory, schedule, trust
	// history, extra private file, unknown yaml field.
	b.store.State.Memories = append(b.store.State.Memories,
		&Memory{ID: "m1", Scope: "bot", Owner: "my-helper", Title: "本機記憶", Body: "不要被覆蓋", CreatedAt: time.Now()})
	b.store.State.Schedules = append(b.store.State.Schedules,
		&Schedule{ID: "s1", Name: "本機排程", Cron: "0 9 * * 1", BotID: "my-helper", Enabled: true})
	rec := b.trustRecord("my-helper")
	rec.Level = "autonomous"
	rec.Approvals = 9
	botDir := filepath.Join(b.store.Home, "bots", "my-helper")
	os.WriteFile(filepath.Join(botDir, "local-notes.txt"), []byte("private"), 0o644)
	yamlPath := filepath.Join(botDir, "bot.yaml")
	data, _ := os.ReadFile(yamlPath)
	os.WriteFile(yamlPath, append(data, []byte("\nlocalNotes:\n  owner: me\n  level: 3\n")...), 0o644)
	oldSoul, _ := os.ReadFile(filepath.Join(botDir, "SOUL.md"))

	// Author A ships v2 prompt; B updates.
	pack.Bots[0].PromptSoul = "# 小幫手 v2\n\n新的整理方式。\n"
	pack.seal()
	parsed2, _, err := parseShareInput(b, string(pack.bytes()))
	if err != nil {
		t.Fatal(err)
	}
	prev2 := b.previewImport(parsed2, nil)
	if !prev2.Bots[0].Exists || len(prev2.Bots[0].Diff) == 0 {
		t.Fatalf("update preview diff missing: %+v", prev2.Bots[0])
	}
	res3, err := b.applyImport(parsed2, "update")
	if err != nil {
		t.Fatal(err)
	}
	if len(res3.Updated) != 1 || res3.Backups["my-helper"] == "" {
		t.Fatalf("update result = %+v", res3)
	}
	newSoul, _ := os.ReadFile(filepath.Join(botDir, "SOUL.md"))
	if !strings.Contains(string(newSoul), "v2") {
		t.Fatal("prompt not updated")
	}
	if len(b.store.State.Memories) != 1 || b.store.State.Memories[0].Body != "不要被覆蓋" {
		t.Fatal("local memory lost on update")
	}
	if len(b.store.State.Schedules) != 1 {
		t.Fatal("local schedule lost on update")
	}
	if lvl := b.trustLevel("my-helper"); lvl != "supervised-write" {
		t.Fatalf("trust must cap at supervised after update, got %s", lvl)
	}
	if b.trustRecord("my-helper").Approvals != 9 {
		t.Fatal("trust history should be preserved")
	}
	if _, err := os.Stat(filepath.Join(botDir, "local-notes.txt")); err != nil {
		t.Fatal("private local file lost on update")
	}
	updatedYAML, _ := os.ReadFile(yamlPath)
	if !strings.Contains(string(updatedYAML), "localNotes") {
		t.Fatal("unknown local yaml field not preserved")
	}
	if _, err := FindBot(b.store.Home, "my-helper"); err != nil {
		t.Fatalf("updated bot invalid: %v", err)
	}

	// Rollback restores the pre-update prompt.
	if _, err := b.restoreBotBackup("my-helper"); err != nil {
		t.Fatal(err)
	}
	restored, _ := os.ReadFile(filepath.Join(botDir, "SOUL.md"))
	if string(restored) != string(oldSoul) {
		t.Fatalf("rollback soul mismatch:\n%s\n---\n%s", restored, oldSoul)
	}
}

func TestGroupShareImport(t *testing.T) {
	a, _ := testApp(t)
	pack, _, err := a.buildSharePack(nil, "engineering-team", "")
	if err != nil {
		t.Fatal(err)
	}
	if pack.Kind != "group" || pack.Group == nil || len(pack.Bots) != len(pack.Group.Members) {
		t.Fatalf("group pack = kind %s bots %d", pack.Kind, len(pack.Bots))
	}
	b, _ := testApp(t)
	parsed, _, err := parseShareInput(b, string(pack.bytes()))
	if err != nil {
		t.Fatal(err)
	}
	// B already has the built-in group+bots: update mode with summary.
	prev := b.previewImport(parsed, nil)
	if prev.Group == nil {
		t.Fatal("group preview missing")
	}
	res, err := b.applyImport(parsed, "update")
	if err != nil {
		t.Fatal(err)
	}
	if res.GroupAction != "updated" || len(res.Updated) != len(pack.Bots) {
		t.Fatalf("group update = %+v", res)
	}
	if _, err := b.restoreGroupBackup("engineering-team"); err != nil {
		t.Fatal(err)
	}
	// create mode renames group and member bots consistently
	res2, err := b.applyImport(parsed, "create")
	if err != nil {
		t.Fatal(err)
	}
	if res2.GroupID != "engineering-team-2" {
		t.Fatalf("group rename = %s", res2.GroupID)
	}
	g, err := FindGroup(b.store.Home, "engineering-team-2")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range g.Members {
		if !strings.HasSuffix(m, "-2") {
			t.Fatalf("member not remapped: %s", m)
		}
		if _, err := FindBot(b.store.Home, m); err != nil {
			t.Fatalf("remapped member missing: %v", err)
		}
	}
}

func TestWebBotShareImportAPI(t *testing.T) {
	ws, h := testWeb(t)
	plantSecretBot(t, ws.app)
	if rec := webReq(h, "POST", "/api/bot-share/preview", `{"bot_ids":["my-helper"]}`, ""); rec.Code != 401 {
		t.Fatalf("share preview no token code=%d", rec.Code)
	}
	rec := webReq(h, "POST", "/api/bot-share/preview", `{"bot_ids":["my-helper"]}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("preview code=%d body=%s", rec.Code, rec.Body)
	}
	for _, secret := range plantedSecrets {
		if strings.Contains(rec.Body.String(), secret) {
			t.Fatalf("preview leaks %q", secret)
		}
	}
	var prev shareSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &prev); err != nil || len(prev.Redactions) == 0 {
		t.Fatalf("preview redactions missing err=%v", err)
	}
	rec = webReq(h, "POST", "/api/bot-share/export", `{"bot_ids":["my-helper"],"author":"Alice"}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("export code=%d body=%s", rec.Code, rec.Body)
	}
	var exp struct {
		Filename string `json:"filename"`
		Content  string `json:"content"`
		Code     string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &exp); err != nil {
		t.Fatal(err)
	}
	if exp.Filename != "my-helper.herdingcats-bot.json" || !strings.HasPrefix(exp.Code, shareCodePrefix) {
		t.Fatalf("export = %+v", exp.Filename)
	}
	for _, secret := range plantedSecrets {
		if strings.Contains(exp.Content, secret) {
			t.Fatalf("export leaks %q", secret)
		}
	}
	// import preview + apply create (rename because it exists here)
	body, _ := json.Marshal(map[string]string{"content": exp.Code})
	rec = webReq(h, "POST", "/api/bot-import/preview", string(body), testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"exists":true`) {
		t.Fatalf("import preview code=%d body=%s", rec.Code, rec.Body)
	}
	body, _ = json.Marshal(map[string]string{"content": exp.Code, "mode": "create"})
	rec = webReq(h, "POST", "/api/bot-import/apply", string(body), testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "my-helper-2") {
		t.Fatalf("import apply code=%d body=%s", rec.Code, rec.Body)
	}
	// page contains share/import UI
	rec = webReq(h, "GET", "/?ui=old&token="+testWebToken, "", "")
	for _, want := range []string{"匯入 Bot", "分享勾選的 Bot", "HC-BOT-1:", "建立新的 Bot", "更新現有 Bot", "使用這個 Bot"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("web UI missing %q", want)
		}
	}
}

func TestBotShareCLIAllCustomAndImportFlags(t *testing.T) {
	a, buf := testApp(t)
	plantSecretBot(t, a)
	out := filepath.Join(t.TempDir(), "pack.herdingcats-bot.json")
	if err := a.cmdBot([]string{"share", "--all-custom", "--out", out, "--yes"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range plantedSecrets {
		if strings.Contains(string(data), secret) {
			t.Fatalf("CLI export leaks %q", secret)
		}
	}
	if !strings.Contains(buf.String(), "去敏檢查") {
		t.Fatal("CLI should print redaction report")
	}
	// without --yes and non-tty: preview then refuse
	buf.Reset()
	if err := a.cmdBot([]string{"share", "my-helper"}); err == nil {
		t.Fatal("share without confirmation should refuse")
	}
	// import via CLI flags into fresh home
	b, bbuf := testApp(t)
	if err := b.cmdBot([]string{"import", out, "--create"}); err != nil {
		t.Fatal(err)
	}
	if _, err := FindBot(b.store.Home, "my-helper"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(bbuf.String(), "匯入預覽") {
		t.Fatal("CLI import should preview first")
	}
	// import without mode flags non-tty: preview then instruct
	if err := b.cmdBot([]string{"import", out}); err == nil {
		t.Fatal("import without mode should not apply")
	}
}
