package core

// Built-in offline Gallery + private import/export.
//
// Company VMs often cannot reach GitHub or the public internet (only a
// private GitLab/Azure), so the famous herdr-style gallery categories are
// replicated as ORIGINAL inspired-by entries bundled in the binary:
// layouts, mods, and themes install with one click and zero network.
// Nothing here copies third-party assets, code, or trademarks; names like
// catppuccin/tokyo-night describe well-known color-scheme families and the
// palettes are approximations written for HerdingCats.
//
// Sharing inside the company: export any mod/layout/theme as a
// herdingcats-pack JSON (commit it to private GitLab/Azure), and import
// from a private GitLab/Azure URL, a local folder, a .zip, or a pack JSON.
// Import always audits first (declared permissions + JS warnings + source)
// and needs explicit confirmation when anything looks risky. External
// GitHub/internet is never required.

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// GalleryEntry is one catalog item. Exactly one of Layout/Mod/Theme/Space set.
type GalleryEntry struct {
	ID          string // gallery id, e.g. layout-office / mod-agent-cards / theme-catppuccin
	Kind        string // layout|mod|theme
	Name        string // installed name (layout file / mod folder / theme name)
	Label       string
	Emoji       string
	Description string
	Category    string
	Colors      []string // CSS preview swatches
	Sketch      []string // layout sketch block labels for preview
	Layout      *LayoutFile
	Mod         *ModManifest
	ModJS       string
	Theme       *Theme
	Space       *SpaceManifest
	SpaceHTML   string
	SpaceSeed   map[string][]map[string]any
}

func gallerySourceOf(installed map[string]string, kind, name string) string {
	if installed == nil {
		return ""
	}
	return installed[kind+":"+name]
}

func galLayout(id, name, label, emoji, desc, cat string, colors, sketch []string, root, floating *LayoutNode, style string) GalleryEntry {
	return GalleryEntry{ID: id, Kind: "layout", Name: name, Label: label, Emoji: emoji,
		Description: desc, Category: cat, Colors: colors, Sketch: sketch,
		Layout: &LayoutFile{Name: name, Label: emoji + " " + label, Description: desc,
			Version: 1, Style: style, Root: root, Floating: floating}}
}

func galSidebar() *LayoutNode { n := blk("sidebar", 1); n.MinW = 200; return n }
func galMod(name string, w float64) *LayoutNode {
	return &LayoutNode{Type: "block", Block: "mod:" + name, Weight: w}
}

func galleryLayouts() []GalleryEntry {
	return []GalleryEntry{
		galLayout("layout-office", "gal-office", "辦公室", "🏢",
			"俯視辦公室地圖佔主畫面，右邊疊需要你與任務，貓咪小幫手浮動抽屜。靈感來自 herdr office 類 layout。",
			"辦公室", []string{"#f3e5cf", "#d96c2c", "#7fb069"},
			[]string{"側邊欄", "🏢 辦公室地圖", "需要你/任務"},
			rowN(1, galSidebar(), blk("office", 3.4),
				stackN(1.6, blk("inbox", 1), blk("tasks", 1), blk("home-zones", 1))),
			blk("cat-helper", 1), ""),
		galLayout("layout-board", "gal-board", "看板", "📋",
			"團隊任務板三欄並排：任務板、需要你、任務，盯進度專用。靈感來自 herdr board 類 layout。",
			"看板", []string{"#e8eef7", "#3b82f6", "#f59e0b"},
			[]string{"側邊欄", "📋 團隊任務板", "需要你", "任務"},
			rowN(1, galSidebar(), blk("team-board", 2.4),
				colN(1.5, blk("inbox", 1), blk("tasks", 1.4))), nil, ""),
		galLayout("layout-chat", "gal-chat-channels", "聊天頻道", "💬",
			"對話像頻道一樣佔主畫面，右邊 Bot 卡片 mod＋需要你。靈感來自 herdr chat 類 layout。",
			"聊天", []string{"#f0eaf8", "#7c5cbf", "#2fbf9b"},
			[]string{"側邊欄", "💬 對話", "Bot 卡片 mod", "需要你"},
			rowN(1, galSidebar(), blk("chat", 3),
				colN(1.5, galMod("agent-cards", 1.2), blk("inbox", 1))), nil, ""),
		galLayout("layout-mission", "gal-mission", "任務控制", "🛰️",
			"任務控制中心：辦公室＋用量儀表 mod＋成本與任務，綠色控制台感。靈感來自 herdr mission 類 layout。",
			"任務控制", []string{"#0d1f16", "#2fbf71", "#9be15d"},
			[]string{"側邊欄", "🏢 辦公室", "用量 mod", "成本/任務"},
			rowN(1, galSidebar(),
				colN(2.6, blk("office", 2), galMod("usage-dashboard", 1)),
				stackN(1.5, blk("cost", 1), blk("tasks", 1), blk("inbox", 1))), nil, ""),
		galLayout("layout-pasture", "gal-pasture", "牧場", "🐑",
			"辦公室變牧場：Bot 在草地上工作休息，下方首頁四區。靈感來自 herdr pasture 類 layout。",
			"辦公室", []string{"#e6f4d7", "#7fb069", "#f2c14e"},
			[]string{"側邊欄", "🐑 牧場辦公室", "首頁四區"},
			rowN(1, galSidebar(),
				colN(3, blk("office", 2.2), blk("home-zones", 1.4))),
			blk("cat-helper", 1), ""),
		galLayout("layout-retro98", "gal-retro98", "復古 98", "🪟",
			"懷舊視窗風：斜角邊框、青色桌面、時鐘 mod。靈感來自 herdr 98 類 layout。",
			"復古", []string{"#008080", "#c0c0c0", "#000080"},
			[]string{"側邊欄", "🪟 視窗內容", "時鐘 mod"},
			rowN(1, galSidebar(),
				colN(3, textBlk("🪟 HerdingCats 98", "版面是 JSON 檔案，改完存檔即時生效。", 0.5),
					blk("home-zones", 1.8), blk("office", 1.6)),
				stackN(1.4, galMod("clock-weather", 1), blk("inbox", 1), blk("artifacts", 1))),
			nil, "retro98"),
		galLayout("layout-starship", "gal-starship", "太空站", "🚀",
			"艦橋版面：辦公室主螢幕、會議紀錄 mod、需要你側欄。靈感來自 starship 主題辦公室。",
			"太空", []string{"#10131f", "#f2a03d", "#b39ddb"},
			[]string{"側邊欄", "🚀 艦橋辦公室", "會議紀錄 mod"},
			rowN(1, galSidebar(), blk("office", 3.2),
				colN(1.6, galMod("meeting-minutes", 1.2), blk("inbox", 1))), nil, ""),
		galLayout("layout-cyber-city", "gal-cyber-city", "賽博城市", "🌃",
			"霓虹城市：辦公室＋CI 儀表 mod＋任務，夜班值班感。靈感來自 cyberpunk city 類 layout。",
			"賽博", []string{"#0b0d10", "#00e5ff", "#ff2a6d"},
			[]string{"側邊欄", "🌃 霓虹辦公室", "CI mod", "任務"},
			rowN(1, galSidebar(),
				colN(2.8, blk("office", 2), blk("tasks", 1)),
				colN(1.5, galMod("ci-dashboard", 1.2), blk("inbox", 1))), nil, ""),
		galLayout("layout-cafe", "gal-cafe", "咖啡館", "☕",
			"貓咪咖啡館：辦公室＋筆記 mod＋對話，暖色慢步調。",
			"咖啡館", []string{"#f7ead9", "#b07d4f", "#7fb069"},
			[]string{"側邊欄", "☕ 咖啡館辦公室", "筆記 mod", "對話"},
			rowN(1, galSidebar(), blk("office", 3),
				colN(1.6, galMod("notes", 1), blk("chat", 1.4))), nil, ""),
		galLayout("layout-newspaper", "gal-newspaper", "報紙", "📰",
			"報紙編輯室：成果庫＋任務＋需要你，黑白資訊密度高。",
			"報紙", []string{"#f5f2ea", "#26221d", "#8a8378"},
			[]string{"側邊欄", "📰 成果庫", "任務", "需要你"},
			rowN(1, galSidebar(), blk("artifacts", 2.4),
				colN(1.6, blk("tasks", 1.2), blk("inbox", 1))), nil, ""),

		galLayout("layout-christmas", "gal-christmas", "聖誕節慶", "🎄",
			"聖誕辦公室主畫面＋需要你禮物盒＋任務，配「聖誕節風格」主題下雪爬牆聖誕老人。",
			"節慶", []string{"#12261c", "#e11d48", "#f59e0b"},
			[]string{"側邊欄🎅", "🎄 聖誕辦公室", "🎁 需要你", "任務"},
			rowN(1, galSidebar(), blk("office", 3.2),
				colN(1.6, blk("inbox", 1), blk("tasks", 1.2))),
			blk("cat-helper", 1), "christmas"),
		galLayout("layout-kpop-neon", "gal-kpop-neon", "K-pop Neon", "💜",
			"霓虹舞台版面：辦公室變舞台、Bot 卡片小卡排、需要你應援區，配「K-pop neon 風格」主題。",
			"舞台", []string{"#14081f", "#ff4ecd", "#22d3ee"},
			[]string{"側邊欄💜", "🎤 霓虹舞台", "🃏 Bot 小卡", "需要你"},
			rowN(1, galSidebar(), blk("office", 3.2),
				colN(1.6, galMod("agent-cards", 1.2), blk("inbox", 1))),
			blk("cat-helper", 1), "kpop"),
	}
}

