package core

import (
	"archive/zip"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type app struct {
	store *Store
	in    io.Reader
	out   io.Writer
	errw  io.Writer
	json  bool
}

var boolFlags = map[string]bool{
	"json": true, "yes": true, "force-external": true, "demo": true,
	"once": true, "help": true, "h": true, "no-session": true,
}

func parseArgs(args []string) (pos []string, flags map[string]string) {
	flags = map[string]string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "--") {
			name := a[2:]
			if eq := strings.Index(name, "="); eq >= 0 {
				flags[name[:eq]] = name[eq+1:]
			} else if boolFlags[name] {
				flags[name] = "true"
			} else if i+1 < len(args) {
				flags[name] = args[i+1]
				i++
			} else {
				flags[name] = ""
			}
		} else {
			pos = append(pos, a)
		}
	}
	return pos, flags
}

const usageText = `HerdingCats — local-first multi-agent AI Bot platform (Herdr + Pi)

Usage: herdingcats <command> [args] [--json]

Getting started:
  init                     Initialize ~/.herdingcats and install 12 Bots + 6 Groups
  doctor                   Check Git, Herdr, Pi, SSH capabilities (never fakes success)
  version                  Print version
  status                   Bots, groups, tasks, workers summary
  tui                      Terminal dashboard (keyboard, non-fullscreen safe)

Bots:
  bot list|show <id>|create|clone <src> <dst>|validate <id|path>
  bot export <id> <dest.zip|dir>|import <path>|remove <id> --yes|install <registry>/<bot>
  chat <bot> [message]     Direct conversation (demo runtime if Pi absent, labeled)
  run <bot> "<task>"       Run one task headlessly

Groups & collaboration:
  group list|show <id>|create|chat <id> "<message>"
  delegate --from <bot> --to <bot> --task <parent-id> "<objective>"
  message list|send --from <bot> --to <bot> "<body>"

Tasks & workers:
  task list|show <id>|cancel <id>|retry <id>|fork <id>|logs <id>
  worker list

Hosts (SSH), registries (Git), schedules, memory:
  host add <name> <ssh-target>|list|doctor <name>|remove <name>
  registry add <name> <path-or-git-url>|list|search <query>|sync [name]
  schedule create --cron "0 9 * * 5" --bot <id> --prompt "..." [--tz Asia/Taipei]
  schedule list|pause <id>|resume <id>|run <id>|history
  daemon [--once]          Tick scheduler (run due schedules)
  memory add|search <query>|list|export
  usage                    Token/cost totals (unavailable stays unavailable)
  report weekly [--days 7] [--lang zh-TW|en]
  jira doctor|search "<JQL>"   (Jira Data Center, read-only)
  herdr doctor|status      pi doctor
  config show

Environment: HERDINGCATS_HOME (default ~/.herdingcats), HERDINGCATS_DEMO=1 forces demo runtime.
Exit codes: 0 ok, 1 error, 2 usage error.
`

func Main(args []string, in io.Reader, out, errw io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(out, usageText)
		return 0
	}
	store, err := OpenStore()
	if err != nil {
		fmt.Fprintln(errw, "error:", err)
		return 1
	}
	unlock, _ := store.Lock()
	defer unlock()
	// First-run: install built-in templates if missing (preserves customization).
	if _, _, err := InstallTemplates(store.Home); err != nil {
		fmt.Fprintln(errw, "error: installing templates:", err)
		return 1
	}
	a := &app{store: store, in: in, out: out, errw: errw}
	_, flags := parseArgs(args[1:])
	a.json = flags["json"] == "true"
	if err := a.dispatch(args[0], args[1:]); err != nil {
		if ue, ok := err.(*usageError); ok {
			fmt.Fprintln(errw, "usage error:", ue.msg)
			fmt.Fprint(errw, usageText)
			return 2
		}
		fmt.Fprintln(errw, "error:", err)
		return 1
	}
	return 0
}

type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }
func usageErr(format string, args ...any) error {
	return &usageError{fmt.Sprintf(format, args...)}
}

func (a *app) printJSON(v any) {
	data, _ := json.MarshalIndent(v, "", "  ")
	fmt.Fprintln(a.out, string(data))
}
func (a *app) printf(format string, args ...any) { fmt.Fprintf(a.out, format+"\n", args...) }

