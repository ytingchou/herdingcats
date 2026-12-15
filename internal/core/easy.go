package core

// Ease-of-use layer (v0.3): colleagues should not need to manage Bots.
// Bare `herdingcats` = friendly home, `ask` auto-routes, presets by job,
// health one-screen, share/import-pack, guided tour. Plain language,
// zh-TW when LANG says so, otherwise English. Non-tty safe.

import (
	"archive/zip"
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func isZh() bool {
	lang := strings.ToLower(os.Getenv("LANG") + os.Getenv("LC_ALL") + os.Getenv("HERDINGCATS_LANG"))
	return strings.Contains(lang, "zh")
}
func pick(zh, en string) string {
	if isZh() {
		return zh
	}
	return en
}

func friendlyError(err error) string {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "bot \"") && strings.Contains(msg, "not found"):
		return msg + pick("\n💡 看看有哪些 Bot：herdingcats bot list，或直接用 herdingcats ask \"你的問題\"，不用自己選 Bot。",
			"\n💡 See Bots: herdingcats bot list — or just use herdingcats ask \"your question\" and skip choosing.")
	case strings.Contains(msg, "task \"") && strings.Contains(msg, "not found"):
		return msg + pick("\n💡 看最近的任務：herdingcats task list", "\n💡 Recent tasks: herdingcats task list")
	case strings.Contains(msg, "budget") && strings.Contains(msg, "exceeded"):
		return msg + pick("\n💡 調整預算：herdingcats budget show / budget set --per-day <數字>",
			"\n💡 Adjust: herdingcats budget show / budget set --per-day <n>")
	case strings.Contains(msg, "evidence missing"):
		return msg + pick("\n💡 補證據或說明未測試即可，不用重跑任務。",
			"\n💡 Add evidence or say what wasn't tested; no need to re-run.")
	case strings.Contains(msg, "not a Git repository") || strings.Contains(msg, "not a directory"):
		return msg + pick("\n💡 確認路徑是 Git repo，或拿掉 --worktree 直接跑。",
			"\n💡 Check the path is a Git repo, or drop --worktree.")
	case strings.Contains(msg, "HERDINGCATS_JIRA_URL"):
		return msg + pick("\n💡 Jira 是選用的；不設也能用其他功能。設定方式見 docs/jira-data-center.md。",
			"\n💡 Jira is optional; everything else works without it. See docs/jira-data-center.md.")
	case strings.Contains(msg, "unknown command"):
		return msg + pick("\n💡 不用背指令：直接打 herdingcats 看首頁，或 herdingcats ask \"你想做的事\"。",
			"\n💡 No need to memorize commands: run herdingcats for home, or herdingcats ask \"what you want\".")
	}
	return msg
}

// ensureDefaults turns no-management defaults ON once: patrol checks,
// a generous budget guardrail, supervised trust (default), config file.
func (a *app) ensureDefaults() {
	a.ensureLayoutFiles() // built-in layouts + agent guide, never overwrites edits
	changed := false
	if len(a.store.State.Patrols) == 0 {
		loc, _ := LoadTZ("Asia/Taipei")
		defaults := []struct{ name, cron, check string }{
			{"daily-failed-tasks", "0 9 * * 1-5", "failed-tasks"},
			{"daily-inbox", "0 9 * * 1-5", "inbox-backlog"},
			{"weekly-stale-worktrees", "0 10 * * 1", "stale-worktrees"},
		}
		for _, d := range defaults {
			c, err := ParseCron(d.cron)
			if err != nil {
				continue
			}
			a.store.State.Patrols = append(a.store.State.Patrols, &Patrol{
				ID: a.store.NextID("patrol"), Name: d.name, Cron: d.cron, Timezone: "Asia/Taipei",
				Check: d.check, Days: 7, Enabled: true, NextRun: c.Next(time.Now(), loc), CreatedAt: time.Now()})
		}
		changed = true
	}
	if len(a.store.State.Budgets) == 0 {
		a.store.State.Budgets = append(a.store.State.Budgets, &Budget{
			PerTaskTokens: 200000, PerDayTokens: 1000000, UpdatedAt: time.Now()})
		changed = true
	}
	cfg := filepath.Join(a.store.Home, "config.yaml")
	if _, err := os.Stat(cfg); os.IsNotExist(err) {
		os.WriteFile(cfg, []byte("# HerdingCats personal configuration (never commit credentials here)\napiVersion: herdingcats/v1\nkind: Config\nspec:\n  timezone: Asia/Taipei\n  modelProfile: inherit\n  thinking: medium\n  demo: false\n"), 0o644)
		changed = true
	}
	if changed {
		a.store.Save()
	}
}

func (a *app) isTTY() bool {
	// both stdin and stdout must be character devices (a pipe or /dev/null
	// on either side means non-interactive; stay safe and just print)
	for _, v := range []any{a.in, a.out} {
		f, ok := v.(*os.File)
		if !ok {
			return false
		}
		fi, err := f.Stat()
		if err != nil || (fi.Mode()&os.ModeCharDevice) == 0 {
			return false
		}
	}
	return os.Getenv("TERM") != ""
}

