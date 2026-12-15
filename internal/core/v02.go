package core

// v0.2 top-5 features (from the Orca gap analysis,
// docs/feature-ideas-from-orca.md): parallel worktree lifecycle, review
// loop, @mention handoff, needs-you inbox, agent race.

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---------- Git helpers ----------

// gitTimeout bounds every git subprocess: a hung git (network FS,
// credential prompt, huge repo) must not freeze trigger polling, the
// briefing look-around, or a web request forever.
func gitTimeout() time.Duration {
	if v := os.Getenv("HERDINGCATS_GIT_TIMEOUT_SEC"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return 30 * time.Second
}

func gitRun(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout())
	defer cancel()
	full := append([]string{"-C", dir}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return strings.TrimSpace(string(out)), fmt.Errorf("git %s: 逾時（%s），已中止", strings.Join(args, " "), gitTimeout())
	}
	if err != nil {
		return strings.TrimSpace(string(out)), fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

func shortSHA(s string) string {
	if len(s) > 10 {
		return s[:10]
	}
	return s
}

// ValidateRepo checks path is inside a Git work tree with at least one
// commit. Returns the repo top-level and HEAD commit. Read-only: it never
// touches the user's checkout or uncommitted changes.
func ValidateRepo(path string) (topLevel, head string, err error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", "", err
	}
	if fi, serr := os.Stat(abs); serr != nil || !fi.IsDir() {
		return "", "", fmt.Errorf("repo %q is not a directory", path)
	}
	top, err := gitRun(abs, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", "", fmt.Errorf("repo %q is not a Git repository: %v", path, err)
	}
	head, err = gitRun(top, "rev-parse", "HEAD")
	if err != nil {
		return "", "", fmt.Errorf("repo %q has no commits yet; commit something first", path)
	}
	return top, head, nil
}

// createWorktree creates branch herdingcats/<task-id> and a worktree under
// HERDINGCATS_HOME/worktrees/<task-id> at the base commit, recording all
// of it on the task. The user's main checkout is never modified.
func (a *app) createWorktree(t *Task, repo, base string) error {
	branch := "herdingcats/" + t.ID
	dir := filepath.Join(a.store.Home, "worktrees", t.ID)
	if err := os.MkdirAll(filepath.Join(a.store.Home, "worktrees"), 0o755); err != nil {
		return err
	}
	if _, err := gitRun(repo, "worktree", "add", "-b", branch, dir, base); err != nil {
		return err
	}
	t.Repo, t.BaseCommit, t.Branch, t.Worktree = repo, base, branch, dir
	a.store.Audit("worktree.create", fmt.Sprintf("%s repo=%s branch=%s base=%s dir=%s", t.ID, repo, branch, shortSHA(base), dir))
	return nil
}

// worktreeStatus returns porcelain status, diff stat vs base, changed files.
func worktreeStatus(t *Task) (status, diffStat string, files []string, err error) {
	if t.Worktree == "" || t.WorktreeRemoved {
		return "", "", nil, fmt.Errorf("task %s has no active worktree", t.ID)
	}
	if _, serr := os.Stat(t.Worktree); serr != nil {
		return "", "", nil, fmt.Errorf("worktree %s is missing on disk", t.Worktree)
	}
	status, _ = gitRun(t.Worktree, "status", "--porcelain")
	diffStat, _ = gitRun(t.Worktree, "diff", "--stat", t.BaseCommit)
	names, _ := gitRun(t.Worktree, "diff", "--name-only", t.BaseCommit)
	if names != "" {
		files = strings.Split(names, "\n")
	}
	// untracked files are changed files too
	for _, line := range strings.Split(status, "\n") {
		if strings.HasPrefix(line, "?? ") {
			files = append(files, strings.TrimSpace(line[3:]))
		}
	}
	sort.Strings(files)
	return status, diffStat, files, nil
}

// cleanupWorktree removes a task worktree. Refuses when there are dirty or
// unmerged changes unless force. The branch is kept if it has commits
// beyond base (reported), deleted only when it points at base.
func (a *app) cleanupWorktree(t *Task, force bool) (string, error) {
	if !force {
		for _, other := range a.store.State.Tasks {
			if other.ID != t.ID && other.Worktree == t.Worktree && t.Worktree != "" && !other.WorktreeRemoved {
				return "", fmt.Errorf("refusing to clean up worktree for %s: task %s shares the same worktree; clean up via the owning task or pass --force", t.ID, other.ID)
			}
		}
	}
	status, diffStat, _, err := worktreeStatus(t)
	if err != nil {
		return "", err
	}
	ahead, _ := gitRun(t.Worktree, "rev-list", "--count", t.BaseCommit+"..HEAD")
	hasCommits := ahead != "" && ahead != "0"
	if !force && (status != "" || diffStat != "" || hasCommits) {
		return "", fmt.Errorf("refusing to clean up worktree for %s: it has %s; review it first (herdingcats review %s) or pass --force",
			t.ID, describeChanges(status, diffStat, ahead), t.ID)
	}
	args := []string{"worktree", "remove"}
	if force {
		args = append(args, "--force")
	}
	args = append(args, t.Worktree)
	if _, err := gitRun(t.Repo, args...); err != nil {
		return "", err
	}
	note := fmt.Sprintf("removed worktree %s", t.Worktree)
	if hasCommits {
		note += fmt.Sprintf("; branch %s kept (has %s commit(s) beyond base)", t.Branch, ahead)
	} else {
		if _, err := gitRun(t.Repo, "branch", "-D", t.Branch); err == nil {
			note += fmt.Sprintf("; deleted branch %s (no commits beyond base)", t.Branch)
		}
	}
	t.WorktreeRemoved = true
	for _, other := range a.store.State.Tasks {
		if other.Worktree == t.Worktree {
			other.WorktreeRemoved = true
		}
	}
	a.store.Audit("worktree.cleanup", t.ID+" "+note)
	a.store.Save()
	return note, nil
}

func describeChanges(status, diffStat, ahead string) string {
	var parts []string
	if status != "" {
		parts = append(parts, "uncommitted changes")
	}
	if diffStat != "" {
		parts = append(parts, "diff vs base")
	}
	if ahead != "" && ahead != "0" {
		parts = append(parts, ahead+" unmerged commit(s)")
	}
	if len(parts) == 0 {
		return "changes"
	}
	return strings.Join(parts, " + ")
}

func (a *app) cmdWorktree(args []string) error {
	if len(args) == 0 {
		return usageErr("worktree list|show <task-id>|cleanup <task-id> --yes [--force]")
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "list":
		var rows []*Task
		for _, t := range a.store.State.Tasks {
			if t.Worktree != "" {
				rows = append(rows, t)
			}
		}
		if a.json {
			a.printJSON(rows)
			return nil
		}
		if len(rows) == 0 {
			a.printf("(no worktrees — try: herdingcats run architect --worktree --repo . \"...\")")
		}
		for _, t := range rows {
			state := "active"
			if t.WorktreeRemoved {
				state = "removed"
			}
			a.printf("%s bot=%s [%s/%s] branch=%s base=%s %s", t.ID, t.BotID, t.Status, state, t.Branch, shortSHA(t.BaseCommit), t.Worktree)
		}
		return nil
	case "show":
		if len(pos) < 1 {
			return usageErr("worktree show <task-id>")
		}
		t := a.store.FindTask(pos[0])
		if t == nil {
			return fmt.Errorf("task %q not found", pos[0])
		}
		status, diffStat, files, err := worktreeStatus(t)
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(map[string]any{"task_id": t.ID, "repo": t.Repo, "branch": t.Branch,
				"base_commit": t.BaseCommit, "worktree": t.Worktree, "status": status,
				"diff_stat": diffStat, "changed_files": files})
			return nil
		}
		a.printf("Task %s bot=%s [%s]", t.ID, t.BotID, t.Status)
		a.printf("Repo: %s\nBranch: %s  Base: %s\nWorktree: %s", t.Repo, t.Branch, shortSHA(t.BaseCommit), t.Worktree)
		if status == "" {
			a.printf("Status: clean")
		} else {
			a.printf("Status:\n%s", status)
		}
		if diffStat == "" {
			a.printf("Diff vs base: (no changes)")
		} else {
			a.printf("Diff vs base:\n%s", diffStat)
		}
		return nil
	case "cleanup":
		if len(pos) < 1 {
			return usageErr("worktree cleanup <task-id> --yes [--force]")
		}
		if flags["yes"] != "true" {
			return fmt.Errorf("cleanup removes the worktree directory; re-run with --yes to confirm (dirty/unmerged work is refused unless --force)")
		}
		t := a.store.FindTask(pos[0])
		if t == nil {
			return fmt.Errorf("task %q not found", pos[0])
		}
		if t.NeedsApproval && !t.Approved {
			// supervised/propose-only: the explicit --yes is the human approval
			t.Approved = true
			t.NeedsApproval = false
			a.store.Audit("trust.cleanup_approved", t.ID)
			a.store.Save()
			a.printf("[trust] cleanup approval recorded for task %s (bot %s, %s)", t.ID, t.BotID, t.TrustLevel)
		}
		note, err := a.cleanupWorktree(t, flags["force"] == "true")
		if err != nil {
			return err
		}
		a.printf("%s", note)
		return nil
	}
	return usageErr("worktree list|show <task-id>|cleanup <task-id> --yes [--force]")
}

