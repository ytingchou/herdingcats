package core

// Async streaming jobs + stuck detection.
//
// Web chat/ask/group start a Job in a goroutine; progress streams to the
// browser over SSE (text deltas, plain zh-TW tool progress, heartbeats).
// A watchdog notices silence / long tools / long totals and offers
// one-click actions (wait, steer, switch Bot, cheap rerun, cancel) —
// it never auto-kills. Jobs persist in state so a page reload reattaches;
// after a server restart, still-running jobs are marked interrupted.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// reentrantMutex guards store state. Web handlers hold it for a whole
// request, yet some (inbox approve, review follow-up) execute tasks that
// lock store segments again on the same goroutine; async job goroutines
// are different goroutines and correctly block. Stdlib-only goroutine-id
// based reentrancy.
type reentrantMutex struct {
	mu    sync.Mutex
	owner int64
	depth int
}

func goroutineID() int64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	fields := bytes.Fields(buf[:n])
	if len(fields) < 2 {
		return -1
	}
	id, _ := strconv.ParseInt(string(fields[1]), 10, 64)
	return id
}

func (m *reentrantMutex) Lock() {
	id := goroutineID()
	m.mu.Lock()
	if m.owner == id && m.depth > 0 {
		m.depth++
		m.mu.Unlock()
		return
	}
	// Wait until free. The inner mu is only held briefly to check state;
	// ownership is tracked by owner/depth, so spin with Gosched.
	for m.owner != 0 && m.owner != id {
		m.mu.Unlock()
		time.Sleep(time.Millisecond)
		m.mu.Lock()
	}
	m.owner = id
	m.depth = 1
	m.mu.Unlock()
}

// TryLock acquires only if free (or already owned by this goroutine).
// Health/read fast paths use it to serve a cached snapshot instead of
// queueing behind a long task execution.
func (m *reentrantMutex) TryLock() bool {
	id := goroutineID()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.owner == id && m.depth > 0 {
		m.depth++
		return true
	}
	if m.owner != 0 {
		return false
	}
	m.owner = id
	m.depth = 1
	return true
}

func (m *reentrantMutex) Unlock() {
	id := goroutineID()
	m.mu.Lock()
	if m.owner == id {
		m.depth--
		if m.depth <= 0 {
			m.owner = 0
			m.depth = 0
		}
	}
	m.mu.Unlock()
}

type stuckThresholds struct {
	Idle      time.Duration // no events at all
	LongTool  time.Duration // one tool running
	LongTotal time.Duration // whole job
}

// patienceThresholds: 快速提醒 / 一般 / 耐心. Env overrides (seconds) exist
// for tests and smoke checks: HERDINGCATS_STUCK_IDLE / _TOOL / _TOTAL.
func (a *app) patienceThresholds() stuckThresholds {
	a.mu.Lock()
	patience := a.store.State.Patience
	a.mu.Unlock()
	var th stuckThresholds
	switch patience {
	case "fast":
		th = stuckThresholds{20 * time.Second, 90 * time.Second, 8 * time.Minute}
	case "patient":
		th = stuckThresholds{120 * time.Second, 6 * time.Minute, 30 * time.Minute}
	default: // normal
		th = stuckThresholds{45 * time.Second, 3 * time.Minute, 15 * time.Minute}
	}
	envSec := func(name string, dst *time.Duration) {
		if v := os.Getenv(name); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				*dst = time.Duration(n) * time.Second
			}
		}
	}
	envSec("HERDINGCATS_STUCK_IDLE", &th.Idle)
	envSec("HERDINGCATS_STUCK_TOOL", &th.LongTool)
	envSec("HERDINGCATS_STUCK_TOTAL", &th.LongTotal)
	return th
}

func patienceLabel(p string) string {
	switch p {
	case "fast":
		return "快速提醒"
	case "patient":
		return "耐心"
	}
	return "一般"
}

// jobRuntime is the in-memory side of a Job: control, replay buffer, subs.
type jobRuntime struct {
	job     *Job
	control *jobControl
	mu      sync.Mutex
	buffer  []JobEvent // includes text deltas, capped
	subs    map[chan JobEvent]bool
	done    chan struct{}

	lastEventAt time.Time
	toolName    string
	toolSince   time.Time
	notified    map[string]bool // stuck levels already noticed this episode
	lastSave    time.Time
	nowFn       func() time.Time // fake clock for tests
	coalescer   *deltaCoalescer
}

func (rt *jobRuntime) now() time.Time {
	if rt.nowFn != nil {
		return rt.nowFn()
	}
	return time.Now()
}

const jobBufferCap = 2000
const jobPersistedEventsCap = 300

