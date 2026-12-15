package core

// v0.3 original five: interrupt stack, trust ladder, evidence gate,
// cost guardrail + model routing, patrol Bots.
// Honest limits: trust propose-only is prompt-level + workflow gate, not a
// sandbox. Budget enforcement only works when usage is actually reported
// (Pi, or labeled demo simulation); otherwise it reports cannot-enforce.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// demoUsage returns labeled simulated usage only when explicitly requested.
func demoUsage() *Usage {
	n, err := strconv.ParseInt(os.Getenv("HERDINGCATS_DEMO_TOKENS"), 10, 64)
	if err != nil || n <= 0 {
		return &Usage{Source: "unavailable"}
	}
	in := n / 2
	out := n - in
	return &Usage{InputTokens: &in, OutputTokens: &out, Source: "demo-simulated"}
}

func usageTokens(u *Usage) (int64, bool) {
	if u == nil || (u.Source != "pi" && u.Source != "demo-simulated") {
		return 0, false
	}
	var total int64
	measured := false
	if u.InputTokens != nil {
		total += *u.InputTokens
		measured = true
	}
	if u.OutputTokens != nil {
		total += *u.OutputTokens
		measured = true
	}
	return total, measured
}

func (a *app) addInboxItem(it *InboxItem) *InboxItem {
	for _, e := range a.store.State.Inbox {
		if it.SourceKey != "" && e.SourceKey == it.SourceKey {
			return e
		}
	}
	it.ID = a.store.NextID("inbox")
	it.Status = "open"
	it.CreatedAt = time.Now()
	a.store.State.Inbox = append(a.store.State.Inbox, it)
	a.store.Audit("inbox.new", fmt.Sprintf("%s kind=%s task=%s bot=%s", it.ID, it.Kind, it.TaskID, it.BotID))
	if os.Getenv("HERDINGCATS_BELL") == "1" {
		fmt.Fprint(a.errw, "\a")
	}
	return it
}

// ---------- Trust ladder ----------

var trustLevels = []string{"propose-only", "supervised-write", "autonomous"}

func trustIndex(level string) int {
	for i, l := range trustLevels {
		if l == level {
			return i
		}
	}
	return 1
}

// trustRecord returns (creating if needed) a Bot's trust record.
// No-management default: Bots start at supervised-write.
func (a *app) trustRecord(botID string) *TrustRecord {
	for _, r := range a.store.State.Trust {
		if r.BotID == botID {
			if r.Threshold <= 0 {
				r.Threshold = 3
			}
			return r
		}
	}
	r := &TrustRecord{BotID: botID, Level: "supervised-write", Threshold: 3, UpdatedAt: time.Now()}
	a.store.State.Trust = append(a.store.State.Trust, r)
	return r
}
func (a *app) trustLevel(botID string) string {
	for _, r := range a.store.State.Trust {
		if r.BotID == botID {
			return r.Level
		}
	}
	return "supervised-write"
}

// applyTrustGate snapshots trust on a task. propose-only worktree tasks
// need inbox approval before review/pick counts as mergeable;
// supervised-write needs approval only for cleanup/pick; autonomous none.
func (a *app) applyTrustGate(bot *Bot, t *Task, isWorktree bool) {
	level := a.trustLevel(bot.ID)
	t.TrustLevel = level
	if isWorktree && level != "autonomous" && !t.Approved {
		t.NeedsApproval = true
	}
}