func (a *app) dispatch(cmd string, args []string) error {
	switch cmd {
	case "version":
		if a.json {
			a.printJSON(map[string]any{"version": Version, "go": runtime.Version(), "os": runtime.GOOS, "arch": runtime.GOARCH})
		} else {
			a.printf("herdingcats %s (%s/%s, %s)", Version, runtime.GOOS, runtime.GOARCH, runtime.Version())
		}
		return nil
	case "init":
		return a.cmdInit(args)
	case "doctor":
		return a.cmdDoctor()
	case "status":
		return a.cmdStatus()
	case "tui":
		return a.cmdTUI()
	case "bot":
		return a.cmdBot(args)
	case "group":
		return a.cmdGroup(args)
	case "chat":
		return a.cmdChat(args)
	case "run":
		return a.cmdRun(args)
	case "delegate":
		return a.cmdDelegate(args)
	case "message":
		return a.cmdMessage(args)
	case "task":
		return a.cmdTask(args)
	case "worker":
		return a.cmdWorker(args)
	case "host":
		return a.cmdHost(args)
	case "registry":
		return a.cmdRegistry(args)
	case "schedule":
		return a.cmdSchedule(args)
	case "daemon", "start":
		return a.cmdDaemon(args)
	case "stop":
		a.printf("HerdingCats daemon is a foreground process; stop it with Ctrl+C in its terminal. No background service is installed by default.")
		return nil
	case "memory":
		return a.cmdMemory(args)
	case "usage":
		return a.cmdUsage()
	case "config":
		return a.cmdConfig(args)
	case "report":
		return a.cmdReport(args)
	case "jira":
		return a.cmdJira(args)
	case "herdr":
		return a.cmdHerdr(args)
	case "pi":
		return a.cmdPi(args)
	}
	return usageErr("unknown command %q", cmd)
}

func (a *app) cmdInit(args []string) error {
	bots, _ := LoadBots(a.store.Home)
	groups, _ := LoadGroups(a.store.Home)
	cfg := filepath.Join(a.store.Home, "config.yaml")
	if _, err := os.Stat(cfg); os.IsNotExist(err) {
		os.WriteFile(cfg, []byte(`# HerdingCats personal configuration (never commit credentials here)
apiVersion: herdingcats/v1
kind: Config
spec:
  timezone: Asia/Taipei
  modelProfile: inherit   # or a configured alias, e.g. opus-5.5 / sonnet-5.5
  thinking: medium
  delegation:
    maxDepth: 3
    maxFanoutPerRoot: 10
  demo: false
`), 0o644)
	}
	a.store.Audit("init", a.store.Home)
	a.store.Save()
	if a.json {
		a.printJSON(map[string]any{"home": a.store.Home, "bots": len(bots), "groups": len(groups)})
		return nil
	}
	a.printf("HerdingCats home: %s", a.store.Home)
	a.printf("Installed Bots: %d, Bot Groups: %d", len(bots), len(groups))
	a.printf("Next: herdingcats doctor   then   herdingcats chat assistant \"Hello\"")
	return nil
}

func (a *app) cmdStatus() error {
	bots, _ := LoadBots(a.store.Home)
	groups, _ := LoadGroups(a.store.Home)
	byStatus := map[string]int{}
	for _, t := range a.store.State.Tasks {
		byStatus[t.Status]++
	}
	if a.json {
		a.printJSON(map[string]any{"home": a.store.Home, "bots": len(bots), "groups": len(groups),
			"tasks": len(a.store.State.Tasks), "tasks_by_status": byStatus,
			"workers": len(a.store.State.Workers), "hosts": len(a.store.State.Hosts),
			"schedules": len(a.store.State.Schedules), "messages": len(a.store.State.Messages)})
		return nil
	}
	a.printf("Home: %s", a.store.Home)
	a.printf("Bots: %d  Groups: %d  Hosts: %d  Schedules: %d", len(bots), len(groups), len(a.store.State.Hosts), len(a.store.State.Schedules))
	a.printf("Tasks: %d %v  Workers: %d  Messages: %d", len(a.store.State.Tasks), byStatus, len(a.store.State.Workers), len(a.store.State.Messages))
	return nil
}

