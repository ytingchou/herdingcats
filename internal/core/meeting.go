package core

// Autonomous Bot meetings + live viewing.
//
// A meeting is a persisted, phased discussion between Bots chaired by one
// Bot (default chief-of-staff): agenda -> proposals -> critique ->
// revision -> vote -> decision -> done. Every speech is a real Bot task
// run through the existing execution infra (executeTaskOpts, source
// "meeting", temporary so speeches do not pollute memory/artifacts);
// in DEMO mode the task still runs on the labeled demo runtime and the
// speech text is a clearly-labeled simulated speech, never presented as
// a real model reply.
//
// Safety rails: participant/round/speech/time/budget limits, loop
// detection, human interject/stop/veto at any time, majority vote with
// chair tiebreak, tie+high-risk or chair-abstain escalates to the
// needs-you inbox, and decision action items are risk-tiered: low-risk
// auto-create+run, high-risk are created held (WaitingForHuman) with a
// needs-you approval before they run. Minutes are versioned artifacts.
//
// Bots can also *propose* a meeting (meeting propose / POST
// /api/meetings/propose, the path patrol/suggestion code calls): that
// only creates a needs-you inbox item; approving it starts the meeting.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type MeetingSpeech struct {
	Seq    int       `json:"seq"`
	BotID  string    `json:"bot_id"`
	Phase  string    `json:"phase"`
	Text   string    `json:"text"`
	TaskID string    `json:"task_id,omitempty"`
	Demo   bool      `json:"demo,omitempty"`
	At     time.Time `json:"at"`
}

type MeetingProposal struct {
	ID    string    `json:"id"`
	BotID string    `json:"bot_id"`
	Title string    `json:"title"`
	Body  string    `json:"body,omitempty"`
	At    time.Time `json:"at"`
}

type MeetingVote struct {
	BotID     string    `json:"bot_id"`
	Choice    string    `json:"choice"` // approve|reject|abstain
	Rationale string    `json:"rationale,omitempty"`
	At        time.Time `json:"at"`
}

type MeetingActionItem struct {
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	BotID   string    `json:"bot_id"`
	Risk    string    `json:"risk"` // low|high
	RiskWhy string    `json:"risk_why,omitempty"`
	TaskID  string    `json:"task_id,omitempty"`
	Status  string    `json:"status"` // pending|running|completed|failed|held|vetoed|cancelled
	At      time.Time `json:"at"`
}

type MeetingInterjection struct {
	Text string    `json:"text"`
	At   time.Time `json:"at"`
	// AppliedSeq is the speech seq that first saw this interjection (0 = pending).
	AppliedSeq int `json:"applied_seq,omitempty"`
}

type MeetingLimits struct {
	MaxRounds    int   `json:"max_rounds"`
	MaxSpeeches  int   `json:"max_speeches"`
	BudgetTokens int64 `json:"budget_tokens,omitempty"`
	TimeLimitSec int   `json:"time_limit_sec,omitempty"`
}

type Meeting struct {
	ID                string                `json:"id"`
	Topic             string                `json:"topic"`
	Chair             string                `json:"chair"`
	Participants      []string              `json:"participants"`
	Agenda            []string              `json:"agenda,omitempty"`
	Phase             string                `json:"phase"`  // agenda|proposals|critique|revision|vote|decision|done|cancelled|escalated
	Status            string                `json:"status"` // proposed|running|done|cancelled|escalated
	Round             int                   `json:"round,omitempty"`
	CurrentSpeaker    string                `json:"current_speaker,omitempty"`
	Speeches          []MeetingSpeech       `json:"speeches,omitempty"`
	Proposals         []MeetingProposal     `json:"proposals,omitempty"`
	Votes             []MeetingVote         `json:"votes,omitempty"`
	Decision          string                `json:"decision,omitempty"`
	DecisionOutcome   string                `json:"decision_outcome,omitempty"` // approved|rejected|escalated|vetoed|cancelled
	ActionItems       []MeetingActionItem   `json:"action_items,omitempty"`
	Limits            MeetingLimits         `json:"limits"`
	UsedTokens        int64                 `json:"used_tokens,omitempty"`
	BudgetNote        string                `json:"budget_note,omitempty"`
	Interjections     []MeetingInterjection `json:"interjections,omitempty"`
	Demo              bool                  `json:"demo,omitempty"`
	ProposedBy        string                `json:"proposed_by,omitempty"`
	Source            string                `json:"source,omitempty"` // web|cli|propose|patrol|suggestion
	Vetoed            bool                  `json:"vetoed,omitempty"`
	StopReason        string                `json:"stop_reason,omitempty"`
	MinutesArtifactID string                `json:"minutes_artifact_id,omitempty"`
	CreatedAt         time.Time             `json:"created_at"`
	UpdatedAt         time.Time             `json:"updated_at"`
	FinishedAt        time.Time             `json:"finished_at,omitempty"`
}

type MeetingEvent struct {
	Seq       int64          `json:"seq"`
	MeetingID string         `json:"meeting_id"`
	Type      string         `json:"type"` // speech|phase|vote|decision|action|interjection|heartbeat|done
	Phase     string         `json:"phase,omitempty"`
	Speaker   string         `json:"speaker,omitempty"`
	Speech    *MeetingSpeech `json:"speech,omitempty"`
	Vote      *MeetingVote   `json:"vote,omitempty"`
	Text      string         `json:"text,omitempty"`
	Status    string         `json:"status,omitempty"`
	At        time.Time      `json:"at"`
}

type meetingOptions struct {
	forceDemo bool
	// speechFn, when set (tests), replaces task execution with a fake
	// speech so vote/tie/limit logic can be exercised deterministically.
	speechFn func(m *Meeting, botID, phase string) (string, error)
}

type meetingRuntime struct {
	mu      sync.Mutex
	subs    map[chan MeetingEvent]bool
	events  []MeetingEvent
	seq     int64
	done    chan struct{}
	stopped bool
	vetoed  bool
	ctrl    *jobControl          // current speech/action execution, for stop/veto
	ctrls   map[*jobControl]bool // all in-flight executions (parallel vote)
	opts    meetingOptions
}

const (
	meetingMaxParticipants = 8
	meetingMaxRoundsCap    = 3
	meetingMaxSpeechesCap  = 120
	meetingMaxActions      = 6
)

func meetingTerminal(m *Meeting) bool {
	return m.Phase == "done" || m.Phase == "cancelled" || m.Phase == "escalated"
}

func (a *app) findMeeting(id string) *Meeting {
	for _, m := range a.store.State.Meetings {
		if m.ID == id || strings.HasPrefix(m.ID, id) {
			return m
		}
	}
	return nil
}

func (a *app) meetingRT(id string) *meetingRuntime {
	a.meetingMu.Lock()
	defer a.meetingMu.Unlock()
	if a.meetingRTs == nil {
		return nil
	}
	return a.meetingRTs[id]
}

func (a *app) registerMeetingRT(m *Meeting, opts meetingOptions) *meetingRuntime {
	rt := &meetingRuntime{subs: map[chan MeetingEvent]bool{}, done: make(chan struct{}), opts: opts}
	a.meetingMu.Lock()
	if a.meetingRTs == nil {
		a.meetingRTs = map[string]*meetingRuntime{}
	}
	a.meetingRTs[m.ID] = rt
	a.meetingMu.Unlock()
	return rt
}

// autoSelectParticipants picks relevant Bots by keyword/role overlap with
// the topic (routeRules first), excluding the chair and cat-helper, and
// fills with generally-useful reviewers so a meeting always has a quorum.
func (a *app) autoSelectParticipants(topic, chair string) []string {
	bots, _ := LoadBots(a.store.Home)
	topicLower := strings.ToLower(topic)
	type scored struct {
		id    string
		score int
	}
	var rows []scored
	for _, b := range bots {
		if b.ID == chair || b.ID == "cat-helper" {
			continue
		}
		hay := strings.ToLower(b.ID + " " + b.Name + " " + b.Role + " " + b.Description + " " + strings.Join(b.Tags, " "))
		score := 0
		for _, r := range routeRules {
			if r.bot != b.ID {
				continue
			}
			for _, kw := range r.keywords {
				if strings.Contains(topicLower, strings.ToLower(kw)) {
					score += 5
				}
			}
		}
		for _, w := range strings.FieldsFunc(topicLower, func(r rune) bool {
			return r == ' ' || r == '、' || r == '，' || r == ',' || r == '。' || r == '/' || r == ':'
		}) {
			if len([]rune(w)) >= 2 && strings.Contains(hay, w) {
				score++
			}
		}
		rows = append(rows, scored{b.ID, score})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].score > rows[j].score })
	var out []string
	for _, r := range rows {
		if r.score > 0 && len(out) < 4 {
			out = append(out, r.id)
		}
	}
	for _, id := range []string{"architect", "code-reviewer", "verification-engineer", "jira-pm", "assistant"} {
		if len(out) >= 3 {
			break
		}
		if id == chair {
			continue
		}
		found := false
		for _, x := range out {
			if x == id {
				found = true
			}
		}
		if !found {
			if _, err := FindBot(a.store.Home, id); err == nil {
				out = append(out, id)
			}
		}
	}
	return out
}

func normalizeMeetingLimits(l MeetingLimits, participants int) MeetingLimits {
	if l.MaxRounds <= 0 {
		l.MaxRounds = 1
	}
	if l.MaxRounds > meetingMaxRoundsCap {
		l.MaxRounds = meetingMaxRoundsCap
	}
	if l.MaxSpeeches <= 0 {
		// agenda + proposals + rounds*(critique+revision) + vote + decision + tiebreak slack
		l.MaxSpeeches = 2 + participants*(2+2*l.MaxRounds) + 2
	}
	if l.MaxSpeeches > meetingMaxSpeechesCap {
		l.MaxSpeeches = meetingMaxSpeechesCap
	}
	if l.TimeLimitSec <= 0 {
		l.TimeLimitSec = 30 * 60
	}
	return l
}

