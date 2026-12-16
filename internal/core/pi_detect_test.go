package core

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const dummyPiKey = "sk" + "-dummy-exist" + "ing-pi-key-9999"
const dummyAuthSecret = "auth-secret-value-8888"

// fakePi installs a fake `pi` binary answering --version and --list-models.
func fakePi(t *testing.T, listOutput string) string {
	t.Helper()
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Skip("fake pi shell script is unix-only")
	}
	script := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--version\" ]; then echo 'pi 9.9.9'; exit 0; fi\n" +
		"if [ \"$1\" = \"--list-models\" ]; then cat <<'EOF'\n" + listOutput + "\nEOF\nexit 0; fi\n" +
		"echo unknown >&2; exit 1\n"
	path := filepath.Join(dir, "pi")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

func writeExistingPiConfig(t *testing.T, piHome string) (modelsPath, settingsPath, authPath string) {
	t.Helper()
	agent := filepath.Join(piHome, "agent")
	os.MkdirAll(agent, 0o755)
	modelsPath = filepath.Join(agent, "models.json")
	settingsPath = filepath.Join(agent, "settings.json")
	authPath = filepath.Join(agent, "auth.json")
	os.WriteFile(modelsPath, []byte(`{"providers":{"anthropic":{"name":"Anthropic","baseUrl":"https://api.example.com/v1?x=1","apiKey":"`+dummyPiKey+`","models":[{"id":"claude-sonnet-4","name":"Sonnet"}]},"openai":{"models":[{"id":"gpt-5"}]}}}`), 0o600)
	os.WriteFile(settingsPath, []byte(`{"defaultProvider":"anthropic","defaultModel":"claude-sonnet-4","defaultThinkingLevel":"medium","someSecretField":"should-not-surface"}`), 0o600)
	os.WriteFile(authPath, []byte(`{"anthropic":{"type":"api_key","key":"`+dummyAuthSecret+`"},"openai":{"type":"oauth","access":"`+dummyAuthSecret+`"}}`), 0o600)
	return modelsPath, settingsPath, authPath
}

func snapshotFiles(t *testing.T, paths ...string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		st, _ := os.Stat(p)
		out[p] = string(data) + "|" + st.ModTime().String()
	}
	return out
}

func TestParseListModels(t *testing.T) {
	models, partial := parseListModels("Provider Model Context Reasoning Images\n" +
		"anthropic claude-sonnet-4 200k yes yes\n" +
		"openai/gpt-5 400k\n" +
		"anthropic claude-opus-4 200k\n")
	if partial || len(models) != 3 {
		t.Fatalf("models=%+v partial=%v", models, partial)
	}
	if models[0].Provider != "anthropic" || models[2].Provider != "openai" {
		t.Fatalf("sorted/grouped wrong: %+v", models)
	}
	if _, partial := parseListModels("??? totally unknown format ???\nmore junk here"); !partial {
		t.Fatal("unknown format should be partial")
	}
}

func TestExistingPiDetectionSafety(t *testing.T) {
	a, _, piHome := setupTestApp(t)
	fakePi(t, "anthropic claude-sonnet-4 200k yes\nanthropic claude-haiku-4 200k\nopenai gpt-5 400k")
	mp, sp, ap := writeExistingPiConfig(t, piHome)
	before := snapshotFiles(t, mp, sp, ap)
	t.Setenv("ANTHROPIC_API_KEY", dummyPiKey)

	d := a.detectExistingPi(true)
	if !d.Installed || !d.Configured {
		t.Fatalf("detection: %+v", d)
	}
	if d.DefaultProvider != "anthropic" || d.DefaultModel != "claude-sonnet-4" {
		t.Fatalf("defaults: %+v", d)
	}
	if len(d.Models) != 3 {
		t.Fatalf("models=%+v", d.Models)
	}
	blob, _ := json.Marshal(d)
	for _, secret := range []string{dummyPiKey, dummyAuthSecret, "should-not-surface", "api.example.com/v1"} {
		if strings.Contains(string(blob), secret) {
			t.Fatalf("detection leaked %q: %s", secret, blob)
		}
	}
	if len(d.AuthProviders) != 2 || len(d.EnvKeys) == 0 {
		t.Fatalf("auth/env names: %+v", d)
	}
	// cache: second detect without refresh reuses models
	d2 := a.detectExistingPi(false)
	if !d2.FromCache || len(d2.Models) != 3 {
		t.Fatalf("cache: %+v", d2)
	}
	after := snapshotFiles(t, mp, sp, ap)
	for p := range before {
		if before[p] != after[p] {
			t.Fatalf("Pi file modified by detection: %s", p)
		}
	}
}

