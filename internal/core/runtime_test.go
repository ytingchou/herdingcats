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

// Fake Pi RPC fixture: speaks strict JSONL like the verified contract.
func writeFakePi(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "pi")
	script := `#!/bin/sh
# args must include --mode rpc
case "$*" in *"--mode rpc"*) ;; *) echo "missing --mode rpc" >&2; exit 2;; esac
while IFS= read -r line; do
  case "$line" in
    *'"type":"prompt"'*|*'"type": "prompt"'*)
      echo '{"type":"response","id":"herdingcats-1","success":true}'
      echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"Hello from fake Pi. "}}'
      echo '{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"Done."},"usage":{"input":120,"output":45,"cacheRead":10,"cost":{"total":0.003}}}'
      echo '{"type":"agent_end"}'
      ;;
  esac
done
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFakePiRPC(t *testing.T) {
	res, err := RunPiRPC("say hello", PiOptions{Binary: writeFakePi(t), Timeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Text, "Hello from fake Pi.") {
		t.Fatalf("text=%q", res.Text)
	}
	if res.Usage == nil || res.Usage.Source != "pi" || *res.Usage.InputTokens != 120 || *res.Usage.OutputTokens != 45 {
		t.Fatalf("usage=%+v", res.Usage)
	}
}

func TestFakeHerdrProbe(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "herdr")
	script := "#!/bin/sh\necho 'Usage: herdr <agent|pane|workspace|tab|worktree|session>'\n"
	os.WriteFile(path, []byte(script), 0o755)
	groups := HerdrCommandGroups(path)
	joined := strings.Join(groups, ",")
	for _, want := range []string{"agent", "pane", "workspace"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("groups=%v missing %s", groups, want)
		}
	}
	if strings.Contains(joined, "machine") {
		t.Fatalf("machine should not be reported: %v", groups)
	}
}

func TestJiraMockPagination(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/serverInfo") {
			json.NewEncoder(w).Encode(map[string]any{"version": "9.12.0", "deploymentType": "Server"})
			return
		}
		startAt := r.URL.Query().Get("startAt")
		var issues []any
		if startAt == "0" {
			for i := 1; i <= 2; i++ {
				issues = append(issues, map[string]any{"key": fmt.Sprintf("PROJ-%d", i),
					"fields": map[string]any{"summary": "s", "status": map[string]any{"name": "Open"}}})
			}
		} else {
			issues = append(issues, map[string]any{"key": "PROJ-3",
				"fields": map[string]any{"summary": "s3", "status": map[string]any{"name": "Done"}}})
		}
		json.NewEncoder(w).Encode(map[string]any{"total": 3, "issues": issues})
	}))
	defer server.Close()
	c := &JiraClient{BaseURL: server.URL, HTTP: server.Client()}
	info, err := c.ServerInfo()
	if err != nil || info["deploymentType"] != "Server" {
		t.Fatalf("info=%v err=%v", info, err)
	}
	issues, total, err := c.Search("project = PROJ", 2)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(issues) != 3 || issues[2].Key != "PROJ-3" {
		t.Fatalf("issues=%v total=%d", issues, total)
	}
}