// createMeeting validates + persists a meeting in proposed state (not run).
func (a *app) createMeeting(topic string, participants []string, chair string, agenda []string, limits MeetingLimits, source, proposedBy string, forceDemo bool) (*Meeting, error) {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return nil, fmt.Errorf("請輸入會議議題")
	}
	if chair == "" {
		chair = "chief-of-staff"
	}
	if _, err := FindBot(a.store.Home, chair); err != nil {
		return nil, err
	}
	var clean []string
	seen := map[string]bool{chair: true}
	for _, id := range participants {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		if _, err := FindBot(a.store.Home, id); err != nil {
			return nil, err
		}
		seen[id] = true
		clean = append(clean, id)
	}
	if len(clean) == 0 {
		clean = a.autoSelectParticipants(topic, chair)
	}
	if len(clean) == 0 {
		return nil, fmt.Errorf("找不到可參加會議的 Bot")
	}
	if len(clean) > meetingMaxParticipants {
		return nil, fmt.Errorf("會議參加者上限 %d 位 Bot", meetingMaxParticipants)
	}
	var cleanAgenda []string
	for _, s := range agenda {
		if s = strings.TrimSpace(s); s != "" {
			cleanAgenda = append(cleanAgenda, s)
		}
	}
	if len(cleanAgenda) == 0 {
		cleanAgenda = []string{"釐清問題與限制：" + topic, "各 Bot 提出方案", "批判風險並修訂", "投票決策與行動分工"}
	}
	_, _, mode, _ := a.runtimeMode(forceDemo)
	now := time.Now()
	a.mu.Lock()
	m := &Meeting{
		ID: a.store.NextID("meeting"), Topic: topic, Chair: chair, Participants: clean,
		Agenda: cleanAgenda, Phase: "agenda", Status: "proposed",
		Limits: normalizeMeetingLimits(limits, len(clean)),
		Demo:   mode == "demo", Source: source, ProposedBy: proposedBy,
		CreatedAt: now, UpdatedAt: now,
	}
	a.store.State.Meetings = append(a.store.State.Meetings, m)
	if len(a.store.State.Meetings) > 100 {
		a.store.State.Meetings = a.store.State.Meetings[len(a.store.State.Meetings)-100:]
	}
	a.store.Audit("meeting.create", m.ID+" topic="+topic)
	a.store.Save()
	a.mu.Unlock()
	return m, nil
}

// startMeeting creates and asynchronously runs a meeting (app.spawn:
// shutdown-safe; bot execution never holds a.mu).
func (a *app) startMeeting(topic string, participants []string, chair string, agenda []string, limits MeetingLimits, source string, opts meetingOptions) (*Meeting, error) {
	m, err := a.createMeeting(topic, participants, chair, agenda, limits, source, "", opts.forceDemo)
	if err != nil {
		return nil, err
	}
	if err := a.launchMeeting(m, opts); err != nil {
		return m, err
	}
	return m, nil
}

func (a *app) launchMeeting(m *Meeting, opts meetingOptions) error {
	a.mu.Lock()
	if m.Status == "running" {
		a.mu.Unlock()
		return fmt.Errorf("會議 %s 已在進行中", m.ID)
	}
	m.Status = "running"
	m.Phase = "agenda"
	m.UpdatedAt = time.Now()
	a.store.Save()
	a.mu.Unlock()
	rt := a.registerMeetingRT(m, opts)
	if !a.spawn(func() { a.runMeeting(m, rt) }) {
		close(rt.done)
		a.mu.Lock()
		m.Status, m.Phase, m.StopReason = "cancelled", "cancelled", "程式正在關閉，會議未開始"
		m.FinishedAt = time.Now()
		a.store.Save()
		a.mu.Unlock()
		return fmt.Errorf("程式正在關閉，無法開始會議")
	}
	return nil
}

// proposeMeeting is the Bot-proposes-a-meeting path (patrol/suggestion/API/
// CLI): it only creates a needs-you inbox item. Approving that item (web
// or CLI inbox approve) starts the meeting; rejecting cancels it.
func (a *app) proposeMeeting(topic string, participants []string, chair, by, reason string, limits MeetingLimits) (*Meeting, *InboxItem, error) {
	if by == "" {
		by = "chief-of-staff"
	}
	if _, err := FindBot(a.store.Home, by); err != nil {
		return nil, nil, err
	}
	m, err := a.createMeeting(topic, participants, chair, nil, limits, "propose", by, false)
	if err != nil {
		return nil, nil, err
	}
	body := fmt.Sprintf("Bot %s 提議召開會議討論「%s」。參加者：%s（主席 %s）。核准後會議才會開始；拒絕則取消。", by, m.Topic, strings.Join(m.Participants, "、"), m.Chair)
	if strings.TrimSpace(reason) != "" {
		body += "\n理由：" + reason
	}
	a.mu.Lock()
	it := a.addInboxItem(&InboxItem{Kind: "meeting-proposal", BotID: by, MeetingID: m.ID,
		Title: "Bot 提議開會：" + truncateRunes(m.Topic, 50), Body: body,
		SourceKey: "meeting-proposal:" + m.ID})
	a.store.Save()
	a.mu.Unlock()
	return m, it, nil
}

func (a *app) meetingEmit(m *Meeting, rt *meetingRuntime, ev MeetingEvent) {
	if rt == nil {
		return
	}
	rt.mu.Lock()
	rt.seq++
	ev.Seq = rt.seq
	ev.MeetingID = m.ID
	ev.At = time.Now()
	if ev.Phase == "" {
		ev.Phase = m.Phase
	}
	if ev.Status == "" {
		ev.Status = m.Status
	}
	rt.events = append(rt.events, ev)
	if len(rt.events) > 500 {
		rt.events = rt.events[len(rt.events)-500:]
	}
	for ch := range rt.subs {
		select {
		case ch <- ev:
		default:
		}
	}
	rt.mu.Unlock()
}

func (a *app) setMeetingPhase(m *Meeting, rt *meetingRuntime, phase string) {
	a.mu.Lock()
	m.Phase = phase
	m.UpdatedAt = time.Now()
	a.store.Save()
	a.mu.Unlock()
	a.meetingEmit(m, rt, MeetingEvent{Type: "phase", Phase: phase, Text: meetingPhaseZh(phase)})
}

func meetingPhaseZh(phase string) string {
	switch phase {
	case "agenda":
		return "📋 議程"
	case "proposals":
		return "💡 提案"
	case "critique":
		return "🔍 批判"
	case "revision":
		return "✏️ 修訂"
	case "vote":
		return "🗳️ 投票"
	case "decision":
		return "⚖️ 決策"
	case "done":
		return "✅ 結束"
	case "cancelled":
		return "🛑 已取消"
	case "escalated":
		return "🔔 需要你決定"
	}
	return phase
}

// meetingContextSummary is the shared context handed to every speaker:
// topic + agenda + prior speeches (truncated) + pending human interjections.
func meetingContextSummary(m *Meeting) string {
	var sb strings.Builder
	sb.WriteString("議題：" + m.Topic + "\n議程：\n")
	for i, s := range m.Agenda {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, s))
	}
	if len(m.Speeches) > 0 {
		sb.WriteString("\n先前發言摘要：\n")
		start := 0
		if len(m.Speeches) > 12 {
			start = len(m.Speeches) - 12
		}
		for _, sp := range m.Speeches[start:] {
			sb.WriteString(fmt.Sprintf("- [%s/%s] %s\n", sp.BotID, sp.Phase, truncateRunes(strings.ReplaceAll(sp.Text, "\n", " "), 220)))
		}
	}
	return sb.String()
}

func meetingPhaseInstruction(phase string) string {
	switch phase {
	case "agenda":
		return "你是主席。請開場：說明議題、議程、決策方式（提案→批判→修訂→投票），並提醒大家提出可執行的行動。簡短有力。"
	case "proposals":
		return "請提出你的方案。第一行寫「提案：<標題>」，接著說明做法、理由與風險。最後至少一行「行動：<具體下一步>（負責：<bot-id>）」，行動要小、可驗證。"
	case "critique":
		return "請批判目前的提案：指出最大的風險、缺漏或錯誤假設，並給出具體改進建議。不要重複自己的提案。"
	case "revision":
		return "請依批判修訂你的提案。第一行寫「修訂提案：<標題>」，說明改了什麼。最後至少一行「行動：<具體下一步>（負責：<bot-id>）」。"
	case "vote":
		return "請投票。第一行必須是「VOTE: approve」或「VOTE: reject」或「VOTE: abstain」，第二行起用一兩句話說明理由（贊成/反對/棄權）。"
	case "decision":
		return "你是主席。請依投票結果宣布決策：通過或不通過、理由、接下來的行動分工。若是平手裁決，第一行必須是「VOTE: approve」或「VOTE: reject」或「VOTE: abstain」。"
	}
	return "請發言。"
}