// emit assigns a sequence number, buffers, persists summary, fans out.
func (a *app) emit(rt *jobRuntime, ev JobEvent) {
	// Job fields live in store state: mutate them under a.mu so a
	// concurrent Save() marshal never races PartialText/Events writes.
	// Lock order is always rt.mu -> a.mu.
	rt.mu.Lock()
	a.mu.Lock()
	ev.Seq = rt.job.NextSeq + 1
	rt.job.NextSeq = ev.Seq
	ev.JobID = rt.job.ID
	if ev.At.IsZero() {
		ev.At = rt.now()
	}
	rt.buffer = append(rt.buffer, ev)
	if len(rt.buffer) > jobBufferCap {
		rt.buffer = rt.buffer[len(rt.buffer)-jobBufferCap:]
	}
	if ev.Type != "heartbeat" {
		rt.lastEventAt = ev.At
	}
	if ev.Type == "text" {
		if rt.job.FirstTokenMS == nil && ev.Text != "" {
			ms := ev.At.Sub(rt.job.StartedAt).Milliseconds()
			if ms < 0 {
				ms = 0
			}
			rt.job.FirstTokenMS = &ms
		}
		rt.job.PartialText = capPartialText(rt.job.PartialText + ev.Text)
		rt.notified["idle"] = false // progress: a later silence may notice again
	}
	if ev.Type == "tool" {
		rt.job.LastProgress = ev.Label
		rt.notified["idle"] = false
		if ev.Phase == "start" {
			rt.toolName, rt.toolSince = ev.Tool, ev.At
			rt.notified["long-tool"] = false
		}
		if ev.Phase == "end" {
			rt.toolName, rt.toolSince = "", time.Time{}
		}
	}
	if ev.Type == "status" && ev.Label != "" {
		rt.job.LastProgress = ev.Label
	}
	rt.job.UpdatedAt = ev.At
	// Persist summary events (not text deltas; PartialText carries text),
	// throttled for text so state.json is not rewritten per token.
	persist := ev.Type != "text" && ev.Type != "heartbeat"
	if ev.Type == "text" && time.Since(rt.lastSave) > 2*time.Second {
		persist = true
	}
	if persist {
		if ev.Type != "text" {
			rt.job.Events = append(rt.job.Events, ev)
			if len(rt.job.Events) > jobPersistedEventsCap {
				rt.job.Events = rt.job.Events[len(rt.job.Events)-jobPersistedEventsCap:]
			}
		}
		rt.lastSave = time.Now()
		a.store.Save()
	}
	a.mu.Unlock()
	subs := make([]chan JobEvent, 0, len(rt.subs))
	for ch := range rt.subs {
		subs = append(subs, ch)
	}
	rt.mu.Unlock()
	for _, ch := range subs {
		select {
		case ch <- ev:
		default: // slow subscriber: it can replay from buffer on reconnect
		}
	}
}

func (a *app) registerJobRT(rt *jobRuntime) {
	a.jobMu.Lock()
	defer a.jobMu.Unlock()
	if a.jobRTs == nil {
		a.jobRTs = map[string]*jobRuntime{}
	}
	a.jobRTs[rt.job.ID] = rt
	// Bound runtime map: evict finished runtimes beyond cap (their
	// persisted Job remains; SSE replay falls back to stored events).
	if len(a.jobRTs) > 64 {
		for id, old := range a.jobRTs {
			if len(a.jobRTs) <= 64 {
				break
			}
			if id != rt.job.ID && old.job.Status != "running" {
				delete(a.jobRTs, id)
			}
		}
	}
}

func (a *app) jobRT(id string) *jobRuntime {
	a.jobMu.Lock()
	defer a.jobMu.Unlock()
	return a.jobRTs[id]
}

func (a *app) findJob(id string) *Job {
	for _, j := range a.store.State.Jobs {
		if j.ID == id || strings.HasPrefix(j.ID, id) {
			return j
		}
	}
	return nil
}

// markInterruptedJobs: on web server start, jobs left "running" by a
// previous process are honestly marked interrupted (with retry offered).
func (a *app) markInterruptedJobs() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := 0
	for _, j := range a.store.State.Jobs {
		if j.Status == "running" && a.jobRT(j.ID) == nil {
			j.Status = "interrupted"
			j.Error = "伺服器重新啟動，這個工作被中斷了（不是 Bot 自己失敗）。"
			j.FinishedAt = time.Now()
			j.UpdatedAt = j.FinishedAt
			n++
		}
	}
	if n > 0 {
		a.store.Audit("jobs.interrupted", fmt.Sprintf("%d job(s) interrupted by restart", n))
		a.store.Save()
	}
	return n
}

// startJob creates the task + job and runs it in a goroutine, streaming
// events. Returns immediately; the browser follows via SSE.
func (a *app) startJob(bot *Bot, objective, groupID, label string, opts execOptions, parentJobID string) (*Job, error) {
	a.mu.Lock()
	t, err := a.prepareTask(bot, objective, nil, groupID, opts)
	a.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return a.launchJob(bot, t, objective, groupID, label, opts, parentJobID)
}

// startJobForTask runs an EXISTING task (inbox approve/answer resume or
// retry) as an async streaming Job and returns immediately. The caller
// must have already applied the decision/transition under a.mu.
func (a *app) startJobForTask(bot *Bot, t *Task, label string, opts execOptions) (*Job, error) {
	return a.launchJob(bot, t, t.Objective, t.GroupID, label, opts, "")
}

