package core

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func testApp(t *testing.T) (*app, *bytes.Buffer) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HERDINGCATS_HOME", home)
	t.Setenv("HERDINGCATS_DEMO", "1")
	if _, _, err := InstallTemplates(home); err != nil {
		t.Fatal(err)
	}
	s, err := OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	buf := &bytes.Buffer{}
	a := &app{store: s, in: strings.NewReader(""), out: buf, errw: buf}
	// Background goroutines (briefing refresh, jobs, team runs) must
	// finish before t.TempDir removal, or they recreate files mid-delete.
	t.Cleanup(a.shutdownBackground)
	return a, buf
}

func testGitRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	repo := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(repo, "main.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-qm", "initial")
	return repo
}

func TestWorktreeLifecycleAndCleanupRefusal(t *testing.T) {
	a, _ := testApp(t)
	repo := testGitRepo(t)
	bot, err := FindBot(a.store.Home, "architect")
	if err != nil {
		t.Fatal(err)
	}
	// invalid repo fails before creating a task
	before := len(a.store.State.Tasks)
	if _, err := a.executeTaskOpts(bot, "x", nil, "", execOptions{forceDemo: true, worktree: true, repo: t.TempDir()}); err == nil {
		t.Fatal("expected invalid repo error")
	}
	if len(a.store.State.Tasks) != before {
		t.Fatal("task created despite invalid repo")
	}
	// valid worktree run
	task, err := a.executeTaskOpts(bot, "design the thing", nil, "", execOptions{forceDemo: true, worktree: true, repo: repo, source: "run", waiveEvidence: "demo test, no file changes"})
	if err != nil {
		t.Fatal(err)
	}
	if task.Worktree == "" || task.Branch != "herdingcats/"+task.ID || task.BaseCommit == "" || task.Repo == "" {
		t.Fatalf("worktree fields not recorded: %+v", task)
	}
	if _, err := os.Stat(filepath.Join(task.Worktree, "main.txt")); err != nil {
		t.Fatalf("worktree checkout missing file: %v", err)
	}
	// main checkout untouched / clean
	if st, _ := gitRun(repo, "status", "--porcelain"); st != "" {
		t.Fatalf("main checkout dirty after worktree run: %q", st)
	}
	// dirty worktree: cleanup refused without force
	if err := os.WriteFile(filepath.Join(task.Worktree, "new.txt"), []byte("wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.cleanupWorktree(task, false); err == nil || !strings.Contains(err.Error(), "refusing") {
		t.Fatalf("expected cleanup refusal, got %v", err)
	}
	// clean it up manually, then cleanup succeeds and branch is deleted
	os.Remove(filepath.Join(task.Worktree, "new.txt"))
	note, err := a.cleanupWorktree(task, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(note, "deleted branch") || !task.WorktreeRemoved {
		t.Fatalf("cleanup note=%q removed=%v", note, task.WorktreeRemoved)
	}
	if _, err := os.Stat(task.Worktree); !os.IsNotExist(err) {
		t.Fatal("worktree dir still exists after cleanup")
	}
}

func TestReviewNoteFollowUpAndCommitMessage(t *testing.T) {
	a, buf := testApp(t)
	repo := testGitRepo(t)
	bot, _ := FindBot(a.store.Home, "python-engineer")
	task, err := a.executeTaskOpts(bot, "add feature", nil, "", execOptions{forceDemo: true, worktree: true, repo: repo, waiveEvidence: "demo test"})
	if err != nil {
		t.Fatal(err)
	}
	// simulate Bot change in worktree
	os.WriteFile(filepath.Join(task.Worktree, "feature.txt"), []byte("code\n"), 0o644)
	if err := a.cmdReview([]string{task.ID, "--commit-message"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "DRAFT") || !strings.Contains(buf.String(), "feature.txt") {
		t.Fatalf("commit message draft missing file: %s", buf.String())
	}
	buf.Reset()
	if err := a.cmdReview([]string{task.ID, "--note", "feature.txt:1 add a test", "--note", "feature.txt:2 rename"}); err != nil {
		t.Fatal(err)
	}
	var child *Task
	for _, tk := range a.store.State.Tasks {
		if tk.ParentID == task.ID && tk.Source == "review" {
			child = tk
		}
	}
	if child == nil {
		t.Fatal("review follow-up child task not created")
	}
	if child.BotID != task.BotID || child.Worktree != task.Worktree || !strings.Contains(child.Objective, "add a test") {
		t.Fatalf("child=%+v", child)
	}
	if child.Status != "Completed" {
		t.Fatalf("child status=%s", child.Status)
	}
}

func TestMentionParsingHandoffAndCycleRefusal(t *testing.T) {
	a, _ := testApp(t)
	known := a.knownBotIDs()
	mentioned, unknown := ParseMentions("hi @code-reviewer and @nobody and @code-reviewer", known)
	if len(mentioned) != 1 || mentioned[0] != "code-reviewer" || len(unknown) != 1 {
		t.Fatalf("mentioned=%v unknown=%v", mentioned, unknown)
	}
	arch, _ := FindBot(a.store.Home, "architect")
	parent, err := a.executeTask(arch, "design api", nil, "", true)
	if err != nil {
		t.Fatal(err)
	}
	out := a.processMentions(arch, parent, "please review @code-reviewer, cc @ghost-bot, note to self @architect", true)
	if len(out.Created) != 1 || out.Created[0].BotID != "code-reviewer" || out.Created[0].Source != "mention" {
		t.Fatalf("created=%+v notes=%v", out.Created, out.Notes)
	}
	joined := strings.Join(out.Notes, " | ")
	if !strings.Contains(joined, "unknown mention @ghost-bot") || !strings.Contains(joined, "self-mention") {
		t.Fatalf("notes=%v", out.Notes)
	}
	// cycle: reviewer mentioning architect back (already in chain) is refused
	rev, _ := FindBot(a.store.Home, "code-reviewer")
	out2 := a.processMentions(rev, out.Created[0], "back to @architect please", true)
	if len(out2.Created) != 0 || !strings.Contains(strings.Join(out2.Notes, " "), "circular") {
		t.Fatalf("cycle not refused: created=%v notes=%v", out2.Created, out2.Notes)
	}
	// message-send mention without parent task creates root handoff
	out3 := a.processMessageMentions(arch, &Message{ID: "msg-x", From: "architect", Body: "@verification-engineer check this"}, true)
	if len(out3.Created) != 1 || out3.Created[0].BotID != "verification-engineer" {
		t.Fatalf("message mention created=%+v notes=%v", out3.Created, out3.Notes)
	}
}

func TestInboxApproveAnswerReject(t *testing.T) {
	a, _ := testApp(t)
	t.Setenv("HERDINGCATS_BELL", "1")
	arch, _ := FindBot(a.store.Home, "architect")
	// WaitingForHuman task -> inbox question -> answer resumes it
	task, err := a.prepareTask(arch, "deploy to prod?", nil, "", execOptions{source: "run"})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.store.Transition(task, "WaitingForHuman"); err != nil {
		t.Fatal(err)
	}
	a.store.Save()
	if err := a.cmdInbox([]string{"list"}); err != nil {
		t.Fatal(err)
	}
	if len(a.store.State.Inbox) != 1 || a.store.State.Inbox[0].Kind != "question" {
		t.Fatalf("inbox=%+v", a.store.State.Inbox)
	}
	item := a.store.State.Inbox[0]
	if err := a.cmdInbox([]string{"answer", item.ID, "yes, deploy on Friday"}); err != nil {
		t.Fatal(err)
	}
	if item.Status != "answered" || task.Status != "Completed" || !strings.Contains(task.Objective, "Human answer") {
		t.Fatalf("item=%+v task status=%s objective=%q", item, task.Status, task.Objective)
	}
	// approval message -> inbox approval -> approve with no task
	if err := a.cmdMessage([]string{"send", "--from", "architect", "--to", "assistant", "--type", "approval", "approve the budget?"}); err != nil {
		t.Fatal(err)
	}
	var approval *InboxItem
	for _, it := range a.store.State.Inbox {
		if it.Kind == "approval" {
			approval = it
		}
	}
	if approval == nil {
		t.Fatal("approval inbox item not created")
	}
	if err := a.cmdInbox([]string{"approve", approval.ID}); err != nil {
		t.Fatal(err)
	}
	if approval.Status != "approved" {
		t.Fatalf("approval status=%s", approval.Status)
	}
	// failed task -> inbox failed -> reject keeps task failed
	failed := &Task{ID: a.store.NextID("task"), BotID: "architect", Objective: "boom", Status: "Failed", Error: "kaboom", Attempts: 1}
	a.store.State.Tasks = append(a.store.State.Tasks, failed)
	a.store.Save()
	a.syncInbox()
	var failedItem *InboxItem
	for _, it := range a.store.State.Inbox {
		if it.Kind == "failed" && it.TaskID == failed.ID {
			failedItem = it
		}
	}
	if failedItem == nil {
		t.Fatal("failed inbox item not created")
	}
	if err := a.cmdInbox([]string{"reject", failedItem.ID}); err != nil {
		t.Fatal(err)
	}
	if failedItem.Status != "rejected" || failed.Status != "Failed" {
		t.Fatalf("failedItem=%s task=%s", failedItem.Status, failed.Status)
	}
	// dedup: syncing again creates nothing new
	before := len(a.store.State.Inbox)
	a.syncInbox()
	if len(a.store.State.Inbox) != before {
		t.Fatal("inbox sync not idempotent")
	}
}

func TestRaceParallelAndPick(t *testing.T) {
	a, buf := testApp(t)
	repo := testGitRepo(t)
	if err := a.cmdRace([]string{"--bots", "architect,code-reviewer", "--worktree", "--repo", repo, "--demo", "--waive-evidence", "demo race, no file changes", "design the orders API"}); err != nil {
		t.Fatal(err)
	}
	if len(a.store.State.Races) != 1 {
		t.Fatalf("races=%d", len(a.store.State.Races))
	}
	race := a.store.State.Races[0]
	if race.Status != "completed" || len(race.TaskIDs) != 2 {
		t.Fatalf("race=%+v", race)
	}
	for _, id := range race.TaskIDs {
		tk := a.store.FindTask(id)
		if tk.Status != "Completed" || tk.Worktree == "" || tk.RaceID != race.ID || tk.Source != "race" {
			t.Fatalf("racer task=%+v", tk)
		}
		if _, err := os.Stat(tk.Worktree); err != nil {
			t.Fatalf("racer worktree missing: %v", err)
		}
	}
	if !strings.Contains(buf.String(), "architect") || !strings.Contains(buf.String(), "code-reviewer") {
		t.Fatalf("race table missing racers: %s", buf.String())
	}
	// pick without --yes keeps loser worktree and says so
	buf.Reset()
	if err := a.cmdRace([]string{"pick", race.ID, "architect"}); err != nil {
		t.Fatal(err)
	}
	if race.Winner != "architect" || race.Status != "picked" {
		t.Fatalf("race after pick=%+v", race)
	}
	if !strings.Contains(buf.String(), "kept") {
		t.Fatalf("pick should say loser worktree kept: %s", buf.String())
	}
	loser := a.store.FindTask(race.TaskIDs[1])
	if loser.RaceOutcome != "loser" || loser.WorktreeRemoved {
		t.Fatalf("loser=%+v", loser)
	}
	// pick again with --yes cleans the (clean) loser worktree
	if err := a.cmdRace([]string{"pick", race.ID, "architect", "--yes"}); err != nil {
		t.Fatal(err)
	}
	if !loser.WorktreeRemoved {
		t.Fatal("loser worktree not cleaned with --yes")
	}
	winner := a.store.FindTask(race.TaskIDs[0])
	if winner.RaceOutcome != "winner" || winner.WorktreeRemoved {
		t.Fatalf("winner=%+v", winner)
	}
}