func (a *app) cmdTrust(args []string) error {
	if len(args) == 0 {
		return usageErr("trust show <bot> [--threshold N]|approve <task-id>|reject <task-id>|revoke <bot>")
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "show":
		if len(pos) < 1 {
			return usageErr("trust show <bot> [--threshold N]")
		}
		if _, err := FindBot(a.store.Home, pos[0]); err != nil {
			return err
		}
		r := a.trustRecord(pos[0])
		if flags["threshold"] != "" {
			n, err := strconv.Atoi(flags["threshold"])
			if err != nil || n < 1 {
				return fmt.Errorf("--threshold must be a positive integer")
			}
			r.Threshold = n
			r.UpdatedAt = time.Now()
		}
		a.store.Save()
		if a.json {
			a.printJSON(r)
			return nil
		}
		a.printf("Bot %s trust: %s (approvals=%d rejections=%d threshold=%d)", r.BotID, r.Level, r.Approvals, r.Rejections, r.Threshold)
		a.printf("Levels: propose-only -> supervised-write -> autonomous. %d approvals promote, any reject demotes one level, revoke resets to propose-only.", r.Threshold)
		a.printf("Note: propose-only is prompt-level + workflow gate, not a sandbox.")
		for _, h := range r.History {
			a.printf("  %s %s task=%s level=%s %s", h.CreatedAt.Format("2006-01-02 15:04"), h.Verdict, h.TaskID, h.Level, h.Note)
		}
		return nil
	case "approve", "reject":
		if len(pos) < 1 {
			return usageErr("trust %s <task-id>", args[0])
		}
		t := a.store.FindTask(pos[0])
		if t == nil {
			return fmt.Errorf("task %q not found — check the id with: herdingcats task list", pos[0])
		}
		if t.TrustVerdict != "" {
			return fmt.Errorf("task %s already has trust verdict %q; one verdict per task", t.ID, t.TrustVerdict)
		}
		if args[0] == "approve" && t.Status != "Completed" && !t.NeedsApproval {
			return fmt.Errorf("only a completed (or needs-approval) task can be trust-approved; task %s is %s", t.ID, t.Status)
		}
		r := a.trustRecord(t.BotID)
		t.TrustVerdict = args[0] + "d" // approved|rejected-ish: fix below
		if args[0] == "approve" {
			t.TrustVerdict = "approved"
			t.Approved = true
			t.NeedsApproval = false
			r.Approvals++
			// promote every Threshold approvals
			if r.Approvals%r.Threshold == 0 && trustIndex(r.Level) < len(trustLevels)-1 {
				r.Level = trustLevels[trustIndex(r.Level)+1]
				a.printf("🎉 Bot %s promoted to %s", r.BotID, r.Level)
			}
		} else {
			t.TrustVerdict = "rejected"
			r.Rejections++
			if trustIndex(r.Level) > 0 {
				r.Level = trustLevels[trustIndex(r.Level)-1]
				a.printf("Bot %s demoted to %s", r.BotID, r.Level)
			}
		}
		r.History = append(r.History, TrustEvent{TaskID: t.ID, Verdict: t.TrustVerdict, Level: r.Level, CreatedAt: time.Now()})
		r.UpdatedAt = time.Now()
		// resolve matching open inbox approval items
		for _, it := range a.store.State.Inbox {
			if it.TaskID == t.ID && it.Status == "open" && it.Kind == "approval" {
				it.Status = t.TrustVerdict
				it.ResolvedAt = time.Now()
			}
		}
		a.store.Audit("trust."+args[0], fmt.Sprintf("bot=%s task=%s level=%s", t.BotID, t.ID, r.Level))
		a.store.Save()
		a.printf("trust %s task %s (bot %s): level=%s approvals=%d rejections=%d", args[0], t.ID, t.BotID, r.Level, r.Approvals, r.Rejections)
		return nil
	case "revoke":
		if len(pos) < 1 {
			return usageErr("trust revoke <bot>")
		}
		if _, err := FindBot(a.store.Home, pos[0]); err != nil {
			return err
		}
		r := a.trustRecord(pos[0])
		r.Level = "propose-only"
		r.History = append(r.History, TrustEvent{Verdict: "revoked", Level: r.Level, CreatedAt: time.Now()})
		r.UpdatedAt = time.Now()
		a.store.Audit("trust.revoke", pos[0])
		a.store.Save()
		a.printf("Bot %s trust revoked: propose-only (proposals + evidence only, approval required)", pos[0])
		return nil
	}
	return usageErr("trust show <bot>|approve <task-id>|reject <task-id>|revoke <bot>")
}

// ---------- Evidence gate ----------

