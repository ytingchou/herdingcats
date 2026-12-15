package core

// Embedded web UI (zh-TW default, IME-safe). No external assets.
const webHTML = `<!DOCTYPE html>
<html lang="zh-TW">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>HerdingCats 貓咪團隊</title>
<style>
:root{--bg:#fff8f0;--card:#fff;--ink:#2b2118;--muted:#7a6a5c;--accent:#e8762d;--accent2:#2d9d78;--line:#f0e2d4}
*{box-sizing:border-box}body{margin:0;font-family:"Microsoft JhengHei","PingFang TC","Noto Sans TC",sans-serif;background:var(--bg);color:var(--ink);font-size:19px;line-height:1.6}
header{padding:20px;max-width:960px;margin:auto}
h1{font-size:34px;margin:0}h2{font-size:24px;margin:28px 0 12px}
main{max-width:960px;margin:auto;padding:0 20px 60px}
#health{padding:14px 18px;border-radius:14px;background:#e7f6ef;font-size:20px;margin:14px 0}
#health.need{background:#fff1d6}
#welcome{background:#fff;border:3px solid var(--accent);border-radius:20px;padding:20px;margin:14px 0}
#welcome h2{margin:0 0 8px}#piBanner{background:#fff1d6;border-radius:14px;padding:14px 18px;margin:12px 0;font-size:18px}
.askbox{background:var(--card);border:2px solid var(--line);border-radius:20px;padding:18px}
textarea{width:100%;font-size:22px;padding:16px;border:2px solid var(--line);border-radius:14px;min-height:96px;font-family:inherit}
button{font-size:20px;padding:14px 26px;border:0;border-radius:14px;background:var(--accent);color:#fff;cursor:pointer;min-height:56px}
button.secondary{background:#efe6db;color:var(--ink)}button.green{background:var(--accent2)}
.chips{display:flex;flex-wrap:wrap;gap:10px;margin:12px 0}
.chip{background:#fff;border:2px solid var(--line);color:var(--ink);padding:10px 18px;border-radius:999px;font-size:18px;min-height:48px}
.cards{display:grid;grid-template-columns:repeat(auto-fill,minmax(210px,1fr));gap:14px}
.card{background:var(--card);border:2px solid var(--line);border-radius:18px;padding:18px;text-align:left;color:var(--ink);width:100%}
.card .emoji{font-size:40px}.card .name{font-size:21px;font-weight:700}.card .job{color:var(--muted);font-size:17px}
.tabs{display:flex;gap:10px;flex-wrap:wrap;margin:18px 0}
.tabs button{background:#efe6db;color:var(--ink)}.tabs button.on{background:var(--accent);color:#fff}
.bubble{max-width:85%;padding:14px 18px;border-radius:18px;margin:10px 0;white-space:pre-wrap;word-break:break-word}
.me{background:#ffe3cc;margin-left:auto}.bot{background:#fff;border:2px solid var(--line)}
.progress{color:var(--muted);font-size:19px;padding:10px 0}
.item{background:#fff;border:2px solid var(--line);border-radius:16px;padding:16px;margin:12px 0}
.item button{margin:6px 6px 0 0}
.hint{color:var(--muted);font-size:16px}
#mention{position:relative}#mentionList{position:absolute;background:#fff;border:2px solid var(--line);border-radius:14px;z-index:9;min-width:260px;display:none}
#mentionList div{padding:12px 16px;cursor:pointer;font-size:19px}#mentionList div:hover{background:#fff1e2}
img.preview{max-width:220px;border-radius:12px;margin:8px 0}
pre{white-space:pre-wrap;background:#2b2118;color:#ffe9d6;padding:14px;border-radius:12px;overflow:auto}
@media(max-width:640px){body{font-size:18px}h1{font-size:28px}textarea{font-size:20px}.bubble{max-width:95%}}
</style>
</head>
<body>
<header>
<h1>🐱 HerdingCats 貓咪團隊</h1>
<div id="health">載入中…</div>
<div id="welcome" style="display:none">
<h2>👋 歡迎來到貓咪團隊！三步驟開始</h2>
<div>1️⃣ 先點你的工作，團隊會自動設定好（不用管 Bot）</div>
<div class="chips" id="presetChips"></div>
<div>2️⃣ 點一個範例，或在下面用中文打你想請 Bot 幫忙的事</div>
<div>3️⃣ 需要你核准時，會出現在「🔔 需要你」，點按鈕就好</div>
<div id="piBanner" style="display:none">ℹ️ 目前是<b>練習模式（DEMO）</b>：Bot 會示範流程，但還不會真的改你的檔案。想啟用真的 Bot，請同事幫你安裝 Pi，裝好後重新雙擊開啟就好，不用打任何指令。</div>
<button class="secondary" onclick="dismissWelcome()">知道了，開始用</button>
</div>
<div class="tabs">
<button id="tab-home" class="on" onclick="show('home')">🏠 首頁</button>
<button id="tab-chat" onclick="show('chat')">💬 對話</button>
<button id="tab-inbox" onclick="show('inbox')">🔔 需要你</button>
<button id="tab-tasks" onclick="show('tasks')">📋 任務</button>
</div>
</header>
<main>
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
<div class="hint">Enter 送出（中文選字時不會誤送），Shift+Enter 換行。可以拖放檔案或直接貼上圖片。</div>
</div>
<h2>Bot 團隊（點一位直接聊）</h2>
<div class="cards" id="bots"></div>
<h2>團隊群組</h2>
<div class="cards" id="groups"></div>
</section>
<section id="view-chat" style="display:none">
<h2 id="chatTitle">對話</h2>
<div id="messages"></div>
<div class="progress" id="progress"></div>
<div class="askbox">
<textarea id="chatText" placeholder="繼續問，或 @ 某位 Bot 交棒…"></textarea>
<div class="hint">Enter 送出（選字中不會誤送），Shift+Enter 換行，輸入 @ 可以選 Bot。</div>
<button onclick="sendChat()">送出 ➤</button>
</div>
</section>
<section id="view-inbox" style="display:none"><h2>🔔 需要你決定的事</h2><div id="inboxList"></div></section>
<section id="view-tasks" style="display:none"><h2>📋 任務</h2><div id="taskList"></div><div id="taskDetail"></div></section>
</main>
<script>
var token=new URLSearchParams(location.search).get('token')||'';
var currentBot='',currentGroup='',attachments=[],botsCache=[];
function api(path,opts){opts=opts||{};opts.headers=Object.assign({'X-HC-Token':token,'Content-Type':'application/json'},opts.headers||{});
 return fetch('/api/'+path,opts).then(function(r){return r.json()})}
function esc(s){return String(s||'').replace(/[&<>"]/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]})}
function show(v){['home','chat','inbox','tasks'].forEach(function(x){
 document.getElementById('view-'+x).style.display=(x===v?'block':'none');
 document.getElementById('tab-'+x).className=(x===v?'on':'')});
 if(v==='inbox')loadInbox(); if(v==='tasks')loadTasks(); loadHealth()}
function chip(t){var el=document.getElementById('askText');el.value=t;el.focus()}
function loadHealth(){api('health').then(function(h){var el=document.getElementById('health');
 if(h.inbox_open>0){el.className='need';el.textContent='🔔 有 '+h.inbox_open+' 件事需要你，點「需要你」看'}
 else{el.className='';el.textContent='✅ 一切正常，Bot 團隊待命中（'+h.bots+' 位）'}})}
function loadBots(){api('bots').then(function(bots){botsCache=bots;
 document.getElementById('bots').innerHTML=bots.map(function(b){
  return '<button class="card" onclick="openChat(\''+b.ID+'\',\''+esc(b.Name)+'\')"><div class="emoji">'+b.Emoji+'</div><div class="name">'+esc(b.Name)+'</div><div class="job">'+esc(b.Description||b.Role)+'</div></button>'}).join('')});
 api('groups').then(function(gs){document.getElementById('groups').innerHTML=(gs||[]).map(function(g){
  return '<button class="card" onclick="openGroup(\''+g.id+'\',\''+esc(g.name)+'\')"><div class="emoji">👥</div><div class="name">'+esc(g.name)+'</div><div class="job">'+esc((g.members||[]).join('、'))+'</div></button>'}).join('')})}
function openChat(id,name){currentBot=id;currentGroup='';document.getElementById('chatTitle').textContent='💬 '+name;show('chat');document.getElementById('chatText').focus()}
function openGroup(id,name){currentGroup=id;currentBot='';document.getElementById('chatTitle').textContent='👥 '+name;show('chat');document.getElementById('chatText').focus()}
function addBubble(text,who){var d=document.createElement('div');d.className='bubble '+who;d.textContent=text;
 document.getElementById('messages').appendChild(d);d.scrollIntoView()}
var progressTimer=null;
function startProgress(){var steps=['🤔 思考中…','⚙️ 工作中…','🔍 檢查結果中…'];var i=0;
 var el=document.getElementById('progress');el.textContent=steps[0];
 progressTimer=setInterval(function(){i=Math.min(i+1,steps.length-1);el.textContent=steps[i]},2500)}
function stopProgress(msg){clearInterval(progressTimer);document.getElementById('progress').textContent=msg||''}
function doSend(text){show('chat');addBubble(text,'me');startProgress();
 var body={text:text,bot:currentBot,group:currentGroup,attachments:attachments};attachments=[];
 document.getElementById('attachArea').innerHTML='';
 var path=currentGroup?'group':(currentBot?'chat':'ask');
 api(path,{method:'POST',body:JSON.stringify(body)}).then(function(r){
  stopProgress(r.status_zh==='需要你核准'?'🔔 需要你核准（看「需要你」）':'✅ 完成');
  if(r.error&&!r.task){addBubble('出錯了：'+r.error,'bot');return}
  if(r.routed_to)addBubble('（交給 '+r.routed_to+'）','bot');
  addBubble((r.task&&r.task.result)||'（沒有回覆內容）','bot');
  if(r.mentions)addBubble('已自動交棒給 '+r.mentions+' 位 Bot。','bot');
  loadHealth();
 }).catch(function(e){stopProgress('');addBubble('連線出問題，請確認 HerdingCats 視窗還開著。','bot')})}
function sendAsk(){var el=document.getElementById('askText');var t=el.value.trim();if(!t)return;el.value='';currentBot='';currentGroup='';doSend(t)}
function sendChat(){var el=document.getElementById('chatText');var t=el.value.trim();if(!t)return;el.value='';doSend(t)}
function loadInbox(){api('inbox').then(function(items){var open=(items||[]).filter(function(i){return i.status==='open'});
 var el=document.getElementById('inboxList');
 if(!open.length){el.innerHTML='<div class="item">✅ 沒有需要你決定的事。</div>';return}
 el.innerHTML=open.map(function(i){
  return '<div class="item"><b>'+esc(i.title)+'</b><div>'+esc(i.body)+'</div>'+
  '<button class="green" onclick="inboxAct(\''+i.id+'\',\'approve\')">✅ 核准</button>'+
  '<button class="secondary" onclick="inboxAct(\''+i.id+'\',\'reject\')">✖ 拒絕</button>'+
  '<button class="secondary" onclick="inboxAnswer(\''+i.id+'\')">💬 回答</button></div>'}).join('')})}
function inboxAct(id,act){api('inbox/'+id+'/'+act,{method:'POST',body:'{}'}).then(function(){loadInbox();loadHealth()})}
function inboxAnswer(id){var t=prompt('你的回答：');if(!t)return;
 api('inbox/'+id+'/answer',{method:'POST',body:JSON.stringify({answer:t})}).then(function(){loadInbox();loadHealth()})}
var statusMap={Completed:'✅ 完成',Running:'⚙️ 工作中',Queued:'⏳ 排隊中',WaitingForHuman:'🔔 需要你核准',Failed:'❌ 失敗',Cancelled:'已取消',Verifying:'🔍 驗證中',Paused:'⏸️ 暫停'};
function loadTasks(){api('tasks').then(function(tasks){var el=document.getElementById('taskList');
 if(!tasks||!tasks.length){el.innerHTML='<div class="item">還沒有任務，在首頁問第一件事吧。</div>';return}
 el.innerHTML=tasks.slice().reverse().map(function(t){
  return '<div class="item" onclick="taskDetail(\''+t.id+'\')" style="cursor:pointer"><b>'+(statusMap[t.status]||t.status)+'</b> '+esc(t.bot_id)+'：'+esc(t.objective)+'</div>'}).join('')})}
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
 if(e.dataTransfer.files[0])uploadFile(e.dataTransfer.files[0])});
document.addEventListener('paste',function(e){
 var items=(e.clipboardData||{}).items||[];
 for(var i=0;i<items.length;i++){if(items[i].kind==='file'){uploadFile(items[i].getAsFile())}}});
function loadWelcome(){api('welcome').then(function(w){
 if(!w.show)return;
 document.getElementById('welcome').style.display='block';
 if(!w.pi)document.getElementById('piBanner').style.display='block';
 document.getElementById('presetChips').innerHTML=(w.presets||[]).map(function(p){
  return '<button class="chip" onclick="usePreset(\''+p.Name+'\',this)">'+esc(p.Label)+'</button>'}).join('')})}
function usePreset(name,btn){btn.textContent='設定中…';
 api('preset',{method:'POST',body:JSON.stringify({name:name})}).then(function(r){
  btn.textContent=r.ok?'✅ 設定好了！往下打字開始':'出錯了，再點一次';
  loadBots();loadHealth()})}
function dismissWelcome(){api('welcome/dismiss',{method:'POST',body:'{}'}).then(function(){
 document.getElementById('welcome').style.display='none'})}
loadHealth();loadBots();loadWelcome();
setInterval(loadHealth,15000);
</script>
</body>
</html>
`