func (a *app) cmdHome() error {
	a.ensureDefaults()
	bots, _ := LoadBots(a.store.Home)
	groups, _ := LoadGroups(a.store.Home)
	pi, herdr := PiCapability(), HerdrCapability()
	open := a.openInboxCount()
	if a.json {
		a.printJSON(map[string]any{"bots": len(bots), "groups": len(groups),
			"pi_installed": pi.Installed, "herdr_installed": herdr.Installed, "inbox_open": open})
		return nil
	}
	a.printf("🐱 HerdingCats")
	a.printf("%s", pick("你自己的 AI Bot 團隊，已經準備好了。不用管 Bot，直接說你想做什麼。",
		"Your AI Bot team is ready. No Bot management — just say what you want."))
	a.printf("")
	piState := pick("未偵測到（先用 DEMO 模式，不花 token）", "not detected (DEMO mode, no tokens)")
	if pi.Installed {
		piState = pick("已偵測到 ✓", "detected ✓")
	}
	herdrState := pick("未偵測到（選用）", "not detected (optional)")
	if herdr.Installed {
		herdrState = pick("已偵測到 ✓", "detected ✓")
	}
	a.printf("  Pi: %s   Herdr: %s   Bots: %d   %s: %d", piState, herdrState, len(bots), pick("群組", "Groups"), len(groups))
	if open > 0 {
		a.printf("  🔔 %s", pick(fmt.Sprintf("有 %d 件事需要你：herdingcats inbox list", open),
			fmt.Sprintf("%d item(s) need you: herdingcats inbox list", open)))
	} else {
		a.printf("  ✅ %s", pick("目前沒有需要你處理的事", "Nothing needs you right now"))
	}
	a.printf("")
	a.printf("  1. %s", pick("問問題        herdingcats ask \"幫我整理這週重點\"", "Ask a question   herdingcats ask \"summarize my week\""))
	a.printf("  2. %s", pick("寫程式        herdingcats ask \"修這個 bug：...\"（在 Git repo 裡會自動開 worktree）",
		"Write code       herdingcats ask \"fix this bug: ...\" (auto-worktree inside a Git repo)"))
	a.printf("  3. %s", pick("查 Jira／報表  herdingcats ask \"Jira 有哪些逾期工單？\" / \"產生週報\"",
		"Jira & reports   herdingcats ask \"overdue Jira issues?\" / \"weekly report\""))
	a.printf("  4. %s", pick("看進行中       herdingcats health", "See what's running   herdingcats health"))
	a.printf("")
	a.printf("%s", pick("第一次來？跑 herdingcats tour（2 分鐘，不花 token）。依工作一鍵設定：herdingcats preset list",
		"New here? Run herdingcats tour (2 minutes, no tokens). Setup by job: herdingcats preset list"))
	if !a.isTTY() {
		return nil
	}
	fmt.Fprint(a.out, pick("選 1-4，或直接輸入你想做的事（Enter 結束）：", "Pick 1-4, or type what you want (Enter to exit): "))
	sc := bufio.NewScanner(a.in)
	if !sc.Scan() {
		return nil
	}
	line := strings.TrimSpace(sc.Text())
	switch line {
	case "":
		return nil
	case "4":
		return a.cmdHealth(nil)
	case "1", "2", "3":
		fmt.Fprint(a.out, pick("說說你想做什麼：", "What would you like to do? "))
		if sc.Scan() {
			q := strings.TrimSpace(sc.Text())
			if q != "" {
				return a.cmdAsk([]string{q})
			}
		}
		return nil
	default:
		return a.cmdAsk([]string{line})
	}
}

// ---------- ask: auto-routing ----------

type routeRule struct {
	keywords []string
	bot      string
	group    string
	labelZh  string
	labelEn  string
}