func evidenceLabel(t *Task) string {
	if len(t.Evidence) == 0 {
		if t.EvidenceWaiver != "" {
			return "waived"
		}
		return "missing"
	}
	kinds := map[string]bool{}
	for _, e := range t.Evidence {
		kinds[e.Kind] = true
	}
	var ks []string
	for k := range kinds {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return strings.Join(ks, "+")
}

func (a *app) addEvidence(t *Task, kind, summary, detail string, exit *int) {
	t.Evidence = append(t.Evidence, Evidence{
		ID: a.store.NextID("ev"), Kind: kind, Summary: summary,
		Detail: Redact(truncate(detail, 8000)), ExitCode: exit, CreatedAt: time.Now()})
}

// evidenceGate is the completion gate used by run/chat/delegate/race/mention
// (all funnel through applyResult). Worktree/code tasks need a diff, a
// passing evidence command, manual evidence, or an explicit waiver.
// Conversational tasks record the preserved result as evidence.
func (a *app) evidenceGate(t *Task) error {
	if t.EvidenceCmd != "" {
		dir := t.Worktree
		if dir == "" {
			dir, _ = os.Getwd()
		}
		out, code := runShellCommand(dir, t.EvidenceCmd)
		a.addEvidence(t, "command", fmt.Sprintf("evidence command %q exit=%d", t.EvidenceCmd, code), out, &code)
		if code != 0 {
			return fmt.Errorf("evidence command failed (exit %d): %s — output attached as evidence; fix it or re-run with --waive-evidence \"reason\"", code, t.EvidenceCmd)
		}
		return nil
	}
	if len(t.Evidence) > 0 {
		return nil
	}
	if t.EvidenceWaiver != "" {
		a.addEvidence(t, "waiver", "evidence waived: "+t.EvidenceWaiver, "", nil)
		return nil
	}
	if t.Worktree != "" {
		if _, diffStat, files, err := worktreeStatus(t); err == nil && (diffStat != "" || len(files) > 0) {
			a.addEvidence(t, "diff", fmt.Sprintf("worktree diff: %d file(s) vs base %s", len(files), shortSHA(t.BaseCommit)), diffStat, nil)
			return nil
		}
		return fmt.Errorf("evidence missing: worktree task produced no diff and no evidence command/waiver was given; add evidence (herdingcats evidence add %s --note \"...\") or waive explicitly", t.ID)
	}
	// non-code task: preserved result is the evidence artifact
	a.addEvidence(t, "result", "worker result preserved as evidence (non-code task)", truncate(t.Result, 1000), nil)
	return nil
}

func runShellCommand(dir, command string) (string, int) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = 1
			out = append(out, []byte("\n"+err.Error())...)
		}
	}
	return string(out), code
}

func (a *app) cmdEvidence(args []string) error {
	if len(args) == 0 {
		return usageErr("evidence show <task-id>|add <task-id> --note \"...\"|--file <path>")
	}
	pos, flags := parseArgs(args[1:])
	if len(pos) < 1 {
		return usageErr("evidence %s <task-id>", args[0])
	}
	t := a.store.FindTask(pos[0])
	if t == nil {
		return fmt.Errorf("task %q not found — check the id with: herdingcats task list", pos[0])
	}
	switch args[0] {
	case "show":
		if a.json {
			a.printJSON(map[string]any{"task_id": t.ID, "evidence": t.Evidence, "waiver": t.EvidenceWaiver, "label": evidenceLabel(t)})
			return nil
		}
		a.printf("Task %s [%s] evidence=%s", t.ID, t.Status, evidenceLabel(t))
		if len(t.Evidence) == 0 {
			a.printf("(no evidence recorded — add: herdingcats evidence add %s --note \"test output / what you verified\")", t.ID)
		}
		for _, e := range t.Evidence {
			a.printf("[%s] %s (%s)", e.Kind, e.Summary, e.CreatedAt.Format("2006-01-02 15:04"))
			if e.Detail != "" {
				a.printf("%s", truncate(e.Detail, 2000))
			}
		}
		return nil
	case "add":
		if flags["note"] == "" && flags["file"] == "" {
			return usageErr("evidence add <task-id> --note \"...\"|--file <path>")
		}
		if flags["note"] != "" {
			a.addEvidence(t, "note", truncate(flags["note"], 200), flags["note"], nil)
		}
		if flags["file"] != "" {
			data, err := os.ReadFile(flags["file"])
			if err != nil {
				return fmt.Errorf("cannot read evidence file %q: %w", flags["file"], err)
			}
			a.addEvidence(t, "file", "file "+filepath.Base(flags["file"]), string(data), nil)
		}
		// evidence supplied for a task waiting on it completes the gate
		if t.Status == "WaitingForHuman" && strings.Contains(t.Error, "evidence missing") {
			a.store.Transition(t, "Verifying")
			t.Error = ""
			a.store.Transition(t, "Completed")
			a.syncInbox()
			a.printf("evidence added; task %s completed (evidence=%s)", t.ID, evidenceLabel(t))
		} else {
			a.printf("evidence added to task %s (evidence=%s)", t.ID, evidenceLabel(t))
		}
		a.store.Audit("evidence.add", t.ID)
		a.store.Save()
		return nil
	}
	return usageErr("evidence show <task-id>|add <task-id> --note \"...\"|--file <path>")
}