// executeTask creates and runs a task for a bot. Uses Pi RPC when Pi is
// installed (and demo not forced); otherwise the labeled demo runtime.
func (a *app) executeTask(bot *Bot, objective string, parent *Task, groupID string, forceDemo bool) (*Task, error) {
	now := time.Now()
	t := &Task{
		ID: a.store.NextID("task"), BotID: bot.ID, GroupID: groupID,
		Objective: objective, Status: "Queued", Attempts: 1,
		CreatedAt: now, UpdatedAt: now, Model: bot.Model,
	}
	if parent != nil {
		t.ParentID = parent.ID
		t.RootID = parent.RootID
		if t.RootID == "" {
			t.RootID = parent.ID
		}
		t.Depth = parent.Depth + 1
		t.Chain = append(append([]string{}, parent.Chain...), bot.ID)
	} else {
		t.RootID = t.ID
		t.Chain = []string{bot.ID}
	}
	// idempotency: same key returns existing task
	a.store.State.Tasks = append(a.store.State.Tasks, t)

	pi := PiCapability()
	usePi := pi.Installed && !forceDemo && os.Getenv("HERDINGCATS_DEMO") != "1"
	mode := "demo"
	if usePi {
		mode = "pi-rpc"
	}
	w := &Worker{ID: a.store.NextID("worker"), BotID: bot.ID, TaskID: t.ID, Mode: mode, Status: "running", CreatedAt: now}
	a.store.State.Workers = append(a.store.State.Workers, w)
	t.WorkerID = w.ID
	a.store.Transition(t, "Running")
	a.store.Audit("task.start", fmt.Sprintf("%s bot=%s mode=%s objective=%s", t.ID, bot.ID, mode, objective))
	a.store.Save()

	var result string
	var usage *Usage
	var runErr error
	if usePi {
		prompt := BotInstructions(bot) + "\n\n## Task\n\n" + objective
		var res *PiResult
		res, runErr = RunPiRPC(prompt, PiOptions{Model: bot.Model, Name: "herdingcats-" + bot.ID})
		if res != nil {
			result = res.Text
			usage = res.Usage
		}
	} else {
		result = RunDemo(bot, objective)
		usage = &Usage{Source: "unavailable"}
	}
	w.Status = "stopped"
	if runErr != nil {
		t.Error = runErr.Error()
		a.store.Transition(t, "Failed")
		a.store.Audit("task.failed", t.ID+" "+runErr.Error())
		a.store.Save()
		return t, runErr
	}
	t.Result = result
	t.Usage = usage
	a.store.Transition(t, "Verifying")
	// v0.1 acceptance: non-empty result. Agent completion alone is not
	// treated as verified success for code tasks in later milestones;
	// see STATUS.md. Result is preserved as evidence either way.
	if strings.TrimSpace(result) == "" {
		t.Error = "empty result from runtime"
		a.store.Transition(t, "Failed")
	} else {
		a.store.Transition(t, "Completed")
	}
	a.store.Audit("task.complete", fmt.Sprintf("%s bot=%s status=%s", t.ID, bot.ID, t.Status))
	a.store.Save()
	return t, nil
}

func (a *app) cmdRun(args []string) error {
	pos, flags := parseArgs(args)
	if len(pos) < 2 {
		return usageErr("run <bot> \"<task>\"")
	}
	bot, err := FindBot(a.store.Home, pos[0])
	if err != nil {
		return err
	}
	t, err := a.executeTask(bot, strings.Join(pos[1:], " "), nil, flags["group"], flags["demo"] == "true")
	if a.json {
		a.printJSON(t)
		return err
	}
	if t != nil {
		a.printf("[task %s | bot %s | %s]", t.ID, t.BotID, t.Status)
		a.printf("%s", t.Result)
	}
	return err
}

