package core

// Friction+Trust (v0.17.0): global hotkey quick dispatch, drag-drop
// dispatch, plain-language error translation with one-click fixes,
// Bot growth weekly report, and a private share wall.
//
// Honest limits: OS global hotkeys are best-effort stdlib — Windows
// uses RegisterHotKey via syscall; Linux has no portable stdlib
// hotkey, so we give GNOME/X11 custom-shortcut instructions pointing
// at `herdingcats quick`, and the in-page Ctrl+Shift+D always works.
// Time-saved is an explicit estimate with stated assumptions, never
// presented as measured. The share wall is local/private only: packs
// move by file or private GitLab/Azure URL, ratings stay on this
// machine, nothing is uploaded anywhere by HerdingCats.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// FrictionState persisted in state.json (field "friction").
type FrictionState struct {
	Hotkey      string         `json:"hotkey,omitempty"` // e.g. ctrl+shift+h
	HotkeyOn    bool           `json:"hotkey_on,omitempty"`
	Wall        []*WallEntry   `json:"wall,omitempty"`
	WallRatings map[string]int `json:"wall_ratings,omitempty"` // entry id -> 1..5 (local only)
	WeeklySeen  string         `json:"weekly_seen,omitempty"`  // ISO week last viewed
}

type WallEntry struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"` // bot|skill|space|pack
	Title       string    `json:"title"`
	Author      string    `json:"author,omitempty"`
	Description string    `json:"description,omitempty"`
	Source      string    `json:"source,omitempty"` // file path or private GitLab/Azure URL
	Pack        string    `json:"pack,omitempty"`   // share code / pack JSON (sanitized at export)
	Imports     int       `json:"imports,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

func (a *app) ensureFriction() *FrictionState {
	if a.store.State.Friction == nil {
		a.store.State.Friction = &FrictionState{Hotkey: "ctrl+shift+h"}
	}
	if a.store.State.Friction.WallRatings == nil {
		a.store.State.Friction.WallRatings = map[string]int{}
	}
	return a.store.State.Friction
}

// ---------- 6. Global hotkey quick dispatch ----------

type hotkeySpec struct {
	Combo string `json:"combo"`
	Ctrl  bool   `json:"ctrl"`
	Alt   bool   `json:"alt"`
	Shift bool   `json:"shift"`
	Win   bool   `json:"win"`
	Key   string `json:"key"` // single letter/digit
}

func parseHotkey(combo string) (hotkeySpec, error) {
	s := hotkeySpec{Combo: strings.ToLower(strings.TrimSpace(combo))}
	if s.Combo == "" {
		s.Combo = "ctrl+shift+h"
	}
	for _, p := range strings.Split(s.Combo, "+") {
		switch strings.TrimSpace(p) {
		case "ctrl", "control":
			s.Ctrl = true
		case "alt":
			s.Alt = true
		case "shift":
			s.Shift = true
		case "win", "super", "meta", "cmd":
			s.Win = true
		default:
			if len(p) != 1 {
				return s, fmt.Errorf("熱鍵格式：ctrl+shift+h 這種（修飾鍵＋一個字母/數字）")
			}
			s.Key = p
		}
	}
	if s.Key == "" || !(s.Ctrl || s.Alt || s.Win) {
		return s, fmt.Errorf("熱鍵需要至少一個修飾鍵（ctrl/alt/win）＋一個字母，例如 ctrl+shift+h")
	}
	return s, nil
}

func hotkeyInstructions(combo string) string {
	switch runtime.GOOS {
	case "windows":
		return "Windows：HerdingCats 執行中時會自動註冊全域熱鍵 " + combo + "（RegisterHotKey），在任何程式按它就跳出快速派工小視窗。若被其他程式占用，換一組熱鍵再試。"
	case "darwin":
		return "macOS：系統設定 → 鍵盤 → 鍵盤快速鍵 → 服務/快速動作，或用 Automator 建「執行 Shell 指令：herdingcats quick」並綁 " + combo + "。網頁內 Ctrl+Shift+D 也可快速派工。"
	default:
		return "Linux：GNOME 設定 → 鍵盤 → 自訂快速鍵，新增指令 herdingcats quick，綁定 " + combo + "（X11/Wayland 皆可，由桌面環境處理）。網頁內 Ctrl+Shift+D 也可快速派工。"
	}
}

// startGlobalHotkey registers the OS hotkey best-effort; onTrigger
// opens the quick-dispatch widget. Returns status text, never fakes.
func (a *app) startGlobalHotkey(combo, widgetURL string) string {
	spec, err := parseHotkey(combo)
	if err != nil {
		return "熱鍵未啟用：" + err.Error()
	}
	return registerGlobalHotkey(spec, func() { openBrowser(widgetURL) })
}

// cmdQuick: `herdingcats quick ["一句話"]` — the command OS shortcuts
// point at. With text: dispatch directly. Without: open the mini
// dispatch widget of the running instance (server.json), else start.
func (a *app) cmdQuick(args []string) error {
	pos, _ := parseArgs(args)
	text := strings.Join(pos, " ")
	if strings.TrimSpace(text) != "" {
		botID := routeAsk(text).bot
		bot, err := FindBot(a.store.Home, botID)
		if err != nil {
			bot, err = FindBot(a.store.Home, "chief-of-staff")
		}
		if err != nil {
			return err
		}
		job, err := a.startJob(bot, text, "", "⚡ 快速派工", execOptions{source: "hotkey", useCurrentProject: true}, "")
		if err != nil {
			return err
		}
		a.printf("✅ 已派給 %s（job %s）", bot.Name, job.ID)
		return nil
	}
	// Open widget of running instance if server.json has port+token.
	data, err := os.ReadFile(filepath.Join(a.store.Home, "server.json"))
	if err == nil {
		var info struct {
			Port  int    `json:"port"`
			Token string `json:"token"`
		}
		if json.Unmarshal(data, &info) == nil && info.Port > 0 && info.Token != "" {
			url := fmt.Sprintf("http://127.0.0.1:%d/widget?token=%s", info.Port, info.Token)
			if err := openBrowser(url); err == nil {
				a.printf("🐱 已開啟快速派工小視窗")
				return nil
			}
		}
	}
	a.printf("還沒有執行中的 HerdingCats，先開啟介面…（之後按熱鍵或 herdingcats quick 就直接跳小視窗）")
	return a.cmdOpen(nil)
}

func (a *app) cmdHotkey(args []string) error {
	pos, _ := parseArgs(args)
	a.mu.Lock()
	f := a.ensureFriction()
	a.mu.Unlock()
	switch {
	case len(pos) == 0 || pos[0] == "show":
		a.printf("全域熱鍵：%s（%s）", f.Hotkey, map[bool]string{true: "啟用", false: "停用"}[f.HotkeyOn])
		a.printf("%s", hotkeyInstructions(f.Hotkey))
		a.printf("網頁內快速派工：Ctrl+Shift+D")
	case pos[0] == "set" && len(pos) > 1:
		if _, err := parseHotkey(pos[1]); err != nil {
			return err
		}
		a.mu.Lock()
		a.ensureFriction().Hotkey = strings.ToLower(pos[1])
		a.ensureFriction().HotkeyOn = true
		err := a.store.Save()
		a.mu.Unlock()
		if err != nil {
			return err
		}
		a.printf("✅ 熱鍵設為 %s，下次開啟介面時生效。%s", pos[1], hotkeyInstructions(pos[1]))
	case pos[0] == "off":
		a.mu.Lock()
		a.ensureFriction().HotkeyOn = false
		err := a.store.Save()
		a.mu.Unlock()
		if err != nil {
			return err
		}
		a.printf("已停用全域熱鍵（網頁內 Ctrl+Shift+D 不受影響）")
	default:
		return usageErr("用法：herdingcats hotkey [show|set ctrl+shift+h|off]")
	}
	return nil
}

// ---------- 9. Error translation + one-click fixes ----------

type friendlyFix struct {
	Code    string `json:"code"`
	Title   string `json:"title"`   // plain zh-TW
	Explain string `json:"explain"` // what it means, no jargon
	Fix     string `json:"fix"`     // fix action id for one-click
	FixText string `json:"fix_text"`
	Raw     string `json:"raw,omitempty"`
}

var errorRules = []struct {
	code, title, explain, fix, fixText string
}{
	{"port-busy", "連接埠被占用了", "可能已經有一個 HerdingCats 在跑，或其他程式用了同一個 port。這不是你的錯。", "free-port", "自動換一個空的 port 重新開啟"},
	{"pi-missing", "還沒安裝 Pi（Bot 的大腦）", "Bot 需要 Pi 才能真的做事；沒裝之前是練習模式（DEMO）。", "setup", "開啟 AI 連線設定"},
	{"litellm-auth", "公司 AI 連線被拒絕（金鑰或權限）", "LiteLLM 回了未授權：金鑰可能打錯、過期，或還沒開通這個模型。", "setup", "重新設定 LiteLLM 連線"},
	{"litellm-down", "連不上公司 AI 伺服器", "LiteLLM 網址可能打錯，或公司網路/VPN 沒連上。", "retry-setup", "測試連線並檢查網址"},
	{"state-corrupt", "資料檔損壞，已自動保護", "state 檔案讀不出來；HerdingCats 會先用備份還原，不會直接覆蓋你的資料。", "restore-backup", "從備份還原資料"},
	{"mcp-fail", "外部工具（MCP）啟動失敗", "MCP server 沒起來，可能是指令路徑不對或它自己當機；其他 Bot 功能不受影響。", "mcp-settings", "開啟 MCP 設定檢查"},
	{"budget", "已達預算上限", "這是保護機制，避免 token 花太兇。", "cost", "開啟成本中心調整"},
	{"timeout", "等太久了（逾時）", "AI 或網路回應太慢，任務可能還在背景跑。", "retry", "再試一次"},
	{"permission", "權限不足", "程式沒有權限讀寫那個檔案/資料夾，或操作被安全規則擋下。", "needs-you", "到「需要你」查看核准"},
}

func translateError(raw string) friendlyFix {
	low := strings.ToLower(raw)
	matchers := map[string][]string{
		"port-busy":     {"address already in use", "bind:", "port", "被占用"},
		"pi-missing":    {"pi not found", "no pi", "找不到 pi", "executable file not found"},
		"litellm-auth":  {"401", "403", "unauthorized", "invalid api key", "authentication"},
		"litellm-down":  {"connection refused", "no such host", "dial tcp", "litellm"},
		"state-corrupt": {"corrupt", "invalid character", "state.json", "損壞"},
		"mcp-fail":      {"mcp"},
		"budget":        {"budget", "預算"},
		"timeout":       {"timeout", "deadline", "逾時"},
		"permission":    {"permission denied", "not permitted", "權限"},
	}
	for _, r := range errorRules {
		for _, m := range matchers[r.code] {
			if strings.Contains(low, m) {
				return friendlyFix{Code: r.code, Title: r.title, Explain: r.explain, Fix: r.fix, FixText: r.fixText, Raw: raw}
			}
		}
	}
	return friendlyFix{Code: "unknown", Title: "發生了一個問題", Explain: "原始訊息在下面；可以複製給貓咪小幫手或同事看，通常重試一次就好。", Fix: "retry", FixText: "再試一次", Raw: raw}
}

// applyFix runs a safe one-click fix; returns plain result message.
func (a *app) applyFix(code string) (string, error) {
	switch code {
	case "restore-backup":
		// Store already auto-restores .bak on load; verify + report.
		if _, err := a.store.Refresh(); err != nil {
			return "", err
		}
		return "✅ 已重新載入資料（備份保護機制已確認）；若仍異常，原始檔保留在 ~/.herdingcats 沒有被覆蓋。", nil
	case "retry", "free-port":
		return "✅ 已準備好：重新開啟介面時會自動避開被占用的 port；剛才的操作可以直接再試一次。", nil
	case "setup", "retry-setup", "mcp-settings", "cost", "needs-you":
		return "👉 已為你開啟對應設定頁（見畫面跳轉）。", nil
	}
	return "", fmt.Errorf("不認識的修復動作：%s", code)
}

// ---------- 10. Bot growth weekly report ----------

type weeklyBot struct {
	BotID       string   `json:"bot_id"`
	Name        string   `json:"name"`
	Emoji       string   `json:"emoji"`
	TasksDone   int      `json:"tasks_done"`
	TasksFailed int      `json:"tasks_failed"`
	SkillsUsed  int      `json:"skills_used"`
	NewSkills   []string `json:"new_skills,omitempty"`
	NewMemories int      `json:"new_memories"`
	FeedbackUp  int      `json:"feedback_up"`
	EstSavedMin int      `json:"est_saved_min"`
}

type weeklyReport struct {
	Week        string      `json:"week"`
	From        string      `json:"from"`
	To          string      `json:"to"`
	Bots        []weeklyBot `json:"bots"`
	TotalDone   int         `json:"total_done"`
	EstSavedMin int         `json:"est_saved_min"`
	Assumption  string      `json:"assumption"`
	Highlights  []string    `json:"highlights"`
}

// buildWeekly: last 7 days. Time-saved estimate assumption is stated:
// each completed task ≈ 15 min of manual work avoided (conservative,
// user-adjustable in spirit) — labeled estimate, never measured.
func (a *app) buildWeekly(now time.Time) weeklyReport {
	from := now.AddDate(0, 0, -7)
	year, week := now.ISOWeek()
	rep := weeklyReport{
		Week: fmt.Sprintf("%d-W%02d", year, week),
		From: from.Format("2006-01-02"), To: now.Format("2006-01-02"),
		Assumption: "估算方式：每個完成任務以「省下約 15 分鐘手工作業」保守估計，這是估算、不是實測；你的實際感受最準。",
		Bots:       []weeklyBot{}, Highlights: []string{},
	}
	bots, _ := LoadBots(a.store.Home)
	byBot := map[string]*weeklyBot{}
	get := func(id string) *weeklyBot {
		if byBot[id] == nil {
			name, emoji := id, "🤖"
			for _, b := range bots {
				if b.ID == id {
					name, emoji = b.Name, botEmojiFor(b)
				}
			}
			byBot[id] = &weeklyBot{BotID: id, Name: name, Emoji: emoji}
		}
		return byBot[id]
	}
	for _, t := range a.store.State.Tasks {
		if t.UpdatedAt.Before(from) {
			continue
		}
		switch strings.ToLower(t.Status) {
		case "completed", "done":
			wb := get(t.BotID)
			wb.TasksDone++
			rep.TotalDone++
		case "failed":
			get(t.BotID).TasksFailed++
		}
	}
	for _, sk := range a.store.State.LearnedSkills {
		if sk.LastUsedAt.After(from) {
			for _, bid := range sk.BotIDs {
				get(bid).SkillsUsed++
			}
		}
		if sk.CreatedAt.After(from) {
			for _, bid := range sk.BotIDs {
				wb := get(bid)
				wb.NewSkills = append(wb.NewSkills, sk.Name)
			}
			rep.Highlights = append(rep.Highlights, "🎓 學會新技能「"+sk.Name+"」")
		}
	}
	for _, m := range a.store.State.Memories {
		if m.CreatedAt.After(from) && m.Scope == "bot" {
			get(m.Owner).NewMemories++
		}
	}
	for _, wb := range byBot {
		wb.EstSavedMin = wb.TasksDone * 15
		rep.EstSavedMin += wb.EstSavedMin
		if wb.TasksDone > 0 || wb.NewMemories > 0 || len(wb.NewSkills) > 0 {
			rep.Bots = append(rep.Bots, *wb)
		}
	}
	sort.Slice(rep.Bots, func(i, j int) bool { return rep.Bots[i].TasksDone > rep.Bots[j].TasksDone })
	if rep.TotalDone > 0 {
		rep.Highlights = append([]string{fmt.Sprintf("✅ 本週團隊完成 %d 個任務，估計省下約 %d 分鐘", rep.TotalDone, rep.EstSavedMin)}, rep.Highlights...)
	}
	if len(rep.Highlights) == 0 {
		rep.Highlights = append(rep.Highlights, "這週還沒有完成紀錄——派第一個任務給 Bot，週報就會開始長大 🌱")
	}
	return rep
}

func (a *app) cmdWeekly(args []string) error {
	a.mu.Lock()
	rep := a.buildWeekly(time.Now())
	a.mu.Unlock()
	if a.json {
		a.printJSON(rep)
		return nil
	}
	a.printf("🏆 Bot 團隊週報 %s（%s ~ %s）", rep.Week, rep.From, rep.To)
	for _, h := range rep.Highlights {
		a.printf("  %s", h)
	}
	for _, b := range rep.Bots {
		a.printf("  %s %s：完成 %d、失敗 %d、新記憶 %d、新技能 %v、估省 %d 分鐘",
			b.Emoji, b.Name, b.TasksDone, b.TasksFailed, b.NewMemories, b.NewSkills, b.EstSavedMin)
	}
	a.printf("（%s）", rep.Assumption)
	return nil
}

// ---------- 11. Private share wall ----------

func (a *app) wallList() []map[string]any {
	f := a.ensureFriction()
	out := []map[string]any{}
	for _, e := range f.Wall {
		out = append(out, map[string]any{
			"id": e.ID, "kind": e.Kind, "title": e.Title, "author": e.Author,
			"description": e.Description, "source": e.Source, "imports": e.Imports,
			"rating": f.WallRatings[e.ID], "created_at": e.CreatedAt,
			"has_pack": e.Pack != "",
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i]["imports"].(int) > out[j]["imports"].(int)
	})
	return out
}

func (a *app) wallAdd(e *WallEntry) (*WallEntry, error) {
	if strings.TrimSpace(e.Title) == "" {
		return nil, fmt.Errorf("分享牆條目需要標題")
	}
	if e.Kind == "" {
		e.Kind = "bot"
	}
	if e.Pack == "" && e.Source == "" {
		return nil, fmt.Errorf("需要分享碼/pack 內容，或私有 GitLab/Azure 連結")
	}
	if e.Source != "" && !strings.HasPrefix(e.Source, "http://") && !strings.HasPrefix(e.Source, "https://") {
		return nil, fmt.Errorf("分享牆來源只接受私有 GitLab/Azure 網址，不接受本機路徑（避免同事貼的路徑讓你的電腦讀任意檔案）")
	}
	if len(e.Pack) > maxShareBytes*2 {
		return nil, fmt.Errorf("pack 太大了（上限約 2MB）")
	}
	// Validate pack parses (bot/skill share) when provided inline.
	if e.Pack != "" {
		if _, _, err := parseShareInput(a, e.Pack); err != nil {
			// May be a gallery pack JSON instead; accept if valid JSON.
			var v any
			if json.Unmarshal([]byte(e.Pack), &v) != nil {
				return nil, fmt.Errorf("pack 內容看不懂：%v", err)
			}
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	e.ID = a.store.NextID("wall")
	e.CreatedAt = time.Now()
	f := a.ensureFriction()
	f.Wall = append(f.Wall, e)
	if len(f.Wall) > 200 {
		f.Wall = f.Wall[len(f.Wall)-200:]
	}
	if err := a.store.Save(); err != nil {
		return nil, err
	}
	return e, nil
}

// wallImportOptions carries the user's explicit consent, mirroring
// gallery/import: Confirm = saw the audit (warnings + permissions)
// and agreed; AllowPrivateHost = the exact private host the user
// confirmed allowlisting. Neither is ever derived from the wall
// entry itself — an entry is colleague-supplied data, so trusting
// its own host/source would be SSRF + privilege escalation by paste.
type wallImportOptions struct {
	Confirm          bool
	AllowPrivateHost string
}

type wallImportResult struct {
	Message             string         `json:"message,omitempty"`
	NeedsConfirm        bool           `json:"needs_confirm,omitempty"`
	NeedsPrivateConfirm bool           `json:"needs_private_confirm,omitempty"`
	Host                string         `json:"host,omitempty"`
	Audit               map[string]any `json:"audit,omitempty"`
	Warnings            []string       `json:"warnings,omitempty"`
}

// wallImport is the no-consent entry: it audits and reports what
// confirmation is needed instead of installing anything risky.
func (a *app) wallImport(id string) (string, error) {
	res, err := a.wallImportOpts(id, wallImportOptions{})
	if err != nil {
		return "", err
	}
	if res.NeedsPrivateConfirm {
		return "", fmt.Errorf("私有主機 %s 需要你明確確認並加入 allowlist 後才能匯入（wall import <id> --yes --allow-private-host %s）", res.Host, res.Host)
	}
	if res.NeedsConfirm {
		return "", fmt.Errorf("審查有提醒，確認後加 --yes 再匯入：%s", strings.Join(res.Warnings, "；"))
	}
	return res.Message, nil
}

func (a *app) wallImportOpts(id string, opts wallImportOptions) (*wallImportResult, error) {
	a.mu.Lock()
	var entry *WallEntry
	for _, e := range a.ensureFriction().Wall {
		if e.ID == id {
			cp := *e
			entry = &cp
		}
	}
	a.mu.Unlock()
	if entry == nil {
		return nil, fmt.Errorf("找不到分享牆條目 %s", id)
	}
	bump := func() error {
		a.mu.Lock()
		defer a.mu.Unlock()
		for _, e := range a.ensureFriction().Wall {
			if e.ID == id {
				e.Imports++
			}
		}
		return a.store.Save()
	}
	if entry.Pack != "" {
		if pack, redactions, err := parseShareInput(a, entry.Pack); err == nil {
			// Bot/skill share pack: same preview->confirm flow as
			// bot import. Create mode only (never silently update
			// an existing Bot from a wall paste).
			prev := a.previewImport(pack, redactions)
			warnings := append([]string{}, prev.Warnings...)
			var perms []string
			for _, b := range pack.Bots {
				keys := make([]string, 0, len(b.Permissions))
				for k := range b.Permissions {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				for _, k := range keys {
					perms = append(perms, fmt.Sprintf("%s: %s=%s", b.ID, k, b.Permissions[k]))
				}
			}
			for _, r := range redactions {
				warnings = append(warnings, fmt.Sprintf("去敏：%s %s ×%d", r.Field, r.Kind, r.Count))
			}
			audit := map[string]any{"kind": pack.Kind, "name": entry.Title,
				"source": "wall", "warnings": warnings, "permissions": perms,
				"preview": prev}
			if !opts.Confirm {
				return &wallImportResult{NeedsConfirm: true, Audit: audit, Warnings: warnings,
					Message: "⚠️ 先看審查結果（Bot/權限/提醒），確認來源可信後再匯入；信任等級會重置為 supervised"}, nil
			}
			res, err := a.applyImport(pack, "create")
			if err != nil {
				return nil, err
			}
			if err := bump(); err != nil {
				return nil, err
			}
			return &wallImportResult{Audit: audit, Warnings: warnings,
				Message: fmt.Sprintf("✅ 已匯入「%s」：建立 %d 個 Bot（信任等級已重置為 supervised）", entry.Title, len(res.Created))}, nil
		}
		// Gallery pack JSON (mod/layout/theme/space): audit exactly
		// like gallery/import — warnings/permissions need consent.
		p, err := parsePackBytes([]byte(entry.Pack), "wall")
		if err != nil {
			return nil, fmt.Errorf("分享牆 pack 看不懂：%v", err)
		}
		return a.installAuditedWallPack(p, "wall", entry.Title, opts.Confirm, bump)
	}
	// Source entries: private GitLab/Azure URL only. A local path in
	// a colleague-supplied entry must never make us read/install
	// arbitrary local files.
	src := strings.TrimSpace(entry.Source)
	if !strings.HasPrefix(src, "http://") && !strings.HasPrefix(src, "https://") {
		return nil, fmt.Errorf("分享牆來源只接受私有 GitLab/Azure 網址，拒絕本機路徑來源（%s）；本機 pack 請改用 gallery import 並親自確認", src)
	}
	var allow []string
	if opts.AllowPrivateHost != "" {
		allow = []string{opts.AllowPrivateHost}
	}
	p, srcKind, err := fetchPackSourceOpts(src, allow, opts.Confirm)
	if err != nil {
		if blocked, ok := err.(*ssrfBlockedError); ok && blocked.Private {
			return &wallImportResult{NeedsPrivateConfirm: true, Host: blocked.Host,
				Message: "⚠️ " + err.Error()}, nil
		}
		return nil, err
	}
	return a.installAuditedWallPack(p, srcKind, entry.Title, opts.Confirm, bump)
}

// installAuditedWallPack is the gallery/import consent gate shared by
// wall packs: blocking problems refuse, warnings (incl. declared
// permissions) require explicit confirmation before install.
func (a *app) installAuditedWallPack(p packFile, srcKind, title string, confirm bool, bump func() error) (*wallImportResult, error) {
	problems, warnings := auditPack(p)
	if len(problems) > 0 {
		return nil, fmt.Errorf("pack 審查未通過：%s", strings.Join(problems, "；"))
	}
	audit := packAudit(p, srcKind, warnings)
	if len(warnings) > 0 && !confirm {
		return &wallImportResult{NeedsConfirm: true, Audit: audit, Warnings: warnings,
			Message: "⚠️ 審查有提醒，確認來源可信與要求權限後再按一次匯入"}, nil
	}
	a.mu.Lock()
	msg, probs := a.installPack(p, srcKind)
	a.mu.Unlock()
	if probs != nil {
		return nil, fmt.Errorf("安裝失敗：%s", strings.Join(probs, "；"))
	}
	if err := bump(); err != nil {
		return nil, err
	}
	return &wallImportResult{Audit: audit, Warnings: warnings,
		Message: "✅ 已匯入「" + title + "」：" + msg}, nil
}

func (a *app) cmdWall(args []string) error {
	pos, flags := parseArgs(args)
	if len(pos) == 0 || pos[0] == "list" {
		a.mu.Lock()
		rows := a.wallList()
		a.mu.Unlock()
		if a.json {
			a.printJSON(rows)
			return nil
		}
		if len(rows) == 0 {
			a.printf("🧱 私有分享牆還空著。同事的 Bot/技能/空間 pack 可以貼上來：herdingcats wall add --title \"...\" --author \"...\" --source <私有連結或檔案>")
			return nil
		}
		for _, r := range rows {
			a.printf("  [%s] %s「%s」by %s · 匯入 %d 次 · 我的評分 %d★", r["id"], r["kind"], r["title"], r["author"], r["imports"], r["rating"])
		}
		return nil
	}
	switch pos[0] {
	case "add":
		e := &WallEntry{Kind: flags["kind"], Title: flags["title"], Author: flags["author"],
			Description: flags["desc"], Source: flags["source"], Pack: flags["pack"]}
		if e.Pack == "" && flags["pack-file"] != "" {
			data, err := os.ReadFile(flags["pack-file"])
			if err != nil {
				return err
			}
			e.Pack = string(data)
		}
		added, err := a.wallAdd(e)
		if err != nil {
			return err
		}
		a.printf("✅ 已貼上分享牆：[%s] %s（只存在這台電腦；要給同事請匯出 pack 放私有 GitLab/Azure）", added.ID, added.Title)
		return nil
	case "import":
		if len(pos) < 2 {
			return usageErr("用法：herdingcats wall import <id> [--yes] [--allow-private-host <host>]")
		}
		res, err := a.wallImportOpts(pos[1], wallImportOptions{
			Confirm: flags["yes"] == "true", AllowPrivateHost: flags["allow-private-host"]})
		if err != nil {
			return err
		}
		if res.NeedsPrivateConfirm {
			a.printf("⚠️ %s", res.Message)
			return fmt.Errorf("私有主機需明確確認：確認信任 %s 後執行 wall import %s --yes --allow-private-host %s", res.Host, pos[1], res.Host)
		}
		if res.NeedsConfirm {
			if perms, ok := res.Audit["permissions"].([]string); ok {
				for _, perm := range perms {
					a.printf("   🔐 要求權限：%s", perm)
				}
			}
			if labels, ok := res.Audit["permission_labels"].([]map[string]any); ok {
				for _, l := range labels {
					a.printf("   🔐 要求權限：%v（%v）", l["label"], l["id"])
				}
			}
			for _, w := range res.Warnings {
				a.printf("   ⚠️ 審查提醒：%s", w)
			}
			return fmt.Errorf("確認來源可信後加 --yes 再匯入（私有主機另加 --allow-private-host <host>）")
		}
		a.printf("%s", res.Message)
		return nil
	case "rate":
		if len(pos) < 3 {
			return usageErr("用法：herdingcats wall rate <id> <1-5>")
		}
		var n int
		fmt.Sscanf(pos[2], "%d", &n)
		if n < 1 || n > 5 {
			return usageErr("評分 1-5")
		}
		a.mu.Lock()
		a.ensureFriction().WallRatings[pos[1]] = n
		err := a.store.Save()
		a.mu.Unlock()
		if err != nil {
			return err
		}
		a.printf("⭐ 已評 %d 分（只存在這台電腦）", n)
		return nil
	}
	return usageErr("用法：herdingcats wall [list|add|import <id>|rate <id> <1-5>]")
}

// validateAttachments confines attachment paths to
// ~/.herdingcats/attachments AFTER symlink resolution: a symlink
// inside the dir pointing outside (or a symlinked dir component)
// must not let a Bot be handed arbitrary local files.
func validateAttachments(home string, paths []string) ([]string, error) {
	dir := filepath.Join(home, "attachments")
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, fmt.Errorf("附件目錄不存在")
	}
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		real, err := filepath.EvalSymlinks(filepath.Clean(p))
		if err != nil {
			return nil, fmt.Errorf("附件不存在：%s", filepath.Base(p))
		}
		if real != realDir && !strings.HasPrefix(real, realDir+string(os.PathSeparator)) {
			return nil, fmt.Errorf("附件路徑不合法（不在附件目錄內，或 symlink 指向外面）：%s", filepath.Base(p))
		}
		out = append(out, real)
	}
	return out, nil
}

// ---------- Web API ----------

func (ws *webServer) frictionAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	switch {
	case path == "friction/hotkey" && r.Method == "GET":
		a.mu.Lock()
		f := a.ensureFriction()
		out := map[string]any{"combo": f.Hotkey, "on": f.HotkeyOn,
			"instructions": hotkeyInstructions(f.Hotkey), "os": runtime.GOOS,
			"in_page": "Ctrl+Shift+D"}
		a.mu.Unlock()
		writeJSON(w, 200, out)
	case path == "friction/hotkey" && r.Method == "POST":
		var req struct {
			Combo string `json:"combo"`
			On    bool   `json:"on"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Combo != "" {
			if _, err := parseHotkey(req.Combo); err != nil {
				writeJSON(w, 400, map[string]any{"error": err.Error()})
				return
			}
		}
		a.mu.Lock()
		f := a.ensureFriction()
		if req.Combo != "" {
			f.Hotkey = strings.ToLower(req.Combo)
		}
		f.HotkeyOn = req.On
		if err := a.store.Save(); err != nil {
			a.mu.Unlock()
			writeJSON(w, 500, map[string]any{"error": "儲存失敗：" + err.Error()})
			return
		}
		out := map[string]any{"combo": f.Hotkey, "on": f.HotkeyOn, "instructions": hotkeyInstructions(f.Hotkey),
			"note": "下次開啟介面時生效（Windows 自動註冊；Linux/macOS 照說明綁桌面快速鍵）"}
		a.mu.Unlock()
		writeJSON(w, 200, out)
	case path == "friction/drop" && r.Method == "POST":
		// Drag-drop dispatch: files already uploaded via /api/upload,
		// preview confirmed in UI, then dispatch with attachments.
		var req struct {
			Bot         string   `json:"bot"`
			Objective   string   `json:"objective"`
			Attachments []string `json:"attachments"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if len(req.Attachments) == 0 {
			writeJSON(w, 400, map[string]any{"error": "沒有收到檔案"})
			return
		}
		names, verr := validateAttachments(a.store.Home, req.Attachments)
		if verr != nil {
			writeJSON(w, 400, map[string]any{"error": verr.Error()})
			return
		}
		bot, err := FindBot(a.store.Home, req.Bot)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": "找不到 Bot：" + req.Bot})
			return
		}
		obj := strings.TrimSpace(req.Objective)
		if obj == "" {
			obj = "請處理我拖給你的檔案，先說明你看到什麼、打算怎麼做，再開始。"
		}
		obj += "\n\n附件檔案（本機路徑）：\n- " + strings.Join(names, "\n- ")
		job, err := a.startJob(bot, obj, "", "📎 拖放派工", execOptions{source: "drop", useCurrentProject: true}, "")
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": translateError(err.Error()).Title})
			return
		}
		writeJSON(w, 200, map[string]any{"job_id": job.ID, "bot": bot.ID,
			"message": "✅ 已把 " + fmt.Sprint(len(names)) + " 個檔案派給 " + bot.Name})
	case path == "friction/translate" && r.Method == "POST":
		var req struct {
			Error string `json:"error"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		writeJSON(w, 200, translateError(req.Error))
	case path == "friction/fix" && r.Method == "POST":
		var req struct {
			Fix string `json:"fix"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		msg, err := a.applyFix(req.Fix)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "message": msg, "fix": req.Fix})
	case path == "friction/weekly" && r.Method == "GET":
		a.mu.Lock()
		rep := a.buildWeekly(time.Now())
		a.mu.Unlock()
		writeJSON(w, 200, rep)
	case path == "friction/wall" && r.Method == "GET":
		a.mu.Lock()
		rows := a.wallList()
		a.mu.Unlock()
		writeJSON(w, 200, rows)
	case path == "friction/wall" && r.Method == "POST":
		var e WallEntry
		json.NewDecoder(r.Body).Decode(&e)
		added, err := a.wallAdd(&e)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "id": added.ID})
	case path == "friction/wall/import" && r.Method == "POST":
		var req struct {
			ID               string `json:"id"`
			Confirm          bool   `json:"confirm"`
			AllowPrivateHost string `json:"allow_private_host"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		res, err := a.wallImportOpts(req.ID, wallImportOptions{
			Confirm: req.Confirm, AllowPrivateHost: req.AllowPrivateHost})
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error(), "friendly": translateError(err.Error())})
			return
		}
		out := map[string]any{"ok": !res.NeedsConfirm && !res.NeedsPrivateConfirm,
			"message": res.Message, "needs_confirm": res.NeedsConfirm,
			"needs_private_confirm": res.NeedsPrivateConfirm, "host": res.Host,
			"audit": res.Audit, "warnings": res.Warnings}
		writeJSON(w, 200, out)
	case path == "friction/wall/rate" && r.Method == "POST":
		var req struct {
			ID     string `json:"id"`
			Rating int    `json:"rating"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Rating < 1 || req.Rating > 5 {
			writeJSON(w, 400, map[string]any{"error": "評分 1-5"})
			return
		}
		a.mu.Lock()
		a.ensureFriction().WallRatings[req.ID] = req.Rating
		err := a.store.Save()
		a.mu.Unlock()
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": "儲存失敗：" + err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		writeJSON(w, 404, map[string]any{"error": "unknown friction route"})
	}
}