// ---------- Budget guardrail ----------

func (a *app) findBudget(groupID string) *Budget {
	var global *Budget
	for _, b := range a.store.State.Budgets {
		if b.GroupID == groupID && groupID != "" {
			return b
		}
		if b.GroupID == "" {
			global = b
		}
	}
	return global
}

func (a *app) todayUsage(groupID string) (tokens int64, measured int) {
	now := time.Now()
	for _, t := range a.store.State.Tasks {
		if groupID != "" && t.GroupID != groupID {
			continue
		}
		u := t.UpdatedAt
		if u.Year() != now.Year() || u.YearDay() != now.YearDay() {
			continue
		}
		if tok, ok := usageTokens(t.Usage); ok {
			tokens += tok
			measured++
		}
	}
	return tokens, measured
}

func (a *app) checkBudgetBeforeRun(bot *Bot, t *Task) error {
	b := a.findBudget(t.GroupID)
	if b == nil || b.PerDayTokens <= 0 {
		return nil
	}
	used, measured := a.todayUsage(b.GroupID)
	if measured == 0 {
		t.BudgetNote = "budget set but usage unavailable; cannot enforce (no fabricated numbers)"
		return nil
	}
	if used >= b.PerDayTokens {
		return fmt.Errorf("daily token budget exceeded: used %d of %d tokens today%s; task refused before running (raise it: herdingcats budget set --per-day <n>)",
			used, b.PerDayTokens, map[bool]string{true: " for group " + b.GroupID, false: ""}[b.GroupID != ""])
	}
	return nil
}

func (a *app) checkPerTaskBudget(t *Task) error {
	b := a.findBudget(t.GroupID)
	if b == nil || b.PerTaskTokens <= 0 {
		return nil
	}
	tok, ok := usageTokens(t.Usage)
	if !ok {
		t.BudgetNote = "per-task budget set but usage unavailable; cannot enforce"
		return nil
	}
	if tok > b.PerTaskTokens {
		return fmt.Errorf("per-task token budget exceeded: used %d of %d tokens", tok, b.PerTaskTokens)
	}
	return nil
}

func (a *app) cmdBudget(args []string) error {
	if len(args) == 0 {
		return usageErr("budget set --per-task <tokens> --per-day <tokens> [--group <id>]|show")
	}
	_, flags := parseArgs(args[1:])
	switch args[0] {
	case "set":
		b := a.findBudget(flags["group"])
		if b == nil || b.GroupID != flags["group"] {
			b = &Budget{GroupID: flags["group"]}
			a.store.State.Budgets = append(a.store.State.Budgets, b)
		}
		if flags["per-task"] != "" {
			n, err := strconv.ParseInt(flags["per-task"], 10, 64)
			if err != nil || n < 0 {
				return fmt.Errorf("--per-task must be a non-negative integer (0 = no limit)")
			}
			b.PerTaskTokens = n
		}
		if flags["per-day"] != "" {
			n, err := strconv.ParseInt(flags["per-day"], 10, 64)
			if err != nil || n < 0 {
				return fmt.Errorf("--per-day must be a non-negative integer (0 = no limit)")
			}
			b.PerDayTokens = n
		}
		b.UpdatedAt = time.Now()
		a.store.Audit("budget.set", fmt.Sprintf("group=%s perTask=%d perDay=%d", b.GroupID, b.PerTaskTokens, b.PerDayTokens))
		a.store.Save()
		a.printf("budget saved%s: per-task=%d per-day=%d tokens (0 = no limit)", groupSuffix(b.GroupID), b.PerTaskTokens, b.PerDayTokens)
		a.printf("Enforced only when usage is reported (Pi, or HERDINGCATS_DEMO_TOKENS in demo); otherwise HerdingCats says cannot-enforce instead of inventing numbers.")
		return nil
	case "show":
		if a.json {
			a.printJSON(a.store.State.Budgets)
			return nil
		}
		if len(a.store.State.Budgets) == 0 {
			a.printf("(no budget set — default guardrail is generous; set one: herdingcats budget set --per-day 200000)")
		}
		for _, b := range a.store.State.Budgets {
			used, measured := a.todayUsage(b.GroupID)
			a.printf("budget%s per-task=%d per-day=%d | today used=%d tokens (%d measured tasks)", groupSuffix(b.GroupID), b.PerTaskTokens, b.PerDayTokens, used, measured)
			if measured == 0 && (b.PerDayTokens > 0 || b.PerTaskTokens > 0) {
				a.printf("  note: no measured usage today; guardrail cannot enforce until Pi reports tokens")
			}
		}
		return nil
	}
	return usageErr("budget set|show")
}
func groupSuffix(g string) string {
	if g == "" {
		return " (global)"
	}
	return " (group " + g + ")"
}