// ---------- Review loop ----------

// extractRepeatFlag pulls every --name value / --name=value from args.
func extractRepeatFlag(args []string, name string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--"+name && i+1 < len(args) {
			out = append(out, args[i+1])
			i++
		} else if strings.HasPrefix(args[i], "--"+name+"=") {
			out = append(out, strings.TrimPrefix(args[i], "--"+name+"="))
		}
	}
	return out
}

// draftCommitMessage builds a deterministic draft from diff evidence.
// It is a draft only: HerdingCats never auto-commits or pushes.
func draftCommitMessage(t *Task, files []string, diffStat string) string {
	var b strings.Builder
	b.WriteString("[DRAFT commit message — not committed]\n")
	if len(files) == 0 {
		fmt.Fprintf(&b, "chore: %s\n\nNo file changes vs base %s in task %s (%s).\n",
			truncate(t.Objective, 60), shortSHA(t.BaseCommit), t.ID, t.BotID)
		return b.String()
	}
	verb := "update"
	if len(files) == 1 {
		fmt.Fprintf(&b, "%s %s\n", verb, files[0])
	} else {
		fmt.Fprintf(&b, "%s %d files\n", verb, len(files))
	}
	fmt.Fprintf(&b, "\nTask: %s (bot %s)\nObjective: %s\n\nChanged files:\n", t.ID, t.BotID, truncate(t.Objective, 120))
	for _, f := range files {
		fmt.Fprintf(&b, "- %s\n", f)
	}
	if diffStat != "" {
		fmt.Fprintf(&b, "\n%s\n", diffStat)
	}
	return b.String()
}

