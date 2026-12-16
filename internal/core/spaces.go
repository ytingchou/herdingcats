package core

// Bot Spaces: persistent interactive mini-apps in the sidebar.
//
// A space is a folder HERDINGCATS_HOME/spaces/<id>/ with space.json
// (manifest: name/icon/author Bot/permissions/declared data tables),
// index.html (the mini-app), data.json (its own tables + kv), and
// versions.json (snapshots for restore). It runs in the same sandbox as
// mods (iframe allow-scripts, null origin, CSP connect-src 'none'); the
// only way out is window.hc.space.* bridged by the host and re-checked
// server-side. A space can always read/write its OWN data; reading
// tasks/inbox or asking its author Bot needs declared permissions.
// Spaces are created from one sentence (template picked by keywords),
// from Gallery templates, from an artifact, or by a Bot via CLI/API/
// Pi extension tools. Share packs (private GitLab/Azure) carry manifest
// + html and optionally data, audited like mod packs, fully offline.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type SpaceTable struct {
	Name    string   `json:"name"`
	Label   string   `json:"label,omitempty"`
	Columns []string `json:"columns,omitempty"`
}

type SpaceManifest struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Label       string       `json:"label,omitempty"`
	Emoji       string       `json:"emoji,omitempty"`
	Description string       `json:"description,omitempty"`
	AuthorBot   string       `json:"author_bot,omitempty"`
	Template    string       `json:"template,omitempty"`
	Permissions []string     `json:"permissions,omitempty"`
	Tables      []SpaceTable `json:"tables,omitempty"`
	Version     int          `json:"version,omitempty"`
	CreatedAt   time.Time    `json:"created_at,omitempty"`
	UpdatedAt   time.Time    `json:"updated_at,omitempty"`
}

type SpaceData struct {
	Tables map[string][]map[string]any `json:"tables"`
	KV     map[string]any              `json:"kv,omitempty"`
}

type SpaceVersion struct {
	Version   int           `json:"version"`
	Note      string        `json:"note,omitempty"`
	Actor     string        `json:"actor,omitempty"`
	CreatedAt time.Time     `json:"created_at"`
	Manifest  SpaceManifest `json:"manifest"`
	HTML      string        `json:"html"`
	Data      SpaceData     `json:"data"`
}

var spacePermissions = map[string]string{
	"read:tasks":  "讀取任務清單",
	"read:inbox":  "讀取「需要你」待決事項",
	"action:chat": "請作者 Bot 做事（開新任務）",
}

var spaceTableRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,40}$`)

func spacesDir(home string) string { return filepath.Join(home, "spaces") }

func validateSpaceManifest(m SpaceManifest) []string {
	var problems []string
	if !layoutNameRe.MatchString(m.ID) {
		problems = append(problems, fmt.Sprintf("id %q 不合法：只能小寫英數開頭，含 - _，最長 41 字", m.ID))
	}
	for field, s := range map[string]string{"name": m.Name, "label": m.Label, "description": m.Description} {
		if p := plainTextProblem(field, s); p != "" {
			problems = append(problems, p)
		}
	}
	for _, p := range m.Permissions {
		if _, ok := spacePermissions[p]; !ok {
			problems = append(problems, fmt.Sprintf("權限 %q 不存在（可用 read:tasks/read:inbox/action:chat；自己的資料不用宣告）", p))
		}
	}
	if len(m.Tables) > 12 {
		problems = append(problems, "資料表最多 12 個")
	}
	seen := map[string]bool{}
	for _, t := range m.Tables {
		if !spaceTableRe.MatchString(t.Name) {
			problems = append(problems, fmt.Sprintf("資料表名稱 %q 不合法（小寫英數與底線）", t.Name))
		}
		if seen[t.Name] {
			problems = append(problems, "資料表重複："+t.Name)
		}
		seen[t.Name] = true
		if len(t.Columns) > 24 {
			problems = append(problems, "資料表 "+t.Name+" 欄位最多 24 個")
		}
	}
	return problems
}

func normalizeSpaceManifest(m SpaceManifest) SpaceManifest {
	m.Name = truncateRunes(strings.TrimSpace(m.Name), 60)
	if m.Name == "" {
		m.Name = m.ID
	}
	m.Label = truncateRunes(strings.TrimSpace(m.Label), 60)
	if m.Label == "" {
		m.Label = m.Name
	}
	m.Emoji = truncateRunes(strings.TrimSpace(m.Emoji), 4)
	if m.Emoji == "" {
		m.Emoji = "🪟"
	}
	m.Description = truncateRunes(strings.TrimSpace(m.Description), 240)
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
	if m.Version <= 0 {
		m.Version = 1
	}
	return m
}

func (m SpaceManifest) hasPermission(p string) bool {
	for _, x := range m.Permissions {
		if x == p {
			return true
		}
	}
	return false
}

func (m SpaceManifest) table(name string) (SpaceTable, bool) {
	for _, t := range m.Tables {
		if t.Name == name {
			return t, true
		}
	}
	return SpaceTable{}, false
}

func spaceDir(home, id string) (string, error) {
	if !layoutNameRe.MatchString(id) {
		return "", fmt.Errorf("space id %q 不合法", id)
	}
	return containedJoin(spacesDir(home), id)
}

func emptySpaceData(m SpaceManifest) SpaceData {
	d := SpaceData{Tables: map[string][]map[string]any{}, KV: map[string]any{}}
	for _, t := range m.Tables {
		d.Tables[t.Name] = []map[string]any{}
	}
	return d
}

func loadSpace(home, id string) (SpaceManifest, string, SpaceData, []string) {
	dir, err := spaceDir(home, id)
	if err != nil {
		return SpaceManifest{}, "", SpaceData{}, []string{err.Error()}
	}
	raw, err := os.ReadFile(filepath.Join(dir, "space.json"))
	if err != nil {
		return SpaceManifest{}, "", SpaceData{}, []string{"找不到空間 " + id}
	}
	var m SpaceManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return SpaceManifest{}, "", SpaceData{}, []string{"space.json 不是合法 JSON：" + err.Error()}
	}
	if m.ID == "" {
		m.ID = id
	}
	m = normalizeSpaceManifest(m)
	problems := validateSpaceManifest(m)
	htmlRaw, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		problems = append(problems, "缺少 index.html")
	}
	if len(htmlRaw) > 512*1024 {
		problems = append(problems, "index.html 超過 512KB 上限")
	}
	data := emptySpaceData(m)
	if draw, err := os.ReadFile(filepath.Join(dir, "data.json")); err == nil && len(draw) > 0 {
		var d SpaceData
		if err := json.Unmarshal(draw, &d); err != nil {
			problems = append(problems, "data.json 不是合法 JSON："+err.Error())
		} else {
			if d.Tables == nil {
				d.Tables = map[string][]map[string]any{}
			}
			for _, t := range m.Tables {
				if d.Tables[t.Name] == nil {
					d.Tables[t.Name] = []map[string]any{}
				}
			}
			if d.KV == nil {
				d.KV = map[string]any{}
			}
			data = d
		}
	}
	return m, string(htmlRaw), data, problems
}

func writeSpaceFiles(home string, m SpaceManifest, htmlDoc string, data SpaceData) error {
	dir, err := spaceDir(home, m.ID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	m = normalizeSpaceManifest(m)
	m.UpdatedAt = time.Now()
	if m.CreatedAt.IsZero() {
		m.CreatedAt = m.UpdatedAt
	}
	raw, _ := json.MarshalIndent(m, "", " ")
	if err := os.WriteFile(filepath.Join(dir, "space.json"), append(raw, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(htmlDoc), 0o644); err != nil {
		return err
	}
	draw, _ := json.MarshalIndent(data, "", " ")
	return os.WriteFile(filepath.Join(dir, "data.json"), append(draw, '\n'), 0o644)
}

func loadSpaceVersions(home, id string) []SpaceVersion {
	dir, err := spaceDir(home, id)
	if err != nil {
		return nil
	}
	raw, err := os.ReadFile(filepath.Join(dir, "versions.json"))
	if err != nil {
		return nil
	}
	var vs []SpaceVersion
	json.Unmarshal(raw, &vs)
	return vs
}

// snapshotSpace records the current on-disk state as a restorable version.
// Caller holds a.mu (or single-threaded CLI).
func (a *app) snapshotSpace(id, note, actor string) {
	m, htmlDoc, data, problems := loadSpace(a.store.Home, id)
	if len(problems) > 0 {
		return
	}
	vs := loadSpaceVersions(a.store.Home, id)
	next := 1
	for _, v := range vs {
		if v.Version >= next {
			next = v.Version + 1
		}
	}
	vs = append(vs, SpaceVersion{Version: next, Note: truncateRunes(note, 120),
		Actor: actor, CreatedAt: time.Now(), Manifest: m, HTML: htmlDoc, Data: data})
	if len(vs) > 20 {
		vs = vs[len(vs)-20:]
	}
	dir, _ := spaceDir(a.store.Home, id)
	raw, _ := json.MarshalIndent(vs, "", " ")
	os.WriteFile(filepath.Join(dir, "versions.json"), append(raw, '\n'), 0o644)
}

func (a *app) spaceList() []map[string]any {
	a.maybeRefreshWeeklyDashboard(time.Now())
	out := []map[string]any{}
	entries, _ := os.ReadDir(spacesDir(a.store.Home))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		m, _, data, problems := loadSpace(a.store.Home, e.Name())
		rows := 0
		for _, t := range data.Tables {
			rows += len(t)
		}
		out = append(out, map[string]any{
			"id": e.Name(), "name": m.Name, "label": m.Label, "emoji": m.Emoji,
			"description": m.Description, "author_bot": m.AuthorBot,
			"template": m.Template, "permissions": m.Permissions,
			"tables": m.Tables, "rows": rows, "version": m.Version,
			"valid": len(problems) == 0, "problems": problems,
			"updated_at": m.UpdatedAt,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["id"].(string) < out[j]["id"].(string) })
	return out
}

func uniqueSpaceID(home, base string) string {
	if base == "" || !layoutNameRe.MatchString(base) {
		base = "space"
	}
	id := base
	for i := 2; ; i++ {
		if _, err := os.Stat(filepath.Join(spacesDir(home), id)); os.IsNotExist(err) {
			return id
		}
		id = fmt.Sprintf("%s-%d", base, i)
	}
}

// installSpace writes a space (create or replace). Caller holds a.mu.
func (a *app) installSpace(m SpaceManifest, htmlDoc string, data *SpaceData, source string) (SpaceManifest, []string) {
	m = normalizeSpaceManifest(m)
	if problems := validateSpaceManifest(m); len(problems) > 0 {
		return m, problems
	}
	if len(htmlDoc) > 512*1024 {
		return m, []string{"index.html 超過 512KB 上限"}
	}
	if strings.TrimSpace(htmlDoc) == "" {
		return m, []string{"index.html 不能是空的"}
	}
	d := emptySpaceData(m)
	if data != nil {
		d = *data
		if d.Tables == nil {
			d.Tables = map[string][]map[string]any{}
		}
		for _, t := range m.Tables {
			if d.Tables[t.Name] == nil {
				d.Tables[t.Name] = []map[string]any{}
			}
		}
		if d.KV == nil {
			d.KV = map[string]any{}
		}
	}
	if err := writeSpaceFiles(a.store.Home, m, htmlDoc, d); err != nil {
		return m, []string{err.Error()}
	}
	a.store.Audit("space.install", m.ID+" "+source)
	return m, nil
}

// ---- Built-in templates (offline, original) ----

type spaceTemplate struct {
	ID, Label, Emoji, Desc string
	Tables                 []SpaceTable
	Seed                   map[string][]map[string]any
	HTML                   string
}

const spaceCSS = `<style>
body{font-family:-apple-system,BlinkMacSystemFont,"SF Pro Text","PingFang TC","Microsoft JhengHei",sans-serif;margin:0;padding:20px;color:#1d1d1f;background:transparent;font-size:14.5px;line-height:1.55;letter-spacing:-.005em}
h2{margin:4px 0 12px}.cols{display:flex;gap:12px;align-items:flex-start;flex-wrap:wrap}
.col{flex:1;min-width:190px;background:rgba(128,128,128,.07);border-radius:16px;padding:14px}
.card{background:rgba(255,255,255,.92);border:1px solid rgba(128,128,128,.16);border-radius:13px;padding:11px 13px;margin:9px 0;box-shadow:0 1px 3px rgba(16,24,40,.06)}
.row{display:flex;gap:8px;align-items:center;flex-wrap:wrap;margin:8px 0}
input,select,textarea{border:1px solid #d8cfc0;border-radius:9px;padding:7px 10px;font:inherit}
button{cursor:pointer;border-radius:10px;border:1px solid rgba(128,128,128,.3);background:rgba(128,128,128,.07);color:inherit;padding:7px 14px;font:inherit;font-weight:600;min-height:36px}
button.primary{background:#c2511f;color:#fff;border-color:transparent}
.mut{opacity:.65;font-size:13px}.tag{background:rgba(128,128,128,.14);border-radius:99px;padding:1px 8px;font-size:12px}
table{border-collapse:collapse;width:100%}td,th{border-bottom:1px solid #eee;padding:7px;text-align:left}
.bar{height:10px;background:rgba(128,128,128,.16);border-radius:99px;overflow:hidden}.bar i{display:block;height:100%;background:#177a4c}
.err{color:#b3261e}
</style>`

func spaceTemplates() []spaceTemplate {
	board := `<h2>📋 Sprint 看板</h2><div class="row"><input id="title" placeholder="新卡片標題" style="flex:1">
<select id="col"><option>待辦</option><option>進行中</option><option>完成</option></select>
<button class="primary" id="add">新增</button><span class="mut" id="st"></span></div><div class="cols" id="cols"></div>
<script>
var COLS=['待辦','進行中','完成'];
function esc(s){return String(s==null?'':s).replace(/[&<>"]/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]})}
function render(rows){
document.getElementById('cols').innerHTML=COLS.map(function(c){
var cards=rows.filter(function(r){return r.status===c});
return '<div class="col"><b>'+c+'（'+cards.length+'）</b>'+cards.map(function(r){
var next=COLS[COLS.indexOf(c)+1];
return '<div class="card">'+esc(r.title)+(r.owner?' <span class="tag">'+esc(r.owner)+'</span>':'')+
'<div class="row">'+(next?'<button data-move="'+r.id+'" data-to="'+next+'">→ '+next+'</button>':'')+
'<button data-del="'+r.id+'">刪除</button></div></div>'}).join('')+'</div>'}).join('');
Array.prototype.forEach.call(document.querySelectorAll('[data-move]'),function(b){b.onclick=function(){
hc.space.update('cards',b.getAttribute('data-move'),{status:b.getAttribute('data-to')}).then(load)}});
Array.prototype.forEach.call(document.querySelectorAll('[data-del]'),function(b){b.onclick=function(){
hc.space.remove('cards',b.getAttribute('data-del')).then(load)}});
}
function load(){hc.space.list('cards').then(render).catch(function(e){document.getElementById('st').textContent=e.message})}
document.getElementById('add').onclick=function(){var t=document.getElementById('title').value.trim();if(!t)return;
hc.space.insert('cards',{title:t,status:document.getElementById('col').value}).then(function(){
document.getElementById('title').value='';load()})};
load();
</script>`
	meetings := `<h2>🗣️ 會議追蹤</h2><div class="row"><input id="topic" placeholder="會議主題" style="flex:1">
<input id="when" placeholder="時間（例如 週五 10:00）"><button class="primary" id="add">新增</button></div>
<div id="list"></div>
<script>
function esc(s){return String(s==null?'':s).replace(/[&<>"]/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]})}
function load(){hc.space.list('meetings').then(function(rows){
document.getElementById('list').innerHTML=rows.length?rows.map(function(r){
return '<div class="card"><b>'+esc(r.topic)+'</b> <span class="tag">'+esc(r.when||'未定')+'</span> '+
'<span class="tag">'+esc(r.status||'待開')+'</span>'+(r.decision?'<div class="mut">決策：'+esc(r.decision)+'</div>':'')+
'<div class="row"><button data-done="'+r.id+'">標記完成</button><button data-del="'+r.id+'">刪除</button></div></div>'}).join('')
:'<div class="mut">還沒有會議，在上面新增第一場。</div>';
Array.prototype.forEach.call(document.querySelectorAll('[data-done]'),function(b){b.onclick=function(){
hc.space.update('meetings',b.getAttribute('data-done'),{status:'完成'}).then(load)}});
Array.prototype.forEach.call(document.querySelectorAll('[data-del]'),function(b){b.onclick=function(){
hc.space.remove('meetings',b.getAttribute('data-del')).then(load)}});
})}
document.getElementById('add').onclick=function(){var t=document.getElementById('topic').value.trim();if(!t)return;
hc.space.insert('meetings',{topic:t,when:document.getElementById('when').value,status:'待開'}).then(load)};
load();
</script>`
	dashboard := `<h2>📊 專案儀表板</h2><div id="stats" class="row"></div><div id="list"></div>
<div class="row"><input id="name" placeholder="指標名稱" style="flex:1"><input id="value" placeholder="數值" size="8">
<input id="target" placeholder="目標" size="8"><button class="primary" id="add">新增指標</button></div>
<script>
function esc(s){return String(s==null?'':s).replace(/[&<>"]/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]})}
function load(){hc.space.list('metrics').then(function(rows){
document.getElementById('stats').innerHTML='<span class="tag">指標 '+rows.length+' 個</span>';
document.getElementById('list').innerHTML=rows.length?rows.map(function(r){
var v=parseFloat(r.value)||0,t=parseFloat(r.target)||0,p=t>0?Math.min(100,Math.round(v/t*100)):0;
return '<div class="card"><b>'+esc(r.name)+'</b> '+esc(r.value)+(t?' / '+esc(r.target)+'（'+p+'%）':'')+
'<div class="bar"><i style="width:'+p+'%"></i></div><div class="row"><button data-del="'+r.id+'">刪除</button></div></div>'}).join('')
:'<div class="mut">還沒有指標，Bot 或你在下面新增。</div>';
Array.prototype.forEach.call(document.querySelectorAll('[data-del]'),function(b){b.onclick=function(){
hc.space.remove('metrics',b.getAttribute('data-del')).then(load)}});
})}
document.getElementById('add').onclick=function(){var n=document.getElementById('name').value.trim();if(!n)return;
hc.space.insert('metrics',{name:n,value:document.getElementById('value').value,target:document.getElementById('target').value}).then(load)};
load();
</script>`
	explorer := `<h2>🔎 資料探索器</h2><div class="mut">貼上 CSV（第一列是欄位名），存進這個空間自己的資料表，之後 Bot 也能讀寫。</div>
<textarea id="csv" rows="6" style="width:100%" placeholder="name,value&#10;alpha,10&#10;beta,20"></textarea>
<div class="row"><button class="primary" id="import">匯入 CSV</button><span class="mut" id="st"></span></div><div id="view"></div>
<script>
function esc(s){return String(s==null?'':s).replace(/[&<>"]/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]})}
function load(){hc.space.list('rows').then(function(rows){
if(!rows.length){document.getElementById('view').innerHTML='<div class="mut">還沒有資料。</div>';return}
var cols=[];rows.forEach(function(r){Object.keys(r).forEach(function(k){if(k!=='id'&&cols.indexOf(k)<0)cols.push(k)})});
document.getElementById('view').innerHTML='<table><tr>'+cols.map(function(c){return '<th>'+esc(c)+'</th>'}).join('')+'</tr>'+
rows.map(function(r){return '<tr>'+cols.map(function(c){return '<td>'+esc(r[c])+'</td>'}).join('')+'</tr>'}).join('')+'</table>';
})}
document.getElementById('import').onclick=function(){
var lines=document.getElementById('csv').value.trim().split(/\n/).filter(Boolean);
if(lines.length<2){document.getElementById('st').textContent='至少要標題列＋一列資料';return}
var cols=lines[0].split(',').map(function(s){return s.trim()});
var chain=Promise.resolve(),n=0;
lines.slice(1).forEach(function(line){var vals=line.split(',');var row={};
cols.forEach(function(c,i){row[c]=(vals[i]||'').trim()});
chain=chain.then(function(){return hc.space.insert('rows',row).then(function(){n++})})});
chain.then(function(){document.getElementById('st').textContent='✅ 已匯入 '+n+' 列';load()})
.catch(function(e){document.getElementById('st').textContent='❌ '+e.message});
};
load();
</script>`
	return []spaceTemplate{
		{ID: "sprint-board", Label: "Sprint 看板", Emoji: "📋", Desc: "三欄看板：待辦/進行中/完成，人和 Bot 都能搬卡。",
			Tables: []SpaceTable{{Name: "cards", Label: "卡片", Columns: []string{"title", "status", "owner"}}},
			Seed: map[string][]map[string]any{"cards": {
				{"id": "seed-1", "title": "範例：把這張卡搬到進行中", "status": "待辦"},
				{"id": "seed-2", "title": "範例：Bot 更新的卡會出現在這裡", "status": "進行中"},
			}}, HTML: spaceCSS + board},
		{ID: "meeting-tracker", Label: "會議追蹤", Emoji: "🗣️", Desc: "追蹤會議主題、時間、狀態與決策。",
			Tables: []SpaceTable{{Name: "meetings", Label: "會議", Columns: []string{"topic", "when", "status", "decision"}}},
			Seed:   map[string][]map[string]any{"meetings": {{"id": "seed-1", "topic": "範例：週會", "when": "週五 10:00", "status": "待開"}}},
			HTML:   spaceCSS + meetings},
		{ID: "project-dashboard", Label: "專案儀表板", Emoji: "📊", Desc: "指標與目標進度條，Bot 可持續更新數值。",
			Tables: []SpaceTable{{Name: "metrics", Label: "指標", Columns: []string{"name", "value", "target"}}},
			Seed:   map[string][]map[string]any{"metrics": {{"id": "seed-1", "name": "範例完成率", "value": "60", "target": "100"}}},
			HTML:   spaceCSS + dashboard},
		{ID: "data-explorer", Label: "資料探索器", Emoji: "🔎", Desc: "貼 CSV 變表格，存在空間自己的資料表。",
			Tables: []SpaceTable{{Name: "rows", Label: "資料列", Columns: []string{"name", "value"}}},
			HTML:   spaceCSS + explorer},
	}
}

func spaceTemplateByID(id string) (spaceTemplate, bool) {
	for _, t := range spaceTemplates() {
		if t.ID == id {
			return t, true
		}
	}
	return spaceTemplate{}, false
}

// createSpaceFromPrompt: one sentence -> space. Template by keywords,
// name from the sentence, author Bot recorded. Caller holds a.mu.
func (a *app) createSpaceFromPrompt(prompt, authorBot string) (SpaceManifest, []string) {
	p := strings.ToLower(prompt)
	tmplID := "project-dashboard"
	switch {
	case strings.Contains(p, "看板") || strings.Contains(p, "sprint") || strings.Contains(p, "kanban") || strings.Contains(p, "任務板"):
		tmplID = "sprint-board"
	case strings.Contains(p, "會議") || strings.Contains(p, "meeting"):
		tmplID = "meeting-tracker"
	case strings.Contains(p, "csv") || strings.Contains(p, "資料") || strings.Contains(p, "探索") || strings.Contains(p, "表格"):
		tmplID = "data-explorer"
	}
	tmpl, _ := spaceTemplateByID(tmplID)
	name := strings.TrimSpace(prompt)
	for _, cut := range []string{"幫我做一個", "幫我做", "做一個", "建立一個", "建立", "新增一個", "新增", "請做", "想要一個", "想要"} {
		name = strings.TrimSpace(strings.TrimPrefix(name, cut))
	}
	if name == "" || len([]rune(name)) > 30 {
		name = tmpl.Label
	}
	id := uniqueSpaceID(a.store.Home, tmplID)
	m := SpaceManifest{ID: id, Name: name, Label: name, Emoji: tmpl.Emoji,
		Description: "由一句話建立：" + truncateRunes(prompt, 80),
		AuthorBot:   authorBot, Template: tmplID,
		Permissions: []string{"action:chat", "read:tasks"}, Tables: tmpl.Tables}
	data := emptySpaceData(m)
	for table, rows := range tmpl.Seed {
		data.Tables[table] = rows
	}
	return a.installSpace(m, tmpl.HTML, &data, "prompt")
}

func (a *app) createSpaceFromTemplate(templateID, authorBot string) (SpaceManifest, []string) {
	tmpl, ok := spaceTemplateByID(templateID)
	if !ok {
		return SpaceManifest{}, []string{"沒有這個空間範本：" + templateID}
	}
	id := uniqueSpaceID(a.store.Home, tmpl.ID)
	m := SpaceManifest{ID: id, Name: tmpl.Label, Label: tmpl.Label, Emoji: tmpl.Emoji,
		Description: tmpl.Desc, AuthorBot: authorBot, Template: tmpl.ID,
		Permissions: []string{"action:chat", "read:tasks"}, Tables: tmpl.Tables}
	data := emptySpaceData(m)
	for table, rows := range tmpl.Seed {
		data.Tables[table] = rows
	}
	return a.installSpace(m, tmpl.HTML, &data, "template")
}

// artifactToSpace: one click from 成果庫. HTML artifacts become the app;
// anything else is wrapped as escaped readable content. Caller holds a.mu.
// artifactToSpaceOpts: artifact HTML is Bot-generated content, so
// action:chat is NOT auto-granted; only an explicit user opt-in
// (allowChat) adds it. Default space can only use its own tables.
func (a *app) artifactToSpace(artifactID, authorBot string) (SpaceManifest, []string) {
	return a.artifactToSpaceOpts(artifactID, authorBot, false)
}

func (a *app) artifactToSpaceOpts(artifactID, authorBot string, allowChat bool) (SpaceManifest, []string) {
	var art *Artifact
	for _, x := range a.store.State.Artifacts {
		if x.ID == artifactID {
			art = x
		}
	}
	if art == nil {
		return SpaceManifest{}, []string{"找不到成果 " + artifactID}
	}
	content := ""
	for _, v := range art.Versions {
		if v.Version == art.CurrentVersion {
			content = v.Content
		}
	}
	if content == "" && len(art.Versions) > 0 {
		content = art.Versions[len(art.Versions)-1].Content
	}
	var doc string
	if art.Kind == "html" && strings.Contains(strings.ToLower(content), "<") {
		doc = content
	} else {
		doc = spaceCSS + "<h2>📄 " + html.EscapeString(art.Title) + "</h2><pre style=\"white-space:pre-wrap\">" +
			html.EscapeString(content) + "</pre>" +
			`<div class="mut">由成果庫一鍵變空間；原始成果仍保留在成果庫。</div>`
	}
	id := uniqueSpaceID(a.store.Home, "artifact-space")
	bot := authorBot
	if bot == "" {
		bot = art.BotID
	}
	perms := []string{}
	if allowChat {
		perms = []string{"action:chat"}
	}
	m := SpaceManifest{ID: id, Name: art.Title, Label: art.Title, Emoji: "📄",
		Description: "由成果「" + art.Title + "」變成的空間", AuthorBot: bot,
		Template: "artifact", Permissions: perms,
		Tables: []SpaceTable{{Name: "notes", Label: "筆記", Columns: []string{"text"}}}}
	return a.installSpace(m, doc, nil, "artifact")
}

// ---- Bridge (window.hc.space.*) ----

// checkSpaceColumns rejects undeclared columns (declared tables only).
func checkSpaceColumns(m SpaceManifest, table string, row map[string]any) error {
	tbl, ok := m.table(table)
	if !ok {
		return fmt.Errorf("空間 %s 沒有資料表 %q", m.ID, table)
	}
	allowed := map[string]bool{"id": true}
	for _, c := range tbl.Columns {
		allowed[c] = true
	}
	for k := range row {
		if !allowed[k] {
			return fmt.Errorf("資料表 %s 沒有宣告欄位 %q（宣告：%s）", table, k, strings.Join(tbl.Columns, "、"))
		}
	}
	return nil
}

// Space bridge rate limits, mirroring modCall: actions scarce,
// writes bounded, reads bounded. A looping/hostile space iframe
// cannot spam Bot jobs or hammer its own tables/kv.
var (
	spaceActionLimiter = newRateLimiter(10, time.Minute)
	spaceWriteLimiter  = newRateLimiter(60, time.Minute)
	spaceReadLimiter   = newRateLimiter(120, time.Minute)
)

const maxSpaceKVKeys = 200

func (ws *webServer) spaceCall(id, method string, params map[string]any) (any, error) {
	a := ws.app
	str := func(k string) string { s, _ := params[k].(string); return s }
	a.mu.Lock()
	m, _, data, problems := loadSpace(a.store.Home, id)
	a.mu.Unlock()
	if len(problems) > 0 {
		return nil, fmt.Errorf("空間 %s 有問題：%s", id, strings.Join(problems, "；"))
	}
	needPerm := map[string]string{
		"space.tasks": "read:tasks", "space.inbox": "read:inbox",
		"space.askBot": "action:chat",
	}
	if perm, ok := needPerm[method]; ok && !m.hasPermission(perm) {
		a.store.Audit("space.denied", id+" "+method+" needs "+perm)
		return nil, fmt.Errorf("權限不足：空間 %s 沒有宣告 %s（%s），已擋下", id, perm, spacePermissions[perm])
	}
	limiter, class := spaceReadLimiter, "read"
	switch method {
	case "space.askBot":
		limiter, class = spaceActionLimiter, "action"
	case "space.insert", "space.update", "space.remove", "space.kvSet":
		limiter, class = spaceWriteLimiter, "write"
	}
	if !limiter.allow(id + ":" + class) {
		a.store.Audit("space.rate_limited", id+" "+method)
		return nil, fmt.Errorf("空間 %s 呼叫太頻繁（%s 上限 %d/分鐘），稍後再試", id, class, limiter.limit)
	}
	saveData := func(note string) error {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.snapshotSpace(id, note, "space-ui")
		_, htmlDoc, _, probs := loadSpace(a.store.Home, id)
		if len(probs) > 0 {
			return fmt.Errorf("%s", strings.Join(probs, "；"))
		}
		m2, _, _, _ := loadSpace(a.store.Home, id)
		m2.Version++
		return writeSpaceFiles(a.store.Home, m2, htmlDoc, data)
	}
	switch method {
	case "space.tables":
		return m.Tables, nil
	case "space.list":
		table := str("table")
		if _, ok := m.table(table); !ok {
			return nil, fmt.Errorf("空間 %s 沒有資料表 %q", id, table)
		}
		rows := data.Tables[table]
		if rows == nil {
			rows = []map[string]any{}
		}
		return rows, nil
	case "space.insert":
		table := str("table")
		if _, ok := m.table(table); !ok {
			return nil, fmt.Errorf("空間 %s 沒有資料表 %q", id, table)
		}
		row, _ := params["row"].(map[string]any)
		if row == nil {
			return nil, fmt.Errorf("row 不能是空的")
		}
		if err := checkSpaceColumns(m, table, row); err != nil {
			return nil, err
		}
		if len(data.Tables[table]) >= 2000 {
			return nil, fmt.Errorf("資料表 %s 已滿（2000 列）", table)
		}
		if _, ok := row["id"]; !ok {
			row["id"] = fmt.Sprintf("r-%d", time.Now().UnixNano())
		}
		raw, _ := json.Marshal(row)
		if len(raw) > 32*1024 {
			return nil, fmt.Errorf("一列資料超過 32KB 上限")
		}
		data.Tables[table] = append(data.Tables[table], row)
		if err := saveData("insert " + table); err != nil {
			return nil, err
		}
		return row, nil
	case "space.update":
		table, rowID := str("table"), str("id")
		patch, _ := params["patch"].(map[string]any)
		if patch == nil {
			patch, _ = params["row"].(map[string]any)
		}
		if err := checkSpaceColumns(m, table, patch); err != nil {
			return nil, err
		}
		for _, row := range data.Tables[table] {
			if fmt.Sprint(row["id"]) == rowID {
				for k, v := range patch {
					if k != "id" {
						row[k] = v
					}
				}
				if err := saveData("update " + table); err != nil {
					return nil, err
				}
				return row, nil
			}
		}
		return nil, fmt.Errorf("找不到 %s 的列 %s", table, rowID)
	case "space.remove":
		table, rowID := str("table"), str("id")
		kept := []map[string]any{}
		found := false
		for _, row := range data.Tables[table] {
			if fmt.Sprint(row["id"]) == rowID {
				found = true
				continue
			}
			kept = append(kept, row)
		}
		if !found {
			return nil, fmt.Errorf("找不到 %s 的列 %s", table, rowID)
		}
		data.Tables[table] = kept
		if err := saveData("remove " + table); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, nil
	case "space.kvGet":
		return map[string]any{"key": str("key"), "value": data.KV[str("key")]}, nil
	case "space.kvSet":
		key := str("key")
		if len(key) == 0 || len(key) > 128 {
			return nil, fmt.Errorf("key 長度要 1..128")
		}
		raw, _ := json.Marshal(params["value"])
		if len(raw) > 64*1024 {
			return nil, fmt.Errorf("value 超過 64KB 上限")
		}
		if data.KV == nil {
			data.KV = map[string]any{}
		}
		if _, exists := data.KV[key]; !exists && len(data.KV) >= maxSpaceKVKeys {
			return nil, fmt.Errorf("空間 kv 已滿（%d 個 key 上限），先刪舊 key", maxSpaceKVKeys)
		}
		data.KV[key] = params["value"]
		if err := saveData("kv set"); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, nil
	case "space.tasks":
		a.mu.Lock()
		defer a.mu.Unlock()
		out := []map[string]any{}
		tasks := a.store.State.Tasks
		for i := len(tasks) - 1; i >= 0 && len(out) < 50; i-- {
			t := tasks[i]
			out = append(out, map[string]any{"id": t.ID, "bot": t.BotID,
				"objective": truncateRunes(t.Objective, 120), "status": t.Status})
		}
		return out, nil
	case "space.inbox":
		a.mu.Lock()
		defer a.mu.Unlock()
		a.syncInbox()
		return a.needsYouCards(func(c HomeCard) HomeCard { return c }), nil
	case "space.askBot":
		text := strings.TrimSpace(str("text"))
		if text == "" {
			return nil, fmt.Errorf("text 不能是空的")
		}
		botID := m.AuthorBot
		if botID == "" {
			botID = "chief-of-staff"
		}
		bot, err := FindBot(a.store.Home, botID)
		if err != nil {
			return nil, err
		}
		job, err := a.startJob(bot, ""+text, "", "space:"+id,
			execOptions{source: "space:" + id}, "")
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "job_id": job.ID, "message": "✅ 已請 " + bot.Name + " 處理"}, nil
	}
	return nil, fmt.Errorf("不認識的空間方法：%s", method)
}

// updateSpaceData is the Bot/API path: replace a table or merge kv.
// Caller holds a.mu.
func (a *app) updateSpaceData(id, table string, rows []map[string]any, kv map[string]any, actor string) error {
	m, htmlDoc, data, problems := loadSpace(a.store.Home, id)
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "；"))
	}
	a.snapshotSpace(id, "bot update", actor)
	if table != "" {
		if _, ok := m.table(table); !ok {
			return fmt.Errorf("空間 %s 沒有資料表 %q", id, table)
		}
		if len(rows) > 2000 {
			return fmt.Errorf("資料表 %s 超過 2000 列上限", table)
		}
		data.Tables[table] = rows
	}
	if data.KV == nil {
		data.KV = map[string]any{}
	}
	for k, v := range kv {
		if len(k) == 0 || len(k) > 128 {
			return fmt.Errorf("kv key 長度要 1..128")
		}
		if _, exists := data.KV[k]; !exists && len(data.KV) >= maxSpaceKVKeys {
			return fmt.Errorf("空間 kv 已滿（%d 個 key 上限）", maxSpaceKVKeys)
		}
		data.KV[k] = v
	}
	m.Version++
	return writeSpaceFiles(a.store.Home, m, htmlDoc, data)
}

func (ws *webServer) spaceAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	parts := strings.Split(strings.TrimPrefix(path, "spaces"), "/")
	if path == "spaces" && r.Method == "GET" {
		a.mu.Lock()
		defer a.mu.Unlock()
		templates := []map[string]any{}
		for _, t := range spaceTemplates() {
			templates = append(templates, map[string]any{"id": t.ID, "label": t.Label,
				"emoji": t.Emoji, "description": t.Desc, "tables": t.Tables})
		}
		writeJSON(w, 200, map[string]any{"spaces": a.spaceList(), "templates": templates,
			"note": "空間跑在沙箱 iframe 裡，不能連網/讀檔；只能透過權限橋讀寫自己的資料"})
		return
	}
	if path == "spaces/create" && r.Method == "POST" {
		var body struct {
			Prompt   string `json:"prompt"`
			Template string `json:"template"`
			Bot      string `json:"bot"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		a.mu.Lock()
		defer a.mu.Unlock()
		var m SpaceManifest
		var problems []string
		if body.Template != "" {
			m, problems = a.createSpaceFromTemplate(body.Template, body.Bot)
		} else if strings.TrimSpace(body.Prompt) != "" {
			m, problems = a.createSpaceFromPrompt(body.Prompt, body.Bot)
		} else {
			problems = []string{"請打一句話（例如：幫我做一個 sprint 看板）或選範本"}
		}
		if problems != nil {
			writeJSON(w, 400, map[string]any{"error": strings.Join(problems, "；"), "problems": problems})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "space": m, "spaces": a.spaceList(),
			"message": "🪟 空間「" + m.Label + "」建好了，在左側邊欄「空間」打開"})
		return
	}
	if path == "spaces/from-artifact" && r.Method == "POST" {
		var body struct {
			ArtifactID string `json:"artifact_id"`
			Bot        string `json:"bot"`
			AllowChat  bool   `json:"allow_chat"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		a.mu.Lock()
		defer a.mu.Unlock()
		m, problems := a.artifactToSpaceOpts(body.ArtifactID, body.Bot, body.AllowChat)
		if problems != nil {
			writeJSON(w, 400, map[string]any{"error": strings.Join(problems, "；")})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "space": m, "spaces": a.spaceList(),
			"message": "🪟 成果已變成空間「" + m.Label + "」"})
		return
	}
	if strings.HasPrefix(path, "spaces/") && strings.HasSuffix(path, "/to-artifact") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "spaces/"), "/to-artifact")
		a.mu.Lock()
		defer a.mu.Unlock()
		m, _, data, problems := loadSpace(a.store.Home, id)
		if len(problems) > 0 {
			writeJSON(w, 404, map[string]any{"error": strings.Join(problems, "；")})
			return
		}
		var b strings.Builder
		b.WriteString("# " + m.Label + "（空間快照）\n\n")
		for _, tbl := range m.Tables {
			b.WriteString("## " + tbl.Label + "\n\n")
			rows := data.Tables[tbl.Name]
			if len(rows) == 0 {
				b.WriteString("（尚無資料）\n\n")
				continue
			}
			b.WriteString("| " + strings.Join(tbl.Columns, " | ") + " |\n|")
			for range tbl.Columns {
				b.WriteString("---|")
			}
			b.WriteString("\n")
			for _, row := range rows {
				cells := []string{}
				for _, c := range tbl.Columns {
					cells = append(cells, fmt.Sprintf("%v", row[c]))
				}
				b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
			}
			b.WriteString("\n")
		}
		art := a.createArtifact(m.Label+" 快照", "report", b.String(), m.AuthorBot, "", "", "", "由空間匯出快照")
		a.store.Save()
		writeJSON(w, 200, map[string]any{"ok": true, "artifact_id": art.ID,
			"message": "📦 已把空間目前資料存成成果快照（靜態檔案，可下載）"})
		return
	}
	if len(parts) < 2 || !layoutNameRe.MatchString(parts[1]) {
		writeJSON(w, 400, map[string]any{"error": "space id 不合法"})
		return
	}
	id := parts[1]
	action := ""
	if len(parts) > 2 {
		action = parts[2]
	}
	switch {
	case action == "" && r.Method == "GET":
		a.mu.Lock()
		defer a.mu.Unlock()
		m, _, data, problems := loadSpace(a.store.Home, id)
		if len(problems) > 0 {
			writeJSON(w, 404, map[string]any{"error": strings.Join(problems, "；")})
			return
		}
		writeJSON(w, 200, map[string]any{"space": m, "data": data,
			"versions": spaceVersionSummaries(a.store.Home, id)})
	case action == "code" && r.Method == "GET":
		a.mu.Lock()
		defer a.mu.Unlock()
		m, htmlDoc, _, problems := loadSpace(a.store.Home, id)
		if len(problems) > 0 {
			writeJSON(w, 400, map[string]any{"error": strings.Join(problems, "；"), "problems": problems})
			return
		}
		sum := sha256.Sum256([]byte(htmlDoc))
		writeJSON(w, 200, map[string]any{"manifest": m, "html": htmlDoc,
			"etag": hex.EncodeToString(sum[:8])})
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
		result, err := ws.spaceCall(id, body.Method, body.Params)
		if err != nil {
			writeJSON(w, 403, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "result": result})
	case action == "data" && r.Method == "POST":
		var body struct {
			Table string           `json:"table"`
			Rows  []map[string]any `json:"rows"`
			KV    map[string]any   `json:"kv"`
			Actor string           `json:"actor"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": "請求格式錯誤"})
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if err := a.updateSpaceData(id, body.Table, body.Rows, body.KV, firstNonEmpty(body.Actor, "api")); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		_, _, data, _ := loadSpace(a.store.Home, id)
		writeJSON(w, 200, map[string]any{"ok": true, "data": data, "message": "✅ 空間資料已更新（舊版已存版本紀錄）"})
	case action == "versions" && r.Method == "GET":
		a.mu.Lock()
		defer a.mu.Unlock()
		writeJSON(w, 200, map[string]any{"versions": spaceVersionSummaries(a.store.Home, id)})
	case action == "restore" && r.Method == "POST":
		var body struct {
			Version int `json:"version"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		a.mu.Lock()
		defer a.mu.Unlock()
		for _, v := range loadSpaceVersions(a.store.Home, id) {
			if v.Version == body.Version {
				a.snapshotSpace(id, "restore 前備份", "human")
				m := v.Manifest
				m.Version++
				if err := writeSpaceFiles(a.store.Home, m, v.HTML, v.Data); err != nil {
					writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
					return
				}
				writeJSON(w, 200, map[string]any{"ok": true, "message": fmt.Sprintf("↩️ 已回復到版本 %d", body.Version)})
				return
			}
		}
		writeJSON(w, 404, map[string]any{"error": fmt.Sprintf("找不到版本 %d", body.Version)})
	case action == "delete" && r.Method == "POST":
		a.mu.Lock()
		defer a.mu.Unlock()
		dir, err := spaceDir(a.store.Home, id)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		if err := os.RemoveAll(dir); err != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
			return
		}
		delete(a.store.State.GalleryInstalled, "space:"+id)
		if err := a.store.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": "儲存失敗：" + err.Error()})
			return
		}
		a.store.Audit("space.delete", id)
		writeJSON(w, 200, map[string]any{"ok": true, "spaces": a.spaceList(), "message": "🗑️ 已刪除空間 " + id})
	case action == "export" && r.Method == "POST":
		var body struct {
			IncludeData bool `json:"include_data"`
			Confirm     bool `json:"confirm"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		a.mu.Lock()
		defer a.mu.Unlock()
		p, err := a.exportSpacePackOpts(id, body.IncludeData, body.Confirm)
		if err != nil {
			if se, ok := err.(*packSecretError); ok {
				writeJSON(w, 200, map[string]any{"needs_confirm": true,
					"redactions": se.Redactions, "message": "⚠️ " + err.Error()})
				return
			}
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		raw, _ := json.MarshalIndent(p, "", " ")
		writeJSON(w, 200, map[string]any{"ok": true,
			"filename": "space-" + id + ".herdingcats-pack.json", "content": string(raw),
			"message": "📦 空間 pack 已產生，commit 到公司私有 GitLab/Azure 分享（預設不含資料）"})
	default:
		writeJSON(w, 404, map[string]any{"error": "unknown spaces endpoint"})
	}
}

func spaceVersionSummaries(home, id string) []map[string]any {
	out := []map[string]any{}
	for _, v := range loadSpaceVersions(home, id) {
		out = append(out, map[string]any{"version": v.Version, "note": v.Note,
			"actor": v.Actor, "created_at": v.CreatedAt})
	}
	return out
}

func (a *app) exportSpacePack(id string, includeData bool) (packFile, error) {
	return a.exportSpacePackOpts(id, includeData, false)
}

func (a *app) exportSpacePackOpts(id string, includeData, confirm bool) (packFile, error) {
	m, htmlDoc, data, problems := loadSpace(a.store.Home, id)
	if len(problems) > 0 {
		return packFile{}, fmt.Errorf("%s", strings.Join(problems, "；"))
	}
	p := packFile{Format: "herdingcats-pack", Kind: "space", Name: id,
		Space: &m, Files: map[string]string{"index.html": htmlDoc}}
	if includeData {
		raw, _ := json.Marshal(data)
		if strings.Contains(Redact(string(raw)), "[REDACTED]") {
			return packFile{}, fmt.Errorf("資料裡疑似有機密，已擋下含資料匯出；請先清理或不含資料匯出")
		}
		d := data
		p.SpaceData = &d
	}
	// Share-scanner over manifest+HTML(+data): likely secrets block
	// export until the user confirms after seeing the findings.
	if findings := scanPackForSecrets(p); len(findings) > 0 && !confirm {
		return packFile{}, &packSecretError{findings}
	}
	return p, nil
}

// cmdSpace: herdingcats space list|create "<一句話>" [--bot id]|
// template <id>|show <id>|data <id> [--table t]|update-data <id> --table t
// --rows-json '[...]'|delete <id>|export <id> [--with-data]|restore <id> <v>
func (a *app) cmdSpace(args []string) error {
	pos, flags := parseArgs(args)
	sub := "list"
	if len(pos) > 0 {
		sub = pos[0]
	}
	switch sub {
	case "list":
		spaces := a.spaceList()
		if a.json {
			a.printJSON(spaces)
			return nil
		}
		if len(spaces) == 0 {
			a.printf("🪟 還沒有空間。試試：herdingcats space create \"幫我做一個 sprint 看板\"")
			return nil
		}
		for _, s := range spaces {
			a.printf("%s %s [%s] %d 列資料 · 作者 %s", s["emoji"], s["label"], s["id"], s["rows"], s["author_bot"])
		}
		return nil
	case "create":
		prompt := strings.Join(pos[1:], " ")
		if prompt == "" {
			return usageErr("space create \"幫我做一個 sprint 看板\" [--bot <bot-id>]")
		}
		m, problems := a.createSpaceFromPrompt(prompt, flags["bot"])
		if problems != nil {
			return fmt.Errorf("建立失敗：%s", strings.Join(problems, "；"))
		}
		if a.json {
			a.printJSON(m)
			return nil
		}
		a.printf("🪟 空間「%s」建好了 [%s]，在 Web 左側邊欄「空間」打開。", m.Label, m.ID)
		return nil
	case "template":
		if len(pos) < 2 {
			return usageErr("space template <sprint-board|meeting-tracker|project-dashboard|data-explorer>")
		}
		m, problems := a.createSpaceFromTemplate(pos[1], flags["bot"])
		if problems != nil {
			return fmt.Errorf("%s", strings.Join(problems, "；"))
		}
		if a.json {
			a.printJSON(m)
			return nil
		}
		a.printf("🪟 空間「%s」建好了 [%s]。", m.Label, m.ID)
		return nil
	case "show", "data":
		if len(pos) < 2 {
			return usageErr("space %s <id>", sub)
		}
		m, _, data, problems := loadSpace(a.store.Home, pos[1])
		if len(problems) > 0 {
			return fmt.Errorf("%s", strings.Join(problems, "；"))
		}
		if a.json {
			a.printJSON(map[string]any{"space": m, "data": data,
				"versions": spaceVersionSummaries(a.store.Home, pos[1])})
			return nil
		}
		a.printf("%s %s [%s] 作者 %s 權限 %s", m.Emoji, m.Label, m.ID, m.AuthorBot,
			strings.Join(m.Permissions, ","))
		for _, t := range m.Tables {
			a.printf(" 表 %s：%d 列", t.Name, len(data.Tables[t.Name]))
		}
		return nil
	case "update-data":
		if len(pos) < 2 || flags["table"] == "" {
			return usageErr("space update-data <id> --table <表> --rows-json '[{...}]'")
		}
		var rows []map[string]any
		if err := json.Unmarshal([]byte(flags["rows-json"]), &rows); err != nil {
			return fmt.Errorf("--rows-json 不是合法 JSON 陣列：%w", err)
		}
		if err := a.updateSpaceData(pos[1], flags["table"], rows, nil, firstNonEmpty(flags["bot"], "cli")); err != nil {
			return err
		}
		a.printf("✅ 空間 %s 的 %s 已更新（%d 列，舊版已存版本紀錄）", pos[1], flags["table"], len(rows))
		return nil
	case "delete":
		if len(pos) < 2 {
			return usageErr("space delete <id>")
		}
		dir, err := spaceDir(a.store.Home, pos[1])
		if err != nil {
			return err
		}
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
		a.printf("🗑️ 已刪除空間 %s", pos[1])
		return nil
	case "export":
		if len(pos) < 2 {
			return usageErr("space export <id> [--with-data]")
		}
		p, err := a.exportSpacePackOpts(pos[1], flags["with-data"] == "true", flags["yes"] == "true")
		if err != nil {
			return err
		}
		raw, _ := json.MarshalIndent(p, "", " ")
		fmt.Fprintln(a.out, string(raw))
		return nil
	case "restore":
		if len(pos) < 3 {
			return usageErr("space restore <id> <version>")
		}
		vnum, err := strconv.Atoi(pos[2])
		if err != nil {
			return usageErr("space restore <id> <version 數字>")
		}
		for _, v := range loadSpaceVersions(a.store.Home, pos[1]) {
			if v.Version == vnum {
				a.snapshotSpace(pos[1], "restore 前備份", "cli")
				m := v.Manifest
				m.Version++
				if err := writeSpaceFiles(a.store.Home, m, v.HTML, v.Data); err != nil {
					return err
				}
				a.printf("↩️ 空間 %s 已回復到版本 %d", pos[1], vnum)
				return nil
			}
		}
		return fmt.Errorf("找不到版本 %d", vnum)
	case "from-artifact":
		if len(pos) < 2 {
			return usageErr("space from-artifact <artifact-id>")
		}
		m, problems := a.artifactToSpaceOpts(pos[1], flags["bot"], flags["allow-chat"] == "true")
		if problems != nil {
			return fmt.Errorf("%s", strings.Join(problems, "；"))
		}
		a.printf("🪟 成果已變成空間「%s」[%s]。", m.Label, m.ID)
		return nil
	default:
		return usageErr("space list|create \"<一句話>\"|template <id>|show <id>|data <id>|update-data <id> --table t --rows-json '[...]'|delete <id>|export <id>|restore <id> <v>|from-artifact <id>")
	}
}
