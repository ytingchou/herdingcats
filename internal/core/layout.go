package core

// Layout files: agent-editable window-tree layouts.
//
// Layouts live as JSON in HERDINGCATS_HOME/layouts/<name>.json so a coding
// agent (or the user) can write a new main-area arrangement without touching
// HerdingCats code: a tree of row/column/stack nodes whose leaves are blocks
// (sidebar, office, home-zones, chat, team-board, inbox, tasks, artifacts,
// cost, cat-helper, text). The frontend moves the existing DOM sections into
// the panes the tree describes. Text blocks carry plain text only — it is
// rendered with textContent, and validation rejects HTML/script-looking
// content, so a layout file can never inject markup.
//
// Safety contract: an invalid active layout file never blanks the page. The
// API falls back to the built-in classic layout and surfaces the validation
// problems so the UI can toast them. POST /api/layouts/reset is the escape
// hatch back to classic. Hot-reload: the active endpoint stats + hashes the
// file on every call and returns an etag; the frontend polls it and
// re-renders in place when it changes.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// LayoutNode is one window-tree node. Type is row|column|stack|block.
// Row/column lay children out with flex weights; stack shows children as
// tabs; block mounts one named section. A block (or the layout's Floating
// node) with Floating=true becomes a toggleable drawer instead of a pane.
type LayoutNode struct {
	Type     string        `json:"type"`
	Block    string        `json:"block,omitempty"` // block nodes only
	Title    string        `json:"title,omitempty"` // stack tab / text heading (plain text)
	Text     string        `json:"text,omitempty"`  // text block body (plain text)
	Weight   float64       `json:"weight,omitempty"`
	MinW     int           `json:"min_w,omitempty"`
	MinH     int           `json:"min_h,omitempty"`
	Floating bool          `json:"floating,omitempty"`
	Children []*LayoutNode `json:"children,omitempty"`
}

// LayoutFile is one layouts/<name>.json document.
type LayoutFile struct {
	Name        string      `json:"name"`
	Label       string      `json:"label,omitempty"`
	Description string      `json:"description,omitempty"`
	Version     int         `json:"version,omitempty"`
	Style       string      `json:"style,omitempty"` // ""|retro98|christmas|kpop (presentation hint)
	Root        *LayoutNode `json:"root"`
	Floating    *LayoutNode `json:"floating,omitempty"` // drawer block
}

var layoutBlocks = map[string]bool{
	"sidebar": true, "office": true, "home-zones": true, "chat": true,
	"team-board": true, "inbox": true, "tasks": true, "artifacts": true,
	"cost": true, "cat-helper": true, "text": true,
}

var layoutNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-_]{0,40}$`)

func layoutsDir(home string) string { return filepath.Join(home, "layouts") }

func blk(name string, weight float64) *LayoutNode {
	return &LayoutNode{Type: "block", Block: name, Weight: weight}
}
func rowN(weight float64, kids ...*LayoutNode) *LayoutNode {
	return &LayoutNode{Type: "row", Weight: weight, Children: kids}
}
func colN(weight float64, kids ...*LayoutNode) *LayoutNode {
	return &LayoutNode{Type: "column", Weight: weight, Children: kids}
}
func stackN(weight float64, kids ...*LayoutNode) *LayoutNode {
	return &LayoutNode{Type: "stack", Weight: weight, Children: kids}
}
func textBlk(title, text string, weight float64) *LayoutNode {
	return &LayoutNode{Type: "block", Block: "text", Title: title, Text: text, Weight: weight}
}

// builtinLayouts are embedded and installed into layouts/ on init without
// overwriting user edits (a file that already exists is left alone).
func builtinLayouts() []LayoutFile {
	sidebar := func(w float64) *LayoutNode {
		n := blk("sidebar", w)
		n.MinW = 200
		return n
	}
	return []LayoutFile{
		{Name: "classic", Label: "🐱 經典", Version: 1,
			Description: "目前的樣子：左側邊欄＋首頁四區（辦公室場景在首頁裡開關）。",
			Root:        rowN(1, sidebar(1), blk("home-zones", 4))},
		{Name: "office-first", Label: "🏢 辦公室優先", Version: 1,
			Description: "辦公室地圖佔主畫面，右邊疊需要你／首頁四區，貓咪小幫手是浮動抽屜。",
			Root: rowN(1, sidebar(1.15), blk("office", 3.4),
				stackN(1.6, blk("inbox", 1), blk("home-zones", 1), blk("tasks", 1))),
			Floating: blk("cat-helper", 1)},
		{Name: "board", Label: "📋 任務板", Version: 1,
			Description: "團隊任務板＋任務＋需要你三欄並排，適合盯進度。",
			Root: rowN(1, sidebar(1.15), blk("team-board", 2.2),
				colN(1.6, blk("inbox", 1), blk("tasks", 1.4)))},
		{Name: "chat-focus", Label: "💬 對話專注", Version: 1,
			Description: "對話佔大半畫面，右邊小辦公室＋需要你抽屜。",
			Root: rowN(1, sidebar(1), blk("chat", 3.2),
				colN(1.5, blk("office", 1.2), blk("home-zones", 1))),
			Floating: blk("inbox", 1)},
		{Name: "retro98", Label: "🪟 復古 98", Version: 1, Style: "retro98",
			Description: "懷舊視窗風：斜角邊框、青色桌面感，內容是首頁四區＋辦公室＋成果庫。",
			Root: rowN(1, sidebar(1),
				colN(3, textBlk("🪟 HerdingCats 98", "歡迎使用 HerdingCats 98。版面是 JSON 檔案，改 ~/.herdingcats/layouts/retro98.json 存檔就即時生效，不用重新整理。", 0.5),
					blk("office", 2), blk("home-zones", 1.6)),
				stackN(1.4, blk("inbox", 1), blk("artifacts", 1), blk("cost", 1)))},
	}
}

func builtinLayout(name string) (LayoutFile, bool) {
	for _, l := range builtinLayouts() {
		if l.Name == name {
			return l, true
		}
	}
	return LayoutFile{}, false
}

const layoutsReadme = `# HerdingCats 版面（layouts）— 給 coding agent 的編輯指南

這個資料夾裡每個 <name>.json 是一個版面。改完存檔，網頁會自動 hot-reload
（不用重新整理）。寫壞了也不會白畫面：會退回 classic 並跳出錯誤訊息；
真的亂了按版面選單的「重置回經典」，或 POST /api/layouts/reset。

## Schema

{
  "name": "my-layout",            // 小寫英數、-、_，要和檔名一致
  "label": "🧩 我的版面",          // 選單顯示（純文字）
  "description": "一句話說明",
  "version": 1,
  "style": "",                    // ""、"retro98"、"christmas"、"kpop"
  "root": { ...節點樹... },
  "floating": { "type": "block", "block": "inbox" }  // 選填：浮動抽屜
}

節點（node）：
- {"type":"row","weight":1,"children":[...]}     左右排（flex row）
- {"type":"column","weight":1,"children":[...]}  上下排（flex column）
- {"type":"stack","weight":1,"children":[...]}   分頁籤疊放
- {"type":"block","block":"office","weight":3,"min_w":320,"min_h":240}
- block 加 "floating":true 會變成可開關的抽屜（或用最外層 floating 欄位）

weight 會被 clamp 到 0.2–5，min_w/min_h clamp 到 0–1200/0–900。
樹深度最多 6 層、節點最多 64 個、row/column/stack 最多 8 個子節點。
同一個非 text block 只能出現一次（它們是搬移既有 DOM 區塊）。

