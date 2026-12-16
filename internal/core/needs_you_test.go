package core

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// Regression (v0.6.3): sidebar badge showed 1 and home showed a decision
// card, but the 需要你 page was empty — home counted pending memory
// candidates, inbox page/health counted only inbox items. All surfaces
// must agree: home counts, GET /api/inbox, health inbox_open/needs_you,
// CLI count.
func TestNeedsYouUnifiedCounts(t *testing.T) {
	cases := []struct {
		name      string
		inbox     bool
		candidate bool
		want      int
	}{
		{"candidate only informational", false, true, 0},
		{"inbox only", true, false, 1},
		{"both candidate informational", true, true, 1},
		{"neither", false, false, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ws, h := testWeb(t)
			a := ws.app
			now := time.Now()
			if tc.inbox {
				a.store.State.Inbox = append(a.store.State.Inbox, &InboxItem{
					ID: "inbox-1", Kind: "approval", BotID: "architect",
					Title: "deploy?", Status: "open", CreatedAt: now})
			}
			if tc.candidate {
				a.store.State.MemoryCandidates = append(a.store.State.MemoryCandidates, &MemoryCandidate{
					ID: "cand-1", BotID: "assistant", Fact: "週報用繁體中文",
					Status: "pending", CreatedAt: now})
			}
			a.store.Save()

			// CLI / shared count
			if got := a.needsYouCount(); got != tc.want {
				t.Fatalf("needsYouCount=%d want %d", got, tc.want)
			}
			if got := a.openInboxCount(); got != tc.want {
				t.Fatalf("openInboxCount=%d want %d", got, tc.want)
			}
			// Home zone + counts
			home := a.buildHome()
			if home.Counts["needs_you"] != tc.want || len(home.NeedsYou) != tc.want {
				t.Fatalf("home needs_you=%d cards=%d want %d",
					home.Counts["needs_you"], len(home.NeedsYou), tc.want)
			}
			// Inbox page data: same items, candidate present with actions
			rec := webReq(h, "GET", "/api/inbox", "", testWebToken)
			if rec.Code != 200 {
				t.Fatalf("inbox code=%d body=%s", rec.Code, rec.Body)
			}
			var cards []HomeCard
			if err := json.Unmarshal(rec.Body.Bytes(), &cards); err != nil {
				t.Fatalf("inbox json: %v body=%s", err, rec.Body)
			}
			if len(cards) != tc.want {
				t.Fatalf("inbox cards=%d want %d body=%s", len(cards), tc.want, rec.Body)
			}
			kinds := map[string]bool{}
			for _, c := range cards {
				kinds[c.Kind] = true
				if len(c.Actions) == 0 {
					t.Fatalf("card %s/%s has no actions", c.Kind, c.ID)
				}
			}
			if kinds["candidate"] {
				t.Fatalf("candidate must not badge/appear in needs-you: %s", rec.Body)
			}
			if tc.inbox && !kinds["inbox"] {
				t.Fatalf("inbox item missing from inbox page data: %s", rec.Body)
			}
			// Health: inbox_open and needs_you carry the unified count
			rec = webReq(h, "GET", "/api/health", "", testWebToken)
			var health map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
				t.Fatalf("health json: %v", err)
			}
			if int(health["inbox_open"].(float64)) != tc.want ||
				int(health["needs_you"].(float64)) != tc.want {
				t.Fatalf("health inbox_open=%v needs_you=%v want %d",
					health["inbox_open"], health["needs_you"], tc.want)
			}
		})
	}
}

// Candidate approve from the inbox page wiring (growth endpoint) clears
// the unified count everywhere.
func TestNeedsYouCandidateApproveClearsCount(t *testing.T) {
	ws, h := testWeb(t)
	a := ws.app
	a.store.State.MemoryCandidates = append(a.store.State.MemoryCandidates, &MemoryCandidate{
		ID: "cand-1", BotID: "assistant", Fact: "週報用繁體中文",
		Status: "pending", CreatedAt: time.Now()})
	a.store.Save()
	if a.needsYouCount() != 0 {
		t.Fatal("precondition: candidate is informational, count 0")
	}
	rec := webReq(h, "POST", "/api/growth/candidates/cand-1", `{"action":"approve"}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("candidate approve code=%d body=%s", rec.Code, rec.Body)
	}
	if a.needsYouCount() != 0 {
		t.Fatalf("count after approve=%d want 0", a.needsYouCount())
	}
	rec = webReq(h, "GET", "/api/inbox", "", testWebToken)
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("inbox after approve=%s want []", rec.Body)
	}
}

// UI wiring: inbox page renders candidate cards and badge/title share
// one setter fed by the unified count.
func TestNeedsYouUIWiring(t *testing.T) {
	for _, want := range []string{
		"candActInbox", "setNeedsBadge(cards.length)",
		"setNeedsBadge(h.counts.needs_you)", "h.needs_you",
		"✅ 記住", "✖ 不要記",
	} {
		if !strings.Contains(webHTML, want) {
			t.Fatalf("web UI missing %q", want)
		}
	}
}