func (a *app) cmdReview(args []string) error {
	notes := extractRepeatFlag(args, "note")
	pos, flags := parseArgs(args)
	if len(pos) < 1 {
		return usageErr("review <task-id> [--note \"path:line comment\"]... [--commit-message]")
	}
	t := a.store.FindTask(pos[0])
	if t == nil {
		return fmt.Errorf("task %q not found", pos[0])
	}
	bot, err := FindBot(a.store.Home, t.BotID)
	if err != nil {
		return err
	}
	var status, diffStat, diff string
	var files []string
	if t.Worktree != "" && !t.WorktreeRemoved {
		status, diffStat, files, err = worktreeStatus(t)
		if err != nil {
			return err
		}
		diff, _ = gitRun(t.Worktree, "diff", t.BaseCommit)
	}
	if flags["commit-message"] == "true" {
		msg := draftCommitMessage(t, files, diffStat)
		if a.json {
			a.printJSON(map[string]any{"task_id": t.ID, "draft_commit_message": msg})
			return nil
		}
		a.printf("%s", strings.TrimSpace(msg))
		return nil
	}
	if len(notes) > 0 {
		objective := fmt.Sprintf("Address review notes on task %s:\n", t.ID)
		for _, n := range notes {
			objective += "- " + n + "\n"
		}
		objective += "\nOriginal objective: " + t.Objective
		child, err := a.prepareTask(bot, objective, t, t.GroupID, execOptions{source: "review", waiveEvidence: t.EvidenceWaiver})
		if err != nil {
			return err
		}
		// follow-up works in the same worktree/branch as the reviewed task
		child.Repo, child.BaseCommit, child.Branch, child.Worktree = t.Repo, t.BaseCommit, t.Branch, t.Worktree
		a.store.AddMessage(&Message{
			ID: a.store.NextID("msg"), From: "human", To: bot.ID, TaskID: child.ID,
			Type: "review", Body: strings.Join(notes, "\n"), Status: "queued",
			Source: "review", CorrelationID: t.ID, CreatedAt: time.Now(),
			DedupKey: "review:" + t.ID + ":" + strings.Join(notes, "|"),
		})
		a.store.Audit("review.note", fmt.Sprintf("%s -> child %s notes=%d", t.ID, child.ID, len(notes)))
		a.store.Save()
		done, runErr := a.runExistingTask(bot, child, flags["demo"] == "true")
		if a.json {
			a.printJSON(done)
			return runErr
		}
		a.printf("[review follow-up %s for bot %s | %s]", done.ID, bot.ID, done.Status)
		a.printf("%s", done.Result)
		if runErr == nil {
			a.reportMentions(a.processResultMentions(bot, done, flags["demo"] == "true"))
		}
		return runErr
	}
	if a.json {
		a.printJSON(map[string]any{"task": t, "status": status, "diff_stat": diffStat,
			"changed_files": files, "diff": diff})
		return nil
	}
	a.printf("Review task %s bot=%s [%s] source=%s", t.ID, t.BotID, t.Status, t.Source)
	a.printf("Objective: %s", t.Objective)
	if t.Worktree != "" {
		a.printf("Worktree: %s  Branch: %s  Base: %s", t.Worktree, t.Branch, shortSHA(t.BaseCommit))
		if status != "" {
			a.printf("Status:\n%s", status)
		}
		if diffStat == "" {
			a.printf("Diff vs base: (no changes)")
		} else {
			a.printf("Diff stat:\n%s", diffStat)
		}
		if diff != "" {
			a.printf("Diff:\n%s", truncate(diff, 20000))
		}
	} else if t.Result != "" {
		a.printf("Result:\n%s", t.Result)
	}
	if t.Error != "" {
		a.printf("Error: %s", t.Error)
	}
	a.printf("Add notes: herdingcats review %s --note \"path:line comment\"", t.ID)
	return nil
}

// ---------- @mention handoff ----------

var mentionRe = regexp.MustCompile(`@([a-z][a-z0-9_-]*)`)

// ParseMentions extracts @bot-id mentions. Known ids are returned in order,
// deduplicated; unknown @names are returned separately so callers can
// report them instead of silently dropping them.
func ParseMentions(text string, known map[string]bool) (mentioned, unknown []string) {
	seen := map[string]bool{}
	for _, m := range mentionRe.FindAllStringSubmatch(text, -1) {
		id := m[1]
		if seen[id] {
			continue
		}
		seen[id] = true
		if known[id] {
			mentioned = append(mentioned, id)
		} else {
			unknown = append(unknown, id)
		}
	}
	return mentioned, unknown
}

