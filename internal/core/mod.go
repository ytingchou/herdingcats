package core

// Mod API: sandboxed JS panels.
//
// A mod is a folder HERDINGCATS_HOME/mods/<name>/ with mod.json (manifest:
// name/label/emoji/description/version/permissions/height) and main.js.
// Unlike herdr app mods (unsandboxed QuickJS with user permissions), a
// HerdingCats mod runs in a sandboxed iframe (sandbox="allow-scripts",
// no allow-same-origin) with a CSP of connect-src 'none': it cannot reach
// the network, the filesystem, cookies, or the parent page. The only way
// out is the host bridge: window.hc.call(method, params) posts a message
// to the host, the host validates the sender iframe and the mod's declared
// permissions, then calls POST /api/mods/<name>/call, which re-checks the
// permission server-side before doing anything. Permissions:
//
//	read:bots read:tasks read:inbox read:cost read:meetings
//	read:artifacts read:skills
//	action:approve action:chat action:meeting
//	storage (per-mod key/value, size-capped, in state)
//
// Install is consent: the gallery card / import audit lists the declared
// permissions (and JS audit warnings) before anything is written. Mods can
// be enabled/disabled, hot-reload on file change (etag poll), and mount in
// a layout as block "mod:<name>" or in the Gallery page's mod shelf.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ModManifest is mods/<name>/mod.json.
type ModManifest struct {
	Name        string   `json:"name"`
	Label       string   `json:"label,omitempty"`
	Emoji       string   `json:"emoji,omitempty"`
	Description string   `json:"description,omitempty"`
	Version     string   `json:"version,omitempty"`
	Author      string   `json:"author,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	Height      int      `json:"height,omitempty"` // px, clamped 120..900
}

var modPermissions = map[string]string{
	"read:bots":      "讀取 Bot 名單與狀態",
	"read:tasks":     "讀取任務清單",
	"read:inbox":     "讀取「需要你」待決事項",
	"read:cost":      "讀取成本中心用量",
	"read:meetings":  "讀取 Bot 會議紀錄",
	"read:artifacts": "讀取成果庫清單",
	"read:system":    "讀取本機 CPU/RAM 使用率",
	"read:litellm":   "讀取公司 LiteLLM 用量與週預算（金鑰不外洩）",
	"read:skills":    "讀取技能清單",
	"action:approve": "核准/拒絕待決事項",
	"action:chat":    "派工作給 Bot（開新任務）",
	"action:meeting": "召開 Bot 會議",
	"storage":        "在自己的小空間存資料（筆記、偏好）",
}

// modCallPermission maps a bridge method to the permission it needs.
var modCallPermission = map[string]string{
	"bots": "read:bots", "tasks": "read:tasks", "inbox": "read:inbox",
	"cost": "read:cost", "meetings": "read:meetings",
	"artifacts": "read:artifacts", "skills": "read:skills",
	"system": "read:system", "litellm.usage": "read:litellm",
	"approve": "action:approve", "chat": "action:chat",
	"meeting":     "action:meeting",
	"storage.get": "storage", "storage.set": "storage",
	"storage.delete": "storage", "storage.list": "storage",
}

func modsDir(home string) string { return filepath.Join(home, "mods") }

// validateModManifest returns every problem (honest list, not first-only).
func validateModManifest(m ModManifest) []string {
	var problems []string
	if !layoutNameRe.MatchString(m.Name) {
		problems = append(problems, fmt.Sprintf("name %q 不合法：只能小寫英數開頭，含 - _，最長 41 字", m.Name))
	}
	for field, s := range map[string]string{"label": m.Label, "description": m.Description, "author": m.Author} {
		if p := plainTextProblem(field, s); p != "" {
			problems = append(problems, p)
		}
	}
	for _, p := range m.Permissions {
		if _, ok := modPermissions[p]; !ok {
			problems = append(problems, fmt.Sprintf("權限 %q 不存在（可用：%s）", p, strings.Join(sortedModPermissions(), "、")))
		}
	}
	return problems
}

// modPermissionWarnings: read permissions are not harmless — they expose
// task objectives, inbox bodies, meeting decisions etc. to mod JS, so
// install-time audit warns about every declared permission, read or
// action, instead of only action:*.
func modPermissionWarnings(perms []string) []string {
	var out []string
	for _, perm := range perms {
		label := modPermissions[perm]
		switch {
		case strings.HasPrefix(perm, "action:"):
			out = append(out, "要求動作權限 "+perm+"（"+label+"）")
		case strings.HasPrefix(perm, "read:") && perm != "read:bots":
			// read:bots (names/roles) is low-sensitivity; inbox/tasks/
			// cost/meetings/artifacts expose private content.
			out = append(out, "要求讀取權限 "+perm+"（"+label+"；mod JS 將能看到這些內容）")
		case perm == "storage":
			out = append(out, "要求 storage 權限（"+label+"）")
		}
	}
	return out
}

func sortedModPermissions() []string {
	out := make([]string, 0, len(modPermissions))
	for p := range modPermissions {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func normalizeModManifest(m ModManifest) ModManifest {
	m.Label = truncateRunes(strings.TrimSpace(m.Label), 60)
	if m.Label == "" {
		m.Label = m.Name
	}
	m.Emoji = truncateRunes(strings.TrimSpace(m.Emoji), 4)
	if m.Emoji == "" {
		m.Emoji = "🧩"
	}
	m.Description = truncateRunes(strings.TrimSpace(m.Description), 200)
	m.Version = truncateRunes(strings.TrimSpace(m.Version), 20)
	m.Author = truncateRunes(strings.TrimSpace(m.Author), 60)
	if m.Height == 0 {
		m.Height = 320
	}
	m.Height = clampI(m.Height, 120, 900)
	seen := map[string]bool{}
	perms := []string{}
	for _, p := range m.Permissions {
		if !seen[p] {
			seen[p] = true
			perms = append(perms, p)
		}
	}
	sort.Strings(perms)
	m.Permissions = perms
	return m
}

func (m ModManifest) hasPermission(p string) bool {
	for _, x := range m.Permissions {
		if x == p {
			return true
		}
	}
	return false
}

// auditModJS scans mod code for things the sandbox blocks anyway; the
// warnings are shown at install time so a human can judge the source.
// This is a heuristic audit, not a proof — the iframe sandbox + CSP +
// server-side permission check are the actual boundary.
func auditModJS(js string) []string {
	var warnings []string
	checks := []struct{ needle, msg string }{
		{"fetch(", "呼叫 fetch（沙箱 CSP 會擋下網路請求）"},
		{"XMLHttpRequest", "使用 XMLHttpRequest（沙箱會擋）"},
		{"WebSocket", "使用 WebSocket（沙箱會擋）"},
		{"sendBeacon", "使用 navigator.sendBeacon（沙箱會擋）"},
		{"eval(", "使用 eval（動態執行程式碼，請人工確認來源）"},
		{"Function(", "使用 Function 建構子（動態執行程式碼）"},
		{"document.cookie", "讀取 document.cookie（沙箱無同源，讀不到）"},
		{"localStorage", "使用 localStorage（沙箱會擋；請改用 hc storage 權限）"},
		{"sessionStorage", "使用 sessionStorage（沙箱會擋）"},
		{"indexedDB", "使用 indexedDB（沙箱會擋）"},
		{"parent.", "存取 parent 視窗（沙箱跨源會擋；請用 window.hc.call）"},
		{"top.", "存取 top 視窗（沙箱跨源會擋）"},
		{"location.href", "試圖導航頁面（沙箱會擋）"},
		{"importScripts", "使用 importScripts（沙箱會擋）"},
		{"new Worker", "建立 Worker（沙箱會擋）"},
		{"http://", "含 http:// 網址（沙箱不能連網，僅供人工確認）"},
		{"https://", "含 https:// 網址（沙箱不能連網，僅供人工確認）"},
	}
	for _, c := range checks {
		if strings.Contains(js, c.needle) {
			warnings = append(warnings, c.msg)
		}
	}
	if len(js) > 512*1024 {
		warnings = append(warnings, "main.js 超過 512KB，偏大")
	}
	return warnings
}

// checkMod validates one mod folder and returns manifest, JS, problems,
// audit warnings. It never executes the JS.
func checkMod(dir string) (ModManifest, string, []string, []string) {
	var m ModManifest
	raw, err := os.ReadFile(filepath.Join(dir, "mod.json"))
	if err != nil {
		return m, "", []string{"找不到 mod.json（" + err.Error() + "）"}, nil
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return m, "", []string{"mod.json 解析失敗：" + err.Error()}, nil
	}
	problems := validateModManifest(m)
	jsRaw, err := os.ReadFile(filepath.Join(dir, "main.js"))
	if err != nil {
		problems = append(problems, "找不到 main.js")
		return normalizeModManifest(m), "", problems, nil
	}
	js := string(jsRaw)
	if strings.TrimSpace(js) == "" {
		problems = append(problems, "main.js 是空的")
	}
	return normalizeModManifest(m), js, problems, auditModJS(js)
}

func modETag(manifestRaw, js []byte) string {
	sum := sha256.Sum256(append(append([]byte{}, manifestRaw...), js...))
	return hex.EncodeToString(sum[:8])
}

// modInfo is one installed mod as the API/UI sees it.
func (a *app) modInfo(name string) (map[string]any, bool) {
	dir := filepath.Join(modsDir(a.store.Home), name)
	m, js, problems, warnings := checkMod(dir)
	if _, err := os.Stat(dir); err != nil {
		return nil, false
	}
	manifestRaw, _ := os.ReadFile(filepath.Join(dir, "mod.json"))
	enabled := true
	if a.store.State.ModEnabled != nil {
		if v, ok := a.store.State.ModEnabled[name]; ok {
			enabled = v
		}
	}
	perms := []map[string]any{}
	for _, p := range m.Permissions {
		perms = append(perms, map[string]any{"id": p, "label": modPermissions[p]})
	}
	return map[string]any{
		"name": name, "label": m.Label, "emoji": m.Emoji,
		"description": m.Description, "version": m.Version, "author": m.Author,
		"permissions": m.Permissions, "permission_labels": perms,
		"height": m.Height, "enabled": enabled,
		"valid": len(problems) == 0, "problems": problems, "warnings": warnings,
		"etag":   modETag(manifestRaw, []byte(js)),
		"source": gallerySourceOf(a.store.State.GalleryInstalled, "mod", name),
	}, true
}

func (a *app) modList() []map[string]any {
	entries, _ := os.ReadDir(modsDir(a.store.Home))
	out := []map[string]any{}
	for _, e := range entries {
		if !e.IsDir() || !layoutNameRe.MatchString(e.Name()) {
			continue
		}
		if info, ok := a.modInfo(e.Name()); ok {
			out = append(out, info)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["name"].(string) < out[j]["name"].(string) })
	return out
}

// installModFiles writes a validated mod into mods/<name>/ and enables it.
// Caller holds a.mu. Returns problems (nothing written) or nil.
func (a *app) installModFiles(m ModManifest, js, source string) []string {
	problems := validateModManifest(m)
	if strings.TrimSpace(js) == "" {
		problems = append(problems, "main.js 是空的")
	}
	if len(js) > 1024*1024 {
		problems = append(problems, "main.js 超過 1MB 上限")
	}
	if len(problems) > 0 {
		return problems
	}
	m = normalizeModManifest(m)
	dir := filepath.Join(modsDir(a.store.Home), m.Name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return []string{err.Error()}
	}
	raw, _ := json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "mod.json"), append(raw, '\n'), 0o600); err != nil {
		return []string{err.Error()}
	}
	if err := os.WriteFile(filepath.Join(dir, "main.js"), []byte(js), 0o600); err != nil {
		return []string{err.Error()}
	}
	if a.store.State.ModEnabled == nil {
		a.store.State.ModEnabled = map[string]bool{}
	}
	a.store.State.ModEnabled[m.Name] = true
	if source != "" {
		if a.store.State.GalleryInstalled == nil {
			a.store.State.GalleryInstalled = map[string]string{}
		}
		a.store.State.GalleryInstalled["mod:"+m.Name] = source
	}
	if err := a.store.Save(); err != nil {
		return []string{err.Error()}
	}
	a.store.Audit("mod.install", m.Name+" perms="+strings.Join(m.Permissions, ","))
	return nil
}

func (a *app) removeModLocked(name string) error {
	if !layoutNameRe.MatchString(name) {
		return fmt.Errorf("mod 名稱不合法：%s", name)
	}
	dir := filepath.Join(modsDir(a.store.Home), name)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	delete(a.store.State.ModEnabled, name)
	delete(a.store.State.ModStorage, name)
	delete(a.store.State.GalleryInstalled, "mod:"+name)
	if err := a.store.Save(); err != nil {
		return err
	}
	a.store.Audit("mod.remove", name)
	return nil
}

var (
	modActionLimiter  = newRateLimiter(10, time.Minute)
	modReadLimiter    = newRateLimiter(120, time.Minute)
	modStorageLimiter = newRateLimiter(60, time.Minute)
)

// modTriggeredItem reports whether an inbox item / candidate originated
// from work this same mod triggered (its chat job or meeting). A mod
// must never approve its own triggered work — that would defeat the
// human-approval gate it is supposed to sit behind.
func (a *app) modTriggeredItem(modName, id string) bool {
	origin := "mod:" + modName
	for _, c := range a.store.State.MemoryCandidates {
		if c.ID == id && c.TaskID != "" {
			if t := a.store.FindTask(c.TaskID); t != nil && t.Source == origin {
				return true
			}
		}
	}
	for _, it := range a.store.State.Inbox {
		if it.ID != id {
			continue
		}
		if it.TaskID != "" {
			if t := a.store.FindTask(it.TaskID); t != nil && t.Source == origin {
				return true
			}
		}
		if it.MeetingID != "" {
			for _, m := range a.store.State.Meetings {
				if m.ID == it.MeetingID && m.Source == origin {
					return true
				}
			}
		}
	}
	return false
}

// modCall executes one bridge method after the server-side permission
// check. This is the security boundary: the iframe can ask for anything,
// only declared permissions get through.
func (ws *webServer) modCall(name, method string, params map[string]any) (any, error) {
	a := ws.app
	perm, known := modCallPermission[method]
	if !known {
		return nil, fmt.Errorf("不認識的 mod 方法：%s", method)
	}
	a.mu.Lock()
	m, _, problems, _ := checkMod(filepath.Join(modsDir(a.store.Home), name))
	enabled := true
	if v, ok := a.store.State.ModEnabled[name]; ok {
		enabled = v
	}
	a.mu.Unlock()
	if len(problems) > 0 {
		return nil, fmt.Errorf("mod %s 有問題，已停用橋接：%s", name, strings.Join(problems, "；"))
	}
	if !enabled {
		return nil, fmt.Errorf("mod %s 目前停用中", name)
	}
	if !m.hasPermission(perm) {
		a.store.Audit("mod.denied", name+" "+method+" needs "+perm)
		return nil, fmt.Errorf("權限不足：mod %s 沒有宣告 %s（%s），已擋下", name, perm, modPermissions[perm])
	}
	// Rate limits per mod: actions are scarce, reads bounded, storage
	// writes bounded. A looping/hostile mod cannot spam jobs/approvals.
	limiter, class := modReadLimiter, "read"
	switch {
	case strings.HasPrefix(perm, "action:"):
		limiter, class = modActionLimiter, "action"
	case perm == "storage":
		limiter, class = modStorageLimiter, "storage"
	}
	if !limiter.allow(name + ":" + class) {
		a.store.Audit("mod.rate_limited", name+" "+method)
		return nil, fmt.Errorf("mod %s 呼叫太頻繁（%s 上限 %d/分鐘），稍後再試", name, class, limiter.limit)
	}
	str := func(k string) string {
		if v, ok := params[k].(string); ok {
			return v
		}
		return ""
	}
	switch method {
	case "bots":
		a.mu.Lock()
		defer a.mu.Unlock()
		home := a.buildHome()
		stateByBot := map[string]string{}
		for _, b := range home.Bots {
			stateByBot[b.ID] = b.State
		}
		bots, _ := LoadBots(a.store.Home)
		out := []map[string]any{}
		for _, b := range bots {
			out = append(out, map[string]any{"id": b.ID, "name": b.Name,
				"emoji": botEmojiFor(b), "role": b.Role, "state": stateByBot[b.ID],
				"trust": a.trustLevel(b.ID)})
		}
		return out, nil
	case "tasks":
		a.mu.Lock()
		defer a.mu.Unlock()
		out := []map[string]any{}
		tasks := a.store.State.Tasks
		for i := len(tasks) - 1; i >= 0 && len(out) < 50; i-- {
			t := tasks[i]
			out = append(out, map[string]any{"id": t.ID, "bot": t.BotID,
				"objective": truncateRunes(t.Objective, 120), "status": t.Status,
				"branch": t.Branch, "worktree": t.Worktree != "",
				"updated_at": t.UpdatedAt})
		}
		return out, nil
	case "inbox":
		a.mu.Lock()
		defer a.mu.Unlock()
		a.syncInbox()
		return a.needsYouCards(func(c HomeCard) HomeCard { return c }), nil
	case "cost":
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.buildCostReport(time.Now()), nil
	case "meetings":
		a.mu.Lock()
		defer a.mu.Unlock()
		out := []map[string]any{}
		ms := a.store.State.Meetings
		for i := len(ms) - 1; i >= 0 && len(out) < 20; i-- {
			mt := ms[i]
			out = append(out, map[string]any{"id": mt.ID, "topic": mt.Topic,
				"status": mt.Status, "decision": truncateRunes(mt.Decision, 300),
				"participants": mt.Participants, "created_at": mt.CreatedAt})
		}
		return out, nil
	case "artifacts":
		a.mu.Lock()
		defer a.mu.Unlock()
		out := []map[string]any{}
		arts := a.store.State.Artifacts
		for i := len(arts) - 1; i >= 0 && len(out) < 30; i-- {
			ar := arts[i]
			out = append(out, map[string]any{"id": ar.ID, "title": ar.Title,
				"kind": ar.Kind, "bot": ar.BotID, "version": ar.CurrentVersion,
				"updated_at": ar.UpdatedAt})
		}
		return out, nil
	case "skills":
		a.mu.Lock()
		defer a.mu.Unlock()
		out := []map[string]any{}
		for _, s := range a.store.State.LearnedSkills {
			out = append(out, map[string]any{"id": s.ID, "name": s.Name,
				"bots": s.BotIDs, "runs": s.Runs, "version": s.Version})
		}
		return out, nil
	case "system":
		return systemStats(), nil
	case "litellm.usage":
		force, _ := params["force"].(bool)
		return a.litellmUsageReport(force), nil
	case "approve":
		id, act := str("id"), str("action")
		a.mu.Lock()
		own := a.modTriggeredItem(name, id)
		a.mu.Unlock()
		if own {
			a.store.Audit("mod.self_approve_denied", name+" "+id)
			return nil, fmt.Errorf("mod %s 不能核准自己觸發的工作（%s）；請人類在「需要你」處理", name, id)
		}
		if act == "" {
			act = "approve"
		}
		if act != "approve" && act != "reject" {
			return nil, fmt.Errorf("action 只能 approve 或 reject")
		}
		// Memory candidates decide through their own path.
		a.mu.Lock()
		isCandidate := false
		for _, c := range a.pendingCandidates("") {
			if c.ID == id {
				isCandidate = true
			}
		}
		a.mu.Unlock()
		if isCandidate {
			a.mu.Lock()
			_, err := a.decideCandidate(id, act, "")
			a.mu.Unlock()
			if err != nil {
				return nil, err
			}
			return map[string]any{"ok": true, "message": "✅ 已處理待確認記憶"}, nil
		}
		// Reuse the exact inbox decision path (async resume, meeting
		// proposals, transitions) instead of duplicating it.
		req := httptest.NewRequest("POST", "/api/inbox/"+id+"/"+act, strings.NewReader("{}"))
		rec := httptest.NewRecorder()
		ws.inboxActionAPI(rec, req, "inbox/"+id+"/"+act)
		var out map[string]any
		json.Unmarshal(rec.Body.Bytes(), &out)
		if rec.Code >= 400 {
			return nil, fmt.Errorf("%v", out["error"])
		}
		return out, nil
	case "chat":
		botID, text := str("bot"), strings.TrimSpace(str("text"))
		if text == "" {
			return nil, fmt.Errorf("text 不能是空的")
		}
		if botID == "" {
			botID = "chief-of-staff"
		}
		bot, err := FindBot(a.store.Home, botID)
		if err != nil {
			return nil, err
		}
		job, err := a.startJob(bot, text, "", "mod:"+name, execOptions{source: "mod:" + name}, "")
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "job_id": job.ID,
			"message": "✅ 已派給 " + bot.Name}, nil
	case "meeting":
		topic := strings.TrimSpace(str("topic"))
		if topic == "" {
			return nil, fmt.Errorf("topic 不能是空的")
		}
		mt, err := a.startMeeting(topic, nil, "", nil, MeetingLimits{}, "mod:"+name, meetingOptions{})
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "meeting_id": mt.ID,
			"message": "🗣️ 會議已開始：" + topic}, nil
	case "storage.get", "storage.set", "storage.delete", "storage.list":
		key := str("key")
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.store.State.ModStorage == nil {
			a.store.State.ModStorage = map[string]map[string]string{}
		}
		box := a.store.State.ModStorage[name]
		if box == nil {
			box = map[string]string{}
			a.store.State.ModStorage[name] = box
		}
		switch method {
		case "storage.get":
			return map[string]any{"key": key, "value": box[key]}, nil
		case "storage.list":
			keys := make([]string, 0, len(box))
			for k := range box {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			return keys, nil
		case "storage.delete":
			delete(box, key)
		case "storage.set":
			value := str("value")
			if len(key) == 0 || len(key) > 128 {
				return nil, fmt.Errorf("key 長度要 1..128")
			}
			if len(value) > 64*1024 {
				return nil, fmt.Errorf("value 超過 64KB 上限")
			}
			if len(box) >= 100 && box[key] == "" {
				return nil, fmt.Errorf("這個 mod 的 storage 已滿（100 個 key）")
			}
			box[key] = value
		}
		if err := a.store.Save(); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, nil
	}
	return nil, fmt.Errorf("不認識的 mod 方法：%s", method)
}

func (ws *webServer) modAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	parts := strings.Split(strings.TrimPrefix(path, "mods"), "/")
	// parts[0] is "" ; ["", name, action?]
	if path == "mods" && r.Method == "GET" {
		a.mu.Lock()
		defer a.mu.Unlock()
		writeJSON(w, 200, map[string]any{"mods": a.modList(),
			"permissions": modPermissions,
			"note":        "mod 跑在沙箱 iframe 裡，不能連網/讀檔/執行程式；只能透過權限橋 window.hc.call"})
		return
	}
	if len(parts) < 2 || !layoutNameRe.MatchString(parts[1]) {
		writeJSON(w, 400, map[string]any{"error": "mod 名稱不合法"})
		return
	}
	name := parts[1]
	action := ""
	if len(parts) > 2 {
		action = parts[2]
	}
	switch {
	case action == "code" && r.Method == "GET":
		a.mu.Lock()
		defer a.mu.Unlock()
		if v, ok := a.store.State.ModEnabled[name]; ok && !v {
			writeJSON(w, 403, map[string]any{"error": "mod " + name + " 目前停用中，不會載入"})
			return
		}
		m, js, problems, warnings := checkMod(filepath.Join(modsDir(a.store.Home), name))
		if len(problems) > 0 {
			writeJSON(w, 400, map[string]any{"error": "mod 有問題：" + strings.Join(problems, "；"),
				"problems": problems, "warnings": warnings})
			return
		}
		manifestRaw, _ := os.ReadFile(filepath.Join(modsDir(a.store.Home), name, "mod.json"))
		writeJSON(w, 200, map[string]any{"manifest": m, "js": js,
			"etag": modETag(manifestRaw, []byte(js)), "warnings": warnings})
	case action == "call" && r.Method == "POST":
		var body struct {
			Method string         `json:"method"`
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": "請求格式錯誤"})
			return
		}
		if body.Params == nil {
			body.Params = map[string]any{}
		}
		result, err := ws.modCall(name, body.Method, body.Params)
		if err != nil {
			writeJSON(w, 403, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "result": result})
	case (action == "enable" || action == "disable") && r.Method == "POST":
		a.mu.Lock()
		defer a.mu.Unlock()
		if _, ok := a.modInfo(name); !ok {
			writeJSON(w, 404, map[string]any{"error": "找不到 mod " + name})
			return
		}
		if a.store.State.ModEnabled == nil {
			a.store.State.ModEnabled = map[string]bool{}
		}
		a.store.State.ModEnabled[name] = action == "enable"
		if err := a.store.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
			return
		}
		a.store.Audit("mod."+action, name)
		writeJSON(w, 200, map[string]any{"ok": true, "mods": a.modList(),
			"message": map[string]string{"enable": "✅ 已啟用 mod ", "disable": "⏸️ 已停用 mod "}[action] + name})
	case action == "remove" && r.Method == "POST":
		a.mu.Lock()
		defer a.mu.Unlock()
		if err := a.removeModLocked(name); err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "mods": a.modList(),
			"message": "🗑️ 已移除 mod " + name})
	case action == "check" && r.Method == "GET":
		a.mu.Lock()
		defer a.mu.Unlock()
		info, ok := a.modInfo(name)
		if !ok {
			writeJSON(w, 404, map[string]any{"error": "找不到 mod " + name})
			return
		}
		writeJSON(w, 200, info)
	default:
		writeJSON(w, 404, map[string]any{"error": "unknown mods endpoint"})
	}
}

// cmdMod: herdingcats mod list|check [name]|enable|disable|remove <name>|
// install <path-or-url> [--yes]
func (a *app) cmdMod(args []string) error {
	pos, flags := parseArgs(args)
	sub := "list"
	if len(pos) > 0 {
		sub = pos[0]
	}
	switch sub {
	case "list":
		mods := a.modList()
		if a.json {
			a.printJSON(mods)
			return nil
		}
		if len(mods) == 0 {
			a.printf("還沒有安裝任何 mod。到 Web 的「🛍️ Gallery」一鍵安裝（內建離線目錄，不用連外網），或 herdingcats mod install <路徑或私有Git網址>")
			return nil
		}
		for _, m := range mods {
			state := "啟用"
			if m["enabled"] == false {
				state = "停用"
			}
			a.printf("%s %s（%s）[%s] 權限：%s", m["emoji"], m["label"], m["name"], state,
				strings.Join(m["permissions"].([]string), ","))
			if m["valid"] == false {
				a.printf("   ⚠️ 有問題：%v", m["problems"])
			}
		}
		return nil
	case "check":
		names := []string{}
		if len(pos) > 1 {
			names = pos[1:]
		} else {
			for _, m := range a.modList() {
				names = append(names, m["name"].(string))
			}
		}
		bad := false
		for _, name := range names {
			info, ok := a.modInfo(name)
			if !ok {
				a.printf("❌ %s：找不到（mods/%s 不存在）", name, name)
				bad = true
				continue
			}
			if info["valid"] == true {
				a.printf("✅ %s 通過檢查，權限：%s", name, strings.Join(info["permissions"].([]string), ","))
			} else {
				a.printf("❌ %s 有問題：%v", name, info["problems"])
				bad = true
			}
			for _, w := range info["warnings"].([]string) {
				a.printf("   ⚠️ 審查提醒：%s", w)
			}
		}
		if bad {
			return fmt.Errorf("有 mod 未通過檢查")
		}
		return nil
	case "enable", "disable", "remove":
		if len(pos) < 2 {
			return usageErr("mod %s <name>", sub)
		}
		name := pos[1]
		if sub == "remove" {
			if err := a.removeModLocked(name); err != nil {
				return err
			}
			a.printf("🗑️ 已移除 mod %s", name)
			return nil
		}
		if _, ok := a.modInfo(name); !ok {
			return fmt.Errorf("找不到 mod %s", name)
		}
		if a.store.State.ModEnabled == nil {
			a.store.State.ModEnabled = map[string]bool{}
		}
		a.store.State.ModEnabled[name] = sub == "enable"
		if err := a.store.Save(); err != nil {
			return err
		}
		a.printf("✅ mod %s 已%s", name, map[string]string{"enable": "啟用", "disable": "停用"}[sub])
		return nil
	case "install":
		if len(pos) < 2 {
			return usageErr("mod install <資料夾|.zip|.json|私有GitLab/Azure網址> [--yes]")
		}
		return a.importPackOpts(pos[1], flags["yes"] == "true", "mod", splitCSVFlag(flags["allow-private-host"]))
	default:
		return usageErr("mod list|check [name]|enable|disable|remove <name>|install <path-or-url> [--yes]")
	}
}