// simulatedMeetingSpeech is the DEMO speech: deterministic, clearly labeled,
// never presented as a real model reply.
func simulatedMeetingSpeech(m *Meeting, bot *Bot, phase string) string {
	role := firstNonEmpty(bot.Role, bot.ID)
	topic := truncateRunes(m.Topic, 60)
	switch phase {
	case "agenda":
		return fmt.Sprintf("[DEMO 模擬發言] 各位好，我是主席 %s。今天討論「%s」。議程：%s。流程是提案→批判→修訂→投票，低風險行動會自動建立任務，高風險會先請使用者核准。",
			bot.ID, topic, strings.Join(m.Agenda, "；"))
	case "proposals":
		return fmt.Sprintf("[DEMO 模擬發言]\n提案：以%s角度小步驗證「%s」\n做法：先做最小可驗證的一步，附證據再擴大；理由是降低風險、快速得到回饋。\n行動：整理「%s」的驗收清單並回報證據（負責：%s）",
			role, topic, topic, bot.ID)
	case "critique":
		return fmt.Sprintf("[DEMO 模擬發言] 以%s角度看，目前提案最大的風險是範圍太模糊、驗收標準不清。建議先寫清楚完成定義與證據格式，再開始執行。", role)
	case "revision":
		return fmt.Sprintf("[DEMO 模擬發言]\n修訂提案：小步驗證「%s」（已補驗收標準）\n改進：明確完成定義、證據格式與停止條件。\n行動：整理「%s」的驗收清單並回報證據（負責：%s）",
			topic, topic, bot.ID)
	case "vote":
		return fmt.Sprintf("[DEMO 模擬發言] %s（%s）\nVOTE: approve\n贊成：以%s角度看，修訂後範圍清楚、風險可控，可以先小步執行並用證據驗證。", bot.ID, role, role)
	case "decision":
		return fmt.Sprintf("[DEMO 模擬發言] 依投票結果宣布決策（見下方決策欄）。行動項目會依風險分級：低風險自動建立並執行任務，高風險先進「需要你」等核准。")
	}
	return "[DEMO 模擬發言] " + topic
}

var voteLineRe = regexp.MustCompile(`(?im)^\s*VOTE\s*[:：]\s*(approve|reject|abstain)\b`)

// parseMeetingVote extracts approve|reject|abstain from a vote speech
// (zh + en keywords). Unparseable speeches abstain rather than guess.
func parseMeetingVote(text string) string {
	if mm := voteLineRe.FindStringSubmatch(text); mm != nil {
		return strings.ToLower(mm[1])
	}
	lower := strings.ToLower(text)
	// Reject first: 不贊成 contains 贊成.
	for _, kw := range []string{"反對", "不贊成", "不同意", "reject", "disapprove", "vote no"} {
		if strings.Contains(lower, kw) {
			return "reject"
		}
	}
	for _, kw := range []string{"棄權", "abstain"} {
		if strings.Contains(lower, kw) {
			return "abstain"
		}
	}
	for _, kw := range []string{"贊成", "同意", "通過", "approve", "vote yes"} {
		if strings.Contains(lower, kw) {
			return "approve"
		}
	}
	return "abstain"
}

func parseMeetingProposal(m *Meeting, botID, text string) *MeetingProposal {
	title := ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		for _, p := range []string{"提案：", "提案:", "修訂提案：", "修訂提案:", "Proposal:"} {
			if strings.HasPrefix(line, p) {
				title = strings.TrimSpace(strings.TrimPrefix(line, p))
			}
		}
	}
	if title == "" {
		title = truncateRunes(strings.ReplaceAll(text, "\n", " "), 60)
	}
	return &MeetingProposal{ID: fmt.Sprintf("p%d", len(m.Proposals)+1), BotID: botID,
		Title: title, Body: truncate(text, 2000), At: time.Now()}
}

var meetingActionRe = regexp.MustCompile(`(?im)^\s*(?:[-*•]\s*)?(?:行動|action(?:\s*item)?|todo)\s*[:：]\s*(.+)$`)
var meetingOwnerRe = regexp.MustCompile(`負責\s*[:：]\s*([a-z][a-z0-9_-]*)`)

// extractMeetingActions pulls 行動：/Action: lines from proposal+revision
// speeches, deduped and capped. Falls back to one action from the first
// proposal so an approved decision always produces work.
func extractMeetingActions(m *Meeting) []MeetingActionItem {
	var out []MeetingActionItem
	seen := map[string]bool{}
	valid := map[string]bool{m.Chair: true}
	for _, p := range m.Participants {
		valid[p] = true
	}
	for _, sp := range m.Speeches {
		if sp.Phase != "proposals" && sp.Phase != "revision" {
			continue
		}
		for _, mm := range meetingActionRe.FindAllStringSubmatch(sp.Text, -1) {
			title := strings.TrimSpace(mm[1])
			owner := sp.BotID
			if om := meetingOwnerRe.FindStringSubmatch(title); om != nil && valid[om[1]] {
				owner = om[1]
			}
			key := strings.ToLower(title)
			if title == "" || seen[key] {
				continue
			}
			seen[key] = true
			risk, why := classifyMeetingActionRisk(title + " " + m.Topic)
			// Topic keywords alone should not taint a generic checklist
			// action unless the action itself carries them; re-check title.
			if r2, w2 := classifyMeetingActionRisk(title); r2 == "high" {
				risk, why = r2, w2
			} else if !strings.Contains(title, truncateRunes(m.Topic, 20)) {
				risk, why = "low", ""
			}
			out = append(out, MeetingActionItem{
				ID: fmt.Sprintf("a%d", len(out)+1), Title: title, BotID: owner,
				Risk: risk, RiskWhy: why, Status: "pending", At: time.Now(),
			})
			if len(out) >= meetingMaxActions {
				return out
			}
		}
	}
	if len(out) == 0 && len(m.Proposals) > 0 {
		p := m.Proposals[0]
		title := "執行會議決策：" + p.Title
		risk, why := classifyMeetingActionRisk(title)
		out = append(out, MeetingActionItem{ID: "a1", Title: title, BotID: p.BotID,
			Risk: risk, RiskWhy: why, Status: "pending", At: time.Now()})
	}
	return out
}

var meetingHighRiskRules = []struct {
	why  string
	keys []string
}{
	{"破壞性操作", []string{"刪除", "刪掉", "清空", "格式化", "覆寫", "drop table", "delete ", "rm -rf", "destroy", "wipe"}},
	{"花費/付款", []string{"付款", "購買", "花費", "charge", "purchase", "pay for", "刷卡", "轉帳"}},
	{"對外/正式環境", []string{"正式環境", "production deploy", "deploy to production", "對外發布", "公開發布", "寄信給客戶", "send email to customer", "通知客戶", "上線到正式"}},
	{"憑證/權限", []string{"密碼", "api key", "憑證", "權限變更", "grant access", "credential"}},
}

// classifyMeetingActionRisk tiers a decision action item. Keyword-based
// and conservative: destructive/cost/external/credential actions are held
// for human approval; everything else may auto-run.
func classifyMeetingActionRisk(text string) (string, string) {
	lower := strings.ToLower(text)
	for _, rule := range meetingHighRiskRules {
		for _, kw := range rule.keys {
			if strings.Contains(lower, strings.ToLower(kw)) {
				return "high", rule.why + "（" + kw + "）"
			}
		}
	}
	return "low", ""
}

func meetingTally(m *Meeting) (approve, reject, abstain int) {
	for _, v := range m.Votes {
		switch v.Choice {
		case "approve":
			approve++
		case "reject":
			reject++
		default:
			abstain++
		}
	}
	return
}

// meetingLimitHit reports whether a hard limit stops the meeting now.
func meetingLimitHit(m *Meeting) string {
	if len(m.Speeches) >= m.Limits.MaxSpeeches {
		return fmt.Sprintf("已達發言上限 %d", m.Limits.MaxSpeeches)
	}
	if m.Limits.TimeLimitSec > 0 && time.Since(m.CreatedAt) > time.Duration(m.Limits.TimeLimitSec)*time.Second && len(m.Speeches) > 0 {
		return fmt.Sprintf("已達時間上限 %d 秒", m.Limits.TimeLimitSec)
	}
	if m.Limits.BudgetTokens > 0 && m.UsedTokens >= m.Limits.BudgetTokens {
		return fmt.Sprintf("已達預算上限 %d tokens（已用 %d）", m.Limits.BudgetTokens, m.UsedTokens)
	}
	// Loop detection: same normalized speech three times in a row.
	if n := len(m.Speeches); n >= 3 {
		a := strings.TrimSpace(m.Speeches[n-1].Text)
		sameBot := m.Speeches[n-1].BotID == m.Speeches[n-2].BotID && m.Speeches[n-1].BotID == m.Speeches[n-3].BotID
		if sameBot && a != "" && a == strings.TrimSpace(m.Speeches[n-2].Text) && a == strings.TrimSpace(m.Speeches[n-3].Text) {
			return "偵測到重複發言迴圈，停止會議"
		}
	}
	return ""
}

// cancelAll cancels every in-flight speech/action execution.
func (rt *meetingRuntime) cancelAll() {
	rt.mu.Lock()
	ctrls := make([]*jobControl, 0, len(rt.ctrls)+1)
	if rt.ctrl != nil {
		ctrls = append(ctrls, rt.ctrl)
	}
	for c := range rt.ctrls {
		ctrls = append(ctrls, c)
	}
	rt.mu.Unlock()
	for _, c := range ctrls {
		c.Cancel()
	}
}

func (rt *meetingRuntime) registerCtrl(c *jobControl) {
	rt.mu.Lock()
	rt.ctrl = c
	if rt.ctrls == nil {
		rt.ctrls = map[*jobControl]bool{}
	}
	rt.ctrls[c] = true
	stopped := rt.stopped || rt.vetoed
	rt.mu.Unlock()
	if stopped {
		c.Cancel()
	}
}

func (rt *meetingRuntime) unregisterCtrl(c *jobControl) {
	rt.mu.Lock()
	delete(rt.ctrls, c)
	rt.mu.Unlock()
}

func (rt *meetingRuntime) flags() (stopped, vetoed bool) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	return rt.stopped, rt.vetoed
}