const modJSCommon = `
var el=document.getElementById('app');
function esc(s){return String(s==null?'':s).replace(/[&<>"]/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]})}
function fail(e){el.innerHTML='<div class=err>⚠️ '+esc(e.message||e)+'</div>'}
function rows(list,fn){return list.length?list.map(fn).join(''):'<div class=empty>目前沒有資料</div>'}
`

func galModEntry(id, name, label, emoji, desc, cat string, colors []string, perms []string, height int, js string) GalleryEntry {
	return GalleryEntry{ID: id, Kind: "mod", Name: name, Label: label, Emoji: emoji,
		Description: desc, Category: cat, Colors: colors,
		Mod: &ModManifest{Name: name, Label: label, Emoji: emoji, Description: desc,
			Version: "1.0.0", Author: "HerdingCats 內建 Gallery", Permissions: perms, Height: height},
		ModJS: modJSCommon + js}
}

func galleryMods() []GalleryEntry {
	return []GalleryEntry{
		galModEntry("mod-agent-cards", "agent-cards", "Bot 卡片", "🃏",
			"側邊欄 Bot 變卡片：狀態點、信任等級，一眼看誰在忙誰需要你。靈感來自 agent cards 類 mod。",
			"Bot", []string{"#fff4e5", "#d96c2c"}, []string{"read:bots"}, 360, `
hc.call('bots').then(function(bots){
 el.innerHTML='<h3>🃏 Bot 卡片</h3>'+rows(bots,function(b){
  var dot=b.state==='busy'?'🟠 忙碌':(b.state==='needs-you'?'🔴 需要你':'🟢 閒置');
  return '<div class=row><span class=big>'+esc(b.emoji)+'</span><b>'+esc(b.name)+'</b><span class=mut>'+esc(b.role)+'</span><span class=tag>'+dot+'</span><span class=mut>'+esc(b.trust)+'</span></div>'});
}).catch(fail);`),
		galModEntry("mod-ci-dashboard", "ci-dashboard", "CI 儀表", "🚦",
			"最近任務的成功/失敗/進行中統計與清單，像 CI 儀表板。靈感來自 CI dash 類 mod。",
			"開發", []string{"#e8f7ee", "#2fbf71"}, []string{"read:tasks"}, 340, `
hc.call('tasks').then(function(tasks){
 var ok=0,bad=0,run=0;tasks.forEach(function(t){if(t.status==='Completed')ok++;else if(t.status==='Failed')bad++;else if(t.status==='Running'||t.status==='Queued')run++});
 el.innerHTML='<h3>🚦 CI 儀表</h3><div class=stats><span>✅ 成功 '+ok+'</span><span>❌ 失敗 '+bad+'</span><span>⚙️ 進行中 '+run+'</span></div>'+
 rows(tasks.slice(0,12),function(t){return '<div class=row><span class=tag>'+esc(t.status)+'</span><b>'+esc(t.bot)+'</b><span>'+esc(t.objective)+'</span></div>'});
}).catch(fail);`),
		galModEntry("mod-git-panel", "git-panel", "Git 面板", "🌿",
			"任務的分支與 worktree 一覽，看誰在哪條分支工作。靈感來自 Git panel 類 mod。",
			"開發", []string{"#eef4ff", "#3b82f6"}, []string{"read:tasks"}, 320, `
hc.call('tasks').then(function(tasks){
 var withBranch=tasks.filter(function(t){return t.branch});
 el.innerHTML='<h3>🌿 Git 面板</h3>'+rows(withBranch,function(t){
  return '<div class=row><b>'+esc(t.bot)+'</b><code>'+esc(t.branch)+'</code>'+(t.worktree?'<span class=tag>worktree</span>':'')+'<span class=mut>'+esc(t.status)+'</span></div>'})+
 (withBranch.length?'':'<div class=hint>還沒有帶分支的任務；用 worktree 跑任務就會出現在這裡。</div>');
}).catch(fail);`),
		galModEntry("mod-image-viewer", "image-viewer", "圖片檢視", "🖼️",
			"選一張本機圖片在面板裡預覽（不離開沙箱、不上傳）。靈感來自 image viewer 類 mod。",
			"工具", []string{"#f3eafd", "#7c5cbf"}, []string{}, 340, `
el.innerHTML='<h3>🖼️ 圖片檢視</h3><input type=file accept="image/*" id=f><div id=view class=empty>選一張圖片預覽，檔案只在這個沙箱裡，不會上傳。</div>';
document.getElementById('f').onchange=function(e){var file=e.target.files[0];if(!file)return;
 var r=new FileReader();r.onload=function(){document.getElementById('view').innerHTML='<img src="'+r.result+'" style="max-width:100%;border-radius:10px">'};r.readAsDataURL(file)};`),
		galModEntry("mod-spec-board", "spec-board", "規格看板", "📐",
			"成果庫裡的規格/API 文件清單，點標題派 Bot 繼續完善。靈感來自 spec board 類 mod。",
			"開發", []string{"#fff8e5", "#f2a03d"}, []string{"read:artifacts", "action:chat"}, 340, `
hc.call('artifacts').then(function(arts){
 var specs=arts.filter(function(a){return a.kind==='api-spec'||a.kind==='markdown'});
 el.innerHTML='<h3>📐 規格看板</h3>'+rows(specs,function(a){
  return '<div class=row><b>'+esc(a.title)+'</b><span class=tag>'+esc(a.kind)+' v'+a.version+'</span><button data-t="'+esc(a.title)+'">派 Bot 完善</button></div>'});
 Array.prototype.forEach.call(el.querySelectorAll('button'),function(b){b.onclick=function(){
  hc.call('chat',{bot:'architect',text:'請檢視並完善規格「'+b.getAttribute('data-t')+'」，補齊缺漏與驗收條件。'}).then(function(r){b.textContent='✅ 已派工'}).catch(fail)}});
}).catch(fail);`),
		galModEntry("mod-usage-dashboard", "usage-dashboard", "用量儀表", "📊",
			"成本中心用量摘要：本週額度與各 Bot 花費。靈感來自 usage 類 mod。",
			"用量", []string{"#e8f7ee", "#2fbf9b"}, []string{"read:cost"}, 340, `
hc.call('cost').then(function(rep){
 var rowsHtml=(rep.by_bot||[]).map(function(r){
  return '<div class=row><b>'+esc(r.key)+'</b><span>'+(r.total_tokens||0)+' tokens</span></div>'}).join('');
 el.innerHTML='<h3>📊 用量儀表</h3><div class=stats><span>本週 '+(rep.total_tokens||0)+' tokens</span>'+(rep.quota_tokens?'<span>額度 '+rep.quota_tokens+'</span><span>用了 '+Math.round(rep.used_pct||0)+'%</span>':'')+'</div>'+(rowsHtml||'<div class=empty>還沒有用量資料（查不到就不編數字）</div>')+
 '<div class=hint>完整報表在「💰 成本中心」。</div>';
}).catch(fail);`),
		galModEntry("mod-skill-share", "skill-share", "技能分享", "🎓",
			"技能清單與使用次數，方便挑技能分享給同事。靈感來自 skillshare 類 mod。",
			"技能", []string{"#f0f7e8", "#7fb069"}, []string{"read:skills"}, 320, `
hc.call('skills').then(function(skills){
 el.innerHTML='<h3>🎓 技能分享</h3>'+rows(skills,function(s){
  return '<div class=row><b>'+esc(s.name)+'</b><span class=tag>v'+s.version+'</span><span class=mut>用過 '+s.runs+' 次</span></div>'})+
 '<div class=hint>分享技能：在技能工坊點分享，或 herdingcats skill share。</div>';
}).catch(fail);`),
		galModEntry("mod-meeting-minutes", "meeting-minutes", "會議紀錄", "🗣️",
			"最近 Bot 會議與決策摘要，一鍵再開一場。靈感來自 recap 類 mod。",
			"會議", []string{"#eef4ff", "#5b8def"}, []string{"read:meetings", "action:meeting"}, 360, `
function load(){hc.call('meetings').then(function(ms){
 el.innerHTML='<h3>🗣️ 會議紀錄</h3>'+rows(ms,function(m){
  return '<div class=item><b>'+esc(m.topic)+'</b><span class=tag>'+esc(m.status)+'</span>'+(m.decision?'<div class=mut>決策：'+esc(m.decision)+'</div>':'')+'</div>'})+
 '<div class=row><input id=topic placeholder="新會議議題" style="flex:1"><button id=start>開始會議</button></div>';
 document.getElementById('start').onclick=function(){var t=document.getElementById('topic').value.trim();if(!t)return;
  hc.call('meeting',{topic:t}).then(load).catch(fail)};
}).catch(fail)}
load();`),
		galModEntry("mod-clock-weather", "clock-weather", "時鐘", "🕐",
			"大時鐘＋日期。離線環境沒有天氣資料，誠實只顯示時鐘，不編天氣。",
			"工具", []string{"#f5f2ea", "#8a8378"}, []string{}, 240, `
function tick(){var d=new Date();
 el.innerHTML='<div style="text-align:center;padding:18px"><div style="font-size:44px;font-weight:800">'+
 d.toLocaleTimeString('zh-TW',{hour12:false})+'</div><div class=mut>'+
 d.toLocaleDateString('zh-TW',{weekday:'long',year:'numeric',month:'long',day:'numeric'})+
 '</div><div class=hint>離線環境無天氣資料，不編造 🌤️</div></div>'}
tick();setInterval(tick,1000);`),
		galModEntry("mod-notes", "notes", "筆記", "📝",
			"沙箱小筆記本，存在 mod 自己的 storage，重新整理還在。",
			"工具", []string{"#fff8e5", "#f2c14e"}, []string{"storage"}, 340, `
hc.call('storage.get',{key:'note'}).then(function(r){
 el.innerHTML='<h3>📝 筆記</h3><textarea id=note rows=8 style="width:100%" placeholder="隨手記，自動存進 mod storage">'+esc(r.value||'')+'</textarea><div class=hint id=st>已載入</div>';
 var ta=document.getElementById('note'),timer=null;
 ta.oninput=function(){clearTimeout(timer);timer=setTimeout(function(){
  hc.call('storage.set',{key:'note',value:ta.value}).then(function(){document.getElementById('st').textContent='✅ 已存 '+new Date().toLocaleTimeString('zh-TW')}).catch(fail)},400)};
}).catch(fail);`),
		galModEntry("mod-clock", "clock", "時鐘（類比/時區）", "🕐",
			"類比＋數位時鐘，可選時區，偏好存在 mod storage。離線可用。",
			"工具", []string{"#f5f2ea", "#d96c2c"}, []string{"storage"}, 300, `
el.innerHTML='<h3>🕐 時鐘</h3><div style="display:flex;gap:16px;align-items:center;flex-wrap:wrap">'+
 '<canvas id=cv width=150 height=150></canvas><div><div id=dig style="font-size:34px;font-weight:800"></div>'+
 '<div class=mut id=date></div><label class=mut>時區 <select id=tz>'+
 '<option value="">本機</option><option>Asia/Taipei</option><option>Asia/Tokyo</option><option>UTC</option>'+
 '<option>America/New_York</option><option>Europe/London</option></select></label></div></div>';
var tz='';
hc.call('storage.get',{key:'tz'}).then(function(r){tz=r.value||'';document.getElementById('tz').value=tz}).catch(function(){});
document.getElementById('tz').onchange=function(e){tz=e.target.value;hc.call('storage.set',{key:'tz',value:tz}).catch(fail)};
function tick(){var now=new Date();
 var parts=new Intl.DateTimeFormat('en-GB',{hour:'2-digit',minute:'2-digit',second:'2-digit',hour12:false,timeZone:tz||undefined}).formatToParts(now);
 var g={};parts.forEach(function(x){g[x.type]=parseInt(x.value,10)});
 document.getElementById('dig').textContent=now.toLocaleTimeString('zh-TW',{hour12:false,timeZone:tz||undefined});
 document.getElementById('date').textContent=now.toLocaleDateString('zh-TW',{weekday:'long',year:'numeric',month:'long',day:'numeric',timeZone:tz||undefined});
 var cv=document.getElementById('cv'),c=cv.getContext('2d');c.clearRect(0,0,150,150);
 c.beginPath();c.arc(75,75,68,0,7);c.fillStyle='#fffaf1';c.fill();c.lineWidth=4;c.strokeStyle='#d96c2c';c.stroke();
 for(var i=0;i<12;i++){var a=i*Math.PI/6;c.beginPath();
  c.moveTo(75+Math.sin(a)*58,75-Math.cos(a)*58);c.lineTo(75+Math.sin(a)*64,75-Math.cos(a)*64);
  c.lineWidth=3;c.strokeStyle='#7c7468';c.stroke()}
 function hand(a,len,w,col){c.beginPath();c.moveTo(75,75);c.lineTo(75+Math.sin(a)*len,75-Math.cos(a)*len);
  c.lineWidth=w;c.lineCap='round';c.strokeStyle=col;c.stroke()}
 hand(((g.hour%12)+g.minute/60)*Math.PI/6,38,6,'#26221d');
 hand((g.minute+g.second/60)*Math.PI/30,54,4,'#26221d');
 hand(g.second*Math.PI/30,60,2,'#d9534f');
 c.beginPath();c.arc(75,75,5,0,7);c.fillStyle='#d96c2c';c.fill();
}
tick();setInterval(tick,1000);`),
		galModEntry("mod-cpu-ram", "cpu-ram", "CPU / RAM", "💻",
			"即時 CPU 與記憶體使用率（本機系統計數器），每 2 秒更新。",
			"系統", []string{"#e8f7ee", "#2d9d78"}, []string{"read:system"}, 280, `
function bar(label,pct,detail){var p=pct==null?null:Math.max(0,Math.min(100,pct));
 return '<div class=row><b style="width:52px">'+label+'</b><div style="flex:1;background:#eee;border-radius:99px;height:16px;overflow:hidden">'+
 (p==null?'':'<div style="height:100%;width:'+p+'%;background:'+(p>85?'#d9534f':(p>65?'#e0a32e':'#2d9d78'))+'"></div>')+
 '</div><span>'+(p==null?'拿不到':p.toFixed(0)+'%')+'</span></div><div class=mut>'+esc(detail||'')+'</div>'}
function load(){hc.call('system').then(function(s){
 el.innerHTML='<h3>💻 CPU / RAM</h3>'+
 bar('CPU',s.cpu_pct,(s.cpus||'?')+' 核心 · goroutine '+(s.goroutines||'?'))+
 bar('RAM',s.mem_used_pct,s.mem_total_mb?('已用 '+Math.round(s.mem_used_mb)+' / '+Math.round(s.mem_total_mb)+' MB'):'此平台拿不到系統記憶體')+
 '<div class=hint>來源：'+esc(s.source||'')+' · HerdingCats 本身 heap '+Math.round(s.go_heap_mb||0)+' MB</div>';
}).catch(fail)}
load();setInterval(load,2000);`),
		galModEntry("mod-pomodoro", "pomodoro", "番茄鐘", "🍅",
			"專注 25 分鐘＋休息 5 分鐘（可調），完成有提示音，今日完成數存在 mod storage。",
			"工具", []string{"#fdecec", "#d9534f"}, []string{"storage"}, 320, `
var workMin=25,restMin=5,remain=25*60,running=false,phase='work',timer=null,today=0,todayKey='';
function todayStr(){return new Date().toISOString().slice(0,10)}
function fmt(s){return String(Math.floor(s/60)).padStart(2,'0')+':'+String(s%60).padStart(2,'0')}
function beep(){try{var ctx=new (window.AudioContext||window.webkitAudioContext)();
 [880,1174,1568].forEach(function(f,i){var o=ctx.createOscillator(),g=ctx.createGain();
 o.frequency.value=f;o.connect(g);g.connect(ctx.destination);
 g.gain.setValueAtTime(.18,ctx.currentTime+i*.18);o.start(ctx.currentTime+i*.18);o.stop(ctx.currentTime+i*.18+.16)})}catch(e){}}
function draw(){el.innerHTML='<h3>🍅 番茄鐘</h3><div style="text-align:center">'+
 '<div style="font-size:54px;font-weight:800">'+fmt(remain)+'</div>'+
 '<div class=mut>'+(phase==='work'?'🍅 專注中':'☕ 休息中')+' · 今日完成 '+today+' 顆</div>'+
 '<div class=row style="justify-content:center"><button id=toggle>'+(running?'⏸️ 暫停':'▶️ 開始')+'</button>'+
 '<button id=reset>↩️ 重置</button></div>'+
 '<div class=row style="justify-content:center"><label>專注 <input id=work type=number min=1 max=120 value='+workMin+' style="width:64px"> 分</label>'+
 '<label>休息 <input id=rest type=number min=1 max=60 value='+restMin+' style="width:64px"> 分</label></div></div>';
 document.getElementById('toggle').onclick=function(){running=!running;
  if(running){timer=setInterval(step,1000)}else{clearInterval(timer)}draw()};
 document.getElementById('reset').onclick=function(){running=false;clearInterval(timer);phase='work';remain=workMin*60;draw()};
 document.getElementById('work').onchange=function(e){workMin=Math.max(1,Math.min(120,parseInt(e.target.value,10)||25));
  if(phase==='work'&&!running)remain=workMin*60;savePrefs();draw()};
 document.getElementById('rest').onchange=function(e){restMin=Math.max(1,Math.min(60,parseInt(e.target.value,10)||5));savePrefs();draw()};
}
function savePrefs(){hc.call('storage.set',{key:'prefs',value:JSON.stringify({work:workMin,rest:restMin})}).catch(function(){})}
function step(){remain--;
 if(remain<=0){beep();
  if(phase==='work'){today++;phase='rest';remain=restMin*60;
   hc.call('storage.set',{key:'today',value:JSON.stringify({date:todayStr(),count:today})}).catch(function(){});
  }else{phase='work';remain=workMin*60}
 }
 draw()}
hc.call('storage.get',{key:'prefs'}).then(function(r){try{var p=JSON.parse(r.value||'{}');
 workMin=p.work||25;restMin=p.rest||5;remain=workMin*60}catch(e){}draw()}).catch(draw);
hc.call('storage.get',{key:'today'}).then(function(r){try{var t=JSON.parse(r.value||'{}');
 if(t.date===todayStr())today=t.count||0}catch(e){}draw()}).catch(function(){});
draw();`),
		galModEntry("mod-litellm-usage", "litellm-usage", "LiteLLM Token 用量", "💰",
			"從公司 LiteLLM 拿本週用量，對照週預算（預設 US$500/人/週，可在成本中心改），接近上限警示。金鑰只在 server 端。",
			"用量", []string{"#fff8e5", "#b45309"}, []string{"read:litellm"}, 420, `
function usd(v){return v==null?'拿不到':'US$'+Number(v).toFixed(2)}
function load(force){hc.call('litellm.usage',{force:!!force}).then(function(r){
 var pct=r.used_pct==null?null:Math.max(0,Math.min(100,r.used_pct));
 var warn=r.over_limit?'<div class=err>🚨 已超過週預算！</div>':(r.near_limit?'<div style="color:#b45309;font-weight:700">⚠️ 已用超過 80%，接近週預算上限</div>':'');
 var models=(r.by_model||[]).map(function(m){
  return '<div class=row><b>'+esc(m.model)+'</b><span>'+usd(m.spend_usd)+'</span><span class=mut>'+Math.round(m.tokens||0)+' tokens · '+m.calls+' 次</span></div>'}).join('');
 var bots=(r.by_bot_local||[]).map(function(b){
  return '<div class=row><b>'+esc(b.bot)+'</b><span class=mut>'+b.tokens+' tokens（本機統計）</span></div>'}).join('');
 el.innerHTML='<h3>💰 LiteLLM Token 用量</h3>'+warn+
 '<div class=stats><span>已用 '+usd(r.used_usd)+'</span><span>預算 '+usd(r.budget_usd)+'/週</span>'+
 '<span>剩餘 '+usd(r.remaining_usd)+'</span></div>'+
 (pct==null?'<div class=empty>用量拿不到（見下方錯誤），不編數字。</div>':
  '<div style="background:#f0e9dc;border-radius:99px;height:18px;overflow:hidden"><div style="height:100%;width:'+pct+'%;background:'+(pct>90?'#d9534f':(pct>80?'#e0a32e':'#2d9d78'))+'"></div></div><div class=mut>用了 '+pct.toFixed(1)+'%</div>')+
 '<div class=mut>'+esc(r.scope||'')+' · 週起始 '+esc(r.week_start||'')+'</div>'+
 (models?'<h4>依模型</h4>'+models:'')+(bots?'<h4>依 Bot（本機）</h4>'+bots:'')+
 ((r.errors||[]).length?'<div class=err>'+r.errors.map(esc).join('<br>')+'</div>':'')+
 '<div class=row><button id=refresh>🔄 重新抓取</button><span class=hint>'+esc(r.note||'')+'</span></div>';
 document.getElementById('refresh').onclick=function(){load(true)};
}).catch(fail)}
load(false);setInterval(function(){load(false)},60000);`),
	}
}

