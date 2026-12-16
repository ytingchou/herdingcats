package core

// v0.24 context memory depth + proactive follow-through.
// Structured user memory (preferences/projects/people/decisions) lives
// only in local state, is redacted before storage, corrections supersede
// older facts with the same category+subject, and only relevant entries
// are recalled into prompts. Proactive behavior is opt-in with quiet
// hours; nothing notifies by default.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

type StructuredMemory struct {
	ID         string    `json:"id"`
	Category   string    `json:"category"` // preference|project|person|decision|convention
	Subject    string    `json:"subject"`
	Fact       string    `json:"fact"`
	Source     string    `json:"source,omitempty"`
	Status     string    `json:"status"` // active|superseded|deleted
	Supersedes string    `json:"supersedes,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type ProactiveSettings struct {
	Enabled          bool `json:"enabled,omitempty"`
	CompletionNotify bool `json:"completion_notify,omitempty"`
	FollowUp         bool `json:"follow_up,omitempty"`
	Reminders        bool `json:"reminders,omitempty"`
	QuietStart       int  `json:"quiet_start,omitempty"` // hour 0-23
	QuietEnd         int  `json:"quiet_end,omitempty"`
	QuietSet         bool `json:"quiet_set,omitempty"`
}

type ProactiveItem struct {
	ID             string    `json:"id"`
	Kind           string    `json:"kind"` // completion|follow-up|stuck|overdue
	Title          string    `json:"title"`
	Body           string    `json:"body,omitempty"`
	BotID          string    `json:"bot_id,omitempty"`
	ConversationID string    `json:"conversation_id,omitempty"`
	JobID          string    `json:"job_id,omitempty"`
	TaskID         string    `json:"task_id,omitempty"`
	DedupeKey      string    `json:"dedupe_key,omitempty"`
	DueAt          time.Time `json:"due_at"`
	Status         string    `json:"status"` // pending|delivered|dismissed
	CreatedAt      time.Time `json:"created_at"`
	DeliveredAt    time.Time `json:"delivered_at,omitempty"`
}

func (a *app) proactiveSettings() *ProactiveSettings {
	if a.store.State.Proactive == nil {
		a.store.State.Proactive = &ProactiveSettings{QuietStart: 22, QuietEnd: 8, QuietSet: true}
	}
	return a.store.State.Proactive
}

func (s *ProactiveSettings) inQuiet(now time.Time) bool {
	if s == nil || !s.QuietSet || s.QuietStart == s.QuietEnd {
		return false
	}
	h := now.Hour()
	if s.QuietStart < s.QuietEnd {
		return h >= s.QuietStart && h < s.QuietEnd
	}
	return h >= s.QuietStart || h < s.QuietEnd
}

func (s *ProactiveSettings) quietEndTime(now time.Time) time.Time {
	end := time.Date(now.Year(), now.Month(), now.Day(), s.QuietEnd, 0, 0, 0, now.Location())
	if !end.After(now) {
		end = end.AddDate(0, 0, 1)
	}
	return end
}

var memoryCategories = map[string]bool{
	"preference": true, "project": true, "person": true,
	"decision": true, "convention": true,
}

// upsertStructuredMemoryLocked: caller holds a.mu.
func (a *app) upsertStructuredMemoryLocked(category, subject, fact, source string) *StructuredMemory {
	fact = strings.TrimSpace(Redact(fact))
	subject = strings.TrimSpace(Redact(subject))
	if fact == "" || !memoryCategories[category] {
		return nil
	}
	if subject == "" {
		subject = factSubject(fact)
	}
	now := time.Now()
	var supersedes string
	for _, m := range a.store.State.StructuredMemories {
		if m.Status != "active" || m.Category != category {
			continue
		}
		if normalizeFact(m.Fact) == normalizeFact(fact) {
			return m // dedupe
		}
		if normalizeFact(m.Subject) == normalizeFact(subject) {
			m.Status = "superseded"
			m.UpdatedAt = now
			supersedes = m.ID
		}
	}
	m := &StructuredMemory{
		ID: a.store.NextID("smem"), Category: category, Subject: subject,
		Fact: fact, Source: source, Status: "active", Supersedes: supersedes,
		CreatedAt: now, UpdatedAt: now,
	}
	a.store.State.StructuredMemories = append(a.store.State.StructuredMemories, m)
	a.invalidateContextCache("") // memory changed: cached context assemblies are stale
	// Bound growth: keep newest 500, superseded trimmed first.
	if len(a.store.State.StructuredMemories) > 500 {
		var kept []*StructuredMemory
		drop := len(a.store.State.StructuredMemories) - 500
		for _, x := range a.store.State.StructuredMemories {
			if drop > 0 && x.Status != "active" {
				drop--
				continue
			}
			kept = append(kept, x)
		}
		a.store.State.StructuredMemories = kept
	}
	return m
}

// classifyStructuredMemory maps an explicit user statement to a category.
// Only explicit cues are captured; ordinary task text is not memory.
func classifyStructuredMemory(line string) (category, subject string, ok bool) {
	l := strings.TrimSpace(line)
	l = strings.TrimPrefix(l, "記住：")
	l = strings.TrimPrefix(l, "記住:")
	switch {
	case strings.Contains(l, "負責人") || strings.Contains(l, "聯絡人") || strings.Contains(l, "主管是") || strings.Contains(l, "同事"):
		return "person", factSubject(l), true
	case strings.HasPrefix(l, "專案") || strings.Contains(l, "專案「") || strings.Contains(l, "專案:") || strings.Contains(l, "專案："):
		return "project", factSubject(l), true
	case strings.Contains(l, "決定") || strings.Contains(l, "定案") || strings.Contains(l, "採用") || strings.Contains(l, "改用"):
		return "decision", factSubject(l), true
	case strings.Contains(l, "慣例") || strings.Contains(l, "規範") || strings.Contains(l, "命名規則") || strings.Contains(l, "格式固定"):
		return "convention", factSubject(l), true
	case strings.Contains(l, "我偏好") || strings.Contains(l, "我喜歡") || strings.Contains(l, "我習慣") ||
		strings.Contains(l, "請用") || strings.Contains(l, "請以") || strings.Contains(l, "一律") ||
		strings.Contains(l, "以後都") || strings.Contains(l, "記住"):
		return "preference", factSubject(l), true
	}
	return "", "", false
}

// captureStructuredMemoriesLocked extracts explicit statements from user
// text. Caller holds a.mu. Returns count captured.
func (a *app) captureStructuredMemoriesLocked(text, source string) int {
	n := 0
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(strings.Trim(line, "-*• "))
		if len([]rune(line)) < 6 || len([]rune(line)) > 160 {
			continue
		}
		cat, subj, ok := classifyStructuredMemory(line)
		if !ok {
			continue
		}
		fact := strings.Trim(strings.TrimPrefix(strings.TrimPrefix(line, "記住："), "記住:"), " 。")
		if a.upsertStructuredMemoryLocked(cat, subj, fact, source) != nil {
			n++
		}
		if n >= 3 {
			break
		}
	}
	return n
}

// structuredMemoryContext recalls relevant active memories for a prompt.
// Preferences get a small boost (they apply broadly); everything else
// must share vocabulary with the objective. Caller holds a.mu.
func (a *app) structuredMemoryContext(objective string) string {
	type scored struct {
		m     *StructuredMemory
		score int
	}
	lower := strings.ToLower(objective)
	var ss []scored
	for _, m := range a.store.State.StructuredMemories {
		if m.Status != "active" {
			continue
		}
		score := 0
		for _, tok := range tokenize(m.Subject + " " + m.Fact) {
			if len([]rune(tok)) >= 2 && strings.Contains(lower, tok) {
				score++
			}
		}
		if m.Category == "preference" {
			score++
		}
		if score > 0 {
			ss = append(ss, scored{m, score})
		}
	}
	if len(ss) == 0 {
		return ""
	}
	sort.SliceStable(ss, func(i, j int) bool {
		if ss[i].score != ss[j].score {
			return ss[i].score > ss[j].score
		}
		return ss[i].m.UpdatedAt.After(ss[j].m.UpdatedAt)
	})
	if len(ss) > 8 {
		ss = ss[:8]
	}
	var b strings.Builder
	b.WriteString("## 使用者脈絡記憶（本機保存、使用者可檢視編輯；與新指示衝突時以新指示為準並更新記憶）\n")
	for _, s := range ss {
		fmt.Fprintf(&b, "- [%s] %s\n", s.m.Category, Redact(s.m.Fact))
	}
	out := b.String()
	if len(out) > 2000 {
		out = out[:2000]
	}
	return out
}

// ---------- Proactive ----------

// queueProactiveLocked dedupes by key among pending items. Caller holds a.mu.
func (a *app) queueProactiveLocked(it *ProactiveItem) *ProactiveItem {
	if it.DedupeKey != "" {
		for _, x := range a.store.State.ProactiveItems {
			if x.Status == "pending" && x.DedupeKey == it.DedupeKey {
				return x
			}
		}
	}
	it.ID = a.store.NextID("pro")
	it.Status = "pending"
	it.CreatedAt = time.Now()
	a.store.State.ProactiveItems = append(a.store.State.ProactiveItems, it)
	if len(a.store.State.ProactiveItems) > 200 {
		a.store.State.ProactiveItems = a.store.State.ProactiveItems[len(a.store.State.ProactiveItems)-200:]
	}
	return it
}

// deliverProactiveLocked posts an item into its conversation (or the
// assistant thread). Caller holds a.mu.
func (a *app) deliverProactiveLocked(it *ProactiveItem, now time.Time) {
	botID := firstNonEmpty(it.BotID, "assistant")
	var conv *Conversation
	if it.ConversationID != "" {
		conv = a.findConversationLocked(it.ConversationID)
	}
	if conv == nil {
		conv = a.activeConversationLocked(botID, "")
	}
	body := it.Title
	if it.Body != "" {
		body += "\n" + it.Body
	}
	a.appendChatLocked(conv, "system", botID, it.JobID, body, "")
	it.Status = "delivered"
	it.DeliveredAt = now
}

// onJobFinishedProactiveLocked runs inside runJob's locked section:
// completion notice in chat + scheduled follow-up suggestion, opt-in
// and quiet-hours aware (queued until quiet ends instead of dropped).
func (a *app) onJobFinishedProactiveLocked(job *Job, task *Task, suggestions []FollowUpSuggestion, now time.Time) {
	s := a.proactiveSettings()
	if !s.Enabled {
		return
	}
	if s.CompletionNotify && (job.Status == "done" || job.Status == "error") {
		icon := "✅"
		if job.Status == "error" {
			icon = "❌"
		}
		it := &ProactiveItem{
			Kind: "completion", BotID: job.BotID, ConversationID: job.ConversationID,
			JobID: job.ID, TaskID: job.TaskID, DedupeKey: "completion:" + job.ID,
			Title: fmt.Sprintf("%s 背景工作%s：%s", icon, map[string]string{"done": "完成", "error": "失敗"}[job.Status], truncate(job.Objective, 80)),
			Body:  truncate(firstNonEmpty(task.Result, job.Error), 300),
			DueAt: now,
		}
		if s.inQuiet(now) {
			it.DueAt = s.quietEndTime(now)
			a.queueProactiveLocked(it)
		} else {
			a.queueProactiveLocked(it)
			a.deliverProactiveLocked(it, now)
		}
	}
	if s.FollowUp && job.Status == "done" && len(suggestions) > 0 {
		sg := suggestions[0]
		if sg.Text != "" {
			a.queueProactiveLocked(&ProactiveItem{
				Kind: "follow-up", BotID: job.BotID, ConversationID: job.ConversationID,
				JobID: job.ID, TaskID: job.TaskID, DedupeKey: "followup:" + job.ID,
				Title: "💡 後續建議：" + sg.Label, Body: sg.Text,
				DueAt: now.Add(24 * time.Hour),
			})
		}
	}
}

// scanProactiveLocked delivers due items and creates stuck/overdue
// reminders (deduped per day). Caller holds a.mu. Returns open items
// for the morning briefing.
func (a *app) scanProactiveLocked(now time.Time) []*ProactiveItem {
	s := a.proactiveSettings()
	if !s.Enabled {
		return nil
	}
	if s.Reminders {
		day := now.Format("2006-01-02")
		for _, t := range a.store.State.Tasks {
			st := strings.ToLower(t.Status)
			if (st == "running" || st == "in_progress") && now.Sub(t.UpdatedAt) > 2*time.Hour {
				a.queueProactiveLocked(&ProactiveItem{
					Kind: "stuck", BotID: t.BotID, TaskID: t.ID,
					DedupeKey: "stuck:" + t.ID + ":" + day,
					Title:     "⏳ 工作似乎卡住了：" + truncate(t.Objective, 80),
					Body:      "已超過 2 小時沒有進度更新，可以到對話裡查看或中止重跑。",
					DueAt:     now,
				})
			}
			if st == "waitingforhuman" && now.Sub(t.UpdatedAt) > 24*time.Hour {
				a.queueProactiveLocked(&ProactiveItem{
					Kind: "overdue", BotID: t.BotID, TaskID: t.ID,
					DedupeKey: "overdue:" + t.ID + ":" + day,
					Title:     "🔔 有工作等你決定超過一天：" + truncate(t.Objective, 80),
					DueAt:     now,
				})
			}
		}
	}
	var open []*ProactiveItem
	for _, it := range a.store.State.ProactiveItems {
		if it.Status != "pending" {
			continue
		}
		if !it.DueAt.After(now) && !s.inQuiet(now) {
			a.deliverProactiveLocked(it, now)
			continue
		}
		open = append(open, it)
	}
	return open
}

// ---------- API ----------

// contextProactiveAPI: GET/POST structured memories + proactive settings/items.
func (ws *webServer) contextProactiveAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	rest := strings.Trim(strings.TrimPrefix(path, "context-memory"), "/")
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case rest == "" && r.Method == "GET":
		var mems []*StructuredMemory
		for _, m := range a.store.State.StructuredMemories {
			if m.Status != "deleted" {
				mems = append(mems, deepCopy(m))
			}
		}
		if mems == nil {
			mems = []*StructuredMemory{}
		}
		var items []*ProactiveItem
		for _, it := range a.store.State.ProactiveItems {
			if it.Status == "pending" {
				items = append(items, deepCopy(it))
			}
		}
		if items == nil {
			items = []*ProactiveItem{}
		}
		writeJSON(w, 200, map[string]any{
			"memories": mems, "proactive": deepCopy(a.proactiveSettings()),
			"proactive_items": items,
			"privacy_note":    "記憶只存在這台電腦的本機狀態檔，可隨時編輯或刪除，不會分享或上傳。",
		})
	case rest == "" && r.Method == "POST":
		var body struct {
			Category string `json:"category"`
			Subject  string `json:"subject"`
			Fact     string `json:"fact"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		m := a.upsertStructuredMemoryLocked(body.Category, body.Subject, body.Fact, "manual")
		if m == nil {
			writeJSON(w, 400, map[string]any{"error": "分類必須是 preference/project/person/decision/convention，內容不能空白"})
			return
		}
		a.store.Save()
		writeJSON(w, 200, map[string]any{"memory": deepCopy(m)})
	case strings.HasSuffix(rest, "/edit") && r.Method == "POST":
		id := strings.TrimSuffix(rest, "/edit")
		var body struct {
			Fact    string `json:"fact"`
			Subject string `json:"subject"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		for _, m := range a.store.State.StructuredMemories {
			if m.ID == id && m.Status == "active" {
				// Edit = correction: supersede old, keep history.
				m.Status = "superseded"
				m.UpdatedAt = time.Now()
				nm := a.upsertStructuredMemoryLocked(m.Category, firstNonEmpty(body.Subject, m.Subject), body.Fact, "correction")
				a.store.Save()
				writeJSON(w, 200, map[string]any{"memory": deepCopy(nm)})
				return
			}
		}
		writeJSON(w, 404, map[string]any{"error": "找不到這條記憶"})
	case strings.HasSuffix(rest, "/delete") && r.Method == "POST":
		id := strings.TrimSuffix(rest, "/delete")
		for _, m := range a.store.State.StructuredMemories {
			if m.ID == id {
				m.Status = "deleted"
				m.UpdatedAt = time.Now()
				a.store.Save()
				writeJSON(w, 200, map[string]any{"ok": true})
				return
			}
		}
		writeJSON(w, 404, map[string]any{"error": "找不到這條記憶"})
	case rest == "proactive" && r.Method == "POST":
		var body ProactiveSettings
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		if body.QuietStart < 0 || body.QuietStart > 23 || body.QuietEnd < 0 || body.QuietEnd > 23 {
			writeJSON(w, 400, map[string]any{"error": "安靜時段小時必須是 0-23"})
			return
		}
		body.QuietSet = true
		a.store.State.Proactive = &body
		a.store.Save()
		writeJSON(w, 200, map[string]any{"proactive": deepCopy(a.proactiveSettings())})
	case strings.HasPrefix(rest, "proactive/") && strings.HasSuffix(rest, "/dismiss") && r.Method == "POST":
		id := strings.TrimSuffix(strings.TrimPrefix(rest, "proactive/"), "/dismiss")
		for _, it := range a.store.State.ProactiveItems {
			if it.ID == id {
				it.Status = "dismissed"
				a.store.Save()
				writeJSON(w, 200, map[string]any{"ok": true})
				return
			}
		}
		writeJSON(w, 404, map[string]any{"error": "找不到這個主動提醒"})
	default:
		writeJSON(w, 404, map[string]any{"error": "unknown context-memory route"})
	}
}

// ---------- CLI ----------

func (a *app) cmdStructuredMemory(args []string) error {
	pos, _ := parseArgs(args)
	if len(pos) == 0 || pos[0] == "list" {
		a.mu.Lock()
		defer a.mu.Unlock()
		var out []*StructuredMemory
		for _, m := range a.store.State.StructuredMemories {
			if m.Status == "active" {
				out = append(out, deepCopy(m))
			}
		}
		if a.json {
			a.printJSON(out)
			return nil
		}
		a.printf("🧠 結構化脈絡記憶 %d 條（只存本機）", len(out))
		for _, m := range out {
			a.printf("  [%s] [%s] %s", m.ID, m.Category, m.Fact)
		}
		return nil
	}
	switch pos[0] {
	case "add":
		if len(pos) < 3 {
			return usageErr("memory-structured add <preference|project|person|decision|convention> \"<fact>\"")
		}
		a.mu.Lock()
		m := a.upsertStructuredMemoryLocked(pos[1], "", strings.Join(pos[2:], " "), "cli")
		if m != nil {
			a.store.Save()
		}
		a.mu.Unlock()
		if m == nil {
			return usageErr("分類不正確或內容空白")
		}
		a.printf("✅ 已記住 [%s] %s", m.Category, m.Fact)
		return nil
	case "delete":
		if len(pos) < 2 {
			return usageErr("memory-structured delete <id>")
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		for _, m := range a.store.State.StructuredMemories {
			if m.ID == pos[1] {
				m.Status = "deleted"
				m.UpdatedAt = time.Now()
				a.store.Save()
				a.printf("🗑️ 已刪除記憶 %s", pos[1])
				return nil
			}
		}
		return fmt.Errorf("找不到記憶 %s", pos[1])
	}
	return usageErr("memory-structured list|add|delete")
}

func (a *app) cmdProactive(args []string) error {
	pos, _ := parseArgs(args)
	sub := "show"
	if len(pos) > 0 {
		sub = pos[0]
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.proactiveSettings()
	switch sub {
	case "on":
		s.Enabled, s.CompletionNotify, s.FollowUp, s.Reminders = true, true, true, true
		a.store.Save()
	case "off":
		s.Enabled = false
		a.store.Save()
	case "scan":
		open := a.scanProactiveLocked(time.Now())
		a.store.Save()
		a.printf("🔔 主動跟進掃描完成，待送出 %d 件（安靜時段 %02d:00-%02d:00）", len(open), s.QuietStart, s.QuietEnd)
		return nil
	case "show":
	default:
		return usageErr("proactive show|on|off|scan")
	}
	if a.json {
		a.printJSON(s)
		return nil
	}
	a.printf("🔔 主動跟進：%s（完成通知 %v／後續建議 %v／卡住提醒 %v／安靜 %02d:00-%02d:00）",
		map[bool]string{true: "開", false: "關（opt-in，預設關）"}[s.Enabled],
		s.CompletionNotify, s.FollowUp, s.Reminders, s.QuietStart, s.QuietEnd)
	return nil
}