func (a *app) launchJob(bot *Bot, t *Task, objective, groupID, label string, opts execOptions, parentJobID string) (*Job, error) {
	a.mu.Lock()
	now := time.Now()
	job := &Job{
		ID: a.store.NextID("job"), TaskID: t.ID, BotID: bot.ID, GroupID: groupID,
		Label: label, Objective: objective, Status: "running",
		ParentJobID: parentJobID, Model: opts.modelOverride,
		ProjectID: t.ProjectID, ProjectName: t.ProjectName,
		StartedAt: now, UpdatedAt: now, LastProgress: "🤔 思考中…",
	}
	if opts.conversationID != "" {
		job.ConversationID = opts.conversationID
	} else if opts.source == "web" {
		job.ConversationID = a.activeConversationLocked(bot.ID, groupID).ID
	}
	a.store.State.Jobs = append(a.store.State.Jobs, job)
	if job.ConversationID != "" {
		if conv := a.findConversationLocked(job.ConversationID); conv != nil {
			conv.BotID, conv.GroupID = bot.ID, groupID
			conv.Draft = ""
			a.appendChatLocked(conv, "user", "", job.ID, firstNonEmpty(opts.displayText, objective), "")
			a.syncJobChatLocked(job)
		}
	}
	// keep state bounded: drop oldest finished jobs beyond 100
	if len(a.store.State.Jobs) > 100 {
		kept := a.store.State.Jobs[:0]
		drop := len(a.store.State.Jobs) - 100
		for _, j := range a.store.State.Jobs {
			if drop > 0 && j.Status != "running" {
				drop--
				continue
			}
			kept = append(kept, j)
		}
		a.store.State.Jobs = kept
	}
	a.store.Save()
	a.mu.Unlock()

	rt := &jobRuntime{job: job, control: newJobControl(), subs: map[chan JobEvent]bool{},
		done: make(chan struct{}), lastEventAt: now, notified: map[string]bool{}}
	a.registerJobRT(rt)
	opts.control = rt.control
	coalescer := newDeltaCoalescer(func(se StreamEvent) {
		a.emit(rt, JobEvent{Type: se.Type, Text: se.Text, Label: se.Label, Tool: se.Tool, Phase: se.Phase, ToolID: se.ToolID, Input: se.Input, Output: se.Output, IsError: se.IsError})
	})
	opts.sink = coalescer.sink
	progress := "🤔 " + bot.Name + " 思考中…"
	if t.ProjectName != "" {
		progress = "📁 在專案「" + t.ProjectName + "」工作 · " + progress
	}
	// LastProgress is state: set it under a.mu (emit also locks, but the
	// bare write raced concurrent Save marshaling — -race confirmed).
	a.mu.Lock()
	job.LastProgress = progress
	a.mu.Unlock()
	a.emit(rt, JobEvent{Type: "status", Status: "running", Label: progress})
	rt.coalescer = coalescer
	if !a.spawn(func() { a.runJob(rt, bot, t, opts) }) {
		// Shutting down: never leave a phantom "running" job or an
		// unclosed done channel (watchJob/SSE would wait forever).
		close(rt.done)
		a.mu.Lock()
		job.Status = "cancelled"
		job.Error = "程式正在關閉，工作未開始"
		job.LastProgress = "🛑 已取消（程式關閉中）"
		job.FinishedAt = time.Now()
		job.UpdatedAt = job.FinishedAt
		a.store.Save()
		a.mu.Unlock()
		return job, fmt.Errorf("程式正在關閉，無法開始工作")
	}
	a.spawn(func() { a.watchJob(rt) }) // watchdog is optional; done closes via runJob
	return job, nil
}