func (a *app) knownBotIDs() map[string]bool {
	bots, _ := LoadBots(a.store.Home)
	known := map[string]bool{}
	for _, b := range bots {
		known[b.ID] = true
	}
	return known
}

type mentionOutcome struct {
	Created []*Task
	Notes   []string
}

// processMentions hands off delegated child tasks for every known
// @bot-id in text, under the existing depth/cycle/fan-out/dedup limits.
// Self-mentions are ignored; unknown names and refused handoffs are
// reported in Notes, never silently dropped.
func (a *app) processMentions(fromBot *Bot, parent *Task, text string, forceDemo bool) mentionOutcome {
	var out mentionOutcome
	mentioned, unknown := ParseMentions(text, a.knownBotIDs())
	for _, u := range unknown {
		out.Notes = append(out.Notes, fmt.Sprintf("unknown mention @%s ignored (no such Bot)", u))
	}
	for _, id := range mentioned {
		if id == fromBot.ID {
			out.Notes = append(out.Notes, fmt.Sprintf("self-mention @%s ignored", id))
			continue
		}
		toBot, err := FindBot(a.store.Home, id)
		if err != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("mention @%s skipped: %v", id, err))
			continue
		}
		objective := fmt.Sprintf("Mention handoff from %s (task %s): %s", fromBot.ID, parent.ID, truncate(strings.ReplaceAll(text, "@", ""), 500))
		child, err := DelegateWithSource(a.store, fromBot, toBot, parent, objective, 3, 10, "mention")
		if err != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("mention @%s refused: %v", id, err))
			continue
		}
		a.store.Save()
		done, runErr := a.runExistingTask(toBot, child, forceDemo)
		out.Created = append(out.Created, done)
		if runErr != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("mention @%s task %s failed: %v", id, done.ID, runErr))
			continue
		}
		// the mentioned Bot's reply may itself mention further Bots
		sub := a.processResultMentions(toBot, done, forceDemo)
		out.Created = append(out.Created, sub.Created...)
		out.Notes = append(out.Notes, sub.Notes...)
	}
	return out
}

// processResultMentions scans a Bot's result for @mentions.
func (a *app) processResultMentions(bot *Bot, t *Task, forceDemo bool) mentionOutcome {
	if t == nil || t.Status != "Completed" {
		return mentionOutcome{}
	}
	return a.processMentions(bot, t, t.Result, forceDemo)
}

// processResultMentionsExcluding scans the result but skips mentions that
// already appeared in excludeText (e.g. the user's group message, already
// handed off) so demo echo does not double-delegate.
func (a *app) processResultMentionsExcluding(bot *Bot, t *Task, excludeText string, forceDemo bool) mentionOutcome {
	if t == nil || t.Status != "Completed" {
		return mentionOutcome{}
	}
	known := a.knownBotIDs()
	excluded, _ := ParseMentions(excludeText, known)
	skip := map[string]bool{}
	for _, id := range excluded {
		skip[id] = true
	}
	mentioned, _ := ParseMentions(t.Result, known)
	var fresh []string
	for _, id := range mentioned {
		if !skip[id] {
			fresh = append(fresh, "@"+id)
		}
	}
	if len(fresh) == 0 {
		// still surface unknown mentions in the reply
		_, unknown := ParseMentions(t.Result, known)
		var out mentionOutcome
		for _, u := range unknown {
			out.Notes = append(out.Notes, fmt.Sprintf("unknown mention @%s ignored (no such Bot)", u))
		}
		return out
	}
	return a.processMentions(bot, t, strings.Join(fresh, " ")+" — from reply to task "+t.ID+": "+truncate(t.Result, 400), forceDemo)
}

// processMessageMentions handles @mentions in a direct message. With a
// --task parent it delegates under that task; otherwise it creates a root
// handoff task chained from the sender.
func (a *app) processMessageMentions(fromBot *Bot, m *Message, forceDemo bool) mentionOutcome {
	if m.TaskID != "" {
		if parent := a.store.FindTask(m.TaskID); parent != nil {
			return a.processMentions(fromBot, parent, m.Body, forceDemo)
		}
	}
	var out mentionOutcome
	mentioned, unknown := ParseMentions(m.Body, a.knownBotIDs())
	for _, u := range unknown {
		out.Notes = append(out.Notes, fmt.Sprintf("unknown mention @%s ignored (no such Bot)", u))
	}
	for _, id := range mentioned {
		if id == fromBot.ID {
			out.Notes = append(out.Notes, fmt.Sprintf("self-mention @%s ignored", id))
			continue
		}
		toBot, err := FindBot(a.store.Home, id)
		if err != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("mention @%s skipped: %v", id, err))
			continue
		}
		objective := fmt.Sprintf("Mention handoff from %s (message %s): %s", fromBot.ID, m.ID, truncate(strings.ReplaceAll(m.Body, "@", ""), 500))
		child, err := a.prepareTask(toBot, objective, nil, "", execOptions{source: "mention"})
		if err != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("mention @%s refused: %v", id, err))
			continue
		}
		child.Chain = []string{fromBot.ID, toBot.ID}
		child.Depth = 1
		a.store.AddMessage(&Message{
			ID: a.store.NextID("msg"), From: fromBot.ID, To: toBot.ID, TaskID: child.ID,
			Type: "delegate", Body: objective, Status: "queued", Source: "mention",
			CorrelationID: m.ID, CreatedAt: time.Now(),
			DedupKey: "mention:" + m.ID + ":" + toBot.ID,
		})
		a.store.Audit("mention.handoff", fmt.Sprintf("%s -> %s message=%s child=%s", fromBot.ID, toBot.ID, m.ID, child.ID))
		a.store.Save()
		done, runErr := a.runExistingTask(toBot, child, forceDemo)
		out.Created = append(out.Created, done)
		if runErr == nil {
			sub := a.processResultMentions(toBot, done, forceDemo)
			out.Created = append(out.Created, sub.Created...)
			out.Notes = append(out.Notes, sub.Notes...)
		}
	}
	return out
}

