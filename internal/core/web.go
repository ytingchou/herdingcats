package core

// Local web UI (v0.3 ease layer): for colleagues who dislike terminals.
// Go stdlib net/http + embedded HTML/CSS/JS, zero deps, no Electron.
// Loopback-only by default, one-time token required for page + API.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

type webServer struct {
	app   *app
	token string
	mu    sync.Mutex // serialize core service calls (store is not concurrent-safe)

	healthMu    sync.Mutex
	health      healthCache
	briefingMu  sync.Mutex
	briefingAt  time.Time
	briefingRun bool
}

func newToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func openBrowser(url string) error {
	var name string
	var args []string
	switch runtime.GOOS {
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		name, args = "open", []string{url}
	default:
		name, args = "xdg-open", []string{url}
	}
	if _, err := exec.LookPath(name); err != nil {
		return fmt.Errorf("找不到 %s：這台電腦可能沒有圖形介面或瀏覽器", name)
	}
	return exec.Command(name, args...).Start()
}

// shouldOpenBrowser: --no-browser flag or HERDINGCATS_NO_BROWSER=1
// (headless / SSH Linux) means print the URL only.
func shouldOpenBrowser(flags map[string]string) bool {
	if flags["no-browser"] == "true" {
		return false
	}
	return os.Getenv("HERDINGCATS_NO_BROWSER") != "1"
}

func isSSHSession() bool {
	return os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != ""
}

// copyToClipboard best-effort via wl-copy/xclip/xsel/pbcopy; false if none.
func copyToClipboard(text string) bool {
	for _, c := range [][]string{
		{"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}, {"pbcopy"},
	} {
		path, err := exec.LookPath(c[0])
		if err != nil {
			continue
		}
		cmd := exec.Command(path, c[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if cmd.Run() == nil {
			return true
		}
	}
	return false
}

func (a *app) cmdOpen(args []string) error {
	_, flags := parseArgs(args)
	a.ensureDefaults()
	token := newToken()
	host := "127.0.0.1"
	if flags["lan"] == "true" {
		host = "0.0.0.0"
		a.printf("⚠️  --lan：將開放區網連入。任何拿到連結（含 token）的人都能操作你的 Bot 團隊，請只在信任的網路使用，用完關閉視窗即停止。")
	}
	port := flags["port"]
	if port == "" {
		port = "0"
	}
	ln, err := net.Listen("tcp", host+":"+port)
	if err != nil && port != "0" {
		// Auto-healing: requested port busy (old instance?) -> fall
		// back to a free port instead of failing to start.
		a.printf("⚠️ port %s 被占用（可能已有 HerdingCats 在跑），自動改用其他 port…", port)
		ln, err = net.Listen("tcp", host+":0")
	}
	if err != nil {
		return fmt.Errorf("無法啟動本機網頁介面：%w（換個 port 試試：herdingcats open --port 8765）", err)
	}
	actualPort := ln.Addr().(*net.TCPAddr).Port
	displayHost := host
	if host == "0.0.0.0" {
		displayHost = "127.0.0.1"
	}
	url := fmt.Sprintf("http://%s:%d/?token=%s", displayHost, actualPort, token)
	a.markInterruptedJobs()
	a.spawn(func() { a.prewarmPiPool() }) // v0.26: warm Pi pool in background
	a.markInterruptedGoals()
	a.markInterruptedSessions()
	a.startTriggerLoop()     // triggers run while web UI is open
	a.startNightDispatcher() // night queue resumes while web UI is open
	// server.json lets install.sh/ps1 detect a running instance to
	// stop/upgrade/restart it and verify the new version came up.
	serverInfo := filepath.Join(a.store.Home, "server.json")
	os.MkdirAll(a.store.Home, 0o700)
	os.WriteFile(serverInfo, []byte(fmt.Sprintf(
		`{"pid":%d,"port":%d,"version":%q,"started_at":%q,"token":%q}`,
		os.Getpid(), actualPort, Version, time.Now().Format(time.RFC3339), token)), 0o600)
	defer os.Remove(serverInfo)
	ws := &webServer{app: a, token: token}
	a.mu.Lock()
	fr := a.ensureFriction()
	hotkeyOn, hotkeyCombo := fr.HotkeyOn, fr.Hotkey
	a.mu.Unlock()
	if hotkeyOn {
		a.printf("%s", a.startGlobalHotkey(hotkeyCombo, fmt.Sprintf("http://%s:%d/widget?token=%s", displayHost, actualPort, token)))
	}
	srv := &http.Server{Handler: ws.handler(), ReadHeaderTimeout: 10 * time.Second}
	a.printf("🐱 HerdingCats 網頁介面已準備好：")
	a.printf("   👉 %s", url)
	a.printf("（只在本機開啟，關閉這個視窗或按 Ctrl+C 就停止）")
	if isSSHSession() {
		a.printf("💡 你是透過 SSH 連進來的：瀏覽器在你自己的電腦上，所以請先在自己電腦開一個新終端機執行：")
		a.printf("   ssh -L %d:127.0.0.1:%d <你的帳號>@<這台主機>", actualPort, actualPort)
		a.printf("   然後把上面的連結貼到自己電腦的瀏覽器（連結不要分享給別人）。")
	}
	if shouldOpenBrowser(flags) {
		if err := openBrowser(url); err != nil {
			if copyToClipboard(url) {
				a.printf("自動開瀏覽器失敗（%v）。連結已複製到剪貼簿，貼到瀏覽器就好。", err)
			} else {
				a.printf("自動開瀏覽器失敗（%v）。請手動複製上面的連結到瀏覽器。", err)
			}
		}
	} else {
		a.printf("（HERDINGCATS_NO_BROWSER / --no-browser：只印連結，不自動開瀏覽器）")
	}
	// Graceful shutdown on SIGINT/SIGTERM: stop accepting requests,
	// let in-flight handlers finish (bounded), then wait for
	// background writers. Previously Ctrl+C killed the process
	// mid-Save/mid-job.
	sig, stopSig := interruptChan()
	defer stopSig()
	go func() {
		<-sig
		a.printf("收到停止訊號，正在關閉網頁介面並等待進行中的工作…")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}()
	err = srv.Serve(ln)
	if err == http.ErrServerClosed {
		err = nil
	}
	// No background writer may outlive the server: stop trigger loop,
	// briefing refresh and async jobs, and wait for them to finish
	// writing state before returning.
	a.shutdownBackground()
	// Final save: in-memory changes whose Save failed earlier (lock
	// contention) or landed after the last handler must reach disk.
	a.mu.Lock()
	saveErr := a.store.Save()
	a.mu.Unlock()
	if err == nil && saveErr != nil {
		err = fmt.Errorf("關閉時最後儲存失敗: %w", saveErr)
	}
	return err
}

func (ws *webServer) authorized(r *http.Request) bool {
	if tokenEqual(r.Header.Get("X-HC-Token"), ws.token) {
		return true
	}
	return tokenEqual(r.URL.Query().Get("token"), ws.token)
}

// securityHeaders sets CSP + hardening headers on every response. The
// page needs inline script/style (single-file UI) and srcdoc mod
// iframes; everything else is same-origin or denied. API JSON gets a
// deny-all CSP.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
		} else {
			h.Set("Content-Security-Policy",
				"default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; "+
					"img-src 'self' data: blob:; connect-src 'self'; font-src 'self' data:; "+
					"frame-src 'self' blob:; object-src 'none'; base-uri 'none'; "+
					"form-action 'self'; frame-ancestors 'none'")
		}
		next.ServeHTTP(w, r)
	})
}

