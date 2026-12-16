package core

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func convTestApp(t *testing.T) *app {
	t.Helper()
	store, err := openStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	return &app{store: store, in: strings.NewReader(""), out: &out, errw: &out}
}

func TestConversationPersistenceBackfillPagination(t *testing.T) {
	a := convTestApp(t)
	now := time.Now()
	a.store.State.Jobs = []*Job{
		{ID: "job-1", BotID: "assistant", Objective: "第一個問題", PartialText: "第一個回答", Status: "done", StartedAt: now},
		{ID: "job-2", BotID: "assistant", Objective: "第二個問題", PartialText: "串流中", Status: "running", StartedAt: now.Add(time.Minute)},
	}
	a.mu.Lock()
	if !a.backfillConversationsLocked() {
		t.Fatal("backfill should change")
	}
	if a.backfillConversationsLocked() {
		t.Fatal("backfill must be idempotent")
	}
	conv := a.activeConversationLocked("assistant", "")
	conv.Draft = "打到一半"
	a.store.Save()
	convID := conv.ID
	a.mu.Unlock()

	// Simulate restart: reopen store, history + draft + running job survive.
	store2, err := openStoreAt(a.store.Home)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	a2 := &app{store: store2, in: strings.NewReader(""), out: &out, errw: &out}
	ws := &webServer{app: a2}
	rec := httptest.NewRecorder()
	ws.conversationsAPI(rec, httptest.NewRequest("GET", "/api/conversations/"+convID+"?limit=2", nil), "conversations/"+convID)
	var resp struct {
		Conversation map[string]any `json:"conversation"`
		Messages     []*ChatMessage `json:"messages"`
		HasOlder     bool           `json:"has_older"`
		RunningJob   map[string]any `json:"running_job"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Messages) != 2 || !resp.HasOlder {
		t.Fatalf("pagination: %+v", resp)
	}
	if resp.Conversation["draft"] != "打到一半" {
		t.Fatalf("draft lost: %v", resp.Conversation)
	}
	if resp.RunningJob == nil || resp.RunningJob["id"] != "job-2" {
		t.Fatalf("running job reconnect: %v", resp.RunningJob)
	}
	// Older page via before cursor.
	rec = httptest.NewRecorder()
	ws.conversationsAPI(rec, httptest.NewRequest("GET", "/api/conversations/"+convID+"?limit=2&before="+resp.Messages[0].ID, nil), "conversations/"+convID)
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if len(resp.Messages) != 2 || resp.Messages[0].Body != "第一個問題" {
		t.Fatalf("older page: %+v", resp.Messages)
	}
	// Search + archive.
	rec = httptest.NewRecorder()
	ws.conversationsAPI(rec, httptest.NewRequest("GET", "/api/conversations?bot=assistant&q=第一個回答", nil), "conversations")
	if !strings.Contains(rec.Body.String(), convID) {
		t.Fatalf("search: %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	ws.conversationsAPI(rec, httptest.NewRequest("POST", "/api/conversations/"+convID+"/archive", strings.NewReader(`{"archived":true}`)), "conversations/"+convID+"/archive")
	rec = httptest.NewRecorder()
	ws.conversationsAPI(rec, httptest.NewRequest("GET", "/api/conversations?bot=assistant", nil), "conversations")
	if strings.Contains(rec.Body.String(), convID) {
		t.Fatal("archived conversation still listed")
	}
}

func TestPerfWiringOfficeOffAndPolling(t *testing.T) {
	js, err := os.ReadFile("assets/web.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(js)
	for _, want := range []string{
		"office OFF by default", "restoreConversation", "hc-view",
		"loadHealth()},30000", "pollLayout()},15000", "loadHome()},15000",
		"lastHomeJSON", "conversation_id:currentConv",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("web.js missing %q", want)
		}
	}
	if strings.Contains(s, "pollLayout()},3000") || strings.Contains(s, "loadHome()},5000") {
		t.Fatal("old aggressive polling remains")
	}
}

func TestMinimalBotsAndDeliverableDecision(t *testing.T) {
	st := &State{}
	for _, id := range []string{"assistant", "weekly-reporter", "cat-helper"} {
		if !botEnabled(st, id) {
			t.Fatalf("%s must be enabled by default", id)
		}
	}
	if botEnabled(st, "architect") {
		t.Fatal("architect must be hidden by default")
	}
	st.EnabledBots = map[string]bool{"assistant": true, "weekly-reporter": true, "cat-helper": true, "architect": true}
	if !botEnabled(st, "architect") {
		t.Fatal("re-enabled bot must show")
	}
	cases := []struct{ obj, res, want string }{
		{"陪我聊聊今天的心情", "好啊，今天過得如何？", "chat"},
		{"幫我寫一份週報報告", "# 週報\n\n## 完成\n- A\n\n## 下週\n- B", "artifact"},
		{"幫我追蹤專案進度，每天更新", "好的", "space"},
		{"做一個 sprint 看板管理任務", "好的", "space"},
		{"寫一段程式碼", "這是程式：\n```go\npackage main\nfunc main() { println(\"hello world, this is a long enough code block to extract\") }\n```", "artifact"},
	}
	for _, c := range cases {
		if got := decideOutput(c.obj, c.res); got.Kind != c.want || got.Reason == "" {
			t.Fatalf("decideOutput(%q) = %+v, want %s", c.obj, got, c.want)
		}
	}
	// Chat replies must not become artifacts; deliverables must.
	a := convTestApp(t)
	bot := &Bot{ID: "assistant"}
	chat := &Task{ID: "t1", Objective: "陪我聊聊"}
	a.captureArtifact(bot, chat, "好啊，今天如何？")
	if len(a.store.State.Artifacts) != 0 || chat.OutputKind != "chat" {
		t.Fatalf("chat captured as artifact: %+v", chat)
	}
	doc := &Task{ID: "t2", Objective: "幫我寫報告"}
	a.captureArtifact(bot, doc, "# 報告\n\n內容")
	if len(a.store.State.Artifacts) != 1 || doc.OutputKind != "artifact" {
		t.Fatalf("deliverable not captured: %+v", doc)
	}
}