func (a *app) runJob(rt *jobRuntime, bot *Bot, t *Task, opts execOptions) {
	defer close(rt.done)
	runErr := a.runTaskOpts(bot, t, opts)
	if rt.coalescer != nil {
		rt.coalescer.flush() // buffered deltas land before done/error event
	}
	mentions := 0
	if runErr == nil {
		mentions = len(a.processResultMentions(bot, t, opts.forceDemo).Created)
	}
	a.mu.Lock()
	rt.job.Complexity, rt.job.RouteDecision, rt.job.RouteReason = t.Complexity, t.RouteDecision, t.RouteReason
	if rt.job.FirstTokenMS == nil {
		rt.job.FirstTokenMS = t.FirstTokenMS
	}
	rt.job.Mentions = mentions
	rt.job.FinishedAt = time.Now()
	rt.job.UpdatedAt = rt.job.FinishedAt
	switch {
	case rt.control.cancelled.Load() || t.Status == "Cancelled":
		rt.job.Status = "cancelled"
		rt.job.Error = errCancelled.Error()
		rt.job.LastProgress = "🛑 已中止"
	case runErr != nil:
		rt.job.Status = "error"
		rt.job.Error = friendlyError(runErr)
		rt.job.LastProgress = "❌ 出錯了"
	case t.Status == "Failed":
		// applyResult records failure on the task but returns nil;
		// the job must not claim ✅ 完成 for a failed task.
		rt.job.Status = "error"
		rt.job.Error = friendlyError(fmt.Errorf("%s", firstNonEmpty(t.Error, "任務失敗")))
		rt.job.LastProgress = "❌ 任務失敗"
	case t.Status == "WaitingForHuman":
		rt.job.Status = "done"
		rt.job.LastProgress = "🔔 需要你核准"
	case t.Status == "Completed":
		rt.job.Status = "done"
		rt.job.LastProgress = "✅ 完成"
	default:
		rt.job.Status = "done"
		rt.job.LastProgress = "✅ 完成（任務狀態：" + t.Status + "）"
	}
	if t.Result != "" && rt.job.PartialText == "" {
		rt.job.PartialText = t.Result
	}
	a.syncJobChatLocked(rt.job)
	status, errText, lastProgress := rt.job.Status, rt.job.Error, rt.job.LastProgress
	suggestions := followUpSuggestions(rt.job.Objective, firstNonEmpty(t.Result, rt.job.PartialText), status)
	a.onJobFinishedProactiveLocked(rt.job, t, suggestions, time.Now())
	a.store.Save()
	a.mu.Unlock()
	if status == "error" {
		a.emit(rt, JobEvent{Type: "error", Status: status, Text: errText, Label: lastProgress, FollowUpSuggestions: suggestions})
	} else {
		a.emit(rt, JobEvent{Type: "done", Status: status, Label: lastProgress, FollowUpSuggestions: suggestions})
	}
}

// watchJob is the stuck watchdog. It only notices — never auto-kills.
func (a *app) watchJob(rt *jobRuntime) {
	th := a.patienceThresholds()
	tick := th.Idle / 4
	if tick > time.Second {
		tick = time.Second
	}
	if tick < 50*time.Millisecond {
		tick = 50 * time.Millisecond
	}
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	for {
		select {
		case <-rt.done:
			return
		case <-ticker.C:
			a.checkStuck(rt, th)
		}
	}
}

// checkStuck evaluates one watchdog tick (fake-clock friendly for tests).
func (a *app) checkStuck(rt *jobRuntime, th stuckThresholds) {
	now := rt.now()
	rt.mu.Lock()
	a.mu.Lock() // job fields are state; lock order rt.mu -> a.mu (as emit)
	if rt.job.Status != "running" {
		a.mu.Unlock()
		rt.mu.Unlock()
		return
	}
	idleFor := now.Sub(rt.lastEventAt)
	toolFor := time.Duration(0)
	if !rt.toolSince.IsZero() {
		toolFor = now.Sub(rt.toolSince)
	}
	totalFor := now.Sub(rt.job.StartedAt)
	var level, label string
	switch {
	case totalFor > th.LongTotal && !rt.notified["long-total"]:
		level = "long-total"
		label = fmt.Sprintf("⏰ 這個工作已經跑了 %s，比平常久很多。要繼續等、換 Bot 接手，還是中止？", roundDur(totalFor))
	case toolFor > th.LongTool && !rt.notified["long-tool"]:
		level = "long-tool"
		label = fmt.Sprintf("🐌 「%s」這個步驟跑了 %s還沒好，可能卡住了。要輕推一下、換 Bot 接手，還是繼續等？",
			firstNonEmpty(rt.toolName, "工具"), roundDur(toolFor))
	case idleFor > th.Idle && !rt.notified["idle"]:
		level = "idle"
		label = fmt.Sprintf("🤔 Bot 已經 %s 沒有消息了，可能卡住了。要輕推一下、換 Bot 接手，還是繼續等？", roundDur(idleFor))
	}
	if level == "" {
		a.mu.Unlock()
		rt.mu.Unlock()
		return
	}
	rt.notified[level] = true
	rt.job.StuckLevel = level
	jobID, taskID, botID := rt.job.ID, rt.job.TaskID, rt.job.BotID
	a.mu.Unlock()
	rt.mu.Unlock()
	a.emit(rt, JobEvent{Type: "notice", Level: level, Label: label, Status: "stuck"})
	a.mu.Lock()
	a.addInboxItem(&InboxItem{Kind: "stuck", TaskID: taskID, BotID: botID,
		Title: "Bot 可能卡住了：" + botID, Body: label + "（工作 " + jobID + "）",
		SourceKey: "stuck:" + jobID + ":" + level})
	a.store.Save()
	a.mu.Unlock()
}

func roundDur(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d 秒", int(d.Seconds()))
	}
	return fmt.Sprintf("%d 分鐘", int(d.Minutes()))
}