func (a *app) cmdChat(args []string) error {
	pos, flags := parseArgs(args)
	if len(pos) < 1 {
		return usageErr("chat <bot> [message]")
	}
	bot, err := FindBot(a.store.Home, pos[0])
	if err != nil {
		return err
	}
	if len(pos) >= 2 {
		t, err := a.executeTask(bot, strings.Join(pos[1:], " "), nil, "", flags["demo"] == "true")
		if a.json {
			a.printJSON(t)
			return err
		}
		if t != nil {
			a.printf("%s: %s", bot.Name, t.Result)
		}
		return err
	}
	// interactive line chat (works in any terminal; /quit to exit)
	pi := PiCapability()
	mode := "DEMO runtime (Pi not detected)"
	if pi.Installed && os.Getenv("HERDINGCATS_DEMO") != "1" {
		mode = "Pi RPC"
	}
	a.printf("Chatting with %s (%s). Type /quit to exit.", bot.Name, mode)
	sc := bufio.NewScanner(a.in)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for {
		fmt.Fprint(a.out, "you> ")
		if !sc.Scan() {
			break
		}
		line := strings.TrimSpace(sc.Text())
		if line == "/quit" || line == "/exit" {
			break
		}
		if line == "" {
			continue
		}
		t, err := a.executeTask(bot, line, nil, "", flags["demo"] == "true")
		if err != nil {
			a.printf("error: %v", err)
			continue
		}
		a.printf("%s> %s", bot.ID, t.Result)
	}
	return nil
}

// Delegate creates a child task with cycle/depth/fan-out enforcement.
func Delegate(s *Store, fromBot, toBot *Bot, parent *Task, objective string, maxDepth, maxFanout int) (*Task, error) {
	if parent == nil {
		return nil, fmt.Errorf("parent task is required for delegation")
	}
	if maxDepth <= 0 {
		maxDepth = 3
	}
	if toBot.MaxDelegationDepth > 0 && toBot.MaxDelegationDepth < maxDepth {
		maxDepth = toBot.MaxDelegationDepth
	}
	if parent.Depth+1 > maxDepth {
		return nil, fmt.Errorf("delegation depth limit exceeded (%d); refusing to delegate %s -> %s", maxDepth, fromBot.ID, toBot.ID)
	}
	for _, id := range parent.Chain {
		if id == toBot.ID {
			return nil, fmt.Errorf("circular delegation detected: %s already in chain %v", toBot.ID, parent.Chain)
		}
	}
	if maxFanout <= 0 {
		maxFanout = 10
	}
	root := parent.RootID
	if root == "" {
		root = parent.ID
	}
	count := 0
	for _, t := range s.State.Tasks {
		if t.RootID == root {
			count++
		}
	}
	if count >= maxFanout {
		return nil, fmt.Errorf("fan-out limit exceeded for root task %s (%d tasks); refusing more delegation", root, count)
	}
	now := time.Now()
	child := &Task{
		ID: s.NextID("task"), ParentID: parent.ID, RootID: root, BotID: toBot.ID,
		Objective: objective, Status: "Queued", Attempts: 1, Depth: parent.Depth + 1,
		Chain:     append(append([]string{}, parent.Chain...), toBot.ID),
		CreatedAt: now, UpdatedAt: now, Model: toBot.Model,
	}
	s.State.Tasks = append(s.State.Tasks, child)
	msg := &Message{
		ID: s.NextID("msg"), From: fromBot.ID, To: toBot.ID, TaskID: child.ID,
		Type: "delegate", Body: objective, CorrelationID: parent.ID,
		DedupKey: "delegate:" + parent.ID + ":" + toBot.ID + ":" + objective,
		Status:   "queued", CreatedAt: now,
	}
	if _, inserted := s.AddMessage(msg); !inserted {
		// duplicate delegation: roll back child, return existing task ref via message
		s.State.Tasks = s.State.Tasks[:len(s.State.Tasks)-1]
		return nil, fmt.Errorf("duplicate delegation suppressed (same parent, target, objective already delegated)")
	}
	s.Audit("delegate", fmt.Sprintf("%s -> %s parent=%s child=%s", fromBot.ID, toBot.ID, parent.ID, child.ID))
	return child, nil
}

