package core

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func meetingTestEnv(t *testing.T) *app {
	t.Helper()
	t.Setenv("HERDINGCATS_MEETING_PACE_MS", "0")
	t.Setenv("HERDINGCATS_DEMO_STREAM_MS", "0")
	a, _ := testApp(t)
	return a
}

func TestMeetingDemoFlowProposalVoteDecisionActions(t *testing.T) {
	a := meetingTestEnv(t)
	m, err := a.startMeeting("前端登入頁要不要改版", []string{"architect", "frontend-engineer", "verification-engineer"},
		"", nil, MeetingLimits{}, "test", meetingOptions{forceDemo: true})
	if err != nil {
		t.Fatal(err)
	}
	if m.Chair != "chief-of-staff" {
		t.Fatalf("chair=%s want chief-of-staff default", m.Chair)
	}
	m = a.waitMeeting(m.ID, 60*time.Second)
	if m.Phase != "done" || m.DecisionOutcome != "approved" {
		t.Fatalf("phase=%s outcome=%s decision=%s stop=%s", m.Phase, m.DecisionOutcome, m.Decision, m.StopReason)
	}
	phases := map[string]int{}
	for _, sp := range m.Speeches {
		phases[sp.Phase]++
		if !sp.Demo || !strings.Contains(sp.Text, "DEMO") {
			t.Fatalf("demo speech not labeled: %+v", sp)
		}
		if sp.TaskID == "" {
			t.Fatalf("speech without task: %+v", sp)
		}
		if task := a.store.FindTask(sp.TaskID); task == nil || task.Source != "meeting" {
			t.Fatalf("speech task missing/wrong source: %+v", task)
		}
	}
	for _, ph := range []string{"agenda", "proposals", "critique", "revision", "vote", "decision"} {
		if phases[ph] == 0 {
			t.Fatalf("missing phase %s in %v", ph, phases)
		}
	}
	if len(m.Proposals) < 3 {
		t.Fatalf("proposals=%d", len(m.Proposals))
	}
	ap, rj, ab := meetingTally(m)
	if ap != 3 || rj != 0 || ab != 0 {
		t.Fatalf("tally %d/%d/%d", ap, rj, ab)
	}
	if len(m.ActionItems) == 0 {
		t.Fatal("no action items")
	}
	for _, ai := range m.ActionItems {
		if ai.Risk != "low" || ai.Status != "completed" || ai.TaskID == "" {
			t.Fatalf("low-risk action not auto-run: %+v", ai)
		}
		if task := a.store.FindTask(ai.TaskID); task == nil || task.Status != "Completed" || task.Source != "meeting-action" {
			t.Fatalf("action task: %+v", task)
		}
	}
	if m.MinutesArtifactID == "" {
		t.Fatal("minutes artifact missing")
	}
	art := a.findArtifact(m.MinutesArtifactID)
	if art == nil || art.CurrentVersion < 1 || !strings.Contains(art.current().Content, "會議紀錄") ||
		!strings.Contains(art.current().Content, "DEMO") {
		t.Fatalf("minutes artifact: %+v", art)
	}
	// Persisted in state.
	if a.findMeeting(m.ID) == nil {
		t.Fatal("meeting not persisted in state")
	}
}

func fakeMeetingSpeech(votes map[string]string, chairVote string) func(m *Meeting, botID, phase string) (string, error) {
	return func(m *Meeting, botID, phase string) (string, error) {
		switch phase {
		case "agenda":
			return "開場", nil
		case "proposals", "revision":
			return "提案：小步做\n行動：整理驗收清單（負責：" + botID + "）", nil
		case "critique":
			return "風險是範圍不清", nil
		case "vote":
			return "VOTE: " + votes[botID] + "\n理由", nil
		case "decision":
			return "VOTE: " + chairVote + "\n裁決", nil
		}
		return "發言", nil
	}
}