func (a *app) reportMentions(out mentionOutcome) {
	for _, t := range out.Created {
		a.printf("[mention handoff -> %s | task %s | %s]", t.BotID, t.ID, t.Status)
	}
	for _, n := range out.Notes {
		a.printf("[mention] %s", n)
	}
}

// ---------- Needs-you inbox ----------

// openInboxCount is the unified needs-you count (open inbox items +
// pending memory candidates) — see needs_you.go. The name is kept for
// the inbox_open JSON fields, which now carry the same unified count
// as the sidebar badge and home zone.
func (a *app) openInboxCount() int {
	return a.needsYouCount()
}

// syncInbox derives durable inbox items from WaitingForHuman tasks,
// approval messages, and failed tasks. Idempotent via SourceKey; rings
// the terminal bell for genuinely new items when HERDINGCATS_BELL=1.
func (a *app) syncInbox() int {
	existing := map[string]bool{}
	for _, it := range a.store.State.Inbox {
		existing[it.SourceKey] = true
	}
	added := 0
	add := func(it *InboxItem) {
		if existing[it.SourceKey] {
			return
		}
		existing[it.SourceKey] = true
		it.ID = a.store.NextID("inbox")
		it.Status = "open"
		it.CreatedAt = time.Now()
		a.store.State.Inbox = append(a.store.State.Inbox, it)
		a.store.Audit("inbox.new", fmt.Sprintf("%s kind=%s task=%s bot=%s", it.ID, it.Kind, it.TaskID, it.BotID))
		added++
	}
	for _, t := range a.store.State.Tasks {
		if t.NeedsApproval && !t.Approved && t.Status == "Completed" {
			add(&InboxItem{Kind: "approval", TaskID: t.ID, BotID: t.BotID,
				Title: "Trust approval needed: " + t.BotID + " task result",
				Body:  truncate(t.Objective, 300), SourceKey: "trust:" + t.ID})
		}
		switch t.Status {
		case "WaitingForHuman":
			if t.Source == "meeting-action" {
				continue // held high-risk meeting action: its meeting inbox item covers it
			}
			add(&InboxItem{Kind: "question", TaskID: t.ID, BotID: t.BotID,
				Title: "Bot " + t.BotID + " is waiting for you",
				Body:  truncate(t.Objective, 300), SourceKey: "waiting:" + t.ID})
		case "Failed":
			add(&InboxItem{Kind: "failed", TaskID: t.ID, BotID: t.BotID,
				Title: "Task failed: " + truncate(t.Objective, 80),
				Body:  t.Error, SourceKey: "failed:" + t.ID + ":" + fmt.Sprint(t.Attempts)})
		}
	}
	for _, m := range a.store.State.Messages {
		if m.Type == "approval" {
			add(&InboxItem{Kind: "approval", TaskID: m.TaskID, MessageID: m.ID, BotID: m.From,
				Title: "Approval requested by " + m.From,
				Body:  truncate(m.Body, 300), SourceKey: "approval:" + m.ID})
		}
	}
	if added > 0 {
		if os.Getenv("HERDINGCATS_BELL") == "1" {
			fmt.Fprint(a.errw, "\a")
		}
		a.store.Save()
	}
	return added
}

func (a *app) findInbox(id string) *InboxItem {
	for _, it := range a.store.State.Inbox {
		if it.ID == id || strings.HasPrefix(it.ID, id) {
			return it
		}
	}
	return nil
}