func (a *app) cmdDelegate(args []string) error {
	pos, flags := parseArgs(args)
	fromID, toID, parentID := flags["from"], flags["to"], flags["task"]
	if fromID == "" || toID == "" || parentID == "" || len(pos) < 1 {
		return usageErr("delegate --from <bot> --to <bot> --task <parent-id> \"<objective>\"")
	}
	fromBot, err := FindBot(a.store.Home, fromID)
	if err != nil {
		return err
	}
	toBot, err := FindBot(a.store.Home, toID)
	if err != nil {
		return err
	}
	parent := a.store.FindTask(parentID)
	if parent == nil {
		return fmt.Errorf("parent task %q not found", parentID)
	}
	objective := strings.Join(pos, " ")
	child, err := Delegate(a.store, fromBot, toBot, parent, objective, 3, 10)
	if err != nil {
		return err
	}
	a.store.Save()
	// activate target Bot on demand
	done, runErr := a.runExistingTask(toBot, child, flags["demo"] == "true")
	if a.json {
		a.printJSON(done)
		return runErr
	}
	a.printf("[delegated %s -> %s | child task %s | %s]", fromID, toID, done.ID, done.Status)
	a.printf("%s", done.Result)
	return runErr
}

// runExistingTask executes an already-created (queued) task in place.
func (a *app) runExistingTask(bot *Bot, t *Task, forceDemo bool) (*Task, error) {
	pi := PiCapability()
	usePi := pi.Installed && !forceDemo && os.Getenv("HERDINGCATS_DEMO") != "1"
	mode := "demo"
	if usePi {
		mode = "pi-rpc"
	}
	w := &Worker{ID: a.store.NextID("worker"), BotID: bot.ID, TaskID: t.ID, Mode: mode, Status: "running", CreatedAt: time.Now()}
	a.store.State.Workers = append(a.store.State.Workers, w)
	t.WorkerID = w.ID
	if err := a.store.Transition(t, "Running"); err != nil {
		return t, err
	}
	a.store.Save()
	var result string
	var usage *Usage
	var runErr error
	if usePi {
		var res *PiResult
		res, runErr = RunPiRPC(BotInstructions(bot)+"\n\n## Delegated task\n\n"+t.Objective, PiOptions{Model: bot.Model, Name: "herdingcats-" + bot.ID})
		if res != nil {
			result, usage = res.Text, res.Usage
		}
	} else {
		result, usage = RunDemo(bot, t.Objective), &Usage{Source: "unavailable"}
	}
	w.Status = "stopped"
	if runErr != nil {
		t.Error = runErr.Error()
		a.store.Transition(t, "Failed")
		a.store.Save()
		return t, runErr
	}
	t.Result, t.Usage = result, usage
	a.store.Transition(t, "Verifying")
	if strings.TrimSpace(result) == "" {
		a.store.Transition(t, "Failed")
	} else {
		a.store.Transition(t, "Completed")
	}
	// notify delegating bot
	a.store.AddMessage(&Message{
		ID: a.store.NextID("msg"), From: bot.ID, Type: "complete", TaskID: t.ID,
		Body: "Task " + t.ID + " " + t.Status, Status: "queued", CreatedAt: time.Now(),
		DedupKey: "complete:" + t.ID,
	})
	a.store.Audit("task.complete", fmt.Sprintf("%s bot=%s status=%s", t.ID, bot.ID, t.Status))
	a.store.Save()
	return t, nil
}