func TestUseExistingPiFlowAndRuntime(t *testing.T) {
	a, _, piHome := setupTestApp(t)
	fakePi(t, "anthropic claude-sonnet-4 200k\nanthropic claude-haiku-4 200k")
	mp, sp, ap := writeExistingPiConfig(t, piHome)
	before := snapshotFiles(t, mp, sp, ap)

	// CLI flag flow
	if err := a.cmdSetup([]string{"--use-existing-pi", "--provider", "anthropic",
		"--model", "claude-sonnet-4", "--cheap-model", "anthropic/claude-haiku-4", "--thinking", "high"}); err != nil {
		t.Fatal(err)
	}
	if a.aiSource() != "existing-pi" || !a.aiConfigured() {
		t.Fatalf("source=%q configured=%v", a.aiSource(), a.aiConfigured())
	}
	provider, model := a.piProviderModel("inherit")
	if provider != "anthropic" || model != "claude-sonnet-4:high" {
		t.Fatalf("runtime args provider=%q model=%q", provider, model)
	}
	provider, model = a.piProviderModel("anthropic/claude-haiku-4")
	if provider != "anthropic" || model != "claude-haiku-4:high" {
		t.Fatalf("cheap runtime args provider=%q model=%q", provider, model)
	}
	// setup show: no secrets
	out := a.out.(*strings.Builder)
	out.Reset()
	if err := a.cmdSetup([]string{"show"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "現有的 Pi") || strings.Contains(out.String(), dummyPiKey) {
		t.Fatalf("setup show: %s", out.String())
	}
	// pi models CLI
	out.Reset()
	if err := a.cmdPi([]string{"models"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "anthropic/claude-sonnet-4") ||
		strings.Contains(out.String(), dummyPiKey) || strings.Contains(out.String(), dummyAuthSecret) {
		t.Fatalf("pi models output unsafe/incomplete: %s", out.String())
	}
	// Pi files untouched
	after := snapshotFiles(t, mp, sp, ap)
	for p := range before {
		if before[p] != after[p] {
			t.Fatalf("Pi file modified by use-existing flow: %s", p)
		}
	}
	// state file has no secrets
	state, _ := os.ReadFile(filepath.Join(a.store.Home, "state.json"))
	if strings.Contains(string(state), dummyPiKey) || strings.Contains(string(state), dummyAuthSecret) {
		t.Fatal("secret in HerdingCats state")
	}

	// Pi-default mode: no provider/model flags
	if err := a.cmdSetup([]string{"--use-pi-default"}); err != nil {
		t.Fatal(err)
	}
	if provider, model := a.piProviderModel("inherit"); provider != "" || model != "" {
		t.Fatalf("pi-default should pass no flags, got %q %q", provider, model)
	}
	// remove clears selection only
	if err := a.cmdSetup([]string{"remove", "--yes"}); err != nil {
		t.Fatal(err)
	}
	if a.aiSource() != "" {
		t.Fatalf("source after remove=%q", a.aiSource())
	}
	after = snapshotFiles(t, mp, sp, ap)
	for p := range before {
		if before[p] != after[p] {
			t.Fatalf("Pi file modified by remove: %s", p)
		}
	}
}

func TestExistingPiWebAPI(t *testing.T) {
	a, _, piHome := setupTestApp(t)
	fakePi(t, "anthropic claude-sonnet-4 200k")
	writeExistingPiConfig(t, piHome)
	ws := &webServer{app: a, token: "test-token"}
	srv := httptest.NewServer(ws.handler())
	defer srv.Close()
	do := func(method, path, body string) (int, string) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		req.Header.Set("X-HC-Token", "test-token")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		buf := make([]byte, 1<<20)
		n, _ := resp.Body.Read(buf)
		return resp.StatusCode, string(buf[:n])
	}
	code, body := do("GET", "/api/welcome", "")
	if code != 200 || !strings.Contains(body, `"configured":true`) ||
		strings.Contains(body, dummyPiKey) || strings.Contains(body, dummyAuthSecret) {
		t.Fatalf("welcome %d %s", code, body)
	}
	code, body = do("GET", "/api/setup", "")
	if code != 200 || !strings.Contains(body, "claude-sonnet-4") ||
		strings.Contains(body, dummyPiKey) || strings.Contains(body, dummyAuthSecret) {
		t.Fatalf("setup GET %d %s", code, body)
	}
	code, body = do("POST", "/api/setup/use-existing",
		`{"provider":"anthropic","model":"claude-sonnet-4","thinking":"medium"}`)
	if code != 200 || !strings.Contains(body, `"source":"existing-pi"`) {
		t.Fatalf("use-existing %d %s", code, body)
	}
	code, body = do("GET", "/api/health", "")
	if code != 200 || !strings.Contains(body, `"ai_source":"existing-pi"`) ||
		!strings.Contains(body, `"demo":false`) {
		t.Fatalf("health %d %s", code, body)
	}
	// UI contains two-option wizard + existing picker
	for _, want := range []string{"使用現有的 Pi 設定（推薦）", "existingModelList", "直接用 Pi 預設", "設定公司 AI 連線（LiteLLM）"} {
		if !strings.Contains(webHTML, want) {
			t.Fatalf("web UI missing %q", want)
		}
	}
}