// ---------- Interrupt stack ----------

func (a *app) openCheckpoints(botID string) []*Checkpoint {
	var out []*Checkpoint
	for _, c := range a.store.State.Checkpoints {
		if c.BotID == botID && c.Status == "pushed" {
			out = append(out, c)
		}
	}
	return out
}

func (a *app) cmdInterrupt(args []string) error {
	pos, flags := parseArgs(args)
	if len(pos) < 2 {
		return usageErr("interrupt <bot> \"<urgent objective>\" [--task <running-task-id>]")
	}
	bot, err := FindBot(a.store.Home, pos[0])
	if err != nil {
		return err
	}
	urgent := strings.Join(pos[1:], " ")
	// find task to checkpoint
	var current *Task
	if flags["task"] != "" {
		current = a.store.FindTask(flags["task"])
		if current == nil {
			return fmt.Errorf("task %q not found — check: herdingcats task list", flags["task"])
		}
		if current.BotID != bot.ID {
			return fmt.Errorf("task %s belongs to %s, not %s", current.ID, current.BotID, bot.ID)
		}
	} else {
		for i := len(a.store.State.Tasks) - 1; i >= 0; i-- {
			t := a.store.State.Tasks[i]
			if t.BotID == bot.ID && t.Status != "Completed" && t.Status != "Cancelled" && t.Status != "Failed" {
				current = t
				break
			}
		}
	}
	if current != nil && (current.Status == "Completed" || current.Status == "Cancelled" || current.Status == "Failed") {
		a.printf("task %s is already %s; nothing to checkpoint, running urgent task only", current.ID, current.Status)
		current = nil
	}
	depth := len(a.openCheckpoints(bot.ID)) + 1
	if current != nil {
		if depth > 5 {
			return fmt.Errorf("interrupt stack depth limit (5) reached for %s; finish or cancel a checkpointed task first (herdingcats stack list)", bot.ID)
		}
		for _, c := range a.openCheckpoints(bot.ID) {
			if c.TaskID == current.ID {
				return fmt.Errorf("task %s is already checkpointed on the interrupt stack (cycle-safe refusal)", current.ID)
			}
		}
	}
	var cp *Checkpoint
	if current != nil {
		cp = &Checkpoint{
			ID: a.store.NextID("ckpt"), BotID: bot.ID, TaskID: current.ID,
			Objective: current.Objective, Status: "pushed", Depth: depth, CreatedAt: time.Now(),
			Progress:    fmt.Sprintf("status=%s attempts=%d evidence=%s", current.Status, current.Attempts, evidenceLabel(current)),
			ResultSoFar: truncate(current.Result, 1000),
		}
		a.store.State.Checkpoints = append(a.store.State.Checkpoints, cp)
		if CanTransition(current.Status, "Paused") {
			a.store.Transition(current, "Paused")
		} else if current.Status != "Paused" {
			// Queued/Waiting states: record checkpoint, keep status resumable
			cp.Progress += " (kept status " + current.Status + ")"
		}
		a.store.Audit("interrupt.push", fmt.Sprintf("%s bot=%s task=%s depth=%d", cp.ID, bot.ID, current.ID, depth))
		a.store.Save()
		a.printf("[stack push depth=%d] checkpointed task %s (%s)", depth, current.ID, truncate(current.Objective, 60))
	} else {
		a.printf("[interrupt] %s has no running task; running urgent task only", bot.ID)
	}
	urgentTask, runErr := a.executeTaskOpts(bot, urgent, nil, flags["group"], execOptions{
		forceDemo: flags["demo"] == "true", source: "interrupt",
		evidenceCmd: flags["evidence-cmd"], waiveEvidence: firstNonEmpty(flags["waive-evidence"], flags["no-evidence"]),
		route: flags["route"]})
	if urgentTask != nil {
		a.printf("[urgent task %s | %s]", urgentTask.ID, urgentTask.Status)
		a.printf("%s", urgentTask.Result)
		if cp != nil {
			cp.UrgentTaskID = urgentTask.ID
		}
	}
	if cp == nil || current == nil {
		a.store.Save()
		return runErr
	}
	// pop + resume checkpointed task with context
	cp.Status = "popped"
	cp.PoppedAt = time.Now()
	current.Attempts++
	current.Objective += fmt.Sprintf("\n\n[Resumed after interrupt %s: urgent task %s handled. Checkpoint progress: %s. Continue the original objective; do not restart from scratch.]",
		cp.ID, cp.UrgentTaskID, cp.Progress)
	if current.Status == "Paused" {
		a.store.Transition(current, "Queued")
	}
	a.store.Audit("interrupt.pop", fmt.Sprintf("%s bot=%s task=%s", cp.ID, bot.ID, current.ID))
	a.store.Save()
	a.printf("[stack pop depth=%d] resuming task %s (attempt %d)", cp.Depth, current.ID, current.Attempts)
	resumeErr := a.runExistingTaskErr(bot, current, flags["demo"] == "true")
	a.printf("[resumed task %s | %s]", current.ID, current.Status)
	a.printf("%s", current.Result)
	if runErr != nil {
		return runErr
	}
	return resumeErr
}