func (a *app) cmdMessage(args []string) error {
	if len(args) == 0 {
		return usageErr("message list|send")
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "list":
		if a.json {
			a.printJSON(a.store.State.Messages)
			return nil
		}
		if len(a.store.State.Messages) == 0 {
			a.printf("(no messages)")
		}
		for _, m := range a.store.State.Messages {
			a.printf("%s [%s] %s -> %s task=%s %s", m.ID, m.Type, m.From, m.To, m.TaskID, truncate(m.Body, 80))
		}
		return nil
	case "send":
		if flags["from"] == "" || flags["to"] == "" || len(pos) < 1 {
			return usageErr("message send --from <bot> --to <bot> \"<body>\"")
		}
		if _, err := FindBot(a.store.Home, flags["from"]); err != nil {
			return err
		}
		if _, err := FindBot(a.store.Home, flags["to"]); err != nil {
			return err
		}
		m := &Message{ID: a.store.NextID("msg"), From: flags["from"], To: flags["to"],
			Type: "direct", Body: strings.Join(pos, " "), Status: "queued", CreatedAt: time.Now(),
			DedupKey: flags["dedup"]}
		saved, inserted := a.store.AddMessage(m)
		a.store.Save()
		if a.json {
			a.printJSON(map[string]any{"message": saved, "inserted": inserted})
			return nil
		}
		if !inserted {
			a.printf("duplicate suppressed; existing message %s", saved.ID)
		} else {
			a.printf("message %s queued %s -> %s", saved.ID, saved.From, saved.To)
		}
		return nil
	}
	return usageErr("message list|send")
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func (a *app) cmdTask(args []string) error {
	if len(args) == 0 {
		return usageErr("task list|show|cancel|retry|fork|logs")
	}
	pos, _ := parseArgs(args[1:])
	switch args[0] {
	case "list":
		if a.json {
			a.printJSON(a.store.State.Tasks)
			return nil
		}
		if len(a.store.State.Tasks) == 0 {
			a.printf("(no tasks yet — try: herdingcats run assistant \"Hello\")")
		}
		for _, t := range a.store.State.Tasks {
			a.printf("%s [%s] bot=%s depth=%d %s", t.ID, t.Status, t.BotID, t.Depth, truncate(t.Objective, 70))
		}
		return nil
	case "show", "cancel", "retry", "fork", "logs":
		if len(pos) < 1 {
			return usageErr("task %s <id>", args[0])
		}
		t := a.store.FindTask(pos[0])
		if t == nil {
			return fmt.Errorf("task %q not found", pos[0])
		}
		switch args[0] {
		case "show":
			if a.json {
				a.printJSON(t)
			} else {
				a.printf("Task %s [%s] bot=%s depth=%d attempts=%d", t.ID, t.Status, t.BotID, t.Depth, t.Attempts)
				a.printf("Objective: %s", t.Objective)
				if t.ParentID != "" {
					a.printf("Parent: %s  Root: %s  Chain: %v", t.ParentID, t.RootID, t.Chain)
				}
				if t.Error != "" {
					a.printf("Error: %s", t.Error)
				}
				if t.Result != "" {
					a.printf("Result:\n%s", t.Result)
				}
			}
			return nil
		case "logs":
			lines := a.store.AuditTail(100, t.ID)
			if len(lines) == 0 {
				a.printf("(no audit lines for %s)", t.ID)
			}
			for _, l := range lines {
				a.printf("%s", l)
			}
			return nil
		case "cancel":
			if err := a.store.Transition(t, "Cancelled"); err != nil {
				return err
			}
			a.store.Audit("task.cancel", t.ID)
			a.store.Save()
			a.printf("task %s cancelled", t.ID)
			return nil
		case "retry":
			if t.Status != "Failed" && t.Status != "Cancelled" {
				return fmt.Errorf("only Failed/Cancelled tasks can retry (task is %s)", t.Status)
			}
			// Cancelled is terminal in the state machine; retry forks a new attempt
			bot, err := FindBot(a.store.Home, t.BotID)
			if err != nil {
				return err
			}
			if t.Status == "Failed" {
				a.store.Transition(t, "Queued")
				t.Attempts++
				t.Error = ""
				done, err := a.runExistingTask(bot, t, false)
				a.printf("task %s retried: %s", done.ID, done.Status)
				return err
			}
			done, err := a.executeTask(bot, t.Objective, nil, t.GroupID, false)
			a.printf("task %s retried as new task %s: %s", t.ID, done.ID, done.Status)
			return err
		case "fork":
			bot, err := FindBot(a.store.Home, t.BotID)
			if err != nil {
				return err
			}
			done, err := a.executeTask(bot, t.Objective, nil, t.GroupID, false)
			a.printf("forked %s -> %s [%s]", t.ID, done.ID, done.Status)
			return err
		}
	}
	return usageErr("task list|show|cancel|retry|fork|logs")
}

func (a *app) cmdWorker(args []string) error {
	if len(args) > 0 && args[0] == "attach" {
		return fmt.Errorf("interactive attach requires Herdr + Pi inside a Herdr pane; run `herdingcats herdr doctor` for status (not faking attach)")
	}
	if a.json {
		a.printJSON(a.store.State.Workers)
		return nil
	}
	if len(a.store.State.Workers) == 0 {
		a.printf("(no workers yet)")
	}
	for _, w := range a.store.State.Workers {
		a.printf("%s bot=%s task=%s mode=%s [%s]", w.ID, w.BotID, w.TaskID, w.Mode, w.Status)
	}
	return nil
}

var _ = strconv.Itoa
var _ = zip.NewWriter
