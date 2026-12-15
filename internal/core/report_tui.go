package core

import (
	"bufio"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Weekly report from HerdingCats tasks + Git history (evidence-based, redacted).
// Pi/OpenCode activity adapters are partial in v0.1 (see STATUS.md):
// their storage formats must be discovered from installed versions.
func (a *app) cmdReport(args []string) error {
	if len(args) == 0 || args[0] != "weekly" {
		return usageErr("report weekly [--days 7] [--lang zh-TW|en]")
	}
	_, flags := parseArgs(args[1:])
	days := 7
	if v := flags["days"]; v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			days = n
		}
	}
	lang := flags["lang"]
	if lang == "" {
		lang = "zh-TW"
	}
	since := time.Now().AddDate(0, 0, -days)
	var completed, inProgress, failed []*Task
	for _, t := range a.store.State.Tasks {
		if t.CreatedAt.Before(since) {
			continue
		}
		switch t.Status {
		case "Completed":
			completed = append(completed, t)
		case "Failed", "Cancelled":
			failed = append(failed, t)
		default:
			inProgress = append(inProgress, t)
		}
	}
	// Git evidence from current directory if it is a repo (read-only)
	gitLog := ""
	if out, err := exec.Command("git", "log", "--since="+since.Format("2006-01-02"), "--oneline", "-n", "50").CombinedOutput(); err == nil {
		gitLog = strings.TrimSpace(string(out))
	}
	zh := lang != "en"
	h := func(z, e string) string {
		if zh {
			return z
		}
		return e
	}
	a.printf("# %s (%s ~ %s)", h("週報", "Weekly Report"), since.Format("2006-01-02"), time.Now().Format("2006-01-02"))
	a.printf("\n## %s (%d)", h("已完成（有任務證據）", "Completed (task evidence)"), len(completed))
	for _, t := range completed {
		a.printf("- [%s] %s", t.BotID, Redact(truncate(t.Objective, 100)))
	}
	a.printf("\n## %s (%d)", h("進行中", "In progress"), len(inProgress))
	for _, t := range inProgress {
		a.printf("- [%s] [%s] %s", t.BotID, t.Status, Redact(truncate(t.Objective, 100)))
	}
	a.printf("\n## %s (%d)", h("失敗/取消（需關注）", "Failed/cancelled (attention)"), len(failed))
	for _, t := range failed {
		a.printf("- [%s] %s — %s", t.BotID, Redact(truncate(t.Objective, 80)), Redact(truncate(t.Error, 80)))
	}
	a.printf("\n## %s", h("Git 提交證據（目前目錄）", "Git commit evidence (current directory)"))
	if gitLog == "" {
		a.printf("%s", h("（此目錄無 Git 歷史或期間內無提交）", "(no Git history here, or no commits in range)"))
	} else {
		for _, line := range strings.Split(gitLog, "\n") {
			a.printf("- %s", Redact(line))
		}
	}
	a.printf("\n> %s", h("分類原則：僅依任務/提交證據列為完成；未驗證者不宣稱完成。Pi/OpenCode 活動紀錄介接為 v0.1 部分實作，見 docs/weekly-reporter.md。",
		"Only evidence-backed work is listed as completed. Pi/OpenCode activity adapters are partial in v0.1; see docs/weekly-reporter.md."))
	return nil
}

// Simple terminal dashboard: non-fullscreen, keyboard line commands,
// CJK-safe plain text, works without GPU/truecolor. Full Bubble Tea TUI
// is deferred with the stdlib-only constraint (DECISIONS.md).
func (a *app) cmdTUI() error {
	render := func() {
		bots, _ := LoadBots(a.store.Home)
		groups, _ := LoadGroups(a.store.Home)
		byStatus := map[string]int{}
		for _, t := range a.store.State.Tasks {
			byStatus[t.Status]++
		}
		fmt.Fprintln(a.out, strings.Repeat("=", 64))
		a.printf(" HerdingCats %s — dashboard", Version)
		a.printf(" Bots %d | Groups %d | Tasks %d %v", len(bots), len(groups), len(a.store.State.Tasks), byStatus)
		a.printf(" Workers %d | Hosts %d | Schedules %d | Messages %d",
			len(a.store.State.Workers), len(a.store.State.Hosts), len(a.store.State.Schedules), len(a.store.State.Messages))
		pi, herdr := PiCapability(), HerdrCapability()
		a.printf(" Pi: %s | Herdr: %s", yesNo(pi.Installed), yesNo(herdr.Installed))
		fmt.Fprintln(a.out, strings.Repeat("-", 64))
		a.printf(" Commands: bots | groups | tasks | schedules | doctor | chat <bot> <msg> | q")
	}
	render()
	sc := bufio.NewScanner(a.in)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for {
		fmt.Fprint(a.out, "herdingcats> ")
		if !sc.Scan() {
			return nil
		}
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "q" || line == "quit" || line == "exit":
			return nil
		case line == "":
			render()
		case line == "bots":
			a.cmdBot([]string{"list"})
		case line == "groups":
			a.cmdGroup([]string{"list"})
		case line == "tasks":
			a.cmdTask([]string{"list"})
		case line == "schedules":
			a.cmdSchedule([]string{"list"})
		case line == "doctor":
			a.cmdDoctor(nil)
		case strings.HasPrefix(line, "chat "):
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				a.cmdChat(append([]string{parts[1]}, strings.Join(parts[2:], " ")))
			} else {
				a.printf("usage: chat <bot> <message>")
			}
		default:
			a.printf("unknown command %q — try: bots, groups, tasks, schedules, doctor, chat <bot> <msg>, q", line)
		}
	}
}

func yesNo(b bool) string {
	if b {
		return "detected"
	}
	return "not detected (demo/headless fallback)"
}