func (a *app) cmdInbox(args []string) error {
	if len(args) == 0 {
		return usageErr("inbox list|show <id>|approve <id>|reject <id>|answer <id> \"<text>\"")
	}
	a.syncInbox()
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "list":
		// Unified needs-you: open inbox items + pending memory
		// candidates, same as badge/home/web inbox page.
		cards := a.needsYouCards(nil)
		if a.json {
			a.printJSON(cards)
			return nil
		}
		for _, c := range cards {
			a.printf("%s [%s/%s] bot=%s task=%s %s", c.ID, c.Kind, c.StatusZh, c.BotID, c.TaskID, truncate(c.Title+" "+c.Body, 90))
		}
		if len(cards) == 0 {
			a.printf("(inbox empty — nothing needs you)")
		} else {
			a.printf("(%d open)", len(cards))
		}
		return nil
	case "show", "approve", "reject", "answer":
		if len(pos) < 1 {
			return usageErr("inbox %s <id>", args[0])
		}
		it := a.findInbox(pos[0])
		if it == nil {
			// Pending memory candidates are needs-you items too.
			for _, c := range a.pendingCandidates("") {
				if c.ID == pos[0] || strings.HasPrefix(c.ID, pos[0]) {
					switch args[0] {
					case "show":
						if a.json {
							a.printJSON(c)
						} else {
							a.printf("%s [candidate/待確認記憶] bot=%s task=%s", c.ID, c.BotID, c.TaskID)
							a.printf("🧠 Bot 想記住這件事\n%s", c.Fact)
						}
						return nil
					case "approve", "reject":
						if _, err := a.decideCandidate(c.ID, args[0], ""); err != nil {
							return err
						}
						if args[0] == "approve" {
							a.printf("approved %s (🧠 已記住)", c.ID)
						} else {
							a.printf("rejected %s (不要記)", c.ID)
						}
						return nil
					default:
						return fmt.Errorf("候選記憶只能 approve（記住）或 reject（不要記），不能 answer")
					}
				}
			}
			return fmt.Errorf("inbox item %q not found", pos[0])
		}
		if args[0] == "show" {
			if a.json {
				a.printJSON(it)
			} else {
				a.printf("%s [%s/%s] bot=%s task=%s", it.ID, it.Kind, it.Status, it.BotID, it.TaskID)
				a.printf("%s\n%s", it.Title, it.Body)
				if it.Answer != "" {
					a.printf("Answer: %s", it.Answer)
				}
			}
			return nil
		}
		if it.Status != "open" {
			return fmt.Errorf("inbox item %s already %s", it.ID, it.Status)
		}
		if handled, m, msg, herr := a.handleMeetingInbox(it, args[0], false); handled {
			if herr != nil {
				return herr
			}
			a.printf("%s", msg)
			if args[0] == "approve" && it.Kind == "meeting-proposal" && m != nil {
				m = a.waitMeeting(m.ID, 35*time.Minute)
				a.printMeeting(m)
			}
			return nil
		}
		var task *Task
		if it.TaskID != "" {
			task = a.store.FindTask(it.TaskID)
		}
		botID := it.BotID
		if task != nil {
			botID = task.BotID
		}
		bot, err := FindBot(a.store.Home, botID)
		if err != nil {
			return err
		}
		switch args[0] {
		case "approve":
			if task != nil && task.NeedsApproval {
				task.Approved = true
				task.NeedsApproval = false
			}
			it.Status = "approved"
			it.ResolvedAt = time.Now()
			a.store.Audit("inbox.approve", it.ID)
			a.store.Save()
			if task != nil && task.Status == "WaitingForHuman" {
				if err := a.store.Transition(task, "Running"); err != nil {
					return err
				}
				a.store.Save()
				done, runErr := a.runExistingTask(bot, task, flags["demo"] == "true")
				a.printf("approved %s; task %s resumed: %s", it.ID, done.ID, done.Status)
				a.printf("%s", done.Result)
				return runErr
			}
			if task != nil && task.Status == "Failed" {
				if err := a.store.Transition(task, "Queued"); err != nil {
					return err
				}
				task.Attempts++
				task.Error = ""
				a.store.Save()
				done, runErr := a.runExistingTask(bot, task, flags["demo"] == "true")
				a.printf("approved %s; failed task %s retried: %s", it.ID, done.ID, done.Status)
				a.printf("%s", done.Result)
				return runErr
			}
			a.printf("approved %s (no resumable task attached)", it.ID)
			return nil
		case "reject":
			it.Status = "rejected"
			it.ResolvedAt = time.Now()
			a.store.Audit("inbox.reject", it.ID)
			if task != nil && task.Status == "WaitingForHuman" {
				if err := a.store.Transition(task, "Cancelled"); err != nil {
					return err
				}
				a.store.Save()
				a.printf("rejected %s; waiting task %s cancelled", it.ID, task.ID)
				return nil
			}
			a.store.Save()
			a.printf("rejected %s", it.ID)
			return nil
		case "answer":
			if len(pos) < 2 {
				return usageErr("inbox answer <id> \"<text>\"")
			}
			answer := strings.Join(pos[1:], " ")
			it.Status = "answered"
			it.Answer = answer
			it.ResolvedAt = time.Now()
			a.store.Audit("inbox.answer", it.ID)
			a.store.Save()
			if task != nil && task.Status == "WaitingForHuman" {
				task.Objective += "\n\nHuman answer: " + answer
				if err := a.store.Transition(task, "Running"); err != nil {
					return err
				}
				a.store.Save()
				done, runErr := a.runExistingTask(bot, task, flags["demo"] == "true")
				a.printf("answered %s; task %s resumed: %s", it.ID, done.ID, done.Status)
				a.printf("%s", done.Result)
				return runErr
			}
			objective := fmt.Sprintf("Human answer to inbox item %s (%s): %s\n\nContext: %s %s",
				it.ID, it.Kind, answer, it.Title, it.Body)
			var done *Task
			var runErr error
			if task != nil {
				child, err := a.prepareTask(bot, objective, task, task.GroupID, execOptions{source: "inbox", waiveEvidence: task.EvidenceWaiver})
				if err != nil {
					return err
				}
				child.Repo, child.BaseCommit, child.Branch, child.Worktree = task.Repo, task.BaseCommit, task.Branch, task.Worktree
				a.store.Save()
				done, runErr = a.runExistingTask(bot, child, flags["demo"] == "true")
			} else {
				done, runErr = a.executeTaskOpts(bot, objective, nil, "", execOptions{forceDemo: flags["demo"] == "true", source: "inbox"})
			}
			a.printf("answered %s; follow-up task %s for %s: %s", it.ID, done.ID, bot.ID, done.Status)
			a.printf("%s", done.Result)
			return runErr
		}
	}
	return usageErr("inbox list|show <id>|approve <id>|reject <id>|answer <id> \"<text>\"")
}