// meetingSpeak runs one Bot speech as a task (no a.mu during execution),
// records it, parses proposal/vote, and emits live events. Returns false
// when the meeting must stop (stop/veto/limit).
func (a *app) meetingSpeak(m *Meeting, rt *meetingRuntime, botID, phase string) bool {
	if stopped, vetoed := rt.flags(); stopped || vetoed {
		return false
	}
	a.mu.Lock()
	limit := meetingLimitHit(m)
	a.mu.Unlock()
	if limit != "" {
		a.mu.Lock()
		m.StopReason = limit
		a.store.Save()
		a.mu.Unlock()
		return false
	}
	bot, err := FindBot(a.store.Home, botID)
	if err != nil {
		return false
	}
	a.mu.Lock()
	m.CurrentSpeaker = botID
	m.UpdatedAt = time.Now()
	// Pending human interjections join this speech's context.
	var interj []string
	for i := range m.Interjections {
		if m.Interjections[i].AppliedSeq == 0 {
			interj = append(interj, m.Interjections[i].Text)
			m.Interjections[i].AppliedSeq = len(m.Speeches) + 1
		}
	}
	ctx := meetingContextSummary(m)
	a.store.Save()
	a.mu.Unlock()
	a.meetingEmit(m, rt, MeetingEvent{Type: "phase", Phase: phase, Speaker: botID,
		Text: botID + " 發言中（" + meetingPhaseZh(phase) + "）"})
	text, taskID, usage, ok := a.meetingExecuteSpeech(m, rt, bot, phase, ctx, interj)
	if !ok {
		return false
	}
	a.meetingRecordSpeech(m, rt, botID, phase, text, taskID, usage)
	return true
}

// meetingExecuteSpeech runs one speech against a fixed context
// snapshot. Safe to call concurrently for independent speeches
// (vote phase): it touches meeting state only via task execution
// (store-locked segments) and reads m.Demo.
func (a *app) meetingExecuteSpeech(m *Meeting, rt *meetingRuntime, bot *Bot, phase, ctx string, interj []string) (text, taskID string, usage *Usage, ok bool) {
	objective := "你正在參加一場 Bot 自主會議，請以你的角色發言，不要執行會議外的任務。\n\n" + ctx +
		"\n目前階段：" + meetingPhaseZh(phase) + "\n" + meetingPhaseInstruction(phase)
	if len(interj) > 0 {
		objective += "\n\n## 使用者插話（必須回應並遵守）\n- " + strings.Join(interj, "\n- ")
	}
	ctrl := newJobControl()
	rt.registerCtrl(ctrl)
	defer rt.unregisterCtrl(ctrl)
	demo := m.Demo
	if rt.opts.speechFn != nil {
		t, ferr := rt.opts.speechFn(m, bot.ID, phase)
		if ferr != nil {
			text = "[發言失敗] " + ferr.Error()
		} else {
			text = t
		}
	} else {
		task, runErr := a.executeTaskOpts(bot, objective, nil, "", execOptions{
			forceDemo: rt.opts.forceDemo, source: "meeting", route: "cheap-first",
			temporary: true, control: ctrl,
		})
		if task != nil {
			taskID = task.ID
			usage = task.Usage
		}
		switch {
		case ctrl.cancelled.Load():
			return "", "", nil, false
		case demo:
			// Task ran on the labeled DEMO runtime; speech is simulated.
			text = simulatedMeetingSpeech(m, bot, phase)
			if len(interj) > 0 {
				text += "\n（已收到使用者插話：" + strings.Join(interj, "；") + "，會納入考量。）"
			}
		case runErr != nil:
			text = "[發言失敗] " + runErr.Error()
		case task != nil:
			text = truncate(strings.TrimSpace(task.Result), 4000)
		}
		if text == "" {
			text = "[發言失敗] Bot 沒有回覆"
		}
	}
	// DEMO pacing so the live room is watchable (tests set 0).
	if demo && rt.opts.speechFn == nil {
		pace := 600 * time.Millisecond
		if v := os.Getenv("HERDINGCATS_MEETING_PACE_MS"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n >= 0 {
				pace = time.Duration(n) * time.Millisecond
			}
		}
		if pace > 0 {
			time.Sleep(pace)
		}
	}
	return text, taskID, usage, true
}

// meetingRecordSpeech appends one speech (+proposal/vote parse) and
// emits live events. Caller order defines speech order.
func (a *app) meetingRecordSpeech(m *Meeting, rt *meetingRuntime, botID, phase, text, taskID string, usage *Usage) {
	a.mu.Lock()
	sp := MeetingSpeech{Seq: len(m.Speeches) + 1, BotID: botID, Phase: phase,
		Text: text, TaskID: taskID, Demo: m.Demo, At: time.Now()}
	m.Speeches = append(m.Speeches, sp)
	m.CurrentSpeaker = ""
	m.UpdatedAt = time.Now()
	if toks, ok := usageTokens(usage); ok {
		m.UsedTokens += toks
	} else if m.Limits.BudgetTokens > 0 && m.BudgetNote == "" {
		m.BudgetNote = "用量不可得（provider 未回報），預算上限無法強制，已改以發言/時間上限把關"
	}
	var vote *MeetingVote
	if phase == "proposals" || phase == "revision" {
		m.Proposals = append(m.Proposals, *parseMeetingProposal(m, botID, text))
	}
	if phase == "vote" {
		v := MeetingVote{BotID: botID, Choice: parseMeetingVote(text),
			Rationale: truncateRunes(strings.ReplaceAll(text, "\n", " "), 200), At: time.Now()}
		m.Votes = append(m.Votes, v)
		vote = &v
	}
	a.store.Save()
	a.mu.Unlock()
	a.meetingEmit(m, rt, MeetingEvent{Type: "speech", Phase: phase, Speaker: botID, Speech: &sp})
	if vote != nil {
		a.meetingEmit(m, rt, MeetingEvent{Type: "vote", Phase: phase, Speaker: botID, Vote: vote,
			Text: fmt.Sprintf("%s 投票：%s", botID, vote.Choice)})
	}
}

// meetingVoteParallel runs the vote phase with bounded parallelism
// (v0.26): votes are independent by design — every voter gets the
// SAME context snapshot (proposals/critique/revision, no other
// votes), so parallel execution cannot leak or reorder influence.
// Speeches/votes are still recorded in participant order. Other
// phases stay sequential because each speech builds on the last.
// Team tasks already run bounded-parallel with file-conflict
// serialization (team.go); meeting actions stay sequential because
// they can write files.
func (a *app) meetingVoteParallel(m *Meeting, rt *meetingRuntime, participants []string) bool {
	if stopped, vetoed := rt.flags(); stopped || vetoed {
		return false
	}
	a.mu.Lock()
	limit := meetingLimitHit(m)
	if limit == "" && len(m.Speeches)+len(participants) > m.Limits.MaxSpeeches {
		limit = fmt.Sprintf("已達發言上限 %d", m.Limits.MaxSpeeches)
	}
	if limit != "" {
		m.StopReason = limit
		a.store.Save()
		a.mu.Unlock()
		return false
	}
	var interj []string
	for i := range m.Interjections {
		if m.Interjections[i].AppliedSeq == 0 {
			interj = append(interj, m.Interjections[i].Text)
			m.Interjections[i].AppliedSeq = len(m.Speeches) + 1
		}
	}
	ctx := meetingContextSummary(m)
	m.UpdatedAt = time.Now()
	a.store.Save()
	a.mu.Unlock()
	type result struct {
		text, taskID string
		usage        *Usage
		ok           bool
	}
	results := make([]result, len(participants))
	idx := make([]int, len(participants))
	for i := range idx {
		idx[i] = i
	}
	parallelBounded(idx, 3, func(i int) error {
		botID := participants[i]
		bot, err := FindBot(a.store.Home, botID)
		if err != nil {
			return nil
		}
		a.meetingEmit(m, rt, MeetingEvent{Type: "phase", Phase: "vote", Speaker: botID,
			Text: botID + " 發言中（" + meetingPhaseZh("vote") + "）"})
		text, taskID, usage, ok := a.meetingExecuteSpeech(m, rt, bot, "vote", ctx, interj)
		results[i] = result{text, taskID, usage, ok}
		return nil
	})
	for i, botID := range participants {
		if !results[i].ok {
			return false
		}
		a.meetingRecordSpeech(m, rt, botID, "vote", results[i].text, results[i].taskID, results[i].usage)
	}
	return true
}

// runMeeting drives the phases sequentially in a spawn-tracked goroutine.
func (a *app) runMeeting(m *Meeting, rt *meetingRuntime) {
	defer close(rt.done)
	participants := append([]string{}, m.Participants...)

	a.setMeetingPhase(m, rt, "agenda")
	if !a.meetingSpeak(m, rt, m.Chair, "agenda") {
		a.finishMeeting(m, rt, "cancelled", a.meetingStopOutcome(m, rt))
		return
	}
	a.setMeetingPhase(m, rt, "proposals")
	for _, id := range participants {
		if !a.meetingSpeak(m, rt, id, "proposals") {
			a.finishMeeting(m, rt, "cancelled", a.meetingStopOutcome(m, rt))
			return
		}
	}
	for round := 1; round <= m.Limits.MaxRounds; round++ {
		a.mu.Lock()
		m.Round = round
		a.store.Save()
		a.mu.Unlock()
		a.setMeetingPhase(m, rt, "critique")
		for _, id := range participants {
			if !a.meetingSpeak(m, rt, id, "critique") {
				a.finishMeeting(m, rt, "cancelled", a.meetingStopOutcome(m, rt))
				return
			}
		}
		a.setMeetingPhase(m, rt, "revision")
		for _, id := range participants {
			if !a.meetingSpeak(m, rt, id, "revision") {
				a.finishMeeting(m, rt, "cancelled", a.meetingStopOutcome(m, rt))
				return
			}
		}
	}
	a.setMeetingPhase(m, rt, "vote")
	if !a.meetingVoteParallel(m, rt, participants) {
		a.finishMeeting(m, rt, "cancelled", a.meetingStopOutcome(m, rt))
		return
	}
	a.setMeetingPhase(m, rt, "decision")
	a.decideMeeting(m, rt)
}