func galTheme(id, name, label, emoji, desc string, t Theme) GalleryEntry {
	t.Name = label
	t.Prompt = "使用 " + label + " 主題"
	return GalleryEntry{ID: id, Kind: "theme", Name: name, Label: label, Emoji: emoji,
		Description: desc, Category: "主題",
		Colors: paletteSwatches(t), Theme: &t}
}

func themeBase(mode, bg, sidebar, surface, surface2, ink, muted, accent, line, variant string) Theme {
	return Theme{Mode: mode, Bg: bg, Sidebar: sidebar, Surface: surface, Surface2: surface2,
		Ink: ink, Muted: muted, Accent: accent, AccentInk: "#ffffff", Line: line,
		Radius: 14, FontScale: 1, Density: "comfort", SidebarWidth: 264,
		Layout: "card", AvatarScale: 1, Anim: "subtle", Font: "sans",
		Scene: "classic", SceneVariant: variant, SceneTime: "auto"}
}

func galleryThemes() []GalleryEntry {
	dark := func(bg, sidebar, surface, surface2, ink, muted, accent, line string) Theme {
		return themeBase("dark", bg, sidebar, surface, surface2, ink, muted, accent, line, "office")
	}
	light := func(bg, sidebar, surface, surface2, ink, muted, accent, line string) Theme {
		return themeBase("light", bg, sidebar, surface, surface2, ink, muted, accent, line, "office")
	}
	return []GalleryEntry{
		galTheme("theme-catppuccin", "catppuccin", "Catppuccin", "🐱", "柔和深色粉彩，長時間看不累（原創近似配色）。",
			dark("#1e1e2e", "#181825", "#313244", "#45475a", "#cdd6f4", "#a6adc8", "#cba6f7", "#45475a")),
		galTheme("theme-catppuccin-light", "catppuccin-light", "Catppuccin Latte", "🥛", "Catppuccin 淺色版，奶油粉彩。",
			light("#eff1f5", "#e6e9ef", "#ffffff", "#dce0e8", "#4c4f69", "#6c6f85", "#8839ef", "#ccd0da")),
		galTheme("theme-tokyo-night", "tokyo-night", "Tokyo Night", "🌃", "深藍夜色＋霓虹點綴（原創近似配色）。",
			dark("#1a1b26", "#16161e", "#24283b", "#2f354d", "#c0caf5", "#9aa5ce", "#7aa2f7", "#2f354d")),
		galTheme("theme-tokyo-night-light", "tokyo-night-light", "Tokyo Night Day", "🌤️", "Tokyo Night 淺色版，清爽藍灰。",
			light("#e1e2e7", "#d5d6db", "#f2f3f7", "#d5d6db", "#3760bf", "#6172b0", "#2e7de9", "#c4c8da")),
		galTheme("theme-gruvbox", "gruvbox", "Gruvbox", "🪵", "暖棕復古終端風（原創近似配色）。",
			dark("#282828", "#1d2021", "#3c3836", "#504945", "#ebdbb2", "#a89984", "#fe8019", "#504945")),
		galTheme("theme-gruvbox-light", "gruvbox-light", "Gruvbox Light", "📜", "Gruvbox 淺色版，羊皮紙暖色。",
			light("#fbf1c7", "#f2e5bc", "#fff8dc", "#ebdbb2", "#3c3836", "#7c6f64", "#d65d0e", "#d5c4a1")),
		galTheme("theme-solarized", "solarized", "Solarized Dark", "☀️", "經典 Solarized 深色，低對比護眼（原創近似配色）。",
			dark("#002b36", "#073642", "#073642", "#0a4a5a", "#93a1a1", "#839496", "#268bd2", "#0a4a5a")),
		galTheme("theme-solarized-light", "solarized-light", "Solarized Light", "🌞", "Solarized 淺色版，米白底。",
			light("#fdf6e3", "#eee8d5", "#fffdf5", "#eee8d5", "#586e75", "#93a1a1", "#268bd2", "#e0d8c0")),
		galTheme("theme-kanagawa", "kanagawa", "Kanagawa", "🌊", "浮世繪深藍與暖金（原創近似配色）。",
			dark("#1f1f28", "#16161d", "#2a2a37", "#363646", "#dcd7ba", "#c8c093", "#7e9cd8", "#363646")),
		galTheme("theme-kanagawa-light", "kanagawa-light", "Kanagawa Lotus", "🪷", "Kanagawa 淺色版，蓮花米色。",
			light("#f2ecbc", "#e7dba0", "#fffbe8", "#e7dba0", "#545464", "#8a8980", "#4d699b", "#dcd5ac")),
		galTheme("theme-rose-pine", "rose-pine", "Rosé Pine", "🌹", "玫瑰松深色，柔霧粉紫（原創近似配色）。",
			dark("#191724", "#1f1d2e", "#26233a", "#2a283e", "#e0def4", "#908caa", "#ebbcba", "#2a283e")),
		galTheme("theme-rose-pine-light", "rose-pine-light", "Rosé Pine Dawn", "🌅", "Rosé Pine 淺色版，晨光粉。",
			light("#faf4ed", "#f2e9e1", "#fffaf3", "#f2e9e1", "#575279", "#797593", "#b4637a", "#e4dfde")),
		galTheme("theme-vesper", "vesper", "Vesper", "🕯️", "極簡黑灰＋一點橘（原創近似配色）。",
			dark("#101010", "#0a0a0a", "#1c1c1c", "#262626", "#ffffff", "#a0a0a0", "#ffc799", "#2a2a2a")),
		galTheme("theme-vesper-light", "vesper-light", "Vesper Light", "🤍", "Vesper 淺色版，極簡白灰。",
			light("#f5f5f5", "#ececec", "#ffffff", "#ececec", "#1a1a1a", "#6b6b6b", "#d96c2c", "#dddddd")),
	}
}