可用 block：
sidebar（側邊欄）、office（辦公室地圖）、home-zones（首頁四區）、
chat（對話）、team-board（團隊協作）、inbox（需要你）、tasks（任務）、
artifacts（成果庫）、cost（成本中心）、cat-helper（貓咪小幫手）、
mod:<名稱>（沙箱 mod 面板，例如 mod:agent-cards；先在 Gallery 安裝）、
text（純文字：{"type":"block","block":"text","title":"標題","text":"內文"}）

text/title/label 只接受純文字：含 < > 或 script 的內容會被驗證擋下，
渲染時也只用 textContent，不會注入 HTML。

## 範例：辦公室大、右邊需要你

{
  "name": "office-big",
  "label": "🏢 辦公室大",
  "version": 1,
  "root": {"type":"row","children":[
    {"type":"block","block":"sidebar","weight":1,"min_w":200},
    {"type":"block","block":"office","weight":3.5},
    {"type":"column","weight":1.5,"children":[
      {"type":"block","block":"inbox","weight":1},
      {"type":"block","block":"tasks","weight":1}
    ]}
  ]},
  "floating": {"type":"block","block":"cat-helper"}
}

## API（需要 token，和其他 /api 一樣）

- GET  /api/layouts           清單＋目前啟用
- GET  /api/layouts/active    目前版面樹＋etag（hot-reload 輪詢用）
- POST /api/layouts/switch    {"name":"office-first"}
- POST /api/layouts/export    {"name":"office-first"} → 版面 JSON
- POST /api/layouts/import    {"name":"mine","layout":{...}} 或 {"content":"<json字串>"}
- POST /api/layouts/reset     回到 classic（逃生門）
- POST /api/office/desk-order {"order":["bot-id",...]} 辦公室座位順序

