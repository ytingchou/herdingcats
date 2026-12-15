package core

// Local web UI (v0.3 ease layer): for colleagues who dislike terminals.
// Go stdlib net/http + embedded HTML/CSS/JS, zero deps, no Electron.
// Loopback-only by default, one-time token required for page + API.

import (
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
	a.markInterruptedGoals()
	a.markInterruptedSessions()
	a.startTriggerLoop() // triggers run while web UI is open
	ws := &webServer{app: a, token: token}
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
	return srv.Serve(ln)
}

func (ws *webServer) authorized(r *http.Request) bool {
	if r.Header.Get("X-HC-Token") == ws.token {
		return true
	}
	return r.URL.Query().Get("token") == ws.token
}

func (ws *webServer) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", ws.page)
	mux.HandleFunc("/api/", ws.api)
	return mux
}

func (ws *webServer) page(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if !ws.authorized(r) {
		http.Error(w, "需要 token：請用 herdingcats open 印出的完整連結開啟。", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, webHTML)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

type askRequest struct {
	Text        string   `json:"text"`
	Bot         string   `json:"bot"`
	Group       string   `json:"group"`
	Attachments []string `json:"attachments"`
	Chief       bool     `json:"chief"` // 交給統籌 Chief of Staff 分派
}

func (ws *webServer) api(w http.ResponseWriter, r *http.Request) {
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
	// Async jobs + SSE manage their own locking (never hold a.mu while streaming).
	if path == "jobs" || strings.HasPrefix(path, "jobs/") {
		ws.jobsAPI(w, r, path)
		return
	}
	if path == "team" || strings.HasPrefix(path, "team/") {
		ws.teamAPI(w, r, path)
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
	// Sync ask/chat/group execute tasks, which lock a.mu in segments.
	syncExec := (path == "ask" || path == "chat" || path == "group") && r.Method == "POST"
	if !syncExec {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	switch {
	case path == "health" && r.Method == "GET":
		a.syncInbox()
		open, failed, running := 0, 0, 0
		for _, it := range a.store.State.Inbox {
			if it.Status == "open" {
				open++
			}
		}
		for _, t := range a.store.State.Tasks {
			if t.Status == "Failed" {
				failed++
			}
			if t.Status == "Running" || t.Status == "Queued" {
				running++
			}
		}
		bots, _ := LoadBots(a.store.Home)
		writeJSON(w, 200, map[string]any{"ok": open == 0 && failed == 0, "inbox_open": open,
			"failed": failed, "running": running, "bots": len(bots),
			"pi": PiCapability().Installed, "herdr": HerdrCapability().Installed,
			"ai_source": a.aiSource(), "ai_configured": a.aiConfigured(),
			"existing_pi_configured": detectPiFiles().Configured,
			"demo":                   !(PiCapability().Installed && a.aiConfigured()),
			"litellm":                func() bool { c, _, _ := a.effectiveLiteLLM(); return c.Configured() }(),
			"patience":               firstNonEmpty(a.store.State.Patience, "normal"),
			"project": func() string {
				if p := a.currentProject(); p != nil {
					return p.Name
				}
				return ""
			}(),
			"triggers_enabled": func() int {
				n := 0
				for _, t := range a.store.State.Triggers {
					if t.Enabled {
						n++
					}
				}
				return n
			}()})
	case path == "bots" && r.Method == "GET":
		bots, _ := LoadBots(a.store.Home)
		type row struct {
			ID, Name, Role, Description, Emoji, Color, Tone, Trust string
		}
		var rows []row
		for _, b := range bots {
			rows = append(rows, row{b.ID, b.Name, b.Role, b.Description, botEmojiFor(b), botColorFor(b), b.Tone, a.trustLevel(b.ID)})
		}
		writeJSON(w, 200, rows)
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
		diff := ""
		if t.Worktree != "" && !t.WorktreeRemoved {
			diff, _ = gitRun(t.Worktree, "diff", t.BaseCommit)
		}
		writeJSON(w, 200, map[string]any{"task": t, "diff": truncate(diff, 20000), "evidence_label": evidenceLabel(t)})
	case path == "inbox" && r.Method == "GET":
		a.syncInbox()
		inbox := a.store.State.Inbox
		if inbox == nil {
			inbox = []*InboxItem{}
		}
		writeJSON(w, 200, inbox)
	case strings.HasPrefix(path, "inbox/") && r.Method == "POST":
		parts := strings.Split(strings.TrimPrefix(path, "inbox/"), "/")
		if len(parts) != 2 {
			writeJSON(w, 400, map[string]any{"error": "格式錯誤"})
			return
		}
		var body struct {
			Answer string `json:"answer"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		args := []string{parts[1], parts[0]}
		if parts[1] == "answer" {
			args = append(args, body.Answer)
		}
		// reuse CLI inbox logic, capturing output
		var buf strings.Builder
		old := a.out
		a.out = &buf
		err := a.cmdInbox(args)
		a.out = old
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "message": strings.TrimSpace(buf.String())})
	case (path == "ask" || path == "chat" || path == "group") && r.Method == "POST":
		var req askRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil || strings.TrimSpace(req.Text) == "" {
			writeJSON(w, 400, map[string]any{"error": "請輸入想請 Bot 幫忙的事"})
			return
		}
		text := req.Text
		if len(req.Attachments) > 0 {
			text += "\n\n[附件檔案，請讀取這些路徑作為上下文]\n" + strings.Join(req.Attachments, "\n")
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
		opts := execOptions{source: "web", route: "cheap-first", useCurrentProject: true}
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
		writeJSON(w, 200, map[string]any{"task": t, "routed_to": label, "bot": bot.ID,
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
	case path == "welcome" && r.Method == "GET":
		type prow struct{ Name, Label, Desc string }
		labels := map[string]string{"frontend-dev": "🖥️ 前端", "java-dev": "☕ Java", "python-dev": "🐍 Python", "data": "🌬️ 資料", "pm": "📋 PM", "full-team": "👥 全團隊"}
		var rows []prow
		for _, pr := range presets {
			rows = append(rows, prow{pr.Name, labels[pr.Name], pr.DescZh})
		}
		det := a.detectExistingPi(false)
		writeJSON(w, 200, map[string]any{
			"show":      !a.welcomeDismissed() && (len(a.store.State.Tasks) == 0 || !a.aiConfigured()),
			"pi":        PiCapability().Installed,
			"litellm":   func() bool { c, _, _ := a.effectiveLiteLLM(); return c.Configured() }(),
			"ai_source": a.aiSource(), "ai_configured": a.aiConfigured(),
			"existing_pi": map[string]any{"configured": det.Configured, "summary": det.summaryZh(),
				"default_provider": det.DefaultProvider, "default_model": det.DefaultModel},
			"demo":    !(PiCapability().Installed && a.aiConfigured()),
			"presets": rows,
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
	case path == "setup" && r.Method == "GET":
		cfg, key, keySet := a.effectiveLiteLLM()
		det := a.detectExistingPi(r.URL.Query().Get("refresh") == "1")
		out := map[string]any{"configured": cfg.Configured(), "base_url": cfg.BaseURL,
			"model": cfg.Model, "cheap_model": cfg.CheapModel, "thinking": cfg.Thinking,
			"insecure": cfg.InsecureSkipVerify, "key_set": keySet, "key_masked": maskKey(key),
			"pi": PiCapability().Installed, "source": a.aiSource(), "ai_configured": a.aiConfigured(),
			"existing": det}
		if a.store.State.ExistingPi != nil {
			out["existing_selection"] = a.store.State.ExistingPi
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
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		key := a.resolveSetupKey(body.Key)
		action := strings.TrimPrefix(path, "setup/")
		switch action {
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
			cfg, _, _ := a.effectiveLiteLLM()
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
		r.ParseMultipartForm(20 << 20)
		file, header, err := r.FormFile("file")
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": "沒有收到檔案"})
			return
		}
		defer file.Close()
		dir := filepath.Join(a.store.Home, "attachments")
		os.MkdirAll(dir, 0o755)
		name := filepath.Base(header.Filename)
		name = strings.ReplaceAll(name, "/", "_")
		dest := filepath.Join(dir, fmt.Sprintf("%d-%s", time.Now().Unix(), name))
		out, err := os.Create(dest)
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		io.Copy(out, io.LimitReader(file, 20<<20))
		out.Close()
		writeJSON(w, 200, map[string]any{"path": dest, "name": name})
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
		"chief-of-staff": "🧭", "incident-doctor": "🐛", "meeting-assistant": "📋", "pr-reviewer": "🔄",
	}
	if e, ok := m[id]; ok {
		return e
	}
	return "🤖"
}