// galleryCatalog is the whole bundled offline catalog.
func gallerySpaces() []GalleryEntry {
	out := []GalleryEntry{}
	for _, t := range spaceTemplates() {
		m := SpaceManifest{ID: t.ID, Name: t.Label, Label: t.Label, Emoji: t.Emoji,
			Description: t.Desc, Template: t.ID,
			Permissions: []string{"action:chat", "read:tasks"}, Tables: t.Tables}
		out = append(out, GalleryEntry{ID: "space-" + t.ID, Kind: "space", Name: t.ID,
			Label: t.Label, Emoji: t.Emoji, Description: t.Desc + "（Bot 空間：資料持久化，人和 Bot 都能更新）",
			Category: "空間", Colors: []string{"#f3e5cf", "#d96c2c", "#7fb069"},
			Sketch: []string{t.Emoji + " " + t.Label, "自己的資料表", "Bot 可更新"},
			Space:  &m, SpaceHTML: t.HTML, SpaceSeed: t.Seed})
	}
	return out
}

func galleryCatalog() []GalleryEntry {
	out := []GalleryEntry{}
	out = append(out, galleryLayouts()...)
	out = append(out, galleryMods()...)
	out = append(out, galleryThemes()...)
	out = append(out, gallerySpaces()...)
	for _, preset := range themePresets() {
		if preset.ID == "christmas" || preset.ID == "kpop-neon" {
			t := preset.Theme
			out = append(out, GalleryEntry{ID: "theme-" + preset.ID, Kind: "theme",
				Name: preset.ID, Label: preset.Name, Emoji: preset.Emoji,
				Description: preset.Desc + "（prompt：「" + preset.Prompt + "」）",
				Category:    "主題", Colors: paletteSwatches(t), Theme: &t})
		}
	}
	return out
}

