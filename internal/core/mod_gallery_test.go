package core

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGalleryCatalogBundledOffline(t *testing.T) {
	catalog := galleryCatalog()
	counts := map[string]int{}
	for _, e := range catalog {
		counts[e.Kind]++
		switch e.Kind {
		case "layout":
			if problems := validateLayout(normalizeLayout(*e.Layout)); len(problems) > 0 {
				t.Errorf("gallery layout %s invalid: %v", e.ID, problems)
			}
		case "mod":
			if problems := validateModManifest(*e.Mod); len(problems) > 0 {
				t.Errorf("gallery mod %s invalid: %v", e.ID, problems)
			}
			if w := auditModJS(e.ModJS); len(w) > 0 {
				t.Errorf("gallery mod %s should audit clean, warnings: %v", e.ID, w)
			}
		case "theme":
			if e.Theme.Bg == "" || e.Theme.Accent == "" {
				t.Errorf("gallery theme %s missing colors", e.ID)
			}
		}
	}
	if counts["layout"] != 12 || counts["mod"] != 14 || counts["theme"] != 16 || counts["space"] != 4 {
		t.Fatalf("catalog counts = %v, want layout 12 / mod 14 / theme 16 / space 4", counts)
	}
}

func TestGalleryInstallOfflineAllKinds(t *testing.T) {
	a, _ := testApp(t)
	// Layout install + apply.
	e, _ := galleryEntryByID("layout-office")
	if _, problems := a.installGalleryEntry(e); problems != nil {
		t.Fatalf("layout install: %v", problems)
	}
	if a.store.State.ActiveLayout != "gal-office" {
		t.Fatalf("active layout = %q", a.store.State.ActiveLayout)
	}
	if !a.galleryInstalled(e) {
		t.Fatal("layout should report installed")
	}
	// Mod install + enable + code endpoint data.
	me, _ := galleryEntryByID("mod-notes")
	if _, problems := a.installGalleryEntry(me); problems != nil {
		t.Fatalf("mod install: %v", problems)
	}
	if info, ok := a.modInfo("notes"); !ok || info["valid"] != true || info["enabled"] != true {
		t.Fatalf("mod info = %v ok=%v", info, ok)
	}
	// Theme install + apply + saved.
	te, _ := galleryEntryByID("theme-catppuccin")
	if _, problems := a.installGalleryEntry(te); problems != nil {
		t.Fatalf("theme install: %v", problems)
	}
	if a.currentTheme().Name != "Catppuccin" {
		t.Fatalf("theme = %q", a.currentTheme().Name)
	}
	// Uninstall all three.
	for _, id := range []string{"layout-office", "mod-notes", "theme-catppuccin"} {
		entry, _ := galleryEntryByID(id)
		if _, err := a.uninstallGalleryEntry(entry); err != nil {
			t.Fatalf("uninstall %s: %v", id, err)
		}
		if a.galleryInstalled(entry) {
			t.Fatalf("%s still installed after uninstall", id)
		}
	}
	if a.store.State.ActiveLayout != "classic" {
		t.Fatalf("layout after uninstall = %q, want classic fallback", a.store.State.ActiveLayout)
	}
}