func (a *app) meetingStopOutcome(m *Meeting, rt *meetingRuntime) string {
	if _, vetoed := rt.flags(); vetoed {
		return "vetoed"
	}
	return "cancelled"
}

// decideMeeting tallies votes, handles tie/escalation, records the
// decision, and runs/holds action items by risk tier.
func (a *app) decideMeeting(m *Meeting, rt *meetingRuntime) {
	approve, reject, abstain := meetingTally(m)
	actions := extractMeetingActions(m)
	highRisk := false
	for _, ai := range actions {
		if ai.Risk == "high" {
			highRisk = true
		}
	}
	outcome := ""
	switch {
	case approve > reject:
		outcome = "approved"
	case reject > approve:
		outcome = "rejected"
	default: // tie (including all-abstain)
		if highRisk {
			outcome = "escalated"
		} else {
			// Chair tiebreak speech.
			if a.meetingSpeak(m, rt, m.Chair, "decision") {
				a.mu.Lock()
				last := m.Speeches[len(m.Speeches)-1]
				a.mu.Unlock()
				switch parseMeetingVote(last.Text) {
				case "approve":
					outcome = "approved"
				case "reject":
					outcome = "rejected"
				default:
					outcome = "escalated"
				}
			} else {
				a.finishMeeting(m, rt, "cancelled", a.meetingStopOutcome(m, rt))
				return
			}
		}
	}
	if _, vetoed := rt.flags(); vetoed {
		a.finishMeeting(m, rt, "cancelled", "vetoed")
		return
	}

	a.mu.Lock()
	m.ActionItems = actions
	tally := fmt.Sprintf("贊成 %d、反對 %d、棄權 %d", approve, reject, abstain)
	switch outcome {
	case "approved":
		m.Decision = fmt.Sprintf("通過（%s）。依修訂提案執行 %d 個行動項目：低風險自動建立並執行，高風險先請使用者核准。", tally, len(actions))
	case "rejected":
		m.Decision = fmt.Sprintf("不通過（%s）。不建立行動任務。", tally)
		for i := range m.ActionItems {
			m.ActionItems[i].Status = "cancelled"
		}
	case "escalated":
		m.Decision = fmt.Sprintf("平手（%s）%s，已升級到「需要你」等使用者決定；核准前不執行任何行動。", tally,
			map[bool]string{true: "且含高風險行動", false: "且主席棄權"}[highRisk])
	}
	m.DecisionOutcome = outcome
	a.store.Save()
	a.mu.Unlock()
	a.meetingEmit(m, rt, MeetingEvent{Type: "decision", Phase: "decision", Text: m.Decision})

	if outcome == "escalated" {
		a.mu.Lock()
		a.addInboxItem(&InboxItem{Kind: "meeting-escalation", BotID: m.Chair, MeetingID: m.ID,
			Title:     "會議平手需要你決定：" + truncateRunes(m.Topic, 50),
			Body:      m.Decision + "\n核准＝依決策執行行動（高風險仍逐項核准）；拒絕＝取消會議行動。",
			SourceKey: "meeting-escalation:" + m.ID})
		a.store.Save()
		a.mu.Unlock()
		a.finishMeeting(m, rt, "escalated", "escalated")
		return
	}
	if outcome == "approved" {
		// Chair announces the decision (skip if tiebreak speech already did).
		a.mu.Lock()
		lastPhase := ""
		if len(m.Speeches) > 0 {
			lastPhase = m.Speeches[len(m.Speeches)-1].Phase
		}
		a.mu.Unlock()
		if lastPhase != "decision" {
			a.meetingSpeak(m, rt, m.Chair, "decision")
		}
		a.runMeetingActions(m, rt)
		if _, vetoed := rt.flags(); vetoed {
			a.finishMeeting(m, rt, "cancelled", "vetoed")
			return
		}
	}
	a.finishMeeting(m, rt, "done", outcome)
}

// runMeetingActions creates decision tasks: low-risk auto-run, high-risk
// held WaitingForHuman + needs-you approval (existing inbox approve runs
// them). Veto checked before every item.
func (a *app) runMeetingActions(m *Meeting, rt *meetingRuntime) {
	for i := range m.ActionItems {
		if _, vetoed := rt.flags(); vetoed {
			a.mu.Lock()
			for j := i; j < len(m.ActionItems); j++ {
				if m.ActionItems[j].Status == "pending" || m.ActionItems[j].Status == "held" {
					m.ActionItems[j].Status = "vetoed"
				}
			}
			a.store.Save()
			a.mu.Unlock()
			return
		}
		ai := &m.ActionItems[i]
		if ai.Status != "pending" {
			continue
		}
		bot, err := FindBot(a.store.Home, ai.BotID)
		if err != nil {
			bot, _ = FindBot(a.store.Home, m.Chair)
		}
		objective := fmt.Sprintf("會議決策行動（會議 %s「%s」）：%s\n\n決策：%s\n完成後請回報證據（做了什麼、怎麼驗證）。",
			m.ID, m.Topic, ai.Title, m.Decision)
		if ai.Risk == "high" {
			a.mu.Lock()
			task, perr := a.prepareTask(bot, objective, nil, "", execOptions{source: "meeting-action", route: "cheap-first"})
			if perr == nil && task != nil {
				task.NeedsApproval = true
				a.store.Transition(task, "WaitingForHuman")
				ai.TaskID = task.ID
				ai.Status = "held"
				a.addInboxItem(&InboxItem{Kind: "meeting-action", BotID: bot.ID, TaskID: task.ID, MeetingID: m.ID,
					Title:     "會議高風險行動等你核准：" + truncateRunes(ai.Title, 50),
					Body:      fmt.Sprintf("會議「%s」決策的行動屬高風險（%s），核准後才會執行。\n%s", m.Topic, ai.RiskWhy, ai.Title),
					SourceKey: "meeting-action:" + m.ID + ":" + ai.ID})
			} else {
				ai.Status = "failed"
			}
			a.store.Save()
			a.mu.Unlock()
			a.meetingEmit(m, rt, MeetingEvent{Type: "action", Phase: "decision",
				Text: fmt.Sprintf("🔔 高風險行動已建立並等待核准：%s（%s）", ai.Title, ai.RiskWhy)})
			continue
		}
		ctrl := newJobControl()
		rt.mu.Lock()
		rt.ctrl = ctrl
		rt.mu.Unlock()
		a.mu.Lock()
		ai.Status = "running"
		a.store.Save()
		a.mu.Unlock()
		task, runErr := a.executeTaskOpts(bot, objective, nil, "", execOptions{
			forceDemo: rt.opts.forceDemo, source: "meeting-action", route: "cheap-first", control: ctrl,
		})
		a.mu.Lock()
		if task != nil {
			ai.TaskID = task.ID
			switch task.Status {
			case "Completed":
				ai.Status = "completed"
			case "Cancelled":
				ai.Status = "vetoed"
			case "WaitingForHuman":
				ai.Status = "held"
			default:
				ai.Status = "failed"
			}
		} else {
			ai.Status = "failed"
		}
		_ = runErr
		a.store.Save()
		a.mu.Unlock()
		a.meetingEmit(m, rt, MeetingEvent{Type: "action", Phase: "decision",
			Text: fmt.Sprintf("行動「%s」→ %s（任務 %s）", ai.Title, ai.Status, ai.TaskID)})
	}
}

// finishMeeting sets terminal phase/status, writes versioned minutes
// artifact, and emits decision/done.
func (a *app) finishMeeting(m *Meeting, rt *meetingRuntime, phase, outcome string) {
	a.mu.Lock()
	m.Phase = phase
	m.Status = phase
	if outcome != "" && m.DecisionOutcome == "" {
		m.DecisionOutcome = outcome
	}
	if outcome == "vetoed" {
		m.DecisionOutcome = "vetoed"
		m.Vetoed = true
	}
	m.CurrentSpeaker = ""
	m.FinishedAt = time.Now()
	m.UpdatedAt = time.Now()
	if m.Decision == "" && m.StopReason != "" {
		m.Decision = "會議停止：" + m.StopReason
	}
	a.writeMeetingMinutesLocked(m)
	a.store.Audit("meeting.finish", m.ID+" phase="+phase+" outcome="+m.DecisionOutcome)
	a.store.Save()
	decision := m.Decision
	a.mu.Unlock()
	a.meetingEmit(m, rt, MeetingEvent{Type: "decision", Phase: phase, Text: decision})
	a.meetingEmit(m, rt, MeetingEvent{Type: "done", Phase: phase, Text: meetingPhaseZh(phase)})
}

