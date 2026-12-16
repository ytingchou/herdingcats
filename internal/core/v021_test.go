package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNeedsYouClassification(t *testing.T) {
	a, _ := testApp(t)
	a.addInboxItem(&InboxItem{Kind: "failed", BotID: "assistant", Title: "Task failed"})
	a.addInboxItem(&InboxItem{Kind: "patrol", BotID: "assistant", Title: "巡視建議"})
	a.addInboxItem(&InboxItem{Kind: "approval", BotID: "assistant", Title: "刪除舊檔案", Body: "delete files"})
	if got := a.needsYouCount(); got != 1 {
		t.Fatalf("needsYou=%d want 1 (only blocking)", got)
	}
	// Dedupe within cooldown.
	a.addInboxItem(&InboxItem{Kind: "failed", BotID: "assistant", Title: "Task failed"})
	n := 0
	for _, it := range a.store.State.Inbox {
		if it.Title == "Task failed" {
			n++
			if it.Count < 1 {
				t.Fatal("dedupe count not incremented")
			}
		}
	}
	if n != 1 {
		t.Fatalf("deduped items=%d want 1", n)
	}
	// Expire stale informational.
	for _, it := range a.store.State.Inbox {
		if it.Kind == "patrol" {
			it.ExpiresAt = time.Now().Add(-time.Hour)
		}
	}
	a.expireStaleInbox()
	for _, it := range a.store.State.Inbox {
		if it.Kind == "patrol" && it.Status != "expired" {
			t.Fatal("stale informational not expired")
		}
	}
}

func TestPolicyMemoryAutoAnswer(t *testing.T) {
	a, _ := testApp(t)
	a.rememberPolicy("assistant", "destructive", "allow")
	it := a.addInboxItem(&InboxItem{Kind: "approval", BotID: "assistant", Title: "刪除暫存", Body: "delete tmp"})
	if it.Status != "approved" {
		t.Fatalf("remembered allow not applied: %s", it.Status)
	}
	a.rememberPolicy("assistant", "external-send", "deny")
	it = a.addInboxItem(&InboxItem{Kind: "approval", BotID: "assistant", Title: "寄出信件", Body: "send email"})
	if it.Status != "rejected" {
		t.Fatalf("remembered deny not applied: %s", it.Status)
	}
	if got := a.needsYouCount(); got != 0 {
		t.Fatalf("needsYou=%d want 0", got)
	}
}

func TestACPPermissionFlowFakeServer(t *testing.T) {
	a, _ := testApp(t)
	// Read-only auto-allow, no needs-you.
	p := acpPermissionParams{SessionID: "s1"}
	p.ToolCall.ToolCallID = "c1"
	p.ToolCall.Title = "Read file"
	p.ToolCall.Kind = "read"
	p.Options = []acpOption{{OptionID: "o1", Kind: "allow_once"}, {OptionID: "o2", Kind: "reject_once"}}
	opt, human := a.acpPermissionDecision("assistant", p)
	if human || opt != "o1" {
		t.Fatalf("read-only opt=%s human=%v", opt, human)
	}
	// Destructive needs human once, then remembered policy auto-answers.
	p.ToolCall.ToolCallID = "c2"
	p.ToolCall.Title = "刪除檔案"
	p.ToolCall.Kind = "delete"
	_, human = a.acpPermissionDecision("assistant", p)
	if !human {
		t.Fatal("destructive should need human")
	}
	a.rememberPolicy("assistant", "destructive", "allow")
	opt, human = a.acpPermissionDecision("assistant", p)
	if human || opt != "o1" {
		t.Fatalf("remembered opt=%s human=%v", opt, human)
	}
	// Fake ACP server end-to-end.
	script := filepath.Join(t.TempDir(), "fake-acp.sh")
	os.WriteFile(script, []byte("#!/bin/sh\nwhile IFS= read -r line; do\n case \"$line\" in\n *initialize*) echo '{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"protocolVersion\":1}}';;\n *session/new*) echo '{\"jsonrpc\":\"2.0\",\"id\":2,\"result\":{\"sessionId\":\"s1\"}}';;\n *session/prompt*) echo '{\"jsonrpc\":\"2.0\",\"method\":\"session/update\",\"params\":{\"sessionId\":\"s1\",\"update\":{\"sessionUpdate\":\"agent_message_chunk\",\"content\":{\"type\":\"text\",\"text\":\"hello acp\"}}}}'; echo '{\"jsonrpc\":\"2.0\",\"id\":3,\"result\":{\"stopReason\":\"end_turn\"}}';;\n esac\ndone\n"), 0o755)
	t.Setenv("HERDINGCATS_ACP_CMD", script)
	out, err := a.runACPOnce(context.Background(), "assistant", t.TempDir(), "hi")
	if err != nil || out != "hello acp" {
		t.Fatalf("acp out=%q err=%v", out, err)
	}
}
