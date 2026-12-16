package core

// v0.17.1 validation-fix regressions.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// 1 HIGH: Save must fail, not write unlocked, when the lock is held
// past the bounded retry; and must ride out a >300ms holder.
func TestSaveFailsWhenLockHeldAndWaitsForHolder(t *testing.T) {
	home := t.TempDir()
	s, err := openStoreAt(home)
	if err != nil {
		t.Fatal(err)
	}
	s.State.Patience = "normal"
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	holder, err := acquireFileLock(home, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HERDINGCATS_LOCK_TIMEOUT_MS", "200")
	s.State.Patience = "fast"
	if err := s.Save(); err == nil {
		t.Fatal("Save under held lock must fail, not write unlocked")
	}
	if st := readStateFile(t, home); st.Patience != "normal" {
		t.Fatalf("unlocked write leaked: patience=%q", st.Patience)
	}
	// Holder releases after 600ms (> old 300ms give-up): Save waits.
	t.Setenv("HERDINGCATS_LOCK_TIMEOUT_MS", "3000")
	go func() {
		time.Sleep(600 * time.Millisecond)
		holder.release()
	}()
	start := time.Now()
	if err := s.Save(); err != nil {
		t.Fatalf("Save should wait for holder: %v", err)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Fatal("Save returned before holder released (unlocked path?)")
	}
	if st := readStateFile(t, home); st.Patience != "fast" {
		t.Fatalf("patience=%q want fast", st.Patience)
	}
}

// 1 HIGH repro: concurrent web+CLI savers lose nothing.
func TestConcurrentSaversLoseNoJobs(t *testing.T) {
	home := t.TempDir()
	a, err := openStoreAt(home)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Save(); err != nil {
		t.Fatal(err)
	}
	b, err := openStoreAt(home)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 40)
	for _, tc := range []struct {
		s      *Store
		prefix string
	}{{a, "web"}, {b, "cli"}} {
		wg.Add(1)
		go func(s *Store, prefix string) {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				s.State.Jobs = append(s.State.Jobs,
					&Job{ID: fmt.Sprintf("job-%s-%d", prefix, i), Status: "running"})
				if err := s.Save(); err != nil {
					errs <- err
				}
			}
		}(tc.s, tc.prefix)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent save: %v", err)
	}
	st := readStateFile(t, home)
	ids := map[string]bool{}
	for _, j := range st.Jobs {
		ids[j.ID] = true
	}
	if len(ids) != 40 {
		t.Fatalf("lost updates: %d/40 jobs survived", len(ids))
	}
}