// jobAction performs one stuck/running action. Returns the (possibly new)
// job to follow. Actions: wait|steer|cancel|interrupt|switch|cheap|
// retry|regenerate|follow-up. regenerate reruns the same objective
// fresh (text, if given, replaces the objective — edited prompt);
// follow-up starts a new job with text as the next user turn, relying
// on conversation memory for context.
func (a *app) jobAction(jobID, action, botID, text string) (*Job, error) {
	a.mu.Lock()
	job := a.findJob(jobID)
	var snap *Job
	if job != nil {
		snap = deepCopy(job) // read fields from snapshot, not live state
	}
	a.mu.Unlock()
	if job == nil {
		return nil, fmt.Errorf("找不到這個工作")
	}
	job = snap
	rt := a.jobRT(job.ID)
	switch action {
	case "wait":
		if rt != nil {
			rt.mu.Lock()
			a.mu.Lock()
			rt.notified = map[string]bool{} // re-notice after another quiet period
			rt.lastEventAt = rt.now()
			rt.job.StuckLevel = ""
			a.mu.Unlock()
			rt.mu.Unlock()
			a.emit(rt, JobEvent{Type: "status", Label: "👌 好，繼續等。Bot 有消息會馬上顯示。"})
		}
		return job, nil
	case "steer":
		if rt == nil || job.Status != "running" {
			return nil, fmt.Errorf("這個工作已經結束，沒辦法輕推了")
		}
		msg := strings.TrimSpace(text)
		if msg == "" {
			msg = "請回報目前進度，並盡快完成；如果卡住，請說明卡在哪裡。"
		}
		rt.control.Steer(msg)
		a.emit(rt, JobEvent{Type: "notice", Level: "steer", Label: "👉 已輕推一下：" + msg})
		return job, nil
	case "cancel", "interrupt":
		if rt == nil || job.Status != "running" {
			return nil, fmt.Errorf("這個工作已經結束了")
		}
		rt.control.Cancel()
		a.emit(rt, JobEvent{Type: "notice", Level: "cancel", Label: "🛑 正在中止…"})
		return job, nil
	case "regenerate", "follow-up", "followup":
		bot, err := FindBot(a.store.Home, job.BotID)
		if err != nil {
			if job.BotID == "assistant" {
				bot, err = a.ensureAssistantBot()
			}
			if err != nil {
				return nil, err
			}
		}
		objective := job.Objective
		label := bot.Name
		if action == "regenerate" {
			if strings.TrimSpace(text) != "" {
				objective = strings.TrimSpace(text)
			}
			label = bot.Name + "（重新產生）"
		} else {
			if strings.TrimSpace(text) == "" {
				return nil, fmt.Errorf("請輸入接續的問題或指示")
			}
			objective = strings.TrimSpace(text)
		}
		if rt != nil && job.Status == "running" {
			rt.control.Cancel()
		}
		opts := execOptions{source: "web", route: "cheap-first", useCurrentProject: true, conversationID: job.ConversationID, displayText: objective}
		if job.Model != "" {
			opts.modelOverride = job.Model
			opts.route = ""
		}
		return a.startJob(bot, objective, job.GroupID, label, opts, job.ID)
	case "switch", "cheap", "retry":
		// Carry context: original request + partial output + progress.
		targetBotID := job.BotID
		if action == "switch" {
			if botID == "" || botID == job.BotID {
				return nil, fmt.Errorf("請選一位不同的 Bot 接手")
			}
			targetBotID = botID
		}
		bot, err := FindBot(a.store.Home, targetBotID)
		if err != nil {
			return nil, err
		}
		opts := execOptions{source: "web", route: "cheap-first", useCurrentProject: true, conversationID: job.ConversationID, displayText: job.Objective}
		if action == "cheap" {
			cheap := a.cheapModelRef()
			if cheap == "" {
				return nil, fmt.Errorf("還沒設定快速/便宜模型：到「設定」選一個快速模型，或改用換 Bot 接手")
			}
			opts.modelOverride = cheap
			opts.route = ""
		}
		objective := job.Objective
		if action != "retry" || job.PartialText != "" {
			objective = carryContextObjective(job)
		}
		if rt != nil && job.Status == "running" {
			rt.control.Cancel() // hand off: stop the stuck attempt
		}
		label := bot.Name
		if action == "cheap" {
			label = bot.Name + "（快速模型重跑）"
		}
		return a.startJob(bot, objective, job.GroupID, label, opts, job.ID)
	}
	return nil, fmt.Errorf("不認識的動作：%s", action)
}

func carryContextObjective(job *Job) string {
	var b strings.Builder
	b.WriteString("接手一個可能卡住的工作。請接續完成，不要從頭重做已經完成的部分。\n\n")
	b.WriteString("## 原始需求\n" + job.Objective + "\n")
	if job.LastProgress != "" {
		b.WriteString("\n## 卡住前的進度\n" + job.LastProgress + "\n")
	}
	if strings.TrimSpace(job.PartialText) != "" {
		b.WriteString("\n## 前一位 Bot 已產出的內容（節錄）\n" + truncate(job.PartialText, 4000) + "\n")
	}
	b.WriteString("\n請先簡短說明你接手後打算怎麼做，然後完成原始需求。")
	return b.String()
}

// cheapModelRef returns the configured cheap/fast model reference, or "".
func (a *app) cheapModelRef() string {
	source, _, _, cheapProvider, cheapModel, _, useDefault := a.effectiveSelection()
	if source == "" || cheapModel == "" || useDefault {
		return ""
	}
	if source == "existing-pi" && cheapProvider != "" {
		return cheapProvider + "/" + cheapModel
	}
	return cheapModel
}