func galleryEntryByID(id string) (GalleryEntry, bool) {
	for _, e := range galleryCatalog() {
		if e.ID == id {
			return e, true
		}
	}
	return GalleryEntry{}, false
}

func (a *app) galleryInstalled(e GalleryEntry) bool {
	if a.store.State.GalleryInstalled != nil {
		if _, ok := a.store.State.GalleryInstalled[e.Kind+":"+e.Name]; ok {
			return true
		}
	}
	switch e.Kind {
	case "layout":
		_, err := os.Stat(filepath.Join(layoutsDir(a.store.Home), e.Name+".json"))
		return err == nil
	case "mod":
		_, err := os.Stat(filepath.Join(modsDir(a.store.Home), e.Name, "mod.json"))
		return err == nil
	case "space":
		_, err := os.Stat(filepath.Join(spacesDir(a.store.Home), e.Name, "space.json"))
		return err == nil
	case "theme":
		for _, t := range a.store.State.SavedThemes {
			if t.Name == e.Label {
				return true
			}
		}
	}
	return false
}

func (a *app) galleryEntryView(e GalleryEntry) map[string]any {
	v := map[string]any{
		"id": e.ID, "kind": e.Kind, "name": e.Name, "label": e.Label,
		"emoji": e.Emoji, "description": e.Description, "category": e.Category,
		"colors": e.Colors, "sketch": e.Sketch,
		"installed": a.galleryInstalled(e), "offline": true,
		"source": gallerySourceOf(a.store.State.GalleryInstalled, e.Kind, e.Name),
	}
	if e.Mod != nil {
		v["permissions"] = e.Mod.Permissions
		labels := []map[string]any{}
		for _, p := range e.Mod.Permissions {
			labels = append(labels, map[string]any{"id": p, "label": modPermissions[p]})
		}
		v["permission_labels"] = labels
	}
	if e.Space != nil {
		v["permissions"] = e.Space.Permissions
		labels := []map[string]any{}
		for _, p := range e.Space.Permissions {
			labels = append(labels, map[string]any{"id": p, "label": spacePermissions[p]})
		}
		v["permission_labels"] = labels
	}
	if e.Theme != nil {
		v["mode"] = e.Theme.Mode
	}
	return v
}

// installGalleryEntry installs one bundled entry with zero network.
// Caller holds a.mu.
func (a *app) installGalleryEntry(e GalleryEntry) (string, []string) {
	switch e.Kind {
	case "layout":
		l := normalizeLayout(*e.Layout)
		if problems := validateLayout(l); len(problems) > 0 {
			return "", problems
		}
		a.ensureLayoutFiles()
		raw, _ := json.MarshalIndent(l, "", "  ")
		if err := os.WriteFile(filepath.Join(layoutsDir(a.store.Home), e.Name+".json"), append(raw, '\n'), 0o644); err != nil {
			return "", []string{err.Error()}
		}
		a.markGalleryInstalled(e, "gallery")
		payload, problems := a.switchLayoutLocked(e.Name)
		_ = payload
		if problems != nil {
			return "", problems
		}
		return "🧩 已安裝並套用版面「" + e.Label + "」（離線內建，不用連外網）", nil
	case "mod":
		if problems := a.installModFiles(*e.Mod, e.ModJS, "gallery"); problems != nil {
			return "", problems
		}
		return "🧩 已安裝並啟用 mod「" + e.Label + "」，在 Gallery 下方 mod 架或 layout 的 mod:" + e.Name + " 區塊看它", nil
	case "theme":
		t := normalizeTheme(*e.Theme)
		found := false
		for _, s := range a.store.State.SavedThemes {
			if s.Name == t.Name {
				found = true
			}
		}
		if !found {
			saved := t
			a.store.State.SavedThemes = append(a.store.State.SavedThemes, &saved)
		}
		a.markGalleryInstalled(e, "gallery")
		a.applyThemeLocked(t)
		return "🎨 已安裝並套用主題「" + e.Label + "」", nil
	case "space":
		m := *e.Space
		m.ID = uniqueSpaceID(a.store.Home, e.Name)
		data := emptySpaceData(m)
		for table, rows := range e.SpaceSeed {
			data.Tables[table] = rows
		}
		installed, problems := a.installSpace(m, e.SpaceHTML, &data, "gallery")
		if problems != nil {
			return "", problems
		}
		a.markGalleryInstalled(e, "gallery")
		return "🪟 已安裝空間「" + installed.Label + "」[" + installed.ID + "]，在左側邊欄「空間」打開（離線內建）", nil
	}
	return "", []string{"不認識的 gallery 種類：" + e.Kind}
}

func (a *app) markGalleryInstalled(e GalleryEntry, source string) {
	if a.store.State.GalleryInstalled == nil {
		a.store.State.GalleryInstalled = map[string]string{}
	}
	a.store.State.GalleryInstalled[e.Kind+":"+e.Name] = source
	a.store.Save()
	a.store.Audit("gallery.install", e.ID)
}

// uninstallGalleryEntry removes an installed entry. Caller holds a.mu.
func (a *app) uninstallGalleryEntry(e GalleryEntry) (string, error) {
	switch e.Kind {
	case "layout":
		if a.store.State.ActiveLayout == e.Name {
			a.store.State.ActiveLayout = "classic"
		}
		os.Remove(filepath.Join(layoutsDir(a.store.Home), e.Name+".json"))
	case "mod":
		if err := a.removeModLocked(e.Name); err != nil {
			return "", err
		}
		return "🗑️ 已移除 mod「" + e.Label + "」", nil
	case "space":
		// Remove every space created from this template entry.
		entries, _ := os.ReadDir(spacesDir(a.store.Home))
		for _, en := range entries {
			if m, _, _, probs := loadSpace(a.store.Home, en.Name()); len(probs) == 0 && m.Template == e.Name {
				os.RemoveAll(filepath.Join(spacesDir(a.store.Home), en.Name()))
			}
		}
	case "theme":
		kept := []*Theme{}
		for _, s := range a.store.State.SavedThemes {
			if s.Name != e.Label {
				kept = append(kept, s)
			}
		}
		a.store.State.SavedThemes = kept
		if a.currentTheme().Name == e.Label {
			a.applyThemeLocked(classicTheme())
		}
	}
	delete(a.store.State.GalleryInstalled, e.Kind+":"+e.Name)
	if err := a.store.Save(); err != nil {
		return "", err
	}
	a.store.Audit("gallery.uninstall", e.ID)
	return "🗑️ 已移除「" + e.Label + "」", nil
}

