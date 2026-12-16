package core

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

type app struct {
	store *Store
	in    io.Reader
	out   io.Writer
	errw  io.Writer
	json  bool
	// mu guards store state when async jobs run beside web requests.
	// Runtime execution itself runs unlocked; only store segments lock.
	mu           reentrantMutex
	jobMu        sync.Mutex
	jobRTs       map[string]*jobRuntime
	trigMu       sync.Mutex
	trig         *triggerEngine
	teamMu       sync.Mutex
	teamRTs      map[string]*teamRuntime
	meetingMu    sync.Mutex
	meetingRTs   map[string]*meetingRuntime
	bg           bgState // tracked background goroutines (background.go)
	mcpMu        sync.Mutex
	mcp          *mcpManager // MCP server pool (mcp.go)
	ctxMu        sync.Mutex
	ctxCacheInst *contextCache // context assembly cache (speed.go)
}

// refreshExternal merges external state.json changes (another CLI
// process) into memory. Long-running web/watch call it per
// request/tick; short commands load fresh under the command lock.
// Errors are logged to errw but never fatal: in-memory state stays.
func (a *app) refreshExternal() {
	a.mu.Lock()
	_, err := a.store.Refresh()
	a.configuredPiPath()
	setLastPiRPCError(a.store.State.LastPiRPCError, a.store.State.LastPiRPCErrorAt)
	a.mu.Unlock()
	if err != nil && a.errw != nil {
		fmt.Fprintln(a.errw, "注意：讀取外部狀態變更失敗，保留目前狀態：", err)
	}
}

