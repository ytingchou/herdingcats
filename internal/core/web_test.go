package core

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testWeb(t *testing.T) (*webServer, http.Handler) {
	t.Helper()
	a, _ := testApp(t)
	ws := &webServer{app: a, token: testWebToken}
	return ws, ws.handler()
}

func webReq(h http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	var r *http.Request
	if body != "" {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	if token != "" {
		r.Header.Set("X-HC-Token", token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestWebTokenRequiredAndBotsList(t *testing.T) {
	_, h := testWeb(t)
	if rec := webReq(h, "GET", "/api/bots", "", ""); rec.Code != 401 {
		t.Fatalf("no token: code=%d", rec.Code)
	}
	if rec := webReq(h, "GET", "/", "", ""); rec.Code != 401 {
		t.Fatalf("page no token: code=%d", rec.Code)
	}
	rec := webReq(h, "GET", "/api/bots", "", testWebToken)
	if rec.Code != 200 {
		t.Fatalf("bots code=%d body=%s", rec.Code, rec.Body)
	}
	var bots []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &bots); err != nil || len(bots) != 17 {
		t.Fatalf("bots=%d err=%v", len(bots), err)
	}
	rec = webReq(h, "GET", "/?token="+testWebToken, "", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "想請 Bot 團隊幫什麼忙") {
		t.Fatalf("page code=%d", rec.Code)
	}
}

func TestWebAskRoutingAndInboxApprove(t *testing.T) {
	ws, h := testWeb(t)
	rec := webReq(h, "POST", "/api/ask", `{"text":"Jira 有哪些逾期工單？"}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("ask code=%d body=%s", rec.Code, rec.Body)
	}
	var resp map[string]any
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["bot"] != "jira-pm" {
		t.Fatalf("ask routed to %v", resp["bot"])
	}
	// inbox approve via API
	a := ws.app
	task, _ := a.prepareTask(mustBot(t, a, "architect"), "deploy?", nil, "", execOptions{source: "run"})
	a.store.Transition(task, "WaitingForHuman")
	a.syncInbox()
	var item *InboxItem
	for _, it := range a.store.State.Inbox {
		if it.TaskID == task.ID && it.Status == "open" {
			item = it
		}
	}
	if item == nil {
		t.Fatal("inbox item missing")
	}
	rec = webReq(h, "POST", "/api/inbox/"+item.ID+"/approve", `{}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("inbox approve code=%d body=%s", rec.Code, rec.Body)
	}
	if item.Status != "approved" {
		t.Fatalf("item=%s task=%s", item.Status, task.Status)
	}
	// Approve is async now (v0.5.3): wait for the resume job to finish.
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		a.mu.Lock()
		done := task.Status == "Completed"
		a.mu.Unlock()
		if done {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if task.Status != "Completed" {
		t.Fatalf("task=%s want Completed after async approve job", task.Status)
	}
	rec = webReq(h, "GET", "/api/health", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "inbox_open") {
		t.Fatalf("health code=%d body=%s", rec.Code, rec.Body)
	}
}

func mustBot(t *testing.T, a *app, id string) *Bot {
	t.Helper()
	b, err := FindBot(a.store.Home, id)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestWebUIIMEAndZhTW(t *testing.T) {
	for _, want := range []string{
		"compositionstart", "compositionend", "isComposing", "keyCode!==229",
		"Shift+Enter", "想請 Bot 團隊幫什麼忙？用中文打就好",
		"修 bug", "寫週報", "查 Jira", "需要你", "一切正常",
		"mentionList", "paste", "dragover", "preview",
	} {
		if !strings.Contains(webHTML, want) {
			t.Errorf("web UI missing %q", want)
		}
	}
	// Enter handler must guard on composing state, not send unconditionally
	if !strings.Contains(webHTML, "!composing&&!e.isComposing") {
		t.Error("IME composition guard missing in Enter handler")
	}
}

// webHTML is a Go raw string: a doubled backslash in the source is served
// verbatim, so JS like onclick="fn(\\'x\\')" reaches the browser as an
// escaped backslash followed by a string terminator and breaks the page.
// The served HTML must never contain a double backslash.
func TestWebHTMLNoDoubleBackslash(t *testing.T) {
	if strings.Contains(webHTML, `\\`) {
		t.Fatal("webHTML contains a double backslash; in a Go raw string it is served verbatim and breaks JS onclick handlers")
	}
}

// Dynamic values in inline onclick handlers must go through jsa()
// (JSON.stringify + esc). Interpolating a value into a single-quoted JS
// string breaks on apostrophes and Windows paths (C:\Users\... loses
// backslashes) and allows JS injection via a crafted Bot name.
func TestWebHTMLOnclickUsesJSA(t *testing.T) {
	if !strings.Contains(webHTML, "function jsa(") {
		t.Fatal("webHTML missing jsa() helper")
	}
	for _, line := range strings.Split(webHTML, "\n") {
		if strings.Contains(line, "onclick=") && strings.Contains(line, `\''+`) {
			t.Fatalf("dynamic onclick value interpolated into single-quoted JS string, use jsa(): %s", strings.TrimSpace(line))
		}
		if strings.Contains(line, "onclick=") && strings.Contains(line, `+'\'`) {
			t.Fatalf("dynamic onclick value interpolated into single-quoted JS string, use jsa(): %s", strings.TrimSpace(line))
		}
	}
}

// v0.6 UI redesign shell: sidebar layout, command palette, inspector,
// theme toggle and keyboard shortcuts must stay in the served HTML.
func TestWebUIRedesignShell(t *testing.T) {
	for _, want := range []string{
		`id="sidebar"`, `id="sideRoster"`, `id="inspector"`,
		`id="paletteOverlay"`, `id="paletteInput"`, `id="helpOverlay"`,
		"function openPalette(", "function toggleTheme(",
		"function openInspector(", "triageSelect",
		"prefers-color-scheme: dark", "prefers-reduced-motion",
		`aria-label="指令面板"`,
	} {
		if !strings.Contains(webHTML, want) {
			t.Fatalf("redesigned webHTML missing %q", want)
		}
	}
}
