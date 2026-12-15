package core

// Embedded web UI (zh-TW default, IME-safe). No external assets.
const webHTML = `<!DOCTYPE html>
<html lang="zh-TW">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>HerdingCats 貓咪團隊</title>
<style>
:root{--bg:#f6f4ef;--sidebar:#efece5;--surface:#fffdfa;--surface2:#f3efe7;--ink:#26221d;--muted:#7c7468;--accent:#d96c2c;--accent-ink:#fff;--green:#2d9d78;--red:#d9534f;--amber:#e0a32e;--line:#e4ddd1;--shadow:0 1px 2px rgba(60,45,25,.06),0 8px 24px rgba(60,45,25,.07);--shadow-lg:0 12px 40px rgba(40,30,15,.22);--r:14px;--r-sm:10px;--focus:#d96c2c}
html[data-theme=dark]{--bg:#171512;--sidebar:#1e1b17;--surface:#23201b;--surface2:#2b2721;--ink:#f0eadf;--muted:#a79c8c;--accent:#e8843f;--line:#38322a;--shadow:0 1px 2px rgba(0,0,0,.4),0 8px 24px rgba(0,0,0,.35);--shadow-lg:0 12px 40px rgba(0,0,0,.6)}
*{box-sizing:border-box}
html,body{height:100%}
body{margin:0;font-family:-apple-system,BlinkMacSystemFont,"SF Pro Text","PingFang TC","Microsoft JhengHei","Noto Sans TC",sans-serif;background:var(--bg);color:var(--ink);font-size:16.5px;line-height:1.55;-webkit-font-smoothing:antialiased}
#app{display:flex;height:100vh;height:100dvh;overflow:hidden}
/* ---------- Sidebar ---------- */
#sidebar{width:264px;flex:none;background:var(--sidebar);border-right:1px solid var(--line);display:flex;flex-direction:column;padding:18px 14px 12px;overflow-y:auto;z-index:40}
.logo{display:flex;align-items:center;gap:10px;padding:2px 8px 14px}
.logo .mark{font-size:30px;line-height:1}
.logo b{font-size:19px;letter-spacing:.2px;display:block}
.logo small{color:var(--muted);font-size:12.5px;display:block}
.paletteBtn{width:100%;display:flex;align-items:center;gap:8px;background:var(--surface);border:1px solid var(--line);color:var(--muted);border-radius:var(--r-sm);padding:9px 12px;font-size:14.5px;cursor:pointer;box-shadow:var(--shadow);margin-bottom:14px;text-align:left}
.paletteBtn:hover{color:var(--ink)}
.paletteBtn kbd{margin-left:auto}
kbd{font-family:inherit;font-size:12px;background:var(--surface2);border:1px solid var(--line);border-bottom-width:2px;border-radius:6px;padding:1px 6px;color:var(--muted)}
#projectBar{margin:0 2px 14px;font-size:14px;color:var(--muted)}
#projectBar select{width:100%;margin-top:6px;font-size:15px;padding:9px 10px;border-radius:var(--r-sm);border:1px solid var(--line);background:var(--surface);color:var(--ink)}
#projectBar button{margin-top:8px;width:100%}
.navLabel{font-size:12px;font-weight:700;letter-spacing:.12em;color:var(--muted);padding:12px 10px 6px}
.tabs{display:flex;flex-direction:column;gap:2px}
.tabs button{display:flex;align-items:center;gap:10px;background:transparent;border:0;color:var(--ink);font-size:15.5px;font-weight:500;padding:9px 10px;border-radius:var(--r-sm);cursor:pointer;text-align:left;min-height:40px;width:100%}
.tabs button:hover{background:var(--surface2)}
.tabs button.on{background:var(--surface);box-shadow:var(--shadow);font-weight:700}
#sideRoster{display:flex;flex-direction:column;gap:2px}
#sideRoster .roster{display:flex;gap:9px;align-items:center;background:transparent;border:0;color:var(--ink);border-radius:var(--r-sm);padding:6px 10px;text-align:left;cursor:pointer;font-size:14.5px;width:100%}
#sideRoster .roster:hover{background:var(--surface2)}
#sideRoster .roster small{color:var(--muted);font-size:12px}
#sideFoot{margin-top:auto;padding-top:14px}
#health{padding:11px 13px;border-radius:var(--r-sm);background:var(--surface);border:1px solid var(--line);font-size:13.5px;line-height:1.5}
#health.need{border-color:var(--amber)}
.sideTools{display:flex;gap:8px;margin-top:10px}
.sideTools button{flex:1}
/* ---------- Main ---------- */
#main{flex:1;overflow-y:auto;min-width:0}
#topbar{position:sticky;top:0;z-index:20;display:flex;align-items:center;gap:12px;padding:14px 28px;background:color-mix(in srgb,var(--bg) 86%,transparent);backdrop-filter:blur(14px);border-bottom:1px solid var(--line)}
#viewTitle{font-size:20px;font-weight:700}
#menuBtn{display:none}
main{max-width:1020px;margin:auto;padding:22px 28px 80px}
h1{font-size:30px;margin:0}h2{font-size:21px;margin:30px 0 12px;letter-spacing:.01em}h3{font-size:17px}
#welcome{background:var(--surface);border:1.5px solid var(--accent);border-radius:18px;padding:22px;margin:0 0 18px;box-shadow:var(--shadow)}
#welcome h2{margin:0 0 8px}
#piBanner{background:var(--surface2);border:1px solid var(--amber);border-radius:var(--r);padding:13px 16px;margin:12px 0;font-size:15px}
.askbox{background:var(--surface);border:1px solid var(--line);border-radius:18px;padding:18px;box-shadow:var(--shadow)}
textarea{width:100%;font-size:17px;padding:13px 15px;border:1px solid var(--line);border-radius:var(--r);min-height:88px;font-family:inherit;background:var(--surface);color:var(--ink);resize:vertical}
textarea:focus,input:focus,select:focus{outline:2px solid var(--focus);outline-offset:1px;border-color:transparent}
button{font-size:15.5px;font-weight:600;padding:10px 20px;border:0;border-radius:var(--r-sm);background:var(--accent);color:var(--accent-ink);cursor:pointer;min-height:44px;transition:transform .08s ease,filter .15s ease}
button:hover{filter:brightness(1.06)}button:active{transform:scale(.98)}
button.secondary{background:var(--surface2);color:var(--ink);border:1px solid var(--line)}
button.green{background:var(--green);color:#fff}
button:focus-visible,a:focus-visible,[tabindex]:focus-visible{outline:2.5px solid var(--focus);outline-offset:2px}
.chips{display:flex;flex-wrap:wrap;gap:8px;margin:12px 0}
.chip{background:var(--surface);border:1px solid var(--line);color:var(--ink);padding:8px 15px;border-radius:999px;font-size:14.5px;font-weight:500;min-height:38px}
.chip:hover{border-color:var(--accent)}
.chip.onchip{border-color:var(--accent);background:var(--surface2);font-weight:700}
.cards{display:grid;grid-template-columns:repeat(auto-fill,minmax(228px,1fr));gap:14px}
.card{background:var(--surface);border:1px solid var(--line);border-radius:16px;padding:17px;text-align:left;color:var(--ink);width:100%;box-shadow:var(--shadow)}
.card .emoji{font-size:34px}.card .name{font-size:17px;font-weight:700}.card .job{color:var(--muted);font-size:14px}
.card .row{display:flex;gap:7px;flex-wrap:wrap;margin-top:11px}
.card .row button{padding:8px 13px;min-height:40px;font-size:14px}
.bubble{max-width:82%;padding:12px 16px;border-radius:18px;margin:9px 0;white-space:pre-wrap;word-break:break-word;box-shadow:var(--shadow)}
.me{background:var(--accent);color:#fff;margin-left:auto;border-bottom-right-radius:6px}
.bot{background:var(--surface);border:1px solid var(--line);border-bottom-left-radius:6px}
.progress{color:var(--muted);font-size:15px;padding:8px 0}
.jobbar{display:flex;gap:8px;align-items:center;flex-wrap:wrap;padding:8px 0}
.jobbar button{padding:8px 15px;min-height:40px;font-size:14.5px}
.stuck{background:var(--surface);border:1.5px solid var(--amber);border-radius:16px;padding:16px;margin:12px 0;box-shadow:var(--shadow)}
.stuck button{margin:6px 6px 0 0;padding:8px 15px;min-height:42px;font-size:14.5px}
.stuck select{font-size:15px;padding:9px;border-radius:var(--r-sm);border:1px solid var(--line);background:var(--surface);color:var(--ink)}
.item{background:var(--surface);border:1px solid var(--line);border-radius:16px;padding:16px;margin:11px 0;box-shadow:var(--shadow)}
.item button{margin:6px 6px 0 0}
.item.triageSel{outline:2.5px solid var(--focus);outline-offset:1px}
.hint{color:var(--muted);font-size:13.5px}
#mention{position:relative}
#mentionList{position:absolute;background:var(--surface);border:1px solid var(--line);border-radius:var(--r);z-index:9;min-width:260px;display:none;box-shadow:var(--shadow-lg);overflow:hidden}
#mentionList div{padding:11px 15px;cursor:pointer;font-size:15.5px}
#mentionList div:hover{background:var(--surface2)}
img.preview{max-width:220px;border-radius:12px;margin:8px 0}
input[type=text],input[type=password],input[type=url]{width:100%;font-size:16px;padding:12px 14px;border:1px solid var(--line);border-radius:var(--r);font-family:inherit;margin:6px 0 13px;background:var(--surface);color:var(--ink)}
select{font-family:inherit}
.wiz label{font-size:16.5px;font-weight:700}
.wiz .step{background:var(--surface);border:1px solid var(--line);border-radius:16px;padding:18px;margin:13px 0;box-shadow:var(--shadow)}
.modelList{max-height:320px;overflow:auto;border:1px solid var(--line);border-radius:var(--r);padding:6px;background:var(--surface)}
.modelList label{display:block;font-weight:400;padding:11px;border-radius:8px;cursor:pointer}
.modelList label:hover{background:var(--surface2)}
.warn{background:var(--surface2);border:1px solid var(--amber);border-radius:12px;padding:11px 15px}
.okbox{background:var(--surface2);border:1px solid var(--green);border-radius:12px;padding:11px 15px}
.errbox{background:var(--surface2);border:1px solid var(--red);border-radius:12px;padding:11px 15px}
.modal{display:none;position:fixed;inset:0;background:rgba(30,24,16,.5);backdrop-filter:blur(4px);z-index:80;overflow:auto;align-items:flex-start;justify-content:center}
.modalbox{background:var(--surface);color:var(--ink);width:min(720px,94vw);margin:48px auto;border-radius:20px;padding:26px;box-shadow:var(--shadow-lg)}
.modalbox textarea{min-height:90px;font-size:15.5px}
#toast{display:none;position:fixed;bottom:26px;left:50%;transform:translateX(-50%);background:#2b2118;color:#ffe9d6;padding:14px 20px;border-radius:14px;z-index:90;font-size:15.5px;max-width:92vw;box-shadow:var(--shadow-lg)}
#toast button{margin-left:12px;padding:7px 14px;min-height:38px;font-size:14.5px}
.dropzone{border:2px dashed var(--accent);border-radius:16px;padding:20px;text-align:center;background:var(--surface);margin:12px 0;color:var(--muted)}
pre{white-space:pre-wrap;background:#241e17;color:#ffe9d6;padding:14px;border-radius:12px;overflow:auto;font-size:13.5px}
.avatar{display:inline-flex;align-items:center;justify-content:center;border-radius:50%;flex:none}
.zones{display:grid;grid-template-columns:1fr 1fr;gap:14px;margin:14px 0}
.zone{background:var(--surface);border:1px solid var(--line);border-radius:16px;padding:16px;box-shadow:var(--shadow)}
.zone h3{margin:0 0 8px;font-size:16.5px}
.zone .cnt{background:var(--accent);color:#fff;border-radius:999px;padding:0 10px;font-size:13.5px;margin-left:4px}
.homecard{display:flex;gap:11px;border-top:1px solid var(--line);padding:11px 0}
.homebody{flex:1;min-width:0}.homebody .row{display:flex;gap:7px;flex-wrap:wrap;margin-top:7px}
.homebody .row button{padding:8px 13px;min-height:40px;font-size:14px}
#rosterStrip{display:flex;gap:9px;overflow-x:auto;padding:6px 0 10px}
.roster{display:flex;gap:8px;align-items:center;background:var(--surface);color:var(--ink);border:1px solid var(--line);border-radius:14px;padding:7px 13px;text-align:left;flex:none;box-shadow:var(--shadow)}
.roster small{color:var(--muted)}
#homeBanner{font-size:15.5px;margin:12px 0;color:var(--muted)}
.optgrid{display:grid;grid-template-columns:1fr 1fr;gap:10px;margin:10px 0 16px}
.optbtn{background:var(--surface);color:var(--ink);border:1.5px solid var(--line);border-radius:14px;padding:15px;text-align:left;font-size:15.5px;min-height:60px}
.optbtn.on{border-color:var(--accent);background:var(--surface2)}
.colorbtn{width:48px;height:48px;border-radius:50%;border:2.5px solid var(--line);padding:0;min-height:48px}
.board{display:grid;grid-template-columns:repeat(auto-fill,minmax(240px,1fr));gap:12px;margin:14px 0}
.tcard{background:var(--surface);border:1px solid var(--line);border-radius:14px;padding:14px;box-shadow:var(--shadow)}
.tcard .st{font-weight:700}.tcard select{font-size:14.5px;padding:7px;border-radius:8px;max-width:100%;background:var(--surface);color:var(--ink);border:1px solid var(--line)}
#teamChat{max-height:420px;overflow:auto;background:var(--surface);border:1px solid var(--line);border-radius:16px;padding:14px;margin:12px 0}
.row{display:flex;gap:9px;flex-wrap:wrap;align-items:center}
/* Inspector slide-over */
#inspector{position:fixed;top:0;right:0;height:100dvh;width:min(430px,94vw);background:var(--surface);border-left:1px solid var(--line);box-shadow:var(--shadow-lg);z-index:70;transform:translateX(105%);transition:transform .28s cubic-bezier(.32,.72,.24,1);display:flex;flex-direction:column}
#inspector.open{transform:translateX(0)}
#inspectorHead{display:flex;align-items:center;gap:10px;padding:16px 18px;border-bottom:1px solid var(--line)}
#inspectorHead b{flex:1;font-size:17px}
#inspectorBody{overflow-y:auto;padding:18px}
/* Command palette + help */
.overlay{display:none;position:fixed;inset:0;background:rgba(30,24,16,.45);backdrop-filter:blur(4px);z-index:85;align-items:flex-start;justify-content:center}
.palette{width:min(620px,94vw);margin-top:12vh;background:var(--surface);border:1px solid var(--line);border-radius:18px;box-shadow:var(--shadow-lg);overflow:hidden}
.palette input{width:100%;border:0!important;font-size:18px;padding:17px 20px;background:transparent;color:var(--ink);margin:0!important}
.palette input:focus{outline:none}
#paletteList{max-height:46vh;overflow-y:auto;border-top:1px solid var(--line);padding:6px}
.palItem{display:flex;gap:11px;align-items:center;width:100%;background:transparent;border:0;color:var(--ink);text-align:left;padding:11px 13px;border-radius:10px;cursor:pointer;font-size:15.5px;min-height:46px}
.palItem small{color:var(--muted);margin-left:auto;font-size:12.5px}
.palItem.sel{background:var(--surface2)}
.helpBox{width:min(560px,94vw);margin-top:10vh;background:var(--surface);border:1px solid var(--line);border-radius:18px;box-shadow:var(--shadow-lg);padding:26px}
.helpBox table{width:100%;border-collapse:collapse}
.helpBox td{padding:8px 4px;border-bottom:1px solid var(--line);font-size:15px}
.skel{border-radius:12px;background:linear-gradient(100deg,var(--surface2) 40%,var(--line) 50%,var(--surface2) 60%);background-size:200% 100%;animation:skel 1.3s infinite;min-height:64px;margin:10px 0}
@keyframes skel{to{background-position:-200% 0}}
#scrim{display:none}
@media(max-width:900px){
 #sidebar{position:fixed;left:0;top:0;height:100dvh;transform:translateX(-105%);transition:transform .28s cubic-bezier(.32,.72,.24,1);box-shadow:var(--shadow-lg)}
 #sidebar.open{transform:translateX(0)}
 #scrim{display:none;position:fixed;inset:0;background:rgba(30,24,16,.45);z-index:35}
 #scrim.on{display:block}
 #menuBtn{display:inline-flex}
 main{padding:18px 16px 70px}
 #topbar{padding:12px 16px}
 .zones{grid-template-columns:1fr}.optgrid{grid-template-columns:1fr}
 .bubble{max-width:94%}
}

/* ---------- Cat helper ---------- */
#catBtn{position:fixed;right:22px;bottom:22px;z-index:90;width:62px;height:62px;border-radius:50%;font-size:32px;padding:0;background:var(--surface);border:1.5px solid var(--accent);box-shadow:var(--shadow-lg);animation:catBounce 2.6s ease-in-out infinite}
#catBtn:hover{filter:none;transform:scale(1.07)}
@keyframes catBounce{0%,100%{transform:translateY(0)}50%{transform:translateY(-5px)}}
#catBadge{position:absolute;top:-4px;right:-4px;min-width:22px;height:22px;border-radius:11px;background:var(--red);color:#fff;font-size:12.5px;font-weight:700;display:none;align-items:center;justify-content:center;padding:0 6px}
#catPanel{position:fixed;right:22px;bottom:96px;z-index:91;width:min(400px,calc(100vw - 28px));height:min(560px,calc(100dvh - 130px));background:var(--surface);border:1px solid var(--line);border-radius:20px;box-shadow:var(--shadow-lg);display:none;flex-direction:column;overflow:hidden}
#catPanel.open{display:flex;animation:catIn .22s ease}
@keyframes catIn{from{opacity:0;transform:translateY(14px) scale(.98)}to{opacity:1;transform:none}}
#catHead{display:flex;align-items:center;gap:10px;padding:14px 16px;border-bottom:1px solid var(--line);background:var(--surface2)}
#catHead .face{font-size:30px}
#catHead b{font-size:16.5px;display:block}
#catHead small{color:var(--muted);font-size:12.5px;display:block}
#catHead button{margin-left:auto;background:transparent;color:var(--muted);min-height:36px;padding:4px 10px;font-size:18px}
#catMsgs{flex:1;overflow-y:auto;padding:14px;display:flex;flex-direction:column;gap:9px}
.catMsg{max-width:88%;padding:10px 13px;border-radius:15px;font-size:15px;line-height:1.55;white-space:pre-wrap;word-break:break-word}
.catMsg.cat{background:var(--surface2);border:1px solid var(--line);border-bottom-left-radius:5px;align-self:flex-start}
.catMsg.me{background:var(--accent);color:var(--accent-ink);border-bottom-right-radius:5px;align-self:flex-end}
.catMsg.typing{color:var(--muted)}
#catChips{display:flex;flex-wrap:wrap;gap:7px;padding:0 14px 10px}
#catChips button{background:var(--surface2);color:var(--ink);border:1px solid var(--line);border-radius:999px;font-size:13.5px;font-weight:500;padding:7px 13px;min-height:36px}
#catChips button:hover{border-color:var(--accent)}
#catForm{display:flex;gap:8px;padding:12px 14px;border-top:1px solid var(--line)}
#catInput{flex:1;font-size:15.5px;padding:11px 13px;border:1px solid var(--line);border-radius:12px;background:var(--surface);color:var(--ink);font-family:inherit;min-width:0}
@media(max-width:640px){#catBtn{right:16px;bottom:16px;width:56px;height:56px;font-size:28px}#catPanel{right:14px;bottom:84px}}
@media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}}
</style>
</head>
<body>
<div id="app">
<aside id="sidebar" aria-label="側邊欄">
<div class="logo"><span class="mark">🐱</span><span><b>HerdingCats</b><small>貓咪團隊 · 你的 AI 同事們</small></span></div>
<button class="paletteBtn" onclick="openPalette()" aria-label="開啟指令面板">🔍 搜尋 Bot、專案、動作… <kbd>⌘K</kbd></button>
<div id="projectBar"><span>📁 目前專案</span>
<select id="projectSelect" onchange="useProject(this.value)" aria-label="目前專案"></select>
<button class="secondary" onclick="show('projects')" class="secondary">綁定專案</button></div>

<div class="navLabel">工作區</div>
<nav aria-label="主要導覽">
<div class="tabs">
<button aria-label="導覽" id="tab-home" class="on" onclick="show('home')">🏠 首頁</button>
<button aria-label="導覽" id="tab-chat" onclick="show('chat')">💬 對話</button>
<button aria-label="導覽" id="tab-team" onclick="show('team')">👥 團隊協作</button>
<button aria-label="導覽" id="tab-goals" onclick="show('goals')">🎯 目標</button>
<button aria-label="導覽" id="tab-inbox" onclick="show('inbox')">🔔 需要你</button>
<button aria-label="導覽" id="tab-tasks" onclick="show('tasks')">📋 任務</button>
<button aria-label="導覽" id="tab-projects" onclick="show('projects')">📁 專案</button>
<button aria-label="導覽" id="tab-triggers" onclick="show('triggers')">⚡ 觸發器</button>
<button aria-label="導覽" id="tab-artifacts" onclick="show('artifacts')">📦 成果庫</button>
<button aria-label="導覽" id="tab-cost" onclick="show('cost')">💰 成本中心</button>
<button aria-label="導覽" id="tab-settings" onclick="show('settings')">⚙️ 設定</button>
</div>
</nav>
<div class="navLabel">Bot 團隊</div>
<div id="sideRoster"><span class="hint">載入中…</span></div>
<div id="sideFoot">
<div id="health" role="status">載入中…</div>
<div class="sideTools">
<button class="secondary" onclick="toggleTheme()" aria-label="切換深色或淺色模式">🌙 深色</button>
<button class="secondary" onclick="openHelp()" aria-label="鍵盤快捷鍵說明">⌨️ 快捷鍵</button>
</div>
</div>
</aside>
<div id="scrim" onclick="closeSidebar()"></div>
<div id="main">
<div id="topbar">
<button id="menuBtn" class="secondary" onclick="openSidebar()" aria-label="開啟選單">☰</button>
<span id="viewTitle">🏠 首頁</span>
<span style="flex:1"></span>
<button class="secondary" onclick="openPalette()">🔍 搜尋 <kbd>⌘K</kbd></button>
<button class="green" onclick="openWizard()">✨ 新 Bot</button>
</div>
<main>
<div id="welcome" style="display:none">
<h2>👋 歡迎來到貓咪團隊！先連上公司 AI</h2>
<div id="setupLead"><b>第一步：連上 AI</b>
<div id="existingOption" style="display:none;background:#e7f6ef;border-radius:14px;padding:16px;margin:12px 0">
<div style="font-size:21px"><b>✅ 這台電腦已經設定好 Pi 了</b></div>
<div id="existingSummary"></div>
<button class="green" onclick="useExistingDefault()" style="margin:10px 0">使用現有的 Pi 設定（推薦）</button>
<div class="hint">不用填金鑰，也不會修改你的 Pi 設定。</div></div>
<div id="litellmOption"><button onclick="show('settings')" style="margin:10px 0">🔌 設定公司 AI 連線（LiteLLM）</button>
<div class="hint">填公司 LiteLLM 網址和金鑰、選模型，約一分鐘。網址和金鑰通常由公司 IT 提供；金鑰只存在這台電腦，不會上傳或分享。</div></div></div>
<div>1️⃣ 先點你的工作，團隊會自動設定好（不用管 Bot）</div>
<div class="chips" id="presetChips"></div>
<div>2️⃣ 點一個範例，或在下面用中文打你想請 Bot 幫忙的事</div>
<div>3️⃣ 需要你核准時，會出現在「🔔 需要你」，點按鈕就好</div>
<div id="piBanner" style="display:none">ℹ️ 目前是<b>練習模式（DEMO）</b>：Bot 會示範流程，但還不會真的改你的檔案。想啟用真的 Bot，請同事幫你安裝 Pi 並設定好，或完成上面的 AI 連線設定，裝好後重新雙擊開啟就好，不用打任何指令。</div>
<button class="secondary" onclick="dismissWelcome()">知道了，開始用</button>
</div>

<section id="view-home">
<div class="askbox">
<label for="askText" style="font-size:23px;font-weight:700">想請 Bot 團隊幫什麼忙？用中文打就好</label>
<div id="mention">
<textarea id="askText" placeholder="例如：幫我修登入逾時的 bug"></textarea>
<div id="mentionList"></div>
</div>
<div class="chips">
<button class="chip" onclick="chip('幫我修這個 bug：')">🔧 修 bug</button>
<button class="chip" onclick="chip('產生這週的週報')">📰 寫週報</button>
<button class="chip" onclick="chip('查 Jira 有哪些逾期工單')">📋 查 Jira</button>
<button class="chip" onclick="chip('幫我設計一個 API：')">🏗️ 設計 API</button>
<button class="chip" onclick="chip('review 我的 code，找問題')">🔍 review 我的 code</button>
</div>
<div id="attachArea"></div>
<button class="secondary" onclick="document.getElementById('fileInput').click()">📎 附加檔案</button>
<input type="file" id="fileInput" style="display:none">
<button onclick="sendAsk()">送出 ➤</button>
<button class="secondary" onclick="sendChief()">🧭 交給統籌分派</button>
<div class="hint">Enter 送出（中文選字時不會誤送），Shift+Enter 換行。可以拖放檔案或直接貼上圖片。</div>
</div>
<div id="homeBanner"></div>
<h2>Bot 團隊狀態</h2>
<div id="rosterStrip"><span class="hint">載入中…</span></div>
<div class="zones">
<div class="zone"><h3>🔔 需要你決定 <span class="cnt" id="cntNeeds">0</span></h3><div id="zoneNeeds"><div class="hint">載入中…</div></div></div>
<div class="zone"><h3>▶️ 進行中 <span class="cnt" id="cntRunning">0</span></h3><div id="zoneRunning"><div class="hint">載入中…</div></div></div>
<div class="zone"><h3>⏳ 等待中 <span class="cnt" id="cntWaiting">0</span></h3><div id="zoneWaiting"><div class="hint">載入中…</div></div></div>
<div class="zone"><h3>🗓️ 已規劃 <span class="cnt" id="cntPlanned">0</span></h3><div id="zonePlanned"><div class="hint">載入中…</div></div></div>
</div>
<h2>✅ 最近完成</h2>
<div id="recentDone"><div class="hint">載入中…</div></div>
<h2>🌅 今日建議</h2>
<div class="hint">Bot 團隊會主動巡視（只看不動），發現值得處理的事就列在這裡，你點頭才做。</div>
<div id="briefingList"><div class="item">巡視中…</div></div>
<div id="candidateList"></div>
<h2>🎓 學會的技能</h2>
<div class="hint">任務成功後按「存成技能」，下次同類的事一鍵重做，也可以分享給同事。</div>
<div id="skillList"><div class="item">還沒有技能。</div></div>
<h2>Bot 團隊（點一位直接聊）</h2>
<button class="green" onclick="openWizard()" style="margin-bottom:14px">✨ 建立新 Bot（用中文描述就好）</button>
<div class="cards" id="bots"></div>
<h2>團隊群組</h2>
<div class="cards" id="groups"></div>
<h2>📤 分享 / 📥 匯入 Bot</h2>
<div class="item">
<div>把好用的 Bot 分享給同事：點 Bot 卡片上的「分享」，或勾選多位一起分享。分享前會先檢查並移除金鑰、密碼、個人路徑等機密，並列給你看。</div>
<button class="secondary" onclick="shareSelected()">📤 分享勾選的 Bot</button>
<button onclick="document.getElementById('importFile').click()">📥 匯入 Bot</button>
<input type="file" id="importFile" accept=".json,.herdingcats-bot.json" style="display:none">
<div class="dropzone" id="importDrop">把同事給的 <b>.herdingcats-bot.json</b> 檔案拖到這裡，或在下面貼上分享碼</div>
<textarea id="importCode" placeholder="貼上同事給的分享碼（HC-BOT-1: 開頭）"></textarea>
<button class="green" onclick="previewImportCode()">👀 預覽匯入</button>
<div class="hint">匯入前一定先預覽：可以建立新的，或更新現有的（會先自動備份）。</div>
</div>
</section>
<section id="view-chat" style="display:none">
<h2 id="chatTitle">對話</h2>
<div class="item" id="ctxBar" style="display:none"><div id="ctxMeter">🧠 對話記憶載入中…</div>
<div class="row"><button class="secondary" onclick="ctxAct('compact')">🧹 整理記憶</button>
<button class="secondary" onclick="ctxAct('rotate')">🌱 開新段落</button>
<button class="secondary" onclick="ctxAct('temporary')">🕶️ 暫時對話</button>
<button class="secondary" onclick="ctxAct('handoff')">📜 看交接摘要</button></div>
<div class="hint">對話太長 Bot 會變笨：系統會自動清理、整理交接摘要、必要時開新段落，你永遠跟同一位 Bot 聊，不用重新交代。</div>
<div id="ctxResult"></div></div>
<div id="messages"></div>
<div class="progress" id="progress"></div><div id="jobBar"></div><div id="stuckArea"></div>
<div class="askbox">
<textarea id="chatText" placeholder="繼續問，或 @ 某位 Bot 交棒…"></textarea>
<div class="hint">Enter 送出（選字中不會誤送），Shift+Enter 換行，輸入 @ 可以選 Bot。</div>
<button onclick="sendChat()">送出 ➤</button>
</div>
</section>
<section id="view-goals" style="display:none"><h2>🎯 目標模式：交代成果，Bot 自己做到驗收</h2>
<div class="hint">說清楚想要的成果就好。Bot 會先列驗收條件和子任務計畫給你確認，執行中只在需要你決定或超過預算時才找你；完成後逐項附證據驗收。</div>
<div class="item"><label>想要的成果</label>
<textarea id="goalOutcome" placeholder="例如：在這個 Repo 建立登入功能，完成前後端整合、單元測試及 API 文件"></textarea>
<div class="row"><input type="text" id="goalBudget" placeholder="Token 預算（選填，例如 500000）" style="flex:1">
<input type="text" id="goalTime" placeholder="時間上限分鐘（選填）" style="flex:1"></div>
<button class="green" onclick="createGoal()">🎯 建立目標草稿</button>
<div id="goalResult"></div></div>
<div id="goalList"></div></section>
<section id="view-inbox" style="display:none"><h2>🔔 需要你決定的事</h2><div id="inboxList"></div></section>
<section id="view-tasks" style="display:none"><h2>📋 任務</h2><div id="taskList"></div><div id="taskDetail"></div></section>

<section id="view-projects" style="display:none"><h2>📁 專案</h2>
<div class="hint">綁定專案資料夾後，Bot 自動知道在哪工作、會讀專案規範（AGENTS.md / README），改程式時開隔離 worktree 不碰你的工作目錄。</div>
<div class="item"><label>專案資料夾路徑</label>
<input type="text" id="projectPath" placeholder="貼上資料夾路徑，例如 C:\work\my-app 或 /home/you/my-app">
<input type="text" id="projectName" placeholder="專案名稱（選填）">
<div class="dropzone" id="projectDrop">把資料夾拖到這裡，或把路徑貼到上面（瀏覽器拿不到完整路徑時，請在檔案總管複製路徑再貼上）</div>
<button class="green" onclick="addProject()">📁 綁定並設為目前專案</button>
<div id="projectResult"></div></div>
<div class="cards" id="projectList"></div></section>
<section id="view-triggers" style="display:none"><h2>⚡ 觸發器</h2>
<div class="hint">不用開口，事情發生就自動派工。觸發器在<b>網頁介面開著</b>（或 herdingcats watch 執行中）時運作，關閉就停止，不會偷偷常駐。建立後預設停用，先試跑再啟用。</div>
<div class="chips">
<button class="chip" onclick="triggerExample('file')">📄 檔案改了就跑測試並回報</button>
<button class="chip" onclick="triggerExample('jira')">🎫 每天早上整理 Jira</button>
<button class="chip" onclick="triggerExample('git')">🌿 main 有新 commit 就 review</button></div>
<div class="item"><label>名稱</label><input type="text" id="trigName" placeholder="例如：改了就跑測試">
<label>什麼時候觸發</label><select id="trigType" style="font-size:20px;padding:10px;border-radius:12px;width:100%">
<option value="file">📄 檔案變更</option><option value="schedule">⏰ 排程（cron）</option>
<option value="jira">🎫 Jira 新票/更新</option><option value="git">🌿 Git 新 commit/分支</option>
<option value="webhook">🔗 Webhook 通知</option></select>
<label>條件（檔案：*.go；Jira：JQL；Git：分支名；排程填下面 cron）</label>
<input type="text" id="trigCondition" placeholder="*.go">
<label>cron（排程用，例如每天早上 9 點：0 9 * * *）</label>
<input type="text" id="trigCron" placeholder="0 9 * * 1-5">
<label>交給哪位 Bot</label><select id="trigBot" style="font-size:20px;padding:10px;border-radius:12px;width:100%"></select>
<label>任務內容（可用 {{file}} {{ticket}} {{branch}} 變數）</label>
<textarea id="trigPrompt" placeholder="{{file}} 改了，跑測試並回報結果"></textarea>
<button class="green" onclick="createTrigger()">⚡ 建立觸發器（預設停用）</button>
<div id="trigResult"></div></div>
<div id="triggerList"></div>
<h3>最近觸發紀錄</h3><div id="triggerHistory"></div></section>
<section id="view-team" style="display:none"><h2>👥 團隊協作：共享任務板＋平行分工</h2>
<div class="hint">給團隊一個目標，協調者會拆成任務放上共享任務板：獨立的平行進行、相依的等交接。你可以隨時 @某位 Bot 插話調整、暫停或改派。</div>
<div class="askbox">
<label>選擇團隊</label><select id="teamGroup" style="font-size:20px;padding:10px;border-radius:12px;width:100%"></select>
<label>團隊目標（用中文打就好）</label>
<textarea id="teamGoal" placeholder="例如：開發 Airflow DAG 執行狀態監控頁面，前端 Next.js，後端 Spring Boot"></textarea>
<div style="display:flex;gap:12px;flex-wrap:wrap">
<label>平行上限 <input type="text" id="teamParallel" value="3" style="width:80px"></label>
<label>預算 tokens（選填，超過先問你） <input type="text" id="teamBudget" placeholder="例如 200000" style="width:160px"></label>
</div>
<button class="green" onclick="startTeam()">🚀 開始團隊協作</button>
<div id="teamStartResult"></div></div>
<div id="teamRunArea" style="display:none">
<h3 id="teamTitle"></h3>
<div class="chips">
<button class="chip" onclick="teamAct('pause')">⏸️ 暫停</button>
<button class="chip" onclick="teamAct('resume')">▶️ 繼續</button>
<button class="chip" onclick="teamAct('resume',true)">💰 繼續（確認預算）</button>
<button class="chip" onclick="teamAct('cancel')">🛑 取消全部</button>
</div>
<div id="teamWarnings"></div>
<div class="board" id="teamBoard"></div>
<h3>💬 團隊聊天室</h3>
<div id="teamChat"></div>
<textarea id="teamSay" placeholder="@frontend-engineer 表格改成 AG Grid（隨時插話）" style="min-height:64px"></textarea>
<button onclick="sendTeamSay()">送出插話 ➤</button>
<div class="hint">Enter 送出（中文選字時不會誤送）。@某位 Bot 只調整它；不 @ 則是全隊調整；「@bot 新增…」會加一個任務。</div>
<div id="teamSummary"></div></div>
<h3>最近的團隊執行</h3><div id="teamHistory"></div></section>
<section id="view-artifacts" style="display:none"><h2>📦 成果庫：Bot 的工作成果都在這裡</h2>
<div class="hint">Bot 完成任務後成果自動保存、版本化。可以預覽、複製、下載、比較版本、回復舊版，或交給另一位 Bot 審查改進（自動變新版）。</div>
<div id="artifactList"><div class="item">載入中…</div></div>
<div id="artifactDetail"></div></section>
<section id="view-cost" style="display:none"><h2>💰 成本中心：本週額度與用量</h2>
<div id="costBody"><div class="item">載入中…</div></div>
<div class="item"><h3>設定</h3>
<div class="row"><input type="text" id="costQuota" placeholder="每週額度 tokens（例如 5000000）" style="flex:1">
<input type="text" id="costCheap" placeholder="便宜模型名稱（智慧路由用）" style="flex:1"></div>
<div class="row"><input type="text" id="costRateModel" placeholder="費率模型名稱" style="flex:1">
<input type="text" id="costRateUSD" placeholder="每百萬 token 美元（你自己輸入，我們不猜價格）" style="flex:1"></div>
<label><input type="checkbox" id="askChiefDefault"> 之後 ask 預設交給統籌 Chief of Staff 分派</label>
<div class="row"><button class="green" onclick="saveCost(false)">儲存設定</button>
<button onclick="saveCost(true)">⚡ 儲存並套用智慧路由</button>
<button class="secondary" onclick="downloadCSV()">⬇️ 匯出 CSV</button></div>
<div class="hint">金額只來自 provider 回報或你輸入的費率；沒有費率就只顯示 token，不猜價格。估算與實測分開標示。</div></div></section>
<section id="view-settings" style="display:none">
<h2>⚙️ AI 連線設定</h2>
<div id="setupSummary" class="item">載入中…</div>
<div class="wiz"><div class="step" id="existingCard">
<label>✅ 使用現有的 Pi 設定（推薦，已設定好 Pi 的人選這個）</label>
<div id="existingInfo" class="hint">偵測中…</div>
<div id="existingPicker" style="display:none">
<input type="text" id="existingSearch" placeholder="搜尋模型…" oninput="renderExistingModels()">
<div class="modelList" id="existingModelList"></div>
<label>快速/便宜模型（選填）</label>
<input type="text" id="existingCheap" placeholder="provider/模型（選填）">
<label>思考深度</label>
<div class="chips" id="existingThinkingChips">
<button class="chip" data-th="low" onclick="pickExistingThinking(this)">⚡ 快速</button>
<button class="chip" data-th="medium" onclick="pickExistingThinking(this)">⚖️ 平衡</button>
<button class="chip" data-th="high" onclick="pickExistingThinking(this)">🧠 深入</button>
</div>
<button class="green" onclick="saveExisting()">使用這個</button>
<button class="secondary" onclick="saveExistingDefault()">直接用 Pi 預設</button>
<button class="secondary" onclick="refreshExisting()">🔄 重新偵測模型</button>
<div id="existingResult" style="margin-top:12px"></div>
</div></div></div>
<h2>或設定公司 AI 連線（LiteLLM）</h2>
<div class="wiz">
<div class="step"><label>1️⃣ 公司 LiteLLM 網址</label>
<div class="hint">通常由公司 IT 提供，例如 https://litellm.company.com（結尾有沒有 /v1 都可以）</div>
<input type="url" id="setupUrl" placeholder="https://litellm.company.com" autocomplete="off"></div>
<div class="step"><label>2️⃣ API Key（金鑰）</label>
<div class="hint">向公司 IT 索取。只存在這台電腦的 Pi 設定檔，不會上傳、分享或出現在紀錄裡。</div>
<input type="password" id="setupKey" placeholder="貼上金鑰" autocomplete="off">
<button class="secondary" onclick="toggleKey()">👁 顯示/隱藏</button>
<div style="margin-top:12px"><label style="font-weight:400"><input type="checkbox" id="setupInsecure"> 進階：公司憑證有問題時略過驗證</label>
<div class="warn" style="display:none" id="insecureWarn">⚠️ 略過驗證會降低安全性，只在 IT 確認憑證有問題時才勾。</div></div>
<button onclick="testSetup()">🔌 測試連線</button>
<div id="setupTestResult" style="margin-top:12px"></div></div>
<div class="step" id="modelStep" style="display:none"><label>3️⃣ 選擇模型</label>
<input type="text" id="modelSearch" placeholder="搜尋模型…" oninput="renderModels()">
<div class="modelList" id="modelList"></div>
<div class="hint">清單裡沒有想要的？直接打模型名稱：</div>
<input type="text" id="manualModel" placeholder="手動輸入模型名稱（選填）">
<label>快速/便宜模型（選填，簡單任務先用它）</label>
<input type="text" id="cheapModel" placeholder="例如清單裡較小、較快的模型">
<label>思考深度</label>
<div class="chips" id="thinkingChips">
<button class="chip" data-th="low" onclick="pickThinking(this)">⚡ 快速</button>
<button class="chip" data-th="medium" onclick="pickThinking(this)">⚖️ 平衡</button>
<button class="chip" data-th="high" onclick="pickThinking(this)">🧠 深入</button>
</div>
<button class="green" onclick="saveSetup()">💾 儲存設定</button>
<div id="setupSaveResult" style="margin-top:12px"></div></div>
<div class="step" id="doneStep" style="display:none"><label>4️⃣ 完成！</label>
<div id="setupDoneSummary"></div>
<button onclick="testMessage()">💬 送一則測試訊息</button>
<div id="testMsgResult" style="margin-top:12px"></div></div>
</div>
<div class="item"><b>⏳ 耐心程度（Bot 卡住時多快提醒你）</b>
<div class="hint" id="patienceHint">Bot 太久沒消息時會提醒你，並給你一鍵選項（繼續等、輕推、換 Bot 接手、快速模型重跑、中止）。不會自己把 Bot 殺掉。</div>
<div class="chips">
<button class="chip" onclick="setPatience('fast')">🐇 快速提醒</button>
<button class="chip" onclick="setPatience('normal')">⚖️ 一般</button>
<button class="chip" onclick="setPatience('patient')">🐢 耐心</button>
</div><div id="patienceResult"></div></div>
<div class="item"><b>移除設定</b><div class="hint">移除公司 AI 連線與金鑰（會先自動備份 Pi 設定檔）。</div>
<button class="secondary" onclick="removeSetup()">移除公司 AI 連線</button></div>
</section>
</main>

</div>
<aside id="inspector" aria-label="詳情面板">
<div id="inspectorHead"><b id="inspectorTitle">詳情</b>
<button class="secondary" onclick="closeInspector()" aria-label="關閉詳情面板">✕ 關閉</button></div>
<div id="inspectorBody"></div>
</aside>
<div class="overlay" id="paletteOverlay" role="dialog" aria-label="指令面板">
<div class="palette">
<input id="paletteInput" type="text" placeholder="搜尋 Bot、專案、技能、任務或動作…" autocomplete="off" aria-label="指令搜尋">
<div id="paletteList"></div>
</div></div>
<div class="overlay" id="helpOverlay" role="dialog" aria-label="鍵盤快捷鍵">
<div class="helpBox">
<h2 style="margin-top:0">⌨️ 鍵盤快捷鍵</h2>
<table>
<tr><td><kbd>⌘K</kbd> / <kbd>Ctrl K</kbd></td><td>指令面板（搜尋一切）</td></tr>
<tr><td><kbd>?</kbd></td><td>這份說明</td></tr>
<tr><td><kbd>Esc</kbd></td><td>關閉面板／選單</td></tr>
<tr><td><kbd>g</kbd> 後按 <kbd>h</kbd>/<kbd>c</kbd>/<kbd>i</kbd>/<kbd>t</kbd></td><td>跳到首頁／對話／需要你／團隊</td></tr>
<tr><td>需要你頁面 <kbd>j</kbd>/<kbd>k</kbd></td><td>上下選一件事</td></tr>
<tr><td>需要你頁面 <kbd>a</kbd> / <kbd>r</kbd></td><td>核准／拒絕選中的事</td></tr>
<tr><td><kbd>Enter</kbd></td><td>送出（中文選字時不會誤送）</td></tr>
<tr><td><kbd>Shift Enter</kbd></td><td>換行</td></tr>
</table>
<button class="green" onclick="closeHelp()" style="margin-top:16px">知道了</button>
</div></div>
<div class="modal" id="shareModal"><div class="modalbox" id="shareModalBox"></div></div>

<button id="catBtn" aria-label="貓咪小幫手：問使用問題" title="貓咪小幫手，問我任何使用問題喵" onclick="toggleCat()">🐱<span id="catBadge"></span></button>
<div id="catPanel" role="dialog" aria-label="貓咪小幫手">
<div id="catHead"><span class="face">🐱</span><div><b>貓咪小幫手</b><small id="catSub">樂於助人，隨叫隨到喵</small></div>
<button aria-label="關閉貓咪小幫手" onclick="toggleCat(false)">✕</button></div>
<div id="catMsgs"></div>
<div id="catChips"></div>
<div id="catForm"><input id="catInput" placeholder="問我任何使用問題喵…" aria-label="問貓咪小幫手">
<button onclick="catSend()">送出</button></div>
</div>
<div id="toast"></div>
<script>
var token=new URLSearchParams(location.search).get('token')||'';
var currentBot='',currentGroup='',attachments=[],botsCache=[];
function api(path,opts){opts=opts||{};opts.headers=Object.assign({'X-HC-Token':token,'Content-Type':'application/json'},opts.headers||{});
 return fetch('/api/'+path,opts).then(function(r){return r.json()})}
function esc(s){return String(s||'').replace(/[&<>"]/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]})}
function jsa(s){return esc(JSON.stringify(String(s==null?'':s)))}
function show(v){['home','chat','team','goals','inbox','tasks','projects','triggers','artifacts','cost','settings'].forEach(function(x){
 document.getElementById('view-'+x).style.display=(x===v?'block':'none');
 document.getElementById('tab-'+x).className=(x===v?'on':'')});
 if(v==='home')loadHome(); if(v==='team')loadTeam(); if(v==='goals')loadGoals(); if(v==='chat')loadContext(); if(v==='inbox')loadInbox(); if(v==='tasks')loadTasks(); if(v==='projects')loadProjects(); if(v==='triggers')loadTriggers(); if(v==='artifacts')loadArtifacts(); if(v==='cost')loadCost(); if(v==='settings'){loadSetup();loadPatience()} loadHealth()}
function chip(t){var el=document.getElementById('askText');el.value=t;el.focus()}
var healthPending=false,homePending=false;
var needsCount=0;
function setNeedsBadge(n){needsCount=n||0;
 var cb=document.getElementById('catBadge');if(cb){cb.style.display=needsCount>0?'flex':'none';cb.textContent=needsCount}
 var tab=document.getElementById('tab-inbox');
 if(tab)tab.textContent=needsCount>0?('🔔 需要你（'+needsCount+'）'):'🔔 需要你';
 var base=(typeof viewTitles!=='undefined'&&viewTitles[currentView])||'HerdingCats';
 document.title=(needsCount>0?'('+needsCount+') ':'')+base+' · HerdingCats'}
function loadHealth(){if(healthPending)return;healthPending=true;api('health').then(function(h){var el=document.getElementById('health');
 var n=(typeof h.needs_you==='number')?h.needs_you:h.inbox_open;
 setNeedsBadge(n);
 if(n>0){el.className='need';el.textContent='🔔 有 '+n+' 件事需要你，點「需要你」看'}
 else{el.className='';el.textContent='✅ 一切正常，Bot 團隊待命中（'+h.bots+' 位）'}}).catch(function(){}).then(function(){healthPending=false})}
function loadBots(){api('bots').then(function(bots){botsCache=bots;
 document.getElementById('bots').innerHTML=bots.map(function(b){
  return '<div class="card">'+avatarHTML(b.Emoji,b.Color,56)+'<div class="name">'+esc(b.Name)+(b.Tone?' <small>· '+esc(b.Tone)+'</small>':'')+'</div><div class="job">'+esc(b.Description||b.Role)+'</div>'+
  '<div class="row"><button onclick="openChat('+jsa(b.ID)+','+jsa(b.Name)+')">💬 聊聊</button>'+
  '<button class="secondary" onclick="shareBots(['+jsa(b.ID)+'],\'\')">📤 分享</button>'+
  '<button class="secondary" onclick="openBotGrowth('+jsa(b.ID)+')">🧠 個性與記憶</button>'+
  '<button class="secondary" onclick="runEval('+jsa(b.ID)+','+jsa(b.Name)+')">🧪 評測</button>'+
  '<button class="secondary" onclick="openAppearance('+jsa(b.ID)+','+jsa(b.Name)+','+jsa(b.Emoji)+','+jsa((b.Color||'#ffe3cc'))+','+jsa((b.Tone||''))+')">🎨 頭像</button>'+
  '<label style="align-self:center"><input type="checkbox" class="sharePick" value="'+b.ID+'"> 勾選</label></div></div>'}).join('')});
 api('groups').then(function(gs){document.getElementById('groups').innerHTML=(gs||[]).map(function(g){
  return '<div class="card"><div class="emoji">👥</div><div class="name">'+esc(g.name)+'</div><div class="job">'+esc((g.members||[]).join('、'))+'</div>'+
  '<div class="row"><button onclick="openGroup('+jsa(g.id)+','+jsa(g.name)+')">💬 群聊</button>'+
  '<button class="secondary" onclick="shareBots([],'+jsa(g.id)+')">📤 分享群組</button></div></div>'}).join('')})}
function openChat(id,name){currentBot=id;currentGroup='';document.getElementById('chatTitle').textContent='💬 '+name;show('chat');loadContext();document.getElementById('chatText').focus()}
function openGroup(id,name){currentGroup=id;currentBot='';document.getElementById('chatTitle').textContent='👥 '+name;show('chat');document.getElementById('chatText').focus()}
function addBubble(text,who){var d=document.createElement('div');d.className='bubble '+who;d.textContent=text;
 document.getElementById('messages').appendChild(d);d.scrollIntoView()}
var currentJob=null,currentES=null,elapsedTimer=null,jobStartedAt=0,lastSeq=0,userScrolledUp=false;
window.addEventListener('scroll',function(){
 userScrolledUp=(window.innerHeight+window.scrollY)<(document.body.scrollHeight-240)});
function maybeScroll(el){if(!userScrolledUp&&el)el.scrollIntoView({block:'end'})}
function fmtElapsed(sec){if(sec<60)return sec+' 秒';return Math.floor(sec/60)+' 分 '+(sec%60)+' 秒'}
function setProgress(msg){document.getElementById('progress').textContent=msg||''}
function showJobBar(job){
 var bar=document.getElementById('jobBar');
 bar.innerHTML='<div class="jobbar"><span id="elapsed">⏱️ 0 秒</span>'+
 '<button class="secondary" onclick="jobAct(\'steer\')">👉 輕推一下</button>'+
 '<button class="secondary" onclick="jobAct(\'cancel\')">🛑 中止</button></div>';
 jobStartedAt=Date.now();
 clearInterval(elapsedTimer);
 elapsedTimer=setInterval(function(){
  var el=document.getElementById('elapsed');
  if(el)el.textContent='⏱️ '+fmtElapsed(Math.floor((Date.now()-jobStartedAt)/1000))},1000)}
function hideJobBar(){clearInterval(elapsedTimer);document.getElementById('jobBar').innerHTML=''}
function stuckBanner(job,ev){
 var area=document.getElementById('stuckArea');
 var opts=botsCache.filter(function(b){return b.ID!==job.bot}).map(function(b){
  return '<option value="'+b.ID+'">'+esc(b.Name)+'</option>'}).join('');
 area.innerHTML='<div class="stuck"><b>'+esc(ev.label)+'</b><div>'+
 '<button class="green" onclick="jobAct(\'wait\')">👌 繼續等</button>'+
 '<button onclick="jobAct(\'steer\')">👉 輕推一下</button>'+
 '<select id="switchBot">'+opts+'</select>'+
 '<button onclick="jobAct(\'switch\')">🔀 換 Bot 接手</button>'+
 '<button onclick="jobAct(\'cheap\')">⚡ 換快速模型重跑</button>'+
 '<button class="secondary" onclick="jobAct(\'cancel\')">🛑 中止</button></div></div>';
 maybeScroll(area)}
function jobAct(action){
 if(!currentJob)return;
 var body={action:action};
 if(action==='switch'){var sel=document.getElementById('switchBot');body.bot=sel?sel.value:''}
 api('jobs/'+currentJob.id+'/action',{method:'POST',body:JSON.stringify(body)}).then(function(r){
  if(r.error){addBubble('⚠️ '+r.error,'bot');return}
  document.getElementById('stuckArea').innerHTML='';
  if((action==='switch'||action==='cheap'||action==='retry')&&r.job){
   addBubble('🔀 已交給 '+(r.job.label||r.job.bot)+' 接手，之前的進度有帶過去。','bot');
   followJob(r.job,'')}
  loadHealth()})}
function followJob(job,prefixText){
 currentJob=job;lastSeq=0;
 if(currentES){currentES.close();currentES=null}
 var bubble=document.createElement('div');bubble.className='bubble bot';
 bubble.textContent=prefixText||'';
 document.getElementById('messages').appendChild(bubble);
 maybeScroll(bubble);showJobBar(job);setProgress('🤔 思考中…');
 var url='/api/jobs/'+job.id+'/events?token='+encodeURIComponent(token);
 var es=new EventSource(url);currentES=es;
 function onEv(e){
  var ev;try{ev=JSON.parse(e.data)}catch(x){return}
  if(ev.seq)lastSeq=ev.seq;
  if(ev.type==='text'){bubble.textContent+=ev.text;maybeScroll(bubble)}
  else if(ev.type==='tool'||ev.type==='status'){if(ev.label)setProgress(ev.label)}
  else if(ev.type==='notice'){stuckBanner(currentJob,ev);setProgress(ev.label)}
  else if(ev.type==='done'||ev.type==='error'){
   es.close();currentES=null;hideJobBar();
   document.getElementById('stuckArea').innerHTML='';
   if(ev.type==='error')bubble.textContent+='\n❌ '+(ev.text||'出錯了');
   if(ev.status==='cancelled')setProgress('🛑 已中止');
   else if(ev.label&&ev.label.indexOf('需要你')>=0)setProgress('🔔 需要你核准（看「需要你」）');
   else setProgress(ev.type==='error'?'❌ 出錯了':'✅ 完成');
   api('jobs/'+job.id).then(function(r){
    /* Same non-streaming fallback as the cat panel: no text events means
       an empty bubble unless we fill it from the job's partial_text. */
    if(r.job&&r.job.partial_text&&(!bubble.textContent||bubble.textContent===(prefixText||'')))
     bubble.textContent=(prefixText||'')+r.job.partial_text;
    if(r.job&&r.job.mentions)addBubble('已自動交棒給 '+r.job.mentions+' 位 Bot。','bot');
    if(r.job&&(r.job.status==='interrupted'||r.job.status==='error')){
     document.getElementById('stuckArea').innerHTML='<div class="stuck"><b>這個工作沒有完成。</b><div>'+
     '<button class="green" onclick="jobAct(\'retry\')">🔁 重新試一次</button>'+
     '<button onclick="jobAct(\'cheap\')">⚡ 換快速模型重跑</button></div></div>'}
    loadHealth();
    if(r.job&&r.job.task_id&&ev.type==='done'){
     var fb=document.createElement('div');fb.className='row';
     fb.innerHTML='<button class="secondary" onclick="feedback('+jsa(r.job.bot_id)+','+jsa(r.job.task_id)+',\'up\')">👍 做得好</button>'+
     '<button class="secondary" onclick="feedback('+jsa(r.job.bot_id)+','+jsa(r.job.task_id)+',\'down\')">👎 不太對</button>'+
     '<button class="secondary" onclick="teachSkill('+jsa(r.job.task_id)+')">🎓 存成技能</button>';
     document.getElementById('messages').appendChild(fb);maybeScroll(fb)}
    loadBriefing()})}}
 ['text','tool','status','notice','done','error','heartbeat'].forEach(function(t){
  es.addEventListener(t,onEv)});
 es.onerror=function(){/* EventSource auto-reconnects with Last-Event-ID */}}
function doSend(text,chief){show('chat');addBubble(text,'me');setProgress('🤔 思考中…');
 var body={text:text,bot:currentBot,group:currentGroup,attachments:attachments,chief:!!chief};attachments=[];
 document.getElementById('attachArea').innerHTML='';
 api('jobs',{method:'POST',body:JSON.stringify(body)}).then(function(r){
  if(r.error||!r.job){setProgress('');addBubble('出錯了：'+(r.error||'未知錯誤'),'bot');return}
  var prefix=r.routed_to?('（交給 '+r.routed_to+'）\n'):'';
  followJob(r.job,prefix);
 }).catch(function(e){setProgress('');addBubble('連線出問題，請確認 HerdingCats 視窗還開著。','bot')})}
function setPatience(v){api('settings/patience',{method:'POST',body:JSON.stringify({patience:v})}).then(function(r){
 document.getElementById('patienceResult').innerHTML=r.error?esc(r.error):'✅ 耐心程度：'+esc(r.label)})}
function loadPatience(){api('settings/patience').then(function(r){
 var el=document.getElementById('patienceHint');
 if(el&&r.label)el.textContent='目前：'+r.label+'（沒消息 '+r.idle_seconds+' 秒提醒、單一步驟超過 '+Math.round(r.tool_seconds/60)+' 分鐘提醒、總共超過 '+Math.round(r.total_seconds/60)+' 分鐘升級）。不會自己把 Bot 殺掉。'})}
function reattachJobs(){api('jobs').then(function(jobs){
 var running=(jobs||[]).filter(function(j){return j.status==='running'});
 var interrupted=(jobs||[]).filter(function(j){return j.status==='interrupted'});
 if(running.length){var j=running[running.length-1];
  show('chat');addBubble('（接回進行中的工作：'+j.objective+'）','bot');
  followJob(j,j.partial_text||'')}
 else if(interrupted.length){var j2=interrupted[interrupted.length-1];
  show('chat');currentJob=j2;
  addBubble('⚠️ 上次的工作被中斷了（伺服器重新啟動）：'+j2.objective+(j2.partial_text?'\n已產出：'+j2.partial_text:''),'bot');
  document.getElementById('stuckArea').innerHTML='<div class="stuck"><b>要重新試一次嗎？</b><div>'+
  '<button class="green" onclick="jobAct(\'retry\')">🔁 重新試一次</button>'+
  '<button onclick="jobAct(\'cheap\')">⚡ 換快速模型重跑</button></div></div>'}})}
function sendAsk(){var el=document.getElementById('askText');var t=el.value.trim();if(!t)return;el.value='';currentBot='';currentGroup='';doSend(t)}
function sendChat(){var el=document.getElementById('chatText');var t=el.value.trim();if(!t)return;el.value='';doSend(t)}
function loadInbox(){api('inbox').then(function(cards){cards=cards||[];
 var el=document.getElementById('inboxList');
 setNeedsBadge(cards.length);
 if(!cards.length){el.innerHTML='<div class="item">✅ 沒有需要你決定的事，安心喝杯茶。</div>';return}
 el.innerHTML=cards.map(function(c){
  var meta=[c.bot_name,c.status_zh].filter(Boolean).join(' · ');
  var acts='';
  if(c.kind==='candidate'){
   acts='<button class="green" onclick="candActInbox(this,'+jsa(c.id)+',\'approve\')">✅ 記住</button>'+
   '<button class="secondary" onclick="candActInbox(this,'+jsa(c.id)+',\'reject\')">✖ 不要記</button>'}
  else{
   acts='<button class="green" onclick="inboxAct(this,'+jsa(c.id)+',\'approve\')">✅ 核准</button>'+
   '<button class="secondary" onclick="inboxAct(this,'+jsa(c.id)+',\'reject\')">✖ 拒絕</button>'+
   '<button class="secondary" onclick="inboxAnswer('+jsa(c.id)+')">💬 回答</button>'}
  return '<div class="item"><b>'+esc(c.emoji||'')+' '+esc(c.title)+'</b>'+
  (meta?'<div class="hint">'+esc(meta)+'</div>':'')+
  '<div>'+esc(c.body)+'</div>'+acts+'</div>'}).join('')})}
function candActInbox(btn,id,act){if(btn){btn.disabled=true;btn.textContent='⏳ 處理中…'}
 api('growth/candidates/'+id,{method:'POST',body:JSON.stringify({action:act})}).then(function(r){
  toast(r.error?'❌ '+esc(r.error):(act==='approve'?'🧠 已記住':'已略過，不記這條'));
  loadInbox();setTimeout(loadHealth,300)}).catch(function(){toast('❌ 連線出問題');loadInbox()})}
function inboxAct(btn,id,act){if(btn){btn.disabled=true;btn.textContent='⏳ 處理中…'}
 api('inbox/'+id+'/'+act,{method:'POST',body:'{}'}).then(function(r){
  toast(r.error?'❌ '+esc(r.error):esc(r.message||'✅ 處理好了'));
  loadInbox();setTimeout(loadHealth,300)}).catch(function(){toast('❌ 連線出問題');loadInbox()})}
function inboxAnswer(id){var t=prompt('你的回答：');if(!t)return;
 api('inbox/'+id+'/answer',{method:'POST',body:JSON.stringify({answer:t})}).then(function(r){
  toast(r.error?'❌ '+esc(r.error):esc(r.message||'✅ 已回答，Bot 執行中'));loadInbox();setTimeout(loadHealth,300)})}
var statusMap={Completed:'✅ 完成',Running:'⚙️ 工作中',Queued:'⏳ 排隊中',WaitingForHuman:'🔔 需要你核准',Failed:'❌ 失敗',Cancelled:'已取消',Verifying:'🔍 驗證中',Paused:'⏸️ 暫停'};
function loadTasks(){api('tasks').then(function(tasks){var el=document.getElementById('taskList');
 if(!tasks||!tasks.length){el.innerHTML='<div class="item">還沒有任務，在首頁問第一件事吧。</div>';return}
 el.innerHTML=tasks.slice().reverse().map(function(t){
  return '<div class="item" onclick="taskDetail('+jsa(t.id)+')" style="cursor:pointer"><b>'+(statusMap[t.status]||t.status)+'</b> '+esc(t.bot_id)+'：'+esc(t.objective)+'</div>'}).join('')})}
function taskDetail(id){api('tasks/'+id).then(function(r){var t=r.task;
 document.getElementById('taskDetail').innerHTML='<div class="item"><b>'+esc(t.objective)+'</b><div>狀態：'+(statusMap[t.status]||t.status)+'　證據：'+esc(r.evidence_label)+'</div><div style="white-space:pre-wrap">'+esc(t.result||t.error||'')+'</div>'+(r.diff?'<pre>'+esc(r.diff)+'</pre>':'')+'</div>'})}
// Chinese IME safety: Enter sends ONLY when not composing.
function imeSafeEnter(el,sendFn){
 var composing=false;
 el.addEventListener('compositionstart',function(){composing=true});
 el.addEventListener('compositionend',function(){composing=false});
 el.addEventListener('keydown',function(e){
  if(e.key==='Enter'&&!e.shiftKey&&!composing&&!e.isComposing&&e.keyCode!==229){
   e.preventDefault();sendFn()}})}
imeSafeEnter(document.getElementById('askText'),sendAsk);
imeSafeEnter(document.getElementById('chatText'),sendChat);
// @mention autocomplete
var askEl=document.getElementById('askText'),mentionList=document.getElementById('mentionList');
askEl.addEventListener('input',function(){
 var m=askEl.value.match(/@([a-z0-9_-]*)$/);
 if(!m){mentionList.style.display='none';return}
 var q=m[1];var hits=botsCache.filter(function(b){return b.ID.indexOf(q)===0});
 if(!hits.length){mentionList.style.display='none';return}
 mentionList.innerHTML=hits.map(function(b){return '<div data-bot="'+b.ID+'">'+b.Emoji+' '+esc(b.Name)+'（@'+b.ID+'）</div>'}).join('');
 mentionList.style.display='block';
 Array.prototype.forEach.call(mentionList.children,function(d){d.onclick=function(){
  askEl.value=askEl.value.replace(/@([a-z0-9_-]*)$/,'@'+d.getAttribute('data-bot')+' ');
  mentionList.style.display='none';askEl.focus()}})});
// file attach: button, drag-drop, paste (with image preview)
function uploadFile(file){var fd=new FormData();fd.append('file',file);
 fetch('/api/upload',{method:'POST',headers:{'X-HC-Token':token},body:fd})
 .then(function(r){return r.json()}).then(function(r){
  if(r.path){attachments.push(r.path);
   var d=document.createElement('div');d.textContent='📎 已附加：'+r.name;
   document.getElementById('attachArea').appendChild(d);
   if(file.type&&file.type.indexOf('image')===0){var img=document.createElement('img');
    img.className='preview';img.src=URL.createObjectURL(file);
    document.getElementById('attachArea').appendChild(img)}}})}
document.getElementById('fileInput').addEventListener('change',function(e){
 if(e.target.files[0])uploadFile(e.target.files[0])});
document.addEventListener('dragover',function(e){e.preventDefault()});
document.addEventListener('drop',function(e){e.preventDefault();
 var f=e.dataTransfer.files[0];if(!f)return;
 if(/\.herdingcats-bot\.json$/.test(f.name)||/\.json$/.test(f.name)){readImportFile(f)}else{uploadFile(f)}});
document.addEventListener('paste',function(e){
 var items=(e.clipboardData||{}).items||[];
 for(var i=0;i<items.length;i++){if(items[i].kind==='file'){uploadFile(items[i].getAsFile())}}});
function loadWelcome(){api('welcome').then(function(w){
 if(!w.show)return;
 document.getElementById('welcome').style.display='block';
 if(w.demo)document.getElementById('piBanner').style.display='block';
 if(w.ai_configured)document.getElementById('setupLead').innerHTML='✅ AI 連線已設定好（'+(w.ai_source==='existing-pi'?'沿用現有的 Pi 設定':'公司 LiteLLM')+'），可以開始了！';
 else if(w.existing_pi&&w.existing_pi.configured){
  document.getElementById('existingOption').style.display='block';
  document.getElementById('existingSummary').textContent='偵測到：'+(w.existing_pi.summary||'已設定');}
 document.getElementById('presetChips').innerHTML=(w.presets||[]).map(function(p){
  return '<button class="chip" onclick="usePreset('+jsa(p.Name)+',this)">'+esc(p.Label)+'</button>'}).join('')})}
function usePreset(name,btn){btn.textContent='設定中…';
 api('preset',{method:'POST',body:JSON.stringify({name:name})}).then(function(r){
  btn.textContent=r.ok?'✅ 設定好了！往下打字開始':'出錯了，再點一次';
  loadBots();loadHealth()})}
function dismissWelcome(){api('welcome/dismiss',{method:'POST',body:'{}'}).then(function(){
 document.getElementById('welcome').style.display='none'})}

var setupModels=[],setupThinking='medium',setupConfigured=false;
var existingModels=[],existingThinking='medium';
function useExistingDefault(){
 api('setup/use-existing',{method:'POST',body:JSON.stringify({use_pi_default:true})}).then(function(r){
  if(r.ok){document.getElementById('setupLead').innerHTML='✅ 已沿用現有的 Pi 設定，可以開始了！';loadHealth()}
  else alert(r.error||'出錯了')})}
function pickExistingThinking(btn){existingThinking=btn.getAttribute('data-th');
 Array.prototype.forEach.call(document.getElementById('existingThinkingChips').children,function(b){b.style.borderColor=''});
 btn.style.borderColor='#e8762d'}
function renderExistingModels(){
 var q=(document.getElementById('existingSearch').value||'').toLowerCase();
 var hits=existingModels.filter(function(m){return (m.provider+'/'+m.id).toLowerCase().indexOf(q)>=0});
 var el=document.getElementById('existingModelList');
 if(!existingModels.length){el.innerHTML='<div style="padding:12px">沒有偵測到模型清單，可以直接按「直接用 Pi 預設」。</div>';return}
 if(!hits.length){el.innerHTML='<div style="padding:12px">找不到符合的模型。</div>';return}
 var html='',prov='';
 hits.forEach(function(m){
  if(m.provider!==prov){prov=m.provider;html+='<div style="padding:10px 12px 2px"><b>'+esc(prov)+'</b></div>'}
  html+='<label><input type="radio" name="existingModel" value="'+esc(m.provider+'/'+m.id)+'"'+(m.default?' checked':'')+'> '+esc(m.id)+(m.default?' ⭐ Pi 預設':'')+(m.context?'（context '+esc(m.context)+'）':'')+'</label>'});
 el.innerHTML=html;
 if(!document.querySelector('input[name=existingModel]:checked')){
  var first=document.querySelector('input[name=existingModel]');if(first)first.checked=true}}
function saveExisting(){
 var sel=document.querySelector('input[name=existingModel]:checked');
 var el=document.getElementById('existingResult');
 if(!sel){el.innerHTML='<div class="errbox">請先選一個模型，或按「直接用 Pi 預設」。</div>';return}
 var parts=sel.value.split('/');
 api('setup/use-existing',{method:'POST',body:JSON.stringify({provider:parts[0],model:parts.slice(1).join('/'),
  cheap_model:document.getElementById('existingCheap').value.trim(),thinking:existingThinking})})
 .then(function(r){el.innerHTML=r.ok?'<div class="okbox">✅ 已沿用現有的 Pi 設定：'+esc(sel.value)+'（Pi 設定檔沒有被修改）</div>'
  :'<div class="errbox">❌ '+esc(r.error)+'</div>';loadSetup();loadHealth()})}
function saveExistingDefault(){
 api('setup/use-existing',{method:'POST',body:JSON.stringify({use_pi_default:true})}).then(function(r){
  document.getElementById('existingResult').innerHTML=r.ok?'<div class="okbox">✅ 已沿用 Pi 預設模型。</div>':'<div class="errbox">❌ '+esc(r.error)+'</div>';
  loadSetup();loadHealth()})}
function refreshExisting(){
 document.getElementById('existingInfo').textContent='重新偵測中…';
 api('setup/refresh-models',{method:'POST',body:'{}'}).then(function(){loadSetup()})}

function toggleKey(){var el=document.getElementById('setupKey');el.type=(el.type==='password'?'text':'password')}
document.getElementById('setupInsecure').addEventListener('change',function(e){
 document.getElementById('insecureWarn').style.display=e.target.checked?'block':'none'});
function pickThinking(btn){setupThinking=btn.getAttribute('data-th');
 Array.prototype.forEach.call(document.getElementById('thinkingChips').children,function(b){b.style.borderColor=''});
 btn.style.borderColor='#e8762d'}
function loadSetup(){api('setup').then(function(s){setupConfigured=s.configured;
 var el=document.getElementById('setupSummary');
 var ex=s.existing||{};
 existingModels=ex.models||[];
 var info=document.getElementById('existingInfo');
 if(ex.configured){
  info.innerHTML='偵測到現有的 Pi 設定：'+esc(ex.default_provider?('預設 '+ex.default_provider+'/'+ex.default_model+'，'):'')+
   existingModels.length+' 個模型'+(ex.auth_providers&&ex.auth_providers.length?('，已登入 '+esc(ex.auth_providers.join('、'))):'')+
   (ex.parse_partial?'（清單可能不完整）':'')+'。選一個模型按「使用這個」，不用填金鑰。';
  document.getElementById('existingPicker').style.display='block';renderExistingModels();
  if(s.existing_selection&&s.existing_selection.cheap_model)
   document.getElementById('existingCheap').value=(s.existing_selection.cheap_provider?s.existing_selection.cheap_provider+'/':'')+s.existing_selection.cheap_model;
 }else if(ex.installed){
  info.textContent='有安裝 Pi，但還沒設定 provider/model。可以先在 Pi 裡設定好再回來，或用下面的公司 LiteLLM。';
 }else{
  info.textContent='這台電腦還沒安裝 Pi。請同事協助安裝，或先用下面的公司 LiteLLM 設定。';
 }
 if(s.source==='existing-pi'){
  var sel=s.existing_selection||{};
  el.innerHTML='✅ 目前來源：<b>現有的 Pi 設定</b><br>'+(sel.use_pi_default?'模型：直接用 Pi 預設':'模型：<b>'+esc(sel.provider+'/'+sel.model)+'</b>')+
   '<br><span class="hint">想換模型在下面選；想改用公司 LiteLLM 往下填。</span>'}
 else if(s.configured){el.innerHTML='✅ 目前來源：<b>公司 LiteLLM</b><br>已設定：<b>'+esc(s.base_url)+'</b><br>模型：<b>'+esc(s.model)+'</b>'+
  (s.cheap_model?'（快速模型 '+esc(s.cheap_model)+'）':'')+'<br>金鑰：'+esc(s.key_masked)+'（只存在這台電腦）'+
  '<br><button class="secondary" onclick="retestSetup()">🔌 重新測試連線</button> <span id="retestResult"></span>'}
 else{el.innerHTML='尚未選擇 AI 連線。已設定好 Pi 的話選上面那張卡（一鍵沿用）；不然照下面步驟設定公司 LiteLLM。'}
 if(s.base_url)document.getElementById('setupUrl').value=s.base_url;
 if(s.key_set)document.getElementById('setupKey').placeholder='已設定（'+s.key_masked+'），留空保留原本金鑰';
 if(s.cheap_model)document.getElementById('cheapModel').value=s.cheap_model;
 if(s.insecure){document.getElementById('setupInsecure').checked=true;
  document.getElementById('insecureWarn').style.display='block'}
 if(s.model)document.getElementById('manualModel').value=s.model;
 setupThinking=s.thinking||'medium';
 Array.prototype.forEach.call(document.getElementById('thinkingChips').children,function(b){
  if(b.getAttribute('data-th')===setupThinking)b.style.borderColor='#e8762d'});
})}
function retestSetup(){var el=document.getElementById('retestResult');el.textContent='測試中…';
 api('setup/test',{method:'POST',body:JSON.stringify({url:document.getElementById('setupUrl').value,
  key:document.getElementById('setupKey').value,insecure:document.getElementById('setupInsecure').checked})})
 .then(function(r){el.textContent=r.ok?('✅ 連線正常，找到 '+r.models.length+' 個模型'):('❌ '+r.error)})}
function testSetup(){var el=document.getElementById('setupTestResult');el.innerHTML='連線測試中…';
 api('setup/test',{method:'POST',body:JSON.stringify({url:document.getElementById('setupUrl').value,
  key:document.getElementById('setupKey').value,insecure:document.getElementById('setupInsecure').checked})})
 .then(function(r){
  if(!r.ok){el.innerHTML='<div class="errbox">❌ '+esc(r.error)+'</div>';return}
  setupModels=r.models||[];
  el.innerHTML='<div class="okbox">✅ 連線成功！找到 '+setupModels.length+' 個模型，請在下面選一個。</div>';
  document.getElementById('modelStep').style.display='block';renderModels();
  document.getElementById('modelStep').scrollIntoView()})
 .catch(function(){el.innerHTML='<div class="errbox">❌ 連線出問題，請確認 HerdingCats 視窗還開著。</div>'})}
function renderModels(){var q=(document.getElementById('modelSearch').value||'').toLowerCase();
 var hits=setupModels.filter(function(m){return m.id.toLowerCase().indexOf(q)>=0});
 var el=document.getElementById('modelList');
 if(!setupModels.length){el.innerHTML='<div style="padding:12px">伺服器沒有回傳模型清單，請在下面手動輸入模型名稱。</div>';return}
 if(!hits.length){el.innerHTML='<div style="padding:12px">找不到符合的模型，換個關鍵字試試。</div>';return}
 el.innerHTML=hits.map(function(m,i){
  return '<label><input type="radio" name="setupModel" value="'+esc(m.id)+'"'+(i===0?' checked':'')+'> '+esc(m.id)+(m.recommended?' ⭐ 推薦':'')+'</label>'}).join('')}
function chosenModel(){var manual=document.getElementById('manualModel').value.trim();
 var sel=document.querySelector('input[name=setupModel]:checked');
 return manual||(sel?sel.value:'')}
function saveSetup(){var model=chosenModel();var el=document.getElementById('setupSaveResult');
 if(!model){el.innerHTML='<div class="errbox">請先選一個模型，或手動輸入模型名稱。</div>';return}
 api('setup/save',{method:'POST',body:JSON.stringify({url:document.getElementById('setupUrl').value,
  key:document.getElementById('setupKey').value,model:model,
  cheap_model:document.getElementById('cheapModel').value.trim(),thinking:setupThinking,
  insecure:document.getElementById('setupInsecure').checked})})
 .then(function(r){
  if(!r.ok){el.innerHTML='<div class="errbox">❌ '+esc(r.error)+'</div>';return}
  document.getElementById('setupKey').value='';
  el.innerHTML='<div class="okbox">✅ 設定已儲存。</div>';
  document.getElementById('doneStep').style.display='block';
  document.getElementById('setupDoneSummary').innerHTML='網址：<b>'+esc(r.base_url)+'</b><br>模型：<b>'+esc(r.model)+'</b><br>金鑰：'+esc(r.key_masked);
  document.getElementById('doneStep').scrollIntoView();loadSetup();loadHealth()})}
function testMessage(){var el=document.getElementById('testMsgResult');el.textContent='送出測試訊息中…';
 api('setup/test-message',{method:'POST',body:JSON.stringify({model:chosenModel()})})
 .then(function(r){el.innerHTML=r.ok?('<div class="okbox">✅ 模型回覆：「'+esc(r.reply)+'」可以開始用了！</div>')
  :('<div class="errbox">❌ '+esc(r.error)+'</div>')})}
function removeSetup(){if(!confirm('確定要移除公司 AI 連線和金鑰嗎？'))return;
 api('setup/remove',{method:'POST',body:'{}'}).then(function(){loadSetup();loadHealth();
  document.getElementById('doneStep').style.display='none';
  document.getElementById('modelStep').style.display='none'})}

// ---------- Bot 分享 / 匯入 ----------
var shareReq=null,importContent='';
function toast(html){var t=document.getElementById('toast');t.innerHTML=html;t.style.display='block';
 clearTimeout(t._timer);t._timer=setTimeout(function(){t.style.display='none'},12000)}
function closeModal(){document.getElementById('shareModal').style.display='none'}
function openModal(html){document.getElementById('shareModalBox').innerHTML=html;
 document.getElementById('shareModal').style.display='block'}
function redactionHTML(rs){if(!rs||!rs.length)return '<div class="okbox">🛡️ 去敏檢查：沒有發現機密或個人資料。</div>';
 return '<div class="warn"><b>🛡️ 以下內容已移除／未匯出：</b><ul>'+rs.map(function(r){
  return '<li>['+esc(r.field)+'] '+esc(r.kind)+'：'+esc(r.detail)+' ×'+r.count+'</li>'}).join('')+'</ul></div>'}
function shareSelected(){var ids=Array.prototype.map.call(
 document.querySelectorAll('.sharePick:checked'),function(c){return c.value});
 if(!ids.length){toast('先勾選要分享的 Bot，再按「分享勾選的 Bot」。');return}
 shareBots(ids,'')}
function shareBots(ids,groupId){shareReq={bot_ids:ids,group_id:groupId,author:''};
 api('bot-share/preview',{method:'POST',body:JSON.stringify(shareReq)}).then(function(r){
  if(r.error){toast('❌ '+esc(r.error));return}
  var bots=r.bots.map(function(b){return '<li>🤖 <b>'+esc(b.name)+'</b>（'+esc(b.id)+'）模型 '+esc(b.model||'繼承')+'、提示詞 '+b.prompt_chars+' 字</li>'}).join('');
  var grp=r.group?'<li>👥 群組 <b>'+esc(r.group.name)+'</b>（成員 '+esc((r.group.members||[]).join('、'))+'）</li>':'';
  openModal('<h2>📤 分享預覽</h2><ul>'+bots+grp+'</ul>'+
   '<p><b>會分享：</b>'+esc((r.included||[]).join('、'))+'</p>'+
   '<p><b>不會分享：</b>'+esc((r.excluded||[]).join('、'))+'</p>'+redactionHTML(r.redactions)+
   '<label>你的顯示名稱（選填，讓同事知道誰分享的）</label>'+
   '<input type="text" id="shareAuthor" placeholder="例如：小明">'+
   '<div class="chips"><button class="green" onclick="confirmShare()">✅ 確認分享</button>'+
   '<button class="secondary" onclick="closeModal()">取消</button></div>')})}
function confirmShare(){shareReq.author=document.getElementById('shareAuthor').value.trim();
 api('bot-share/export',{method:'POST',body:JSON.stringify(shareReq)}).then(function(r){
  if(r.error){toast('❌ '+esc(r.error));return}
  window._shareFile=r;
  openModal('<h2>✅ 分享檔準備好了</h2><p>檔案：<b>'+esc(r.filename)+'</b></p>'+
   '<div class="chips"><button onclick="downloadShare()">⬇️ 下載分享檔</button>'+
   '<button class="green" onclick="copyShareCode()">📋 複製分享碼</button>'+
   '<button class="secondary" onclick="closeModal()">完成</button></div>'+
   '<div class="hint">下載的檔案或分享碼貼給同事都可以。同事在 HerdingCats 按「匯入 Bot」拖放檔案或貼上分享碼，先預覽再建立/更新。</div>'+
   '<textarea readonly onclick="this.select()">'+esc(r.code)+'</textarea>')})}
function downloadShare(){var r=window._shareFile;
 var a=document.createElement('a');
 a.href=URL.createObjectURL(new Blob([r.content],{type:'application/json'}));
 a.download=r.filename;a.click();toast('✅ 已下載 '+esc(r.filename))}
function copyShareCode(){var code=window._shareFile.code;
 if(navigator.clipboard&&navigator.clipboard.writeText){
  navigator.clipboard.writeText(code).then(function(){toast('✅ 分享碼已複製，貼給同事就好')},
   function(){toast('複製失敗，請手動選取下方文字複製')})}
 else{toast('請手動選取下方文字複製')}}
function readImportFile(file){var rd=new FileReader();
 rd.onload=function(){importContent=String(rd.result||'');previewImport()};
 rd.readAsText(file)}
function previewImportCode(){importContent=document.getElementById('importCode').value.trim();
 if(!importContent){toast('先貼上分享碼，或拖放分享檔進來。');return}
 previewImport()}
function previewImport(){api('bot-import/preview',{method:'POST',body:JSON.stringify({content:importContent})})
 .then(function(r){
  if(r.error){openModal('<h2>📥 匯入預覽</h2><div class="errbox">❌ '+esc(r.error)+'</div>'+
   '<div class="chips"><button class="secondary" onclick="closeModal()">關閉</button></div>');return}
  var bots=r.bots.map(function(p){var b=p.brief;
   var h='<li>🤖 <b>'+esc(b.name)+'</b>（'+esc(b.id)+'）模型 '+esc(b.model||'繼承')+'、思考 '+esc(b.thinking||'')+'、提示詞 '+b.prompt_chars+' 字';
   if(p.eval_cases){h+='<br>🧪 附 '+p.eval_cases+' 個評測案例'+(p.last_eval?('，分享者上次結果 ✅'+p.last_eval.passed+' ❌'+p.last_eval.failed+' 👀'+(p.last_eval.manual||0)+'（'+esc(p.last_eval.mode)+'）'):'')}
   if(p.exists){h+='<br>本機已有同 id 的 Bot，差異：<ul>'+(p.diff||[]).map(function(d){
     return '<li>'+esc(d)+'</li>'}).join('')+'</ul>'}
   return h+'</li>'}).join('');
  var grp=r.group?'<p>👥 群組 <b>'+esc(r.group.name)+'</b>（成員 '+esc((r.group.members||[]).join('、'))+'）'+
   ((r.group_diff&&r.group_diff.length)?'<br>差異：'+esc(r.group_diff.join('；')):'')+'</p>':'';
  var warns=(r.warnings||[]).map(function(w){return '<div class="warn">⚠️ '+esc(w)+'</div>'}).join('');
  openModal('<h2>📥 匯入預覽</h2><p>校驗碼 ✓'+(r.author?'　分享者：'+esc(r.author):'')+'</p><ul>'+bots+'</ul>'+grp+warns+
   redactionHTML(r.redactions)+
   '<p class="hint">匯入後信任等級為 supervised（需要核准），不會建立排程；你的記憶與本機設定不會被動到。</p>'+
   '<div id="verifyResult"></div>'+
   '<div class="chips"><button class="secondary" onclick="verifyPack()">🧪 在本機驗證</button>'+
   '<button class="green" onclick="applyImport(\'create\')">➕ 建立新的 Bot</button>'+
   '<button onclick="applyImport(\'update\')">🔄 更新現有 Bot（先備份）</button>'+
   '<button class="secondary" onclick="closeModal()">取消</button></div>')})}
function applyImport(mode){api('bot-import/apply',{method:'POST',body:JSON.stringify({content:importContent,mode:mode})})
 .then(function(r){
  if(r.error){toast('❌ '+esc(r.error));return}
  closeModal();loadBots();loadHealth();
  var res=r.result,html='✅ '+esc(res.message);
  if(res.first_bot_id){html+='<button onclick="openChat('+jsa(res.first_bot_id)+','+jsa(res.first_bot_name||res.first_bot_id)+')">💬 使用這個 Bot</button>'}
  if(res.updated&&res.updated.length){html+='<button onclick="restoreBackup('+jsa(res.updated[0])+')">↩️ 還原備份</button>'}
  toast(html)})}
function restoreBackup(botId){api('bot-import/restore',{method:'POST',body:JSON.stringify({bot_id:botId})})
 .then(function(r){if(r.error){toast('❌ '+esc(r.error));return}
  loadBots();toast('✅ '+esc(r.message))})}
document.getElementById('importFile').addEventListener('change',function(e){
 if(e.target.files[0])readImportFile(e.target.files[0])});
var importDrop=document.getElementById('importDrop');
importDrop.addEventListener('dragover',function(e){e.preventDefault();importDrop.style.background='#fff1e2'});
importDrop.addEventListener('dragleave',function(){importDrop.style.background='#fff'});
importDrop.addEventListener('drop',function(e){e.preventDefault();importDrop.style.background='#fff';
 if(e.dataTransfer.files[0])readImportFile(e.dataTransfer.files[0])});
document.getElementById('shareModal').addEventListener('click',function(e){
 if(e.target===this)closeModal()});

function loadProjects(){api('projects').then(function(r){
 var sel=document.getElementById('projectSelect');
 sel.innerHTML='<option value="">（未綁定）</option>'+r.projects.map(function(p){
  return '<option value="'+p.id+'"'+(p.current?' selected':'')+'>'+esc(p.name)+(p.pinned?' 📌':'')+'</option>'}).join('');
 document.getElementById('projectList').innerHTML=r.projects.length?r.projects.map(function(p){
  var meta=(p.git?'🌿 Git '+esc(p.branch||'')+(p.dirty?'（有未提交變更）':''):'📁 一般資料夾')+
   ((p.stack&&p.stack.length)?' · '+esc(p.stack.join('、')):'')+(p.has_agents?' · 有 AGENTS.md':'')+(p.has_readme?' · 有 README':'');
  return '<div class="card"><div class="name">'+(p.current?'👉 ':'')+esc(p.name)+(p.pinned?' 📌':'')+'</div>'+
  '<div class="job">'+esc(p.path)+'<br>'+meta+'</div><div class="row">'+
  '<button onclick="useProject('+jsa(p.id)+')">設為目前專案</button>'+
  '<button class="secondary" onclick="projectAct('+jsa(p.id)+',\'pin\')">'+(p.pinned?'取消釘選':'📌 釘選')+'</button>'+
  '<button class="secondary" onclick="projectNote('+jsa(p.id)+')">📝 加筆記</button>'+
  '<button class="secondary" onclick="projectAct('+jsa(p.id)+',\'remove\')">解除綁定</button></div></div>'}).join('')
 :'<div class="hint">還沒有綁定專案。把專案資料夾路徑貼到上面，按綁定就好。</div>'})}
function addProject(){var path=document.getElementById('projectPath').value.trim();
 if(!path){toast('請先貼上專案資料夾路徑');return}
 api('projects',{method:'POST',body:JSON.stringify({path:path,name:document.getElementById('projectName').value.trim()})})
 .then(function(r){if(r.error){toast('❌ '+esc(r.error));return}
  document.getElementById('projectResult').textContent=r.message;loadProjects();toast('✅ '+esc(r.message))})}
function useProject(id){if(!id)return;api('projects/'+id+'/use',{method:'POST',body:'{}'}).then(function(){loadProjects();loadHealth()})}
function projectAct(id,act){api('projects/'+id+'/'+act,{method:'POST',body:'{}'}).then(function(){loadProjects()})}
function projectNote(id){var t=prompt('專案筆記（Bot 之後會看到）：');if(!t)return;
 api('projects/'+id+'/note',{method:'POST',body:JSON.stringify({note:t})}).then(function(){toast('📝 已記下');loadProjects()})}
var pd=document.getElementById('projectDrop');
pd.addEventListener('dragover',function(e){e.preventDefault()});
pd.addEventListener('drop',function(e){e.preventDefault();
 var txt=e.dataTransfer.getData('text');
 if(txt){document.getElementById('projectPath').value=txt.trim();addProject()}
 else toast('瀏覽器拿不到資料夾完整路徑，請在檔案總管複製路徑後貼到上面欄位')});
function triggerExample(kind){
 if(kind==='file'){setTrig('改了就跑測試','file','*.go','','{{file}} 改了，跑測試並回報結果')}
 if(kind==='jira'){setTrig('早上整理 Jira','schedule','','0 9 * * 1-5','整理我的 Jira 待辦，列出今天最重要的三件')}
 if(kind==='git'){setTrig('main 新 commit 就 review','git','main','','main 有新 commit {{commit}}，review 這次變更並回報風險')}}
function setTrig(name,type,cond,cron,prompt){
 document.getElementById('trigName').value=name;document.getElementById('trigType').value=type;
 document.getElementById('trigCondition').value=cond;document.getElementById('trigCron').value=cron;
 document.getElementById('trigPrompt').value=prompt}
function loadTriggers(){api('triggers').then(function(r){
 var botSel=document.getElementById('trigBot');
 if(botsCache.length)botSel.innerHTML=botsCache.map(function(b){
  return '<option value="'+b.ID+'">'+esc(b.Name)+'（'+b.ID+'）</option>'}).join('');
 document.getElementById('triggerList').innerHTML=r.triggers.length?r.triggers.map(function(t){
  return '<div class="item"><b>'+(t.enabled?'▶️':'⏸️')+' '+esc(t.name)+'</b> ['+esc(t.type)+'] → '+esc(t.bot_id||t.group_id)+
  '<div class="hint">條件：'+esc(t.condition||'（預設）')+' · 冷卻 '+t.cooldown_sec+' 秒 · 每日上限 '+t.max_runs_per_day+' 次'+
  (t.last_result?' · 上次：'+esc(t.last_result):'')+(t.last_error?' · '+esc(t.last_error):'')+'</div>'+
  '<div class="row" style="display:flex;gap:8px;flex-wrap:wrap;margin-top:8px">'+
  '<button onclick="triggerAct('+jsa(t.id)+','+jsa((t.enabled?'disable':'enable'))+')">'+(t.enabled?'⏸️ 停用':'▶️ 啟用')+'</button>'+
  '<button class="secondary" onclick="triggerAct('+jsa(t.id)+',\'test\')">🧪 試跑</button>'+
  '<button class="secondary" onclick="triggerAct('+jsa(t.id)+',\'remove\')">刪除</button></div></div>'}).join('')
 :'<div class="hint">還沒有觸發器。點上面範例，改一改就能建立。</div>';
 document.getElementById('triggerHistory').innerHTML=(r.runs||[]).slice().reverse().map(function(x){
  return '<div class="item">['+esc(x.status)+'] '+esc(x.reason)+' '+esc(x.detail||'')+'</div>'}).join('')||'<div class="hint">還沒有紀錄</div>'})}
function createTrigger(){var body={name:document.getElementById('trigName').value.trim(),
 type:document.getElementById('trigType').value,condition:document.getElementById('trigCondition').value.trim(),
 cron:document.getElementById('trigCron').value.trim(),bot_id:document.getElementById('trigBot').value,
 prompt:document.getElementById('trigPrompt').value.trim(),enabled:false};
 api('triggers',{method:'POST',body:JSON.stringify(body)}).then(function(r){
  if(r.error){toast('❌ '+esc(r.error));return}
  var msg=r.message;if(r.webhook_token_once)msg+=' Webhook token（只顯示一次）：'+r.webhook_token_once;
  document.getElementById('trigResult').textContent=msg;loadTriggers();toast('✅ '+esc(r.message))})}
function triggerAct(id,act){api('triggers/'+id+'/'+act,{method:'POST',body:'{}'}).then(function(r){
 if(r.error){toast('❌ '+esc(r.error));return}
 if(r.message)toast('✅ '+esc(r.message));loadTriggers()})}


// ---- Bot growth: briefing, memory, skills ----
function loadBriefing(){api('growth/briefing').then(function(r){
 var el=document.getElementById('briefingList');
 var ss=r.suggestions||[];
 el.innerHTML=ss.length?ss.map(function(s){
  return '<div class="item"><b>'+esc(s.title)+'</b><div>為什麼：'+esc(s.why)+'</div>'+
  (s.evidence?'<div class="hint">證據：'+esc(s.evidence)+'</div>':'')+
  '<div class="hint">建議交給 '+esc(s.bot_id)+'：'+esc(s.prompt)+'</div>'+
  '<button class="green" onclick="suggApprove('+jsa(s.id)+')">✅ 就這樣做</button>'+
  '<button class="secondary" onclick="suggAct('+jsa(s.id)+',\'snooze\')">⏰ 稍後</button>'+
  '<button class="secondary" onclick="suggAct('+jsa(s.id)+',\'dismiss\')">✖ 忽略</button></div>'}).join('')
  :'<div class="item">✅ 目前沒發現需要處理的事。</div>';
 var cs=r.candidates||[];var cel=document.getElementById('candidateList');
 cel.innerHTML=cs.length?'<h3>🧠 待確認記憶（Bot 想記住這些，你點頭才算）</h3>'+cs.map(function(c){
  return '<div class="item"><b>'+esc(c.bot_id)+'</b>：'+esc(c.fact)+
  (c.supersedes?'<div class="warn">⚠️ 會取代舊記憶：'+esc(c.supersedes)+'</div>':'')+
  '<button class="green" onclick="candAct('+jsa(c.id)+',\'approve\')">✅ 記住</button>'+
  '<button class="secondary" onclick="candAct('+jsa(c.id)+',\'reject\')">✖ 不要記</button></div>'}).join(''):''})}
function suggAct(id,act){api('growth/suggestions/'+id+'/'+act,{method:'POST',body:'{}'}).then(loadBriefing)}
function suggApprove(id){api('growth/suggestions/approve',{method:'POST',body:JSON.stringify({id:id})}).then(function(r){
 if(r.job){show('chat');addBubble('🌅 開始處理今日建議…','me');followJob(r.job,'')}else toast('❌ '+(r.error||'失敗'))})}
function candAct(id,act){api('growth/candidates/'+id,{method:'POST',body:JSON.stringify({action:act})}).then(function(){loadBriefing();loadInbox();setTimeout(loadHealth,300);toast(act==='approve'?'🧠 已記住':'已略過')})}
function feedback(bot,task,verdict){var corr='';
 if(verdict==='down'){corr=prompt('哪裡不對？寫一句，Bot 以後會避開：');if(!corr)return}
 api('growth/feedback',{method:'POST',body:JSON.stringify({bot:bot,task_id:task,verdict:verdict,correction:corr})})
 .then(function(r){toast(r.error?'❌ '+r.error:'🧠 謝謝回饋，Bot 學起來了');loadBriefing()})}
function openBotGrowth(id){api('bots/'+id+'/growth').then(function(r){
 var box=document.getElementById('shareModalBox');
 box.innerHTML='<h3>🧠 '+esc(r.name)+' 的個性與記憶</h3>'+
 '<label>個性與職責（SOUL）</label><textarea id="soulText" style="min-height:140px">'+esc(r.soul)+'</textarea>'+
 '<button onclick="soulSave('+jsa(id)+')">💾 儲存個性</button>'+
 '<h4>記得的事（'+(r.memories||[]).length+'）</h4>'+
 ((r.memories||[]).map(function(m){return '<div class="item">'+esc(m)+
  ' <button class="secondary" onclick="memForget('+jsa(id)+',this)" data-fact="'+esc(m)+'">🗑️ 忘記</button></div>'}).join('')||'<div class="item">還沒有記憶。</div>')+
 '<input type="text" id="memNew" placeholder="教它記住一件事，例如：週報一律用繁體中文">'+
 '<button class="green" onclick="memAdd('+jsa(id)+')">➕ 記住這件事</button>'+
 '<button class="secondary" onclick="memUndo('+jsa(id)+')">↩️ 還原上次記憶變更</button>'+
 '<button class="secondary" onclick="closeModal()">關閉</button>';
 document.getElementById('shareModal').style.display='flex'})}
function soulSave(id){api('bots/'+id+'/growth/soul',{method:'POST',body:JSON.stringify({soul:document.getElementById('soulText').value})}).then(function(r){toast(r.error?'❌ '+r.error:'✅ 個性已更新')})}
function memAdd(id){var v=document.getElementById('memNew').value.trim();if(!v)return;
 api('bots/'+id+'/growth/memory',{method:'POST',body:JSON.stringify({fact:v})}).then(function(r){
  toast(r.error?'❌ '+r.error:(r.superseded?'✅ 已更新記憶（取代舊的）':'🧠 記住了'));openBotGrowth(id)})}
function memForget(id,btn){api('bots/'+id+'/growth/forget',{method:'POST',body:JSON.stringify({text:btn.getAttribute('data-fact')})}).then(function(){openBotGrowth(id)})}
function memUndo(id){api('bots/'+id+'/growth/undo',{method:'POST',body:'{}'}).then(function(r){toast(r.error?'❌ '+r.error:'↩️ 已還原');openBotGrowth(id)})}
var skillDraft=null;
function teachSkill(taskId){api('skills/teach',{method:'POST',body:JSON.stringify({task_id:taskId})}).then(function(r){
 if(r.error){toast('❌ '+r.error);return}skillDraft=r.draft;
 var box=document.getElementById('shareModalBox');
 box.innerHTML='<h3>🎓 存成技能</h3><label>技能名稱</label><input type="text" id="skName" value="'+esc(skillDraft.name)+'">'+
 '<label>什麼時候用</label><input type="text" id="skWhen" value="'+esc(skillDraft.when_to_use)+'">'+
 '<label>步驟（可以改）</label><textarea id="skSteps" style="min-height:160px">'+esc(skillDraft.steps)+'</textarea>'+
 '<label>怎麼驗證</label><input type="text" id="skVerify" value="'+esc(skillDraft.verification)+'">'+
 '<button class="green" onclick="saveSkillDraft()">💾 存成技能</button>'+
 '<button class="secondary" onclick="closeModal()">取消</button>';
 document.getElementById('shareModal').style.display='flex'})}
function saveSkillDraft(){skillDraft.name=document.getElementById('skName').value;
 skillDraft.when_to_use=document.getElementById('skWhen').value;
 skillDraft.steps=document.getElementById('skSteps').value;
 skillDraft.verification=document.getElementById('skVerify').value;
 api('skills/save',{method:'POST',body:JSON.stringify(skillDraft)}).then(function(r){
  closeModal();toast(r.error?'❌ '+r.error:'🎓 技能已存好');loadSkills()})}
function loadSkills(){api('skills').then(function(ss){var el=document.getElementById('skillList');
 el.innerHTML=(ss&&ss.length)?ss.map(function(sk){
  return '<div class="item"><b>🎓 '+esc(sk.name)+'</b> <span class="hint">v'+sk.version+'・執行 '+(sk.runs||0)+' 次（成功 '+(sk.success||0)+'）</span>'+
  '<div class="hint">'+esc(sk.when_to_use)+'</div>'+
  '<button class="green" onclick="runSkillUI('+jsa(sk.id)+')">▶️ 執行</button>'+
  '<button class="secondary" onclick="shareSkillUI('+jsa(sk.id)+')">📤 分享技能</button></div>'}).join('')
  :'<div class="item">還沒有技能。任務成功後按「存成技能」。</div>'})}
function runSkillUI(id){toast('🎓 執行技能中…');
 api('skills/'+id+'/run',{method:'POST',body:'{}'}).then(function(r){
  toast(r.error?'❌ '+r.error:esc(r.message||'🎓 技能執行中'));setTimeout(loadSkills,3000)})}
function shareSkillUI(id){api('bot-share/export',{method:'POST',body:JSON.stringify({skill_ids:[id]})}).then(function(r){
 if(r.error){toast('❌ '+r.error);return}
 var box=document.getElementById('shareModalBox');
 box.innerHTML='<h3>📤 分享技能</h3><div class="hint">已去敏檢查。把分享碼貼給同事，同事按「匯入 Bot」貼上就好。</div>'+
 '<textarea readonly style="min-height:120px">'+esc(r.code)+'</textarea>'+
 '<button onclick="navigator.clipboard&&navigator.clipboard.writeText(this.previousElementSibling.value);toast(\'📋 已複製\')">📋 複製分享碼</button>'+
 '<button class="secondary" onclick="closeModal()">關閉</button>';
 document.getElementById('shareModal').style.display='flex'})}


// ---- Bot 首頁四區 + 建立 Bot 精靈 ----
var homeTimer=null;
function avatarHTML(emoji,color,size){return '<span class="avatar" style="background:'+esc(color||'#ffe3cc')+';width:'+(size||44)+'px;height:'+(size||44)+'px;font-size:'+Math.round((size||44)*0.55)+'px">'+esc(emoji||'🤖')+'</span>'}
function homeCard(c){
 var acts='';
 (c.actions||[]).forEach(function(act){
  if(act==='approve'&&c.kind==='inbox')acts+='<button class="green" onclick="homeInbox(this,'+jsa(c.id)+',\'approve\')">✅ 核准</button>';
  else if(act==='reject'&&c.kind==='inbox')acts+='<button class="secondary" onclick="homeInbox(this,'+jsa(c.id)+',\'reject\')">✖ 拒絕</button>';
  else if(act==='answer'&&c.kind==='inbox')acts+='<button class="secondary" onclick="homeAnswer('+jsa(c.id)+')">💬 回答</button>';
  else if(act==='approve'&&c.kind==='candidate')acts+='<button class="green" onclick="candAct('+jsa(c.id)+',\'approve\');setTimeout(loadHome,400)">✅ 記住</button>';
  else if(act==='reject'&&c.kind==='candidate')acts+='<button class="secondary" onclick="candAct('+jsa(c.id)+',\'reject\');setTimeout(loadHome,400)">✖ 不要記</button>';
  else if(act==='view'&&c.job_id)acts+='<button onclick="homeViewJob('+jsa(c.job_id)+')">👀 看進度</button>';
  else if(act==='view'&&c.task_id)acts+='<button class="secondary" onclick="show(\'tasks\');taskDetail('+jsa(c.task_id)+')">👀 看任務</button>';
  else if(act==='cancel'&&c.job_id)acts+='<button class="secondary" onclick="homeJobAct('+jsa(c.job_id)+',\'cancel\')">🛑 中止</button>';
  else if(act==='cancel'&&c.task_id)acts+='<button class="secondary" onclick="homeTaskAct('+jsa(c.task_id)+',\'cancel\')">🛑 取消</button>';
  else if(act==='retry'&&c.job_id)acts+='<button class="green" onclick="homeJobAct('+jsa(c.job_id)+',\'retry\')">🔁 重試</button>';
  else if(act==='retry'&&c.task_id)acts+='<button class="green" onclick="homeTaskAct('+jsa(c.task_id)+',\'retry\')">🔁 重試</button>';
  else if(act==='open-bot'&&c.bot_id)acts+='<button class="secondary" onclick="openChat('+jsa(c.bot_id)+','+jsa(c.bot_name||c.bot_id)+')">💬 找它聊聊</button>';
 });
 var meta=[c.bot_name,c.status_zh,c.progress,c.next_run_zh].filter(Boolean).join(' · ');
 return '<div class="homecard">'+avatarHTML(c.emoji,c.color,44)+'<div class="homebody"><b>'+esc(c.title)+'</b>'+
  (meta?'<div class="hint">'+esc(meta)+'</div>':'')+
  (c.body?'<div>'+esc(c.body)+'</div>':'')+
  (acts?'<div class="row">'+acts+'</div>':'')+'</div></div>'}
function renderZone(id,cards,empty){
 document.getElementById(id).innerHTML=(cards&&cards.length)?cards.map(homeCard).join(''):'<div class="hint">'+empty+'</div>'}
function loadHome(){if(homePending)return;homePending=true;api('home').then(function(h){
 if(!h||h.error)return;
 document.getElementById('homeBanner').textContent=(h.health&&h.health.banner)||'';
 document.getElementById('cntNeeds').textContent=h.counts.needs_you;
 document.getElementById('cntRunning').textContent=h.counts.running;
 document.getElementById('cntWaiting').textContent=h.counts.waiting;
 document.getElementById('cntPlanned').textContent=h.counts.planned;
 renderZone('zoneNeeds',h.needs_you,'✅ 沒有需要你決定的事，安心喝杯茶。');
 renderZone('zoneRunning',h.running,'目前沒有 Bot 在忙。在上面打一句話派工吧。');
 renderZone('zoneWaiting',h.waiting,'沒有排隊或卡住的任務。');
 renderZone('zonePlanned',h.planned,'還沒有排程、巡邏或觸發器。建立 Bot 時可以一起規劃（預設停用）。');
 document.getElementById('recentDone').innerHTML=(h.recent_done&&h.recent_done.length)?h.recent_done.map(homeCard).join(''):'<div class="hint">還沒有完成的任務，第一件完成後會出現在這裡。</div>';
 document.getElementById('rosterStrip').innerHTML=(h.bots||[]).map(function(b){
  var dot=b.state==='busy'?'🟠 忙碌中':(b.state==='needs-you'?'🔴 需要你':'🟢 閒置');
  return '<button class="roster" onclick="openChat('+jsa(b.id)+','+jsa(b.name)+')" title="'+esc(b.detail||'')+'">'+avatarHTML(b.emoji,b.color,36)+'<span><b>'+esc(b.name)+'</b><br><small>'+dot+'</small></span></button>'}).join('');
 setNeedsBadge(h.counts.needs_you);
}).catch(function(){}).then(function(){homePending=false})}
function homeInbox(btn,id,act){if(btn){btn.disabled=true;btn.textContent='⏳ 處理中…'}
 api('inbox/'+id+'/'+act,{method:'POST',body:'{}'}).then(function(r){
 toast(r.error?'❌ '+esc(r.error):esc(r.message||'✅ 處理好了'));
 loadHome();setTimeout(loadHealth,300);loadInbox()}).catch(function(){toast('❌ 連線出問題');loadHome()})}
function homeAnswer(id){var t=prompt('你的回答：');if(!t)return;
 api('inbox/'+id+'/answer',{method:'POST',body:JSON.stringify({answer:t})}).then(function(r){
 toast(r.error?'❌ '+esc(r.error):esc(r.message||'✅ 已回答，Bot 執行中'));loadHome();setTimeout(loadHealth,300)})}
function homeViewJob(id){show('chat');addBubble('👀 看這個工作的進度…','me');followJob({id:id},'')}
function homeJobAct(id,act){api('jobs/'+id+'/action',{method:'POST',body:JSON.stringify({action:act})}).then(function(r){
 if(r.error){toast('❌ '+esc(r.error));return}
 if(act==='retry'&&r.job){show('chat');followJob(r.job,'')}
 else toast('✅ 已送出');setTimeout(loadHome,600)})}
function homeTaskAct(id,act){api('home/action',{method:'POST',body:JSON.stringify({kind:'task',id:id,action:act})}).then(function(r){
 if(r.error){toast('❌ '+esc(r.error));return}
 toast('✅ '+esc(r.message||'好了'));
 if(r.job){show('chat');followJob(r.job,'')}
 setTimeout(loadHome,600)})}

// ---- 建立 Bot 精靈 ----
var wizDraft=null,wizAnswers={},wizStep=1;
function openWizard(){wizDraft=null;wizAnswers={};wizStep=1;
 api('bot-wizard/templates').then(function(r){
  var chips=(r.chips||[]).map(function(c){return '<button class="chip" onclick="wizChip(this)">'+esc(c)+'</button>'}).join('');
  var tpl=(r.templates||[]).map(function(b){return '<button class="chip" onclick="wizFromTemplate('+jsa(b.ID)+','+jsa(b.Name)+')">'+esc(b.Emoji)+' '+esc(b.Name)+'</button>'}).join('');
  var mine=(r.bots||[]).map(function(b){return '<button class="chip" onclick="wizFromTemplate('+jsa(b.ID)+','+jsa(b.Name)+')">'+esc(b.Emoji)+' '+esc(b.Name)+'（複製）</button>'}).join('');
  openModal('<h2>✨ 建立新 Bot</h2><div class="hint">第 1 步，共 3 步：用中文描述工作就好，不用寫程式。</div>'+
   '<label style="font-weight:700">想請這位 Bot 做什麼？</label>'+
   '<textarea id="wizDesc" placeholder="例如：幫我盯 Airflow 有沒有失敗的 DAG，失敗先通知我"></textarea>'+
   '<div class="chips">'+chips+'</div>'+
   '<button class="green" style="width:100%" onclick="wizDraftGen()">下一步：回答幾個問題 ➤</button>'+
   '<h3>或從範本 / 複製現有 Bot 開始</h3><div class="chips">'+tpl+mine+'</div>'+
   '<button class="secondary" onclick="closeModal()">取消</button>');
  var el=document.getElementById('wizDesc');el.focus();
  imeSafeEnter(el,function(){wizDraftGen()});
 })}
function wizChip(btn){document.getElementById('wizDesc').value=btn.textContent;document.getElementById('wizDesc').focus()}
function wizDraftGen(){var desc=document.getElementById('wizDesc').value.trim();
 if(!desc){toast('先描述一下工作，例如「幫我盯 Airflow 失敗」');return}
 api('bot-wizard/draft',{method:'POST',body:JSON.stringify({description:desc})}).then(function(r){
  if(r.error){toast('❌ '+esc(r.error));return}
  wizDraft=r.draft;wizAnswers={};wizStep=2;wizRenderQuestions()})}
function wizRenderQuestions(){var d=wizDraft;
 var qs=d.questions.map(function(q){
  var opts=q.options.map(function(o){
   var sel=(wizAnswers[q.id]||q.default)===o.value;
   return '<button class="optbtn'+(sel?' on':'')+'" onclick="wizPick('+jsa(q.id)+','+jsa(o.value)+',this)"><b>'+esc(o.label)+'</b>'+(o.desc?'<br><small>'+esc(o.desc)+'</small>':'')+'</button>'}).join('');
  return '<div class="wizq"><div style="font-weight:700;font-size:21px">'+esc(q.question)+'</div>'+(q.why?'<div class="hint">'+esc(q.why)+'</div>':'')+'<div class="optgrid">'+opts+'</div></div>'}).join('');
 openModal('<h2>'+esc(d.emoji)+' '+esc(d.name)+'（'+esc(d.intent_label)+'）</h2>'+
  '<div class="hint">第 2 步，共 3 步：點大按鈕回答就好，全部可以跳過用預設。</div>'+
  '<div class="item">'+esc(d.purpose)+'</div>'+qs+
  '<div class="chips"><button class="green" onclick="wizPreview()">下一步：預覽 ➤</button>'+
  '<button class="secondary" onclick="wizPreview()">⏭️ 全部跳過用預設</button>'+
  '<button class="secondary" onclick="openWizard()">↩️ 重新描述</button></div>')}
function wizPick(qid,val,btn){wizAnswers[qid]=val;
 var grid=btn.parentNode;Array.prototype.forEach.call(grid.children,function(b){b.className='optbtn'});
 btn.className='optbtn on'}
function wizCollect(){var d=wizDraft;if(!d)return d;
 var g=function(id){var el=document.getElementById(id);return el?el.value.trim():''};
 if(document.getElementById('wizName')){d.name=g('wizName')||d.name;d.id=g('wizId')||d.id;
  d.soul=document.getElementById('wizSoul').value;d.purpose=g('wizPurpose')||d.purpose}
 d.answers=wizAnswers;return d}
function wizPreview(){wizCollect();var d=wizDraft;wizStep=3;
 var avatars=d.avatar_choices.map(function(e){return '<button class="chip'+(e===d.emoji?' onchip':'')+'" style="font-size:26px" onclick="wizSetEmoji('+jsa(e)+',this)">'+e+'</button>'}).join('');
 var colors=d.color_choices.map(function(c){return '<button class="colorbtn'+(c===d.color?' oncolor':'')+'" style="background:'+c+'" onclick="wizSetColor('+jsa(c)+',this)" aria-label="顏色"></button>'}).join('');
 var tones=d.tone_choices.map(function(t){return '<button class="chip'+(t===d.tone?' onchip':'')+'" onclick="wizSetTone('+jsa(t)+',this)">'+t+'</button>'}).join('');
 var auto='';
 if(d.patrol)auto+='<div>🗓️ '+esc(d.patrol.description)+'</div>';
 if(d.trigger)auto+='<div>🗓️ '+esc(d.trigger.description)+'</div>';
 openModal('<h2>👀 預覽：它之後就長這樣</h2><div class="hint">第 3 步，共 3 步：可以改名字、頭像、個性，試跑看看再建立。</div>'+
  '<div class="card" style="margin:12px 0"><span id="wizAvatar">'+avatarHTML(d.emoji,d.color,56)+'</span>'+
  '<div class="name" id="wizCardName">'+esc(d.name)+'</div><div class="job">'+esc(d.purpose)+'</div>'+
  '<div class="hint">語氣 '+esc(d.tone)+' · 思考深度 '+esc(d.thinking)+' · 技能 '+esc((d.skills||[]).join('、'))+(d.group_name?' · 適合加入 '+esc(d.group_name):'')+'</div>'+auto+'</div>'+
  (d.duplicate?'<div class="warn">⚠️ 代號 '+esc(d.id)+' 已被使用，建議改用 <b>'+esc(d.suggested_id)+'</b>（下面已幫你填好，也可以自己改）。</div>':'')+
  '<label>名字</label><input type="text" id="wizName" value="'+esc(d.name)+'" oninput="document.getElementById(\'wizCardName\').textContent=this.value">'+
  '<label>代號（英文小寫，建立後用來 @ 它）</label><input type="text" id="wizId" value="'+esc(d.duplicate?d.suggested_id:d.id)+'">'+
  '<label>職責一句話</label><input type="text" id="wizPurpose" value="'+esc(d.purpose)+'">'+
  '<label>頭像</label><div class="chips">'+avatars+'</div>'+
  '<label>頭像底色</label><div class="chips">'+colors+'</div>'+
  '<label>說話風格</label><div class="chips">'+tones+'</div>'+
  '<label>個性與職責（SOUL，可以直接改）</label><textarea id="wizSoul" style="min-height:150px;font-size:17px">'+esc(d.soul)+'</textarea>'+
  '<label>範例任務（試跑用）</label><input type="text" id="wizExample" value="'+esc((d.examples||[])[0]||'')+'">'+
  '<label style="font-weight:400"><input type="checkbox" id="wizAuto" checked> 一起建立建議的排程/巡邏（預設停用，你啟用才跑）</label>'+
  '<div class="chips"><button onclick="wizTestDrive()">🧪 試跑範例任務</button>'+
  '<button class="green" onclick="wizCreate(\'\')">✅ 建立這位 Bot</button>'+
  '<button class="secondary" onclick="wizRenderQuestions()">↩️ 上一步</button></div>'+
  '<div id="wizResult"></div>')}
function wizSetEmoji(e,btn){wizDraft.emoji=e;document.getElementById('wizAvatar').innerHTML=avatarHTML(e,wizDraft.color,56)}
function wizSetColor(c,btn){wizDraft.color=c;document.getElementById('wizAvatar').innerHTML=avatarHTML(wizDraft.emoji,c,56)}
function wizSetTone(t,btn){wizDraft.tone=t;wizAnswers.tone=t;
 Array.prototype.forEach.call(btn.parentNode.children,function(b){b.className='chip'});btn.className='chip onchip'}
function wizTestDrive(){var d=wizCollect();var task=document.getElementById('wizExample').value.trim();
 api('bot-wizard/test-drive',{method:'POST',body:JSON.stringify({draft:d,task:task})}).then(function(r){
  if(r.error){toast('❌ '+esc(r.error));return}
  closeModal();show('chat');addBubble('🧪 試跑「'+d.name+'」：'+task,'me');
  if(r.demo)addBubble('（練習模式 DEMO：示範流程，不花 token）','bot');
  followJob(r.job,'')})}
function wizCreate(mode){var d=wizCollect();
 var auto=document.getElementById('wizAuto');
 api('bot-wizard/create',{method:'POST',body:JSON.stringify({draft:d,mode:mode,with_automation:!!(auto&&auto.checked)})}).then(function(r){
  if(r.duplicate){document.getElementById('wizResult').innerHTML='<div class="warn">⚠️ '+esc(r.error)+'</div>'+
   '<div class="chips"><button class="green" onclick="wizUseSuggested('+jsa(r.suggested_id)+')">用 '+esc(r.suggested_id)+' 建立</button></div>';return}
  if(r.error){toast('❌ '+esc(r.error));return}
  closeModal();loadBots();loadHome();loadHealth();
  toast(esc(r.message)+((r.automation&&r.automation.length)?' '+esc(r.automation.join('；')):'')+
   '<button onclick="openChat('+jsa(r.bot.id)+','+jsa(r.bot.name)+')">💬 跟它聊聊</button>')})}
function wizUseSuggested(id){document.getElementById('wizId').value=id;wizCreate('')}
function wizFromTemplate(srcId,srcName){
 openModal('<h2>✨ 從「'+esc(srcName)+'」開始</h2><div class="hint">複製一位現有 Bot，改名字和頭像就是你的了。</div>'+
  '<label>新名字</label><input type="text" id="cloneName" value="'+esc(srcName)+'（我的版）">'+
  '<label>代號（英文小寫，留空自動產生）</label><input type="text" id="cloneId" placeholder="例如 my-reviewer">'+
  '<label>頭像 emoji</label><input type="text" id="cloneEmoji" placeholder="🦊">'+
  '<label>說話風格</label><div class="chips" id="cloneTones">'+
  ['專業','親切','簡潔','幽默'].map(function(t){return '<button class="chip" onclick="wizCloneTone='+jsa(t)+';Array.prototype.forEach.call(this.parentNode.children,function(b){b.className=\'chip\'});this.className=\'chip onchip\'">'+t+'</button>'}).join('')+'</div>'+
  '<div class="chips"><button class="green" onclick="wizClone('+jsa(srcId)+',\'\')">✅ 建立</button>'+
  '<button class="secondary" onclick="openWizard()">↩️ 回精靈</button></div><div id="wizResult"></div>')}
var wizCloneTone='';
function wizClone(srcId,mode){
 var body={source_id:srcId,new_id:document.getElementById('cloneId').value.trim(),
  name:document.getElementById('cloneName').value.trim(),
  emoji:document.getElementById('cloneEmoji').value.trim(),tone:wizCloneTone,mode:mode};
 api('bot-wizard/clone',{method:'POST',body:JSON.stringify(body)}).then(function(r){
  if(r.duplicate){document.getElementById('wizResult').innerHTML='<div class="warn">⚠️ '+esc(r.error)+'</div>'+
   '<div class="chips"><button class="green" onclick="document.getElementById(\'cloneId\').value='+jsa(r.suggested_id)+';wizClone('+jsa(srcId)+',\'\')">用 '+esc(r.suggested_id)+' 建立</button></div>';return}
  if(r.error){toast('❌ '+esc(r.error));return}
  closeModal();loadBots();loadHome();toast(esc(r.message)+'<button onclick="openChat('+jsa(r.bot.id)+','+jsa(r.bot.name)+')">💬 跟它聊聊</button>')})}
function openAppearance(id,name,emoji,color,tone){
 var emojis=['🐱','🤖','🦊','🦉','🐰','🐢','🌟','🔍','📰','⏰','🧪','🎨'];
 var colors=['#ffe3cc','#d9f2e3','#dbeafe','#f3e8ff','#ffe4e6','#fef3c7','#e0e7ff','#dcfce7'];
 window._appSel={emoji:emoji,color:color,tone:tone||'親切'};
 openModal('<h2>🎨 '+esc(name)+' 的頭像與個性</h2>'+
  '<div id="appPreview">'+avatarHTML(emoji,color,64)+'</div>'+
  '<label>頭像</label><div class="chips">'+emojis.map(function(e){return '<button class="chip" style="font-size:26px" onclick="appPick(\'emoji\','+jsa(e)+')">'+e+'</button>'}).join('')+'</div>'+
  '<label>底色</label><div class="chips">'+colors.map(function(c){return '<button class="colorbtn" style="background:'+c+'" onclick="appPick(\'color\','+jsa(c)+')"></button>'}).join('')+'</div>'+
  '<label>說話風格</label><div class="chips">'+['專業','親切','簡潔','幽默'].map(function(t){return '<button class="chip'+(t===window._appSel.tone?' onchip':'')+'" onclick="appPick(\'tone\','+jsa(t)+')">'+t+'</button>'}).join('')+'</div>'+
  '<div class="chips"><button class="green" onclick="saveAppearance('+jsa(id)+')">💾 儲存</button>'+
  '<button class="secondary" onclick="closeModal()">取消</button></div>')}
function appPick(k,v){window._appSel[k]=v;
 document.getElementById('appPreview').innerHTML=avatarHTML(window._appSel.emoji,window._appSel.color,64)}
function saveAppearance(id){var s=window._appSel;
 api('bot-wizard/appearance',{method:'POST',body:JSON.stringify({bot_id:id,emoji:s.emoji,color:s.color,tone:s.tone})}).then(function(r){
  if(r.error){toast('❌ '+esc(r.error));return}
  closeModal();loadBots();loadHome();toast('🎨 頭像與個性已更新')})}

var teamRunId='',teamES=null,teamPoll=null;
function teamStatusZh(s){return {todo:'📋 待辦',running:'▶️ 進行中',waiting:'⏳ 等待',done:'✅ 完成',failed:'❌ 失敗','needs-you':'🔔 需要你',cancelled:'🛑 已取消',skipped:'⏭️ 略過',paused:'⏸️ 已暫停',completed:'✅ 已完成'}[s]||s}
function loadTeam(){api('groups').then(function(gs){var sel=document.getElementById('teamGroup');
 sel.innerHTML=(gs||[]).map(function(g){return '<option value="'+g.id+'">'+esc(g.name)+'（'+esc((g.members||[]).join('、'))+'）</option>'}).join('')});
 api('team').then(function(runs){document.getElementById('teamHistory').innerHTML=(runs||[]).slice().reverse().map(function(r){
  return '<div class="item"><b>'+teamStatusZh(r.status)+'</b> '+esc(r.goal)+'<div class="hint">'+r.id+' · '+(r.tasks||[]).length+' 個任務</div>'+
  '<button class="secondary" onclick="openTeamRun('+jsa(r.id)+')">看任務板</button></div>'}).join('')||'<div class="hint">還沒有團隊執行紀錄。</div>'})}
function startTeam(){var goal=document.getElementById('teamGoal').value.trim();if(!goal){toast('請先輸入團隊目標');return}
 api('team',{method:'POST',body:JSON.stringify({goal:goal,group:document.getElementById('teamGroup').value,
  parallel:parseInt(document.getElementById('teamParallel').value)||3,
  budget:parseInt(document.getElementById('teamBudget').value)||0})}).then(function(r){
  if(r.error){document.getElementById('teamStartResult').innerHTML='<div class="errbox">❌ '+esc(r.error)+'</div>';return}
  openTeamRun(r.run.id)})}
function openTeamRun(id){teamRunId=id;document.getElementById('teamRunArea').style.display='block';
 refreshTeam();connectTeamES();
 clearInterval(teamPoll);teamPoll=setInterval(function(){
  if(document.getElementById('view-team').style.display!=='none')refreshTeam()},3000)}
function refreshTeam(){if(!teamRunId)return;api('team/'+teamRunId).then(function(r){if(r.error)return;renderTeam(r.run)})}
function renderTeam(run){document.getElementById('teamTitle').textContent='👥 '+run.goal+'（'+teamStatusZh(run.status)+(run.demo?' · DEMO':'')+'）';
 document.getElementById('teamWarnings').innerHTML=(run.warnings||[]).map(function(w){return '<div class="warn">'+esc(w)+'</div>'}).join('');
 var members=run.members||[];
 document.getElementById('teamBoard').innerHTML=(run.tasks||[]).map(function(t){
  var reassign=(t.status==='todo'||t.status==='waiting'||t.status==='failed'||t.status==='needs-you')?
   '<div><label>改派給 <select onchange="teamReassign('+jsa(t.id)+',this.value)"><option value="">選擇 Bot…</option>'+
   members.filter(function(m){return m!==t.bot_id}).map(function(m){return '<option value="'+m+'">'+esc(m)+'</option>'}).join('')+'</select></label></div>':'';
  var cancel=(t.status==='todo'||t.status==='waiting'||t.status==='running')?
   '<button class="secondary" onclick="teamCancelTask('+jsa(t.id)+')">取消此任務</button>':'';
  return '<div class="tcard"><div class="st">'+teamStatusZh(t.status)+' · '+esc(t.bot_id)+'</div><b>'+esc(t.title)+'</b>'+
   (t.depends_on&&t.depends_on.length?'<div class="hint">等 '+esc(t.depends_on.join('、'))+' 交接</div>':'')+
   (t.summary?'<div>'+esc(t.summary.slice(0,300))+'</div>':'')+
   (t.evidence&&t.evidence.length?'<div class="hint">證據：'+esc(t.evidence.join('；'))+'</div>':'')+reassign+cancel+'</div>'}).join('');
 document.getElementById('teamChat').innerHTML=(run.messages||[]).map(function(m){
  return '<div class="bubble '+(m.from==='user'?'me':'bot')+'"><b>'+esc(m.from)+'</b>：'+esc(m.text)+'</div>'}).join('');
 var chat=document.getElementById('teamChat');chat.scrollTop=chat.scrollHeight;
 document.getElementById('teamSummary').innerHTML=run.summary?'<div class="item"><b>彙整</b><pre>'+esc(run.summary)+'</pre></div>':''}
function connectTeamES(){if(teamES)teamES.close();
 teamES=new EventSource('/api/team/'+teamRunId+'/events?token='+encodeURIComponent(token));
 teamES.addEventListener('message',function(){refreshTeam()});
 teamES.addEventListener('board',function(){refreshTeam()});
 teamES.addEventListener('done',function(){refreshTeam();loadTeam();if(teamES)teamES.close()})}
function teamAct(action,confirmBudget){if(!teamRunId)return;
 api('team/'+teamRunId+'/action',{method:'POST',body:JSON.stringify({action:action,confirm_budget:!!confirmBudget})})
 .then(function(r){if(r.error){toast('❌ '+esc(r.error));return}renderTeam(r.run)})}
function teamCancelTask(tid){api('team/'+teamRunId+'/action',{method:'POST',body:JSON.stringify({action:'cancel-task',task:tid})})
 .then(function(r){if(r.error){toast('❌ '+esc(r.error));return}renderTeam(r.run)})}
function teamReassign(tid,bot){if(!bot)return;
 api('team/'+teamRunId+'/action',{method:'POST',body:JSON.stringify({action:'reassign',task:tid,bot:bot})})
 .then(function(r){if(r.error){toast('❌ '+esc(r.error));return}renderTeam(r.run);toast('已改派給 '+esc(bot))})}
function sendTeamSay(){var el=document.getElementById('teamSay');var t=el.value.trim();if(!t||!teamRunId)return;el.value='';
 api('team/'+teamRunId+'/message',{method:'POST',body:JSON.stringify({text:t})})
 .then(function(r){if(r.error){toast('❌ '+esc(r.error));return}renderTeam(r.run)})}
(function(){var el=document.getElementById('teamSay');var composing=false;
 el.addEventListener('compositionstart',function(){composing=true});
 el.addEventListener('compositionend',function(){composing=false});
 el.addEventListener('keydown',function(e){
  if(e.key==='Enter'&&!e.shiftKey&&!composing&&!e.isComposing&&e.keyCode!==229){e.preventDefault();sendTeamSay()}})})();

loadHealth();loadBots();loadWelcome();reattachJobs();loadProjects();loadBriefing();loadSkills();loadHome();
setInterval(loadHealth,15000);
setInterval(function(){if(document.getElementById('view-home').style.display!=='none')loadHome()},5000);

function loadContext(){var bar=document.getElementById('ctxBar');if(!currentBot){bar.style.display='none';return}
 api('context/'+currentBot).then(function(st){bar.style.display='block';
  document.getElementById('ctxMeter').innerHTML='🧠 對話記憶：第 '+st.segment+' 段 · '+st.turns+' 輪 · 約 '+st.used_tokens+' / '+st.window_tokens+' tokens（'+st.pct+'%，'+esc(st.health)+'，'+esc(st.usage_label)+'）'+(st.temporary?' · 🕶️ 暫時對話中（不寫入記憶）':'')+(st.notice?'<br>💡 '+esc(st.notice):'')})}
function ctxAct(act){if(!currentBot)return;
 api('context/'+currentBot+'/'+act,{method:'POST',body:'{}'}).then(function(r){
  var el=document.getElementById('ctxResult');
  el.innerHTML='<div class="hint">'+esc(r.message||'完成')+'</div>'+(r.summary?'<pre style="white-space:pre-wrap">'+esc(r.summary)+'</pre>':'');
  loadContext()})}
function createGoal(){var outcome=document.getElementById('goalOutcome').value.trim();if(!outcome){toast('先描述想要的成果');return}
 var body={outcome:outcome,bot:currentBot||'',budget_tokens:parseInt(document.getElementById('goalBudget').value)||0,time_limit_min:parseInt(document.getElementById('goalTime').value)||0};
 api('goals',{method:'POST',body:JSON.stringify(body)}).then(function(r){
  document.getElementById('goalResult').innerHTML=r.error?esc(r.error):'✅ '+esc(r.message);loadGoals()})}
var goalStatus={draft:'📝 草稿',running:'⚙️ 執行中',paused:'⏸️ 暫停','needs-you':'🔔 需要你決定',completed:'✅ 完成',failed:'❌ 未通過',cancelled:'🛑 已取消'};
function loadGoals(){api('goals').then(function(goals){var el=document.getElementById('goalList');
 if(!goals||!goals.length){el.innerHTML='<div class="item">還沒有目標，在上面交代第一個成果吧。</div>';return}
 el.innerHTML=goals.slice().reverse().map(function(g){
  var crit=(g.criteria||[]).map(function(c){var icon=c.status==='passed'?'✅':(c.status==='failed'?'❌':(c.status==='needs-confirm'?'🔔':'⏳'));
   return '<div>'+icon+' '+esc(c.text)+(c.status==='needs-confirm'?' <button class="green" onclick="goalConfirm('+jsa(g.id)+','+jsa(c.id)+')">確認通過</button>':'')+'</div>'}).join('');
  var subs=(g.subtasks||[]).map(function(st){var icon=st.status==='completed'?'✅':(st.status==='running'?'🔵':(st.status==='failed'?'❌':'⏳'));
   return '<div>'+icon+' '+esc(st.title)+'（'+esc(st.bot_id)+'）</div>'}).join('');
  return '<div class="item"><b>'+(goalStatus[g.status]||g.status)+' '+esc(g.title)+'</b>'+
   '<div class="hint">約 '+g.tokens_used+' tokens（'+esc(g.tokens_source||'估算')+'）'+(g.note?' · 💡 '+esc(g.note):'')+'</div>'+
   '<div><b>子任務</b>'+subs+'</div><div><b>驗收條件</b>'+crit+'</div>'+
   '<div class="row"><button class="green" onclick="goalAct('+jsa(g.id)+',\'run\')">▶️ 開始/續跑</button>'+
   '<button class="secondary" onclick="goalAct('+jsa(g.id)+',\'pause\')">⏸️ 暫停</button>'+
   '<button class="secondary" onclick="goalAct('+jsa(g.id)+',\'cancel\')">🛑 取消</button></div></div>'}).join('')})}
function goalAct(id,act){api('goals/'+id+'/'+act,{method:'POST',body:'{}'}).then(function(r){
 toast(r.message||r.error||'完成');loadGoals();
 if(act==='run'){var n=0;var iv=setInterval(function(){loadGoals();if(++n>40)clearInterval(iv)},3000)}})}
function goalConfirm(id,cid){api('goals/'+id+'/confirm/'+cid,{method:'POST',body:'{}'}).then(function(){loadGoals();loadHealth()})}
// ---- 成果庫 / 成本中心 / 評測 / 統籌 ----
function sendChief(){var el=document.getElementById('askText');var t=el.value.trim();if(!t){t='幫我看今天有哪些事情需要處理，整理晨報給我'}el.value='';currentBot='';currentGroup='';doSend(t,true)}
function loadArtifacts(){api('artifacts').then(function(rows){
 var el=document.getElementById('artifactList');
 if(!rows||!rows.length){el.innerHTML='<div class="item">📦 成果庫是空的。Bot 完成任務後，成果會自動保存到這裡。</div>';return}
 el.innerHTML=rows.map(function(a){
  return '<div class="item"><b>'+esc(a.kind_label)+' '+esc(a.title)+'</b> <span class="hint">v'+a.current_version+' · '+esc(a.bot_id||'')+(a.project_name?' · 📁 '+esc(a.project_name):'')+'</span>'+
  '<div class="hint" style="white-space:pre-wrap">'+esc(a.preview)+'</div>'+
  '<div class="row"><button onclick="openArtifact('+jsa(a.id)+')">👀 預覽</button>'+
  '<button class="secondary" onclick="handoffArtifact('+jsa(a.id)+')">🤝 交給 Bot 審查/改進</button>'+
  '<a href="/api/artifacts/'+a.id+'/download?token='+encodeURIComponent(token)+'"><button class="secondary">⬇️ 下載</button></a></div></div>'}).join('')})}
var currentArtifact=null;
function mdSafe(t){var h=esc(t);
 h=h.replace(/^### (.*)$/gm,'<h4>$1</h4>').replace(/^## (.*)$/gm,'<h3>$1</h3>').replace(/^# (.*)$/gm,'<h2>$1</h2>');
 h=h.replace(/\*\*([^*]+)\*\*/g,'<b>$1</b>');
 return h}
function openArtifact(id){api('artifacts/'+id).then(function(r){
 if(r.error){toast('❌ '+esc(r.error));return}
 var a=r.artifact;currentArtifact=a;
 var cur=(a.versions||[]).filter(function(v){return v.version===a.current_version})[0]||{};
 var vers=(a.versions||[]).map(function(v){
  return '<div class="hint">v'+v.version+' · '+esc(v.bot_id||'')+' · '+esc(v.note||'')+
  ' <button class="secondary" onclick="artifactVersion('+jsa(a.id)+','+v.version+')">看這版</button>'+
  (v.version!==a.current_version?' <button class="secondary" onclick="artifactDiff('+jsa(a.id)+','+v.version+','+a.current_version+')">與目前版比較</button>'+
  ' <button class="secondary" onclick="artifactRestore('+jsa(a.id)+','+v.version+')">↩️ 回復這版</button>':'（目前版）')+'</div>'}).join('');
 var note=a.kind==='mermaid'?'<div class="hint">🗺️ Mermaid 圖：下方是原始碼，可貼到支援 Mermaid 的工具看圖；下載後也能在 VSCode 預覽。</div>':'';
 document.getElementById('artifactDetail').innerHTML='<div class="item"><h3>'+esc(r.kind_label)+' '+esc(a.title)+'（v'+a.current_version+'）</h3>'+note+
 '<div id="artifactBody" style="white-space:pre-wrap">'+mdSafe(cur.content||'')+'</div>'+
 '<div class="row"><button onclick="navigator.clipboard&&navigator.clipboard.writeText(document.getElementById(\'artifactBody\').innerText);toast(\'📋 已複製\')">📋 複製</button>'+
 '<button class="secondary" onclick="handoffArtifact('+jsa(a.id)+')">🤝 交給 Bot 繼續改</button></div>'+
 '<h4>版本歷史</h4>'+vers+'<div id="artifactDiff"></div></div>';
 document.getElementById('artifactDetail').scrollIntoView()})}
function artifactVersion(id,v){api('artifacts/'+id).then(function(r){
 var ver=(r.artifact.versions||[]).filter(function(x){return x.version===v})[0];
 if(ver)document.getElementById('artifactBody').innerHTML=mdSafe(ver.content)})}
function artifactDiff(id,from,to){api('artifacts/diff',{method:'POST',body:JSON.stringify({id:id,from:from,to:to})}).then(function(r){
 document.getElementById('artifactDiff').innerHTML='<h4>🔀 v'+from+' → v'+to+'</h4><pre style="white-space:pre-wrap">'+esc((r.diff||[]).join('\n'))+'</pre>'})}
function artifactRestore(id,v){if(!confirm('回復到 v'+v+'？目前版會保留在歷史裡，不會消失。'))return;
 api('artifacts/restore',{method:'POST',body:JSON.stringify({id:id,version:v})}).then(function(r){
  toast(r.error?'❌ '+esc(r.error):'✅ '+esc(r.message));loadArtifacts();openArtifact(id)})}
function handoffArtifact(id){
 var opts=botsCache.map(function(b){return b.ID}).join('、');
 var bot=prompt('交給哪位 Bot 審查/改進？輸入 id（例如 code-reviewer、architect）\n可選：'+opts,'code-reviewer');
 if(!bot)return;
 var ins=prompt('指示（留空＝審查並產出改進新版）：','')||'';
 api('artifacts/handoff',{method:'POST',body:JSON.stringify({id:id,bot:bot,instruction:ins})}).then(function(r){
  if(r.error){toast('❌ '+esc(r.error));return}
  toast('✅ '+esc(r.message));show('chat');addBubble('🤝 成果交接給 '+bot,'me');followJob(r.job,'')})}
function runEval(botId,name){toast('🧪 評測 '+name+' 中…');
 api('eval/'+botId+'/run',{method:'POST',body:'{}'}).then(function(r){
  if(r.error){toast('❌ '+esc(r.error));return}
  var run=r.run;
  var lines=(run.results||[]).map(function(x){return (x.passed?(x.manual?'👀':'✅'):'❌')+' '+esc(x.name)}).join('<br>');
  openModal('<h2>🧪 '+esc(name)+' 評測結果</h2><p>✅ '+run.passed+' 通過、❌ '+run.failed+' 失敗、👀 '+run.manual+' 人工判斷（'+esc(run.mode)+(run.mode==='demo'?' 練習模式，僅驗證流程':'')+'）</p><div>'+lines+'</div>'+
  ((run.regression&&run.regression.length)?'<div class="warn">⚠️ 回歸警告：'+esc(run.regression.join('、'))+' 上次通過這次失敗</div>':'')+
  '<div class="chips"><button class="secondary" onclick="closeModal()">關閉</button></div>')})}
function verifyPack(){document.getElementById('verifyResult').innerHTML='<div class="hint">🧪 在本機驗證中…</div>';
 api('eval/verify-pack',{method:'POST',body:JSON.stringify({content:importContent})}).then(function(r){
  if(r.error){document.getElementById('verifyResult').innerHTML='<div class="errbox">❌ '+esc(r.error)+'</div>';return}
  document.getElementById('verifyResult').innerHTML=(r.results||[]).map(function(x){
   return '<div class="item">🧪 '+esc(x.bot_id)+'：'+esc(x.message)+'</div>'}).join('')})}
function costBars(title,rows){if(!rows||!rows.length)return '';
 var max=Math.max.apply(null,rows.map(function(r){return r.total_tokens}).concat([1]));
 return '<h3>'+title+'</h3>'+rows.map(function(r){
  var pct=Math.round(r.total_tokens/max*100);
  return '<div class="hint">'+esc(r.key)+'：'+r.total_tokens+' tokens（'+r.share_pct.toFixed(1)+'%）'+(r.usd!=null?' $'+r.usd.toFixed(2):'')+'</div>'+
  '<div style="background:#efe6db;border-radius:6px;height:14px;margin:2px 0 8px"><div style="background:var(--accent);height:14px;border-radius:6px;width:'+pct+'%"></div></div>'}).join('')}
function loadCost(){api('cost').then(function(r){document.getElementById('askChiefDefault').checked=(r.ask_default==='chief-of-staff');
 if(r.error){document.getElementById('costBody').innerHTML=esc(r.error);return}
 var alert=r.alert==='over'?'<div class="warn">🔴 已超過每週額度</div>':(r.alert==='warn90'?'<div class="warn">🟠 已用超過 90% 額度</div>':(r.alert==='warn70'?'<div class="warn">🟡 已用超過 70% 額度</div>':''));
 document.getElementById('costBody').innerHTML='<div class="item"><b>本週額度 '+r.quota_tokens+' tokens，已用 '+r.total_tokens+'（'+r.used_pct.toFixed(1)+'%），剩餘 '+r.remaining_tokens+'</b>'+alert+
 '<div class="hint">provider 實測 '+r.measured_tokens+'、估算 '+r.estimate_tokens+'（'+r.unmeasured_tasks+' 個任務無用量回報）</div>'+
 '<div class="hint">'+(r.usd!=null?('金額 $'+r.usd.toFixed(2)+'（'+esc(r.usd_note)+'）'):esc(r.usd_note))+'</div>'+
 costBars('依 Bot',r.by_bot)+costBars('依模型',r.by_model)+costBars('依專案',r.by_project)+
 (r.suggestions||[]).map(function(s){return '<div class="hint">💡 '+esc(s)+'</div>'}).join('')+'</div>'})}
function saveCost(apply){
 var body={quota_tokens:parseInt(document.getElementById('costQuota').value)||0,
  cheap_model:document.getElementById('costCheap').value.trim(),
  rate_model:document.getElementById('costRateModel').value.trim(),
  rate_usd:parseFloat(document.getElementById('costRateUSD').value)||0,
  ask_default:document.getElementById('askChiefDefault').checked?'chief-of-staff':'',
  apply_routing:!!apply};
 api('cost/settings',{method:'POST',body:JSON.stringify(body)}).then(function(r){
  toast(r.error?'❌ '+esc(r.error):'✅ '+esc(r.message));loadCost()})}
function downloadCSV(){window.location='/api/cost/csv?token='+encodeURIComponent(token)}

/* ===== UI redesign layer: theme, palette, inspector, shortcuts ===== */
var viewTitles={home:'🏠 首頁',chat:'💬 對話',team:'👥 團隊協作',goals:'🎯 目標',inbox:'🔔 需要你',tasks:'📋 任務',projects:'📁 專案',triggers:'⚡ 觸發器',artifacts:'📦 成果庫',cost:'💰 成本中心',settings:'⚙️ 設定'};
var currentView='home';
var _show=show;
show=function(v){currentView=v;_show(v);
 var t=document.getElementById('viewTitle');if(t)t.textContent=viewTitles[v]||v;
 document.title=(needsCount>0?'('+needsCount+') ':'')+(viewTitles[v]||v)+' · HerdingCats';
 ['home','chat','team','goals','inbox','tasks','projects','triggers','artifacts','cost','settings'].forEach(function(x){
  var b=document.getElementById('tab-'+x);if(b)b.setAttribute('aria-current',x===v?'page':'false')});
 closeSidebar();
 var m=document.getElementById('main');if(m)m.scrollTop=0};
function openSidebar(){document.getElementById('sidebar').classList.add('open');document.getElementById('scrim').classList.add('on')}
function closeSidebar(){var sb=document.getElementById('sidebar');if(sb)sb.classList.remove('open');
 var sc=document.getElementById('scrim');if(sc)sc.classList.remove('on')}
function applyTheme(t){document.documentElement.setAttribute('data-theme',t);
 try{localStorage.setItem('hc-theme',t)}catch(e){}}
function toggleTheme(){var cur=document.documentElement.getAttribute('data-theme');
 applyTheme(cur==='dark'?'light':'dark')}
(function(){var saved=null;try{saved=localStorage.getItem('hc-theme')}catch(e){}
 if(saved)applyTheme(saved);
 else if(window.matchMedia&&window.matchMedia('(prefers-color-scheme: dark)').matches)applyTheme('dark')})();
/* Inspector slide-over */
function openInspector(title,html){document.getElementById('inspectorTitle').textContent=title;
 document.getElementById('inspectorBody').innerHTML=html;
 document.getElementById('inspector').classList.add('open')}
function closeInspector(){document.getElementById('inspector').classList.remove('open')}
var _taskDetail=taskDetail;
taskDetail=function(id){_taskDetail(id);openInspector('📋 任務詳情','<div class="skel"></div>');
 setTimeout(function(){var d=document.getElementById('taskDetail');
  if(d&&d.innerHTML)document.getElementById('inspectorBody').innerHTML=d.innerHTML},450)};
var _openArtifact=openArtifact;
openArtifact=function(id,v){_openArtifact(id,v);openInspector('📦 成果詳情','<div class="skel"></div>');
 setTimeout(function(){var d=document.getElementById('artifactDetail');
  if(d&&d.innerHTML)document.getElementById('inspectorBody').innerHTML=d.innerHTML},450)};
/* Sidebar roster mirrors home roster (status dots) */
(function(){var src=document.getElementById('rosterStrip'),dst=document.getElementById('sideRoster');
 if(!src||!dst||!window.MutationObserver)return;
 var sync=function(){if(src.innerHTML.indexOf('載入中')<0)dst.innerHTML=src.innerHTML};
 new MutationObserver(sync).observe(src,{childList:true});sync()})();
/* Command palette */
var palItems=[],palSel=0,palCache={projects:[],tasks:[],skills:[]};
function palActions(){var a=[];
 Object.keys(viewTitles).forEach(function(v){a.push({icon:'🧭',label:'前往'+viewTitles[v],hint:'導覽',run:function(){show(v)}})});
 a.push({icon:'✨',label:'建立新 Bot',hint:'動作',run:function(){openWizard()}});
 a.push({icon:'🧭',label:'交給統籌分派',hint:'動作',run:function(){show('home');document.getElementById('askText').focus()}});
 a.push({icon:'📥',label:'匯入 Bot',hint:'動作',run:function(){show('home');document.getElementById('importCode').focus()}});
 a.push({icon:'🌙',label:'切換深色／淺色',hint:'動作',run:toggleTheme});
 (botsCache||[]).forEach(function(b){a.push({icon:b.Emoji||'🤖',label:'和 '+b.Name+' 聊聊',hint:'Bot',run:function(){openChat(b.ID,b.Name)}})});
 (palCache.projects||[]).forEach(function(p){a.push({icon:'📁',label:'切換專案：'+p.name,hint:'專案',run:function(){useProject(p.id)}})});
 (palCache.skills||[]).forEach(function(sk){a.push({icon:'🎓',label:'執行技能：'+(sk.name||sk.id),hint:'技能',run:function(){show('home');runSkillUI(sk.id)}})});
 (palCache.tasks||[]).slice(0,12).forEach(function(t){a.push({icon:'📋',label:t.objective||t.id,hint:'任務',run:function(){show('tasks');taskDetail(t.id)}})});
 return a}
function fuzzy(q,text){q=q.toLowerCase();text=String(text).toLowerCase();var i=0;
 for(var j=0;j<text.length&&i<q.length;j++){if(text[j]===q[i])i++}
 return i===q.length}
function renderPalette(){var q=document.getElementById('paletteInput').value.trim();
 palItems=palActions().filter(function(a){return !q||fuzzy(q,a.label)||a.label.indexOf(q)>=0}).slice(0,14);
 if(palSel>=palItems.length)palSel=0;
 document.getElementById('paletteList').innerHTML=palItems.map(function(a,i){
  return '<button class="palItem'+(i===palSel?' sel':'')+'" data-pal="'+i+'"><span>'+a.icon+'</span><span>'+esc(a.label)+'</span><small>'+esc(a.hint)+'</small></button>'}).join('')
  ||'<div class="hint" style="padding:16px">找不到符合的項目，換個關鍵字試試。</div>';
 Array.prototype.forEach.call(document.querySelectorAll('.palItem'),function(el){
  el.onclick=function(){runPalette(parseInt(el.getAttribute('data-pal'),10))}})}
function runPalette(i){var a=palItems[i];closePalette();if(a&&a.run)a.run()}
function openPalette(){var o=document.getElementById('paletteOverlay');o.style.display='flex';
 var inp=document.getElementById('paletteInput');inp.value='';palSel=0;renderPalette();inp.focus();
 api('projects').then(function(r){palCache.projects=(r&&r.projects)||r||[];renderPalette()}).catch(function(){});
 api('tasks').then(function(r){palCache.tasks=(r&&r.tasks)||r||[];renderPalette()}).catch(function(){});
 api('skills').then(function(r){palCache.skills=(r&&r.skills)||r||[];renderPalette()}).catch(function(){})}
function closePalette(){document.getElementById('paletteOverlay').style.display='none'}
function openHelp(){document.getElementById('helpOverlay').style.display='flex'}
function closeHelp(){document.getElementById('helpOverlay').style.display='none'}
document.getElementById('paletteInput').addEventListener('input',function(){palSel=0;renderPalette()});
document.getElementById('paletteInput').addEventListener('keydown',function(e){
 if(e.key==='ArrowDown'){e.preventDefault();palSel=Math.min(palSel+1,palItems.length-1);renderPalette()}
 else if(e.key==='ArrowUp'){e.preventDefault();palSel=Math.max(palSel-1,0);renderPalette()}
 else if(e.key==='Enter'&&!e.isComposing&&e.keyCode!==229){e.preventDefault();runPalette(palSel)}});
document.getElementById('paletteOverlay').addEventListener('click',function(e){if(e.target===this)closePalette()});
document.getElementById('helpOverlay').addEventListener('click',function(e){if(e.target===this)closeHelp()});
/* Keyboard shortcuts + inbox triage */
var triageIdx=-1,pendingG=false;
function triageItems(){return Array.prototype.slice.call(document.querySelectorAll('#inboxList .item'))}
function triageSelect(i){var items=triageItems();if(!items.length)return;
 triageIdx=Math.max(0,Math.min(i,items.length-1));
 items.forEach(function(el,j){el.classList.toggle('triageSel',j===triageIdx)});
 items[triageIdx].scrollIntoView({block:'nearest'})}
function triageAct(act){var items=triageItems();if(triageIdx<0||!items[triageIdx])return;
 var btns=items[triageIdx].querySelectorAll('button');
 for(var i=0;i<btns.length;i++){var oc=btns[i].getAttribute('onclick')||'';
  if(oc.indexOf(act)>=0){btns[i].click();triageIdx=-1;return}}}
document.addEventListener('keydown',function(e){
 var tag=(e.target&&e.target.tagName)||'';
 var typing=tag==='INPUT'||tag==='TEXTAREA'||tag==='SELECT'||e.isComposing;
 if((e.metaKey||e.ctrlKey)&&e.key.toLowerCase()==='k'){e.preventDefault();openPalette();return}
 if(e.key==='Escape'){closePalette();closeHelp();toggleCat(false);closeInspector();closeSidebar();closeModal();return}
 if(typing)return;
 if(e.key==='?'){e.preventDefault();openHelp();return}
 if(pendingG){pendingG=false;
  var dest={h:'home',c:'chat',i:'inbox',t:'team',g:'goals',a:'artifacts',p:'projects',s:'settings'}[e.key];
  if(dest){e.preventDefault();show(dest)}return}
 if(e.key==='g'){pendingG=true;setTimeout(function(){pendingG=false},700);return}
 if(currentView==='inbox'){
  if(e.key==='j'){e.preventDefault();triageSelect(triageIdx+1)}
  else if(e.key==='k'){e.preventDefault();triageSelect(triageIdx-1)}
  else if(e.key==='a'){e.preventDefault();triageAct('approve')}
  else if(e.key==='r'){e.preventDefault();triageAct('reject')}}});

/* ---------- Cat helper ---------- */
var catOpened=false,catBusy=false;
var catPageNames={home:'首頁',chat:'對話',team:'團隊協作',goals:'目標',inbox:'需要你',tasks:'任務',projects:'專案',triggers:'觸發器',artifacts:'成果庫',cost:'成本中心',settings:'設定'};
function catBubble(text,who){var d=document.createElement('div');d.className='catMsg '+who;d.textContent=text;
 var box=document.getElementById('catMsgs');box.appendChild(d);box.scrollTop=box.scrollHeight;return d}
function toggleCat(force){var panel=document.getElementById('catPanel');
 var open=(typeof force==='boolean')?force:!panel.classList.contains('open');
 panel.classList.toggle('open',open);
 if(open){document.getElementById('catInput').focus();if(!catOpened){catOpened=true;catGreet()}}}
function catGreet(){api('health').then(function(h){
 var page=catPageNames[currentView]||'首頁';
 var msg='喵！我是貓咪小幫手 🐱 你現在在「'+page+'」頁面。\n';
 if(h.demo||!h.ai_configured)msg+='我發現 AI 還沒連上，先用內建常見問題陪你；到「設定」連上 AI 後我會更聰明喵。';
 else msg+='AI 已連線，有什麼使用問題儘管問我喵！';
 var nn=(typeof h.needs_you==='number')?h.needs_you:h.inbox_open;if(nn>0)msg+='\n另外提醒：有 '+nn+' 件事在「需要你」等你決定喵。';
 catBubble(msg,'cat');
 document.getElementById('catSub').textContent=(h.ai_configured&&!h.demo)?'AI 已連線，隨叫隨到喵':'練習模式中，先用常見問題陪你喵';
}).catch(function(){catBubble('喵！我是貓咪小幫手 🐱 使用問題都可以問我！','cat')});
 var chips=['怎麼開始？','連不上 AI','怎麼分享 Bot？','Bot 卡住了','快捷鍵'];
 var box=document.getElementById('catChips');box.innerHTML='';
 chips.forEach(function(c){var b=document.createElement('button');b.textContent=c;
  b.addEventListener('click',function(){catAsk(c)});box.appendChild(b)})}
function catSend(){var el=document.getElementById('catInput');var t=el.value.trim();if(!t||catBusy)return;el.value='';catAsk(t)}
function catAsk(text){if(catBusy)return;catBubble(text,'me');catBusy=true;
 var typing=catBubble('🐱 思考中…','cat typing');
 api('help',{method:'POST',body:JSON.stringify({text:text,page:catPageNames[currentView]||currentView})}).then(function(r){
  if(r.error){typing.textContent='喵嗚，出錯了：'+r.error;catBusy=false;return}
  if(r.source==='faq'||!r.job){typing.className='catMsg cat';typing.textContent=r.answer||'喵？';catBusy=false;
   document.getElementById('catMsgs').scrollTop=1e9;return}
  typing.className='catMsg cat';typing.textContent='';
  var es=new EventSource('/api/jobs/'+r.job.id+'/events?token='+encodeURIComponent(token));
  function onEv(e){var ev;try{ev=JSON.parse(e.data)}catch(x){return}
   if(ev.type==='text'){typing.textContent+=ev.text;document.getElementById('catMsgs').scrollTop=1e9}
   else if(ev.type==='done'||ev.type==='error'){es.close();catBusy=false;
    if(ev.type==='error')typing.textContent+='\n❌ '+(ev.text||'出錯了喵');
    if(ev.label&&ev.label.indexOf('需要你')>=0)typing.textContent+='\n🔔 這件事需要你核准，到「需要你」頁面看一下喵。';
    /* Non-streaming providers deliver the whole answer at the end with no
       text events; the done event carries no text, so fetch the job's
       partial_text instead of dropping the answer. */
    if(!typing.textContent){typing.textContent='🐱 整理回答中…';
     api('jobs/'+r.job.id).then(function(jr){
      typing.textContent=(jr.job&&jr.job.partial_text)||'喵，完成了！還有問題嗎？';
      document.getElementById('catMsgs').scrollTop=1e9})
     .catch(function(){typing.textContent='喵，完成了！還有問題嗎？'})}
    document.getElementById('catMsgs').scrollTop=1e9}}
  ['text','done','error'].forEach(function(t){es.addEventListener(t,onEv)});
  es.onerror=function(){if(es.readyState===2&&catBusy){catBusy=false;
   typing.textContent+='\n喵嗚，連線中斷了，重新整理頁面或再問我一次喵。'}};
 }).catch(function(){typing.textContent='喵嗚，連線出問題，請確認 HerdingCats 視窗還開著。';catBusy=false})}
document.getElementById('catInput').addEventListener('keydown',function(e){
 if(e.key==='Enter'&&!e.isComposing&&e.keyCode!==229){e.preventDefault();catSend()}});

</script>
</body>
</html>
`