// subscribe returns replay events after seq plus a live channel.
func (rt *jobRuntime) subscribe(after int64) ([]JobEvent, chan JobEvent, func()) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	var replay []JobEvent
	for _, ev := range rt.buffer {
		if ev.Seq > after {
			replay = append(replay, ev)
		}
	}
	ch := make(chan JobEvent, 256)
	rt.subs[ch] = true
	return replay, ch, func() {
		rt.mu.Lock()
		delete(rt.subs, ch)
		rt.mu.Unlock()
	}
}

// cliStreamSink prints live deltas for CLI --stream / tty chat, plus
// plain progress lines and stuck notices handled by the caller watchdog.
func cliStreamSink(out interface{ Write([]byte) (int, error) }) func(StreamEvent) {
	lastLabel := ""
	return func(se StreamEvent) {
		switch se.Type {
		case "text":
			fmt.Fprint(out, se.Text)
		case "tool", "status":
			if se.Label != "" && se.Label != lastLabel {
				lastLabel = se.Label
				fmt.Fprintf(out, "\n%s\n", se.Label)
			}
		}
	}
}

// streamWanted: --stream forces, --no-stream disables, tty defaults on.
func (a *app) streamWanted(flags map[string]string) bool {
	if flags["no-stream"] == "true" {
		return false
	}
	if flags["stream"] == "true" {
		return true
	}
	return a.isTTY()
}

// cliStream returns a sink + stop func for CLI executions: live deltas
// plus stuck notices on stderr-ish output (never auto-kills; Ctrl+C is
// the user's cancel). Returns nil sink when streaming is off.
func (a *app) cliStream(flags map[string]string) (func(StreamEvent), func()) {
	if !a.streamWanted(flags) || a.json {
		return nil, func() {}
	}
	base := cliStreamSink(a.out)
	var mu sync.Mutex
	last := time.Now()
	started := time.Now()
	toolSince := time.Time{}
	toolName := ""
	notified := map[string]bool{}
	sink := func(se StreamEvent) {
		mu.Lock()
		last = time.Now()
		if se.Type == "tool" && se.Phase == "start" {
			toolSince, toolName = last, se.Tool
			notified["long-tool"] = false
		}
		if se.Type == "tool" && se.Phase == "end" {
			toolSince = time.Time{}
		}
		if se.Type == "text" {
			notified["idle"] = false
		}
		mu.Unlock()
		base(se)
	}
	th := a.patienceThresholds()
	stop := make(chan struct{})
	go func() {
		tick := th.Idle / 4
		if tick > time.Second {
			tick = time.Second
		}
		if tick < 50*time.Millisecond {
			tick = 50 * time.Millisecond
		}
		ticker := time.NewTicker(tick)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case now := <-ticker.C:
				mu.Lock()
				var msg string
				switch {
				case now.Sub(started) > th.LongTotal && !notified["long-total"]:
					notified["long-total"] = true
					msg = fmt.Sprintf("\n⏰ 已經跑了 %s，比平常久很多。可以繼續等，或按 Ctrl+C 中止後換 Bot / 快速模型重跑（網頁版有一鍵接手）。\n", roundDur(now.Sub(started)))
				case !toolSince.IsZero() && now.Sub(toolSince) > th.LongTool && !notified["long-tool"]:
					notified["long-tool"] = true
					msg = fmt.Sprintf("\n🐌 「%s」跑了 %s還沒好，可能卡住了。可以繼續等，或 Ctrl+C 中止。\n", firstNonEmpty(toolName, "工具"), roundDur(now.Sub(toolSince)))
				case now.Sub(last) > th.Idle && !notified["idle"]:
					notified["idle"] = true
					msg = fmt.Sprintf("\n🤔 Bot 已經 %s 沒有消息了，可能卡住了。可以繼續等，或 Ctrl+C 中止後重跑。\n", roundDur(now.Sub(last)))
				}
				mu.Unlock()
				if msg != "" {
					fmt.Fprint(a.out, msg)
				}
			}
		}
	}()
	return sink, func() { close(stop) }
}

// ---------- Web API: async jobs + SSE ----------