// ---- Pack export/import (private GitLab/Azure sharing) ----

// packFile is the herdingcats-pack JSON: one mod/layout/theme, committable
// to a private repo and importable by URL, local path, or paste.
type packFile struct {
	Format    string            `json:"format"` // herdingcats-pack
	Kind      string            `json:"kind"`   // mod|layout|theme|space
	Name      string            `json:"name"`
	Manifest  *ModManifest      `json:"manifest,omitempty"`
	Files     map[string]string `json:"files,omitempty"` // mod: main.js, space: index.html
	Layout    *LayoutFile       `json:"layout,omitempty"`
	Theme     *Theme            `json:"theme,omitempty"`
	Space     *SpaceManifest    `json:"space,omitempty"`
	SpaceData *SpaceData        `json:"space_data,omitempty"` // only when exporter opted in
}

// packSecretError: export scan found likely secrets; caller may
// re-run with explicit confirmation after showing the findings
// (kinds/counts only, never the values).
type packSecretError struct{ Redactions []Redaction }

func (e *packSecretError) Error() string {
	parts := []string{}
	for _, r := range e.Redactions {
		parts = append(parts, fmt.Sprintf("%s（%s）×%d", r.Kind, r.Detail, r.Count))
	}
	return "pack 匯出掃描發現疑似機密，已擋下：" + strings.Join(parts, "；") +
		"。清理後再匯出，或確認可分享後加 --yes / confirm"
}

// scanPackForSecrets runs the share-pack secret scanner over the
// whole pack JSON (mod JS, space HTML, layout/theme text, data).
func scanPackForSecrets(p packFile) []Redaction {
	raw, err := json.Marshal(p)
	if err != nil {
		return nil
	}
	s := newSanitizer(nil)
	s.clean("pack", string(raw))
	return s.list()
}

func (a *app) exportPack(kind, name string) (packFile, error) {
	return a.exportPackOpts(kind, name, false)
}

func (a *app) exportPackOpts(kind, name string, confirm bool) (packFile, error) {
	// Name becomes a filesystem path (mod/layout) or lookup key: it must
	// be a plain identifier, never a traversal payload. Theme names are
	// display names, so they only need to be non-empty/plain text.
	switch kind {
	case "space":
		if !layoutNameRe.MatchString(name) {
			return packFile{}, fmt.Errorf("名稱 %q 不合法", name)
		}
		return a.exportSpacePackOpts(name, false, confirm)
	case "mod", "layout":
		if !layoutNameRe.MatchString(name) {
			return packFile{}, fmt.Errorf("名稱 %q 不合法：只能小寫英數開頭，含 - _，最長 41 字", name)
		}
	case "theme":
		if strings.TrimSpace(name) == "" || plainTextProblem("name", name) != "" ||
			strings.ContainsAny(name, "/\\") {
			return packFile{}, fmt.Errorf("主題名稱 %q 不合法", name)
		}
	}
	switch kind {
	case "mod":
		modDir, cerr := containedJoin(modsDir(a.store.Home), name)
		if cerr != nil {
			return packFile{}, cerr
		}
		m, js, problems, _ := checkMod(modDir)
		if len(problems) > 0 {
			return packFile{}, fmt.Errorf("mod %s 有問題，修好再匯出：%s", name, strings.Join(problems, "；"))
		}
		p := packFile{Format: "herdingcats-pack", Kind: "mod", Name: name,
			Manifest: &m, Files: map[string]string{"main.js": js}}
		if findings := scanPackForSecrets(p); len(findings) > 0 && !confirm {
			return packFile{}, &packSecretError{findings}
		}
		return p, nil
	case "layout":
		layoutPath, cerr := containedJoin(layoutsDir(a.store.Home), name+".json")
		if cerr != nil {
			return packFile{}, cerr
		}
		raw, err := os.ReadFile(layoutPath)
		if err != nil {
			return packFile{}, fmt.Errorf("找不到版面 %s", name)
		}
		l, problems := parseLayoutBytes(raw)
		if len(problems) > 0 {
			return packFile{}, fmt.Errorf("版面 %s 有問題：%s", name, strings.Join(problems, "；"))
		}
		p := packFile{Format: "herdingcats-pack", Kind: "layout", Name: name, Layout: &l}
		if findings := scanPackForSecrets(p); len(findings) > 0 && !confirm {
			return packFile{}, &packSecretError{findings}
		}
		return p, nil
	case "theme":
		for _, t := range a.store.State.SavedThemes {
			if t.Name == name {
				p := packFile{Format: "herdingcats-pack", Kind: "theme", Name: name, Theme: t}
				if findings := scanPackForSecrets(p); len(findings) > 0 && !confirm {
					return packFile{}, &packSecretError{findings}
				}
				return p, nil
			}
		}
		if a.currentTheme().Name == name {
			t := a.currentTheme()
			p := packFile{Format: "herdingcats-pack", Kind: "theme", Name: name, Theme: &t}
			if findings := scanPackForSecrets(p); len(findings) > 0 && !confirm {
				return packFile{}, &packSecretError{findings}
			}
			return p, nil
		}
		return packFile{}, fmt.Errorf("找不到主題 %s（先存主題再匯出）", name)
	}
	return packFile{}, fmt.Errorf("kind 只能 mod/layout/theme/space")
}

// auditPack returns problems (blocking) and warnings (confirm-first).
func auditPack(p packFile) ([]string, []string) {
	var problems, warnings []string
	if p.Format != "herdingcats-pack" {
		problems = append(problems, "format 不是 herdingcats-pack")
	}
	switch p.Kind {
	case "mod":
		if p.Manifest == nil {
			problems = append(problems, "mod pack 缺少 manifest")
			break
		}
		problems = append(problems, validateModManifest(*p.Manifest)...)
		js := p.Files["main.js"]
		if strings.TrimSpace(js) == "" {
			problems = append(problems, "mod pack 缺少 files[\"main.js\"]")
		}
		warnings = append(warnings, auditModJS(js)...)
		warnings = append(warnings, modPermissionWarnings(p.Manifest.Permissions)...)
	case "layout":
		if p.Layout == nil {
			problems = append(problems, "layout pack 缺少 layout")
			break
		}
		problems = append(problems, validateLayout(*p.Layout)...)
	case "theme":
		if p.Theme == nil {
			problems = append(problems, "theme pack 缺少 theme")
		}
	case "space":
		if p.Space == nil {
			problems = append(problems, "space pack 缺少 space manifest")
			break
		}
		problems = append(problems, validateSpaceManifest(*p.Space)...)
		htmlDoc := p.Files["index.html"]
		if strings.TrimSpace(htmlDoc) == "" {
			problems = append(problems, "space pack 缺少 files[\"index.html\"]")
		}
		if len(htmlDoc) > 512*1024 {
			problems = append(problems, "index.html 超過 512KB 上限")
		}
		warnings = append(warnings, auditModJS(htmlDoc)...)
		for _, perm := range p.Space.Permissions {
			warnings = append(warnings, "要求空間權限 "+perm+"（"+spacePermissions[perm]+"）")
		}
		if p.SpaceData != nil {
			warnings = append(warnings, "這個 pack 含空間資料，安裝會一併匯入")
		}
	default:
		problems = append(problems, "kind 只能 mod/layout/theme/space，收到 "+p.Kind)
	}
	return problems, warnings
}

// installPack writes an audited pack. Caller holds a.mu.
func (a *app) installPack(p packFile, source string) (string, []string) {
	switch p.Kind {
	case "mod":
		if problems := a.installModFiles(*p.Manifest, p.Files["main.js"], source); problems != nil {
			return "", problems
		}
		return "🧩 已安裝 mod「" + p.Manifest.Label + "」（來源：" + source + "）", nil
	case "layout":
		l := normalizeLayout(*p.Layout)
		a.ensureLayoutFiles()
		raw, _ := json.MarshalIndent(l, "", "  ")
		if err := os.WriteFile(filepath.Join(layoutsDir(a.store.Home), l.Name+".json"), append(raw, '\n'), 0o644); err != nil {
			return "", []string{err.Error()}
		}
		if a.store.State.GalleryInstalled == nil {
			a.store.State.GalleryInstalled = map[string]string{}
		}
		a.store.State.GalleryInstalled["layout:"+l.Name] = source
		if err := a.store.Save(); err != nil {
			return "", []string{"儲存失敗：" + err.Error()}
		}
		if _, problems := a.switchLayoutLocked(l.Name); problems != nil {
			return "", problems
		}
		return "🧩 已安裝並套用版面「" + l.Label + "」（來源：" + source + "）", nil
	case "theme":
		t := normalizeTheme(*p.Theme)
		found := false
		for _, s := range a.store.State.SavedThemes {
			if s.Name == t.Name {
				found = true
			}
		}
		if !found {
			saved := t
			a.store.State.SavedThemes = append(a.store.State.SavedThemes, &saved)
		}
		if a.store.State.GalleryInstalled == nil {
			a.store.State.GalleryInstalled = map[string]string{}
		}
		a.store.State.GalleryInstalled["theme:"+t.Name] = source
		a.applyThemeLocked(t)
		return "🎨 已安裝並套用主題「" + t.Name + "」（來源：" + source + "）", nil
	case "space":
		m := *p.Space
		m.ID = uniqueSpaceID(a.store.Home, m.ID)
		installed, problems := a.installSpace(m, p.Files["index.html"], p.SpaceData, source)
		if problems != nil {
			return "", problems
		}
		if a.store.State.GalleryInstalled == nil {
			a.store.State.GalleryInstalled = map[string]string{}
		}
		a.store.State.GalleryInstalled["space:"+installed.ID] = source
		if err := a.store.Save(); err != nil {
			return "", []string{"儲存失敗：" + err.Error()}
		}
		return "🪟 已安裝空間「" + installed.Label + "」[" + installed.ID + "]（來源：" + source + "）", nil
	}
	return "", []string{"kind 只能 mod/layout/theme/space"}
}

