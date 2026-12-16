package core

// Needs-you tuning (v0.21): only truly blocking, risky decisions badge.
// Informational items (failures, stuck notices, patrol, memory candidates,
// trigger failures, meeting proposals) live in activity/inbox-all and never
// count toward the badge. Remembered per-bot+action policies auto-answer.

import (
	"strings"
	"time"
)

// PermissionPolicy is a remembered user decision for one bot + action type.
type PermissionPolicy struct {
	BotID      string    `json:"bot_id"`
	ActionType string    `json:"action_type"`
	Decision   string    `json:"decision"` // allow|deny
	UpdatedAt  time.Time `json:"updated_at"`
}

// classifyInbox returns (severity, actionType).
// severity: blocking | informational.
func classifyInbox(it *InboxItem) (string, string) {
	text := strings.ToLower(it.Kind + " " + it.Title + " " + it.Body)
	action := it.Kind
	switch {
	case containsAny(text, "credential", "密碼", "金鑰", "api key", "token 外洩"):
		return "blocking", "credential"
	case containsAny(text, "刪除", "delete", "drop table", "rm -", "覆寫", "overwrite", "destructive", "破壞"):
		return "blocking", "destructive"
	case containsAny(text, "寄出", "傳送給", "send email", "external send", "對外", "發布", "publish", "post to"):
		return "blocking", "external-send"
	case containsAny(text, "預算", "budget", "花費", "spend", "付款", "purchase"):
		return "blocking", "spend"
	}
	switch it.Kind {
	case "approval", "question", "budget", "goal", "meeting-action", "mcp-approval", "acp-permission":
		return "blocking", action
	default:
		// failed, stuck, patrol, trigger, team, meeting-proposal,
		// meeting-escalation, candidate, unknown: informational.
		return "informational", action
	}
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// prepareInbox classifies, sets expiry, applies remembered policy and
// trust ladder. Returns false if auto-resolved by policy (not open).
func (a *app) prepareInbox(it *InboxItem) {
	sev, action := classifyInbox(it)
	if it.Severity == "" {
		it.Severity = sev
	}
	if it.ActionType == "" {
		it.ActionType = action
	}
	if it.ExpiresAt.IsZero() {
		if it.Severity == "informational" {
			it.ExpiresAt = time.Now().Add(7 * 24 * time.Hour)
		} else {
			it.ExpiresAt = time.Now().Add(14 * 24 * time.Hour)
		}
	}
	if it.Severity != "blocking" {
		return
	}
	if dec := a.policyDecision(it.BotID, it.ActionType); dec != "" {
		// Credential actions are never auto-allowed by memory.
		if !(dec == "allow" && it.ActionType == "credential") {
			if dec == "allow" {
				it.Status = "approved"
			} else {
				it.Status = "rejected"
			}
			it.ResolvedAt = time.Now()
			it.Answer = "auto:" + dec + " (remembered policy)"
			return
		}
	}
	// Autonomous trust auto-approves routine approvals (not credential/spend).
	if a.trustLevel(it.BotID) == "autonomous" && it.ActionType == "approval" {
		it.Status = "approved"
		it.ResolvedAt = time.Now()
		it.Answer = "auto:allow (autonomous trust)"
	}
}

func (a *app) policyDecision(botID, action string) string {
	for _, p := range a.store.State.PermissionPolicies {
		if p.BotID == botID && p.ActionType == action {
			return p.Decision
		}
	}
	return ""
}

func (a *app) rememberPolicy(botID, action, decision string) {
	if botID == "" || action == "" || (decision != "allow" && decision != "deny") {
		return
	}
	for _, p := range a.store.State.PermissionPolicies {
		if p.BotID == botID && p.ActionType == action {
			p.Decision = decision
			p.UpdatedAt = time.Now()
			return
		}
	}
	a.store.State.PermissionPolicies = append(a.store.State.PermissionPolicies,
		&PermissionPolicy{BotID: botID, ActionType: action, Decision: decision, UpdatedAt: time.Now()})
}

// expireStaleInbox auto-expires stale open items.
func (a *app) expireStaleInbox() {
	now := time.Now()
	for _, it := range a.store.State.Inbox {
		if it.Status != "open" {
			continue
		}
		if it.Severity == "" {
			a.prepareInbox(it)
			if it.Status != "open" {
				continue
			}
			// Legacy items: expiry from creation time.
			if it.Severity == "informational" {
				it.ExpiresAt = it.CreatedAt.Add(7 * 24 * time.Hour)
			} else {
				it.ExpiresAt = it.CreatedAt.Add(14 * 24 * time.Hour)
			}
		}
		if !it.ExpiresAt.IsZero() && now.After(it.ExpiresAt) {
			it.Status = "expired"
			it.ResolvedAt = now
		}
	}
}

// isBlockingNeedsYou reports whether an item counts toward the badge.
func isBlockingNeedsYou(it *InboxItem) bool {
	if it.Status != "open" {
		return false
	}
	sev := it.Severity
	if sev == "" {
		sev, _ = classifyInbox(it)
	}
	return sev == "blocking"
}