// ---------- Agent race ----------

func (a *app) findRace(id string) *Race {
	for _, r := range a.store.State.Races {
		if r.ID == id || strings.HasPrefix(r.ID, id) {
			return r
		}
	}
	return nil
}

func (a *app) cmdRace(args []string) error {
	if len(args) > 0 && (args[0] == "list" || args[0] == "show" || args[0] == "pick") {
		pos, flags := parseArgs(args[1:])
		switch args[0] {
		case "list":
			if a.json {
				a.printJSON(a.store.State.Races)
				return nil
			}
			if len(a.store.State.Races) == 0 {
				a.printf("(no races yet — try: herdingcats race --bots architect,code-reviewer \"...\")")
			}
			for _, r := range a.store.State.Races {
				a.printf("%s [%s] bots=%s winner=%s %s", r.ID, r.Status, strings.Join(r.BotIDs, ","), r.Winner, truncate(r.Objective, 60))
			}
			return nil
		case "show":
			if len(pos) < 1 {
				return usageErr("race show <race-id>")
			}
			r := a.findRace(pos[0])
			if r == nil {
				return fmt.Errorf("race %q not found", pos[0])
			}
			return a.printRace(r)
		case "pick":
			if len(pos) < 2 {
				return usageErr("race pick <race-id> <bot-id> [--yes]")
			}
			r := a.findRace(pos[0])
			if r == nil {
				return fmt.Errorf("race %q not found", pos[0])
			}
			return a.pickRace(r, pos[1], flags["yes"] == "true")
		}
	}
	pos, flags := parseArgs(args)
	botIDs := []string{}
	for _, id := range strings.Split(flags["bots"], ",") {
		if id = strings.TrimSpace(id); id != "" {
			botIDs = append(botIDs, id)
		}
	}
	if len(botIDs) < 2 || len(pos) < 1 {
		return usageErr("race --bots a,b[,c] [--worktree --repo <path>] \"<objective>\"")
	}
	if len(botIDs) > 5 {
		return fmt.Errorf("race supports at most 5 Bots (got %d)", len(botIDs))
	}
	objective := strings.Join(pos, " ")
	bots := make([]*Bot, 0, len(botIDs))
	seen := map[string]bool{}
	for _, id := range botIDs {
		if seen[id] {
			return fmt.Errorf("duplicate Bot %q in race", id)
		}
		seen[id] = true
		bot, err := FindBot(a.store.Home, id)
		if err != nil {
			return err
		}
		bots = append(bots, bot)
	}
	if flags["worktree"] == "true" {
		if flags["repo"] == "" {
			return usageErr("race --worktree requires --repo <path>")
		}
		if _, _, err := ValidateRepo(flags["repo"]); err != nil {
			return err // fail before creating any race/task
		}
	}
	race := &Race{ID: a.store.NextID("race"), Objective: objective, BotIDs: botIDs,
		Status: "running", CreatedAt: time.Now()}
	a.store.State.Races = append(a.store.State.Races, race)
	tasks := make([]*Task, 0, len(bots))
	for _, bot := range bots {
		t, err := a.prepareTask(bot, objective, nil, "", execOptions{
			forceDemo: flags["demo"] == "true", worktree: flags["worktree"] == "true",
			repo: flags["repo"], source: "race", raceID: race.ID,
			evidenceCmd: flags["evidence-cmd"], waiveEvidence: firstNonEmpty(flags["waive-evidence"], flags["no-evidence"]),
			route: flags["route"]})
		if err != nil {
			race.Status = "completed"
			a.store.Save()
			return err
		}
		race.TaskIDs = append(race.TaskIDs, t.ID)
		tasks = append(tasks, t)
	}
	a.store.Audit("race.start", fmt.Sprintf("%s bots=%s objective=%s", race.ID, strings.Join(botIDs, ","), objective))
	a.store.Save()

	// Start all racers, then run runtimes in parallel goroutines.
	// Store mutation stays on this goroutine; only runtime execution is parallel.
	type outcome struct {
		idx     int
		result  string
		usage   *Usage
		err     error
		started time.Time
	}
	workers := make([]*Worker, len(tasks))
	_, _, mode, _ := a.runtimeMode(flags["demo"] == "true")
	for i, t := range tasks {
		w, err := a.startWorker(bots[i], t, mode)
		if err != nil {
			return err
		}
		workers[i] = w
	}
	results := make(chan outcome, len(tasks))
	var wg sync.WaitGroup
	for i := range tasks {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			started := time.Now()
			result, usage, _, runErr := a.runRuntime(bots[i], objective, tasks[i].Worktree, flags["demo"] == "true")
			results <- outcome{idx: i, result: result, usage: usage, err: runErr, started: started}
		}(i)
	}
	wg.Wait()
	close(results)
	for oc := range results {
		// applyResult records failure in the inbox; a single racer failing
		// does not fail the whole race.
		_ = a.applyResult(bots[oc.idx], tasks[oc.idx], workers[oc.idx], oc.result, oc.usage, oc.err, oc.started)
	}
	race.Status = "completed"
	a.store.Audit("race.complete", race.ID)
	a.store.Save()
	if a.json {
		a.printJSON(race)
		return nil
	}
	a.printf("[race %s completed]", race.ID)
	return a.printRace(race)
}