// writeMeetingMinutesLocked: caller holds a.mu. Minutes live in the
// versioned artifact library; re-finishing (escalation resolve) appends
// a new version instead of overwriting.
func (a *app) writeMeetingMinutesLocked(m *Meeting) {
	var sb strings.Builder
	sb.WriteString("# 會議紀錄：" + m.Topic + "\n\n")
	if m.Demo {
		sb.WriteString("> DEMO 練習模式：發言為模擬內容，不是真實模型回覆。\n\n")
	}
	sb.WriteString(fmt.Sprintf("- 會議：%s\n- 主席：%s\n- 參加者：%s\n- 階段：%s（%s）\n",
		m.ID, m.Chair, strings.Join(m.Participants, "、"), m.Phase, meetingPhaseZh(m.Phase)))
	if m.ProposedBy != "" {
		sb.WriteString("- 提議者：" + m.ProposedBy + "\n")
	}
	sb.WriteString("\n## 議程\n")
	for i, s := range m.Agenda {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, s))
	}
	sb.WriteString("\n## 發言\n")
	for _, sp := range m.Speeches {
		sb.WriteString(fmt.Sprintf("\n### %s（%s）\n%s\n", sp.BotID, meetingPhaseZh(sp.Phase), sp.Text))
	}
	if len(m.Proposals) > 0 {
		sb.WriteString("\n## 提案\n")
		for _, p := range m.Proposals {
			sb.WriteString(fmt.Sprintf("- [%s] %s\n", p.BotID, p.Title))
		}
	}
	if len(m.Votes) > 0 {
		ap, rj, ab := meetingTally(m)
		sb.WriteString(fmt.Sprintf("\n## 投票（贊成 %d、反對 %d、棄權 %d）\n", ap, rj, ab))
		for _, v := range m.Votes {
			sb.WriteString(fmt.Sprintf("- %s：%s %s\n", v.BotID, v.Choice, v.Rationale))
		}
	}
	if len(m.Interjections) > 0 {
		sb.WriteString("\n## 使用者插話\n")
		for _, in := range m.Interjections {
			sb.WriteString("- " + in.Text + "\n")
		}
	}
	sb.WriteString("\n## 決策\n" + firstNonEmpty(m.Decision, "（無）") + "\n")
	if len(m.ActionItems) > 0 {
		sb.WriteString("\n## 行動項目\n")
		for _, ai := range m.ActionItems {
			sb.WriteString(fmt.Sprintf("- [%s/%s] %s（負責 %s，任務 %s）%s\n",
				ai.Risk, ai.Status, ai.Title, ai.BotID, firstNonEmpty(ai.TaskID, "-"), ai.RiskWhy))
		}
	}
	if m.StopReason != "" {
		sb.WriteString("\n停止原因：" + m.StopReason + "\n")
	}
	content := sb.String()
	if m.MinutesArtifactID != "" {
		if art := a.findArtifact(m.MinutesArtifactID); art != nil {
			a.addArtifactVersion(art, content, "會議紀錄更新（"+m.Phase+"）", m.Chair, "")
			return
		}
	}
	art := a.createArtifact("會議紀錄："+truncateRunes(m.Topic, 50), "report", content, m.Chair, "", "", "", "Bot 會議自動紀錄")
	m.MinutesArtifactID = art.ID
}

// meetingInterject records a human interjection; it is injected into the
// next speech's context.
func (a *app) meetingInterject(id, text string) (*Meeting, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("請輸入插話內容")
	}
	a.mu.Lock()
	m := a.findMeeting(id)
	if m == nil {
		a.mu.Unlock()
		return nil, fmt.Errorf("找不到會議 %s", id)
	}
	if meetingTerminal(m) {
		a.mu.Unlock()
		return nil, fmt.Errorf("會議已結束（%s），不能插話", meetingPhaseZh(m.Phase))
	}
	m.Interjections = append(m.Interjections, MeetingInterjection{Text: text, At: time.Now()})
	m.UpdatedAt = time.Now()
	a.store.Save()
	a.mu.Unlock()
	a.meetingEmit(m, a.meetingRT(m.ID), MeetingEvent{Type: "interjection", Speaker: "user", Text: text})
	return m, nil
}

// meetingStop stops a running meeting (current speech cancelled).
func (a *app) meetingStop(id string) (*Meeting, error) {
	a.mu.Lock()
	m := a.findMeeting(id)
	a.mu.Unlock()
	if m == nil {
		return nil, fmt.Errorf("找不到會議 %s", id)
	}
	rt := a.meetingRT(m.ID)
	if rt != nil {
		rt.mu.Lock()
		rt.stopped = true
		rt.mu.Unlock()
		rt.cancelAll()
		a.meetingEmit(m, rt, MeetingEvent{Type: "phase", Text: "🛑 使用者停止會議"})
		return m, nil
	}
	// No runtime in this process (proposed, or another process owns it):
	// record the stop; a live owner checks flags between speeches only
	// in-process, so cross-process stop is best-effort (documented).
	a.mu.Lock()
	if !meetingTerminal(m) {
		m.Phase, m.Status, m.DecisionOutcome = "cancelled", "cancelled", "cancelled"
		m.StopReason = "使用者停止會議"
		m.FinishedAt = time.Now()
		a.writeMeetingMinutesLocked(m)
		a.store.Save()
	}
	a.mu.Unlock()
	return m, nil
}

// meetingVeto vetoes the decision: stops a running meeting and cancels
// pending/held decision action tasks. Already-completed actions are not
// undone (stated honestly in the UI/docs).
func (a *app) meetingVeto(id string) (*Meeting, error) {
	a.mu.Lock()
	m := a.findMeeting(id)
	a.mu.Unlock()
	if m == nil {
		return nil, fmt.Errorf("找不到會議 %s", id)
	}
	rt := a.meetingRT(m.ID)
	if rt != nil {
		rt.mu.Lock()
		rt.vetoed = true
		rt.mu.Unlock()
		rt.cancelAll()
	}
	a.mu.Lock()
	m.Vetoed = true
	m.DecisionOutcome = "vetoed"
	for i := range m.ActionItems {
		ai := &m.ActionItems[i]
		if ai.Status == "pending" || ai.Status == "held" {
			ai.Status = "vetoed"
			if ai.TaskID != "" {
				if t := a.store.FindTask(ai.TaskID); t != nil && t.Status == "WaitingForHuman" {
					a.store.Transition(t, "Cancelled")
				}
			}
		}
	}
	// Resolve open meeting-action inbox items for this meeting.
	for _, it := range a.store.State.Inbox {
		if it.MeetingID == m.ID && it.Kind == "meeting-action" && it.Status == "open" {
			it.Status = "rejected"
			it.ResolvedAt = time.Now()
		}
	}
	if rt == nil && !meetingTerminal(m) {
		m.Phase, m.Status = "cancelled", "cancelled"
		m.StopReason = "使用者否決（veto）"
		m.FinishedAt = time.Now()
	}
	a.store.Audit("meeting.veto", m.ID)
	a.store.Save()
	a.mu.Unlock()
	if rt != nil {
		a.meetingEmit(m, rt, MeetingEvent{Type: "decision", Text: "🚫 使用者否決決策，行動已取消"})
	}
	return m, nil
}

// resolveMeetingEscalation applies the human decision on an escalated
// meeting. Approve runs decision actions (high-risk still held per item);
// reject cancels. Runs synchronously; web callers spawn it.
func (a *app) resolveMeetingEscalation(m *Meeting, approve bool, opts meetingOptions) {
	rt := a.registerMeetingRT(m, opts)
	defer close(rt.done)
	if !approve {
		a.mu.Lock()
		for i := range m.ActionItems {
			if m.ActionItems[i].Status == "pending" {
				m.ActionItems[i].Status = "cancelled"
			}
		}
		m.Decision += "\n使用者拒絕，會議行動取消。"
		a.store.Save()
		a.mu.Unlock()
		a.finishMeeting(m, rt, "cancelled", "cancelled")
		return
	}
	a.mu.Lock()
	m.Status = "running"
	m.Phase = "decision"
	m.DecisionOutcome = "approved"
	m.Decision += "\n使用者核准升級決策，開始執行行動（高風險逐項核准）。"
	a.store.Save()
	a.mu.Unlock()
	a.setMeetingPhase(m, rt, "decision")
	a.runMeetingActions(m, rt)
	if _, vetoed := rt.flags(); vetoed {
		a.finishMeeting(m, rt, "cancelled", "vetoed")
		return
	}
	a.finishMeeting(m, rt, "done", "approved")
}

