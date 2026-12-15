package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWebWelcomeAndPreset(t *testing.T) {
	_, h := testWeb(t)
	rec := webReq(h, "GET", "/api/welcome", "", "test-token")
	if rec.Code != 200 {
		t.Fatalf("welcome code=%d body=%s", rec.Code, rec.Body)
	}
	var w struct {
		Show    bool `json:"show"`
		Presets []struct {
			Name, Label string
		} `json:"presets"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &w); err != nil || !w.Show || len(w.Presets) != 6 {
		t.Fatalf("welcome=%+v err=%v", w, err)
	}
	// preset picker applies a preset
	rec = webReq(h, "POST", "/api/preset", `{"name":"java-dev"}`, "test-token")
	if rec.Code != 200 {
		t.Fatalf("preset code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "POST", "/api/preset", `{"name":"nope"}`, "test-token")
	if rec.Code != 400 {
		t.Fatalf("bad preset code=%d", rec.Code)
	}
	// dismiss is remembered server-side
	rec = webReq(h, "POST", "/api/welcome/dismiss", `{}`, "test-token")
	if rec.Code != 200 {
		t.Fatalf("dismiss code=%d", rec.Code)
	}
	rec = webReq(h, "GET", "/api/welcome", "", "test-token")
	json.Unmarshal(rec.Body.Bytes(), &w)
	if w.Show {
		t.Fatal("welcome still shows after dismiss")
	}
	// page contains welcome card + IME guard
	rec = webReq(h, "GET", "/?token=test-token", "", "")
	for _, s := range []string{"歡迎來到貓咪團隊", "練習模式", "isComposing", "presetChips"} {
		if !strings.Contains(rec.Body.String(), s) {
			t.Fatalf("page missing %q", s)
		}
	}
}

func TestQuickstartCommand(t *testing.T) {
	a, buf := testApp(t)
	if err := a.cmdQuickstart([]string{"--no-open"}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, s := range []string{"start.bat", "1️⃣", "2️⃣", "3️⃣"} {
		if !strings.Contains(out, s) {
			t.Fatalf("quickstart output missing %q:\n%s", s, out)
		}
	}
}

func TestStartAndInstallScripts(t *testing.T) {
	root := filepath.Join("..", "..")
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return string(b)
	}
	bat := read("start.bat")
	for _, s := range []string{"herdingcats.exe", "where go", "winget install --id GoLang.Go", "set /p", "pause", "chcp 65001"} {
		if !strings.Contains(bat, s) {
			t.Fatalf("start.bat missing %q", s)
		}
	}
	sh := read("start.sh")
	for _, s := range []string{"command -v go", "go build", "herdingcats open", "read -r"} {
		if !strings.Contains(sh, s) {
			t.Fatalf("start.sh missing %q", s)
		}
	}
	ps1 := read("install.ps1")
	for _, s := range []string{"NoOpen", "winget install --id GoLang.Go", "HerdingCats 貓咪團隊.lnk", "Start-Process"} {
		if !strings.Contains(ps1, s) {
			t.Fatalf("install.ps1 missing %q", s)
		}
	}
	ish := read("install.sh")
	for _, s := range []string{"--no-open", "HerdingCats 貓咪團隊.desktop", "herdingcats\" open"} {
		if !strings.Contains(ish, s) {
			t.Fatalf("install.sh missing %q", s)
		}
	}
	for _, name := range []string{"QUICKSTART.zh-TW.md", "QUICKSTART.md"} {
		if !strings.Contains(read(name), "start.bat") {
			t.Fatalf("%s missing start.bat", name)
		}
	}
}

func TestParityScriptsAndDesktop(t *testing.T) {
	root := filepath.Join("..", "..")
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return string(b)
	}
	desktop := read("HerdingCats.desktop")
	for _, s := range []string{"[Desktop Entry]", "%k", "sh ./start.sh", "Terminal=true"} {
		if !strings.Contains(desktop, s) {
			t.Fatalf("HerdingCats.desktop missing %q", s)
		}
	}
	for _, name := range []string{"start.sh", "install.sh"} {
		body := read(name)
		for _, s := range []string{"apt-get", "dnf", "pacman", "zypper", "brew", "arm64", "amd64", "chmod +x", "uname -m"} {
			if !strings.Contains(body, s) {
				t.Fatalf("%s missing %q", name, s)
			}
		}
	}
	if !strings.Contains(read("install.sh"), ".local/share/applications") {
		t.Fatal("install.sh missing app-menu shortcut")
	}
	bat := read("start.bat")
	for _, s := range []string{"PROCESSOR_ARCHITECTURE", "ARM64", "herdingcats-windows-arm64.exe"} {
		if !strings.Contains(bat, s) {
			t.Fatalf("start.bat missing %q", s)
		}
	}
	for _, name := range []string{"QUICKSTART.zh-TW.md", "QUICKSTART.md"} {
		body := read(name)
		for _, s := range []string{"start.bat", "HerdingCats.desktop", "SmartScreen", "sh start.sh"} {
			if !strings.Contains(body, s) {
				t.Fatalf("%s missing %q", name, s)
			}
		}
	}
}

func TestNoBrowserAndSSHDetection(t *testing.T) {
	t.Setenv("HERDINGCATS_NO_BROWSER", "1")
	if shouldOpenBrowser(map[string]string{}) {
		t.Fatal("HERDINGCATS_NO_BROWSER=1 should suppress browser")
	}
	t.Setenv("HERDINGCATS_NO_BROWSER", "")
	if !shouldOpenBrowser(map[string]string{}) {
		t.Fatal("default should open browser")
	}
	if shouldOpenBrowser(map[string]string{"no-browser": "true"}) {
		t.Fatal("--no-browser should suppress browser")
	}
	t.Setenv("SSH_CONNECTION", "10.0.0.1 1234 10.0.0.2 22")
	if !isSSHSession() {
		t.Fatal("SSH_CONNECTION should be detected")
	}
	t.Setenv("SSH_CONNECTION", "")
	t.Setenv("SSH_TTY", "")
	if isSSHSession() {
		t.Fatal("no SSH env should not be SSH session")
	}
}