// resolveAskTarget picks bot/group/label for ask/chat/group requests
// (shared by sync endpoints and async jobs).
func (a *app) resolveAskTarget(path string, req askRequest) (bot *Bot, groupID, label string, err error) {
	if path == "group" || req.Group != "" {
		g, gerr := FindGroup(a.store.Home, req.Group)
		if gerr != nil {
			return nil, "", "", gerr
		}
		bot, err = FindBot(a.store.Home, g.Coordinator)
		return bot, g.ID, g.Name, err
	}
	if req.Bot != "" {
		bot, err = FindBot(a.store.Home, req.Bot)
		if err != nil && req.Bot == "assistant" {
			bot, err = a.ensureAssistantBot()
		}
		if bot != nil {
			label = bot.Name
		}
		return bot, "", label, err
	}
	if proj := a.currentProject(); proj != nil {
		if proj.DefaultGroup != "" {
			if g, gerr := FindGroup(a.store.Home, proj.DefaultGroup); gerr == nil {
				bot, err = FindBot(a.store.Home, g.Coordinator)
				return bot, g.ID, g.Name + "（專案預設）", err
			}
		}
		if proj.DefaultBot != "" {
			bot, err = FindBot(a.store.Home, proj.DefaultBot)
			if bot != nil {
				return bot, "", bot.Name + "（專案預設）", err
			}
			return bot, "", "", err
		}
	}
	if req.Chief || a.store.State.AskDefault == "chief-of-staff" {
		bot, err = FindBot(a.store.Home, "chief-of-staff")
		return bot, "", "統籌 Chief of Staff", err
	}
	rule := routeAsk(req.Text)
	if !botEnabled(a.store.State, rule.bot) {
		rule = routeRule{bot: "assistant", labelZh: "通用助理", labelEn: "Assistant"}
	}
	bot, err = FindBot(a.store.Home, rule.bot)
	if err != nil && rule.bot == "assistant" {
		bot, err = a.ensureAssistantBot()
	}
	return bot, rule.group, pick(rule.labelZh, rule.labelEn), err
}

func (a *app) jobView(j *Job) map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	var outKind, outReason, spaceID, artifactID string
	complexity, routeDecision, routeReason := j.Complexity, j.RouteDecision, j.RouteReason
	firstToken := j.FirstTokenMS
	for _, t := range a.store.State.Tasks {
		if t.ID == j.TaskID {
			if complexity == "" {
				complexity, routeDecision, routeReason = t.Complexity, t.RouteDecision, t.RouteReason
			}
			if firstToken == nil {
				firstToken = t.FirstTokenMS
			}
			outKind, outReason, spaceID = t.OutputKind, t.OutputReason, t.SpaceID
			if len(t.Artifacts) > 0 {
				artifactID = t.Artifacts[len(t.Artifacts)-1]
			}
		}
	}
	return map[string]any{
		"id": j.ID, "task_id": j.TaskID, "bot": j.BotID, "bot_id": j.BotID, "group": j.GroupID,
		"label": j.Label, "objective": j.Objective, "status": j.Status, "conversation_id": j.ConversationID,
		"partial_text": j.PartialText, "last_progress": j.LastProgress,
		"stuck_level": j.StuckLevel, "parent_job_id": j.ParentJobID,
		"model": j.Model, "complexity": complexity, "route_decision": routeDecision,
		"route_reason": routeReason, "first_token_ms": firstToken,
		"project_id": j.ProjectID, "project_name": j.ProjectName, "error": j.Error, "mentions": j.Mentions,
		"next_seq": j.NextSeq, "events": append([]JobEvent{}, j.Events...),
		"started_at": j.StartedAt, "updated_at": j.UpdatedAt, "finished_at": j.FinishedAt,
		"elapsed_seconds":       int(time.Since(j.StartedAt).Seconds()),
		"follow_up_suggestions": followUpSuggestions(j.Objective, j.PartialText, j.Status),
		"output_kind":           outKind, "output_reason": outReason, "space_id": spaceID, "artifact_id": artifactID,
		"actions": jobActionsFor(j.Status),
	}
}

func jobActionsFor(status string) []string {
	if status == "running" {
		return []string{"steer", "interrupt", "cancel", "wait", "switch", "cheap"}
	}
	return []string{"follow-up", "regenerate", "retry", "switch", "cheap"}
}