func (a *app) runExistingTaskErr(bot *Bot, t *Task, forceDemo bool) error {
	_, err := a.runExistingTask(bot, t, forceDemo)
	return err
}

func (a *app) cmdStack(args []string) error {
	if len(args) > 0 && args[0] != "list" {
		return usageErr("stack list")
	}
	if a.json {
		a.printJSON(a.store.State.Checkpoints)
		return nil
	}
	if len(a.store.State.Checkpoints) == 0 {
		a.printf("(interrupt stack empty — try: herdingcats interrupt architect \"urgent: prod is down\")")
	}
	for _, c := range a.store.State.Checkpoints {
		a.printf("%s [%s] bot=%s depth=%d task=%s urgent=%s %s", c.ID, c.Status, c.BotID, c.Depth, c.TaskID, c.UrgentTaskID, truncate(c.Objective, 60))
	}
	return nil
}

// ---------- Patrol Bots ----------

var patrolChecks = map[string]bool{
	"failed-tasks": true, "stale-worktrees": true, "inbox-backlog": true,
	"jira-overdue": true, "git-stale-branches": true,
}

func (a *app) cmdPatrol(args []string) error {
	if len(args) == 0 {
		return usageErr("patrol create --name <n> --cron \"<expr>\" --check <type> [--bot <id>]|list|run <name>|history")
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "create":
		name, cronExpr, check := flags["name"], flags["cron"], flags["check"]
		if name == "" || cronExpr == "" || check == "" {
			return usageErr("patrol create --name <n> --cron \"0 9 * * 1-5\" --check failed-tasks|stale-worktrees|inbox-backlog|jira-overdue|git-stale-branches [--bot <id>] [--repo <path>] [--days N]")
		}
		if !patrolChecks[check] {
			return fmt.Errorf("unknown patrol check %q; choose failed-tasks, stale-worktrees, inbox-backlog, jira-overdue, or git-stale-branches", check)
		}
		if check == "git-stale-branches" && flags["repo"] == "" {
			return usageErr("patrol check git-stale-branches needs --repo <path>")
		}
		if flags["bot"] != "" {
			if _, err := FindBot(a.store.Home, flags["bot"]); err != nil {
				return err
			}
		}
		c, err := ParseCron(cronExpr)
		if err != nil {
			return err
		}
		tz := firstNonEmpty(flags["tz"], "Asia/Taipei")
		loc, err := LoadTZ(tz)
		if err != nil {
			return fmt.Errorf("unknown timezone %q: %w", tz, err)
		}
		days, _ := strconv.Atoi(flags["days"])
		if days <= 0 {
			days = 7
		}
		threshold, _ := strconv.Atoi(flags["threshold"])
		p := &Patrol{ID: a.store.NextID("patrol"), Name: name, Cron: cronExpr, Timezone: tz,
			Check: check, BotID: flags["bot"], Repo: flags["repo"], Days: days, Threshold: threshold,
			Enabled: true, NextRun: c.Next(time.Now(), loc), CreatedAt: time.Now()}
		a.store.State.Patrols = append(a.store.State.Patrols, p)
		a.store.Audit("patrol.create", p.ID+" "+name+" "+check)
		a.store.Save()
		a.printf("patrol %s (%s) check=%s cron=%q next=%s — silent unless anomaly", p.ID, p.Name, p.Check, p.Cron, p.NextRun.Format("2006-01-02 15:04 MST"))
		a.printf("Run it now: herdingcats patrol run %s   (daemon also runs due patrols)", p.Name)
		return nil
	case "list":
		if a.json {
			a.printJSON(a.store.State.Patrols)
			return nil
		}
		if len(a.store.State.Patrols) == 0 {
			a.printf("(no patrols — try: herdingcats patrol create --name morning --cron \"0 9 * * 1-5\" --check failed-tasks)")
		}
		for _, p := range a.store.State.Patrols {
			a.printf("%s %s check=%s cron=%q bot=%s next=%s last=%s", p.ID, p.Name, p.Check, p.Cron, p.BotID,
				p.NextRun.Format("2006-01-02 15:04"), p.LastRun.Format("2006-01-02 15:04"))
		}
		return nil
	case "run":
		if len(pos) < 1 {
			return usageErr("patrol run <name>")
		}
		p := a.findPatrol(pos[0])
		if p == nil {
			return fmt.Errorf("patrol %q not found — see: herdingcats patrol list", pos[0])
		}
		run := a.runPatrol(p, flags["demo"] == "true")
		if a.json {
			a.printJSON(run)
			return nil
		}
		if run.Result == "ok" {
			a.printf("patrol %s: ok — %s (silent, no inbox item)", p.Name, run.Detail)
		} else {
			a.printf("patrol %s: %s — %s", p.Name, run.Result, run.Detail)
			if run.InboxID != "" {
				a.printf("inbox item %s created (herdingcats inbox list)", run.InboxID)
			}
			if run.TaskID != "" {
				a.printf("investigation task %s created for %s", run.TaskID, p.BotID)
			}
		}
		return nil
	case "history":
		if a.json {
			a.printJSON(a.store.State.PatrolRuns)
			return nil
		}
		if len(a.store.State.PatrolRuns) == 0 {
			a.printf("(no patrol runs yet)")
		}
		for _, r := range a.store.State.PatrolRuns {
			a.printf("%s %s [%s] %s %s", r.ID, r.Name, r.Result, r.CreatedAt.Format("2006-01-02 15:04"), truncate(r.Detail, 90))
		}
		return nil
	}
	return usageErr("patrol create|list|run <name>|history")
}