func (a *app) waitMeeting(id string, timeout time.Duration) *Meeting {
	rt := a.meetingRT(id)
	if rt != nil {
		select {
		case <-rt.done:
		case <-time.After(timeout):
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.findMeeting(id)
}

// ---------- view ----------

func copyMeeting(a *app, m *Meeting) *Meeting {
	a.mu.Lock()
	defer a.mu.Unlock()
	data, _ := json.Marshal(m)
	var cp Meeting
	json.Unmarshal(data, &cp)
	// Reflect held-action task progress (approved via inbox after finish).
	for i := range cp.ActionItems {
		ai := &cp.ActionItems[i]
		if ai.TaskID == "" {
			continue
		}
		if t := a.store.FindTask(ai.TaskID); t != nil {
			switch t.Status {
			case "Completed":
				ai.Status = "completed"
			case "Running", "Verifying":
				if ai.Status == "held" {
					ai.Status = "running"
				}
			case "Cancelled":
				if ai.Status == "held" {
					ai.Status = "cancelled"
				}
			case "Failed":
				if ai.Status == "held" || ai.Status == "running" {
					ai.Status = "failed"
				}
			}
		}
	}
	if cp.Speeches == nil {
		cp.Speeches = []MeetingSpeech{}
	}
	if cp.Proposals == nil {
		cp.Proposals = []MeetingProposal{}
	}
	if cp.Votes == nil {
		cp.Votes = []MeetingVote{}
	}
	if cp.ActionItems == nil {
		cp.ActionItems = []MeetingActionItem{}
	}
	if cp.Interjections == nil {
		cp.Interjections = []MeetingInterjection{}
	}
	return &cp
}

func (a *app) meetingView(m *Meeting) map[string]any {
	cp := copyMeeting(a, m)
	bots, _ := LoadBots(a.store.Home)
	meta := map[string]any{}
	for _, b := range bots {
		meta[b.ID] = map[string]any{"id": b.ID, "name": b.Name, "emoji": botEmojiFor(b), "color": botColorFor(b), "role": b.Role}
	}
	ap, rj, ab := meetingTally(cp)
	return map[string]any{
		"meeting": cp, "bots": meta,
		"tally":    map[string]int{"approve": ap, "reject": rj, "abstain": ab},
		"phase_zh": meetingPhaseZh(cp.Phase),
	}
}

// ---------- Web API ----------

func (ws *webServer) meetingsAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	rest := strings.Trim(strings.TrimPrefix(path, "meetings"), "/")
	type startBody struct {
		Topic        string   `json:"topic"`
		Participants []string `json:"participants"`
		Chair        string   `json:"chair"`
		Agenda       []string `json:"agenda"`
		MaxRounds    int      `json:"max_rounds"`
		BudgetTokens int64    `json:"budget_tokens"`
		TimeLimitSec int      `json:"time_limit_sec"`
		By           string   `json:"by"`
		Reason       string   `json:"reason"`
	}
	switch {
	case rest == "" && r.Method == "GET":
		a.mu.Lock()
		var out []map[string]any
		for _, m := range a.store.State.Meetings {
			out = append(out, map[string]any{"id": m.ID, "topic": m.Topic, "chair": m.Chair,
				"participants": m.Participants, "phase": m.Phase, "phase_zh": meetingPhaseZh(m.Phase),
				"status": m.Status, "demo": m.Demo, "decision": m.Decision,
				"decision_outcome": m.DecisionOutcome, "current_speaker": m.CurrentSpeaker,
				"speeches": len(m.Speeches), "created_at": m.CreatedAt, "updated_at": m.UpdatedAt})
		}
		a.mu.Unlock()
		if out == nil {
			out = []map[string]any{}
		}
		writeJSON(w, 200, out)
	case rest == "" && r.Method == "POST":
		var body startBody
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": "格式錯誤"})
			return
		}
		m, err := a.startMeeting(body.Topic, body.Participants, body.Chair, body.Agenda,
			MeetingLimits{MaxRounds: body.MaxRounds, BudgetTokens: body.BudgetTokens, TimeLimitSec: body.TimeLimitSec},
			"web", meetingOptions{})
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, a.meetingView(m))
	case rest == "propose" && r.Method == "POST":
		var body startBody
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": "格式錯誤"})
			return
		}
		m, it, err := a.proposeMeeting(body.Topic, body.Participants, body.Chair, body.By, body.Reason,
			MeetingLimits{MaxRounds: body.MaxRounds, BudgetTokens: body.BudgetTokens, TimeLimitSec: body.TimeLimitSec})
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		out := a.meetingView(m)
		out["inbox_id"] = it.ID
		out["message"] = "已提議開會，進「需要你」等核准"
		writeJSON(w, 200, out)
	default:
		parts := strings.Split(rest, "/")
		a.mu.Lock()
		m := a.findMeeting(parts[0])
		a.mu.Unlock()
		if m == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這個會議"})
			return
		}
		switch {
		case len(parts) == 1 && r.Method == "GET":
			writeJSON(w, 200, a.meetingView(m))
		case len(parts) == 2 && parts[1] == "events" && r.Method == "GET":
			ws.meetingEvents(w, r, m)
		case len(parts) == 2 && parts[1] == "interject" && r.Method == "POST":
			var body struct {
				Text string `json:"text"`
			}
			json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
			if _, err := a.meetingInterject(m.ID, body.Text); err != nil {
				writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
				return
			}
			writeJSON(w, 200, a.meetingView(m))
		case len(parts) == 2 && parts[1] == "stop" && r.Method == "POST":
			if _, err := a.meetingStop(m.ID); err != nil {
				writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
				return
			}
			writeJSON(w, 200, a.meetingView(m))
		case len(parts) == 2 && parts[1] == "veto" && r.Method == "POST":
			if _, err := a.meetingVeto(m.ID); err != nil {
				writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
				return
			}
			writeJSON(w, 200, a.meetingView(m))
		default:
			writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
		}
	}
}

// meetingEvents streams SSE: replay from stored speeches/votes/decision on
// connect, then live speech/phase/vote/decision/action events + heartbeat.
func (ws *webServer) meetingEvents(w http.ResponseWriter, r *http.Request, m *Meeting) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, 500, map[string]any{"error": "這個伺服器不支援串流"})
		return
	}
	a := ws.app
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	var seq int64
	send := func(ev MeetingEvent) bool {
		seq++
		ev.Seq = seq
		ev.MeetingID = m.ID
		if ev.At.IsZero() {
			ev.At = time.Now()
		}
		data, _ := json.Marshal(ev)
		if _, err := fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", ev.Seq, ev.Type, data); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}
	rt := a.meetingRT(m.ID)
	var ch chan MeetingEvent
	if rt != nil {
		ch = make(chan MeetingEvent, 64)
		rt.mu.Lock()
		rt.subs[ch] = true
		rt.mu.Unlock()
		defer func() {
			rt.mu.Lock()
			delete(rt.subs, ch)
			rt.mu.Unlock()
		}()
	}
	// Replay stored state (works after restart / for past meetings).
	snap := copyMeeting(a, m)
	maxSpeechSeq := 0
	if !send(MeetingEvent{Type: "phase", Phase: snap.Phase, Status: snap.Status, Speaker: snap.CurrentSpeaker,
		Text: meetingPhaseZh(snap.Phase)}) {
		return
	}
	for i := range snap.Speeches {
		sp := snap.Speeches[i]
		maxSpeechSeq = sp.Seq
		if !send(MeetingEvent{Type: "speech", Phase: sp.Phase, Speaker: sp.BotID, Speech: &sp, Status: snap.Status}) {
			return
		}
	}
	seenVotes := map[string]bool{}
	for i := range snap.Votes {
		v := snap.Votes[i]
		seenVotes[v.BotID] = true
		if !send(MeetingEvent{Type: "vote", Phase: "vote", Speaker: v.BotID, Vote: &v, Status: snap.Status}) {
			return
		}
	}
	if snap.Decision != "" {
		if !send(MeetingEvent{Type: "decision", Phase: snap.Phase, Text: snap.Decision, Status: snap.Status}) {
			return
		}
	}
	if rt == nil || meetingTerminal(snap) {
		send(MeetingEvent{Type: "done", Phase: snap.Phase, Status: snap.Status, Text: meetingPhaseZh(snap.Phase)})
		return
	}
	heartbeat := 5 * time.Second
	if v := os.Getenv("HERDINGCATS_SSE_HEARTBEAT_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			heartbeat = time.Duration(n) * time.Millisecond
		}
	}
	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-rt.done:
			// Drain live events, then final done.
			for {
				select {
				case ev := <-ch:
					if ev.Type == "speech" && ev.Speech != nil && ev.Speech.Seq <= maxSpeechSeq {
						continue
					}
					if !send(ev) {
						return
					}
				default:
					a.mu.Lock()
					phase, status := m.Phase, m.Status
					a.mu.Unlock()
					send(MeetingEvent{Type: "done", Phase: phase, Status: status, Text: meetingPhaseZh(phase)})
					return
				}
			}
		case ev := <-ch:
			if ev.Type == "speech" && ev.Speech != nil && ev.Speech.Seq <= maxSpeechSeq {
				continue // already replayed from stored speeches
			}
			if ev.Type == "vote" && ev.Vote != nil && seenVotes[ev.Vote.BotID] {
				continue
			}
			if ev.Speech != nil && ev.Speech.Seq > maxSpeechSeq {
				maxSpeechSeq = ev.Speech.Seq
			}
			if !send(ev) {
				return
			}
		case <-ticker.C:
			a.mu.Lock()
			phase, status, speaker := m.Phase, m.Status, m.CurrentSpeaker
			a.mu.Unlock()
			if !send(MeetingEvent{Type: "heartbeat", Phase: phase, Status: status, Speaker: speaker}) {
				return
			}
		}
	}
}

// ---------- inbox integration ----------

// handleMeetingInbox applies approve/reject for meeting-proposal and
// meeting-escalation inbox items. handled=false means generic inbox flow.
// Caller must NOT hold a.mu. Escalation actions run via spawn when async.
func (a *app) handleMeetingInbox(it *InboxItem, action string, async bool) (handled bool, m *Meeting, msg string, err error) {
	if it.Kind != "meeting-proposal" && it.Kind != "meeting-escalation" {
		return false, nil, "", nil
	}
	if action != "approve" && action != "reject" {
		return true, nil, "", fmt.Errorf("會議事項只能 approve（核准）或 reject（拒絕）")
	}
	a.mu.Lock()
	m = a.findMeeting(it.MeetingID)
	if m == nil {
		a.mu.Unlock()
		return true, nil, "", fmt.Errorf("找不到會議 %s", it.MeetingID)
	}
	it.Status = map[string]string{"approve": "approved", "reject": "rejected"}[action]
	it.ResolvedAt = time.Now()
	a.store.Audit("inbox."+action, it.ID+" meeting="+m.ID)
	a.store.Save()
	a.mu.Unlock()

	if it.Kind == "meeting-proposal" {
		if action == "reject" {
			a.mu.Lock()
			m.Phase, m.Status, m.DecisionOutcome = "cancelled", "cancelled", "cancelled"
			m.StopReason = "使用者拒絕 Bot 的開會提議"
			m.FinishedAt = time.Now()
			a.store.Save()
			a.mu.Unlock()
			return true, m, "已拒絕開會提議，會議取消", nil
		}
		if err := a.launchMeeting(m, meetingOptions{forceDemo: m.Demo}); err != nil {
			return true, m, "", err
		}
		return true, m, "✅ 已核准，會議開始", nil
	}
	// meeting-escalation
	opts := meetingOptions{forceDemo: m.Demo}
	if async && a.spawn(func() { a.resolveMeetingEscalation(m, action == "approve", opts) }) {
		if action == "approve" {
			return true, m, "✅ 已核准升級決策，行動執行中（高風險逐項核准）", nil
		}
		return true, m, "已拒絕，會議行動取消中", nil
	}
	a.resolveMeetingEscalation(m, action == "approve", opts)
	if action == "approve" {
		return true, m, "✅ 已核准升級決策，行動已處理（高風險逐項核准）", nil
	}
	return true, m, "已拒絕，會議行動取消", nil
}