切換也可以用快捷鍵 Ctrl+Shift+L，或在主題 prompt 打「使用 office-first layout」
「切換版面 board」。
`

// ensureLayoutFiles installs built-in layouts + README into layouts/.
// Existing files are never overwritten, so user/agent edits survive.
func (a *app) ensureLayoutFiles() {
	dir := layoutsDir(a.store.Home)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	for _, l := range builtinLayouts() {
		path := filepath.Join(dir, l.Name+".json")
		if _, err := os.Stat(path); err == nil {
			continue
		}
		raw, _ := json.MarshalIndent(l, "", "  ")
		_ = os.WriteFile(path, append(raw, '\n'), 0o644)
	}
	readme := filepath.Join(dir, "README.md")
	if _, err := os.Stat(readme); os.IsNotExist(err) {
		_ = os.WriteFile(readme, []byte(layoutsReadme), 0o644)
	}
}

func plainTextProblem(field, s string) string {
	low := strings.ToLower(s)
	if strings.ContainsAny(s, "<>") || strings.Contains(low, "script") ||
		strings.Contains(low, "javascript:") || strings.Contains(low, "onerror") ||
		strings.Contains(low, "onclick") {
		return field + " 只能是純文字，不能含 HTML/script（看到 < > 或 script 字樣）"
	}
	return ""
}

// validateLayout returns every problem found (honest list, not first-only).
func validateLayout(l LayoutFile) []string {
	var problems []string
	if !layoutNameRe.MatchString(l.Name) {
		problems = append(problems, fmt.Sprintf("name %q 不合法：只能小寫英數開頭，含 - _，最長 41 字", l.Name))
	}
	if p := plainTextProblem("label", l.Label); p != "" {
		problems = append(problems, p)
	}
	if p := plainTextProblem("description", l.Description); p != "" {
		problems = append(problems, p)
	}
	if l.Style != "" && l.Style != "retro98" && l.Style != "christmas" && l.Style != "kpop" {
		problems = append(problems, fmt.Sprintf("style %q 不支援（只能空字串、retro98、christmas、kpop）", l.Style))
	}
	if l.Root == nil {
		problems = append(problems, "缺少 root 節點樹")
		return problems
	}
	seen := map[string]int{}
	count := 0
	var walk func(n *LayoutNode, path string, depth int)
	walk = func(n *LayoutNode, path string, depth int) {
		count++
		if count > 64 {
			if count == 65 {
				problems = append(problems, "節點太多（最多 64 個）")
			}
			return
		}
		if depth > 6 {
			problems = append(problems, path+" 太深（最多 6 層）")
			return
		}
		if n == nil {
			problems = append(problems, path+" 是空節點")
			return
		}
		if p := plainTextProblem(path+".title", n.Title); p != "" {
			problems = append(problems, p)
		}
		if p := plainTextProblem(path+".text", n.Text); p != "" {
			problems = append(problems, p)
		}
		switch n.Type {
		case "row", "column", "stack":
			if len(n.Children) == 0 {
				problems = append(problems, path+"（"+n.Type+"）沒有 children")
			}
			if len(n.Children) > 8 {
				problems = append(problems, fmt.Sprintf("%s（%s）children 太多：%d 個，最多 8 個", path, n.Type, len(n.Children)))
			}
			for i, c := range n.Children {
				walk(c, fmt.Sprintf("%s.children[%d]", path, i), depth+1)
			}
		case "block":
			isMod := strings.HasPrefix(n.Block, "mod:")
			isSpace := strings.HasPrefix(n.Block, "space:")
			if isMod && !layoutNameRe.MatchString(strings.TrimPrefix(n.Block, "mod:")) {
				problems = append(problems, fmt.Sprintf("%s 的 mod block %q 不合法（格式 mod:<mod名稱>）", path, n.Block))
			} else if isSpace && !layoutNameRe.MatchString(strings.TrimPrefix(n.Block, "space:")) {
				problems = append(problems, fmt.Sprintf("%s 的 space block %q 不合法（格式 space:<空間id>）", path, n.Block))
			} else if !isMod && !isSpace && !layoutBlocks[n.Block] {
				problems = append(problems, fmt.Sprintf("%s 的 block %q 不存在（可用：sidebar/office/home-zones/chat/team-board/inbox/tasks/artifacts/cost/cat-helper/text/mod:<名稱>/space:<id>）", path, n.Block))
			} else if n.Block != "text" {
				seen[n.Block]++
				if seen[n.Block] == 2 {
					problems = append(problems, "block "+n.Block+" 出現超過一次（既有區塊只能搬到一個地方）")
				}
			}
			if len(n.Children) > 0 {
				problems = append(problems, path+" 是 block，不能有 children")
			}
		default:
			problems = append(problems, fmt.Sprintf("%s 的 type %q 不合法（只能 row/column/stack/block）", path, n.Type))
		}
	}
	walk(l.Root, "root", 1)
	if l.Floating != nil {
		if l.Floating.Type != "block" {
			problems = append(problems, "floating 必須是 block 節點（抽屜）")
		} else {
			walk(l.Floating, "floating", 1)
		}
	}
	if count > 0 && len(seen) == 0 {
		// text-only layouts are legal but pointless; still allow if a text exists.
		hasText := false
		var find func(n *LayoutNode)
		find = func(n *LayoutNode) {
			if n == nil {
				return
			}
			if n.Type == "block" && n.Block == "text" {
				hasText = true
			}
			for _, c := range n.Children {
				find(c)
			}
		}
		find(l.Root)
		if !hasText {
			problems = append(problems, "版面裡沒有任何 block")
		}
	}
	return problems
}

// normalizeLayout clamps numeric fields and truncates plain text. It never
// invents structure; structural problems are validateLayout's job.
func normalizeLayout(l LayoutFile) LayoutFile {
	l.Label = truncateRunes(strings.TrimSpace(l.Label), 60)
	l.Description = truncateRunes(strings.TrimSpace(l.Description), 200)
	if l.Label == "" {
		l.Label = l.Name
	}
	var norm func(n *LayoutNode)
	norm = func(n *LayoutNode) {
		if n == nil {
			return
		}
		if n.Weight == 0 {
			n.Weight = 1
		}
		n.Weight = clampF(n.Weight, 0.2, 5)
		n.MinW = clampI(n.MinW, 0, 1200)
		n.MinH = clampI(n.MinH, 0, 900)
		n.Title = truncateRunes(strings.TrimSpace(n.Title), 80)
		n.Text = truncateRunes(n.Text, 2000)
		for _, c := range n.Children {
			norm(c)
		}
	}
	norm(l.Root)
	norm(l.Floating)
	return l
}

// parseLayoutBytes parses + validates + clamps. Problems are returned as a
// list so callers can show exactly what is wrong.
func parseLayoutBytes(raw []byte) (LayoutFile, []string) {
	var l LayoutFile
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	if err := dec.Decode(&l); err != nil {
		return l, []string{"JSON 解析失敗：" + err.Error()}
	}
	problems := validateLayout(l)
	if len(problems) > 0 {
		return l, problems
	}
	return normalizeLayout(l), nil
}

func layoutETag(raw []byte, mtime time.Time) string {
	sum := sha256.Sum256(raw)
	return fmt.Sprintf("%d-%s", mtime.UnixNano(), hex.EncodeToString(sum[:6]))
}

// activeLayout resolves the persisted active name to a renderable layout.
// Invalid/missing active file -> built-in classic + error text (never blank).
// Caller holds a.mu.
func (a *app) activeLayout() (layout LayoutFile, active, effective, etag, errText string) {
	a.ensureLayoutFiles()
	active = a.store.State.ActiveLayout
	if active == "" || !layoutNameRe.MatchString(active) {
		active = "classic"
	}
	path := filepath.Join(layoutsDir(a.store.Home), active+".json")
	raw, err := os.ReadFile(path)
	if err != nil {
		if b, ok := builtinLayout(active); ok {
			rawB, _ := json.Marshal(b)
			return normalizeLayout(b), active, active, layoutETag(rawB, time.Time{}), ""
		}
		classic, _ := builtinLayout("classic")
		rawB, _ := json.Marshal(classic)
		return normalizeLayout(classic), active, "classic", layoutETag(rawB, time.Time{}),
			"版面檔 " + active + ".json 不存在，已退回經典版面"
	}
	fi, _ := os.Stat(path)
	var mtime time.Time
	if fi != nil {
		mtime = fi.ModTime()
	}
	etag = layoutETag(raw, mtime)
	l, problems := parseLayoutBytes(raw)
	if len(problems) > 0 {
		classic, _ := builtinLayout("classic")
		return normalizeLayout(classic), active, "classic", etag,
			"版面 " + active + " 有問題，已退回經典版面：" + strings.Join(problems, "；")
	}
	if l.Name != active {
		// File name wins for identity; keep the tree.
		l.Name = active
	}
	return l, active, active, etag, ""
}

func (a *app) layoutList() []map[string]any {
	a.ensureLayoutFiles()
	dir := layoutsDir(a.store.Home)
	entries, _ := os.ReadDir(dir)
	active := a.store.State.ActiveLayout
	if active == "" {
		active = "classic"
	}
	var out []map[string]any
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".json")
		row := map[string]any{"name": name, "active": name == active, "valid": true}
		if _, ok := builtinLayout(name); ok {
			row["builtin"] = true
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			row["valid"] = false
			row["error"] = err.Error()
			out = append(out, row)
			continue
		}
		l, problems := parseLayoutBytes(raw)
		row["label"] = firstNonEmpty(l.Label, name)
		row["description"] = l.Description
		if len(problems) > 0 {
			row["valid"] = false
			row["error"] = strings.Join(problems, "；")
		}
		out = append(out, row)
	}
	// Built-ins first in their canonical order, then user layouts by name.
	order := map[string]int{}
	for i, b := range builtinLayouts() {
		order[b.Name] = i
	}
	sort.SliceStable(out, func(i, j int) bool {
		oi, iok := order[out[i]["name"].(string)]
		oj, jok := order[out[j]["name"].(string)]
		if iok && jok {
			return oi < oj
		}
		if iok != jok {
			return iok
		}
		return out[i]["name"].(string) < out[j]["name"].(string)
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out
}

func (a *app) layoutPayload() map[string]any {
	layout, active, effective, etag, errText := a.activeLayout()
	return map[string]any{
		"active": active, "effective": effective, "layout": layout,
		"etag": etag, "version": etag, "error": errText,
		"layouts": a.layoutList(),
	}
}

// switchLayoutLocked validates the target file before persisting it as
// active. Caller holds a.mu.
func (a *app) switchLayoutLocked(name string) (map[string]any, []string) {
	a.ensureLayoutFiles()
	if !layoutNameRe.MatchString(name) {
		return nil, []string{"版面名稱不合法：" + name}
	}
	raw, err := os.ReadFile(filepath.Join(layoutsDir(a.store.Home), name+".json"))
	if err != nil {
		return nil, []string{"找不到版面 " + name + "（layouts/" + name + ".json 不存在）"}
	}
	if _, problems := parseLayoutBytes(raw); len(problems) > 0 {
		return nil, problems
	}
	a.store.State.ActiveLayout = name
	if err := a.store.Save(); err != nil {
		return nil, []string{err.Error()}
	}
	a.store.Audit("layout.switch", name)
	return a.layoutPayload(), nil
}

func (ws *webServer) layoutAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	// Office desk order shares this handler (small, state-only).
	if path == "office/desk-order" {
		if r.Method == "GET" {
			a.mu.Lock()
			defer a.mu.Unlock()
			writeJSON(w, 200, map[string]any{"order": deskOrderOrEmpty(a.store.State.DeskOrder)})
			return
		}
		if r.Method != "POST" {
			writeJSON(w, 405, map[string]any{"error": "POST only"})
			return
		}
		var body struct {
			Order []string `json:"order"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": "請求格式錯誤"})
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		bots, _ := LoadBots(a.store.Home)
		known := map[string]bool{}
		for _, b := range bots {
			known[b.ID] = true
		}
		var order []string
		seen := map[string]bool{}
		for _, id := range body.Order {
			if known[id] && !seen[id] {
				seen[id] = true
				order = append(order, id)
			}
		}
		a.store.State.DeskOrder = order
		if err := a.store.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
			return
		}
		a.store.Audit("office.desk_order", strings.Join(order, ","))
		writeJSON(w, 200, map[string]any{"ok": true, "order": deskOrderOrEmpty(order),
			"message": "🪑 座位順序已存好，重新整理也一樣"})
		return
	}

	switch {
	case path == "layouts" && r.Method == "GET":
		a.mu.Lock()
		defer a.mu.Unlock()
		payload := a.layoutPayload()
		writeJSON(w, 200, payload)
	case path == "layouts/active" && r.Method == "GET":
		// Hot-reload poll: re-read + re-hash the active file every call so
		// an agent editing the JSON shows up without a page reload.
		a.mu.Lock()
		defer a.mu.Unlock()
		layout, active, effective, etag, errText := a.activeLayout()
		w.Header().Set("ETag", `"`+etag+`"`)
		writeJSON(w, 200, map[string]any{
			"active": active, "effective": effective, "layout": layout,
			"etag": etag, "version": etag, "error": errText,
		})
	case path == "layouts/switch" && r.Method == "POST":
		var body struct {
			Name string `json:"name"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		a.mu.Lock()
		defer a.mu.Unlock()
		payload, problems := a.switchLayoutLocked(strings.TrimSpace(body.Name))
		if problems != nil {
			writeJSON(w, 400, map[string]any{"error": "版面切換失敗：" + strings.Join(problems, "；"), "problems": problems})
			return
		}
		payload["message"] = "🧩 已切換版面：" + payload["active"].(string)
		writeJSON(w, 200, payload)
	case path == "layouts/reset" && r.Method == "POST":
		a.mu.Lock()
		defer a.mu.Unlock()
		a.ensureLayoutFiles()
		a.store.State.ActiveLayout = "classic"
		if err := a.store.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
			return
		}
		payload := a.layoutPayload()
		payload["message"] = "🐱 已重置回經典版面"
		writeJSON(w, 200, payload)
	case path == "layouts/export" && r.Method == "POST":
		var body struct {
			Name string `json:"name"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		a.mu.Lock()
		defer a.mu.Unlock()
		a.ensureLayoutFiles()
		name := strings.TrimSpace(body.Name)
		if name == "" {
			name = firstNonEmpty(a.store.State.ActiveLayout, "classic")
		}
		if !layoutNameRe.MatchString(name) {
			writeJSON(w, 400, map[string]any{"error": "版面名稱不合法：" + name})
			return
		}
		raw, err := os.ReadFile(filepath.Join(layoutsDir(a.store.Home), name+".json"))
		if err != nil {
			writeJSON(w, 404, map[string]any{"error": "找不到版面 " + name})
			return
		}
		l, problems := parseLayoutBytes(raw)
		if len(problems) > 0 {
			writeJSON(w, 400, map[string]any{"error": "這個版面檔有問題，修好再匯出：" + strings.Join(problems, "；"), "problems": problems})
			return
		}
		out, _ := json.MarshalIndent(l, "", "  ")
		writeJSON(w, 200, map[string]any{"ok": true, "name": name,
			"filename": name + ".json", "content": string(out),
			"message": "📦 版面 JSON 已產生，貼給同事匯入或存進 layouts/ 都可以"})
	case path == "layouts/import" && r.Method == "POST":
		var body struct {
			Name    string          `json:"name"`
			Content string          `json:"content"`
			Layout  json.RawMessage `json:"layout"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": "請求格式錯誤"})
			return
		}
		raw := []byte(body.Content)
		if len(body.Layout) > 0 {
			raw = body.Layout
		}
		if len(raw) == 0 {
			writeJSON(w, 400, map[string]any{"error": "請貼上版面 JSON（content 或 layout）"})
			return
		}
		l, problems := parseLayoutBytes(raw)
		name := strings.TrimSpace(body.Name)
		if name == "" {
			name = l.Name
		}
		if !layoutNameRe.MatchString(name) {
			problems = append(problems, "版面名稱不合法："+name)
		}
		if len(problems) > 0 {
			writeJSON(w, 400, map[string]any{"error": "版面匯入被擋下：" + strings.Join(problems, "；"), "problems": problems})
			return
		}
		l.Name = name
		l = normalizeLayout(l)
		a.mu.Lock()
		defer a.mu.Unlock()
		a.ensureLayoutFiles()
		out, _ := json.MarshalIndent(l, "", "  ")
		dest := filepath.Join(layoutsDir(a.store.Home), name+".json")
		if err := os.WriteFile(dest, append(out, '\n'), 0o644); err != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
			return
		}
		a.store.Audit("layout.import", name)
		payload, probs := a.switchLayoutLocked(name)
		if probs != nil {
			writeJSON(w, 400, map[string]any{"error": strings.Join(probs, "；"), "problems": probs})
			return
		}
		payload["message"] = "📥 已匯入並套用版面「" + name + "」（數值已 clamp、純文字檢查通過）"
		writeJSON(w, 200, payload)
	default:
		writeJSON(w, 404, map[string]any{"error": "unknown layouts endpoint"})
	}
}

func deskOrderOrEmpty(order []string) []string {
	if order == nil {
		return []string{}
	}
	return order
}