func (a *app) findPatrol(name string) *Patrol {
	for _, p := range a.store.State.Patrols {
		if p.Name == name || p.ID == name || strings.HasPrefix(p.ID, name) {
			return p
		}
	}
	return nil
}

// runPatrol executes one check. Silent on ok: records the run only.
// Anomaly/error: inbox item + optional investigation Bot task.
func (a *app) runPatrol(p *Patrol, forceDemo bool) *PatrolRun {
	a.mu.Lock()
	result, detail := a.patrolCheck(p)
	run := &PatrolRun{ID: a.store.NextID("prun"), PatrolID: p.ID, Name: p.Name,
		Result: result, Detail: detail, CreatedAt: time.Now()}
	p.LastRun = time.Now()
	if c, err := ParseCron(p.Cron); err == nil {
		loc, _ := LoadTZ(p.Timezone)
		p.NextRun = c.Next(time.Now(), loc)
	}
	a.store.State.PatrolRuns = append(a.store.State.PatrolRuns, run)
	a.store.Audit("patrol.run", fmt.Sprintf("%s %s %s", p.Name, result, detail))
	botID, check := p.BotID, p.Check
	if result != "ok" {
		it := a.addInboxItem(&InboxItem{Kind: "patrol", BotID: botID,
			Title: "Patrol " + p.Name + ": " + result, Body: detail,
			SourceKey: "patrol:" + run.ID})
		run.InboxID = it.ID
	}
	a.store.Save()
	a.mu.Unlock()
	if result != "ok" && botID != "" {
		if bot, err := FindBot(a.store.Home, botID); err == nil {
			t, _ := a.executeTaskOpts(bot,
				fmt.Sprintf("Patrol %s found an anomaly (%s): %s\nInvestigate and report; do not make irreversible changes.", run.Name, check, detail),
				nil, "", execOptions{forceDemo: forceDemo, source: "patrol"})
			if t != nil {
				a.mu.Lock()
				run.TaskID = t.ID
				a.store.Save()
				a.mu.Unlock()
			}
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return deepCopy(run)
}

func (a *app) patrolCheck(p *Patrol) (string, string) {
	switch p.Check {
	case "failed-tasks":
		var failed []*Task
		for _, t := range a.store.State.Tasks {
			if t.Status == "Failed" {
				failed = append(failed, t)
			}
		}
		if len(failed) == 0 {
			return "ok", "no failed tasks"
		}
		var ids []string
		for _, t := range failed {
			ids = append(ids, t.ID+" ("+t.BotID+")")
		}
		return "anomaly", fmt.Sprintf("%d failed task(s): %s", len(failed), strings.Join(ids, ", "))
	case "stale-worktrees":
		cutoff := time.Now().AddDate(0, 0, -p.Days)
		var stale []string
		for _, t := range a.store.State.Tasks {
			if t.Worktree != "" && !t.WorktreeRemoved && t.UpdatedAt.Before(cutoff) {
				stale = append(stale, t.ID)
			}
		}
		if len(stale) == 0 {
			return "ok", fmt.Sprintf("no worktrees older than %d day(s)", p.Days)
		}
		return "anomaly", fmt.Sprintf("%d stale worktree(s) older than %d day(s): %s — review then: herdingcats worktree cleanup <task-id> --yes",
			len(stale), p.Days, strings.Join(stale, ", "))
	case "inbox-backlog":
		a.syncInbox()
		open := 0
		for _, it := range a.store.State.Inbox {
			if it.Status == "open" {
				open++
			}
		}
		threshold := p.Threshold
		if threshold <= 0 {
			threshold = 5
		}
		if open <= threshold {
			return "ok", fmt.Sprintf("%d open inbox item(s), threshold %d", open, threshold)
		}
		return "anomaly", fmt.Sprintf("inbox backlog: %d open items (threshold %d)", open, threshold)
	case "jira-overdue":
		client, err := NewJiraFromEnv()
		if err != nil {
			return "error", "Jira not configured: " + err.Error()
		}
		issues, total, err := client.Search("duedate < now() AND resolution = Unresolved ORDER BY duedate ASC", 50)
		if err != nil {
			return "error", "Jira search failed: " + err.Error()
		}
		if total == 0 {
			return "ok", "no overdue Jira issues"
		}
		var keys []string
		for _, i := range issues {
			keys = append(keys, i.Key)
		}
		return "anomaly", fmt.Sprintf("%d overdue Jira issue(s): %s", total, strings.Join(keys, ", "))
	case "git-stale-branches":
		out, err := gitRun(p.Repo, "for-each-ref", "refs/heads", "--format=%(refname:short) %(committerdate:unix)")
		if err != nil {
			return "error", "git branch scan failed: " + err.Error()
		}
		cutoff := time.Now().AddDate(0, 0, -p.Days).Unix()
		var stale []string
		for _, line := range strings.Split(out, "\n") {
			parts := strings.Fields(line)
			if len(parts) != 2 {
				continue
			}
			ts, _ := strconv.ParseInt(parts[1], 10, 64)
			if ts < cutoff {
				stale = append(stale, parts[0])
			}
		}
		if len(stale) == 0 {
			return "ok", fmt.Sprintf("no branches stale over %d day(s) in %s", p.Days, p.Repo)
		}
		return "anomaly", fmt.Sprintf("%d stale branch(es) in %s: %s", len(stale), p.Repo, strings.Join(stale, ", "))
	}
	return "error", "unknown check " + p.Check
}