// ---------- CLI ----------

func (a *app) printMeeting(m *Meeting) {
	cp := copyMeeting(a, m)
	label := ""
	if cp.Demo {
		label = "（DEMO 練習模式：模擬發言）"
	}
	a.printf("🗣️ 會議 %s [%s] %s%s", cp.ID, meetingPhaseZh(cp.Phase), cp.Topic, label)
	a.printf("主席 %s · 參加者 %s · 上限：%d 輪/%d 發言", cp.Chair, strings.Join(cp.Participants, "、"),
		cp.Limits.MaxRounds, cp.Limits.MaxSpeeches)
	if cp.CurrentSpeaker != "" {
		a.printf("🎤 發言中：%s", cp.CurrentSpeaker)
	}
	for _, sp := range cp.Speeches {
		a.printf("\n[%s] %s：%s", meetingPhaseZh(sp.Phase), sp.BotID, sp.Text)
	}
	for _, in := range cp.Interjections {
		a.printf("\n[使用者插話] %s", in.Text)
	}
	if len(cp.Votes) > 0 {
		ap, rj, ab := meetingTally(cp)
		a.printf("\n🗳️ 投票：贊成 %d、反對 %d、棄權 %d", ap, rj, ab)
		for _, v := range cp.Votes {
			a.printf("  %s：%s", v.BotID, v.Choice)
		}
	}
	if cp.Decision != "" {
		a.printf("\n⚖️ 決策：%s", cp.Decision)
	}
	for _, ai := range cp.ActionItems {
		a.printf("  行動 [%s/%s] %s（負責 %s，任務 %s）%s", ai.Risk, ai.Status, ai.Title, ai.BotID,
			firstNonEmpty(ai.TaskID, "-"), ai.RiskWhy)
	}
	if cp.MinutesArtifactID != "" {
		a.printf("📦 會議紀錄成果：%s（artifact show %s）", cp.MinutesArtifactID, cp.MinutesArtifactID)
	}
	if cp.StopReason != "" {
		a.printf("停止原因：%s", cp.StopReason)
	}
}

// reloadMeetingFromDisk reads a fresh snapshot for cross-process watch.
func (a *app) reloadMeetingFromDisk(id string) *Meeting {
	data, err := os.ReadFile(a.store.Home + "/state.json")
	if err != nil {
		return nil
	}
	var st State
	if json.Unmarshal(data, &st) != nil {
		return nil
	}
	for _, m := range st.Meetings {
		if m.ID == id || strings.HasPrefix(m.ID, id) {
			return m
		}
	}
	return nil
}

func (a *app) cmdMeeting(args []string) error {
	if len(args) == 0 {
		return usageErr("meeting start \"<議題>\" [--bots a,b] [--chair X] | list | show <id> | watch <id> | propose \"<議題>\" [--by bot] | interject <id> \"<話>\" | stop <id> | veto <id>")
	}
	pos, flags := parseArgs(args[1:])
	limits := MeetingLimits{}
	limits.MaxRounds, _ = strconv.Atoi(flags["max-rounds"])
	limits.BudgetTokens, _ = strconv.ParseInt(flags["budget"], 10, 64)
	limits.TimeLimitSec, _ = strconv.Atoi(flags["time-limit"])
	var bots []string
	if flags["bots"] != "" {
		bots = strings.Split(flags["bots"], ",")
	}
	switch args[0] {
	case "start":
		if len(pos) == 0 {
			return usageErr("meeting start \"<議題>\" [--bots a,b,c] [--chair chief-of-staff]")
		}
		var agenda []string
		if flags["agenda"] != "" {
			agenda = strings.Split(flags["agenda"], ";")
		}
		m, err := a.startMeeting(strings.Join(pos, " "), bots, flags["chair"], agenda, limits, "cli",
			meetingOptions{forceDemo: flags["demo"] == "true"})
		if err != nil {
			return err
		}
		if flags["async"] == "true" {
			a.printf("會議 %s 已開始（meeting watch %s 即時看，Web 介面「🗣️ Bot 會議」也可看）", m.ID, m.ID)
			return nil
		}
		m = a.waitMeeting(m.ID, 35*time.Minute)
		if a.json {
			a.printJSON(a.meetingView(m))
			return nil
		}
		a.printMeeting(m)
		return nil
	case "propose":
		if len(pos) == 0 {
			return usageErr("meeting propose \"<議題>\" [--by <bot>] [--bots a,b]")
		}
		m, it, err := a.proposeMeeting(strings.Join(pos, " "), bots, flags["chair"], flags["by"], flags["reason"], limits)
		if err != nil {
			return err
		}
		if a.json {
			out := a.meetingView(m)
			out["inbox_id"] = it.ID
			a.printJSON(out)
			return nil
		}
		a.printf("Bot 提議開會「%s」（會議 %s），已進「需要你」收件匣 %s：inbox approve %s 核准開始，inbox reject %s 取消。",
			m.Topic, m.ID, it.ID, it.ID, it.ID)
		return nil
	case "list":
		a.mu.Lock()
		ms := a.store.State.Meetings
		a.mu.Unlock()
		if a.json {
			var out []map[string]any
			for _, m := range ms {
				out = append(out, a.meetingView(m))
			}
			a.printJSON(out)
			return nil
		}
		if len(ms) == 0 {
			a.printf("還沒有會議。meeting start \"要不要導入 X\" 試試，或在 Web 介面「🗣️ Bot 會議」開一場。")
			return nil
		}
		for _, m := range ms {
			a.printf("%s [%s] %s（主席 %s，參加者 %s，%d 發言）", m.ID, meetingPhaseZh(m.Phase),
				truncateRunes(m.Topic, 60), m.Chair, strings.Join(m.Participants, ","), len(m.Speeches))
		}
		return nil
	case "show":
		if len(pos) == 0 {
			return usageErr("meeting show <id>")
		}
		a.mu.Lock()
		m := a.findMeeting(pos[0])
		a.mu.Unlock()
		if m == nil {
			return fmt.Errorf("找不到會議 %s", pos[0])
		}
		if a.json {
			a.printJSON(a.meetingView(m))
			return nil
		}
		a.printMeeting(m)
		return nil
	case "watch":
		if len(pos) == 0 {
			return usageErr("meeting watch <id>")
		}
		return a.watchMeetingCLI(pos[0])
	case "interject":
		if len(pos) < 2 {
			return usageErr("meeting interject <id> \"<話>\"")
		}
		if _, err := a.meetingInterject(pos[0], strings.Join(pos[1:], " ")); err != nil {
			return err
		}
		a.printf("已插話，下一位發言的 Bot 會看到。")
		return nil
	case "stop":
		if len(pos) == 0 {
			return usageErr("meeting stop <id>")
		}
		m, err := a.meetingStop(pos[0])
		if err != nil {
			return err
		}
		a.printf("會議 %s 停止中/已停止。", m.ID)
		return nil
	case "veto":
		if len(pos) == 0 {
			return usageErr("meeting veto <id>")
		}
		m, err := a.meetingVeto(pos[0])
		if err != nil {
			return err
		}
		a.printf("已否決會議 %s 的決策行動（已完成的行動不會自動還原）。", m.ID)
		return nil
	}
	return usageErr("meeting start|list|show|watch|propose|interject|stop|veto")
}

// watchMeetingCLI streams speeches to the terminal: in-process runtime
// when this process owns the meeting, otherwise polls state.json (the
// web process writes it) so cross-process watch still works.
func (a *app) watchMeetingCLI(id string) error {
	a.mu.Lock()
	m := a.findMeeting(id)
	a.mu.Unlock()
	if m == nil {
		return fmt.Errorf("找不到會議 %s", id)
	}
	a.printf("👀 觀看會議 %s「%s」（Ctrl+C 離開觀看，不會停止會議）", m.ID, m.Topic)
	printed := 0
	deadline := time.Now().Add(35 * time.Minute)
	for {
		var snap *Meeting
		if a.meetingRT(m.ID) != nil {
			snap = copyMeeting(a, m)
		} else if disk := a.reloadMeetingFromDisk(m.ID); disk != nil {
			snap = disk
		} else {
			snap = copyMeeting(a, m)
		}
		for printed < len(snap.Speeches) {
			sp := snap.Speeches[printed]
			a.printf("\n[%s] %s：%s", meetingPhaseZh(sp.Phase), sp.BotID, sp.Text)
			printed++
		}
		if meetingTerminal(snap) {
			if snap.Decision != "" {
				a.printf("\n⚖️ 決策：%s", snap.Decision)
			}
			for _, ai := range snap.ActionItems {
				a.printf("  行動 [%s/%s] %s（負責 %s，任務 %s）", ai.Risk, ai.Status, ai.Title, ai.BotID, firstNonEmpty(ai.TaskID, "-"))
			}
			a.printf("會議結束：%s", meetingPhaseZh(snap.Phase))
			return nil
		}
		if snap.Status == "proposed" {
			a.printf("會議還在等核准（inbox approve 後開始）。")
			return nil
		}
		if time.Now().After(deadline) {
			a.printf("觀看逾時，會議仍在進行（meeting show %s 看最新）。", m.ID)
			return nil
		}
		time.Sleep(300 * time.Millisecond)
	}
}