// fetchPackSource resolves a user-supplied source to pack bytes. Sources:
// local folder (mod dir / pack dir), local .zip, local .json pack, or an
// http(s) URL (private GitLab/Azure raw file or zip).
//
// SSRF policy: public URLs fetch directly. Private/loopback/link-local/
// metadata addresses are refused unless the user BOTH explicitly
// confirmed this import AND allowlisted the exact host (per-call
// allowPrivateHosts, or HERDINGCATS_ALLOW_PRIVATE_HOSTS). Metadata
// endpoints are always refused. Every redirect target is re-validated
// and the dialer pins validated IPs (no DNS-rebinding window).
func fetchPackSource(source string) (packFile, string, error) {
	return fetchPackSourceOpts(source, nil, false)
}

func fetchPackSourceOpts(source string, allowPrivateHosts []string, confirmed bool) (packFile, string, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return packFile{}, "", fmt.Errorf("請給來源：本機資料夾、.zip、pack .json，或私有 GitLab/Azure 網址")
	}
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		u, err := url.Parse(source)
		if err != nil || u.Host == "" {
			return packFile{}, "", fmt.Errorf("網址不合法：%s", redactURLForDisplay(source))
		}
		policy := &ssrfPolicy{
			allowPrivate: privateHostAllowlist(allowPrivateHosts),
			confirmed:    confirmed,
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := policy.checkURL(ctx, source); err != nil {
			return packFile{}, "", err
		}
		req, err := http.NewRequestWithContext(ctx, "GET", source, nil)
		if err != nil {
			return packFile{}, "", err
		}
		resp, err := policy.httpClient(20 * time.Second).Do(req)
		if err != nil {
			return packFile{}, "", fmt.Errorf("抓不到 %s：%v（公司 VM 只能連私有 GitLab/Azure，請確認網址在公司網路內；私有主機需明確確認並加入 allowlist）", redactURLForDisplay(source), err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return packFile{}, "", fmt.Errorf("抓 %s 回傳 HTTP %d", redactURLForDisplay(source), resp.StatusCode)
		}
		raw, err := io.ReadAll(io.LimitReader(resp.Body, (4<<20)+1))
		if err != nil {
			return packFile{}, "", err
		}
		if len(raw) > 4<<20 {
			return packFile{}, "", fmt.Errorf("pack 超過 4MB 上限")
		}
		p, err := parsePackBytes(raw, source)
		return p, "private-url", err
	}
	// Local path: folder / zip / json.
	info, err := os.Stat(source)
	if err != nil {
		return packFile{}, "", fmt.Errorf("找不到來源 %s（本機路徑不存在；網址請以 http:// 或 https:// 開頭）", source)
	}
	if info.IsDir() {
		// A mod folder, or a folder holding pack.json.
		if _, err := os.Stat(filepath.Join(source, "mod.json")); err == nil {
			m, js, problems, _ := checkMod(source)
			if len(problems) > 0 {
				return packFile{}, "", fmt.Errorf("mod 資料夾有問題：%s", strings.Join(problems, "；"))
			}
			return packFile{Format: "herdingcats-pack", Kind: "mod", Name: m.Name,
				Manifest: &m, Files: map[string]string{"main.js": js}}, "local", nil
		}
		raw, err := os.ReadFile(filepath.Join(source, "pack.json"))
		if err != nil {
			return packFile{}, "", fmt.Errorf("資料夾裡要有 mod.json+main.js，或 pack.json")
		}
		p, err := parsePackBytes(raw, source)
		return p, "local", err
	}
	if info.Size() > 4<<20 {
		return packFile{}, "", fmt.Errorf("pack 超過 4MB 上限")
	}
	raw, err := os.ReadFile(source)
	if err != nil {
		return packFile{}, "", err
	}
	p, err := parsePackBytes(raw, source)
	return p, "local", err
}

func parsePackBytes(raw []byte, source string) (packFile, error) {
	if len(raw) > 4<<20 {
		return packFile{}, fmt.Errorf("pack 超過 4MB 上限")
	}
	// Zip? (PK\x03\x04)
	if len(raw) > 4 && raw[0] == 'P' && raw[1] == 'K' {
		return parsePackZip(raw)
	}
	var p packFile
	if err := json.Unmarshal(raw, &p); err == nil && p.Format == "herdingcats-pack" {
		return p, nil
	}
	// Bare layout JSON or theme JSON also accepted.
	var l LayoutFile
	if err := json.Unmarshal(raw, &l); err == nil && l.Root != nil && l.Name != "" {
		return packFile{Format: "herdingcats-pack", Kind: "layout", Name: l.Name, Layout: &l}, nil
	}
	var t Theme
	if err := json.Unmarshal(raw, &t); err == nil && t.Name != "" && t.Bg != "" {
		return packFile{Format: "herdingcats-pack", Kind: "theme", Name: t.Name, Theme: &t}, nil
	}
	return packFile{}, fmt.Errorf("看不懂這個 pack（%s）：要 herdingcats-pack JSON、版面 JSON、主題 JSON，或含 mod.json+main.js 的 .zip", source)
}

func parsePackZip(raw []byte) (packFile, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return packFile{}, fmt.Errorf("zip 解析失敗：%v", err)
	}
	if len(zr.File) > maxZipFiles {
		return packFile{}, fmt.Errorf("zip 檔案太多（最多 %d 個）", maxZipFiles)
	}
	remaining := int64(maxZipTotalBytes)
	files := map[string][]byte{}
	for _, f := range zr.File {
		name := filepath.ToSlash(f.Name)
		// Path traversal guard: only flat or one-level names, no .., no abs.
		if strings.Contains(name, "..") || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") {
			return packFile{}, fmt.Errorf("zip 含不安全路徑：%s", f.Name)
		}
		if f.FileInfo().IsDir() {
			continue
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return packFile{}, fmt.Errorf("zip 含 symlink：%s", f.Name)
		}
		rc, err := f.Open()
		if err != nil {
			return packFile{}, err
		}
		data, err := readZipEntryLimited(rc, &remaining)
		rc.Close()
		if err != nil {
			return packFile{}, err
		}
		files[filepath.Base(name)] = data
	}
	if raw, ok := files["pack.json"]; ok {
		return parsePackBytes(raw, "zip/pack.json")
	}
	if manifestRaw, ok := files["mod.json"]; ok {
		var m ModManifest
		if err := json.Unmarshal(manifestRaw, &m); err != nil {
			return packFile{}, fmt.Errorf("zip 內 mod.json 解析失敗：%v", err)
		}
		js, ok := files["main.js"]
		if !ok {
			return packFile{}, fmt.Errorf("zip 內缺少 main.js")
		}
		return packFile{Format: "herdingcats-pack", Kind: "mod", Name: m.Name,
			Manifest: &m, Files: map[string]string{"main.js": string(js)}}, nil
	}
	return packFile{}, fmt.Errorf("zip 裡要有 pack.json，或 mod.json+main.js")
}

// packAudit is the consent-screen payload shared by gallery/import
// and wall import: kind/name/source, warnings, declared permissions.
func packAudit(p packFile, srcKind string, warnings []string) map[string]any {
	audit := map[string]any{"kind": p.Kind, "name": p.Name, "source": srcKind,
		"warnings": warnings}
	if p.Manifest != nil {
		audit["permissions"] = p.Manifest.Permissions
		labels := []map[string]any{}
		for _, perm := range p.Manifest.Permissions {
			labels = append(labels, map[string]any{"id": perm, "label": modPermissions[perm]})
		}
		audit["permission_labels"] = labels
		audit["label"] = p.Manifest.Label
	}
	if p.Space != nil {
		audit["permissions"] = p.Space.Permissions
		labels := []map[string]any{}
		for _, perm := range p.Space.Permissions {
			labels = append(labels, map[string]any{"id": perm, "label": spacePermissions[perm]})
		}
		audit["permission_labels"] = labels
		audit["label"] = p.Space.Label
	}
	return audit
}