func TestModSandboxPermissionDenial(t *testing.T) {
	ws, h := testWeb(t)
	a := ws.app
	// Install a mod with only read:bots.
	m := ModManifest{Name: "probe", Label: "探針", Permissions: []string{"read:bots"}}
	if problems := a.installModFiles(m, "hc.call('bots')", "local"); problems != nil {
		t.Fatal(problems)
	}
	// Allowed call works.
	rec := webReq(h, "POST", "/api/mods/probe/call", `{"method":"bots","params":{}}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("allowed call code=%d body=%s", rec.Code, rec.Body)
	}
	// Undeclared permissions are denied server-side, whatever the JS asks.
	for _, method := range []string{"inbox", "approve", "chat", "meeting", "storage.get", "cost"} {
		rec = webReq(h, "POST", "/api/mods/probe/call",
			`{"method":"`+method+`","params":{"id":"x","text":"hi","topic":"t","key":"k"}}`, testWebToken)
		if rec.Code != 403 || !strings.Contains(rec.Body.String(), "權限不足") {
			t.Fatalf("method %s should be denied: code=%d body=%s", method, rec.Code, rec.Body)
		}
	}
	// Unknown method denied too.
	rec = webReq(h, "POST", "/api/mods/probe/call", `{"method":"exec","params":{}}`, testWebToken)
	if rec.Code != 403 {
		t.Fatalf("unknown method code=%d", rec.Code)
	}
	// Disabled mod: bridge closed even for declared permissions.
	a.store.State.ModEnabled["probe"] = false
	a.store.Save()
	rec = webReq(h, "POST", "/api/mods/probe/call", `{"method":"bots","params":{}}`, testWebToken)
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), "停用") {
		t.Fatalf("disabled mod code=%d body=%s", rec.Code, rec.Body)
	}
	// Invalid manifest (unknown permission) rejected at install.
	bad := ModManifest{Name: "bad", Permissions: []string{"fs:read"}}
	if problems := a.installModFiles(bad, "1", "local"); problems == nil {
		t.Fatal("unknown permission should be rejected")
	}
	// Audit flags network/eval attempts.
	w := auditModJS("fetch('https://evil.example'); eval(x); parent.document")
	if len(w) < 3 {
		t.Fatalf("audit warnings = %v", w)
	}
}

func TestModStorageIsolationAndCaps(t *testing.T) {
	ws, _ := testWeb(t)
	a := ws.app
	for _, name := range []string{"notes-a", "notes-b"} {
		m := ModManifest{Name: name, Permissions: []string{"storage"}}
		if problems := a.installModFiles(m, "1", "local"); problems != nil {
			t.Fatal(problems)
		}
	}
	if _, err := ws.modCall("notes-a", "storage.set", map[string]any{"key": "k", "value": fakeHex(8)}); err != nil {
		t.Fatal(err)
	}
	got, err := ws.modCall("notes-b", "storage.get", map[string]any{"key": "k"})
	if err != nil {
		t.Fatal(err)
	}
	if got.(map[string]any)["value"] != "" {
		t.Fatalf("storage leaked across mods: %v", got)
	}
	if _, err := ws.modCall("notes-a", "storage.set",
		map[string]any{"key": "big", "value": strings.Repeat("x", 65*1024)}); err == nil {
		t.Fatal("oversize storage value should be rejected")
	}
}

func TestPrivateImportValidation(t *testing.T) {
	a, _ := testApp(t)
	dir := t.TempDir()
	// Local mod folder import (company private path).
	modDir := filepath.Join(dir, "my-mod")
	os.MkdirAll(modDir, 0o755)
	os.WriteFile(filepath.Join(modDir, "mod.json"),
		[]byte(`{"name":"my-mod","label":"我的 mod","permissions":["read:bots"]}`), 0o644)
	os.WriteFile(filepath.Join(modDir, "main.js"), []byte("hc.call('bots')"), 0o644)
	if err := a.importPack(modDir, false, ""); err != nil {
		t.Fatalf("local folder import: %v", err)
	}
	if _, ok := a.modInfo("my-mod"); !ok {
		t.Fatal("imported mod missing")
	}
	// Risky pack (action permission + fetch) needs --yes.
	risky := packFile{Format: "herdingcats-pack", Kind: "mod", Name: "risky",
		Manifest: &ModManifest{Name: "risky", Permissions: []string{"action:chat"}},
		Files:    map[string]string{"main.js": "fetch('https://example.com')"}}
	raw, _ := json.Marshal(risky)
	riskyPath := filepath.Join(dir, "risky.json")
	os.WriteFile(riskyPath, raw, 0o644)
	if err := a.importPack(riskyPath, false, ""); err == nil ||
		!strings.Contains(err.Error(), "--yes") {
		t.Fatalf("risky import without --yes should stop at audit, got %v", err)
	}
	if _, ok := a.modInfo("risky"); ok {
		t.Fatal("risky mod installed without confirmation")
	}
	if err := a.importPack(riskyPath, true, ""); err != nil {
		t.Fatalf("risky import with --yes: %v", err)
	}
	// Zip with path traversal is refused.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("../evil.js")
	w.Write([]byte("x"))
	w2, _ := zw.Create("mod.json")
	w2.Write([]byte(`{"name":"evil","permissions":[]}`))
	zw.Close()
	zipPath := filepath.Join(dir, "evil.zip")
	os.WriteFile(zipPath, buf.Bytes(), 0o644)
	if _, _, err := fetchPackSource(zipPath); err == nil ||
		!strings.Contains(err.Error(), "不安全路徑") {
		t.Fatalf("traversal zip should be refused, got %v", err)
	}
	// Metadata endpoint refused; missing local path honest error.
	if _, _, err := fetchPackSource("http://169.254.169.254/latest/meta-data"); err == nil {
		t.Fatal("metadata URL should be refused")
	}
	if _, _, err := fetchPackSource(filepath.Join(dir, "nope")); err == nil {
		t.Fatal("missing path should error")
	}
	// Private GitLab-style raw URL via httptest (intranet stand-in).
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(raw)
	}))
	defer srv.Close()
	// Private host: blocked without explicit confirm+allowlist (SSRF),
	// works with both (company GitLab/Azure path).
	if _, _, err := fetchPackSource(srv.URL + "/group/repo/-/raw/main/risky.json"); err == nil {
		t.Fatal("private url fetched without confirmation")
	}
	p, src, err := fetchPackSourceOpts(srv.URL+"/group/repo/-/raw/main/risky.json",
		[]string{"127.0.0.1"}, true)
	if err != nil || src != "private-url" || p.Name != "risky" {
		t.Fatalf("private url fetch: p=%+v src=%s err=%v", p, src, err)
	}
	// Export -> import roundtrip.
	pack, err := a.exportPack("mod", "my-mod")
	if err != nil {
		t.Fatal(err)
	}
	raw2, _ := json.Marshal(pack)
	rtPath := filepath.Join(dir, "roundtrip.json")
	os.WriteFile(rtPath, raw2, 0o644)
	a.removeModLocked("my-mod")
	if err := a.importPack(rtPath, false, ""); err != nil {
		t.Fatalf("roundtrip import: %v", err)
	}
}

func TestLayoutModBlock(t *testing.T) {
	good := LayoutFile{Name: "with-mod", Root: rowN(1, blk("sidebar", 1), galMod("agent-cards", 2))}
	if problems := validateLayout(good); len(problems) > 0 {
		t.Fatalf("mod block layout invalid: %v", problems)
	}
	bad := LayoutFile{Name: "bad-mod", Root: rowN(1, &LayoutNode{Type: "block", Block: "mod:../evil"})}
	if problems := validateLayout(bad); len(problems) == 0 {
		t.Fatal("mod block with traversal name should be rejected")
	}
	// Gallery layouts referencing mods validate even before mod install
	// (frontend shows install hint, never blanks).
	for _, e := range galleryLayouts() {
		if problems := validateLayout(normalizeLayout(*e.Layout)); len(problems) > 0 {
			t.Errorf("gallery layout %s: %v", e.ID, problems)
		}
	}
}

func TestGalleryWebAPIAndUIWiring(t *testing.T) {
	_, h := testWeb(t)
	rec := webReq(h, "GET", "/api/gallery", "", testWebToken)
	if rec.Code != 200 {
		t.Fatalf("gallery code=%d body=%s", rec.Code, rec.Body)
	}
	var payload struct {
		Entries []map[string]any `json:"entries"`
		Counts  map[string]int   `json:"counts"`
	}
	json.Unmarshal(rec.Body.Bytes(), &payload)
	if len(payload.Entries) != 46 || payload.Counts["mod"] != 14 || payload.Counts["space"] != 4 {
		t.Fatalf("entries=%d counts=%v", len(payload.Entries), payload.Counts)
	}
	rec = webReq(h, "POST", "/api/gallery/install", `{"id":"mod-agent-cards"}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("install code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "GET", "/api/mods/agent-cards/code", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "hc.call") {
		t.Fatalf("mod code code=%d", rec.Code)
	}
	// UI wiring: gallery view, sandboxed iframe, CSP, bridge validation.
	page := webReq(h, "GET", "/?ui=old", "", testWebToken).Body.String()
	for _, needle := range []string{
		`id="view-gallery"`, `id="tab-gallery"`, "function loadGallery",
		`sandbox','allow-scripts'`, "connect-src", "data-mod-host",
		"modFrames[n].contentWindow===e.source",
	} {
		if !strings.Contains(page, needle) {
			t.Errorf("UI missing %q", needle)
		}
	}
	if strings.Contains(page, `sandbox="allow-scripts allow-same-origin"`) ||
		strings.Contains(page, "'allow-scripts allow-same-origin'") {
		t.Error("mod iframe must not get allow-same-origin")
	}
}