var routeRules = []routeRule{
	{[]string{"統籌", "chief of staff", "今天有哪些", "晨報", "早安", "幫我看一下今天"}, "chief-of-staff", "", "統籌 Chief of Staff", "Chief of Staff"},
	{[]string{"incident", "事故", "log 分析", "錯誤原因", "postmortem", "一直失敗", "500 錯誤"}, "incident-doctor", "", "事故醫生", "Incident Doctor"},
	{[]string{"會議記錄", "會議紀錄", "逐字稿", "meeting notes", "待辦追蹤"}, "meeting-assistant", "", "會議助理", "Meeting Assistant"},
	{[]string{"pr review", "pull request", "merge request", "review 這個 pr", "review 這個 mr", "azure repos"}, "pr-reviewer", "", "PR Reviewer", "PR Reviewer"},
	{[]string{"jira", "工單", "ticket", "issue", "sprint", "backlog"}, "jira-pm", "", "Jira 專案經理", "Jira PM"},
	{[]string{"週報", "weekly report", "report", "報表", "彙報"}, "weekly-reporter", "", "週報 Bot", "Weekly Reporter"},
	{[]string{"airflow", "dag", "data pipeline", "etl", "資料管線"}, "airflow-engineer", "", "Airflow 工程師", "Airflow Engineer"},
	{[]string{"ui", "ux", "design", "設計", "介面", "wireframe", "layout"}, "uiux-designer", "", "UI/UX 設計師", "UI/UX Designer"},
	{[]string{"java", "spring", "maven", "gradle"}, "java-engineer", "", "Java 工程師", "Java Engineer"},
	{[]string{"python", "fastapi", "flask", "pytest"}, "python-engineer", "", "Python 工程師", "Python Engineer"},
	{[]string{"frontend", "react", "vue", "css", "前端", "typescript"}, "frontend-engineer", "", "前端工程師", "Frontend Engineer"},
	{[]string{"review", "審查", "code review"}, "code-reviewer", "", "Code Reviewer", "Code Reviewer"},
	{[]string{"test", "測試", "驗證", "qa"}, "verification-engineer", "", "驗證工程師", "Verification Engineer"},
	{[]string{"架構", "architecture", "system design", "api design"}, "architect", "", "架構師", "Architect"},
	{[]string{"排程", "提醒", "schedule", "remind", "automation", "自動化"}, "automation", "", "自動化 Bot", "Automation Bot"},
	{[]string{"code", "bug", "fix", "implement", "程式", "修", "新增功能", "refactor", "function", "api"}, "architect", "engineering-team", "工程團隊", "Engineering Team"},
}

func routeAsk(text string) routeRule {
	lower := strings.ToLower(text)
	for _, r := range routeRules {
		for _, kw := range r.keywords {
			if strings.Contains(lower, strings.ToLower(kw)) {
				return r
			}
		}
	}
	return routeRule{bot: "assistant", labelZh: "通用助理", labelEn: "Assistant"}
}