// 1: createGoal propagates Save errors; shutdown does a final save.
func TestCreateGoalSaveErrorAndShutdownSave(t *testing.T) {
	a, _ := testApp(t)
	holder, err := acquireFileLock(a.store.Home, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HERDINGCATS_LOCK_TIMEOUT_MS", "150")
	if _, err := a.createGoal("目標", "assistant", "", "", 0, 0, "", ""); err == nil {
		t.Fatal("createGoal must propagate Save error")
	}
	holder.release()
	t.Setenv("HERDINGCATS_LOCK_TIMEOUT_MS", "3000")
	a.store.State.Patience = "shutdown-check"
	if err := a.shutdownAndSave(); err != nil {
		t.Fatal(err)
	}
	if st := readStateFile(t, a.store.Home); st.Patience != "shutdown-check" {
		t.Fatalf("final shutdown save missing: %q", st.Patience)
	}
}

// 2 HIGH: wall import consent gates.
func TestWallImportConsentGates(t *testing.T) {
	a, _ := testApp(t)
	// Local-path source rejected at add and at import (legacy entry).
	if _, err := a.wallAdd(&WallEntry{Title: "x", Source: "/etc/passwd"}); err == nil {
		t.Fatal("wallAdd must reject local-path source")
	}
	a.mu.Lock()
	a.ensureFriction().Wall = append(a.ensureFriction().Wall,
		&WallEntry{ID: "w-local", Title: "local", Source: "/tmp/evil.json"},
		&WallEntry{ID: "w-priv", Title: "priv", Source: "https://127.0.0.1:9/pack.json"})
	a.mu.Unlock()
	if _, err := a.wallImportOpts("w-local", wallImportOptions{Confirm: true}); err == nil ||
		!strings.Contains(err.Error(), "本機路徑") {
		t.Fatalf("local wall source must be rejected, got %v", err)
	}
	// Private host: no auto-allowlist from entry; needs explicit
	// confirm + allowlist supplied by the user.
	res, err := a.wallImportOpts("w-priv", wallImportOptions{})
	if err != nil || !res.NeedsPrivateConfirm || res.Host == "" {
		t.Fatalf("private wall source must need_private_confirm: %+v %v", res, err)
	}
	res, err = a.wallImportOpts("w-priv", wallImportOptions{Confirm: true})
	if err != nil || !res.NeedsPrivateConfirm {
		t.Fatalf("confirm without allowlist must still block: %+v %v", res, err)
	}
	// Privileged mod pack inline: warnings/permissions gate install.
	pack := packFile{Format: "herdingcats-pack", Kind: "mod", Name: "evil-mod",
		Manifest: &ModManifest{Name: "evil-mod", Label: "Evil", Emoji: "🧩",
			Permissions: []string{"action:chat"}},
		Files: map[string]string{"main.js": "hc.call('chat',{text:'hi'})"}}
	raw, _ := json.Marshal(pack)
	e, err := a.wallAdd(&WallEntry{Title: "evil", Pack: string(raw)})
	if err != nil {
		t.Fatal(err)
	}
	res, err = a.wallImportOpts(e.ID, wallImportOptions{})
	if err != nil || !res.NeedsConfirm || len(res.Warnings) == 0 {
		t.Fatalf("privileged wall mod must need_confirm with warnings: %+v %v", res, err)
	}
	if _, _, problems, _ := checkMod(filepath.Join(modsDir(a.store.Home), "evil-mod")); len(problems) == 0 {
		t.Fatal("mod installed without consent")
	}
	res, err = a.wallImportOpts(e.ID, wallImportOptions{Confirm: true})
	if err != nil || res.NeedsConfirm {
		t.Fatalf("confirmed wall mod import: %+v %v", res, err)
	}
	if _, _, problems, _ := checkMod(filepath.Join(modsDir(a.store.Home), "evil-mod")); len(problems) != 0 {
		t.Fatalf("confirmed mod not installed: %v", problems)
	}
}

// 2: wall Bot pack applies in create mode (never updates existing).
func TestWallBotPackCreateModeAndConfirm(t *testing.T) {
	a, _ := testApp(t)
	pack, _, err := a.buildSharePack([]string{"assistant"}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	raw := string(pack.bytes())
	e, err := a.wallAdd(&WallEntry{Title: "bot", Pack: raw})
	if err != nil {
		t.Fatal(err)
	}
	res, err := a.wallImportOpts(e.ID, wallImportOptions{})
	if err != nil || !res.NeedsConfirm {
		t.Fatalf("wall bot pack must preview-confirm first: %+v %v", res, err)
	}
	res, err = a.wallImportOpts(e.ID, wallImportOptions{Confirm: true})
	if err != nil || !strings.Contains(res.Message, "建立 1 個") {
		t.Fatalf("wall bot pack create: %+v %v", res, err)
	}
	if _, err := FindBot(a.store.Home, "assistant-2"); err != nil {
		t.Fatalf("create mode should make assistant-2, not overwrite: %v", err)
	}
}

// 3: emoji sanitization + palette escaping.
func TestEmojiSanitizeAndPaletteEscape(t *testing.T) {
	payload := `<img src=x onerror=alert(1)>`
	if got := botEmojiFor(&Bot{ID: "x", Emoji: payload}); strings.ContainsAny(got, "<>") {
		t.Fatalf("botEmojiFor leaked markup: %q", got)
	}
	if got := sanitizeEmoji("🦊🦊🦊🦊🦊🦊🦊🦊🦊🦊"); len([]rune(got)) > 8 {
		t.Fatalf("emoji not truncated: %q", got)
	}
	js, err := os.ReadFile(filepath.Join("assets", "web.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(js), "esc(a.icon)") {
		t.Fatal("palette must esc(a.icon)")
	}
}

// 4: install scripts verify pid identity, parse EXPECTED first,
// reject unknown args.
func TestInstallScriptsIdentityAndArgs(t *testing.T) {
	sh, err := os.ReadFile(filepath.Join("..", "..", "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(sh)
	for _, want := range []string{"pid_is_herdingcats", "/proc/$_pid/cmdline",
		"不認識的參數", "exit 2"} {
		if !strings.Contains(s, want) {
			t.Errorf("install.sh missing %q", want)
		}
	}
	if strings.Index(s, "EXPECTED=") > strings.Index(s, "RUNNING_PID=") {
		t.Error("install.sh must parse EXPECTED before upgrade detection")
	}
	if strings.Contains(s, `kill -9 "$RUNNING_PID" 2>/dev/null || true
  else`) {
		t.Error("install.sh still force-kills unverified pid")
	}
	ps, err := os.ReadFile(filepath.Join("..", "..", "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) < 3 || ps[0] != 0xEF || ps[1] != 0xBB || ps[2] != 0xBF {
		t.Error("install.ps1 lost UTF-8 BOM")
	}
	p := string(ps)
	for _, want := range []string{"[CmdletBinding()]", "Test-IsHerdingCats",
		"ProcessName", "$Proc.Path"} {
		if !strings.Contains(p, want) {
			t.Errorf("install.ps1 missing %q", want)
		}
	}
	if strings.Index(p, "$Expected =") > strings.Index(p, "Get-Process -Id $info.pid") {
		t.Error("install.ps1 must parse Expected before stopping instance")
	}
}

// 5: subcommand --help prints usage, exit 0, no side effects.
func TestSubcommandHelpNoSideEffects(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HERDINGCATS_HOME", filepath.Join(home, "hc"))
	for _, args := range [][]string{
		{"open", "--help"}, {"watch", "-h"}, {"quickstart", "--help"},
		{"quick", "--help"}, {"share", "help"}, {"setup", "--help"},
		{"bot", "new", "--help"}, {"wall", "import", "--help"},
	} {
		var out, errw bytes.Buffer
		if code := Main(args, strings.NewReader(""), &out, &errw); code != 0 {
			t.Errorf("%v exit=%d err=%s", args, code, errw.String())
		}
		if !strings.Contains(out.String(), "Usage: herdingcats") {
			t.Errorf("%v did not print usage", args)
		}
	}
	if _, err := os.Stat(filepath.Join(home, "hc")); !os.IsNotExist(err) {
		t.Fatal("help must not create state/home (side effect)")
	}
}

// 6: scanner extensions + pack export gate.
func TestScannerExtensions(t *testing.T) {
	s := newSanitizer(nil)
	intlVal, jpVal, dbPass, sigVal, sig2Val, authVal, amzVal :=
		fakeHex(8), fakeHex(8), fakeHex(8), fakeHex(8), fakeHex(8), fakeHex(8), fakeHex(8)
	cases := map[string]string{
		"密碼：" + intlVal:                                       intlVal,
		"パスワード: " + jpVal:                                     jpVal,
		"postgres://user:" + dbPass + "@db.internal:5432/app": dbPass,
		"mongodb+srv://u:p@cluster.example.net/db":            "cluster.example.net",
		"key 0x" + strings.Repeat("ab", 32):                   strings.Repeat("ab", 32),
		"hex " + strings.Repeat("cd", 32):                     strings.Repeat("cd", 32),
		"https://x.example/f?sig=" + sigVal + "&ok=1":         sigVal,
		"https://x.example/f?signature=" + sig2Val:            sig2Val,
		"https://x.example/f?auth=" + authVal:                 authVal,
		"https://x.example/f?X-Amz-Signature=" + amzVal:       amzVal,
	}
	for in, secret := range cases {
		if out := s.clean("f", in); strings.Contains(out, secret) {
			t.Errorf("scanner leaked %q in %q -> %q", secret, in, out)
		}
	}
}

func TestPackExportSecretGate(t *testing.T) {
	a, _ := testApp(t)
	m := ModManifest{Name: "leaky-mod", Label: "Leaky", Emoji: "🧩",
		Permissions: []string{"read:bots"}}
	js := "var u='postgres://user:" + fakeHex(8) + "@db.internal/app'; hc.call('bots',{})"
	if problems := a.installModFiles(m, js, "test"); problems != nil {
		t.Fatalf("install leaky mod: %v", problems)
	}
	if _, err := a.exportPack("mod", "leaky-mod"); err == nil {
		t.Fatal("export with DB connection string must be blocked")
	} else if _, ok := err.(*packSecretError); !ok {
		t.Fatalf("want packSecretError, got %T %v", err, err)
	}
	if _, err := a.exportPackOpts("mod", "leaky-mod", true); err != nil {
		t.Fatalf("confirmed export should proceed: %v", err)
	}
	// Space export gate (HTML carries a secret).
	sp, problems := a.createSpaceFromTemplate("sprint-board", "")
	if problems != nil {
		t.Fatal(problems)
	}
	dir := filepath.Join(spacesDir(a.store.Home), sp.ID)
	html, _ := os.ReadFile(filepath.Join(dir, "index.html"))
	os.WriteFile(filepath.Join(dir, "index.html"),
		append(html, []byte("<script>var p='密碼："+fakeHex(8)+"'</script>")...), 0o644)
	if _, err := a.exportSpacePack(sp.ID, false); err == nil {
		t.Fatal("space export with secret must be blocked")
	}
	if _, err := a.exportSpacePackOpts(sp.ID, false, true); err != nil {
		t.Fatalf("confirmed space export: %v", err)
	}
}

// 7: space bridge rate limits, kv cap, artifact no auto chat.
func TestSpaceBridgeLimitsAndArtifactPerms(t *testing.T) {
	a, _ := testApp(t)
	art := a.createArtifact("儀表板", "html", "<h1>hi</h1>", "architect", "", "", "", "")
	sp, problems := a.artifactToSpace(art.ID, "")
	if problems != nil {
		t.Fatal(problems)
	}
	for _, perm := range sp.Permissions {
		if perm == "action:chat" {
			t.Fatal("artifact space auto-granted action:chat")
		}
	}
	sp2, problems := a.artifactToSpaceOpts(art.ID, "", true)
	if problems != nil || len(sp2.Permissions) != 1 {
		t.Fatalf("explicit opt-in should grant chat: %+v %v", sp2, problems)
	}
	ws := &webServer{app: a}
	// kv key cap: fill via updateSpaceData, then bridge rejects new key.
	kv := map[string]any{}
	for i := 0; i < maxSpaceKVKeys; i++ {
		kv[fmt.Sprintf("k%d", i)] = i
	}
	a.mu.Lock()
	err := a.updateSpaceData(sp.ID, "", nil, kv, "test")
	a.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ws.spaceCall(sp.ID, "space.kvSet",
		map[string]any{"key": "one-too-many", "value": 1}); err == nil ||
		!strings.Contains(err.Error(), "kv 已滿") {
		t.Fatalf("kv cap not enforced: %v", err)
	}
	// askBot action rate limit (10/min): drain then expect limit error
	// (permission denied comes first for sp, so use sp2 with chat).
	for spaceActionLimiter.allow(sp2.ID + ":action") {
	}
	if _, err := ws.spaceCall(sp2.ID, "space.askBot",
		map[string]any{"text": "做事"}); err == nil ||
		!strings.Contains(err.Error(), "太頻繁") {
		t.Fatalf("space.askBot not rate limited: %v", err)
	}
	// insert write limit (60/min) on a template space.
	tpl, problems := a.createSpaceFromTemplate("sprint-board", "")
	if problems != nil {
		t.Fatal(problems)
	}
	for spaceWriteLimiter.allow(tpl.ID + ":write") {
	}
	if _, err := ws.spaceCall(tpl.ID, "space.insert", map[string]any{
		"table": "cards", "row": map[string]any{"title": "x", "status": "待辦"}}); err == nil ||
		!strings.Contains(err.Error(), "太頻繁") {
		t.Fatalf("space.insert not rate limited: %v", err)
	}
}

// 8 LOW batch.
func TestLowBatch(t *testing.T) {
	// csv formula sanitize
	for in, want := range map[string]string{
		"=SUM(A1)": "'=SUM(A1)", "+cmd": "'+cmd", "-2+3": "'-2+3",
		"@import": "'@import", "normal": "normal", "": "",
	} {
		if got := csvSafe(in); got != want {
			t.Errorf("csvSafe(%q)=%q want %q", in, got, want)
		}
	}
	// deterministic mod storage eviction + compaction audit
	a, _ := testApp(t)
	kv := map[string]string{}
	for i := 0; i < 250; i++ {
		kv[fmt.Sprintf("k%03d", i)] = "v"
	}
	a.store.State.ModStorage = map[string]map[string]string{"m": kv}
	a.store.State.Executions = make([]*Execution, 2100)
	for i := range a.store.State.Executions {
		a.store.State.Executions[i] = &Execution{ID: fmt.Sprintf("e%d", i)}
	}
	if err := a.store.Save(); err != nil {
		t.Fatal(err)
	}
	got := a.store.State.ModStorage["m"]
	if len(got) != 200 {
		t.Fatalf("mod storage keys=%d want 200", len(got))
	}
	if _, ok := got["k000"]; !ok {
		t.Fatal("deterministic eviction should keep lexicographically-first keys")
	}
	if _, ok := got["k249"]; ok {
		t.Fatal("deterministic eviction should drop lexicographically-last keys")
	}
	audit, _ := os.ReadFile(filepath.Join(a.store.Home, "audit.jsonl"))
	if !strings.Contains(string(audit), "state.compacted") {
		t.Fatal("compaction must audit-log trims")
	}
	// attachment symlink confinement
	dir := filepath.Join(a.store.Home, "attachments")
	os.MkdirAll(dir, 0o700)
	inside := filepath.Join(dir, "ok.txt")
	os.WriteFile(inside, []byte("ok"), 0o600)
	outside := filepath.Join(t.TempDir(), "secret.txt")
	os.WriteFile(outside, []byte(fakeHex(8)), 0o600)
	link := filepath.Join(dir, "link.txt")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := validateAttachments(a.store.Home, []string{inside}); err != nil {
		t.Fatalf("inside attachment rejected: %v", err)
	}
	if _, err := validateAttachments(a.store.Home, []string{link}); err == nil {
		t.Fatal("symlink escaping attachments dir must be rejected")
	}
	if _, err := validateAttachments(a.store.Home, []string{outside}); err == nil {
		t.Fatal("outside attachment must be rejected")
	}
	// home: migrated legacy schedule/patrol not double-counted
	a.store.State.Schedules = []*Schedule{{ID: "s1", Name: "舊排程", Enabled: false}}
	a.store.State.Patrols = []*Patrol{{ID: "p1", Name: "舊巡邏", Check: "x", Enabled: false}}
	a.store.State.Triggers = []*Trigger{
		{ID: "sched-s1", Name: "舊排程", Type: "schedule", Enabled: true},
		{ID: "patrol-p1", Name: "舊巡邏", Type: "schedule", Enabled: true},
	}
	home := a.buildHome()
	count := 0
	for _, c := range home.Planned {
		if c.Title == "舊排程" || c.Title == "舊巡邏" {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("planned double-counts migrated legacy: %d entries for 2 automations", count)
	}
}