func (a *app) printRace(r *Race) error {
	if a.json {
		var rows []map[string]any
		for _, id := range r.TaskIDs {
			t := a.store.FindTask(id)
			if t == nil {
				continue
			}
			_, diffStat, files, _ := worktreeStatus(t)
			rows = append(rows, map[string]any{"bot_id": t.BotID, "task_id": t.ID, "status": t.Status,
				"duration_ms": t.DurationMS, "outcome": t.RaceOutcome, "diff_stat": diffStat,
				"changed_files": files, "result_summary": truncate(t.Result, 200)})
		}
		a.printJSON(map[string]any{"race": r, "racers": rows})
		return nil
	}
	a.printf("Race %s [%s] winner=%s", r.ID, r.Status, r.Winner)
	a.printf("Objective: %s", r.Objective)
	a.printf("%-24s %-10s %-10s %-8s %s", "BOT", "STATUS", "DURATION", "OUTCOME", "RESULT / DIFF")
	for _, id := range r.TaskIDs {
		t := a.store.FindTask(id)
		if t == nil {
			continue
		}
		summary := truncate(strings.ReplaceAll(t.Result, "\n", " "), 60)
		if t.Worktree != "" && !t.WorktreeRemoved {
			if _, diffStat, files, err := worktreeStatus(t); err == nil {
				if diffStat == "" {
					summary += " | diff: none"
				} else {
					summary += fmt.Sprintf(" | diff: %d file(s)", len(files))
				}
			}
		}
		if t.Error != "" {
			summary = "error: " + truncate(t.Error, 60)
		}
		a.printf("%-24s %-10s %-10s %-8s %s", t.BotID, t.Status,
			fmt.Sprintf("%dms", t.DurationMS), t.RaceOutcome, summary)
	}
	if r.Winner == "" {
		a.printf("Pick a winner: herdingcats race pick %s <bot-id> [--yes]", r.ID)
	}
	return nil
}

func (a *app) pickRace(r *Race, winnerID string, cleanupYes bool) error {
	found := false
	for _, id := range r.BotIDs {
		if id == winnerID {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("bot %q is not a racer in %s (racers: %s)", winnerID, r.ID, strings.Join(r.BotIDs, ","))
	}
	for _, id := range r.TaskIDs {
		t := a.store.FindTask(id)
		if t != nil && t.BotID == winnerID && t.TrustLevel == "propose-only" && t.NeedsApproval && !t.Approved {
			a.addInboxItem(&InboxItem{Kind: "approval", TaskID: t.ID, BotID: t.BotID,
				Title: "Trust approval needed before race pick counts as mergeable",
				Body:  truncate(t.Objective, 300), SourceKey: "trust:" + t.ID})
			a.store.Save()
			return fmt.Errorf("winner %s is propose-only and task %s needs approval first — approve it: herdingcats trust approve %s (or inbox approve), then pick again", winnerID, t.ID, t.ID)
		}
		if t != nil && t.BotID == winnerID && t.NeedsApproval {
			t.Approved = true // supervised-write: human pick is the approval
			t.NeedsApproval = false
		}
	}
	r.Winner = winnerID
	r.Status = "picked"
	for _, id := range r.TaskIDs {
		t := a.store.FindTask(id)
		if t == nil {
			continue
		}
		if t.BotID == winnerID {
			t.RaceOutcome = "winner"
			continue
		}
		t.RaceOutcome = "loser"
		if CanTransition(t.Status, "Cancelled") {
			a.store.Transition(t, "Cancelled")
		}
	}
	a.store.Audit("race.pick", fmt.Sprintf("%s winner=%s", r.ID, winnerID))
	a.store.Save()
	a.printf("race %s winner: %s", r.ID, winnerID)
	for _, id := range r.TaskIDs {
		t := a.store.FindTask(id)
		if t == nil || t.BotID == winnerID || t.Worktree == "" || t.WorktreeRemoved {
			continue
		}
		if !cleanupYes {
			a.printf("loser %s worktree kept at %s (clean up with: herdingcats worktree cleanup %s --yes, or re-run pick with --yes)", t.BotID, t.Worktree, t.ID)
			continue
		}
		note, err := a.cleanupWorktree(t, false)
		if err != nil {
			a.printf("loser %s worktree not cleaned: %v", t.BotID, err)
		} else {
			a.printf("loser %s: %s", t.BotID, note)
		}
	}
	return nil
}