var boolFlags = map[string]bool{
	"json": true, "yes": true, "force-external": true, "demo": true,
	"once": true, "help": true, "h": true, "no-session": true,
	"worktree": true, "commit-message": true, "force": true,
	"no-open": true, "no-browser": true, "lan": true, "test-only": true,
	"insecure": true, "online": true, "use-existing-pi": true,
	"use-pi-default": true, "refresh": true,
	"code": true, "all-custom": true, "create": true, "update": true, "stream": true, "no-stream": true,
	"no-worktree": true, "no-project": true, "enable": true, "current": true, "pin": true, "include-memory": true,
	"suffix": true, "automation": true, "plan": true, "async": true, "confirm-budget": true, "temporary": true, "run": true,
	"chief": true, "no-chief": true, "verify": true, "no-secret": true, "no-unauthorized-write": true, "csv": true, "apply-routing": true, "allow-chat": true, "with-data": true,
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
  init                     Initialize ~/.herdingcats and install 17 Bots + 6 Groups
  setup                    AI 連線精靈：沿用現有 Pi 設定，或設定公司 LiteLLM
  setup --use-existing-pi [--provider X --model Y] | setup show | setup remove --yes
  setup pi-path [<path>|clear]     指定 Pi 路徑（不在 PATH 時；或設 HERDINGCATS_PI_PATH）
  setup transport [preset]         顯示偵測到的 transport（內建 ACP bridge/Pi RPC）或切換 preset
  acp-serve [--bot <id>]           以 ACP server 身分包 Pi RPC（stdio，供外部 ACP client）
  doctor                   Check Git, Herdr, Pi capabilities (never fakes success)
  version                  Print version
  home                     首頁四區：需要你決定/進行中/等待中/已規劃（--json 亦可）
  status                   同 home 四區 + Bots/任務摘要

Bots:
  bot new ["用中文描述工作"] [--yes] [--suffix] [--automation]  建立 Bot 精靈（訪談+預覽）
  bot list|show <id>|create|clone <src> <dst>|validate <id|path>
  bot export <id> <dest.zip|dir>|import <path>|remove <id> --yes
  bot share <id>[,<id>...] [--out file] [--code] [--author "name"] [--yes]
  bot share --all-custom|--group <group-id>   Sanitized share file/code (preview + redaction report)
  bot import <file.herdingcats-bot.json|HC-BOT-1:...> [--create|--update]
  bot restore-backup <id>                     Roll back last import update
  bot memory list|add|forget|undo <bot>       Bot 記憶（看得見、改得動、可還原）
  bot memory candidates|approve <id>|reject <id>  待確認記憶
  bot soul <id> [--set "..."]                 Bot 個性與職責
  bot feedback <bot> <task> up|down ["糾正"]  回饋讓 Bot 學起來
  morning                                     🌅 晨報：昨日/夜間成果、需要你、排程結果、今日建議一頁看完
  offwork start|add "<任務>" [--bot X]|status|end  🌙 下班交接：夜間佇列，Bot 繼續跑（電腦需開著）
  quick ["一句話"]                              ⚡ 快速派工（全域熱鍵/桌面快速鍵指向這個指令）
  hotkey [show|set ctrl+shift+h|off]         ⌨️ 全域熱鍵設定（Windows 自動註冊；Linux/macOS 照說明綁）
  weekly                                      🏆 Bot 成長週報（學會什麼/用了幾次/估省時間）
  wall [list|add|import <id> [--yes] [--allow-private-host <host>]|rate <id> 1-5]   🧱 私有分享牆（同事 Bot/技能/空間，評分只存本機）
  tray                                        🐱 小工具狀態（需要你件數/快速派工視窗）
  autostart on|off|status                     開機自動啟動 HerdingCats
  look | briefing                             今日建議（主動巡視，只看不動）
  look approve|dismiss|snooze <id>            就這樣做/忽略/稍後
  skill list|show|teach <task>|mine <task...>|suggest|run <id>|share <id>  從對話萃取技能
  context show|compact|rotate|handoff <bot>   對話記憶儀表/整理/開新段落/交接摘要
  chat <bot> "..." --temporary                暫時對話（不寫入記憶）
  goal new "<成果>" [--bot X] [--group Y] [--budget-tokens N] [--time-limit 分鐘] [--run]
  goal list|show|run|pause|resume|cancel|confirm|report <id>  目標模式（驗收+證據）
  artifact list|show <id>|diff <id> [v1 v2]|restore <id> <v>  成果庫（版本化成果）
  artifact handoff <id> <bot> ["指示"]        交給另一位 Bot 審查/改進，產出新版
  deliverable create --kind report|slides|sheet --title "..." [--input file.json|file.md] [--format pptx|xlsx|html|md|csv] [--out path]
  deliverable export <artifact-id> --format pptx|xlsx|html|md|csv [--out path]  成果匯出成簡報/試算表/報告檔
  deliverable templates                      交付物結構化輸入範本（JSON）
  bot eval add|list|run|history <bot>         Bot 評測（測試案例+回歸警告）
  cost [--quota tokens] [--rate model=usd] [--cheap model] [--csv]  成本中心
  speed [--json]           ⚡ 速度儀表：各模型首字/總時 p50/p95（實測，無樣本顯示無資料）
  cost budget set --per-task <tokens> --per-day <tokens> [--group <id>]|show  預算護欄
  gallery list [--kind layout|mod|theme|space]|install <id>|uninstall <id>  內建離線 Gallery（不用連外網）
  space list|create "幫我做一個 sprint 看板" [--bot <id>]|template <id>|show <id>  Bot 空間（互動小 app）
  space data <id>|update-data <id> --table t --rows-json '[...]'|export <id> [--with-data]|restore <id> <v>|delete <id>|from-artifact <id>
  gallery import <資料夾|.zip|.json|私有GitLab/Azure網址> [--yes] [--allow-private-host <host>]  審查後安裝 pack（私有主機需 --yes 確認＋allowlist）
  gallery export <mod|layout|theme|space> <name> [--yes]  匯出 pack JSON（疑似機密先擋，--yes 確認）（commit 到私有 Git 分享）
  mod list|check [name]|enable|disable|remove <name>  沙箱 mod 面板（權限橋，不能連網/讀檔）
  mod install <資料夾|.zip|.json|私有網址> [--yes] [--allow-private-host <host>]
  mcp list|add <name> --command <cmd>|--url <url>|remove|enable|disable <name>
  mcp test <name>|tools [server] (--bot <id>|--human)|call <server> <tool> (--bot <id>|--human) [--args-json '{...}'] [--approved <id>]  MCP 工具池（省略 bot 不等於人類）
  ask --chief "<anything>"                    交給統籌 Chief of Staff 分派
  group share <id> [--out file] [--code] [--yes] | group restore-backup <id>
  chat <bot> [message] [--stream]  Direct conversation, replies stream live on a tty
  run <bot> "<task>" [--stream]    Run one task headlessly (live deltas with --stream)
  run <bot> --worktree --repo <path> "<task>"   Run in an isolated Git worktree

Groups & collaboration:
  group list|show <id>|create|chat <id> "<message>"
  team run "<goal>" --group <id> [--bots a,b] [--parallel N] [--budget tokens] [--plan|--async]
  team board <run>|list|pause|resume [--confirm-budget]|cancel <run>
  team say <run> "@bot 指示" | team reassign <run> <task> <bot>   共享任務板平行協作
  meeting start "<議題>" [--bots a,b,c] [--chair chief-of-staff] [--agenda "a;b"] [--max-rounds N] [--budget tokens] [--time-limit 秒] [--async]
  meeting list|show <id>|watch <id>          Bot 自主會議：提案→批判→修訂→投票→決策→行動任務
  meeting propose "<議題>" [--by <bot>] [--bots a,b]   Bot 提議開會（進「需要你」核准後才開始）
  meeting interject <id> "<話>" | stop <id> | veto <id>   插話／停止／否決決策行動
  delegate --from <bot> --to <bot> --task <parent-id> "<objective>"
  message list|send --from <bot> --to <bot> "<body>"

Tasks & workers:
  task list|show <id>|cancel <id>|retry <id>|fork <id>|logs <id>
  task evidence <id> --note "..."|--file <path>  補任務證據（證據門）
  worker list
  worktree list|show <task-id>|cleanup <task-id> --yes [--force]
  review <task-id> [--note "path:line comment"]... [--commit-message]
  inbox list|show <id>|approve <id>|reject <id>|answer <id> "<text>"
  trust show <bot>|approve <task-id>|reject <task-id>|revoke <bot>
  patrol create --name <n> --cron "<expr>" --check <type> [--bot <id>]
  patrol list|run <name>|history           Silent unless anomaly
  run flags: --evidence-cmd "<cmd>" --waive-evidence "<reason>" --route cheap-first

Easy mode (no Bot management needed):
  herdingcats                              Friendly home screen (auto-init)
  ask "<anything>" [--stream]              Auto-route to the right Bot/Group
  preset list|use <name>                   One-command setup by job
  onboarding demo                          30 秒第一個成果（DEMO，不用設定）
  onboarding packs|preview <id>            職務範本包 PM/工程師/QA/主管預覽
  onboarding apply <id>|undo               一鍵套用職務範本包／復原
  onboarding weekly-dashboard [--no|refresh]  Pi session log 每週週報 dashboard（近四週）
  health                                   One-screen plain-language status
  share [dest] | import-pack <path>        Team pack for colleagues
  quickstart [--no-open]                   Colleague 3-step start (opens web UI)
  open [--no-browser] [--lan]              Local web UI (browser, zh-TW, loopback+token)
  project add <path> [--name X]            綁定專案資料夾（Bot 自動在那工作）
  project list|use <name>|remove <name>|pin <name>|note <name> "<筆記>"
  project default [--bot X] [--group Y] [--model Z]   專案預設 Bot/Group/模型
  trigger add --name X --type file|schedule|jira|git|webhook --bot Y --prompt "..."
  trigger list|enable <id>|disable <id>|test <id>|history|remove <id>
  watch [--once] [--interval 2]            跑觸發器監看（檔案/Jira/Git/排程）

Automation & memory:
  schedule create --cron "0 9 * * 5" --bot <id> --prompt "..." [--tz Asia/Taipei]
  schedule list|pause <id>|resume <id>|run <id>|history
  automation list                  統一自動化（觸發器/排程/巡邏/今日建議）
  memory add|search <query>|list|export
  memory-structured list|add <category> "<fact>"|delete <id>  結構化脈絡記憶（偏好/專案/人物/決策，只存本機）
  proactive show|on|off|scan          主動跟進（opt-in＋安靜時段）：完成通知/後續建議/卡住提醒
  report weekly [--days 7] [--lang zh-TW|en]
  herdr doctor|status      pi doctor | pi models [--refresh]
  config show

Environment: HERDINGCATS_HOME (default ~/.herdingcats), HERDINGCATS_PI_PATH=<pi path or dir>,
HERDINGCATS_PI_POOL=0 disables the Pi prewarm pool (default 1 idle process),
HERDINGCATS_DEMO=1 forces demo runtime,
HERDINGCATS_BELL=1 rings the terminal bell on new inbox items.
HERDINGCATS_DEMO_TOKENS=<n> simulates labeled demo token usage for budget tests. @<bot-id> mentions in
group chat, messages, and Bot replies hand off a delegated task to that Bot.
Exit codes: 0 ok, 1 error, 2 usage error.
`

// commandLockClass decides cross-process locking for a CLI invocation:
//   - read-only commands take no lock (atomic rename makes reads safe,
//     and `status` must work while the web UI is running);
//   - long-running commands lock only for load, then release — Save's
//     short lock + external-change merge prevents lost updates without
//     blocking other CLI commands for the process lifetime;
//   - every other (write) command holds the lock for its whole run and
//     fails clearly if another writer holds it past the wait budget.
func commandLockClass(args []string) (readOnly, longRunning bool) {
	if len(args) == 0 {
		// Bare invocation: home screen, or web UI on Windows double-click.
		return runtime.GOOS != "windows", runtime.GOOS == "windows"
	}
	switch args[0] {
	case "version", "status", "home", "health", "speed":
		return true, false
	case "config":
		return len(args) < 2 || args[1] == "show", false
	case "open", "watch", "quickstart":
		return false, true
	}
	return false, false
}

// isHelpArg reports a help request in subcommand position:
// `<cmd> --help|-h|help`, plus `<group> <sub> --help|-h` for
// container commands. Intercepted before lock/store/dispatch so
// e.g. `open --help` never starts a server.
func isHelpArg(args []string) bool {
	if len(args) < 2 {
		return false
	}
	if args[1] == "--help" || args[1] == "-h" || args[1] == "help" {
		return true
	}
	if len(args) >= 3 && (args[2] == "--help" || args[2] == "-h") {
		switch args[0] {
		case "bot", "group", "team", "meeting", "task", "inbox", "trust",
			"patrol", "preset", "onboarding", "gallery", "space", "mod",
			"mcp", "goal", "artifact", "deliverable", "skill", "context", "project",
			"trigger", "schedule", "memory", "report", "herdr", "pi",
			"config", "wall", "cost", "worker", "worktree", "message",
			"automation", "offwork", "hotkey", "autostart":
			return true
		}
	}
	return false
}

func Main(args []string, in io.Reader, out, errw io.Writer) int {
	if len(args) > 0 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(out, usageText)
		return 0
	}
	if isHelpArg(args) {
		fmt.Fprint(out, usageText)
		return 0
	}
	if len(args) > 0 {
		if hint, removed := removedCommandHint(args[0]); removed {
			fmt.Fprintln(errw, "usage error:", hint)
			return 2
		}
	}
	readOnly, longRunning := commandLockClass(args)
	// Lock BEFORE OpenStore so the load itself is inside the critical
	// section (previously two writers could load the same state, then
	// serialize only their saves and still lose each other's updates).
	var cmdLock *fileLock
	if !readOnly {
		l, err := acquireFileLock(HomeDir(), lockWaitBudget())
		if err != nil {
			fmt.Fprintln(errw, "error:", err)
			return 1
		}
		cmdLock = l
	}
	store, err := OpenStore()
	if err != nil {
		if cmdLock != nil {
			cmdLock.release()
		}
		fmt.Fprintln(errw, "error:", friendlyError(err))
		return 1
	}
	if cmdLock != nil {
		store.AttachLock(cmdLock)
		defer store.Unlock()
	}
	if store.Recovered() {
		fmt.Fprintln(errw, "注意：state.json 損壞或遺失，已從 state.json.bak 復原上次的狀態。")
	}
	// First-run: install built-in templates if missing (preserves customization).
	if _, _, err := InstallTemplates(store.Home); err != nil {
		fmt.Fprintln(errw, "error: installing templates:", err)
		return 1
	}
	a := &app{store: store, in: in, out: out, errw: errw}
	a.configuredPiPath()
	setLastPiRPCError(store.State.LastPiRPCError, store.State.LastPiRPCErrorAt)
	a.ensureLayoutFiles() // built-in layouts + agent guide, never overwrites edits
	if longRunning {
		// Web/watch run indefinitely: holding the lock would
		// block every other CLI write. Save's short lock + merge and
		// Refresh() keep state consistent from here on.
		store.ReleaseCommandLock()
	}
	if len(args) == 0 {
		// Double-click friendly: on Windows, bare exe opens the web UI.
		if runtime.GOOS == "windows" && os.Getenv("HERDINGCATS_NO_BROWSER") != "1" {
			if err := a.cmdOpen(nil); err != nil {
				fmt.Fprintln(errw, "error:", friendlyError(err))
				return 1
			}
			return 0
		}
		if err := a.cmdHome(); err != nil {
			fmt.Fprintln(errw, "error:", err)
			return 1
		}
		return 0
	}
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
	if hint, removed := removedCommandHint(cmd); removed {
		return usageErr("%s", hint)
	}
	switch cmd {
	case "quick":
		return a.cmdQuick(args)
	case "hotkey":
		return a.cmdHotkey(args)
	case "weekly":
		return a.cmdWeekly(args)
	case "wall":
		return a.cmdWall(args)
	case "morning":
		return a.cmdMorning(args)
	case "offwork":
		return a.cmdOffWork(args)
	case "tray":
		return a.cmdTray(args)
	case "autostart":
		return a.cmdAutostart(args)
	case "automation":
		return a.cmdAutomation(args)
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
		return a.cmdDoctor(args)
	case "setup":
		return a.cmdSetup(args)
	case "acp-serve":
		return a.cmdACPServe(args)
	case "status":
		return a.cmdStatus()
	case "bot":
		return a.cmdBot(args)
	case "group":
		return a.cmdGroup(args)
	case "team":
		return a.cmdTeam(args)
	case "meeting":
		return a.cmdMeeting(args)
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
	case "worktree":
		return a.cmdWorktree(args)
	case "review":
		return a.cmdReview(args)
	case "inbox":
		return a.cmdInbox(args)
	case "trust":
		return a.cmdTrust(args)
	case "patrol":
		return a.cmdPatrol(args)
	case "ask":
		return a.cmdAsk(args)
	case "preset":
		return a.cmdPreset(args)
	case "onboarding":
		return a.cmdOnboarding(args)
	case "health":
		return a.cmdHealth(args)
	case "project":
		return a.cmdProject(args)
	case "trigger":
		return a.cmdTrigger(args)
	case "watch":
		return a.cmdWatch(args)
	case "look", "briefing":
		return a.cmdLook(args)
	case "skill":
		return a.cmdSkill(args)
	case "share":
		return a.cmdShare(args)
	case "import-pack":
		return a.cmdImportPack(args)
	case "quickstart":
		return a.cmdQuickstart(args)
	case "home":
		return a.cmdHomeDashboard()
	case "open":
		return a.cmdOpen(args)
	case "schedule":
		return a.cmdSchedule(args)
	case "memory-structured":
		return a.cmdStructuredMemory(args)
	case "proactive":
		return a.cmdProactive(args)
	case "memory":
		return a.cmdMemory(args)
	case "config":
		return a.cmdConfig(args)
	case "report":
		return a.cmdReport(args)
	case "herdr":
		return a.cmdHerdr(args)
	case "pi":
		return a.cmdPi(args)
	case "goal":
		return a.cmdGoal(args)
	case "artifact":
		return a.cmdArtifact(args)
	case "deliverable":
		return a.cmdDeliverable(args)
	case "cost":
		return a.cmdCost(args)
	case "speed":
		return a.cmdSpeed(args)
	case "context":
		return a.cmdContext(args)
	case "mod":
		return a.cmdMod(args)
	case "gallery":
		return a.cmdGallery(args)
	case "space":
		return a.cmdSpace(args)
	case "mcp":
		return a.cmdMCP(args)
	}
	return usageErr("unknown command %q（herdingcats help 看指令清單；舊指令已移除者會顯示遷移路徑）", cmd)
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
			"workers":   len(a.store.State.Workers),
			"schedules": len(a.store.State.Schedules), "messages": len(a.store.State.Messages),
			"inbox_open": a.openInboxCount(),
			"dashboard":  a.buildHome()})
		return nil
	}
	a.printf("Home: %s", a.store.Home)
	a.printf("Bots: %d  Groups: %d  Schedules: %d", len(bots), len(groups), len(a.store.State.Schedules))
	a.printf("Tasks: %d %v  Workers: %d  Messages: %d", len(a.store.State.Tasks), byStatus, len(a.store.State.Workers), len(a.store.State.Messages))
	if n := a.openInboxCount(); n > 0 {
		a.printf("Inbox: %d item(s) need you — herdingcats inbox list", n)
	}
	a.printHomeZones(a.buildHome())
	return nil
}

// execOptions controls one task execution (worktree/source/evidence).
type execOptions struct {
	forceDemo         bool
	worktree          bool
	repo              string
	source            string
	evidenceCmd       string
	waiveEvidence     string
	route             string
	sink              func(StreamEvent)
	control           *jobControl
	modelOverride     string
	projectID         string // explicit project; empty = current when useCurrentProject
	useCurrentProject bool
	noWorktree        bool // opt out of project git worktree default
	temporary         bool // 暫時對話: no memory/session write
	goalID            string
	artifactID        string // result becomes a new version of this artifact
	conversationID    string // persistent chat thread (conversation.go)
	displayText       string // user bubble text (defaults to objective)
	attachments       int    // attachment count for complexity classification
}

// runRuntime executes one Bot objective via Pi RPC (cwd = worktree when set)
// or the labeled demo runtime. Safe to call from goroutines: it touches no
// store state.
func (a *app) runRuntime(bot *Bot, objective, workDir string, forceDemo bool) (string, *Usage, string, error) {
	return a.runRuntimeModel(bot, objective, workDir, forceDemo, bot.Model)
}

func (a *app) runRuntimeModel(bot *Bot, objective, workDir string, forceDemo bool, model string) (result string, usage *Usage, mode string, runErr error) {
	return a.runRuntimeStream(bot, objective, workDir, forceDemo, model, nil, nil)
}

func (a *app) runRuntimeStream(bot *Bot, objective, workDir string, forceDemo bool, model string, sink func(StreamEvent), ctrl *jobControl) (result string, usage *Usage, mode string, runErr error) {
	return a.runRuntimeStreamPool(bot, objective, workDir, forceDemo, model, sink, ctrl, false, sink != nil)
}

// runRuntimeStreamPool: noPool=true (temporary chats) never checks a
// Pi process out of / returns one to the prewarm pool, so temporary
// conversation can neither leak into nor inherit pooled session state.
// streamDemo=false when sink exists only for latency measurement:
// DEMO word-by-word pacing must not slow non-streaming executions.
func (a *app) runRuntimeStreamPool(bot *Bot, objective, workDir string, forceDemo bool, model string, sink func(StreamEvent), ctrl *jobControl, noPool, streamDemo bool) (result string, usage *Usage, mode string, runErr error) {
	status := a.piStatus(nil)
	instructions, _ := trimContextSection(BotInstructions(bot), contextSectionCaps["instructions"])
	if !forceDemo {
		if info := a.transport(); info.Kind != "pi-rpc" {
			prompt := instructions + "\n\n" + executionContract + "\n\n## Task\n\n" + objective
			ctx := context.Background()
			var text string
			var err error
			if info.Kind == "builtin-acp-bridge" {
				provider, piModel := a.piProviderModel(model)
				text, err = a.runBuiltinACP(ctx, bot.ID, workDir, prompt, provider, piModel, status.Path, taskObjectiveOnly(objective), sink, ctrl)
			} else {
				text, err = a.runACPOnce(ctx, bot.ID, workDir, prompt)
			}
			if sink != nil && text != "" && info.Kind != "builtin-acp-bridge" {
				sink(StreamEvent{Type: "delta", Text: text})
			}
			a.recordPiRPCResult(err)
			return text, &Usage{Source: "unavailable"}, info.Kind, err
		}
	}
	usePi := status.Installed && !status.Demo && !forceDemo
	if usePi {
		provider, piModel := a.piProviderModel(model)
		prompt := instructions + "\n\n" + executionContract + "\n\n## Task\n\n" + objective
		res, err := RunPiRPC(prompt,
			PiOptions{Binary: status.Path, Provider: provider, Model: piModel,
				Name: "herdingcats-" + bot.ID, WorkDir: workDir, Sink: sink, Control: ctrl,
				Objective: taskObjectiveOnly(objective), FollowThrough: true, NoPool: noPool})
		if err != nil && err != errCancelled {
			a.recordPiRPCResult(err)
		} else if err == nil {
			a.recordPiRPCResult(nil)
		}
		if res != nil {
			return res.Text, res.Usage, "pi-rpc", err
		}
		return "", &Usage{Source: "unavailable"}, "pi-rpc", err
	}
	if fail := os.Getenv("HERDINGCATS_DEMO_FAIL_MODELS"); fail != "" {
		for _, m := range strings.Split(fail, ",") {
			if strings.TrimSpace(m) == model {
				return "", &Usage{Source: "unavailable"}, "demo", fmt.Errorf("demo runtime simulated failure for model %q (HERDINGCATS_DEMO_FAIL_MODELS)", model)
			}
		}
	}
	reason := status.Reason
	if forceDemo {
		reason = "練習模式（DEMO）：本次任務被指定用 DEMO 執行，Bot 不會真的做事。"
	}
	if sink != nil && reason != "" {
		sink(StreamEvent{Type: "status", Label: "🧪 " + reason})
	}
	demoSink := sink
	if !streamDemo {
		demoSink = nil
	}
	demoText, demoErr := RunDemoStreamWithReason(bot, objective, reason, demoSink, ctrl)
	if sink != nil && demoSink == nil && demoText != "" {
		sink(StreamEvent{Type: "text", Text: demoText}) // first-token measure for non-streaming runs
	}
	return demoText, demoUsage(), "demo", demoErr
}

// taskObjectiveOnly strips injected context prefixes (conversation,
// memory, project) so follow-through heuristics judge the user's task.
func taskObjectiveOnly(objective string) string {
	if i := strings.LastIndex(objective, "## 任務\n\n"); i >= 0 {
		return strings.TrimSpace(objective[i+len("## 任務\n\n"):])
	}
	return objective
}

// executionContract is appended to every real Pi prompt: Bots must
// actually do the work with tools, not restate/plan and stop.
const executionContract = `## 執行方式（重要）
你是在 HerdingCats 裡實際工作的 Bot，不是聊天示範。請直接完成任務：
- 需要查檔案/改程式/跑指令時，立刻使用工具實際執行，不要只回覆計畫、步驟或重述任務內容就停下來。
- 不要只說「我會…」「接下來我會…」；說了就要在同一輪做完。
- 完成後回報：做了什麼、證據（改了哪些檔案、指令/測試結果）、還有什麼未完成或未驗證。
- 如果被擋住（缺權限、缺資訊、工具失敗），明確說出卡在哪裡、需要使用者提供什麼；不要假裝完成，也不要只回覆任務內容。
- 純問答/寫作任務直接給出完整答案就是完成，不需要為了用工具而用工具。`

// prepareTask creates a Queued task (validating the repo first when a
// worktree is requested, so an invalid repo fails before any task exists).
func (a *app) prepareTask(bot *Bot, objective string, parent *Task, groupID string, opts execOptions) (*Task, error) {
	// Project binding: explicit project, else current project when the
	// entry point opted in (ask/chat/web/trigger). Code-changing tasks in
	// git projects get an isolated worktree by default (opt-out per task).
	var proj *Project
	if opts.projectID != "" {
		proj = a.findProject(opts.projectID)
		if proj == nil {
			return nil, fmt.Errorf("找不到專案 %q（project list 看清單）", opts.projectID)
		}
	} else if opts.useCurrentProject {
		proj = a.currentProject()
	}
	if proj != nil {
		a.refreshProject(proj)
		proj.LastUsedAt = time.Now()
		if proj.Git && !opts.worktree && !opts.noWorktree && looksCodeChanging(objective) {
			if _, _, verr := ValidateRepo(proj.Path); verr == nil {
				opts.worktree, opts.repo = true, proj.Path
			}
		}
		if opts.modelOverride == "" && proj.DefaultModel != "" {
			opts.modelOverride = proj.DefaultModel
		}
	}
	var repoAbs, base string
	if opts.worktree {
		if opts.repo == "" {
			return nil, usageErr("--worktree requires --repo <path>")
		}
		var err error
		repoAbs, base, err = ValidateRepo(opts.repo)
		if err != nil {
			return nil, err
		}
	}
	now := time.Now()
	t := &Task{
		ID: a.store.NextID("task"), BotID: bot.ID, GroupID: groupID,
		Objective: objective, Status: "Queued", Attempts: 1,
		CreatedAt: now, UpdatedAt: now, Model: bot.Model,
		Source:      opts.source,
		EvidenceCmd: opts.evidenceCmd, EvidenceWaiver: opts.waiveEvidence, Route: opts.route,
		Temporary: opts.temporary, GoalID: opts.goalID, ArtifactID: opts.artifactID,
	}
	if proj != nil {
		t.ProjectID, t.ProjectName = proj.ID, proj.Name
		t.WorkDir = proj.Path
		t.ProjectContext = a.projectContext(proj)
		if proj.Git && t.Repo == "" {
			t.Repo = proj.Path
		}
	}
	if opts.modelOverride != "" {
		t.Model = opts.modelOverride
	}
	a.applyTrustGate(bot, t, opts.worktree)
	if parent != nil {
		t.ParentID = parent.ID
		t.RootID = parent.RootID
		if t.RootID == "" {
			t.RootID = parent.ID
		}
		t.Depth = parent.Depth + 1
		if len(parent.Chain) > 0 && parent.Chain[len(parent.Chain)-1] == bot.ID {
			t.Chain = append([]string{}, parent.Chain...) // same-Bot follow-up: no duplicate
		} else {
			t.Chain = append(append([]string{}, parent.Chain...), bot.ID)
		}
	} else {
		t.RootID = t.ID
		t.Chain = []string{bot.ID}
	}
	a.store.State.Tasks = append(a.store.State.Tasks, t)
	if parent == nil && !t.Temporary {
		a.captureStructuredMemoriesLocked(objective, "chat")
	}
	if parent == nil && !t.Temporary {
		a.noteCaptureTask(t) // 錄製技能：記錄這段對話
	}
	if opts.worktree {
		if err := a.createWorktree(t, repoAbs, base); err == nil {
			t.WorkDir = t.Worktree
		} else {
			t.Error = err.Error()
			a.store.Transition(t, "Running")
			a.store.Transition(t, "Failed")
			a.store.Audit("worktree.failed", t.ID+" "+err.Error())
			a.syncInbox()
			a.store.Save()
			return t, err
		}
	}
	return t, nil
}

// applyResult records a finished runtime execution on a Running task.
func (a *app) applyResult(bot *Bot, t *Task, w *Worker, result string, usage *Usage, runErr error, started time.Time) error {
	t.DurationMS = time.Since(started).Milliseconds()
	if w != nil {
		w.Status = "stopped"
	}
	if runErr != nil {
		t.Error = runErr.Error()
		a.store.Transition(t, "Failed")
		a.store.Audit("task.failed", t.ID+" "+runErr.Error())
		a.syncInbox()
		a.store.Save()
		return runErr
	}
	t.Result = result
	t.Usage = usage
	a.store.Transition(t, "Verifying")
	if strings.TrimSpace(result) == "" {
		t.Error = "empty result from runtime"
		a.store.Transition(t, "Failed")
		a.syncInbox()
	} else if gateErr := a.evidenceGate(t); gateErr != nil {
		t.Error = gateErr.Error()
		if strings.HasPrefix(gateErr.Error(), "evidence command failed") {
			a.store.Transition(t, "Failed")
		} else {
			a.store.Transition(t, "WaitingForHuman")
		}
		a.syncInbox()
	} else if bErr := a.checkPerTaskBudget(t); bErr != nil {
		t.Error = bErr.Error()
		a.store.Transition(t, "Failed")
		a.syncInbox()
	} else {
		a.store.Transition(t, "Completed")
		a.syncInbox()
	}
	if t.Status == "Completed" {
		a.captureArtifact(bot, t, result) // 成果庫：版本化保存
	}
	a.store.Audit("task.complete", fmt.Sprintf("%s bot=%s status=%s", t.ID, bot.ID, t.Status))
	a.recordContextTurn(bot, t, result, usage) // context 管理：用量/門檻/交接
	if !t.Temporary && func() bool { s := a.activeSession(bot.ID, t.ProjectID); return s == nil || !s.Temporary }() {
		a.onTaskCompleted(bot, t) // Bot 養成：萃取候選記憶（預設待確認）
	}
	a.store.Save()
	return nil
}

// startWorker transitions a Queued/Running task to Running with a worker row.
func (a *app) startWorker(bot *Bot, t *Task, mode string) (*Worker, error) {
	w := &Worker{ID: a.store.NextID("worker"), BotID: bot.ID, TaskID: t.ID, Mode: mode, Status: "running", CreatedAt: time.Now()}
	a.store.State.Workers = append(a.store.State.Workers, w)
	t.WorkerID = w.ID
	if t.Status != "Running" {
		if err := a.store.Transition(t, "Running"); err != nil {
			return w, err
		}
	}
	a.store.Audit("task.start", fmt.Sprintf("%s bot=%s mode=%s objective=%s", t.ID, bot.ID, mode, t.Objective))
	a.store.Save()
	return w, nil
}

func (a *app) executeTask(bot *Bot, objective string, parent *Task, groupID string, forceDemo bool) (*Task, error) {
	return a.executeTaskOpts(bot, objective, parent, groupID, execOptions{forceDemo: forceDemo})
}

// executeTaskOpts creates and runs a task. Pi RPC when Pi is installed (and
// demo not forced, cwd = task worktree); otherwise the labeled demo runtime.
func (a *app) executeTaskOpts(bot *Bot, objective string, parent *Task, groupID string, opts execOptions) (*Task, error) {
	a.mu.Lock()
	t, err := a.prepareTask(bot, objective, parent, groupID, opts)
	a.mu.Unlock()
	if err != nil {
		return t, err
	}
	if err := a.runTaskOpts(bot, t, opts); err != nil {
		return t, err
	}
	return t, nil
}

// runTaskSync runs an existing Queued (or already Running, e.g. resumed
// from WaitingForHuman) task in place.
func (a *app) runTaskSync(bot *Bot, t *Task, forceDemo bool) error {
	return a.runTaskOpts(bot, t, execOptions{forceDemo: forceDemo})
}

// runTaskOpts is runTaskSync with streaming sink / cancel-steer control /
// model override. Store mutations lock a.mu in short segments so async
// web jobs can run beside other requests; runtime runs unlocked.
func (a *app) runTaskOpts(bot *Bot, t *Task, opts execOptions) error {
	forceDemo := opts.forceDemo
	a.mu.Lock()
	if err := a.checkBudgetBeforeRun(bot, t); err != nil {
		if t.Status == "Queued" || t.Status == "Ready" {
			a.store.Transition(t, "WaitingForHuman")
		}
		t.Error = err.Error()
		a.addInboxItem(&InboxItem{Kind: "budget", TaskID: t.ID, BotID: bot.ID,
			Title: "Budget guardrail refused task for " + bot.ID, Body: err.Error(),
			SourceKey: "budget:" + t.ID})
		a.store.Save()
		a.mu.Unlock()
		return err
	}
	_, _, mode, _ := a.runtimeMode(forceDemo)
	w, err := a.startWorker(bot, t, mode)
	if err != nil {
		a.mu.Unlock()
		return err
	}
	started := time.Now()
	// Complexity classification (speed.go) drives model order when
	// routing is on; the decision + reasons are recorded on the task
	// (and mirrored to the job) so the choice is always visible.
	decision := classifyTaskComplexity(t.Objective, opts.attachments)
	t.Complexity = decision.Level
	t.RouteReason = strings.Join(decision.Reasons, "；")
	// Context assembly: trimmed sections + TTL cache (speed.go).
	// The user objective itself is never trimmed.
	prefix, savedChars, cacheHit := a.assembleContextPrefix(bot, t, t.Objective)
	t.ContextCharsSaved = savedChars
	t.ContextCacheHit = cacheHit
	objective := prefix + t.Objective
	if a.trustLevel(bot.ID) == "propose-only" {
		objective = "PROPOSE-ONLY (trust ladder): do not make irreversible changes; " +
			"propose the change with evidence for human approval.\n\n" + objective
	}
	models := []string{bot.Model}
	t.RouteDecision = "single"
	if opts.modelOverride != "" {
		models = []string{opts.modelOverride}
		t.RouteDecision = "override"
	} else if t.Route == "cheap-first" {
		source, selProvider, selModel, cheapProvider, cheapModel, _, useDefault := a.effectiveSelection()
		if source != "" && cheapModel != "" && !useDefault {
			encode := func(provider, model string) string {
				if source == "existing-pi" && provider != "" {
					return provider + "/" + model
				}
				return model
			}
			main := bot.Model
			if main == "" || main == "inherit" {
				main = encode(selProvider, selModel)
			}
			cheap := encode(cheapProvider, cheapModel)
			models = routeModelsForComplexity(decision.Level, cheap, main, bot.Models)
			t.RouteDecision = decision.Route
		} else if len(bot.Models) > 1 {
			models = routeModelsForComplexity(decision.Level, "", "", bot.Models)
			t.RouteDecision = decision.Route
		} else {
			t.RouteReason += "；未設定快速模型，單一模型執行"
		}
	}
	if len(models) == 0 {
		models = []string{bot.Model}
	}
	worktree := t.WorkDir
	if worktree == "" {
		worktree = t.Worktree
	}
	a.mu.Unlock()
	cancelled := func() bool { return opts.control != nil && opts.control.cancelled.Load() }
	// Immediate typing/status with the route decision: the user sees
	// movement (and why this model) before any token arrives.
	if opts.sink != nil {
		routeZh := map[string]string{"cheap-first": "先用快速模型", "strong-first": "先用主力模型",
			"single": "單一模型", "override": "指定模型"}[t.RouteDecision]
		opts.sink(StreamEvent{Type: "status", Label: fmt.Sprintf("🤔 思考中…（%s · %s：%s）",
			complexityLabelZh(decision.Level), routeZh, firstNonEmpty(models[0], "預設模型"))})
	}
	// runAttempt measures first-token + total latency per model try
	// and records a bounded latency sample (speed.go).
	runAttempt := func(model string) (string, *Usage, error) {
		attemptStart := time.Now()
		var firstToken *int64
		sink := opts.sink
		wrapped := func(se StreamEvent) {
			if (se.Type == "text" || se.Type == "delta") && se.Text != "" && firstToken == nil {
				ms := time.Since(attemptStart).Milliseconds()
				firstToken = &ms
			}
			if sink != nil {
				sink(se)
			}
		}
		res, usg, runMode, rerr := a.runRuntimeStreamPool(bot, objective, worktree, forceDemo, model, wrapped, opts.control, t.Temporary, opts.sink != nil)
		total := time.Since(attemptStart).Milliseconds()
		status := "completed"
		if rerr != nil {
			status = "failed"
		}
		a.mu.Lock()
		t.ModelAttempts = append(t.ModelAttempts, ModelAttempt{Model: model, Status: status,
			Error: errString(rerr), FirstTokenMS: firstToken, TotalMS: total})
		t.Model = model
		if firstToken != nil && t.FirstTokenMS == nil {
			t.FirstTokenMS = firstToken
		}
		a.recordLatencyLocked(LatencySample{Model: model, Mode: runMode,
			Complexity: decision.Level, FirstTokenMS: firstToken, TotalMS: total,
			Success: rerr == nil})
		a.mu.Unlock()
		return res, usg, rerr
	}
	var result string
	var usage *Usage
	var runErr error
	for i, model := range models {
		result, usage, runErr = runAttempt(model)
		if runErr == nil || cancelled() || i == len(models)-1 {
			break
		}
		a.store.Audit("route.fallback", fmt.Sprintf("%s model %s failed, trying %s", t.ID, model, models[i+1]))
	}
	// Reliability recovery: transient errors retry with backoff (max 2);
	// permanent errors try alternate model path once when available;
	// incomplete (plan-only/no-evidence) never blind-retries same way.
	if runErr != nil && !cancelled() && os.Getenv("HERDINGCATS_NO_AUTO_RETRY") != "1" {
		class := classifyRunError(runErr)
		notify := func(label string) {
			if opts.sink != nil {
				opts.sink(StreamEvent{Type: "status", Label: label})
			}
		}
		if class == errTransient {
			for attempt := 1; attempt <= 2 && runErr != nil && !cancelled(); attempt++ {
				notify(fmt.Sprintf("🔁 連線/服務暫時出問題，%s 後自動重試（第 %d 次）…", retryBackoff(attempt), attempt))
				time.Sleep(retryBackoff(attempt))
				a.mu.Lock()
				t.Attempts++
				a.mu.Unlock()
				a.store.Audit("task.auto_retry", fmt.Sprintf("%s transient attempt %d", t.ID, attempt))
				result, usage, runErr = runAttempt(models[len(models)-1])
			}
		}
		if runErr != nil && !cancelled() && class == errPermanent {
			if alt := a.alternateModel(models); alt != "" {
				notify("🔀 原路徑失敗，改用替代模型「" + alt + "」再試一次…")
				a.mu.Lock()
				t.Attempts++
				a.mu.Unlock()
				a.store.Audit("task.alternate_path", t.ID+" model "+alt)
				result, usage, runErr = runAttempt(alt)
			}
		}
		if runErr != nil {
			runErr = fmt.Errorf("%w\n💡 %s", runErr, diagnoseError(runErr))
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if cancelled() {
		t.DurationMS = time.Since(started).Milliseconds()
		if w != nil {
			w.Status = "stopped"
		}
		t.Error = errCancelled.Error()
		if t.Status == "Running" {
			a.store.Transition(t, "Cancelled")
		}
		a.store.Audit("task.cancelled", t.ID)
		a.store.Save()
		return errCancelled
	}
	return a.applyResult(bot, t, w, result, usage, runErr, started)
}

func (a *app) runtimeMode(forceDemo bool) (usePi bool, pi Capability, mode string, err error) {
	pi = a.piCapability()
	status := a.piStatus(nil)
	usePi = status.Installed && !status.Demo && !forceDemo
	mode = "demo"
	if usePi {
		mode = "pi-rpc"
	}
	return usePi, pi, mode, nil
}

func (a *app) cmdRun(args []string) error {
	pos, flags := parseArgs(args)
	if len(pos) < 2 {
		return usageErr("run <bot> [--worktree --repo <path>] \"<task>\"")
	}
	bot, err := FindBot(a.store.Home, pos[0])
	if err != nil {
		return err
	}
	sink, stopStream := a.cliStream(flags)
	t, err := a.executeTaskOpts(bot, strings.Join(pos[1:], " "), nil, flags["group"],
		execOptions{forceDemo: flags["demo"] == "true", worktree: flags["worktree"] == "true", repo: flags["repo"], source: "run", evidenceCmd: flags["evidence-cmd"], waiveEvidence: firstNonEmpty(flags["waive-evidence"], flags["no-evidence"]), route: flags["route"], sink: sink, projectID: flags["project"], useCurrentProject: flags["no-project"] != "true", noWorktree: flags["no-worktree"] == "true", temporary: flags["temporary"] == "true"})
	stopStream()
	if a.json {
		a.printJSON(t)
		if err == nil && t != nil {
			a.processResultMentions(bot, t, flags["demo"] == "true")
		}
		return err
	}
	if t != nil {
		a.printf("[task %s | bot %s | %s]", t.ID, t.BotID, t.Status)
		if t.Worktree != "" {
			a.printf("[worktree %s branch %s base %s]", t.Worktree, t.Branch, shortSHA(t.BaseCommit))
		}
		if sink == nil {
			a.printf("%s", t.Result)
		} else {
			a.printf("")
		}
		if err == nil {
			a.reportMentions(a.processResultMentions(bot, t, flags["demo"] == "true"))
		}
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
		sink, stopStream := a.cliStream(flags)
		t, err := a.executeTaskOpts(bot, strings.Join(pos[1:], " "), nil, "", execOptions{forceDemo: flags["demo"] == "true", source: "chat", evidenceCmd: flags["evidence-cmd"], waiveEvidence: firstNonEmpty(flags["waive-evidence"], flags["no-evidence"]), route: flags["route"], sink: sink, projectID: flags["project"], useCurrentProject: flags["no-project"] != "true", noWorktree: flags["no-worktree"] == "true", temporary: flags["temporary"] == "true"})
		stopStream()
		if a.json {
			a.printJSON(t)
			if err == nil && t != nil {
				a.processResultMentions(bot, t, flags["demo"] == "true")
			}
			return err
		}
		if t != nil && sink == nil {
			a.printf("%s: %s", bot.Name, t.Result)
			if err == nil {
				a.reportMentions(a.processResultMentions(bot, t, flags["demo"] == "true"))
			}
		}
		return err
	}
	// interactive line chat (works in any terminal; /quit to exit)
	status := a.piStatus(nil)
	mode := status.Reason
	if !status.Demo && status.Installed {
		mode = "Pi RPC (" + status.Path + ")"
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
		sink, stopStream := a.cliStream(flags)
		fmt.Fprintf(a.out, "%s> ", bot.ID)
		t, err := a.executeTaskOpts(bot, line, nil, "", execOptions{forceDemo: flags["demo"] == "true", source: "chat", evidenceCmd: flags["evidence-cmd"], waiveEvidence: firstNonEmpty(flags["waive-evidence"], flags["no-evidence"]), route: flags["route"], sink: sink, projectID: flags["project"], useCurrentProject: flags["no-project"] != "true", noWorktree: flags["no-worktree"] == "true", temporary: flags["temporary"] == "true"})
		stopStream()
		if err != nil {
			a.printf("error: %v", err)
			continue
		}
		if sink == nil {
			a.printf("%s", t.Result)
		} else {
			a.printf("")
		}
		a.reportMentions(a.processResultMentions(bot, t, flags["demo"] == "true"))
	}
	return nil
}

// Delegate creates a child task with cycle/depth/fan-out enforcement.
func Delegate(s *Store, fromBot, toBot *Bot, parent *Task, objective string, maxDepth, maxFanout int) (*Task, error) {
	return DelegateWithSource(s, fromBot, toBot, parent, objective, maxDepth, maxFanout, "delegate")
}

func DelegateWithSource(s *Store, fromBot, toBot *Bot, parent *Task, objective string, maxDepth, maxFanout int, source string) (*Task, error) {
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
		CreatedAt: now, UpdatedAt: now, Model: toBot.Model, Source: source,
		GroupID: parent.GroupID,
	}
	s.State.Tasks = append(s.State.Tasks, child)
	msg := &Message{
		ID: s.NextID("msg"), From: fromBot.ID, To: toBot.ID, TaskID: child.ID,
		Type: "delegate", Body: objective, CorrelationID: parent.ID,
		DedupKey: "delegate:" + parent.ID + ":" + toBot.ID + ":" + objective,
		Status:   "queued", Source: source, CreatedAt: now,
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
	child.EvidenceCmd = flags["evidence-cmd"]
	child.EvidenceWaiver = firstNonEmpty(flags["waive-evidence"], flags["no-evidence"], parent.EvidenceWaiver)
	child.Route = flags["route"]
	a.applyTrustGate(toBot, child, child.Worktree != "")
	a.store.Save()
	// activate target Bot on demand
	done, runErr := a.runExistingTask(toBot, child, flags["demo"] == "true")
	if a.json {
		a.printJSON(done)
		return runErr
	}
	a.printf("[delegated %s -> %s | child task %s | %s]", fromID, toID, done.ID, done.Status)
	a.printf("%s", done.Result)
	if runErr == nil {
		a.reportMentions(a.processResultMentions(toBot, done, flags["demo"] == "true"))
	}
	return runErr
}

// runExistingTask executes an already-created (queued) task in place and
// notifies the delegating Bot on completion.
func (a *app) runExistingTask(bot *Bot, t *Task, forceDemo bool) (*Task, error) {
	err := a.runTaskSync(bot, t, forceDemo)
	if t.ParentID != "" {
		a.store.AddMessage(&Message{
			ID: a.store.NextID("msg"), From: bot.ID, Type: "complete", TaskID: t.ID,
			Body: "Task " + t.ID + " " + t.Status, Status: "queued", CreatedAt: time.Now(),
			DedupKey: "complete:" + t.ID,
		})
		a.store.Save()
	}
	return t, err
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
			a.printf("%s [%s] %s -> %s task=%s source=%s %s", m.ID, m.Type, m.From, m.To, m.TaskID, m.Source, truncate(m.Body, 80))
		}
		return nil
	case "send":
		if flags["from"] == "" || flags["to"] == "" || len(pos) < 1 {
			return usageErr("message send --from <bot> --to <bot> [--type direct|approval|progress|review] [--task <id>] \"<body>\"")
		}
		fromBot, err := FindBot(a.store.Home, flags["from"])
		if err != nil {
			return err
		}
		if _, err := FindBot(a.store.Home, flags["to"]); err != nil {
			return err
		}
		msgType := flags["type"]
		if msgType == "" {
			msgType = "direct"
		}
		body := strings.Join(pos, " ")
		m := &Message{ID: a.store.NextID("msg"), From: flags["from"], To: flags["to"],
			Type: msgType, Body: body, Status: "queued", CreatedAt: time.Now(),
			TaskID: flags["task"], DedupKey: flags["dedup"], Source: "direct"}
		if msgType == "approval" || msgType == "request_human" {
			m.Type = "approval"
			m.Source = "approval"
			if flags["task"] != "" {
				if task := a.store.FindTask(flags["task"]); task != nil {
					m.TaskID = task.ID
					if CanTransition(task.Status, "WaitingForHuman") {
						a.store.Transition(task, "WaitingForHuman")
					}
				}
			}
		}
		saved, inserted := a.store.AddMessage(m)
		a.syncInbox()
		a.store.Save()
		if a.json {
			a.printJSON(map[string]any{"message": saved, "inserted": inserted})
			if inserted {
				a.processMessageMentions(fromBot, saved, flags["demo"] == "true")
			}
			return nil
		}
		if !inserted {
			a.printf("duplicate suppressed; existing message %s", saved.ID)
		} else {
			a.printf("message %s queued %s -> %s [%s]", saved.ID, saved.From, saved.To, saved.Type)
			a.reportMentions(a.processMessageMentions(fromBot, saved, flags["demo"] == "true"))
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
		return usageErr("task list|show|cancel|retry|fork|logs|evidence")
	}
	if args[0] == "evidence" {
		return a.cmdTaskEvidence(args[1:])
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
			a.printf("%s [%s] bot=%s depth=%d source=%s evidence=%s %s", t.ID, t.Status, t.BotID, t.Depth, t.Source, evidenceLabel(t), truncate(t.Objective, 60))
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
				a.printf("Evidence: %s  Trust: %s needs_approval=%v approved=%v", evidenceLabel(t), t.TrustLevel, t.NeedsApproval, t.Approved)
				for _, e := range t.Evidence {
					a.printf("  [%s] %s", e.Kind, e.Summary)
				}
				if len(t.ModelAttempts) > 0 {
					a.printf("Model attempts: %+v", t.ModelAttempts)
				}
				if t.ParentID != "" {
					a.printf("Parent: %s  Root: %s  Chain: %v", t.ParentID, t.RootID, t.Chain)
				}
				if t.Worktree != "" {
					a.printf("Worktree: %s  Branch: %s  Base: %s  Repo: %s", t.Worktree, t.Branch, shortSHA(t.BaseCommit), t.Repo)
				}
				if t.RaceID != "" {
					a.printf("Race: %s outcome=%s duration=%dms", t.RaceID, t.RaceOutcome, t.DurationMS)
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
	return usageErr("task list|show|cancel|retry|fork|logs|evidence")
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
