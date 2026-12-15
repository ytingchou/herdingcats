package core

// Unified "needs you" definition (v0.6.3 bug fix).
//
// Root cause of the reported bug: the sidebar badge / home zone counted
// open inbox items PLUS pending memory candidates, while the inbox page
// (GET /api/inbox) and /api/health (inbox_open) counted only inbox items.
// A lone pending candidate showed badge "1" on the sidebar and a card on
// home, but the 需要你 page was empty and health said 0.
//
// One definition everywhere now: needs-you = open inbox items + pending
// memory candidates. (今日建議 suggestions and goal confirmations are
// deliberately NOT counted: they live in their own zones/pages and were
// never part of the home needs-you count.) Home zone, sidebar badge,
// cat badge, tab title, health inbox_open/needs_you, CLI counts and the
// inbox page/API all derive from needsYouCount / needsYouCards.

import "sort"

// needsYouCount is the single needs-you count. Caller holds a.mu (or is
// single-threaded CLI). syncInbox only writes+saves when it actually
// derives a new item, so this stays cheap enough for the health fast path.
func (a *app) needsYouCount() int {
	a.syncInbox()
	n := 0
	for _, it := range a.store.State.Inbox {
		if it.Status == "open" {
			n++
		}
	}
	n += len(a.pendingCandidates(""))
	return n
}

// needsYouCards builds the unified needs-you card list (newest first),
// shared by the home zone and GET /api/inbox so both pages always show
// exactly the items the badge counts. Caller holds a.mu; card enriches
// bot name/emoji/color (may be nil for a plain card).
func (a *app) needsYouCards(card func(HomeCard) HomeCard) []HomeCard {
	if card == nil {
		card = func(c HomeCard) HomeCard { return c }
	}
	a.syncInbox()
	var out []HomeCard
	for _, it := range a.store.State.Inbox {
		if it.Status != "open" {
			continue
		}
		actions := []string{"approve", "reject", "answer"}
		if it.Kind == "stuck" {
			actions = []string{"view", "answer", "reject"}
		}
		out = append(out, card(HomeCard{
			Kind: "inbox", ID: it.ID, Title: inboxTitleZh(it), Body: truncate(it.Body, 300),
			BotID: it.BotID, TaskID: it.TaskID, Status: it.Kind, StatusZh: inboxKindZh(it.Kind),
			Actions: actions, UpdatedAt: it.CreatedAt,
		}))
	}
	for _, c := range a.pendingCandidates("") {
		out = append(out, card(HomeCard{
			Kind: "candidate", ID: c.ID, Title: "🧠 Bot 想記住這件事",
			Body: c.Fact, BotID: c.BotID, TaskID: c.TaskID, Status: "pending",
			StatusZh: "待確認記憶", Actions: []string{"approve", "reject"}, UpdatedAt: c.CreatedAt,
		}))
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	if out == nil {
		out = []HomeCard{}
	}
	return out
}
