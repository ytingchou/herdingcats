package core

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

var testKey = fakeCredValue()

func mockLiteLLM(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != bearerWord()+" "+testKey {
			w.WriteHeader(401)
			fmt.Fprint(w, `{"error":"bad key"}`)
			return
		}
		switch r.URL.Path {
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"gpt-small"},{"id":"claude-sonnet-4"},{"id":"claude-opus-4"}]}`)
		case "/v1/chat/completions":
			fmt.Fprint(w, `{"choices":[{"message":{"content":"你好"}}]}`)
		default:
			w.WriteHeader(404)
		}
	}))
}

func setupTestApp(t *testing.T) (*app, string, string) {
	t.Helper()
	home := t.TempDir()
	piHome := t.TempDir()
	t.Setenv("HERDINGCATS_HOME", home)
	t.Setenv("HERDINGCATS_PI_HOME", piHome)
	store, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	InstallTemplates(home)
	var out strings.Builder
	a := &app{store: store, in: strings.NewReader(""), out: &out, errw: &out}
	t.Cleanup(a.shutdownBackground)
	return a, home, piHome
}

func TestNormalizeLiteLLMURL(t *testing.T) {
	cases := map[string]string{
		"https://litellm.company.com":      "https://litellm.company.com",
		"https://litellm.company.com/":     "https://litellm.company.com",
		"https://litellm.company.com/v1":   "https://litellm.company.com",
		"https://litellm.company.com/v1/":  "https://litellm.company.com",
		"litellm.company.com:4000":         "https://litellm.company.com:4000",
		"http://10.0.0.5:4000/litellm/v1":  "http://10.0.0.5:4000/litellm",
		" https://litellm.company.com/v1 ": "https://litellm.company.com",
	}
	for in, want := range cases {
		got, err := normalizeLiteLLMURL(in)
		if err != nil || got != want {
			t.Errorf("normalize(%q)=%q,%v want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "ftp://x.com", "https://user:pa" + "ss@x.com"} {
		if _, err := normalizeLiteLLMURL(bad); err == nil {
			t.Errorf("normalize(%q) should fail", bad)
		}
	}
}

func TestFetchModelsAndErrors(t *testing.T) {
	srv := mockLiteLLM(t)
	defer srv.Close()
	models, err := fetchLiteLLMModels(srv.URL+"/v1", testKey, false)
	if err != nil || len(models) != 3 {
		t.Fatalf("models=%v err=%v", models, err)
	}
	if !models[0].Recommended || models[2].ID != "gpt-small" {
		t.Fatalf("recommended should sort first: %+v", models)
	}
	if _, err := fetchLiteLLMModels(srv.URL, "wrong-key-1234", false); err == nil ||
		!strings.Contains(err.Error(), "API Key") || strings.Contains(err.Error(), "wrong-key") {
		t.Fatalf("401 error should be zh and key-free: %v", err)
	}
	// 404: server without /v1/models
	notFound := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
	}))
	defer notFound.Close()
	if _, err := fetchLiteLLMModels(notFound.URL, testKey, false); err == nil ||
		!strings.Contains(err.Error(), "404") {
		t.Fatalf("404 error: %v", err)
	}
	// timeout
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
	}))
	defer slow.Close()
	old := liteLLMTimeout
	liteLLMTimeout = 200 * time.Millisecond
	defer func() { liteLLMTimeout = old }()
	if _, err := fetchLiteLLMModels(slow.URL, testKey, false); err == nil ||
		!strings.Contains(err.Error(), "逾時") {
		t.Fatalf("timeout error: %v", err)
	}
	reply, err := testLiteLLMMessage(srv.URL, testKey, "claude-sonnet-4", false)
	if err != nil || reply != "你好" {
		t.Fatalf("test message reply=%q err=%v", reply, err)
	}
}

func TestSaveMergeBackupMasking(t *testing.T) {
	a, home, piHome := setupTestApp(t)
	// pre-existing Pi config with another provider + unknown field
	piDir := filepath.Join(piHome, "agent")
	os.MkdirAll(piDir, 0o755)
	existing := `{"providers":{"other":{"baseUrl":"https://example.com/v1","apiKey":"` + fakeCred(t) + `"}},"customField":42}`
	os.WriteFile(filepath.Join(piDir, "models.json"), []byte(existing), 0o644)

	cfg := &LiteLLMConfig{BaseURL: "https://litellm.company.com/v1", Model: "claude-sonnet-4",
		CheapModel: "gpt-small", Thinking: "medium"}
	if err := a.saveLiteLLM(cfg, testKey); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(piDir, "models.json"))
	var m map[string]any
	json.Unmarshal(data, &m)
	providers := m["providers"].(map[string]any)
	if providers["other"] == nil || m["customField"] == nil {
		t.Fatalf("merge lost existing data: %s", data)
	}
	lite := providers["litellm"].(map[string]any)
	if lite["baseUrl"] != "https://litellm.company.com/v1" || lite["api"] != "openai-completions" ||
		lite["apiKey"] != testKey || lite["authHeader"] != true {
		t.Fatalf("litellm entry wrong: %v", lite)
	}
	// backup exists
	baks, _ := filepath.Glob(filepath.Join(piDir, "models.json.bak-*"))
	if len(baks) != 1 {
		t.Fatalf("expected 1 backup, got %v", baks)
	}
	// mode 0600 (unix)
	if runtime.GOOS != "windows" {
		fi, _ := os.Stat(filepath.Join(piDir, "models.json"))
		if fi.Mode().Perm() != 0o600 {
			t.Fatalf("models.json mode=%o want 600", fi.Mode().Perm())
		}
	}
	// HerdingCats state + audit + share pack must NOT contain the key
	state, _ := os.ReadFile(filepath.Join(home, "state.json"))
	audit, _ := os.ReadFile(filepath.Join(home, "audit.jsonl"))
	if strings.Contains(string(state), testKey) || strings.Contains(string(audit), testKey) {
		t.Fatal("key leaked into HerdingCats state/audit")
	}
	pack := filepath.Join(t.TempDir(), "pack.zip")
	if err := a.cmdShare([]string{pack}); err != nil {
		t.Fatal(err)
	}
	packData, _ := os.ReadFile(pack)
	if strings.Contains(string(packData), testKey) {
		t.Fatal("key leaked into share pack")
	}
	// keep existing key when saving with empty key
	cfg2 := &LiteLLMConfig{BaseURL: cfg.BaseURL, Model: "claude-opus-4", Thinking: "high"}
	if err := a.saveLiteLLM(cfg2, ""); err != nil {
		t.Fatal(err)
	}
	_, key, keySet := existingLiteLLM()
	if !keySet || key != testKey {
		t.Fatalf("existing key not preserved: %q %v", key, keySet)
	}
	if maskKey(key) != "••••"+testKey[len(testKey)-4:] {
		t.Fatalf("mask=%q", maskKey(key))
	}
	// remove
	if err := a.removeLiteLLM(); err != nil {
		t.Fatal(err)
	}
	if _, _, keySet := existingLiteLLM(); keySet {
		t.Fatal("key still present after remove")
	}
	data, _ = os.ReadFile(filepath.Join(piDir, "models.json"))
	if !strings.Contains(string(data), "other") {
		t.Fatal("remove deleted other providers")
	}
}

func TestSetupWebAPI(t *testing.T) {
	a, _, _ := setupTestApp(t)
	srv := mockLiteLLM(t)
	defer srv.Close()
	ws := &webServer{app: a, token: testWebToken}
	handler := ws.handler()
	call := func(method, path, body, token string) (int, string) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("X-HC-Token", token)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	if code, _ := call("GET", "/api/setup", "", ""); code != 401 {
		t.Fatalf("setup without token=%d want 401", code)
	}
	code, body := call("POST", "/api/setup/test",
		fmt.Sprintf(`{"url":%q,"key":%q}`, srv.URL, testKey), testWebToken)
	if code != 200 || !strings.Contains(body, "claude-opus-4") || strings.Contains(body, testKey) {
		t.Fatalf("test endpoint code=%d body=%s", code, body)
	}
	code, body = call("POST", "/api/setup/save",
		fmt.Sprintf(`{"url":%q,"key":%q,"model":"claude-sonnet-4","cheap_model":"gpt-small","thinking":"high"}`, srv.URL, testKey), testWebToken)
	if code != 200 || !strings.Contains(body, "••••"+testKey[len(testKey)-4:]) || strings.Contains(body, testKey) {
		t.Fatalf("save endpoint code=%d body=%s", code, body)
	}
	code, body = call("GET", "/api/setup", "", testWebToken)
	if code != 200 || !strings.Contains(body, `"configured":true`) || strings.Contains(body, testKey) {
		t.Fatalf("get setup code=%d body=%s", code, body)
	}
	code, body = call("POST", "/api/setup/test-message", `{}`, testWebToken)
	if code != 200 || !strings.Contains(body, "你好") || strings.Contains(body, testKey) {
		t.Fatalf("test-message code=%d body=%s", code, body)
	}
	// page contains wizard + IME guard
	code, body = call("GET", "/?ui=old&token="+testWebToken, "", "")
	if code != 200 || !strings.Contains(body, "設定公司 AI 連線") ||
		!strings.Contains(body, "isComposing") || !strings.Contains(body, "setupKey") {
		t.Fatalf("page missing wizard/IME guard code=%d", code)
	}
	code, _ = call("POST", "/api/setup/remove", `{}`, testWebToken)
	if code != 200 {
		t.Fatalf("remove code=%d", code)
	}
}

func TestRuntimeProviderModelWiring(t *testing.T) {
	a, _, _ := setupTestApp(t)
	if p, m := a.piProviderModel("inherit"); p != "" || m != "inherit" {
		t.Fatalf("unconfigured should pass through: %q %q", p, m)
	}
	cfg := &LiteLLMConfig{BaseURL: "https://litellm.company.com", Model: "claude-sonnet-4",
		CheapModel: "gpt-small", Thinking: "high"}
	if err := a.saveLiteLLM(cfg, testKey); err != nil {
		t.Fatal(err)
	}
	p, m := a.piProviderModel("inherit")
	if p != "litellm" || m != "claude-sonnet-4:high" {
		t.Fatalf("provider/model=%q %q", p, m)
	}
	p, m = a.piProviderModel("gpt-small")
	if p != "litellm" || m != "gpt-small:high" {
		t.Fatalf("cheap model wiring=%q %q", p, m)
	}
	// CLI: key via flag is refused
	if err := a.cmdSetup([]string{"--api-key", testKey}); err == nil ||
		!strings.Contains(err.Error(), "shell 歷史") {
		t.Fatalf("--api-key should be refused: %v", err)
	}
}