// importPack is the CLI path: audit first, confirm when risky.
func (a *app) importPack(source string, yes bool, wantKind string) error {
	return a.importPackOpts(source, yes, wantKind, nil)
}

func (a *app) importPackOpts(source string, yes bool, wantKind string, allowPrivateHosts []string) error {
	// Private-host fetching needs explicit confirmation (--yes) plus an
	// allowlisted host; yes doubles as that confirmation.
	p, srcKind, err := fetchPackSourceOpts(source, allowPrivateHosts, yes)
	if err != nil {
		return err
	}
	if wantKind != "" && p.Kind != wantKind {
		return fmt.Errorf("這個 pack 是 %s，不是 %s（用 herdingcats gallery import 安裝任何種類）", p.Kind, wantKind)
	}
	problems, warnings := auditPack(p)
	if len(problems) > 0 {
		return fmt.Errorf("pack 審查未通過：%s", strings.Join(problems, "；"))
	}
	a.printf("📦 pack：%s「%s」（來源 %s）", p.Kind, p.Name, srcKind)
	if p.Manifest != nil && len(p.Manifest.Permissions) > 0 {
		a.printf("   要求權限：%s", strings.Join(p.Manifest.Permissions, ", "))
	}
	for _, w := range warnings {
		a.printf("   ⚠️ 審查提醒：%s", w)
	}
	if len(warnings) > 0 && !yes {
		return fmt.Errorf("有審查提醒，確認來源可信後加 --yes 再安裝（mod 跑在沙箱裡，不能連網/讀檔，但動作權限要你點頭）")
	}
	msg, probs := a.installPack(p, srcKind)
	if probs != nil {
		return fmt.Errorf("安裝失敗：%s", strings.Join(probs, "；"))
	}
	a.printf("%s", msg)
	return nil
}

func (ws *webServer) galleryAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	switch {
	case path == "gallery" && r.Method == "GET":
		a.mu.Lock()
		defer a.mu.Unlock()
		entries := []map[string]any{}
		counts := map[string]int{}
		for _, e := range galleryCatalog() {
			entries = append(entries, a.galleryEntryView(e))
			counts[e.Kind]++
		}
		writeJSON(w, 200, map[string]any{"entries": entries, "counts": counts,
			"mods": a.modList(),
			"note": "全部內建離線目錄，一鍵安裝不用連外網/GitHub；原創受啟發作品，無第三方素材"})
	case path == "gallery/install" && r.Method == "POST":
		var body struct {
			ID string `json:"id"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		e, ok := galleryEntryByID(body.ID)
		if !ok {
			writeJSON(w, 404, map[string]any{"error": "Gallery 裡沒有 " + body.ID})
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		msg, problems := a.installGalleryEntry(e)
		if problems != nil {
			writeJSON(w, 400, map[string]any{"error": strings.Join(problems, "；"), "problems": problems})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "message": msg,
			"entry": a.galleryEntryView(e), "mods": a.modList(),
			"theme": a.currentTheme(), "layout": a.layoutPayload()})
	case path == "gallery/uninstall" && r.Method == "POST":
		var body struct {
			ID string `json:"id"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		e, ok := galleryEntryByID(body.ID)
		if !ok {
			writeJSON(w, 404, map[string]any{"error": "Gallery 裡沒有 " + body.ID})
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		msg, err := a.uninstallGalleryEntry(e)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "message": msg,
			"entry": a.galleryEntryView(e), "mods": a.modList(),
			"theme": a.currentTheme(), "layout": a.layoutPayload()})
	case path == "gallery/import" && r.Method == "POST":
		var body struct {
			Source           string `json:"source"`
			Confirm          bool   `json:"confirm"`
			AllowPrivateHost string `json:"allow_private_host"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": "請求格式錯誤"})
			return
		}
		// Fetch outside the lock (private GitLab/Azure may be slow).
		var allowHosts []string
		if body.AllowPrivateHost != "" {
			allowHosts = []string{body.AllowPrivateHost}
		}
		p, srcKind, err := fetchPackSourceOpts(body.Source, allowHosts, body.Confirm)
		if err != nil {
			if blocked, ok := err.(*ssrfBlockedError); ok && blocked.Private {
				writeJSON(w, 200, map[string]any{
					"needs_private_confirm": true, "host": blocked.Host,
					"message": "⚠️ " + err.Error(),
				})
				return
			}
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		problems, warnings := auditPack(p)
		if len(problems) > 0 {
			writeJSON(w, 400, map[string]any{"error": "pack 審查未通過：" + strings.Join(problems, "；"),
				"problems": problems, "warnings": warnings})
			return
		}
		audit := packAudit(p, srcKind, warnings)
		if len(warnings) > 0 && !body.Confirm {
			writeJSON(w, 200, map[string]any{"needs_confirm": true, "audit": audit,
				"message": "⚠️ 審查有提醒，確認來源可信後再按一次安裝"})
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		msg, probs := a.installPack(p, srcKind)
		if probs != nil {
			writeJSON(w, 400, map[string]any{"error": strings.Join(probs, "；"), "problems": probs})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "message": msg, "audit": audit,
			"mods": a.modList(), "theme": a.currentTheme(), "layout": a.layoutPayload()})
	case path == "gallery/export" && r.Method == "POST":
		var body struct {
			Kind    string `json:"kind"`
			Name    string `json:"name"`
			Confirm bool   `json:"confirm"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		a.mu.Lock()
		defer a.mu.Unlock()
		p, err := a.exportPackOpts(body.Kind, body.Name, body.Confirm)
		if err != nil {
			if se, ok := err.(*packSecretError); ok {
				writeJSON(w, 200, map[string]any{"needs_confirm": true,
					"redactions": se.Redactions, "message": "⚠️ " + err.Error()})
				return
			}
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		raw, _ := json.MarshalIndent(p, "", "  ")
		writeJSON(w, 200, map[string]any{"ok": true,
			"filename": body.Kind + "-" + body.Name + ".herdingcats-pack.json",
			"content":  string(raw),
			"message":  "📦 pack 已產生，commit 到公司私有 GitLab/Azure，同事用 Gallery 匯入網址或檔案安裝"})
	default:
		writeJSON(w, 404, map[string]any{"error": "unknown gallery endpoint"})
	}
}

// cmdGallery: herdingcats gallery list [--kind mod]|install <id>|
// uninstall <id>|import <path-or-url> [--yes]|export <kind> <name>
func (a *app) cmdGallery(args []string) error {
	pos, flags := parseArgs(args)
	sub := "list"
	if len(pos) > 0 {
		sub = pos[0]
	}
	switch sub {
	case "list":
		kind := flags["kind"]
		entries := []map[string]any{}
		for _, e := range galleryCatalog() {
			if kind != "" && e.Kind != kind {
				continue
			}
			entries = append(entries, a.galleryEntryView(e))
		}
		if a.json {
			a.printJSON(entries)
			return nil
		}
		a.printf("🛍️ 內建離線 Gallery（%d 個，不用連外網/GitHub）", len(entries))
		for _, v := range entries {
			mark := "  "
			if v["installed"] == true {
				mark = "✅"
			}
			a.printf("%s %s %s [%s] %s — %s", mark, v["emoji"], v["label"], v["kind"], v["id"], v["description"])
		}
		return nil
	case "install", "uninstall":
		if len(pos) < 2 {
			return usageErr("gallery %s <id>（先 gallery list 看 id）", sub)
		}
		e, ok := galleryEntryByID(pos[1])
		if !ok {
			return fmt.Errorf("Gallery 裡沒有 %s（herdingcats gallery list 看全部）", pos[1])
		}
		if sub == "install" {
			msg, problems := a.installGalleryEntry(e)
			if problems != nil {
				return fmt.Errorf("安裝失敗：%s", strings.Join(problems, "；"))
			}
			a.printf("%s", msg)
			return nil
		}
		msg, err := a.uninstallGalleryEntry(e)
		if err != nil {
			return err
		}
		a.printf("%s", msg)
		return nil
	case "import":
		if len(pos) < 2 {
			return usageErr("gallery import <資料夾|.zip|.json|私有GitLab/Azure網址> [--yes]")
		}
		return a.importPackOpts(pos[1], flags["yes"] == "true", "", splitCSVFlag(flags["allow-private-host"]))
	case "export":
		if len(pos) < 3 {
			return usageErr("gallery export <mod|layout|theme|space> <name>")
		}
		p, err := a.exportPackOpts(pos[1], pos[2], flags["yes"] == "true")
		if err != nil {
			return err
		}
		raw, _ := json.MarshalIndent(p, "", "  ")
		fmt.Fprintln(a.out, string(raw))
		return nil
	default:
		return usageErr("gallery list [--kind layout|mod|theme|space]|install <id>|uninstall <id>|import <path-or-url> [--yes]|export <kind> <name>")
	}
}