func looksCodeChanging(text string) bool {
	lower := strings.ToLower(text)
	for _, kw := range []string{"fix", "implement", "add ", "change", "refactor", "修", "新增", "修改", "寫", "bug", "feature", "implement"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func (a *app) cmdAsk(args []string) error {
	pos, flags := parseArgs(args)
	if len(pos) < 1 {
		return usageErr("ask \"<anything>\"")
	}
	a.ensureDefaults()
	question := strings.Join(pos, " ")
	rule := routeAsk(question)
	if flags["chief"] == "true" || (a.store.State.AskDefault == "chief-of-staff" && flags["no-chief"] != "true") {
		rule = routeRule{bot: "chief-of-staff", labelZh: "統籌 Chief of Staff", labelEn: "Chief of Staff"}
		question = a.chiefObjective(question)
	}
	if proj := a.currentProject(); proj != nil && flags["project"] == "" {
		if proj.DefaultGroup != "" {
			if g, gerr := FindGroup(a.store.Home, proj.DefaultGroup); gerr == nil {
				rule = routeRule{bot: g.Coordinator, group: g.ID, labelZh: g.Name + "（專案預設）", labelEn: g.Name}
			}
		} else if proj.DefaultBot != "" {
			rule = routeRule{bot: proj.DefaultBot, labelZh: proj.DefaultBot + "（專案預設）", labelEn: proj.DefaultBot}
		}
	}
	bot, err := FindBot(a.store.Home, rule.bot)
	if err != nil {
		return err
	}
	for _, sk := range a.matchSkills(question) {
		a.printf("🎓 %s", pick(fmt.Sprintf("你有現成技能「%s」可能適用：herdingcats skill run %s", sk.Name, sk.ID),
			fmt.Sprintf("Learned skill %q may fit: herdingcats skill run %s", sk.Name, sk.ID)))
	}
	label := pick(rule.labelZh, rule.labelEn)
	a.printf("🐱 %s", pick(fmt.Sprintf("交給%s（%s），你不用管 Bot。", label, bot.ID),
		fmt.Sprintf("Routing to %s (%s) — no Bot management needed.", label, bot.ID)))
	opts := execOptions{forceDemo: flags["demo"] == "true", source: "ask",
		projectID: flags["project"], useCurrentProject: flags["no-project"] != "true",
		noWorktree:  flags["no-worktree"] == "true",
		evidenceCmd: flags["evidence-cmd"], waiveEvidence: firstNonEmpty(flags["waive-evidence"], flags["no-evidence"]),
		route: firstNonEmpty(flags["route"], "cheap-first")}
	// auto-worktree when inside a git repo and task looks code-changing
	if a.currentProject() == nil {
		if cwd, err := os.Getwd(); err == nil && looksCodeChanging(question) && flags["no-worktree"] != "true" {
			if top, _, verr := ValidateRepo(cwd); verr == nil {
				opts.worktree = true
				opts.repo = top
				a.printf("🌿 %s", pick("偵測到你在 Git repo 裡，我開一個隔離 worktree 來做，不會碰你的工作目錄。",
					"You're in a Git repo, so I'll work in an isolated worktree; your checkout stays untouched."))
			}
		}
	} else if proj := a.currentProject(); proj != nil {
		a.printf("📁 %s", pick(fmt.Sprintf("在專案「%s」工作（%s）", proj.Name, proj.Path),
			fmt.Sprintf("Working in project %s (%s)", proj.Name, proj.Path)))
	}
	sink, stopStream := a.cliStream(flags)
	opts.sink = sink
	if sink == nil {
		a.printf("⏳ %s", pick("工作中…", "Working…"))
	}
	t, runErr := a.executeTaskOpts(bot, question, nil, rule.group, opts)
	stopStream()
	if sink != nil {
		a.printf("")
	}
	if t == nil {
		return runErr
	}
	if a.json {
		a.printJSON(t)
		return runErr
	}
	a.printf("")
	a.printf("✅ %s [%s]", pick("完成", "Done"), t.Status)
	summary := t.Result
	if sink != nil {
		summary = "" // already streamed live
	}
	if lines := strings.Split(summary, "\n"); len(lines) > 12 {
		summary = strings.Join(lines[:12], "\n") + "\n…"
	}
	a.printf("%s", summary)
	switch {
	case t.Status == "WaitingForHuman":
		a.printf("👉 %s", pick("需要你看一下：herdingcats inbox list", "Needs you: herdingcats inbox list"))
	case t.Worktree != "":
		a.printf("👉 %s", pick(fmt.Sprintf("看改了什麼：herdingcats review %s", t.ID),
			fmt.Sprintf("See the changes: herdingcats review %s", t.ID)))
	case runErr != nil:
		a.printf("👉 %s", pick("出錯了，看狀態：herdingcats health", "Something failed; check: herdingcats health"))
	default:
		a.printf("👉 %s", pick("還想做什麼就再 ask 一次，或 herdingcats health 看全貌。",
			"Ask again for more, or herdingcats health for the full picture."))
	}
	if runErr == nil {
		a.reportMentions(a.processResultMentions(bot, t, flags["demo"] == "true"))
	}
	return runErr
}

// ---------- presets by job ----------

type preset struct {
	Name, DescZh, DescEn string
	Bots                 []string
	Group                string
	ScheduleBot          string
	ScheduleCron         string
	SchedulePrompt       string
}

var presets = []preset{
	{"frontend-dev", "前端開發：前端 + UI/UX + review + 驗證", "Frontend dev", []string{"frontend-engineer", "uiux-designer", "code-reviewer", "verification-engineer"}, "design-quality-team", "", "", ""},
	{"java-dev", "Java 後端：Java + 架構 + review + 驗證", "Java backend", []string{"java-engineer", "architect", "code-reviewer", "verification-engineer"}, "java-fullstack-team", "", "", ""},
	{"python-dev", "Python 後端：Python + 架構 + review + 驗證", "Python backend", []string{"python-engineer", "architect", "code-reviewer", "verification-engineer"}, "python-fullstack-team", "", "", ""},
	{"data", "資料工程：Airflow + Python + 架構 + 驗證，含每日巡邏", "Data engineering", []string{"airflow-engineer", "python-engineer", "architect", "verification-engineer"}, "data-engineering-team", "", "", ""},
	{"pm", "專案管理：Jira + 週報 + 自動化 + 助理，週五自動週報", "Project management", []string{"jira-pm", "weekly-reporter", "automation", "assistant"}, "project-management-team", "weekly-reporter", "0 9 * * 5", "Summarize my engineering work this week"},
	{"full-team", "完整工程團隊（17 Bot 全開）", "Full engineering team", []string{"chief-of-staff", "assistant", "architect", "uiux-designer", "frontend-engineer", "python-engineer", "java-engineer", "airflow-engineer", "jira-pm", "weekly-reporter", "code-reviewer", "verification-engineer", "automation", "incident-doctor", "meeting-assistant", "pr-reviewer", "cat-helper"}, "engineering-team", "weekly-reporter", "0 9 * * 5", "Summarize my engineering work this week"},
}

func (a *app) cmdPreset(args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	switch args[0] {
	case "list":
		if a.json {
			a.printJSON(presets)
			return nil
		}
		a.printf("%s", pick("依工作一鍵設定（不用管 Bot）：", "One-command setup by job (no Bot management):"))
		for _, p := range presets {
			a.printf("  %-14s %s  →  herdingcats preset use %s", p.Name, pick(p.DescZh, p.DescEn), p.Name)
		}
		return nil
	case "use":
		if len(args) < 2 {
			return usageErr("preset use <name>")
		}
		var chosen *preset
		for i := range presets {
			if presets[i].Name == args[1] {
				chosen = &presets[i]
			}
		}
		if chosen == nil {
			return fmt.Errorf("preset %q not found — see: herdingcats preset list", args[1])
		}
		a.ensureDefaults()
		for _, id := range chosen.Bots {
			if _, err := FindBot(a.store.Home, id); err != nil {
				return err
			}
			a.trustRecord(id) // supervised default
		}
		if chosen.Group != "" {
			if _, err := FindGroup(a.store.Home, chosen.Group); err != nil {
				return err
			}
		}
		// schedule default (idempotent by name)
		schedNote := ""
		if chosen.ScheduleBot != "" {
			name := chosen.Name + " weekly report"
			exists := false
			for _, s := range a.store.State.Schedules {
				if s.Name == name {
					exists = true
				}
			}
			if !exists {
				c, _ := ParseCron(chosen.ScheduleCron)
				loc, _ := LoadTZ("Asia/Taipei")
				a.store.State.Schedules = append(a.store.State.Schedules, &Schedule{
					ID: a.store.NextID("sched"), Name: name, Cron: chosen.ScheduleCron, Timezone: "Asia/Taipei",
					BotID: chosen.ScheduleBot, Prompt: chosen.SchedulePrompt, Enabled: true,
					NextRun: c.Next(time.Now(), loc), CreatedAt: time.Now()})
				schedNote = pick("，已排週五 09:00 自動週報", ", Friday 09:00 weekly report scheduled")
			}
		}
		_ = os.WriteFile(filepath.Join(a.store.Home, "preset.txt"), []byte(chosen.Name+"\n"), 0o644)
		a.store.Audit("preset.use", chosen.Name)
		a.store.Save()
		a.printf("✅ %s", pick(fmt.Sprintf("已套用 %s：%s%s。巡邏與預算守門已開，信任等級 supervised。",
			chosen.Name, strings.Join(chosen.Bots, ", "), schedNote),
			fmt.Sprintf("Preset %s applied: %s%s. Patrol + budget guardrail on, trust supervised.",
				chosen.Name, strings.Join(chosen.Bots, ", "), schedNote)))
		a.printf("👉 %s", pick("直接開始：herdingcats ask \"你想做的事\"", "Just start: herdingcats ask \"what you want\""))
		return nil
	}
	return usageErr("preset list|use <name>")
}

// ---------- health ----------

func (a *app) cmdHealth(args []string) error {
	a.ensureDefaults()
	a.syncInbox()
	bots, _ := LoadBots(a.store.Home)
	pi, herdr := PiCapability(), HerdrCapability()
	open, failed, waiting, running := 0, 0, 0, 0
	for _, it := range a.store.State.Inbox {
		if it.Status == "open" {
			open++
		}
	}
	for _, t := range a.store.State.Tasks {
		switch t.Status {
		case "Failed":
			failed++
		case "WaitingForHuman", "Paused":
			waiting++
		case "Running", "Queued", "Ready":
			running++
		}
	}
	used, measured := a.todayUsage("")
	presetName := ""
	if data, err := os.ReadFile(filepath.Join(a.store.Home, "preset.txt")); err == nil {
		presetName = strings.TrimSpace(string(data))
	}
	if a.json {
		a.printJSON(map[string]any{"bots": len(bots), "pi": pi.Installed, "herdr": herdr.Installed,
			"ai_source": a.aiSource(), "ai_configured": a.aiConfigured(), "existing_pi_configured": detectPiFiles().Configured,
			"inbox_open": open, "failed": failed, "waiting": waiting, "running": running,
			"patrols": len(a.store.State.Patrols), "today_tokens": used, "measured_tasks": measured, "preset": presetName})
		return nil
	}
	if open == 0 && failed == 0 {
		a.printf("✅ %s", pick("一切正常，不用你操心。", "All good — nothing needs you."))
	} else {
		a.printf("🔔 %s", pick(fmt.Sprintf("需要你：%d 件（herdingcats inbox list）", open),
			fmt.Sprintf("Needs you: %d item(s) (herdingcats inbox list)", open)))
	}
	switch a.aiSource() {
	case "existing-pi":
		a.printf("  AI 連線：沿用現有的 Pi 設定 ✓")
	case "litellm":
		a.printf("  AI 連線：公司 LiteLLM ✓")
	default:
		if detectPiFiles().Configured {
			a.printf("  AI 連線：尚未選擇 — 這台已有 Pi 設定，herdingcats setup 一鍵沿用")
		} else {
			a.printf("  AI 連線：尚未設定 — herdingcats setup")
		}
	}
	a.printf("  Bots: %d%s  Pi: %s  Herdr: %s", len(bots),
		map[bool]string{true: " (preset: " + presetName + ")", false: ""}[presetName != ""],
		checkMark(pi.Installed), checkMark(herdr.Installed))
	a.printf("  %s: %d  %s: %d  %s: %d  %s: %d",
		pick("進行中", "Running"), running, pick("等你", "Waiting"), waiting,
		pick("失敗", "Failed"), failed, pick("巡邏", "Patrols"), len(a.store.State.Patrols))
	if measured > 0 {
		a.printf("  %s: %d tokens", pick("今日用量", "Today"), used)
	} else {
		a.printf("  %s", pick("今日用量：尚無量測（不編造數字）", "Today: no measured usage yet (never fabricated)"))
	}
	return nil
}
func checkMark(b bool) string {
	if b {
		return "✓"
	}
	return "—"
}

// ---------- share / import-pack ----------

func isSecretFile(name string) bool {
	l := strings.ToLower(name)
	return strings.Contains(l, "credential") || strings.Contains(l, "secret") ||
		strings.HasSuffix(l, ".env") || strings.Contains(l, "password") || strings.Contains(l, "token")
}

func (a *app) cmdShare(args []string) error {
	pos, _ := parseArgs(args)
	dest := "herdingcats-team-pack.zip"
	if len(pos) > 0 {
		dest = pos[0]
	}
	// Sanitized allowlist pipeline: every Bot/group is rendered through
	// the share sanitizer into a staging tree; raw folders (memory,
	// credentials, scripts, state) are never copied.
	staging, err := os.MkdirTemp("", "herdingcats-share-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	type packFile struct{ rel, src string }
	var files []packFile
	var allRedactions []Redaction
	bots, _ := LoadBots(a.store.Home)
	for _, b := range bots {
		dir := filepath.Join(staging, "bots", b.ID)
		reds, err := a.writeSanitizedBotDir(b.ID, dir)
		if err != nil {
			return err
		}
		allRedactions = append(allRedactions, reds...)
		for _, name := range botAllowlistFiles {
			src := filepath.Join(dir, name)
			if _, err := os.Stat(src); err == nil {
				files = append(files, packFile{"bots/" + b.ID + "/" + name, src})
			}
		}
	}
	groups, _ := LoadGroups(a.store.Home)
	for _, g := range groups {
		reds, err := a.writeSanitizedGroupFile(g.ID, staging)
		if err != nil {
			return err
		}
		allRedactions = append(allRedactions, reds...)
		files = append(files, packFile{"groups/" + g.ID + ".yaml",
			filepath.Join(staging, "groups", g.ID+".yaml")})
	}
	if data, err := os.ReadFile(filepath.Join(a.store.Home, "preset.txt")); err == nil {
		clean := a.shareSanitizer().clean("preset", string(data))
		src := filepath.Join(staging, "preset.txt")
		if err := os.WriteFile(src, []byte(clean), 0o600); err == nil {
			files = append(files, packFile{"preset.txt", src})
		}
	}
	printRedactions(a, allRedactions)
	manifest, _ := json.MarshalIndent(map[string]any{
		"name": "herdingcats-team-pack", "version": Version, "files": len(files),
		"note": "Sanitized allowlist only (bot.yaml/SOUL/AGENTS/examples + groups). No credentials, no memory, no task history.",
	}, "", "  ")
	readme := "# HerdingCats team pack\n\nColleague: install HerdingCats, then run ONE command:\n\n" +
		"    herdingcats import-pack <this-pack>\n    herdingcats\n\n" +
		"That's it — no Bot management needed. Try: herdingcats ask \"hello\"\n"
	if strings.HasSuffix(dest, ".zip") {
		f, err := os.Create(dest)
		if err != nil {
			return err
		}
		zw := zip.NewWriter(f)
		for _, pf := range files {
			data, err := os.ReadFile(pf.src)
			if err != nil {
				continue
			}
			w, _ := zw.Create(pf.rel)
			w.Write(data)
		}
		w, _ := zw.Create("manifest.json")
		w.Write(manifest)
		w, _ = zw.Create("README.md")
		w.Write([]byte(readme))
		zw.Close()
		f.Close()
	} else {
		for _, pf := range files {
			data, err := os.ReadFile(pf.src)
			if err != nil {
				continue
			}
			target, cerr := containedJoin(dest, filepath.FromSlash(pf.rel))
			if cerr != nil {
				return cerr
			}
			os.MkdirAll(filepath.Dir(target), 0o700)
			os.WriteFile(target, data, 0o600)
		}
		os.MkdirAll(dest, 0o700)
		os.WriteFile(filepath.Join(dest, "manifest.json"), manifest, 0o600)
		os.WriteFile(filepath.Join(dest, "README.md"), []byte(readme), 0o600)
	}
	a.store.Audit("share", dest)
	a.printf("📦 %s", pick(fmt.Sprintf("團隊包已匯出：%s（%d 個檔案，sanitized allowlist，不含憑證／記憶／任務歷史）", dest, len(files)),
		fmt.Sprintf("Team pack exported: %s (%d files, sanitized allowlist, no credentials/memory/history)", dest, len(files))))
	a.printf("%s", pick("同事只要跑一句：", "Colleagues run one command:"))
	a.printf("    herdingcats import-pack %s", dest)
	return nil
}

func (a *app) cmdImportPack(args []string) error {
	pos, _ := parseArgs(args)
	if len(pos) < 1 {
		return usageErr("import-pack <path-to-pack.zip|folder>")
	}
	a.ensureDefaults()
	imported, skipped := 0, 0
	handle := func(rel string, data []byte) {
		rel = filepath.ToSlash(rel)
		// Strict allowlist: bots/<valid-id>/<definition file>,
		// groups/<valid-id>.yaml, preset.txt. Memory/credentials/
		// scripts/state in a pack are skipped, never imported.
		parts := strings.Split(rel, "/")
		allowed := false
		switch {
		case rel == "preset.txt":
			allowed = true
		case len(parts) == 3 && parts[0] == "bots" && ValidID(parts[1]):
			for _, name := range botAllowlistFiles {
				if parts[2] == name {
					allowed = true
				}
			}
		case len(parts) == 2 && parts[0] == "groups" &&
			strings.HasSuffix(parts[1], ".yaml") &&
			ValidID(strings.TrimSuffix(parts[1], ".yaml")):
			allowed = true
			if _, err := ParseGroupYAML(data); err != nil {
				skipped++
				return
			}
		}
		if !allowed || isSecretFile(filepath.Base(rel)) {
			skipped++
			return
		}
		// validate bot definitions before accepting (credential rejection inside)
		if strings.HasSuffix(rel, "bot.yaml") {
			if _, err := ParseBotYAML(data, ""); err != nil {
				skipped++
				a.printf("⚠️  %s", pick(fmt.Sprintf("跳過不合法的 Bot 定義 %s：%v", rel, err),
					fmt.Sprintf("Skipped invalid Bot definition %s: %v", rel, err)))
				return
			}
		}
		target, cerr := containedJoin(a.store.Home, filepath.FromSlash(rel))
		if cerr != nil {
			skipped++
			return
		}
		if _, err := os.Stat(target); err == nil && rel != "preset.txt" {
			skipped++ // preserve local customization
			return
		}
		os.MkdirAll(filepath.Dir(target), 0o700)
		if os.WriteFile(target, data, 0o600) == nil {
			imported++
		}
	}
	src := pos[0]
	if strings.HasSuffix(src, ".zip") {
		r, err := zip.OpenReader(src)
		if err != nil {
			return fmt.Errorf("cannot open pack %q: %w — check the path your colleague sent", src, err)
		}
		defer r.Close()
		if len(r.File) > maxZipFiles {
			return fmt.Errorf("zip 檔案太多（上限 %d）", maxZipFiles)
		}
		remaining := int64(maxZipTotalBytes)
		for _, f := range r.File {
			if f.FileInfo().IsDir() {
				continue
			}
			if f.Mode()&os.ModeSymlink != 0 || strings.Contains(f.Name, "..") {
				skipped++
				continue
			}
			rc, err := f.Open()
			if err != nil {
				continue
			}
			data, rerr := readZipEntryLimited(rc, &remaining)
			rc.Close()
			if rerr != nil {
				return rerr
			}
			handle(f.Name, data)
		}
	} else {
		info, err := os.Stat(src)
		if err != nil || !info.IsDir() {
			return fmt.Errorf("pack %q not found — check the path your colleague sent", src)
		}
		filepath.Walk(src, func(path string, fi os.FileInfo, err error) error {
			if err != nil || fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
				return nil
			}
			if fi.Size() > maxZipFileBytes {
				skipped++
				return nil
			}
			rel, _ := filepath.Rel(src, path)
			data, rerr := os.ReadFile(path)
			if rerr == nil {
				handle(rel, data)
			}
			return nil
		})
	}
	a.store.Audit("import-pack", fmt.Sprintf("%s imported=%d skipped=%d", src, imported, skipped))
	a.store.Save()
	bots, _ := LoadBots(a.store.Home)
	a.printf("✅ %s", pick(fmt.Sprintf("匯入完成：%d 個檔案（跳過 %d 個既有／不合法），現在有 %d 個 Bot。",
		imported, skipped, len(bots)),
		fmt.Sprintf("Imported %d files (skipped %d existing/invalid); you now have %d Bots.", imported, skipped, len(bots))))
	a.printf("👉 %s", pick("直接開始：herdingcats ask \"你好，介紹一下你自己\"", "Just start: herdingcats ask \"hello, introduce yourself\""))
	return nil
}

// ---------- tour ----------

func (a *app) cmdTour(args []string) error {
	a.ensureDefaults()
	zh := isZh()
	step := func(n int, zhText, enText string) {
		a.printf("\n%d. %s", n, pick(zhText, enText))
	}
	a.printf("🐱 %s", pick("HerdingCats 2 分鐘導覽（DEMO，不花 token）", "HerdingCats 2-minute tour (DEMO, no tokens)"))
	_ = zh
	step(1, "你不用選 Bot。直接問，系統自動派給對的 Bot：", "You never pick a Bot. Just ask; routing is automatic:")
	a.printf("   herdingcats ask \"Jira 有哪些逾期工單？\"  → jira-pm")
	a.printf("   herdingcats ask \"修這個 bug\"            → 工程團隊 + worktree")
	step(2, "現在真的跑一次給你看（DEMO）：", "Live demo run:")
	if err := a.cmdAsk([]string{"--demo", pick("幫我整理今天的重點", "summarize my day")}); err != nil {
		a.printf("   (%v)", err)
	}
	step(3, "需要你決定的事會集中在 inbox，不會一直吵你：herdingcats inbox list",
		"Decisions collect in one inbox instead of interrupting you: herdingcats inbox list")
	step(4, "依工作一鍵設定：herdingcats preset list（frontend-dev / java-dev / data / pm…）",
		"Setup by job in one command: herdingcats preset list (frontend-dev / java-dev / data / pm…)")
	step(5, "分享給同事：herdingcats share，同事跑 herdingcats import-pack <pack> 就好。",
		"Share with colleagues: herdingcats share; they run herdingcats import-pack <pack>.")
	a.printf("\n✅ %s", pick("導覽結束。開始吧：herdingcats ask \"你想做的事\"",
		"Tour done. Start: herdingcats ask \"what you want\""))
	return nil
}

// ---------- quickstart (colleague 3 steps) ----------

func (a *app) cmdQuickstart(args []string) error {
	_, flags := parseArgs(args)
	a.ensureDefaults()
	a.printf("🐱 %s", pick("HerdingCats 快速上手（開箱即用）", "HerdingCats quick start (out of the box)"))
	a.printf("1️⃣ %s", pick("雙擊 start.bat（Windows）或 HerdingCats.desktop（Linux），或桌面「HerdingCats 貓咪團隊」；macOS 執行 sh start.sh",
		"Double-click start.bat (Windows) or HerdingCats.desktop (Linux), or the desktop shortcut; macOS: sh start.sh"))
	a.printf("2️⃣ %s", pick("瀏覽器會打開貓咪團隊介面：先點你的工作（前端/Java/Python/資料/PM/全團隊）",
		"The browser opens the Bot team UI: pick your job preset first"))
	a.printf("3️⃣ %s", pick("點一個範例，或用中文打你想請 Bot 幫忙的事，按送出。需要你核准時點按鈕就好。",
		"Click an example or type what you want, then send. Approve with one click when asked."))
	a.printf("💡 %s", pick("不用管理 Bot：巡邏、預算、重試、記憶都自動。注音選字按 Enter 不會誤送。",
		"No Bot management: patrol, budget, retry, memory are automatic."))
	if flags["no-open"] == "true" {
		a.printf("👉 %s", pick("準備好時打 herdingcats open 就會開介面。", "Run herdingcats open when ready."))
		return nil
	}
	return a.cmdOpen(nil)
}

// chiefObjective wraps a request for the Chief of Staff: delegation
// instructions plus a live needs-you / briefing snapshot so morning
// aggregation works without the user gathering anything.
func (a *app) chiefObjective(question string) string {
	var b strings.Builder
	b.WriteString("你是統籌 Chief of Staff。使用者只跟你說話，你負責分派給專家 Bot（用 @bot-id 提及交棒）、追蹤、彙整成一份清楚的回報。簡單問題直接回答；專門工作委派並說明交給誰。結尾固定三段：已完成 / 需要你決定 / 下一步。\n\n")
	b.WriteString("## 使用者需求\n\n" + question + "\n")
	// Live snapshot: needs-you + suggestions + running work.
	var needs []string
	for _, it := range a.store.State.Inbox {
		if it.Status == "open" {
			needs = append(needs, "- ["+it.BotID+"] "+it.Title)
		}
	}
	var sugg []string
	for _, s := range a.store.State.Suggestions {
		if s.Status == "open" {
			sugg = append(sugg, "- "+s.Title+"（建議交給 "+s.BotID+"）")
		}
	}
	running := 0
	for _, t := range a.store.State.Tasks {
		if t.Status == "Running" || t.Status == "Queued" {
			running++
		}
	}
	if len(needs) > 0 || len(sugg) > 0 || running > 0 {
		b.WriteString("\n## 目前團隊狀態（系統即時彙整）\n")
		if len(needs) > 0 {
			b.WriteString(fmt.Sprintf("\n### 🔔 需要使用者決定（%d 件）\n%s\n", len(needs), strings.Join(capLines(needs, 10), "\n")))
		}
		if len(sugg) > 0 {
			b.WriteString(fmt.Sprintf("\n### 🌅 今日建議（%d 件，尚未核准）\n%s\n", len(sugg), strings.Join(capLines(sugg, 10), "\n")))
		}
		if running > 0 {
			b.WriteString(fmt.Sprintf("\n### ▶️ 進行中任務：%d 件\n", running))
		}
	}
	return b.String()
}

func capLines(in []string, n int) []string {
	if len(in) <= n {
		return in
	}
	return append(append([]string{}, in[:n]...), fmt.Sprintf("…還有 %d 件", len(in)-n))
}