func TestMeetingTieChairAbstainEscalatesThenApproveRuns(t *testing.T) {
	a := meetingTestEnv(t)
	opts := meetingOptions{speechFn: fakeMeetingSpeech(
		map[string]string{"architect": "approve", "code-reviewer": "reject"}, "abstain")}
	m, err := a.startMeeting("要不要導入新框架", []string{"architect", "code-reviewer"}, "", nil,
		MeetingLimits{}, "test", opts)
	if err != nil {
		t.Fatal(err)
	}
	m = a.waitMeeting(m.ID, 30*time.Second)
	if m.Phase != "escalated" || m.DecisionOutcome != "escalated" {
		t.Fatalf("phase=%s outcome=%s", m.Phase, m.DecisionOutcome)
	}
	for _, ai := range m.ActionItems {
		if ai.TaskID != "" || ai.Status != "pending" {
			t.Fatalf("escalated action must not run before approval: %+v", ai)
		}
	}
	var it *InboxItem
	for _, x := range a.store.State.Inbox {
		if x.Kind == "meeting-escalation" && x.MeetingID == m.ID && x.Status == "open" {
			it = x
		}
	}
	if it == nil {
		t.Fatal("escalation inbox item missing")
	}
	handled, m2, _, err := a.handleMeetingInbox(it, "approve", false)
	if !handled || err != nil {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
	if m2.Phase != "done" || m2.DecisionOutcome != "approved" {
		t.Fatalf("after approve phase=%s outcome=%s", m2.Phase, m2.DecisionOutcome)
	}
	for _, ai := range m2.ActionItems {
		if ai.Status != "completed" || ai.TaskID == "" {
			t.Fatalf("action after escalation approve: %+v", ai)
		}
	}
	if art := a.findArtifact(m2.MinutesArtifactID); art == nil || art.CurrentVersion < 2 {
		t.Fatalf("minutes should be versioned on escalation resolve: %+v", art)
	}
}

func TestMeetingTieHighRiskEscalatesWithoutChairTiebreak(t *testing.T) {
	a := meetingTestEnv(t)
	fn := func(m *Meeting, botID, phase string) (string, error) {
		switch phase {
		case "proposals", "revision":
			return "提案：清理\n行動：刪除正式資料庫舊資料（負責：" + botID + "）", nil
		case "vote":
			if botID == "architect" {
				return "VOTE: approve", nil
			}
			return "VOTE: reject", nil
		case "decision":
			t.Error("chair tiebreak must not run for tie+high-risk")
			return "VOTE: approve", nil
		}
		return "發言", nil
	}
	m, err := a.startMeeting("清理資料", []string{"architect", "code-reviewer"}, "", nil,
		MeetingLimits{}, "test", meetingOptions{speechFn: fn})
	if err != nil {
		t.Fatal(err)
	}
	m = a.waitMeeting(m.ID, 30*time.Second)
	if m.Phase != "escalated" {
		t.Fatalf("phase=%s decision=%s", m.Phase, m.Decision)
	}
}

func TestMeetingLimitsStop(t *testing.T) {
	a := meetingTestEnv(t)
	m, err := a.startMeeting("限制測試", []string{"architect", "code-reviewer", "verification-engineer"},
		"", nil, MeetingLimits{MaxSpeeches: 3}, "test", meetingOptions{forceDemo: true})
	if err != nil {
		t.Fatal(err)
	}
	m = a.waitMeeting(m.ID, 30*time.Second)
	if m.Phase != "cancelled" || len(m.Speeches) > 3 || !strings.Contains(m.StopReason, "上限") {
		t.Fatalf("phase=%s speeches=%d stop=%s", m.Phase, len(m.Speeches), m.StopReason)
	}
	// Budget + time + loop limit units.
	bm := &Meeting{Limits: MeetingLimits{MaxSpeeches: 99, BudgetTokens: 100, TimeLimitSec: 3600},
		UsedTokens: 100, CreatedAt: time.Now()}
	if got := meetingLimitHit(bm); !strings.Contains(got, "預算") {
		t.Fatalf("budget limit=%q", got)
	}
	tm := &Meeting{Limits: MeetingLimits{MaxSpeeches: 99, TimeLimitSec: 1},
		CreatedAt: time.Now().Add(-time.Hour), Speeches: []MeetingSpeech{{Text: "x"}}}
	if got := meetingLimitHit(tm); !strings.Contains(got, "時間") {
		t.Fatalf("time limit=%q", got)
	}
	lm := &Meeting{Limits: MeetingLimits{MaxSpeeches: 99, TimeLimitSec: 3600}, CreatedAt: time.Now(),
		Speeches: []MeetingSpeech{{BotID: "a", Text: "same"}, {BotID: "a", Text: "same"}, {BotID: "a", Text: "same"}}}
	if got := meetingLimitHit(lm); !strings.Contains(got, "迴圈") {
		t.Fatalf("loop limit=%q", got)
	}
}

func TestMeetingVetoStopsAndCancelsHeldActions(t *testing.T) {
	a := meetingTestEnv(t)
	// Veto mid-meeting.
	fn := func(m *Meeting, botID, phase string) (string, error) {
		if phase == "proposals" {
			a.meetingVeto(m.ID)
		}
		return fakeMeetingSpeech(map[string]string{"architect": "approve", "code-reviewer": "approve"}, "approve")(m, botID, phase)
	}
	m, err := a.startMeeting("否決測試", []string{"architect", "code-reviewer"}, "", nil,
		MeetingLimits{}, "test", meetingOptions{speechFn: fn})
	if err != nil {
		t.Fatal(err)
	}
	m = a.waitMeeting(m.ID, 30*time.Second)
	if m.DecisionOutcome != "vetoed" || !m.Vetoed {
		t.Fatalf("outcome=%s vetoed=%v phase=%s", m.DecisionOutcome, m.Vetoed, m.Phase)
	}
	for _, ai := range m.ActionItems {
		if ai.TaskID != "" {
			t.Fatalf("vetoed meeting ran action: %+v", ai)
		}
	}
	// Veto held high-risk actions after decision.
	m2, err := a.startMeeting("刪除正式資料庫舊資料", []string{"architect", "code-reviewer"}, "", nil,
		MeetingLimits{}, "test", meetingOptions{forceDemo: true})
	if err != nil {
		t.Fatal(err)
	}
	m2 = a.waitMeeting(m2.ID, 30*time.Second)
	held := 0
	for _, ai := range m2.ActionItems {
		if ai.Status == "held" {
			held++
		}
	}
	if held == 0 {
		t.Fatalf("expected held actions: %+v", m2.ActionItems)
	}
	if _, err := a.meetingVeto(m2.ID); err != nil {
		t.Fatal(err)
	}
	for _, ai := range m2.ActionItems {
		if ai.Status == "held" {
			t.Fatalf("held action survived veto: %+v", ai)
		}
		if ai.TaskID != "" {
			if task := a.store.FindTask(ai.TaskID); task != nil && task.Status == "WaitingForHuman" {
				t.Fatalf("held task not cancelled by veto: %+v", task)
			}
		}
	}
}

func TestMeetingHighRiskHeldThenInboxApproveRuns(t *testing.T) {
	a := meetingTestEnv(t)
	m, err := a.startMeeting("刪除正式資料庫舊資料", []string{"architect", "code-reviewer"}, "", nil,
		MeetingLimits{}, "test", meetingOptions{forceDemo: true})
	if err != nil {
		t.Fatal(err)
	}
	m = a.waitMeeting(m.ID, 30*time.Second)
	if m.Phase != "done" || m.DecisionOutcome != "approved" {
		t.Fatalf("phase=%s outcome=%s", m.Phase, m.DecisionOutcome)
	}
	var heldItem *InboxItem
	for _, ai := range m.ActionItems {
		if ai.Risk != "high" || ai.Status != "held" || ai.TaskID == "" {
			t.Fatalf("high-risk action not held: %+v", ai)
		}
		task := a.store.FindTask(ai.TaskID)
		if task == nil || task.Status != "WaitingForHuman" {
			t.Fatalf("held task status: %+v", task)
		}
	}
	a.syncInbox()
	for _, it := range a.store.State.Inbox {
		if it.Kind == "meeting-action" && it.MeetingID == m.ID && it.Status == "open" && heldItem == nil {
			heldItem = it
		}
		if it.Kind == "question" && it.TaskID != "" {
			if task := a.store.FindTask(it.TaskID); task != nil && task.Source == "meeting-action" {
				t.Fatalf("duplicate generic waiting inbox for held meeting action: %+v", it)
			}
		}
	}
	if heldItem == nil {
		t.Fatal("meeting-action inbox item missing")
	}
	if err := a.cmdInbox([]string{"approve", heldItem.ID}); err != nil {
		t.Fatal(err)
	}
	task := a.store.FindTask(heldItem.TaskID)
	if task.Status != "Completed" {
		t.Fatalf("approved held task status=%s err=%s", task.Status, task.Error)
	}
	view := a.meetingView(m)
	cp := view["meeting"].(*Meeting)
	found := false
	for _, ai := range cp.ActionItems {
		if ai.TaskID == heldItem.TaskID && ai.Status == "completed" {
			found = true
		}
	}
	if !found {
		t.Fatalf("meeting view does not reflect approved action: %+v", cp.ActionItems)
	}
}

func TestMeetingProposeInboxApproveStartsAndRejectCancels(t *testing.T) {
	a := meetingTestEnv(t)
	m, it, err := a.proposeMeeting("要不要加快取", []string{"architect", "code-reviewer"}, "", "architect", "效能瓶頸", MeetingLimits{})
	if err != nil {
		t.Fatal(err)
	}
	if m.Status != "proposed" || it.Kind != "meeting-proposal" || it.Status != "open" {
		t.Fatalf("proposed m=%+v it=%+v", m, it)
	}
	handled, _, msg, err := a.handleMeetingInbox(it, "approve", false)
	if !handled || err != nil || !strings.Contains(msg, "會議開始") {
		t.Fatalf("handled=%v msg=%s err=%v", handled, msg, err)
	}
	m = a.waitMeeting(m.ID, 30*time.Second)
	if m.Phase != "done" {
		t.Fatalf("approved proposal meeting phase=%s", m.Phase)
	}
	m2, it2, err := a.proposeMeeting("另一個議題", nil, "", "", "", MeetingLimits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(m2.Participants) < 2 {
		t.Fatalf("auto-select participants=%v", m2.Participants)
	}
	if _, _, _, err := a.handleMeetingInbox(it2, "reject", false); err != nil {
		t.Fatal(err)
	}
	if m2.Phase != "cancelled" || m2.Status != "cancelled" {
		t.Fatalf("rejected proposal phase=%s status=%s", m2.Phase, m2.Status)
	}
}

func TestMeetingVoteParsingRiskAndAutoSelect(t *testing.T) {
	cases := map[string]string{
		"VOTE: approve\n贊成": "approve",
		"VOTE: reject":      "reject",
		"我反對這個方案":           "reject",
		"我不贊成":              "reject",
		"棄權，因為資訊不足":         "abstain",
		"I approve this":    "approve",
		"abstain":           "abstain",
		"嗯嗯":                "abstain",
	}
	for text, want := range cases {
		if got := parseMeetingVote(text); got != want {
			t.Fatalf("parseMeetingVote(%q)=%s want %s", text, got, want)
		}
	}
	if risk, _ := classifyMeetingActionRisk("刪除正式資料庫"); risk != "high" {
		t.Fatal("destructive must be high")
	}
	if risk, _ := classifyMeetingActionRisk("付款購買授權"); risk != "high" {
		t.Fatal("cost must be high")
	}
	if risk, _ := classifyMeetingActionRisk("整理驗收清單並回報"); risk != "low" {
		t.Fatal("checklist must be low")
	}
	a := meetingTestEnv(t)
	parts := a.autoSelectParticipants("前端 React 登入頁改版", "chief-of-staff")
	found := false
	for _, id := range parts {
		if id == "frontend-engineer" {
			found = true
		}
		if id == "chief-of-staff" || id == "cat-helper" {
			t.Fatalf("auto-select must exclude chair/cat-helper: %v", parts)
		}
	}
	if !found || len(parts) < 3 {
		t.Fatalf("auto-select=%v want frontend-engineer + quorum", parts)
	}
}

func TestMeetingInterjectionInjectedIntoNextSpeech(t *testing.T) {
	a := meetingTestEnv(t)
	m, err := a.createMeeting("插話測試", []string{"architect", "code-reviewer"}, "", nil,
		MeetingLimits{}, "test", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.meetingInterject(m.ID, "預算不能超過一萬元"); err != nil {
		t.Fatal(err)
	}
	if err := a.launchMeeting(m, meetingOptions{forceDemo: true}); err != nil {
		t.Fatal(err)
	}
	m = a.waitMeeting(m.ID, 30*time.Second)
	if len(m.Interjections) != 1 || m.Interjections[0].AppliedSeq == 0 {
		t.Fatalf("interjection not applied: %+v", m.Interjections)
	}
	if !strings.Contains(m.Speeches[0].Text, "預算不能超過一萬元") {
		t.Fatalf("next speech did not see interjection: %s", m.Speeches[0].Text)
	}
	if _, err := a.meetingInterject(m.ID, "太晚了"); err == nil {
		t.Fatal("interject after finish must fail")
	}
}

func TestMeetingSSEEventsReplayAndHeartbeat(t *testing.T) {
	t.Setenv("HERDINGCATS_MEETING_PACE_MS", "120")
	t.Setenv("HERDINGCATS_SSE_HEARTBEAT_MS", "10")
	ws, h := testWeb(t)
	a := ws.app
	// Start via API, then stream events until done (recorder blocks).
	rec := webReq(h, "POST", "/api/meetings",
		`{"topic":"SSE 會議測試","participants":["architect","code-reviewer"]}`, "test-token")
	if rec.Code != 200 {
		t.Fatalf("create meeting code=%d body=%s", rec.Code, rec.Body)
	}
	var view map[string]any
	json.Unmarshal(rec.Body.Bytes(), &view)
	id := view["meeting"].(map[string]any)["id"].(string)
	rec = webReq(h, "GET", "/api/meetings/"+id+"/events", "", "test-token")
	body := rec.Body.String()
	for _, want := range []string{"event: speech", "event: vote", "event: decision", "event: done", "event: heartbeat", "DEMO"} {
		if !strings.Contains(body, want) {
			t.Fatalf("SSE missing %q:\n%s", want, body)
		}
	}
	// Replay for a finished meeting comes from stored speeches.
	rec = webReq(h, "GET", "/api/meetings/"+id+"/events", "", "test-token")
	body = rec.Body.String()
	if !strings.Contains(body, "event: speech") || !strings.Contains(body, "event: done") {
		t.Fatalf("replay SSE:\n%s", body)
	}
	// List + get + propose endpoints.
	if rec := webReq(h, "GET", "/api/meetings", "", "test-token"); rec.Code != 200 ||
		!strings.Contains(rec.Body.String(), id) {
		t.Fatalf("list meetings code=%d body=%s", rec.Code, rec.Body)
	}
	rec = webReq(h, "POST", "/api/meetings/propose", `{"topic":"提議測試","by":"architect"}`, "test-token")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "inbox_id") {
		t.Fatalf("propose code=%d body=%s", rec.Code, rec.Body)
	}
	_ = a
}

func TestMeetingCLIAndOfficeHome(t *testing.T) {
	a, buf := testApp(t)
	t.Setenv("HERDINGCATS_MEETING_PACE_MS", "0")
	if err := a.cmdMeeting([]string{"start", "CLI 會議測試", "--bots", "architect,code-reviewer"}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "決策") || !strings.Contains(out, "DEMO") {
		t.Fatalf("CLI meeting output:\n%s", out)
	}
	if len(a.store.State.Meetings) != 1 {
		t.Fatalf("meetings=%d", len(a.store.State.Meetings))
	}
	id := a.store.State.Meetings[0].ID
	buf.Reset()
	if err := a.cmdMeeting([]string{"list"}); err != nil || !strings.Contains(buf.String(), id) {
		t.Fatalf("list err=%v out=%s", err, buf.String())
	}
	buf.Reset()
	if err := a.cmdMeeting([]string{"watch", id}); err != nil || !strings.Contains(buf.String(), "會議結束") {
		t.Fatalf("watch err=%v out=%s", err, buf.String())
	}
	// Office home: live meeting at the table with speaker bubble.
	m := &Meeting{ID: "meeting-live", Topic: "辦公室會議", Chair: "chief-of-staff",
		Participants: []string{"architect"}, Phase: "proposals", Status: "running",
		CurrentSpeaker: "architect",
		Speeches:       []MeetingSpeech{{Seq: 1, BotID: "architect", Phase: "proposals", Text: "我的提案是小步驗證"}},
		CreatedAt:      time.Now(), UpdatedAt: time.Now()}
	a.store.State.Meetings = append(a.store.State.Meetings, m)
	home := a.buildHome()
	if home.MeetingID != "meeting-live" || home.MeetingSpeaker != "architect" ||
		!strings.Contains(home.MeetingSpeech, "小步驗證") || len(home.Meeting) != 2 {
		t.Fatalf("office meeting home: %+v", home)
	}
}

func TestMeetingUIWiring(t *testing.T) {
	for _, want := range []string{
		`id="tab-meetings"`, `id="view-meetings"`, "meetingTopic", "meetingSeats",
		"meetingSpeeches", "meetingProposals", "meetingTally", "meetingSay",
		"startMeetingUI", "proposeMeetingUI", "sendMeetingInterject",
		"new EventSource('/api/meetings/'+meetingId+'/events",
		"openMeeting('+jsa(m.id)+')",
		"h.meeting_id", "🎤 發言中", "否決決策行動",
	} {
		if !strings.Contains(webHTML, want) {
			t.Fatalf("webHTML missing meeting wiring %q", want)
		}
	}
	if strings.Contains(webHTML, `\\`) {
		t.Fatal("webHTML contains double backslash (raw string bug)")
	}
}