func (ws *webServer) jobsAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	rest := strings.TrimPrefix(path, "jobs")
	rest = strings.TrimPrefix(rest, "/")
	switch {
	case rest == "" && r.Method == "POST":
		var req askRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil || strings.TrimSpace(req.Text) == "" {
			writeJSON(w, 400, map[string]any{"error": "請輸入想請 Bot 幫忙的事"})
			return
		}
		text := req.Text
		// /skill <名稱或id> <輸入>：在對話中直接套用技能。
		if strings.HasPrefix(text, "/skill ") || strings.HasPrefix(text, "/技能 ") {
			rest := strings.TrimSpace(strings.SplitN(text, " ", 2)[1])
			name, sample, _ := strings.Cut(rest, " ")
			a.mu.Lock()
			sk := a.findSkill(name)
			if sk == nil {
				for _, cand := range a.store.State.LearnedSkills {
					if strings.HasPrefix(cand.Name, name) {
						sk = cand
						break
					}
				}
			}
			if sk != nil {
				inputs := map[string]string{"input": sample, "topic": sample}
				for _, in := range sk.Inputs {
					inputs[in.Name] = sample
				}
				if prompt, perr := renderSkillPrompt(sk, inputs); perr == nil {
					text = prompt
					if req.Bot == "" && len(sk.BotIDs) > 0 {
						req.Bot = sk.BotIDs[0]
					}
					sk.Runs++
					sk.LastUsedAt = time.Now()
					a.store.Save()
				}
			}
			a.mu.Unlock()
			if sk == nil {
				writeJSON(w, 400, map[string]any{"error": "找不到技能「" + name + "」，到「🎓 技能工坊」看技能清單"})
				return
			}
		}
		if len(req.Attachments) > 0 {
			atts, verr := validateAttachments(a.store.Home, req.Attachments)
			if verr != nil {
				writeJSON(w, 400, map[string]any{"error": verr.Error()})
				return
			}
			text += a.attachmentNoteFor(atts)
		}
		kind := "ask"
		if req.Group != "" {
			kind = "group"
		} else if req.Bot != "" {
			kind = "chat"
		}
		bot, groupID, label, err := a.resolveAskTarget(kind, req)
		if err == nil && bot != nil && bot.ID == "chief-of-staff" && kind == "ask" {
			text = a.chiefObjective(text)
		}
		if err != nil || bot == nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		opts := execOptions{source: "web", route: "cheap-first", useCurrentProject: true, conversationID: req.ConversationID, displayText: req.Text, attachments: len(req.Attachments)}
		if a.currentProject() == nil {
			if cwd, cerr := os.Getwd(); cerr == nil && looksCodeChanging(req.Text) {
				if top, _, verr := ValidateRepo(cwd); verr == nil {
					opts.worktree, opts.repo = true, top
				}
			}
		}
		job, err := a.startJob(bot, text, groupID, label, opts, "")
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, map[string]any{"job": a.jobView(job), "routed_to": label, "bot": bot.ID})
	case rest == "" && r.Method == "GET":
		a.mu.Lock()
		var views []map[string]any
		for _, j := range a.store.State.Jobs {
			views = append(views, a.jobView(j))
		}
		a.mu.Unlock()
		if views == nil {
			views = []map[string]any{}
		}
		writeJSON(w, 200, views)
	default:
		parts := strings.Split(rest, "/")
		a.mu.Lock()
		job := a.findJob(parts[0])
		a.mu.Unlock()
		if job == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這個工作"})
			return
		}
		if len(parts) == 1 && r.Method == "GET" {
			writeJSON(w, 200, map[string]any{"job": a.jobView(job)})
			return
		}
		if len(parts) == 2 && parts[1] == "events" && r.Method == "GET" {
			a.mu.Lock()
			snap := deepCopy(job)
			a.mu.Unlock()
			ws.jobEvents(w, r, snap)
			return
		}
		if len(parts) == 2 && parts[1] == "action" && r.Method == "POST" {
			var body struct {
				Action string `json:"action"`
				Bot    string `json:"bot"`
				Text   string `json:"text"`
			}
			json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
			next, err := a.jobAction(job.ID, body.Action, body.Bot, body.Text)
			if err != nil {
				writeJSON(w, 400, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "job": a.jobView(next)})
			return
		}
		writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
	}
}

// jobEvents streams SSE: replay after Last-Event-ID (or ?after=), then
// live events, heartbeat every 5s, close after done/error.
func (ws *webServer) jobEvents(w http.ResponseWriter, r *http.Request, job *Job) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, 500, map[string]any{"error": "這個伺服器不支援串流"})
		return
	}
	after := int64(0)
	if v := r.Header.Get("Last-Event-ID"); v != "" {
		after, _ = strconv.ParseInt(v, 10, 64)
	}
	if v := r.URL.Query().Get("after"); v != "" {
		after, _ = strconv.ParseInt(v, 10, 64)
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	send := func(ev JobEvent) bool {
		data, _ := json.Marshal(ev)
		if _, err := fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", ev.Seq, ev.Type, data); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}
	rt := ws.app.jobRT(job.ID)
	if rt == nil {
		// Finished in a previous process: replay persisted summary + text.
		seq := after
		for _, ev := range job.Events {
			if ev.Seq > after {
				if !send(ev) {
					return
				}
				seq = ev.Seq
			}
		}
		if job.PartialText != "" && after == 0 {
			seq++
			if !send(JobEvent{Seq: seq, JobID: job.ID, Type: "text", Text: job.PartialText, At: job.UpdatedAt}) {
				return
			}
		}
		seq++
		typ := "done"
		if job.Status == "error" {
			typ = "error"
		}
		send(JobEvent{Seq: seq, JobID: job.ID, Type: typ, Status: job.Status,
			Text: job.Error, Label: job.LastProgress, At: job.FinishedAt})
		return
	}
	replay, ch, unsub := rt.subscribe(after)
	defer unsub()
	lastSent := after
	for _, ev := range replay {
		if !send(ev) {
			return
		}
		lastSent = ev.Seq
		if ev.Type == "done" || ev.Type == "error" {
			return
		}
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
		case ev := <-ch:
			if !send(ev) {
				return
			}
			lastSent = ev.Seq
			if ev.Type == "done" || ev.Type == "error" {
				return
			}
		case <-ticker.C:
			// Heartbeat carries the last seq actually sent on this
			// stream, not rt.job.NextSeq: the latter can be ahead of
			// events still queued in ch, which made the following
			// real event look like a duplicate seq to clients.
			if !send(JobEvent{Seq: lastSent, JobID: job.ID, Type: "heartbeat", At: time.Now()}) {
				return
			}
		}
	}
}
