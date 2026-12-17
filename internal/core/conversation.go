package core

// Server-side conversation history (v0.19). Chat bubbles used to live
// only in the DOM, so a refresh wiped the thread. Conversations and
// their messages now persist in state: refresh/restart restores the
// exact thread, a still-streaming job reconnects, and the composer
// draft survives. Old jobs are backfilled once into per-bot threads.

import (
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Conversation is one persistent chat thread with a Bot (or group).
type Conversation struct {
	ID        string    `json:"id"`
	BotID     string    `json:"bot_id,omitempty"`
	GroupID   string    `json:"group_id,omitempty"`
	Title     string    `json:"title"`
	Archived  bool      `json:"archived,omitempty"`
	Draft     string    `json:"draft,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ChatMessage is one persisted bubble in a Conversation.
type ChatMessage struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	Role           string    `json:"role"` // user|bot|system
	BotID          string    `json:"bot_id,omitempty"`
	JobID          string    `json:"job_id,omitempty"`
	Body           string    `json:"body"`
	Status         string    `json:"status,omitempty"` // running|done|error|cancelled|interrupted
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

const (
	chatMessagesCap      = 4000 // total persisted bubbles (oldest archived-conv first)
	conversationTitleMax = 48
)

func convTitle(text string) string {
	t := strings.TrimSpace(strings.SplitN(text, "\n", 2)[0])
	r := []rune(t)
	if len(r) > conversationTitleMax {
		t = string(r[:conversationTitleMax]) + "…"
	}
	if t == "" {
		t = "新對話"
	}
	return t
}

// findConversationLocked: caller holds a.mu.
func (a *app) findConversationLocked(id string) *Conversation {
	for _, c := range a.store.State.Conversations {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// activeConversationLocked returns the latest non-archived thread for
// bot/group, creating one when none exists. Caller holds a.mu.
func (a *app) activeConversationLocked(botID, groupID string) *Conversation {
	var best *Conversation
	for _, c := range a.store.State.Conversations {
		if c.Archived || c.BotID != botID || c.GroupID != groupID {
			continue
		}
		if best == nil || c.UpdatedAt.After(best.UpdatedAt) {
			best = c
		}
	}
	if best != nil {
		return best
	}
	now := time.Now()
	c := &Conversation{ID: a.store.NextID("conv"), BotID: botID, GroupID: groupID,
		Title: "新對話", CreatedAt: now, UpdatedAt: now}
	a.store.State.Conversations = append(a.store.State.Conversations, c)
	return c
}

// appendChatLocked adds a bubble and touches the thread. Caller holds a.mu.
func (a *app) appendChatLocked(conv *Conversation, role, botID, jobID, body, status string) *ChatMessage {
	now := time.Now()
	m := &ChatMessage{ID: a.store.NextID("cmsg"), ConversationID: conv.ID, Role: role,
		BotID: botID, JobID: jobID, Body: body, Status: status, CreatedAt: now, UpdatedAt: now}
	a.store.State.ChatMessages = append(a.store.State.ChatMessages, m)
	conv.UpdatedAt = now
	if role == "user" && (conv.Title == "" || conv.Title == "新對話") {
		conv.Title = convTitle(body)
	}
	return m
}

// syncJobChatLocked mirrors a job's reply into its bot bubble (created
// on first sync). Caller holds a.mu.
func (a *app) syncJobChatLocked(job *Job) {
	if job.ConversationID == "" {
		return
	}
	conv := a.findConversationLocked(job.ConversationID)
	if conv == nil {
		return
	}
	body := job.PartialText
	if job.Status == "error" && job.Error != "" {
		if body != "" {
			body += "\n"
		}
		body += "❌ " + job.Error
	}
	for _, m := range a.store.State.ChatMessages {
		if m.JobID == job.ID && m.Role == "bot" {
			m.Body, m.Status, m.UpdatedAt = body, job.Status, time.Now()
			conv.UpdatedAt = m.UpdatedAt
			return
		}
	}
	a.appendChatLocked(conv, "bot", job.BotID, job.ID, body, job.Status)
}

// backfillConversationsLocked migrates pre-v0.19 jobs into threads so
// existing users see their history after upgrading. Idempotent: jobs
// already linked to a conversation are skipped. Caller holds a.mu.
func (a *app) backfillConversationsLocked() bool {
	changed := false
	jobs := append([]*Job{}, a.store.State.Jobs...)
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].StartedAt.Before(jobs[j].StartedAt) })
	for _, j := range jobs {
		if j.ConversationID != "" {
			continue
		}
		conv := a.activeConversationLocked(j.BotID, j.GroupID)
		j.ConversationID = conv.ID
		a.appendChatLocked(conv, "user", "", j.ID, j.Objective, "")
		if j.PartialText != "" || j.Status != "running" {
			a.syncJobChatLocked(j)
		}
		changed = true
	}
	return changed
}

func (a *app) conversationView(c *Conversation) map[string]any {
	count := 0
	var last string
	for _, m := range a.store.State.ChatMessages {
		if m.ConversationID == c.ID {
			count++
			last = m.Body
		}
	}
	return map[string]any{
		"id": c.ID, "bot_id": c.BotID, "group_id": c.GroupID, "title": c.Title,
		"archived": c.Archived, "draft": c.Draft, "message_count": count,
		"last_preview": truncate(last, 80),
		"created_at":   c.CreatedAt, "updated_at": c.UpdatedAt,
	}
}

// conversationsAPI: list/search/create/archive/draft + paginated messages.
func (ws *webServer) conversationsAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	rest := strings.Trim(strings.TrimPrefix(path, "conversations"), "/")
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.backfillConversationsLocked() {
		a.store.Save()
	}
	switch {
	case rest == "" && r.Method == "GET":
		bot, group, q := r.URL.Query().Get("bot"), r.URL.Query().Get("group"), strings.ToLower(r.URL.Query().Get("q"))
		archived := r.URL.Query().Get("archived") == "1"
		var out []map[string]any
		convs := append([]*Conversation{}, a.store.State.Conversations...)
		sort.Slice(convs, func(i, j int) bool { return convs[i].UpdatedAt.After(convs[j].UpdatedAt) })
		for _, c := range convs {
			if c.Archived != archived {
				continue
			}
			if bot != "" && c.BotID != bot {
				continue
			}
			if group != "" && c.GroupID != group {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(c.Title), q) &&
				!a.convContainsLocked(c.ID, q) {
				continue
			}
			out = append(out, a.conversationView(c))
		}
		if out == nil {
			out = []map[string]any{}
		}
		writeJSON(w, 200, out)
	case rest == "" && r.Method == "POST":
		var body struct {
			Bot   string `json:"bot"`
			Group string `json:"group"`
			Title string `json:"title"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		now := time.Now()
		c := &Conversation{ID: a.store.NextID("conv"), BotID: body.Bot, GroupID: body.Group,
			Title: firstNonEmpty(body.Title, "新對話"), CreatedAt: now, UpdatedAt: now}
		a.store.State.Conversations = append(a.store.State.Conversations, c)
		a.store.Save()
		writeJSON(w, 200, map[string]any{"conversation": a.conversationView(c)})
	default:
		parts := strings.Split(rest, "/")
		c := a.findConversationLocked(parts[0])
		if c == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這個對話"})
			return
		}
		switch {
		case len(parts) == 1 && r.Method == "GET":
			limit := clampInt(atoiDefault(r.URL.Query().Get("limit"), 50), 1, 200)
			before := r.URL.Query().Get("before")
			var msgs []*ChatMessage
			for _, m := range a.store.State.ChatMessages {
				if m.ConversationID == c.ID {
					msgs = append(msgs, m)
				}
			}
			end := len(msgs)
			if before != "" {
				for i, m := range msgs {
					if m.ID == before {
						end = i
						break
					}
				}
			}
			start := end - limit
			if start < 0 {
				start = 0
			}
			page := msgs[start:end]
			if page == nil {
				page = []*ChatMessage{}
			}
			// A still-running job in this thread reconnects on refresh.
			var running map[string]any
			for _, j := range a.store.State.Jobs {
				if j.ConversationID == c.ID && j.Status == "running" {
					running = map[string]any{"id": j.ID, "bot_id": j.BotID,
						"objective": j.Objective, "partial_text": j.PartialText, "status": j.Status}
				}
			}
			// Attach persisted tool events so the Steps timeline
	// survives refresh (job.Events holds summary events).
	type msgView struct {
		*ChatMessage
		Steps []JobEvent `json:"steps,omitempty"`
	}
	views := make([]msgView, 0, len(page))
	for _, m := range page {
		v := msgView{ChatMessage: m}
		if m.JobID != "" && m.Role != "user" {
			for _, j := range a.store.State.Jobs {
				if j.ID == m.JobID {
					for _, ev := range j.Events {
						if ev.Type == "tool" {
							v.Steps = append(v.Steps, ev)
						}
					}
				}
			}
		}
		views = append(views, v)
	}
	writeJSON(w, 200, map[string]any{
				"conversation": a.conversationView(c), "messages": views,
				"has_older": start > 0, "running_job": running,
			})
		case len(parts) == 2 && parts[1] == "archive" && r.Method == "POST":
			var body struct {
				Archived *bool `json:"archived"`
			}
			json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
			c.Archived = body.Archived == nil || *body.Archived
			c.UpdatedAt = time.Now()
			a.store.Save()
			writeJSON(w, 200, map[string]any{"ok": true, "conversation": a.conversationView(c)})
		case len(parts) == 2 && parts[1] == "draft" && r.Method == "POST":
			var body struct {
				Draft string `json:"draft"`
			}
			json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
			c.Draft = truncate(body.Draft, 20000)
			a.store.Save()
			writeJSON(w, 200, map[string]any{"ok": true})
		default:
			writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
		}
	}
}

func (a *app) convContainsLocked(convID, q string) bool {
	for _, m := range a.store.State.ChatMessages {
		if m.ConversationID == convID && strings.Contains(strings.ToLower(m.Body), q) {
			return true
		}
	}
	return false
}

func atoiDefault(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

func clampInt(n, lo, hi int) int {
	if n < lo {
		return lo
	}
	if n > hi {
		return hi
	}
	return n
}