func (ws *webServer) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", ws.page)
	mux.HandleFunc("/api/", ws.api)
	return ws.recoverMiddleware(securityHeaders(mux))
}

func (ws *webServer) page(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/widget" {
		if !ws.authorized(r) {
			http.Error(w, "需要 token：請用 herdingcats open 印出的完整連結開啟。", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, widgetHTML)
		return
	}
	if !ws.authorized(r) {
		http.Error(w, "需要 token：請用 herdingcats open 印出的完整連結開啟。", http.StatusUnauthorized)
		return
	}
	// Prebuilt assistant-ui chat bundle assets (v0.27), token-gated
	// like the page; no CDN, no npm at install/runtime.
	if r.URL.Path == "/assets/chat.js" {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		io.WriteString(w, chatBundleJS)
		return
	}
	if r.URL.Path == "/assets/chat.css" {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		io.WriteString(w, chatCSS)
		return
	}
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// New assistant-ui chat is the default; ?ui=old (or
	// HERDINGCATS_OLD_UI=1) falls back to the classic UI, which
	// still hosts weekly/artifacts/spaces/needs-you/settings.
	if r.URL.Query().Get("ui") == "old" || os.Getenv("HERDINGCATS_OLD_UI") == "1" {
		io.WriteString(w, webHTML)
		return
	}
	io.WriteString(w, strings.ReplaceAll(chatHTML, "__HC_TOKEN__", ws.token))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

type askRequest struct {
	ConversationID string   `json:"conversation_id"`
	Text           string   `json:"text"`
	Bot            string   `json:"bot"`
	Group          string   `json:"group"`
	Attachments    []string `json:"attachments"`
	Chief          bool     `json:"chief"` // 交給統籌 Chief of Staff 分派
}

func (ws *webServer) api(w http.ResponseWriter, r *http.Request) {
	// Bound every request body before any handler reads it. Upload and
	// share-import get their larger, explicit caps; the rest is small.
	pth0 := strings.TrimPrefix(r.URL.Path, "/api/")
	limit := int64(4 << 20)
	switch {
	case pth0 == "upload":
		limit = maxUploadBytes + (1 << 20)
	case strings.HasPrefix(pth0, "bot-import/"):
		limit = maxShareBytes*2 + (1 << 20)
	}
	if r.Body != nil {
		r.Body = http.MaxBytesReader(w, r.Body, limit)
	}
	// Projects/triggers manage their own auth (webhook uses its own token).
	if pth := strings.TrimPrefix(r.URL.Path, "/api/"); pth == "projects" || strings.HasPrefix(pth, "projects/") ||
		pth == "triggers" || strings.HasPrefix(pth, "triggers/") || strings.HasPrefix(pth, "webhook/") {
		ws.projectsTriggersAPI(w, r, pth)
		return
	}
	if !ws.authorized(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "需要 token，請用完整連結開啟"})
		return
	}
	a := ws.app
	path := strings.TrimPrefix(r.URL.Path, "/api/")
	if path == "context-memory" || strings.HasPrefix(path, "context-memory/") {
		ws.contextProactiveAPI(w, r, path)
		return
	}
	if strings.HasPrefix(path, "friction/") {
		ws.frictionAPI(w, r, path)
		return
	}
	if strings.HasPrefix(path, "daily/") {
		ws.dailyAPI(w, r, path)
		return
	}
	if path == "version" {
		ws.versionAPI(w, r)
		return
	}
	if path == "speed" {
		ws.speedAPI(w, r)
		return
	}
	if strings.HasPrefix(path, "debug/pprof") {
		ws.pprofAPI(w, r, path)
		return
	}
	// Pick up CLI edits made while the web UI is running (e.g.
	// `herdingcats cost budget set`) instead of serving stale state and
	// clobbering them on the next Save. Stat-cheap when unchanged;
	// health (cached fast path) and SSE streams skip it.
	if path != "health" && !strings.HasSuffix(path, "/events") {
		a.refreshExternal()
	}
	// Async jobs + SSE manage their own locking (never hold a.mu while streaming).
	if path == "conversations" || strings.HasPrefix(path, "conversations/") {
		ws.conversationsAPI(w, r, path)
		return
	}
	if path == "jobs" || strings.HasPrefix(path, "jobs/") {
		ws.jobsAPI(w, r, path)
		return
	}
	if path == "mcp" || strings.HasPrefix(path, "mcp/") {
		ws.mcpAPI(w, r, path)
		return
	}
	if path == "theme" || strings.HasPrefix(path, "theme/") {
		ws.themeAPI(w, r, path)
		return
	}
	// Perf batch C (perf_web.go): conditional layout poll + capped,
	// paginated task summaries. Detail/other routes unchanged below.
	if path == "layouts/active" && r.Method == "GET" {
		ws.layoutActiveAPI(w, r)
		return
	}
	if path == "tasks" && r.Method == "GET" {
		ws.tasksAPI(w, r)
		return
	}
	if path == "layouts" || strings.HasPrefix(path, "layouts/") || path == "office/desk-order" {
		ws.layoutAPI(w, r, path)
		return
	}
	if path == "mods" || strings.HasPrefix(path, "mods/") {
		ws.modAPI(w, r, path)
		return
	}
	if path == "gallery" || strings.HasPrefix(path, "gallery/") {
		ws.galleryAPI(w, r, path)
		return
	}
	if path == "spaces" || strings.HasPrefix(path, "spaces/") {
		ws.spaceAPI(w, r, path)
		return
	}
	if path == "help" {
		ws.helpAPI(w, r)
		return
	}
	if path == "team" || strings.HasPrefix(path, "team/") {
		ws.teamAPI(w, r, path)
		return
	}
	if path == "meetings" || strings.HasPrefix(path, "meetings/") {
		ws.meetingsAPI(w, r, path)
		return
	}
	if path == "home" || strings.HasPrefix(path, "home/") {
		ws.homeAPI(w, r, path)
		return
	}
	if strings.HasPrefix(path, "bot-wizard/") {
		ws.wizardAPI(w, r, path)
		return
	}
	if strings.HasPrefix(path, "context/") || path == "goals" || strings.HasPrefix(path, "goals/") {
		ws.contextGoalAPI(w, r, path)
		return
	}
	if path == "artifacts/export" || strings.HasPrefix(path, "deliverable/") || strings.HasPrefix(path, "multimodal/") {
		ws.deliverableAPI(w, r, path)
		return
	}
	if path == "artifacts" || strings.HasPrefix(path, "artifacts/") ||
		strings.HasPrefix(path, "eval/") || path == "cost" || strings.HasPrefix(path, "cost/") {
		ws.packAPI(w, r, path)
		return
	}
	if strings.HasPrefix(path, "growth/") || path == "skills" || strings.HasPrefix(path, "skills/") ||
		(strings.HasPrefix(path, "bots/") && strings.Contains(path, "/growth")) {
		ws.growthAPI(w, r, path)
		return
	}
	// Fast paths that must never queue behind a running task:
	// health (cached snapshot) and inbox decisions (async job resume).
	if path == "health" && r.Method == "GET" {
		ws.healthAPI(w, r)
		return
	}
	if strings.HasPrefix(path, "inbox/") && r.Method == "POST" {
		ws.inboxActionAPI(w, r, path)
		return
	}
	// Network setup tests must not hold a.mu while waiting on LiteLLM.
	setupNet := r.Method == "POST" && (path == "setup/test" ||
		path == "setup/test-message" || path == "setup/refresh-models" ||
		path == "setup/pi-path")
	// Sync ask/chat/group execute tasks, which lock a.mu in segments.
	syncExec := (path == "ask" || path == "chat" || path == "group") && r.Method == "POST"
	// Pi detection may exec `pi --list-models` (seconds): run it before
	// taking a.mu so setup/welcome never freeze other requests.
	var preDet *PiDetection
	if r.Method == "GET" && (path == "setup" || path == "welcome") {
		preDet = a.detectExistingPi(r.URL.Query().Get("refresh") == "1")
	}
	if !syncExec && !setupNet {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	// setupNet cases lock a.mu only in short segments themselves.
	switch {
	case path == "bots" && r.Method == "GET":
		bots, _ := LoadBots(a.store.Home)
		if r.URL.Query().Get("all") != "1" {
			bots = a.enabledBots(bots)
		}
		type row struct {
			ID, Name, Role, Description, Emoji, Color, Tone, Trust string
			Enabled                                                bool
		}
		var rows []row
		for _, b := range bots {
			rows = append(rows, row{b.ID, b.Name, b.Role, b.Description, botEmojiFor(b), botColorFor(b), b.Tone, a.trustLevel(b.ID), botEnabled(a.store.State, b.ID)})
		}
		writeJSON(w, 200, rows)
	case strings.HasPrefix(path, "bots/") && strings.HasSuffix(path, "/enabled") && r.Method == "POST":
		id := strings.TrimSuffix(strings.TrimPrefix(path, "bots/"), "/enabled")
		var body struct {
			Enabled bool `json:"enabled"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		if a.store.State.EnabledBots == nil {
			a.store.State.EnabledBots = map[string]bool{}
			for k := range defaultEnabledBots {
				a.store.State.EnabledBots[k] = true
			}
		}
		a.store.State.EnabledBots[id] = body.Enabled
		a.store.Save()
		writeJSON(w, 200, map[string]any{"ok": true, "id": id, "enabled": body.Enabled})
	case path == "groups" && r.Method == "GET":
		groups, _ := LoadGroups(a.store.Home)
		writeJSON(w, 200, groups)
	case path == "tasks" && r.Method == "GET":
		tasks := a.store.State.Tasks
		if tasks == nil {
			tasks = []*Task{}
		}
		writeJSON(w, 200, tasks)
	case strings.HasPrefix(path, "tasks/") && r.Method == "GET":
		t := a.store.FindTask(strings.TrimPrefix(path, "tasks/"))
		if t == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這個任務"})
			return
		}
		snap := *t // snapshot under lock; git diff runs unlocked
		label := evidenceLabel(t)
		a.mu.Unlock()
		diff := ""
		if snap.Worktree != "" && !snap.WorktreeRemoved {
			diff, _ = gitRun(snap.Worktree, "diff", snap.BaseCommit)
		}
		a.mu.Lock() // re-acquire for the dispatcher's deferred unlock
		writeJSON(w, 200, map[string]any{"task": &snap, "diff": truncate(diff, 20000), "evidence_label": label})
	case path == "inbox" && r.Method == "GET":
		// Unified needs-you list (open inbox + pending memory
		// candidates) — exactly what the badge counts and home shows.
		// Candidate cards act via POST growth/candidates/<id>.
		bots, _ := LoadBots(a.store.Home)
		botByID := map[string]*Bot{}
		for _, b := range bots {
			botByID[b.ID] = b
		}
		cards := a.needsYouCards(func(c HomeCard) HomeCard {
			if b := botByID[c.BotID]; b != nil {
				c.BotName = b.Name
				c.Emoji = botEmojiFor(b)
				c.Color = botColorFor(b)
			} else if c.Emoji == "" {
				c.Emoji = "🤖"
				c.Color = "#ffe3cc"
			}
			return c
		})
		writeJSON(w, 200, cards)
	case (path == "ask" || path == "chat" || path == "group") && r.Method == "POST":
		var req askRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil || strings.TrimSpace(req.Text) == "" {
			writeJSON(w, 400, map[string]any{"error": "請輸入想請 Bot 幫忙的事"})
			return
		}
		text := req.Text
		if len(req.Attachments) > 0 {
			atts, verr := validateAttachments(a.store.Home, req.Attachments)
			if verr != nil {
				writeJSON(w, 400, map[string]any{"error": verr.Error()})
				return
			}
			text += a.attachmentNoteFor(atts)
		}
		var bot *Bot
		var groupID, label string
		var err error
		if path == "group" || req.Group != "" {
			g, gerr := FindGroup(a.store.Home, req.Group)
			if gerr != nil {
				writeJSON(w, 400, map[string]any{"error": friendlyError(gerr)})
				return
			}
			bot, err = FindBot(a.store.Home, g.Coordinator)
			groupID, label = g.ID, g.Name
		} else if req.Bot != "" {
			bot, err = FindBot(a.store.Home, req.Bot)
			if bot != nil {
				label = bot.Name
			}
		} else if req.Chief || a.store.State.AskDefault == "chief-of-staff" {
			bot, err = FindBot(a.store.Home, "chief-of-staff")
			label = "統籌 Chief of Staff"
			text = a.chiefObjective(text)
		} else {
			rule := routeAsk(req.Text)
			bot, err = FindBot(a.store.Home, rule.bot)
			groupID, label = rule.group, pick(rule.labelZh, rule.labelEn)
		}
		if err != nil || bot == nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		opts := execOptions{source: "web", route: "cheap-first", useCurrentProject: true, attachments: len(req.Attachments)}
		if a.currentProject() == nil {
			if cwd, cerr := os.Getwd(); cerr == nil && looksCodeChanging(req.Text) {
				if top, _, verr := ValidateRepo(cwd); verr == nil {
					opts.worktree, opts.repo = true, top
				}
			}
		}
		t, runErr := a.executeTaskOpts(bot, text, nil, groupID, opts)
		if t == nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(runErr)})
			return
		}
		mentions := a.processResultMentions(bot, t, false)
		writeJSON(w, 200, map[string]any{"task": deepCopy(t), "routed_to": label, "bot": bot.ID,
			"status_zh": statusZh(t.Status), "mentions": len(mentions.Created),
			"error": errString(runErr)})

	case path == "settings/patience" && r.Method == "GET":
		th := a.patienceThresholds()
		writeJSON(w, 200, map[string]any{"patience": firstNonEmpty(a.store.State.Patience, "normal"),
			"label":        patienceLabel(a.store.State.Patience),
			"idle_seconds": int(th.Idle.Seconds()), "tool_seconds": int(th.LongTool.Seconds()),
			"total_seconds": int(th.LongTotal.Seconds())})
	case path == "settings/patience" && r.Method == "POST":
		var body struct {
			Patience string `json:"patience"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		switch body.Patience {
		case "fast", "normal", "patient":
			a.store.State.Patience = body.Patience
			if err := a.store.Save(); err != nil {
				writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "patience": body.Patience, "label": patienceLabel(body.Patience)})
		default:
			writeJSON(w, 400, map[string]any{"error": "耐心程度只能是 fast（快速提醒）/ normal（一般）/ patient（耐心）"})
		}
	case path == "assistant" && r.Method == "GET":
		writeJSON(w, 200, a.assistantPayload())
	case path == "quick-actions" && r.Method == "GET":
		st := a.piStatusCached(sharedCapabilities(), a.aiConfigured(), a.aiSource())
		writeJSON(w, 200, map[string]any{"quick_actions": quickActions(),
			"default_bot": "assistant", "pi_status": st, "demo": st.Demo,
			"demo_reason_code": st.ReasonCode, "demo_reason": st.Reason})
	case path == "welcome" && r.Method == "GET":
		type prow struct{ Name, Label, Desc string }
		labels := map[string]string{"frontend-dev": "🖥️ 前端", "java-dev": "☕ Java", "python-dev": "🐍 Python", "data": "🌬️ 資料", "pm": "📋 PM", "full-team": "👥 全團隊"}
		var rows []prow
		for _, pr := range presets {
			rows = append(rows, prow{pr.Name, labels[pr.Name], pr.DescZh})
		}
		det := preDet
		st := a.piStatus(det)
		writeJSON(w, 200, map[string]any{
			"show": !a.welcomeDismissed() && (len(a.store.State.Tasks) == 0 || !a.aiConfigured()),
			"pi":   st.Installed, "pi_status": st,
			"litellm":   func() bool { c, _, _ := a.effectiveLiteLLM(); return c.Configured() }(),
			"ai_source": a.aiSource(), "ai_configured": a.aiConfigured(),
			"existing_pi": map[string]any{"configured": det.Configured, "summary": det.summaryZh(),
				"default_provider": det.DefaultProvider, "default_model": det.DefaultModel},
			"demo": st.Demo, "demo_reason_code": st.ReasonCode, "demo_reason": st.Reason,
			"presets": rows, "quick_actions": quickActions(), "default_bot": "assistant",
			"onboarding": a.onboardingPayload(),
		})
	case path == "welcome/dismiss" && r.Method == "POST":
		a.dismissWelcome()
		writeJSON(w, 200, map[string]any{"ok": true})
	case path == "preset" && r.Method == "GET":
		writeJSON(w, 200, presets)
	case path == "preset" && r.Method == "POST":
		var body struct {
			Name string `json:"name"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		var buf strings.Builder
		old := a.out
		a.out = &buf
		err := a.cmdPreset([]string{"use", body.Name})
		a.out = old
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "preset": body.Name, "message": strings.TrimSpace(buf.String())})
	case path == "onboarding" && r.Method == "GET":
		a.ensureDefaults()
		writeJSON(w, 200, a.onboardingPayload())
	case path == "onboarding/demo" && r.Method == "POST":
		out, err := a.runDemoFirstResult(false)
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, out)
	case path == "onboarding/apply" && r.Method == "POST":
		var body struct {
			Pack string `json:"pack"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		out, err := a.applyRolePack(body.Pack)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, out)
	case path == "onboarding/weekly-dashboard" && r.Method == "POST":
		var body struct {
			Enable bool `json:"enable"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		out, err := a.answerWeeklyDashboard(body.Enable, time.Now())
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, out)
	case path == "onboarding/undo" && r.Method == "POST":
		out, err := a.undoRolePack()
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, out)
	case path == "setup" && r.Method == "GET":
		cfg, key, keySet := a.effectiveLiteLLM()
		det := preDet
		st := a.piStatus(det)
		out := map[string]any{"configured": cfg.Configured(), "base_url": cfg.BaseURL,
			"model": cfg.Model, "cheap_model": cfg.CheapModel, "thinking": cfg.Thinking,
			"insecure": cfg.InsecureSkipVerify, "key_set": keySet, "key_masked": maskKey(key),
			"pi": st.Installed, "pi_status": st, "pi_path": st.Path, "pi_source": st.Source,
			"pi_configured_path": st.ConfiguredPath, "pi_env_path": st.EnvPath,
			"pi_searched_paths": st.SearchedPaths,
			"demo":              st.Demo, "demo_reason_code": st.ReasonCode, "demo_reason": st.Reason,
			"source": a.aiSource(), "ai_configured": a.aiConfigured(), "transport": a.transport(),
			"existing": det}
		if a.store.State.ExistingPi != nil {
			out["existing_selection"] = deepCopy(a.store.State.ExistingPi)
		}
		writeJSON(w, 200, out)
	case strings.HasPrefix(path, "setup/") && r.Method == "POST":
		var body struct {
			URL           string `json:"url"`
			Key           string `json:"key"`
			Model         string `json:"model"`
			Cheap         string `json:"cheap_model"`
			Thinking      string `json:"thinking"`
			Insecure      bool   `json:"insecure"`
			Provider      string `json:"provider"`
			CheapProvider string `json:"cheap_provider"`
			UsePiDefault  bool   `json:"use_pi_default"`
			Path          string `json:"path"`
			Clear         bool   `json:"clear"`
			Preset        string `json:"preset"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		action := strings.TrimPrefix(path, "setup/")
		// Network actions run WITHOUT a.mu; snapshot key/config first.
		var key string
		var cfgSnap *LiteLLMConfig
		// Stored key is only reused for the same host it was stored
		// for; the target is the URL being tested/saved (or the
		// configured URL for test-message with no URL given).
		targetURL := body.URL
		if setupNet {
			a.mu.Lock()
			cfgSnap, _, _ = a.effectiveLiteLLM()
			if targetURL == "" && cfgSnap != nil {
				targetURL = cfgSnap.BaseURL
			}
			key = a.resolveSetupKey(body.Key, targetURL)
			a.mu.Unlock()
		} else {
			key = a.resolveSetupKey(body.Key, targetURL)
		}
		switch action {
		case "acp-preset":
			if !validACPPreset(body.Preset) {
				writeJSON(w, 400, map[string]any{"ok": false, "error": "preset 必須是 pi/claude/codex/opencode"})
				return
			}
			a.store.State.ACPPreset = body.Preset
			a.store.Save()
			writeJSON(w, 200, map[string]any{"ok": true, "transport": a.transport()})
		case "pi-path":
			target := body.Path
			if body.Clear {
				target = "clear"
			}
			st, err := a.setPiPath(target)
			if err != nil {
				writeJSON(w, 400, map[string]any{"ok": false, "error": err.Error(), "pi_status": st})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "pi_status": st,
				"existing": a.detectExistingPi(true)})
		case "use-existing":
			sel := &ExistingPiSelection{Provider: body.Provider, Model: body.Model,
				CheapProvider: body.CheapProvider, CheapModel: body.Cheap,
				Thinking: body.Thinking, UsePiDefault: body.UsePiDefault}
			if err := a.useExistingPi(sel); err != nil {
				writeJSON(w, 400, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "source": "existing-pi", "selection": sel})
		case "refresh-models":
			writeJSON(w, 200, map[string]any{"ok": true, "existing": a.detectExistingPi(true)})
		case "test":
			models, err := fetchLiteLLMModels(body.URL, key, body.Insecure)
			if err != nil {
				writeJSON(w, 200, map[string]any{"ok": false, "error": redactExact(err.Error(), key)})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "models": models})
		case "save":
			cfg := &LiteLLMConfig{BaseURL: body.URL, Model: strings.TrimSpace(body.Model),
				CheapModel: strings.TrimSpace(body.Cheap), Thinking: parseThinking(body.Thinking),
				InsecureSkipVerify: body.Insecure}
			if key == "" {
				writeJSON(w, 400, map[string]any{"error": "需要 API Key。請向公司 IT 索取金鑰再填入。"})
				return
			}
			if err := a.saveLiteLLM(cfg, key); err != nil {
				writeJSON(w, 400, map[string]any{"error": redactExact(err.Error(), key)})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "base_url": cfg.BaseURL, "model": cfg.Model,
				"cheap_model": cfg.CheapModel, "thinking": cfg.Thinking, "key_masked": maskKey(key)})
		case "test-message":
			cfg := cfgSnap
			urlIn, model := body.URL, strings.TrimSpace(body.Model)
			if urlIn == "" {
				urlIn = cfg.BaseURL
			}
			if model == "" {
				model = cfg.Model
			}
			reply, err := testLiteLLMMessage(urlIn, key, model, body.Insecure || cfg.InsecureSkipVerify)
			if err != nil {
				writeJSON(w, 200, map[string]any{"ok": false, "error": redactExact(err.Error(), key)})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "reply": reply, "model": model})
		case "remove":
			if a.aiSource() == "existing-pi" {
				a.store.State.ExistingPi = nil
				a.store.State.AISource = ""
				a.store.Audit("setup.existing_pi.remove", "")
				if err := a.store.Save(); err != nil {
					writeJSON(w, 400, map[string]any{"error": err.Error()})
					return
				}
				writeJSON(w, 200, map[string]any{"ok": true})
				return
			}
			if err := a.removeLiteLLM(); err != nil {
				writeJSON(w, 400, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true})
		default:
			writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
		}
	case strings.HasPrefix(path, "bot-share/") && r.Method == "POST":
		var body struct {
			BotIDs        []string `json:"bot_ids"`
			GroupID       string   `json:"group_id"`
			Author        string   `json:"author"`
			IncludeMemory bool     `json:"include_memory"`
			SkillIDs      []string `json:"skill_ids"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		pack, redactions, err := a.buildSharePackOpts(body.BotIDs, body.GroupID, body.Author, body.IncludeMemory, body.SkillIDs)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		if strings.TrimPrefix(path, "bot-share/") == "preview" {
			writeJSON(w, 200, summarizePack(pack, redactions))
			return
		}
		code, err := pack.code()
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
			return
		}
		a.store.Audit("bot.share.web", fmt.Sprintf("kind=%s bots=%d redactions=%d", pack.Kind, len(pack.Bots), len(redactions)))
		writeJSON(w, 200, map[string]any{
			"ok": true, "filename": pack.filename(), "content": string(pack.bytes()),
			"code": code, "summary": summarizePack(pack, redactions),
		})
	case strings.HasPrefix(path, "bot-import/") && r.Method == "POST":
		var body struct {
			Content string `json:"content"`
			Mode    string `json:"mode"`
			BotID   string `json:"bot_id"`
		}
		json.NewDecoder(io.LimitReader(r.Body, maxShareBytes*2)).Decode(&body)
		action := strings.TrimPrefix(path, "bot-import/")
		if action == "restore" {
			ts, err := a.restoreBotBackup(body.BotID)
			if err != nil {
				writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "bot_id": body.BotID, "backup": ts,
				"message": "已還原備份（" + ts + "），目前版本也已先備份。"})
			return
		}
		pack, redactions, err := parseShareInput(a, body.Content)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		if action == "preview" {
			writeJSON(w, 200, a.previewImport(pack, redactions))
			return
		}
		if action == "apply" {
			res, err := a.applyImport(pack, body.Mode)
			if err != nil {
				writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "result": res})
			return
		}
		writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
	case path == "upload" && r.Method == "POST":
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			writeJSON(w, 400, map[string]any{"error": "上傳格式錯誤或檔案太大（上限 20MB）"})
			return
		}
		defer r.MultipartForm.RemoveAll()
		file, header, err := r.FormFile("file")
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": "沒有收到檔案"})
			return
		}
		defer file.Close()
		if header.Size > maxUploadBytes {
			writeJSON(w, 413, map[string]any{"error": "檔案太大（上限 20MB）"})
			return
		}
		dir := filepath.Join(a.store.Home, "attachments")
		os.MkdirAll(dir, 0o700)
		name := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
		name = strings.Map(func(r rune) rune {
			if r < 0x20 || r == 0x7f {
				return '_'
			}
			return r
		}, name)
		if name == "" || name == "." || name == ".." {
			name = "attachment"
		}
		dest, cerr := containedJoin(dir, fmt.Sprintf("%d-%s-%s", time.Now().Unix(), newToken()[:8], name))
		if cerr != nil {
			writeJSON(w, 400, map[string]any{"error": "檔名不合法"})
			return
		}
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		written, copyErr := io.Copy(out, io.LimitReader(file, maxUploadBytes+1))
		out.Close()
		if copyErr != nil || written > maxUploadBytes {
			os.Remove(dest)
			writeJSON(w, 413, map[string]any{"error": "檔案太大（上限 20MB）"})
			return
		}
		vision, model := a.visionState()
		meta := describeAttachment(dest, vision)
		writeJSON(w, 200, map[string]any{"path": dest, "name": name, "meta": meta, "vision": vision, "model": model})
	default:
		writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
	}
}

// ---------- first-run welcome (server-side flag, no localStorage) ----------

func (a *app) welcomeDismissed() bool {
	_, err := os.Stat(filepath.Join(a.store.Home, "welcome-dismissed.txt"))
	return err == nil
}

func (a *app) dismissWelcome() {
	_ = os.WriteFile(filepath.Join(a.store.Home, "welcome-dismissed.txt"), []byte("dismissed\n"), 0o644)
}

func statusZh(s string) string {
	switch s {
	case "Completed":
		return "完成"
	case "Running", "Queued", "Ready":
		return "工作中"
	case "WaitingForHuman", "Paused":
		return "需要你核准"
	case "Failed":
		return "失敗"
	case "Cancelled":
		return "已取消"
	case "Verifying":
		return "驗證中"
	}
	return s
}

func botEmoji(id string) string {
	m := map[string]string{
		"assistant": "🐱", "architect": "🏗️", "uiux-designer": "🎨",
		"frontend-engineer": "🖥️", "python-engineer": "🐍", "java-engineer": "☕",
		"airflow-engineer": "🌬️", "jira-pm": "📋", "weekly-reporter": "📰",
		"code-reviewer": "🔍", "verification-engineer": "✅", "automation": "⏰",
		"chief-of-staff": "🧭", "incident-doctor": "🐛", "meeting-assistant": "📋", "pr-reviewer": "🔄", "cat-helper": "🐱",
	}
	if e, ok := m[id]; ok {
		return e
	}
	return "🤖"
}
