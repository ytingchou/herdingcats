
var token=new URLSearchParams(location.search).get('token')||'';
var currentBot='',currentGroup='',attachments=[],botsCache=[];
function api(path,opts){opts=opts||{};opts.headers=Object.assign({'X-HC-Token':token,'Content-Type':'application/json'},opts.headers||{});
 return fetch('/api/'+path,opts).then(function(r){return r.json()})}
function esc(s){return String(s||'').replace(/[&<>"']/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]})}
function safeColor(c,fb){return /^#[0-9a-fA-F]{6}$/.test(String(c||''))?String(c):(fb||'#ffe3cc')}
function jsa(s){return esc(JSON.stringify(String(s==null?'':s)))}
function show(v){try{localStorage.setItem('hc-view',v)}catch(e){} currentView=v;['home','morning','offwork','weekly','wall','chat','team','meetings','goals','inbox','tasks','projects','triggers','artifacts','skills','cost','spaces','gallery','settings'].forEach(function(x){
 var mounted=(typeof layoutState!=='undefined'&&layoutState&&!layoutState.legacy&&
  Object.keys(layoutBlockViews).some(function(b){return layoutBlockViews[b]===x&&layoutState.blocks[b]}));
 document.getElementById('view-'+x).style.display=(x===v||mounted?'block':'none');
 document.getElementById('tab-'+x).className=(x===v?'on':'')});
 if(typeof layoutShowHook==='function')layoutShowHook(v);
 if(v==='home')loadHome(); if(v==='morning')loadMorning(); if(v==='offwork')loadOffwork(); if(v==='weekly')loadWeekly(); if(v==='wall')loadWall(); if(v==='team')loadTeam(); if(v==='meetings')loadMeetings(); if(v==='goals')loadGoals(); if(v==='chat')loadContext(); if(v==='inbox')loadInbox(); if(v==='tasks')loadTasks(); if(v==='projects')loadProjects(); if(v==='triggers')loadTriggers(); if(v==='artifacts')loadArtifacts(); if(v==='skills')loadSkillsView(); if(v==='cost')loadCost(); if(v==='spaces')loadSpaces(); if(v==='gallery')loadGallery(); if(v==='settings'){loadSetup();loadPatience();loadMCP();loadBotToggles();loadContextMemory()} loadHealth()}
function chip(t){var el=document.getElementById('askText');el.value=t;el.focus()}
var healthPending=false,homePending=false;
var needsCount=0;
function setNeedsBadge(n){needsCount=n||0;
 var cb=document.getElementById('catBadge');if(cb){cb.style.display=needsCount>0?'flex':'none';cb.textContent=needsCount}
 var tab=document.getElementById('tab-inbox');
 if(tab)tab.textContent=needsCount>0?('🔔 需要你（'+needsCount+'）'):'🔔 需要你';
 var base=(typeof viewTitles!=='undefined'&&viewTitles[currentView])||'HerdingCats';
 document.title=(needsCount>0?'('+needsCount+') ':'')+base+' · HerdingCats'}
/* DEMO / degraded banner: backend may report the reason under several
   field names (health/setup); display whichever string it sends. */
function demoReasonFrom(o){if(!o)return '';
 var cands=[o.degraded_reason,o.demo_reason,o.pi_reason,o.setup_reason,o.reason,
  o.degraded&&o.degraded.reason,o.setup&&o.setup.degraded_reason,
  o.setup&&o.setup.reason,o.pi_status&&o.pi_status.reason,o.health&&o.health.degraded_reason];
 for(var i=0;i<cands.length;i++)if(typeof cands[i]==='string'&&cands[i].trim())return cands[i].trim();
 return ''}
function demoIsDegraded(o){if(!o)return false;
 return !!(o.demo||o.degraded===true||(o.degraded&&typeof o.degraded==='object')||demoReasonFrom(o))}
function renderDemoBanner(o){
 var bar=document.getElementById('demoBanner');if(!bar)return;
 var showBar=demoIsDegraded(o);
 bar.style.display=showBar?'block':'none';
 var legacy=document.getElementById('piBanner');if(legacy)legacy.style.display='none';
 if(!showBar)return;
 var reason=demoReasonFrom(o);
 if(!reason){
  if(o.pi===false)reason='找不到 Pi 執行檔，Bot 只能示範流程，還不會真的改你的檔案。';
  else if(o.ai_configured===false)reason='AI 連線還沒設定好，Bot 只能示範流程，還不會真的改你的檔案。';
  else reason='Bot 會示範流程，但還不會真的改你的檔案。'}
 var el=document.getElementById('demoReason');if(el)el.textContent=reason;
 var path=(o&&(o.pi_path||(o.setup&&o.setup.pi_path)))||'';
 ['demoPiPath','setupPiPath'].forEach(function(id){
  var inp=document.getElementById(id);
  if(inp&&path&&!inp.value)inp.value=path})}
function savePiPath(inputId,resultId){
 var inp=document.getElementById(inputId);
 var path=inp?inp.value.trim():'';
 var out=document.getElementById(resultId);
 if(!path){if(out)out.textContent='請先貼上 Pi 執行檔的完整路徑。';if(inp)inp.focus();return}
 if(out)out.textContent='儲存並重新偵測中…';
 api('setup/pi-path',{method:'POST',body:JSON.stringify({path:path})}).then(function(r){
  if(r&&r.error){if(out)out.textContent='❌ '+r.error;return}
  var msg=(r&&r.message)||'✅ Pi 路徑已儲存，重新偵測中。';
  if(out)out.textContent=msg;toast(msg);
  if(r)renderDemoBanner(r);
  loadHealth();if(typeof loadSetup==='function'&&currentView==='settings')loadSetup();
 }).catch(function(){if(out)out.textContent='❌ 連線出問題，請確認 HerdingCats 視窗還開著。'})}
function gotoPiPathSetting(){show('settings');
 setTimeout(function(){var inp=document.getElementById('setupPiPath');
  if(inp){inp.scrollIntoView({block:'center'});inp.focus()}},80)}
function loadHealth(){if(healthPending)return;healthPending=true;api('health').then(function(h){renderDemoBanner(h);var el=document.getElementById('health');
 var n=(typeof h.needs_you==='number')?h.needs_you:h.inbox_open;
 setNeedsBadge(n);
 if(n>0){el.className='need';el.textContent='🔔 有 '+n+' 件事需要你，點「需要你」看'}
 else{el.className='';el.textContent='✅ 一切正常，Bot 團隊待命中（'+h.bots+' 位）'}}).catch(function(){}).then(function(){healthPending=false})}
function loadBots(){api('bots').then(function(bots){botsCache=bots;
 document.getElementById('bots').innerHTML=bots.map(function(b){
  return '<div class="card" data-drop-bot="'+esc(b.ID)+'" data-drop-name="'+esc(b.Name)+'" title="把檔案拖到這位 Bot 身上派工">'+avatarHTML(b.Emoji,b.Color,56)+'<div class="name">'+esc(b.Name)+(b.Tone?' <small>· '+esc(b.Tone)+'</small>':'')+'</div><div class="job">'+esc(b.Description||b.Role)+'</div>'+
  '<div class="row"><button onclick="openChat('+jsa(b.ID)+','+jsa(b.Name)+')">💬 聊聊</button>'+
  '<button class="secondary" onclick="shareBots(['+jsa(b.ID)+'],\'\')">📤 分享</button>'+
  '<button class="secondary" onclick="openBotGrowth('+jsa(b.ID)+')">🧠 個性與記憶</button>'+
  '<button class="secondary" onclick="runEval('+jsa(b.ID)+','+jsa(b.Name)+')">🧪 評測分頁</button>'+
  '<button class="secondary" onclick="currentBot='+jsa(b.ID)+';show(\'chat\');loadContext()">🧠 Context 分頁</button>'+
  '<button class="secondary" onclick="show(\'artifacts\')">📦 報告/成果分頁</button>'+
  '<button class="secondary" onclick="openAppearance('+jsa(b.ID)+','+jsa(b.Name)+','+jsa(b.Emoji)+','+jsa((b.Color||'#ffe3cc'))+','+jsa((b.Tone||''))+')">🎨 頭像</button>'+
  '<label style="align-self:center"><input type="checkbox" class="sharePick" value="'+esc(b.ID)+'"> 勾選</label></div></div>'}).join('')});
 api('groups').then(function(gs){document.getElementById('groups').innerHTML=(gs||[]).map(function(g){
  return '<div class="card"><div class="emoji">👥</div><div class="name">'+esc(g.name)+'</div><div class="job">'+esc((g.members||[]).join('、'))+'</div>'+
  '<div class="row"><button onclick="openGroup('+jsa(g.id)+','+jsa(g.name)+')">💬 群聊</button>'+
  '<button class="secondary" onclick="shareBots([],'+jsa(g.id)+')">📤 分享群組</button></div></div>'}).join('')})}
function openChat(id,name){try{localStorage.setItem('hc-bot',id);localStorage.setItem('hc-bot-name',name||id)}catch(e){} currentBot=id;currentGroup='';document.getElementById('chatTitle').textContent='💬 '+name;show('chat');restoreConversation();loadContext();refreshCapture();loadSkillChips();document.getElementById('chatText').focus()}
function openGroup(id,name){currentGroup=id;currentBot='';document.getElementById('chatTitle').textContent='👥 '+name;show('chat');restoreConversation();document.getElementById('chatText').focus()}
/* ---------- Persistent conversations (v0.19) ---------- */
var currentConv='',convOldestId='',convSearchTimer=null,draftTimer=null,draftBound=false;
function convQuery(){var q=[];
 if(currentGroup)q.push('group='+encodeURIComponent(currentGroup));
 else if(currentBot)q.push('bot='+encodeURIComponent(currentBot));
 var arch=document.getElementById('convArchived');
 if(arch&&arch.checked)q.push('archived=1');
 var search=document.getElementById('convSearch');
 if(search&&search.value.trim())q.push('q='+encodeURIComponent(search.value.trim()));
 return q.length?('?'+q.join('&')):''}
function loadConversationList(selectId){
 return api('conversations'+convQuery()).then(function(list){
  var sel=document.getElementById('convSelect');if(!sel)return list;
  sel.innerHTML=(list||[]).map(function(c){
   return '<option value="'+esc(c.id)+'">'+esc(c.title)+'（'+c.message_count+'）</option>'}).join('');
  if(selectId)sel.value=selectId;
  else if(currentConv)sel.value=currentConv;
  return list}).catch(function(){return []})}
function renderHistoryMessages(msgs,prepend){
 var box=document.getElementById('messages');if(!box)return;
 var frag=document.createDocumentFragment();
 (msgs||[]).forEach(function(m){
  if(m.role==='bot'&&m.status==='running'&&!m.body)return;
  var d=document.createElement('div');
  d.className='bubble '+(m.role==='user'?'me':'bot');
  d.dataset.msgId=m.id;
  fillBubble(d,m.body||'',m.role==='user'?'me':'bot');
  frag.appendChild(d)});
 if(prepend){var m0=chatScroller();var before=m0?m0.scrollHeight:0;
  box.insertBefore(frag,box.firstChild);
  if(m0)m0.scrollTop+=m0.scrollHeight-before}
 else{box.innerHTML='';box.appendChild(frag)}
 var empty=document.getElementById('chatEmpty');
 if(empty)empty.style.display=box.children.length?'none':'block'}
function loadConversationHistory(id){
 if(!id){renderHistoryMessages([]);return Promise.resolve()}
 currentConv=id;
 var sel=document.getElementById('convSelect');if(sel)sel.value=id;
 return api('conversations/'+encodeURIComponent(id)+'?limit=50').then(function(r){
  if(r.error)return;
  var msgs=r.messages||[];
  convOldestId=msgs.length?msgs[0].id:'';
  var older=document.getElementById('convOlder');
  if(older)older.style.display=r.has_older?'block':'none';
  renderHistoryMessages(msgs,false);
  var draft=(r.conversation&&r.conversation.draft)||'';
  var el=document.getElementById('chatText');
  if(el&&draft&&!el.value)el.value=draft;
  var saved=0;try{saved=+sessionStorage.getItem('hc-scroll-'+id)||0}catch(e){}
  var m=chatScroller();
  if(m&&saved>0){m.scrollTop=saved;chatPinned=chatNearBottom()}
  else chatScrollToBottom(true);
  if(r.running_job&&!streamingJob){
   addBubble('（接回進行中的回覆…）','bot');
   followJob(r.running_job,r.running_job.partial_text||'')}
 }).catch(function(){})}
function restoreConversation(){
 bindDraftSave();
 return loadConversationList().then(function(list){
  if(list&&list.length)return loadConversationHistory(list[0].id);
  currentConv='';renderHistoryMessages([])})}
function switchConversation(id){if(id)loadConversationHistory(id)}
function newConversation(){
 api('conversations',{method:'POST',body:JSON.stringify({bot:currentBot,group:currentGroup})})
 .then(function(r){if(r.conversation){currentConv=r.conversation.id;
  loadConversationList(currentConv).then(function(){loadConversationHistory(currentConv)})}})}
function archiveConversation(){
 if(!currentConv)return;
 var arch=document.getElementById('convArchived');
 api('conversations/'+encodeURIComponent(currentConv)+'/archive',
  {method:'POST',body:JSON.stringify({archived:!(arch&&arch.checked)})})
 .then(function(){toast('🗄️ 已封存（勾「已封存」可找回）');currentConv='';restoreConversation()})}
function debounceConvSearch(v){clearTimeout(convSearchTimer);
 convSearchTimer=setTimeout(function(){loadConversationList()},300)}
function loadOlderMessages(){
 if(!currentConv||!convOldestId)return;
 api('conversations/'+encodeURIComponent(currentConv)+'?limit=50&before='+encodeURIComponent(convOldestId))
 .then(function(r){var msgs=r.messages||[];
  if(msgs.length)convOldestId=msgs[0].id;
  var older=document.getElementById('convOlder');
  if(older)older.style.display=r.has_older?'block':'none';
  renderHistoryMessages(msgs,true)})}
function bindDraftSave(){
 if(draftBound)return;draftBound=true;
 var el=document.getElementById('chatText');if(!el)return;
 el.addEventListener('input',function(){
  clearTimeout(draftTimer);
  draftTimer=setTimeout(function(){
   if(currentConv)api('conversations/'+encodeURIComponent(currentConv)+'/draft',
    {method:'POST',body:JSON.stringify({draft:el.value})}).catch(function(){})},600)});
 var m=chatScroller();
 if(m)m.addEventListener('scroll',function(){
  if(currentConv)try{sessionStorage.setItem('hc-scroll-'+currentConv,String(m.scrollTop))}catch(e){}
 },{passive:true})}

var LONG_MSG_CHARS=600,LONG_MSG_LINES=9,STREAM_TAIL_CHARS=12000;
function isLongText(t){return t.length>LONG_MSG_CHARS||t.split('\n').length>LONG_MSG_LINES}
function fillBubble(d,text,who){
 /* Long user messages collapse after send; click toggles full text.
    The full text stays in a closure, never re-rendered wholesale. */
 d.innerHTML='';
 var body=document.createElement('div');body.className='bubbleBody';
 if(who==='me'&&isLongText(text)){
  var lines=text.split('\n');
  var preview=text.slice(0,320);
  if(lines.length>LONG_MSG_LINES)preview=lines.slice(0,6).join('\n');
  var expanded=false;
  body.textContent=preview+'…';
  var btn=document.createElement('button');btn.type='button';
  btn.className='bubbleToggle';
  btn.textContent='📄 已折疊長訊息（共 '+text.length+' 字）· 點此展開';
  btn.setAttribute('aria-expanded','false');
  btn.onclick=function(){expanded=!expanded;
   body.textContent=expanded?text:(preview+'…');
   btn.textContent=expanded?'📄 收合長訊息':('📄 已折疊長訊息（共 '+text.length+' 字）· 點此展開');
   btn.setAttribute('aria-expanded',expanded?'true':'false')};
  d.appendChild(body);d.appendChild(btn);
 }else{body.textContent=text;d.appendChild(body)}
 return body}
function addBubble(text,who){
 var empty=document.getElementById('chatEmpty');if(empty)empty.style.display='none';
 var d=document.createElement('div');d.className='bubble '+who;
 fillBubble(d,String(text==null?'':text),who);
 document.getElementById('messages').appendChild(d);
 trimMessageDom();chatScrollToBottom(who==='me');return d}
function trimMessageDom(){
 /* Virtualize by dropping far-offscreen bubbles from layout cost:
    content-visibility handles paint; cap node count for very long chats. */
 var box=document.getElementById('messages');if(!box)return;
 while(box.children.length>240)box.removeChild(box.firstChild)}
var currentJob=null,currentES=null,elapsedTimer=null,jobStartedAt=0,lastSeq=0,userScrolledUp=false;
var chatPinned=true,chatScrollQueued=false;
function chatScroller(){return document.getElementById('main')}
function chatNearBottom(){var m=chatScroller();if(!m)return true;
 return (m.scrollHeight-m.scrollTop-m.clientHeight)<240}
function chatScrollToBottom(force){
 if(!force&&!chatPinned){showChatJump(true);return}
 if(chatScrollQueued)return;chatScrollQueued=true;
 requestAnimationFrame(function(){chatScrollQueued=false;
  var m=chatScroller();if(m)m.scrollTop=m.scrollHeight;
  chatPinned=true;userScrolledUp=false;showChatJump(false)})}
function showChatJump(on){var b=document.getElementById('chatJumpBtn');
 if(b)b.style.display=on?'block':'none'}
function maybeScroll(el){chatScrollToBottom(false)}
(function(){var m=chatScroller();if(!m)return;
 m.addEventListener('scroll',function(){
  chatPinned=chatNearBottom();userScrolledUp=!chatPinned;
  if(chatPinned)showChatJump(false)},{passive:true})})();
function fmtElapsed(sec){if(sec<60)return sec+' 秒';return Math.floor(sec/60)+' 分 '+(sec%60)+' 秒'}
function setProgress(msg){document.getElementById('progress').textContent=msg||''}
function showJobBar(job){
 var bar=document.getElementById('jobBar');
 bar.innerHTML='<div class="jobbar"><span id="elapsed">⏱️ 0 秒</span>'+
 '<button class="secondary" onclick="steerPrompt()">👉 插話引導</button>'+
 '<button class="secondary" onclick="jobAct(\'steer\')">⏩ 快一點</button>'+
 '<button class="secondary" onclick="jobAct(\'cancel\')">⏹ 停止回覆</button>'+
 '<span class="hint">回覆中直接在下面打字送出，也可以引導方向</span></div>';
 jobStartedAt=Date.now();
 clearInterval(elapsedTimer);
 elapsedTimer=setInterval(function(){
  var el=document.getElementById('elapsed');
  if(el)el.textContent='⏱️ '+fmtElapsed(Math.floor((Date.now()-jobStartedAt)/1000))},1000)}
function hideJobBar(){clearInterval(elapsedTimer);document.getElementById('jobBar').innerHTML=''}
function stuckBanner(job,ev){
 var area=document.getElementById('stuckArea');
 var opts=botsCache.filter(function(b){return b.ID!==job.bot}).map(function(b){
  return '<option value="'+esc(b.ID)+'">'+esc(b.Name)+'</option>'}).join('');
 area.innerHTML='<div class="stuck"><b>'+esc(ev.label)+'</b><div>'+
 '<button class="green" onclick="jobAct(\'wait\')">👌 繼續等</button>'+
 '<button onclick="jobAct(\'steer\')">👉 輕推一下</button>'+
 '<select id="switchBot">'+opts+'</select>'+
 '<button onclick="jobAct(\'switch\')">🔀 換 Bot 接手</button>'+
 '<button onclick="jobAct(\'cheap\')">⚡ 換快速模型重跑</button>'+
 '<button class="secondary" onclick="jobAct(\'cancel\')">🛑 中止</button></div></div>';
 maybeScroll(area)}
var streamingJob=false,lastSend=null;
function steerPrompt(){
 var t=prompt('想怎麼引導這次回覆？例如：簡短一點／先給結論／換個方向');
 if(t&&t.trim())jobAct('steer',t.trim())}
function jobAct(action,text){
 if(!currentJob)return;
 var body={action:action};if(text)body.text=text;
 if(action==='switch'){var sel=document.getElementById('switchBot');body.bot=sel?sel.value:''}
 api('jobs/'+currentJob.id+'/action',{method:'POST',body:JSON.stringify(body)}).then(function(r){
  if(r.error){addBubble('⚠️ '+r.error,'bot');return}
  document.getElementById('stuckArea').innerHTML='';
  if((action==='switch'||action==='cheap'||action==='retry')&&r.job){
   addBubble('🔀 已交給 '+(r.job.label||r.job.bot)+' 接手，之前的進度有帶過去。','bot');
   followJob(r.job,'')}
  loadHealth()})}
function plainProgress(ev){
 if(ev.type==='tool'){
  if(ev.phase==='end')return '🤔 想一想下一步…';
  if(ev.label&&/[\u4e00-\u9fff]/.test(ev.label))return ev.label;
  var t=String(ev.tool||ev.label||'').toLowerCase();
  if(/read|cat|view|open/.test(t))return '📖 正在讀檔案…';
  if(/edit|write|patch|create/.test(t))return '✏️ 正在修改檔案…';
  if(/bash|shell|exec|command|run/.test(t))return '⚙️ 正在跑指令…';
  if(/grep|search|find|glob/.test(t))return '🔍 正在搜尋…';
  if(/test/.test(t))return '🧪 正在跑測試…';
  if(/web|fetch|http/.test(t))return '🌐 正在查資料…';
  return '🛠️ 正在處理…'}
 return ev.label||'🤔 思考中…'}
function followJob(job,prefixText){
 streamingJob=true;hideFollowUps();
 currentJob=job;lastSeq=0;
 if(currentES){currentES.close();currentES=null}
 var bubble=document.createElement('div');bubble.className='bubble bot streaming';
 var bubbleBody=fillBubble(bubble,prefixText||'','bot');
 document.getElementById('messages').appendChild(bubble);trimMessageDom();
 var fullText=prefixText||'',paintQueued=false,streamDone=false;
 function paintStream(){
  if(paintQueued)return;paintQueued=true;
  requestAnimationFrame(function(){paintQueued=false;
   if(fullText.length>STREAM_TAIL_CHARS&&!bubble.dataset.expanded){
    bubbleBody.textContent='…（前面 '+(fullText.length-STREAM_TAIL_CHARS)+' 字先收起來，串流中只顯示最新一段）\n'+
     fullText.slice(-STREAM_TAIL_CHARS)}
   else bubbleBody.textContent=fullText;
   chatScrollToBottom(false)})}
 function finishStream(){
  streamDone=true;bubble.classList.remove('streaming');
  if(fullText.length>STREAM_TAIL_CHARS&&!bubble.querySelector('.bubbleToggle')){
   var btn=document.createElement('button');btn.type='button';
   btn.className='bubbleToggle';
   btn.textContent='📄 回覆很長（共 '+fullText.length+' 字）· 點此展開全部';
   btn.setAttribute('aria-expanded','false');
   btn.onclick=function(){
    var on=bubble.dataset.expanded==='1';
    if(on){delete bubble.dataset.expanded;
     bubbleBody.textContent='…（前面 '+(fullText.length-STREAM_TAIL_CHARS)+' 字已收起）\n'+fullText.slice(-STREAM_TAIL_CHARS);
     btn.textContent='📄 回覆很長（共 '+fullText.length+' 字）· 點此展開全部';
     btn.setAttribute('aria-expanded','false')}
    else{bubble.dataset.expanded='1';bubbleBody.textContent=fullText;
     btn.textContent='📄 收合長回覆';btn.setAttribute('aria-expanded','true')}};
   bubble.appendChild(btn)}
  paintStream()}
 chatScrollToBottom(false);showJobBar(job);setProgress('🤔 思考中…');
 var url='/api/jobs/'+job.id+'/events?token='+encodeURIComponent(token);
 var es=new EventSource(url);currentES=es;
 function onEv(e){
  var ev;try{ev=JSON.parse(e.data)}catch(x){return}
  if(ev.seq)lastSeq=ev.seq;
  if(ev.type==='text'){fullText+=ev.text||'';paintStream()}
  else if(ev.type==='tool'||ev.type==='status'){
   setProgress(plainProgress(ev))}
  else if(ev.type==='notice'){stuckBanner(currentJob,ev);setProgress(ev.label)}
  else if(ev.type==='done'||ev.type==='error'){
   es.close();currentES=null;streamingJob=false;hideJobBar();
   document.getElementById('stuckArea').innerHTML='';
   if(ev.type==='error')fullText+='\n❌ '+(ev.text||'出錯了');
   finishStream();
   if(ev.status==='cancelled')setProgress('🛑 已中止');
   else if(ev.label&&ev.label.indexOf('需要你')>=0)setProgress('🔔 需要你核准（看「需要你」）');
   else setProgress(ev.type==='error'?'❌ 出錯了':'✅ 完成');
   api('jobs/'+job.id).then(function(r){
    /* Same non-streaming fallback as the cat panel: no text events means
       an empty bubble unless we fill it from the job's partial_text. */
    if(r.job&&r.job.partial_text&&(!fullText||fullText===(prefixText||''))){
     fullText=(prefixText||'')+r.job.partial_text;finishStream()}
    if(r.job&&r.job.mentions)addBubble('已自動交棒給 '+r.job.mentions+' 位 Bot。','bot');
    if(r.job&&(r.job.status==='interrupted'||r.job.status==='error')){
     document.getElementById('stuckArea').innerHTML='<div class="stuck"><b>這個工作沒有完成。</b><div>'+
     '<button class="green" onclick="jobAct(\'retry\')">🔁 重新試一次</button>'+
     '<button onclick="jobAct(\'cheap\')">⚡ 換快速模型重跑</button></div></div>'}
    loadHealth();loadContext();
    if(ev.type==='done'){
     var fb=document.createElement('div');fb.className='replyActions';
     var copyBtn=document.createElement('button');copyBtn.className='secondary';
     copyBtn.textContent='📋 複製';
     copyBtn.onclick=function(){copyText(fullText,copyBtn)};
     fb.appendChild(copyBtn);
     if(lastSend){
      var regen=document.createElement('button');regen.className='secondary';
      regen.textContent='🔄 重新產生';regen.onclick=regenerateLast;
      fb.appendChild(regen)}
     if(r.job&&r.job.task_id){
      var up=document.createElement('button');up.className='secondary';
      up.textContent='👍 做得好';
      up.onclick=function(){feedback(r.job.bot_id,r.job.task_id,'up')};
      var down=document.createElement('button');down.className='secondary';
      down.textContent='👎 不太對';
      down.onclick=function(){feedback(r.job.bot_id,r.job.task_id,'down')};
      var teach=document.createElement('button');teach.className='secondary';
      teach.textContent='🎓 存成技能';
      teach.onclick=function(){teachSkill(r.job.task_id)};
      fb.appendChild(up);fb.appendChild(down);fb.appendChild(teach)}
     document.getElementById('messages').appendChild(fb);
     showFollowUps(fullText,r.job&&r.job.follow_up_suggestions,job.id);
     if(r.job&&(r.job.output_kind==='artifact'||r.job.output_kind==='space')){
      var card=document.createElement('div');card.className='item outputCard';
      if(r.job.output_kind==='space'){
       card.innerHTML='<b>🪟 我幫你做成空間了</b><div class="hint">'+esc(r.job.output_reason||'')+'</div>'+
       '<div class="row"><button class="green" onclick="openSpace('+jsa(r.job.space_id)+')">打開空間</button>'+
       '<button class="secondary" onclick="spaceToArtifact('+jsa(r.job.space_id)+')">📦 存成成果快照</button></div>'}
      else{
       card.innerHTML='<b>📦 交付物已存進成果庫</b><div class="hint">'+esc(r.job.output_reason||'')+'</div>'+
       '<div class="row"><button class="green" onclick="show(\'artifacts\')">預覽成果</button>'+
       '<button class="secondary" onclick="artifactToSpace('+jsa(r.job.artifact_id)+')">🪟 變成空間</button></div>'}
      document.getElementById('messages').appendChild(card)}
     chatScrollToBottom(false)}
    loadBriefing()})}}
 ['text','tool','status','notice','done','error','heartbeat'].forEach(function(t){
  es.addEventListener(t,onEv)});
 es.onerror=function(){/* EventSource auto-reconnects with Last-Event-ID */}}
function doSend(text,chief){
 /* Optimistic: show the (collapsed if long) user message and a pending
    bubble immediately; the POST/stream fill in behind it. */
 if(currentView!=='chat')show('chat');
 lastSend={text:text,bot:currentBot,group:currentGroup,chief:!!chief};
 hideFollowUps();
 var userBubble=addBubble(text,'me');
 if(attachments.length){
  var att=document.createElement('div');att.className='bubbleAttach';
  attachments.forEach(function(a){
   if(a.url){var img=document.createElement('img');img.src=a.url;img.alt=a.name;att.appendChild(img)}
   else{var tag=document.createElement('span');tag.className='fileTag';
    tag.textContent='📎 '+a.name;att.appendChild(tag)}});
  userBubble.appendChild(att)}
 chatPinned=true;chatScrollToBottom(true);
 var pending=addBubble('⏳ 送出中…','bot pending');
 setProgress('🤔 思考中…');
 var body={text:text,bot:currentBot,group:currentGroup,conversation_id:currentConv,attachments:attachments.map(function(a){return a.path}),chief:!!chief};
 attachments=[];renderAttachments();
 api('jobs',{method:'POST',body:JSON.stringify(body)}).then(function(r){
  if(pending.parentNode)pending.parentNode.removeChild(pending);
  if(r.error||!r.job){setProgress('');addBubble('出錯了：'+(r.error||'未知錯誤'),'bot');return}
  var prefix=r.routed_to?('（交給 '+r.routed_to+'）\n'):'';
  /* Conversation continuity: follow-ups stay with the bot that replied,
     and its memory bar becomes visible. */
  if(r.job.conversation_id)currentConv=r.job.conversation_id;
  if(r.job.bot_id&&!currentGroup){currentBot=r.job.bot_id;loadContext()}
  followJob(r.job,prefix);
 }).catch(function(e){
  if(pending.parentNode)pending.parentNode.removeChild(pending);
  setProgress('');addBubble('連線出問題，請確認 HerdingCats 視窗還開著。','bot')})}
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
function sendAsk(){var el=document.getElementById('askText');var t=el.value.trim();if(!t)return;el.value='';currentBot='';currentGroup='';currentConv='';doSend(t)}
function sendChat(){var el=document.getElementById('chatText');var t=el.value.trim();if(!t)return;el.value='';
 if(streamingJob&&currentJob){
  /* Natural interrupt: typing while it replies steers the reply. */
  addBubble('👉 '+t,'me');jobAct('steer',t);return}
 doSend(t)}
/* ---------- General assistant (default, chat-first) ---------- */
function openAssistant(){try{localStorage.setItem('hc-bot','assistant');localStorage.setItem('hc-bot-name','通用助理')}catch(e){}
 currentBot='assistant';currentGroup='';
 document.getElementById('chatTitle').textContent='💬 通用助理';
 show('chat');restoreConversation();loadContext();refreshCapture();loadSkillChips();
 setTimeout(function(){document.getElementById('chatText').focus()},60)}
function quickAction(prefix){
 if(currentView==='home'){
  var el=document.getElementById('askText');el.value=prefix;el.focus();
  el.scrollIntoView({block:'center'});return}
 openAssistant();
 var c=document.getElementById('chatText');c.value=prefix;c.focus()}
function quickSendText(t){
 if(currentView!=='chat'){currentBot='';currentGroup=''}
 doSend(t)}
function copyText(text,btn){
 function done(){if(btn){var old=btn.textContent;btn.textContent='✅ 已複製';
  setTimeout(function(){btn.textContent=old},1600)}}
 if(navigator.clipboard&&navigator.clipboard.writeText){
  navigator.clipboard.writeText(text).then(done).catch(function(){fallbackCopy()})}
 else fallbackCopy();
 function fallbackCopy(){
  var ta=document.createElement('textarea');ta.value=text;
  ta.style.position='fixed';ta.style.opacity='0';document.body.appendChild(ta);
  ta.select();try{document.execCommand('copy')}catch(e){}
  document.body.removeChild(ta);done()}}
function jobActionById(id,action,text){
 api('jobs/'+id+'/action',{method:'POST',body:JSON.stringify({action:action,text:text||''})})
 .then(function(r){
  if(r.error){addBubble('⚠️ '+r.error,'bot');return}
  if(r.job)followJob(r.job,'')}).catch(function(){
  addBubble('連線出問題，請確認 HerdingCats 視窗還開著。','bot')})}
function regenerateLast(){
 if(streamingJob)return;
 if(currentJob&&currentJob.id){jobActionById(currentJob.id,'regenerate','');return}
 if(!lastSend)return;
 currentBot=lastSend.bot;currentGroup=lastSend.group;
 doSend(lastSend.text,lastSend.chief)}
function hideFollowUps(){
 var el=document.getElementById('followUpChips');
 if(el){el.style.display='none';el.innerHTML=''}}
function showFollowUps(reply,suggestions,jobId){
 var el=document.getElementById('followUpChips');if(!el)return;
 el.innerHTML='';
 /* Prefer backend rule-based suggestions (label/text/action); fall
    back to local generic chips when the field is absent. */
 if(suggestions&&suggestions.length&&jobId){
  suggestions.slice(0,4).forEach(function(sg){
   var b=document.createElement('button');b.className='chip';
   b.textContent=sg.label||sg.text;
   b.onclick=function(){hideFollowUps();
    if(sg.action==='regenerate'||sg.action==='retry'){
     jobActionById(jobId,sg.action,'')}
    else{addBubble(sg.text,'me');jobActionById(jobId,'follow-up',sg.text)}};
   el.appendChild(b)});
 }else{
  var ideas=['繼續深入說明','舉個具體例子','整理成條列重點','用更簡單的話再說一次'];
  if(/```/.test(reply||''))ideas=['解釋這段程式','幫我加上註解','有更簡潔的寫法嗎？','整理成條列重點'];
  else if((reply||'').length>800)ideas=['幫我濃縮成三句話','整理成條列重點','列出下一步待辦','繼續深入說明'];
  ideas.forEach(function(t){
   var b=document.createElement('button');b.className='chip';b.textContent=t;
   b.onclick=function(){hideFollowUps();doSend(t)};el.appendChild(b)})}
 el.style.display='flex'}
function loadAssistant(){
 api('assistant').then(function(r){
  if(!r||r.error&&!r.quick_actions)return;
  if('demo' in r||r.pi_status)renderDemoBanner(r);
  var qa=document.getElementById('quickActions');
  if(qa&&r.quick_actions&&r.quick_actions.length){
   qa.innerHTML='';
   r.quick_actions.forEach(function(a){
    var b=document.createElement('button');b.className='chip';
    b.textContent=a.label;
    b.onclick=function(){
     currentBot=a.bot||'assistant';currentGroup='';
     var el=document.getElementById('askText');
     if(el){el.value=a.text||'';el.focus();el.scrollIntoView({block:'center'})}};
    qa.appendChild(b)});
   var open=document.createElement('button');open.className='chip';
   open.textContent='💬 打開助理對話';open.onclick=openAssistant;
   qa.appendChild(open)}
  var conv=r.conversation||{};
  var hero=document.getElementById('assistantHero');
  if(hero&&conv.turns){
   var mem=document.getElementById('assistantMemory');
   if(!mem){mem=document.createElement('div');mem.id='assistantMemory';
    mem.className='hint';mem.style.marginTop='10px';hero.appendChild(mem)}
   mem.textContent='🧠 對話記憶：記得我們聊過 '+conv.turns+' 輪，接著聊就好，不用重述背景。'}
 }).catch(function(){})}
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
   '<button class="secondary" title="之後同類動作自動核准" onclick="inboxAct(this,'+jsa(c.id)+',\'approve-always\')">✅ 永遠核准同類</button>'+
   '<button class="secondary" onclick="inboxAnswer('+jsa(c.id)+')">💬 回答</button>'}
  return '<div class="item"><b>'+esc(c.emoji||'')+' '+esc(c.title)+'</b>'+
  (meta?'<div class="hint">'+esc(meta)+'</div>':'')+
  '<div>'+esc(c.body)+'</div>'+acts+'</div>'}).join('')})}
function candActInbox(btn,id,act){if(btn){btn.disabled=true;btn.textContent='⏳ 處理中…'}
 api('growth/candidates/'+id,{method:'POST',body:JSON.stringify({action:act})}).then(function(r){
  toast(r.error?'❌ '+r.error:(act==='approve'?'🧠 已記住':'已略過，不記這條'));
  loadInbox();setTimeout(loadHealth,300)}).catch(function(){toast('❌ 連線出問題');loadInbox()})}
function inboxAct(btn,id,act){if(btn){btn.disabled=true;btn.textContent='⏳ 處理中…'}
 api('inbox/'+id+'/'+act,{method:'POST',body:'{}'}).then(function(r){
  toast(r.error?'❌ '+r.error:r.message||'✅ 處理好了');
  loadInbox();setTimeout(loadHealth,300)}).catch(function(){toast('❌ 連線出問題');loadInbox()})}
function inboxAnswer(id){var t=prompt('你的回答：');if(!t)return;
 api('inbox/'+id+'/answer',{method:'POST',body:JSON.stringify({answer:t})}).then(function(r){
  toast(r.error?'❌ '+r.error:r.message||'✅ 已回答，Bot 執行中');loadInbox();setTimeout(loadHealth,300)})}
var statusMap={Completed:'✅ 完成',Running:'⚙️ 工作中',Queued:'⏳ 排隊中',WaitingForHuman:'🔔 需要你核准',Failed:'❌ 失敗',Cancelled:'已取消',Verifying:'🔍 驗證中',Paused:'⏸️ 暫停'};
function loadTasks(){api('tasks').then(function(tasks){var el=document.getElementById('taskList');
 if(!tasks||!tasks.length){el.innerHTML='<div class="item">還沒有任務，在首頁問第一件事吧。</div>';return}
 el.innerHTML=tasks.slice().reverse().map(function(t){
  return '<div class="item" onclick="taskDetail('+jsa(t.id)+')" style="cursor:pointer"><b>'+(statusMap[t.status]||t.status)+'</b> '+esc(t.bot_id)+'：'+esc(t.objective)+'</div>'}).join('')})}
function taskDetail(id){api('tasks/'+id).then(function(r){var t=r.task;
 var routeLine=t.complexity?('<div class="hint">⚡ '+( {simple:'簡單任務',medium:'中等任務',complex:'複雜任務'}[t.complexity]||t.complexity)+' · '+(t.route_decision||'')+(t.model?' · 模型 '+esc(t.model):'')+(t.first_token_ms!=null?' · 首字 '+t.first_token_ms+'ms':'')+(t.context_chars_saved?' · context 省 '+t.context_chars_saved+' 字':'')+(t.route_reason?'（'+esc(t.route_reason)+'）':'')+'</div>'):'';
 document.getElementById('taskDetail').innerHTML='<div class="item"><b>'+esc(t.objective)+'</b><div>狀態：'+(statusMap[t.status]||t.status)+'　證據：'+esc(r.evidence_label)+'</div>'+routeLine+'<div style="white-space:pre-wrap">'+esc(t.result||t.error||'')+'</div>'+(r.diff?'<pre>'+esc(r.diff)+'</pre>':'')+'</div>'})}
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
imeSafeEnter(document.getElementById('themePrompt'),applyThemePrompt);
// ---------- Unified composer: @mention + attachments (home + chat + cat) ----------
// One implementation for every input. Previously @mention and the attach
// preview were bound only to the home askText, so chat promised "@ 交棒"
// in its placeholder but did nothing, and pasted images were invisible.
function mentionQuery(el){
 var upto=el.value.slice(0,el.selectionStart==null?el.value.length:el.selectionStart);
 var m=upto.match(/@([^\s@]*)$/);
 return m?m[1]:null}
function bindMention(el,listEl){
 if(!el||!listEl)return;
 var hits=[],sel=0;
var zhAlias={assistant:'助理',architect:'架構師',automation:'自動化','cat-helper':'貓咪小幫手','chief-of-staff':'統籌','code-reviewer':'程式審查','frontend-engineer':'前端工程師','java-engineer':'Java 工程師','python-engineer':'Python 工程師','airflow-engineer':'資料工程師','incident-doctor':'事故醫生','jira-pm':'專案經理','meeting-assistant':'會議助理','pr-reviewer':'PR 審查','uiux-designer':'設計師','verification-engineer':'驗證工程師','weekly-reporter':'週報'};

 function close(){listEl.style.display='none';hits=[]}
 function render(){
  listEl.innerHTML=hits.map(function(b,i){
   return '<div role="option" data-bot="'+esc(b.ID)+'" class="'+(i===sel?'sel':'')+'">'+esc(b.Emoji||'🤖')+' '+esc(b.Name)+(zhAlias[b.ID]?'（'+zhAlias[b.ID]+'）':'')+' <small>@'+esc(b.ID)+'</small></div>'}).join('');
  listEl.style.display=hits.length?'block':'none';
  Array.prototype.forEach.call(listEl.children,function(d,i){
   d.onmousedown=function(e){e.preventDefault();pick(i)}})}
 function pick(i){
  var b=hits[i];if(!b)return;
  var pos=el.selectionStart==null?el.value.length:el.selectionStart;
  var before=el.value.slice(0,pos).replace(/@([^\s@]*)$/,'@'+b.ID+' ');
  el.value=before+el.value.slice(pos);
  close();el.focus();
  try{el.setSelectionRange(before.length,before.length)}catch(e){}}
 el.addEventListener('input',function(){
  var q=mentionQuery(el);
  if(q===null){close();return}
  var ql=q.toLowerCase();
  hits=(botsCache||[]).filter(function(b){
   return !ql||b.ID.toLowerCase().indexOf(ql)>=0||(b.Name||'').toLowerCase().indexOf(ql)>=0||
    (zhAlias[b.ID]||'').indexOf(q)>=0||(b.Role||'').toLowerCase().indexOf(ql)>=0}).slice(0,8);
  sel=0;render()});
 el.addEventListener('keydown',function(e){
  if(!hits.length)return;
  if(e.key==='ArrowDown'){e.preventDefault();sel=Math.min(sel+1,hits.length-1);render()}
  else if(e.key==='ArrowUp'){e.preventDefault();sel=Math.max(sel-1,0);render()}
  else if((e.key==='Enter'||e.key==='Tab')&&!e.isComposing&&e.keyCode!==229){e.preventDefault();e.stopPropagation();pick(sel)}
  else if(e.key==='Escape'){close()}});
 el.addEventListener('blur',function(){setTimeout(close,150)})}
bindMention(document.getElementById('askText'),document.getElementById('mentionList'));
bindMention(document.getElementById('chatText'),document.getElementById('chatMentionList'));
// Cat helper input gets @mention too (its own list element is created here).
(function(){var cat=document.getElementById('catInput');if(!cat)return;
 var list=document.createElement('div');list.className='mentionList';list.id='catMentionList';
 cat.parentNode.style.position='relative';cat.parentNode.appendChild(list);
 bindMention(cat,list)})();
// Attachments: shared pool, chips rendered in BOTH home and chat so a
// file pasted anywhere is visible and removable wherever you send from.
function renderAttachments(){
 var html=attachments.map(function(a,i){
  var m=a.meta||{};
  var badge=m.badge?'<span class="capBadge">'+esc(m.badge)+'</span>':'';
  var dims=(m.width&&m.height)?'<span class="hint">'+m.width+'×'+m.height+'</span>':'';
  var dur=m.duration_sec?'<span class="hint">約 '+m.duration_sec.toFixed(1)+' 秒</span>':'';
  var icon=m.kind==='audio'?'🎙️':'📎';
  return '<span class="attachChip">'+(a.url?'<img src="'+a.url+'" alt="">':icon)+
  '<span>'+esc(a.name)+'</span>'+badge+dims+dur+
  '<button class="secondary" aria-label="移除附件" onclick="removeAttachment('+i+')">✕ 移除</button></span>'}).join('');
 ['attachArea','chatAttachArea'].forEach(function(id){
  var el=document.getElementById(id);if(el)el.innerHTML=html})}
function removeAttachment(i){
 var a=attachments[i];
 if(a&&a.url)URL.revokeObjectURL(a.url);
 attachments.splice(i,1);renderAttachments()}
function uploadFile(file){
 if(!file)return;
 var fd=new FormData();fd.append('file',file);
 fetch('/api/upload',{method:'POST',headers:{'X-HC-Token':token},body:fd})
 .then(function(r){return r.json()}).then(function(r){
  if(r.path){
   var isImg=file.type&&file.type.indexOf('image')===0;
   attachments.push({path:r.path,name:r.name||file.name,url:isImg?URL.createObjectURL(file):'',meta:r.meta||null});
   renderAttachments();
   toast('📎 已附加：'+(r.name||file.name)+((r.meta&&r.meta.badge)?'（'+r.meta.badge+'）':''))}
  else toast('❌ 附加失敗：'+(r.error||'未知錯誤'))})
 .catch(function(){toast('❌ 附加失敗，連線出問題')})}
function uploadFiles(files){
 Array.prototype.forEach.call(files||[],function(f){uploadFile(f)})}
['fileInput','chatFileInput'].forEach(function(id){
 var el=document.getElementById(id);if(!el)return;
 el.addEventListener('change',function(e){uploadFiles(e.target.files);e.target.value=''})});
document.addEventListener('dragover',function(e){e.preventDefault()});
document.addEventListener('drop',function(e){e.preventDefault();
 var files=e.dataTransfer?e.dataTransfer.files:[];
 if(!files||!files.length)return;
 // Bot share packs import on home; in chat (or mixed files) attach instead.
 if(files.length===1&&typeof currentView!=='undefined'&&currentView!=='chat'&&/\.json$/.test(files[0].name)){readImportFile(files[0])}
 else uploadFiles(files)});
document.addEventListener('paste',function(e){
 var items=(e.clipboardData||{}).items||[];
 var files=[];
 for(var i=0;i<items.length;i++){if(items[i].kind==='file'){var f=items[i].getAsFile();if(f)files.push(f)}}
 if(files.length){e.preventDefault();uploadFiles(files)}});
// Voice input (v0.25): browser SpeechRecognition, zh-TW, interim
// transcript goes straight into the composer. HerdingCats never
// receives the audio; recognition is the browser's own service
// (Chrome may process it via Google; Firefox has no SpeechRecognition).
var voiceRec=null,voiceBtn=null;
function toggleVoice(inputId,btn){
 var SR=window.SpeechRecognition||window.webkitSpeechRecognition;
 if(!SR){toast('🎤 這個瀏覽器不支援語音輸入（例如 Firefox 沒有 SpeechRecognition）。請改用 Chrome/Edge，或直接打字；也可以附加音訊檔（需設定轉文字工具）。');return}
 if(voiceRec){voiceRec.stop();return}
 var el=document.getElementById(inputId);if(!el)return;
 var base=el.value?el.value.replace(/\s+$/,'')+' ':'';
 var rec=new SR();rec.lang='zh-TW';rec.interimResults=true;rec.continuous=true;
 voiceRec=rec;voiceBtn=btn;
 if(btn)btn.textContent='⏹️ 停止錄音（辨識中…）';
 rec.onresult=function(e){
  var finalText='',interim='';
  for(var i=0;i<e.results.length;i++){
   if(e.results[i].isFinal)finalText+=e.results[i][0].transcript;
   else interim+=e.results[i][0].transcript}
  el.value=base+finalText+interim;el.focus()};
 rec.onerror=function(e){
  toast('🎤 語音辨識出問題：'+(e.error==='not-allowed'?'麥克風權限被拒絕，請在瀏覽器允許麥克風':e.error))};
 rec.onend=function(){voiceRec=null;if(voiceBtn)voiceBtn.textContent='🎤 語音輸入';voiceBtn=null};
 try{rec.start();toast('🎤 開始說話吧（zh-TW，文字會即時進輸入框；音訊不經 HerdingCats 上傳，辨識由瀏覽器服務處理）')}
 catch(e){voiceRec=null;if(btn)btn.textContent='🎤 語音輸入';toast('🎤 無法啟動語音辨識：'+e.message)}}

// ---------- MCP settings ----------
var mcpServersCache=[],mcpBotsCache=[],mcpToolsCache=[];
function mcpTypeChange(){
 var t=document.getElementById('mcpType').value;
 document.getElementById('mcpStdioFields').style.display=(t==='stdio'?'block':'none');
 document.getElementById('mcpHttpFields').style.display=(t==='stdio'?'none':'block')}
function loadMCP(){api('mcp').then(function(r){
 mcpServersCache=r.servers||[];mcpBotsCache=r.bots||[];
 var el=document.getElementById('mcpList');
 if(!mcpServersCache.length){
  el.innerHTML='<div class="item">還沒有 MCP server。在下面加入一個，所有 Bot 就都能用它的工具。</div>'}
 else el.innerHTML=mcpServersCache.map(function(sv){
  var cfg=sv.config||{};
  var target=cfg.url||((cfg.command||'')+' '+((cfg.args||[]).join(' ')));
  var st=sv.status||{};
  var tools=(sv.tools||[]).map(function(t){
   return '<div>🔧 '+esc(t.name)+(t.destructive?' <b>⚠️ 需核准</b>':'')+' <span class="hint">'+esc(t.description||'')+'</span></div>'}).join('');
  return '<div class="item"><b>🔌 '+esc(sv.name)+'</b> <span class="hint">'+esc(sv.transport)+(sv.disabled?' · 已停用':' · 啟用中')+
  (st.running?' · 執行中':'')+(st.server_info?' · '+esc(st.server_info):'')+'</span>'+
  '<div class="hint">'+esc(target)+'</div>'+
  (st.last_error?'<div class="errbox">⚠️ '+esc(st.last_error)+'</div>':'')+
  (tools?'<div style="margin:8px 0">'+tools+'</div>':'<div class="hint">工具清單尚未載入，按「測試連線」。</div>')+
  '<div class="row"><button class="secondary" onclick="testMCP('+jsa(sv.name)+',this)">🔌 測試連線</button>'+
  (sv.disabled
   ?'<button class="secondary" onclick="mcpServerAct('+jsa(sv.name)+',\'enable\')">啟用</button>'
   :'<button class="secondary" onclick="mcpServerAct('+jsa(sv.name)+',\'disable\')">停用</button>')+
  '<button class="secondary" onclick="mcpServerAct('+jsa(sv.name)+',\'delete\')">🗑️ 移除</button></div>'+
  '<div id="mcpTest-'+esc(sv.name)+'"></div></div>'}).join('');
 var sel=document.getElementById('mcpBotSelect');
 sel.innerHTML=mcpBotsCache.map(function(b){
  return '<option value="'+esc(b.id)+'">'+esc(b.emoji||'🤖')+' '+esc(b.name)+'（信任 '+esc(b.trust||'')+'）</option>'}).join('');
 mcpToolsCache=[];
 mcpServersCache.forEach(function(sv){(sv.tools||[]).forEach(function(t){
  mcpToolsCache.push({server:sv.name,name:t.name,destructive:t.destructive,description:t.description})})});
 renderMCPBotTools()}).catch(function(){
  document.getElementById('mcpList').innerHTML='<div class="item">MCP 載入失敗，請重新整理。</div>'})}
function renderMCPBotTools(){
 var sel=document.getElementById('mcpBotSelect');var el=document.getElementById('mcpBotTools');
 if(!sel||!el)return;
 var bot=mcpBotsCache.filter(function(b){return b.id===sel.value})[0];
 if(!mcpToolsCache.length){el.innerHTML='<div class="hint">還沒有工具清單：先加入 MCP server 並按「測試連線」。</div>';return}
 var allow=bot?bot.allowlist:null;
 el.innerHTML='<div class="hint">'+(allow&&allow.length?'目前限制為勾選的工具。':'目前全部可用，勾選後按儲存才會限制。')+'</div>'+
 mcpToolsCache.map(function(t){
  var key=t.server+'/'+t.name;
  var checked=!allow||!allow.length||allow.indexOf(key)>=0||allow.indexOf(t.server+'/*')>=0||allow.indexOf(t.name)>=0||allow.indexOf('*')>=0;
  return '<label style="display:block;padding:6px 0"><input type="checkbox" class="mcpToolPick" value="'+esc(key)+'"'+(checked?' checked':'')+'> 🔌 '+esc(key)+(t.destructive?' ⚠️需核准':'')+' <span class="hint">'+esc(t.description||'')+'</span></label>'}).join('')}
function saveMCPBotTools(clearAll){
 var bot=document.getElementById('mcpBotSelect').value;
 var tools=null;
 if(!clearAll){
  tools=Array.prototype.map.call(document.querySelectorAll('.mcpToolPick:checked'),function(c){return c.value})}
 api('mcp/bot-tools',{method:'POST',body:JSON.stringify({bot:bot,tools:tools})}).then(function(r){
  document.getElementById('mcpBotResult').innerHTML=r.error?'<div class="errbox">❌ '+esc(r.error)+'</div>'
   :'<div class="okbox">✅ 已儲存 '+(clearAll?'（全部可用）':'（'+tools.length+' 個工具）')+'</div>';
  loadMCP()})}
function testMCP(name,btn){
 if(btn){btn.disabled=true;btn.textContent='測試中…'}
 api('mcp/servers/'+encodeURIComponent(name)+'/test',{method:'POST',body:'{}'}).then(function(r){
  var el=document.getElementById('mcpTest-'+name);
  if(el)el.innerHTML=r.ok?'<div class="okbox">✅ 連線正常（'+esc(r.server_info||'')+'），'+((r.tools||[]).length)+' 個工具</div>'
   :'<div class="errbox">❌ '+esc(r.error||'連線失敗')+'</div>';
  loadMCP()})}
function mcpServerAct(name,act){
 if(act==='delete'&&!confirm('移除 MCP server '+name+'？'))return;
 api('mcp/servers/'+encodeURIComponent(name)+'/'+act,{method:'POST',body:'{}'}).then(function(r){
  toast(r.error?'❌ '+r.error:'✅ 已處理 '+name);loadMCP()})}
function parseLinesKV(text,sep){
 var out={};
 (text||'').split('\n').forEach(function(line){
  line=line.trim();if(!line)return;
  var i=line.indexOf(sep);if(i<0)return;
  out[line.slice(0,i).trim()]=line.slice(i+sep.length).trim()});
 return out}
function addMCP(){
 var name=document.getElementById('mcpName').value.trim();
 var type=document.getElementById('mcpType').value;
 var cfg={type:type};
 if(type==='stdio'){
  cfg.command=document.getElementById('mcpCommand').value.trim();
  cfg.args=document.getElementById('mcpArgs').value.split('\n').map(function(x){return x.trim()}).filter(Boolean);
  cfg.env=parseLinesKV(document.getElementById('mcpEnv').value,'=');
 }else{
  cfg.url=document.getElementById('mcpUrl').value.trim();
  cfg.headers=parseLinesKV(document.getElementById('mcpHeaders').value,':');
 }
 var el=document.getElementById('mcpAddResult');el.innerHTML='加入中…';
 api('mcp/servers',{method:'POST',body:JSON.stringify({name:name,config:cfg})}).then(function(r){
  if(r.error){el.innerHTML='<div class="errbox">❌ '+esc(r.error)+'</div>';return}
  el.innerHTML='<div class="okbox">✅ 已加入 '+esc(name)+'，測試連線中…</div>';
  api('mcp/servers/'+encodeURIComponent(name)+'/test',{method:'POST',body:'{}'}).then(function(t){
   el.innerHTML=t.ok?'<div class="okbox">✅ '+esc(name)+' 連線正常，'+((t.tools||[]).length)+' 個工具，所有 Bot 都能用了。</div>'
    :'<div class="errbox">⚠️ 已加入但測試失敗：'+esc(t.error||'')+'（檢查指令/網址/環境變數後按測試連線）</div>';
   loadMCP()})})}

function loadWelcome(){api('welcome').then(function(w){
 if(!w.show)return;
 document.getElementById('welcome').style.display='block';
 renderDemoBanner(w);
 if(w.ai_configured)document.getElementById('setupLead').innerHTML='✅ AI 連線已設定好（'+(w.ai_source==='existing-pi'?'沿用現有的 Pi 設定':'公司 LiteLLM')+'），可以開始了！';
 else if(w.existing_pi&&w.existing_pi.configured){
  document.getElementById('existingOption').style.display='block';
  document.getElementById('existingSummary').textContent='偵測到：'+(w.existing_pi.summary||'已設定');}
 document.getElementById('presetChips').innerHTML=(w.presets||[]).map(function(p){
  return '<button class="chip" onclick="usePreset('+jsa(p.Name)+',this)">'+esc(p.Label)+'</button>'}).join('');
 renderOnboarding(w.onboarding||{})})}
var onboardingCache=null;
function renderOnboarding(o){onboardingCache=o;
 if(o.demo_done){var b=document.getElementById('demoFirstBtn');if(b)b.textContent='🎉 第一個成果已完成（DEMO）— 再看一次';
  document.getElementById('demoFirstResult').innerHTML='<div class="okbox">✅ 成果已在成果庫：<button class="secondary" onclick="show(\'artifacts\');setTimeout(function(){openArtifact('+jsa(o.demo_artifact_id||'')+')},300)">看我的第一個成果</button></div>'}
 renderWeeklyDash(o.weekly_dashboard||{});
 document.getElementById('rolePackCards').innerHTML=(o.packs||[]).map(function(pv){var p=pv.pack;
  return '<div class="card"><div class="emoji">'+esc(p.emoji)+'</div><div class="name">'+esc(p.name_zh)+(pv.applied?' ✅ 已套用':'')+'</div>'+
  '<div class="job">'+esc(p.desc_zh)+'</div><div class="hint" style="margin:8px 0">'+(pv.bots||[]).map(function(b){return esc(b.Emoji)+' '+esc(b.Name)}).join('、')+'</div>'+
  '<button class="secondary" onclick="previewRolePack('+jsa(p.id)+')">👀 預覽</button> '+
  (pv.applied?'<button class="secondary" onclick="undoRolePack()">↩️ 復原</button>':'<button class="green" onclick="applyRolePack('+jsa(p.id)+')">一鍵套用</button>')+'</div>'}).join('')}
function renderWeeklyDash(wd){var el=document.getElementById('weeklyDash');if(!el)return;
 if(wd.enabled){el.innerHTML='<div class="okbox">📊 週報 dashboard 已建立（本週 '+esc(wd.current_label||'')+'，近四週）：<button class="green" onclick="show(\'spaces\')">看週報空間</button> <span class="hint">每週日自動更新，只讀本機 Pi session log 並去敏。</span></div>';return}
 if(wd.asked){el.innerHTML='<div class="hint">📊 週報 dashboard 未啟用。想開隨時執行 herdingcats onboarding weekly-dashboard。</div>';return}
 el.innerHTML='<div class="okbox"><b>📊 週報 Bot 問你</b><div>'+esc(wd.question||'')+'</div>'
 +'<div class="hint">偵測到 '+esc(wd.sessions_found||0)+' 個 Pi session（'+esc(wd.sessions_dir||'')+'）</div>'
 +'<button class="green" onclick="answerWeeklyDash(true)">好，建立週報 dashboard</button> '
 +'<button class="secondary" onclick="answerWeeklyDash(false)">先不用</button></div>'}
function answerWeeklyDash(yes){api('onboarding/weekly-dashboard',{method:'POST',body:JSON.stringify({enable:yes})}).then(function(r){
 if(r.error){alert(r.error);return}
 document.getElementById('weeklyDash').innerHTML='<div class="okbox">'+esc(r.note||r.message||'完成')
 +(yes?' <button class="green" onclick="show(\'spaces\')">看週報空間</button>':'')+'</div>'})}
function runDemoFirst(){var b=document.getElementById('demoFirstBtn');b.disabled=true;b.textContent='整理中…（DEMO）';
 api('onboarding/demo',{method:'POST',body:'{}'}).then(function(r){b.disabled=false;
  if(r.error){document.getElementById('demoFirstResult').innerHTML='<div class="errbox">❌ '+esc(r.error)+'</div>';return}
  b.textContent='🎉 第一個成果完成（DEMO）';
  document.getElementById('demoFirstResult').innerHTML='<div class="okbox">🎉 完成！<b>'+esc(r.title)+'</b> 已存進成果庫（DEMO 示範，未連 AI）。<br>'+
  '<button class="green" onclick="show(\'artifacts\');setTimeout(function(){openArtifact('+jsa(r.artifact_id)+')},300)">看成果</button> '+
  '<span class="hint">下一步：選職務範本包，再連上公司 AI，就能處理你的真實文件。</span></div>';
  loadHealth()}).catch(function(){b.disabled=false})}
function previewRolePack(id){var pv=null;(onboardingCache&&onboardingCache.packs||[]).forEach(function(x){if(x.pack.id===id)pv=x});
 if(!pv)return;var p=pv.pack;
 document.getElementById('rolePackDetail').innerHTML='<div class="okbox"><b>'+esc(p.emoji)+' '+esc(p.name_zh)+' 預覽</b>（還沒套用）<ul>'+
 (pv.changes||[]).filter(function(c){return !/版面|layout/i.test(c)}).map(function(c){return '<li>'+esc(c)+'</li>'}).join('')+'</ul><b>範例任務</b>（點了填入下方輸入框，不會自動執行）：<div class="chips">'+
 (p.examples||[]).map(function(e){return '<button class="chip" onclick="fillExample('+jsa(e.prompt)+')">'+esc(e.title)+'</button>'}).join('')+'</div>'+
 (pv.applied?'<button class="secondary" onclick="undoRolePack()">↩️ 復原這個範本包</button>':'<button class="green" onclick="applyRolePack('+jsa(p.id)+')">✅ 確認套用</button>')+'</div>'}
function fillExample(text){var t=document.getElementById('askText');if(t){t.value=text;t.focus();t.scrollIntoView({behavior:'smooth',block:'center'})}}
function applyRolePack(id){api('onboarding/apply',{method:'POST',body:JSON.stringify({pack:id})}).then(function(r){
 if(r.error){alert(r.error);return}
 document.getElementById('rolePackDetail').innerHTML='<div class="okbox">'+esc(r.message)+'<div class="chips">'+
 (r.pack.examples||[]).map(function(e){return '<button class="chip" onclick="fillExample('+jsa(e.prompt)+')">'+esc(e.title)+'</button>'}).join('')+'</div></div>';
 api('onboarding').then(renderOnboarding);loadBots();loadHealth();
 if(window.loadLayout)loadLayout()})}
function undoRolePack(){api('onboarding/undo',{method:'POST',body:'{}'}).then(function(r){
 if(r.error){alert(r.error);return}
 document.getElementById('rolePackDetail').innerHTML='<div class="okbox">'+esc(r.message)+'</div>';
 api('onboarding').then(renderOnboarding);loadBots();loadHealth();
 if(window.loadLayout)loadLayout()})}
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
function saveACPPreset(){api('setup/acp-preset',{method:'POST',body:JSON.stringify({preset:document.getElementById('acpPreset').value})}).then(function(){loadSetup()})}
function loadSetup(){api('setup').then(function(s){setupConfigured=s.configured;renderDemoBanner(s);var tr=s.transport||{};var ti=document.getElementById('transportInfo');if(ti){ti.innerHTML='目前：<b>'+esc(tr.label||tr.kind||'')+'</b>'+(tr.binary?'（'+esc(tr.binary)+'）':'')+'<br>'+esc(tr.reason||'')}var ps=document.getElementById('acpPreset');if(ps&&tr.preset)ps.value=tr.preset;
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
function toast(text,actionLabel,actionFn){var t=document.getElementById('toast');t.textContent=String(text==null?'':text);
 if(actionLabel&&actionFn){var b=document.createElement('button');b.type='button';b.textContent=actionLabel;
  b.onclick=function(){t.style.display='none';actionFn()};t.appendChild(document.createTextNode(' '));t.appendChild(b)}
 t.style.display='block';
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
  if(r.error){toast('❌ '+r.error);return}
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
  if(r.error){toast('❌ '+r.error);return}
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
 a.download=r.filename;a.click();toast('✅ 已下載 '+r.filename)}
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
  if(r.error){toast('❌ '+r.error);return}
  closeModal();loadBots();loadHealth();
  var res=r.result;
  if(res.first_bot_id){toast('✅ '+res.message,'💬 使用這個 Bot',function(){openChat(res.first_bot_id,res.first_bot_name||res.first_bot_id)})}
  else if(res.updated&&res.updated.length){toast('✅ '+res.message,'↩️ 還原備份',function(){restoreBackup(res.updated[0])})}
  else toast('✅ '+res.message)})}
function restoreBackup(botId){api('bot-import/restore',{method:'POST',body:JSON.stringify({bot_id:botId})})
 .then(function(r){if(r.error){toast('❌ '+r.error);return}
  loadBots();toast('✅ '+r.message)})}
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
  return '<option value="'+esc(p.id)+'"'+(p.current?' selected':'')+'>'+esc(p.name)+(p.pinned?' 📌':'')+'</option>'}).join('');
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
 .then(function(r){if(r.error){toast('❌ '+r.error);return}
  document.getElementById('projectResult').textContent=r.message;loadProjects();toast('✅ '+r.message)})}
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
 if(kind==='git'){setTrig('main 新 commit 就 review','git','main','','main 有新 commit {{commit}}，review 這次變更並回報風險')}
 if(kind==='schedule'){setTrig('每天早上整理','schedule','','0 9 * * 1-5','整理今天最重要的三件事並回報')}}
function setTrig(name,type,cond,cron,prompt){
 document.getElementById('trigName').value=name;document.getElementById('trigType').value=type;
 document.getElementById('trigCondition').value=cond;document.getElementById('trigCron').value=cron;
 document.getElementById('trigPrompt').value=prompt}
function loadTriggers(){api('triggers').then(function(r){
 var botSel=document.getElementById('trigBot');
 if(botsCache.length)botSel.innerHTML=botsCache.map(function(b){
  return '<option value="'+esc(b.ID)+'">'+esc(b.Name)+'（'+b.ID+'）</option>'}).join('');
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
  if(r.error){toast('❌ '+r.error);return}
  var msg=r.message;if(r.webhook_token_once)msg+=' Webhook token（只顯示一次）：'+r.webhook_token_once;
  document.getElementById('trigResult').textContent=msg;loadTriggers();toast('✅ '+r.message)})}
function triggerAct(id,act){api('triggers/'+id+'/'+act,{method:'POST',body:'{}'}).then(function(r){
 if(r.error){toast('❌ '+r.error);return}
 if(r.message)toast('✅ '+r.message);loadTriggers()})}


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
 if(r.error){toast('❌ '+r.error);return}openSkillDraft(r)})}
function saveSkillDraft(){readSkillDraftForm();
 api('skills/save',{method:'POST',body:JSON.stringify(skillDraft)}).then(function(r){
  closeModal();toast(r.error?'❌ '+r.error:'🎓 技能已存好');loadSkills();loadSkillChips();loadSkillPatterns()})}
function fmtLastUsed(sk){if(!sk.last_used_at||sk.last_used_at.indexOf('0001')===0)return '還沒用過';
 return '上次使用 '+sk.last_used_at.slice(0,16).replace('T',' ')}
function skillCardHTML(sk){
  return '<div class="item"><b>🎓 '+esc(sk.name)+'</b> <span class="hint">v'+sk.version+'・執行 '+(sk.runs||0)+' 次（成功 '+(sk.success||0)+'）・'+fmtLastUsed(sk)+
  (sk.source?'・來源 '+esc(sk.source):'')+'</span>'+
  '<div class="hint">'+esc(sk.when_to_use||'')+'</div>'+
  ((sk.pitfalls&&sk.pitfalls.length)?'<div class="hint">⚠️ 陷阱：'+esc(sk.pitfalls.join('；'))+'</div>':'')+
  '<button class="green" onclick="runSkillUI('+jsa(sk.id)+')">▶️ 執行</button>'+
  '<button class="secondary" onclick="applySkillChip('+jsa(sk.name)+');show(\'chat\')">💬 在對話套用</button>'+
  '<button class="secondary" onclick="shareSkillUI('+jsa(sk.id)+')">📤 分享技能</button></div>'}
function loadSkills(){var q='';var si=document.getElementById('skillSearch');if(si)q=si.value.trim();
 api('skills?q='+encodeURIComponent(q)).then(function(ss){
  var html=(ss&&ss.length)?ss.map(skillCardHTML).join('')
   :'<div class="item">還沒有技能。到「🎓 技能工坊」從連續對話萃取，或聊天時按「錄製技能」。</div>';
  var el=document.getElementById('skillList');if(el)el.innerHTML=html;
  var lib=document.getElementById('skillLibrary');if(lib)lib.innerHTML=html})}
function runSkillUI(id){toast('🎓 執行技能中…');
 api('skills/'+id+'/run',{method:'POST',body:'{}'}).then(function(r){
  toast(r.error?'❌ '+r.error:r.message||'🎓 技能執行中');setTimeout(loadSkills,3000)})}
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
function avatarHTML(emoji,color,size){var z=Math.round((size||44)*(window.__avatarScale||1));return '<span class="avatar" style="background:'+safeColor(color)+';width:'+z+'px;height:'+z+'px;font-size:'+Math.round(z*0.55)+'px">'+esc(emoji||'🤖')+'</span>'}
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
var lastHomeJSON='';
function loadHome(){if(homePending)return;homePending=true;api('home').then(function(h){
 if(!h||h.error)return;
 var hj=JSON.stringify(h);if(hj===lastHomeJSON)return;lastHomeJSON=hj;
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
  var inMeet=h.meeting_id&&(h.meeting||[]).indexOf(b.id)>=0;
  var dot=inMeet?'🗣️ 開會中 · 點此進入會議':(b.state==='busy'?'🟠 忙碌中':(b.state==='needs-you'?'🔴 需要你':'🟢 閒置'));
  var act=inMeet?('enterMeetingUI('+jsa(h.meeting_id)+')'):('openChat('+jsa(b.id)+','+jsa(b.name)+')');
  return '<button class="roster" data-drop-bot="'+esc(b.id)+'" data-drop-name="'+esc(b.name)+'" title="'+(inMeet?'進入 Bot 會議':'把檔案拖到這位 Bot 身上派工')+'" onclick="'+act+'">'+avatarHTML(b.emoji,b.color,36)+'<span><b>'+esc(b.name)+'</b><br><small>'+dot+'</small></span></button>'}).join('');
 setNeedsBadge(h.counts.needs_you);
 renderOffice(h);
}).catch(function(){}).then(function(){homePending=false})}
function homeInbox(btn,id,act){if(btn){btn.disabled=true;btn.textContent='⏳ 處理中…'}
 api('inbox/'+id+'/'+act,{method:'POST',body:'{}'}).then(function(r){
 toast(r.error?'❌ '+r.error:r.message||'✅ 處理好了');
 loadHome();setTimeout(loadHealth,300);loadInbox()}).catch(function(){toast('❌ 連線出問題');loadHome()})}
function homeAnswer(id){var t=prompt('你的回答：');if(!t)return;
 api('inbox/'+id+'/answer',{method:'POST',body:JSON.stringify({answer:t})}).then(function(r){
 toast(r.error?'❌ '+r.error:r.message||'✅ 已回答，Bot 執行中');loadHome();setTimeout(loadHealth,300)})}
function homeViewJob(id){show('chat');addBubble('👀 看這個工作的進度…','me');followJob({id:id},'')}
function homeJobAct(id,act){api('jobs/'+id+'/action',{method:'POST',body:JSON.stringify({action:act})}).then(function(r){
 if(r.error){toast('❌ '+r.error);return}
 if(act==='retry'&&r.job){show('chat');followJob(r.job,'')}
 else toast('✅ 已送出');setTimeout(loadHome,600)})}
function homeTaskAct(id,act){api('home/action',{method:'POST',body:JSON.stringify({kind:'task',id:id,action:act})}).then(function(r){
 if(r.error){toast('❌ '+r.error);return}
 toast('✅ '+r.message||'好了');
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
  if(r.error){toast('❌ '+r.error);return}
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
 var colors=d.color_choices.map(function(c){return '<button class="colorbtn'+(c===d.color?' oncolor':'')+'" style="background:'+safeColor(c)+'" onclick="wizSetColor('+jsa(c)+',this)" aria-label="顏色"></button>'}).join('');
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
  if(r.error){toast('❌ '+r.error);return}
  closeModal();show('chat');addBubble('🧪 試跑「'+d.name+'」：'+task,'me');
  if(r.demo)addBubble('（練習模式 DEMO：示範流程，不花 token）','bot');
  followJob(r.job,'')})}
function wizCreate(mode){var d=wizCollect();
 var auto=document.getElementById('wizAuto');
 api('bot-wizard/create',{method:'POST',body:JSON.stringify({draft:d,mode:mode,with_automation:!!(auto&&auto.checked)})}).then(function(r){
  if(r.duplicate){document.getElementById('wizResult').innerHTML='<div class="warn">⚠️ '+esc(r.error)+'</div>'+
   '<div class="chips"><button class="green" onclick="wizUseSuggested('+jsa(r.suggested_id)+')">用 '+esc(r.suggested_id)+' 建立</button></div>';return}
  if(r.error){toast('❌ '+r.error);return}
  closeModal();loadBots();loadHome();loadHealth();
  toast(r.message+((r.automation&&r.automation.length)?' '+r.automation.join('；'):''),'💬 跟它聊聊',function(){openChat(r.bot.id,r.bot.name)})})}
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
  if(r.error){toast('❌ '+r.error);return}
  closeModal();loadBots();loadHome();toast(r.message,'💬 跟它聊聊',function(){openChat(r.bot.id,r.bot.name)})})}
function openAppearance(id,name,emoji,color,tone){
 var emojis=['🐱','🤖','🦊','🦉','🐰','🐢','🌟','🔍','📰','⏰','🧪','🎨'];
 var colors=['#ffe3cc','#d9f2e3','#dbeafe','#f3e8ff','#ffe4e6','#fef3c7','#e0e7ff','#dcfce7'];
 window._appSel={emoji:emoji,color:color,tone:tone||'親切'};
 openModal('<h2>🎨 '+esc(name)+' 的頭像與個性</h2>'+
  '<div id="appPreview">'+avatarHTML(emoji,color,64)+'</div>'+
  '<label>頭像</label><div class="chips">'+emojis.map(function(e){return '<button class="chip" style="font-size:26px" onclick="appPick(\'emoji\','+jsa(e)+')">'+e+'</button>'}).join('')+'</div>'+
  '<label>底色</label><div class="chips">'+colors.map(function(c){return '<button class="colorbtn" style="background:'+safeColor(c)+'" onclick="appPick(\'color\','+jsa(c)+')"></button>'}).join('')+'</div>'+
  '<label>說話風格</label><div class="chips">'+['專業','親切','簡潔','幽默'].map(function(t){return '<button class="chip'+(t===window._appSel.tone?' onchip':'')+'" onclick="appPick(\'tone\','+jsa(t)+')">'+t+'</button>'}).join('')+'</div>'+
  '<div class="chips"><button class="green" onclick="saveAppearance('+jsa(id)+')">💾 儲存</button>'+
  '<button class="secondary" onclick="closeModal()">取消</button></div>')}
function appPick(k,v){window._appSel[k]=v;
 document.getElementById('appPreview').innerHTML=avatarHTML(window._appSel.emoji,window._appSel.color,64)}
function saveAppearance(id){var s=window._appSel;
 api('bot-wizard/appearance',{method:'POST',body:JSON.stringify({bot_id:id,emoji:s.emoji,color:s.color,tone:s.tone})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  closeModal();loadBots();loadHome();toast('🎨 頭像與個性已更新')})}

var teamRunId='',teamES=null,teamPoll=null;
function teamStatusZh(s){return {todo:'📋 待辦',running:'▶️ 進行中',waiting:'⏳ 等待',done:'✅ 完成',failed:'❌ 失敗','needs-you':'🔔 需要你',cancelled:'🛑 已取消',skipped:'⏭️ 略過',paused:'⏸️ 已暫停',completed:'✅ 已完成'}[s]||s}
function loadTeam(){api('groups').then(function(gs){var sel=document.getElementById('teamGroup');
 sel.innerHTML=(gs||[]).map(function(g){return '<option value="'+esc(g.id)+'">'+esc(g.name)+'（'+esc((g.members||[]).join('、'))+'）</option>'}).join('')});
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
   members.filter(function(m){return m!==t.bot_id}).map(function(m){return '<option value="'+esc(m)+'">'+esc(m)+'</option>'}).join('')+'</select></label></div>':'';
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
 .then(function(r){if(r.error){toast('❌ '+r.error);return}renderTeam(r.run)})}
function teamCancelTask(tid){api('team/'+teamRunId+'/action',{method:'POST',body:JSON.stringify({action:'cancel-task',task:tid})})
 .then(function(r){if(r.error){toast('❌ '+r.error);return}renderTeam(r.run)})}
function teamReassign(tid,bot){if(!bot)return;
 api('team/'+teamRunId+'/action',{method:'POST',body:JSON.stringify({action:'reassign',task:tid,bot:bot})})
 .then(function(r){if(r.error){toast('❌ '+r.error);return}renderTeam(r.run);toast('已改派給 '+bot)})}
function sendTeamSay(){var el=document.getElementById('teamSay');var t=el.value.trim();if(!t||!teamRunId)return;el.value='';
 api('team/'+teamRunId+'/message',{method:'POST',body:JSON.stringify({text:t})})
 .then(function(r){if(r.error){toast('❌ '+r.error);return}renderTeam(r.run)})}
(function(){var el=document.getElementById('teamSay');var composing=false;
 el.addEventListener('compositionstart',function(){composing=true});
 el.addEventListener('compositionend',function(){composing=false});
 el.addEventListener('keydown',function(e){
  if(e.key==='Enter'&&!e.shiftKey&&!composing&&!e.isComposing&&e.keyCode!==229){e.preventDefault();sendTeamSay()}})})();


function morningItems(el,items,empty){var h='';(items||[]).forEach(function(it){
 h+='<div class="item"><b>'+esc(it.title)+'</b>'+(it.bot_name?' <span class="hint">'+esc(it.bot_name)+'</span>':'')+
 (it.status?' <span class="hint">'+esc(it.status)+'</span>':'')+(it.body?'<div class="hint">'+esc(it.body)+'</div>':'')+'</div>'});
 document.getElementById(el).innerHTML=h||'<div class="hint">'+empty+'</div>'}
function loadMorning(){api('daily/morning').then(function(m){
 document.getElementById('morningTitle').textContent=m.greeting+'（'+m.date+'）';
 var s=m.summary||{};document.getElementById('morningSummary').textContent=
  '需要你 '+s.needs_you+' 件 · 夜間完成 '+s.night_done+' · 昨日至今 '+s.yesterday_done+' · 排程結果 '+s.trigger_runs+' · 今日建議 '+s.suggestions+' · 進行中 '+s.running+' · 主動跟進 '+(s.proactive||0);
 morningItems('morningNeeds',(m.needs_you||[]).map(function(c){return{title:c.title,body:c.body,status:c.status_zh}}),'沒有需要你決定的事 🎉');
 morningItems('morningNight',m.night_results,'昨晚沒有夜間成果');
 morningItems('morningYesterday',m.yesterday_results,'還沒有完成紀錄');
 morningItems('morningTriggers',m.trigger_results,'沒有排程/觸發結果');
 morningItems('morningSuggestions',m.suggestions,'今天還沒有建議');
 morningItems('morningRunning',m.running,'目前沒有進行中的工作');
 morningItems('morningProactive',m.proactive,'沒有待送出的主動跟進（設定頁可開啟）');
 document.getElementById('morningNote').textContent=m.honest_note||'';
 api('daily/morning/seen',{method:'POST',body:'{}'});
}).catch(function(){toast('❌ 晨報載入失敗')})}
function loadOffwork(){api('daily/offwork').then(function(r){
 var ow=r.offwork;document.getElementById('offworkStatus').innerHTML=
  ow&&ow.status==='active'?'🌙 <b>下班模式中</b>（自 '+esc(new Date(ow.started_at).toLocaleString())+'）Bot 正在跑夜間佇列，明天先看晨報。':'☀️ 目前不在下班模式。排好夜間任務後按「我下班了」。';
 var h='';(r.night_queue||[]).slice().reverse().forEach(function(n){
  h+='<div class="item"><b>'+esc(n.objective)+'</b> <span class="hint">'+esc(n.status)+(n.bot_id?' · '+esc(n.bot_id):'')+'</span>'+
  (n.error?'<div class="hint">⚠️ '+esc(n.error)+'</div>':'')+
  (n.status==='queued'?' <button class="secondary" onclick="cancelNight('+jsa(n.id)+')">取消</button>':'')+'</div>'});
 document.getElementById('nightQueue').innerHTML=h||'<div class="hint">佇列是空的</div>';
}).catch(function(){toast('❌ 下班交接載入失敗')})}
function addNight(){var v=document.getElementById('nightText').value.trim();if(!v)return;
 api('daily/night',{method:'POST',body:JSON.stringify({objective:v})}).then(function(r){
  toast(r.error?'❌ '+r.error:'🌙 已加入夜間佇列');document.getElementById('nightText').value='';loadOffwork()})}
function cancelNight(id){api('daily/night/cancel',{method:'POST',body:JSON.stringify({id:id})}).then(loadOffwork)}
function startOffwork(){api('daily/offwork/start',{method:'POST',body:'{}'}).then(function(r){toast(r.message||'🌙 已下班');loadOffwork()})}
function endOffwork(){api('daily/offwork/end',{method:'POST',body:'{}'}).then(function(r){toast(r.message||'☀️ 已結束');loadOffwork()})}
function openWidget(){window.open('/widget?token='+encodeURIComponent(token),'hc-widget','width=420,height=340')}
function toggleAutostart(){api('daily/autostart',{method:'POST',body:JSON.stringify({on:true})}).then(function(r){
 toast(r.error?'❌ '+r.error:'✅ 已設定開機自動啟動')})}
function maybeMorningFirstOpen(){api('daily/morning').then(function(m){
 if(m.first_open_today){var w=document.getElementById('welcome');
  if(!w||w.style.display==='none')show('morning')}}).catch(function(){})}

loadHealth();loadBots();if(typeof loadAssistant==='function')loadAssistant();setTimeout(maybeMorningFirstOpen,1200);loadTheme();loadLayout();loadWelcome();loadHome();
setTimeout(function(){var v='',b='',bn='';try{v=localStorage.getItem('hc-view')||'';b=localStorage.getItem('hc-bot')||'';bn=localStorage.getItem('hc-bot-name')||b}catch(e){}
 if(v==='chat'&&b){if(b==='assistant')openAssistant();else openChat(b,bn)}
 else{openAssistant()}},0);
/* v0.26 UI perf: heavy views (spaces/projects/skills) load lazily on first show(), not at startup; only the home briefing preloads. Polling below is already visibility+view gated. */
setTimeout(function(){loadBriefing()},900);
setInterval(function(){if(!document.hidden)loadHealth()},30000);
setInterval(function(){if(!document.hidden&&typeof layoutState!=='undefined'&&layoutState&&!layoutState.legacy)pollLayout()},15000);
setInterval(function(){if(!document.hidden&&currentView==='home')loadHome()},15000);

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
 if(r.error){toast('❌ '+r.error);return}
 var a=r.artifact;currentArtifact=a;
 var cur=(a.versions||[]).filter(function(v){return v.version===a.current_version})[0]||{};
 var vers=(a.versions||[]).map(function(v){
  return '<div class="hint">v'+v.version+' · '+esc(v.bot_id||'')+' · '+esc(v.note||'')+
  ' <button class="secondary" onclick="artifactVersion('+jsa(a.id)+','+v.version+')">看這版</button>'+
  (v.version!==a.current_version?' <button class="secondary" onclick="artifactDiff('+jsa(a.id)+','+v.version+','+a.current_version+')">與目前版比較</button>'+
  ' <button class="secondary" onclick="artifactRestore('+jsa(a.id)+','+v.version+')">↩️ 回復這版</button>':'（目前版）')+'</div>'}).join('');
 var note=a.kind==='mermaid'?'<div class="hint">🗺️ Mermaid 圖：下方是原始碼，可貼到支援 Mermaid 的工具看圖；下載後也能在 VSCode 預覽。</div>':'';
 document.getElementById('artifactDetail').innerHTML='<div class="item"><h3>'+esc(r.kind_label)+' '+esc(a.title)+'（v'+a.current_version+'）</h3>'+note+
 '<div id="artifactBody" class="artPreview">'+artRender(a,cur.content||'')+'</div>'+
 '<div class="row"><button onclick="artifactEdit('+jsa(a.id)+')">✏️ 就地編輯</button>'+
 '<button class="secondary" onclick="artifactRevise('+jsa(a.id)+')">🤖 請 Bot 改版</button>'+
 '<button class="secondary" onclick="artifactComment('+jsa(a.id)+')">💬 留言（'+((a.comments||[]).length)+'）</button>'+
 '<a target="_blank" href="/api/artifacts/'+a.id+'/download?format=print&token='+encodeURIComponent(token)+'"><button class="secondary">列印 / PDF</button></a></div>'+
 '<div class="row"><span class="hint">匯出成檔案（存成新成果，可預覽/下載）：</span>'+
 '<button class="secondary" onclick="exportArtifact('+jsa(a.id)+',\'pptx\')">📽️ PPTX 簡報</button>'+
 '<button class="secondary" onclick="exportArtifact('+jsa(a.id)+',\'xlsx\')">🧮 XLSX 試算表</button>'+
 '<button class="secondary" onclick="exportArtifact('+jsa(a.id)+',\'html\')">🌐 HTML 報告</button>'+
 '<button class="secondary" onclick="exportArtifact('+jsa(a.id)+',\'md\')">📄 Markdown</button>'+
 '<button class="secondary" onclick="exportArtifact('+jsa(a.id)+',\'csv\')">🧾 CSV</button>'+
 (cur.file_name?'<a href="/api/artifacts/'+a.id+'/download?token='+encodeURIComponent(token)+'"><button class="green">⬇️ 下載 '+esc(cur.file_name)+'</button></a>':'')+'</div>'+
 ((a.comments||[]).length?'<h4>留言</h4>'+a.comments.map(function(c){return '<div class="item"><b>'+esc(c.author)+'</b> <span class="hint">v'+c.version+'</span><div>'+esc(c.body)+'</div></div>'}).join(''):'')+
 '<div class="row"><button onclick="navigator.clipboard&&navigator.clipboard.writeText(document.getElementById(\'artifactBody\').innerText);toast(\'📋 已複製\')">📋 複製</button>'+
 '<button class="secondary" onclick="handoffArtifact('+jsa(a.id)+')">🤝 交給 Bot 繼續改</button>'+
 '<button class="green" onclick="artifactToSpace('+jsa(a.id)+')">🪟 一鍵變空間</button></div>'+
 '<h4>版本歷史</h4>'+vers+'<div id="artifactDiff"></div></div>';
 document.getElementById('artifactDetail').scrollIntoView()})}
function exportArtifact(id,format){
 api('artifacts/export',{method:'POST',body:JSON.stringify({id:id,format:format})}).then(function(r){
  if(r.error){toast('❌ 匯出失敗：'+r.error);return}
  toast('📦 已匯出 '+format.toUpperCase()+'，存成新成果');
  loadArtifacts();openArtifact(r.artifact_id)})}
function artifactVersion(id,v){api('artifacts/'+id).then(function(r){
 var ver=(r.artifact.versions||[]).filter(function(x){return x.version===v})[0];
 if(ver)document.getElementById('artifactBody').innerHTML=artRender(r.artifact,ver.content)})}
function artifactDiff(id,from,to){api('artifacts/diff',{method:'POST',body:JSON.stringify({id:id,from:from,to:to})}).then(function(r){
 document.getElementById('artifactDiff').innerHTML='<h4>版本差異 v'+from+' → v'+to+'</h4><pre style="white-space:pre-wrap">'+(r.diff||[]).map(function(l){var c=l.indexOf('+ ')===0?'diffAdd':(l.indexOf('- ')===0?'diffDel':'');return '<span class="'+c+'">'+esc(l)+'</span>'}).join('\n')+'</pre>'})}
function artifactRestore(id,v){if(!confirm('回復到 v'+v+'？目前版會保留在歷史裡，不會消失。'))return;
 api('artifacts/restore',{method:'POST',body:JSON.stringify({id:id,version:v})}).then(function(r){
  toast(r.error?'❌ '+r.error:'✅ '+r.message);loadArtifacts();openArtifact(id)})}
function handoffArtifact(id){
 var opts=botsCache.map(function(b){return b.ID}).join('、');
 var bot=prompt('交給哪位 Bot 審查/改進？輸入 id（例如 code-reviewer、architect）\n可選：'+opts,'code-reviewer');
 if(!bot)return;
 var ins=prompt('指示（留空＝審查並產出改進新版）：','')||'';
 api('artifacts/handoff',{method:'POST',body:JSON.stringify({id:id,bot:bot,instruction:ins})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  toast('✅ '+r.message);show('chat');addBubble('🤝 成果交接給 '+bot,'me');followJob(r.job,'')})}
function runEval(botId,name){toast('🧪 評測 '+name+' 中…');
 api('eval/'+botId+'/run',{method:'POST',body:'{}'}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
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
function msOrNA(v){return v==null?'無資料':(v+'ms')}
function loadSpeed(){var el=document.getElementById('speedCard');if(!el)return;
 api('speed').then(function(r){
  if(!r.available){el.innerHTML='<div class="item"><h3>⚡ 速度儀表</h3><div class="hint">'+esc(r.note)+'</div>'+
   '<div class="hint">Pi 預熱池：'+esc((r.pi_pool||{}).summary||'')+'；Context 快取命中 '+((r.context||{}).hits||0)+' / 未命中 '+((r.context||{}).misses||0)+'，修剪省下 '+((r.context||{}).chars_saved||0)+' 字（本次執行）</div></div>';return}
  var rows=(r.models||[]).map(function(m){return '<div class="hint"><b>'+esc(m.model)+'</b> ['+esc(m.mode||'?')+'] 樣本 '+m.samples+
   '（成功 '+m.success+' / 失敗 '+m.fail+'）· 首字 p50 '+msOrNA(m.first_token_p50_ms)+' / p95 '+msOrNA(m.first_token_p95_ms)+'（n='+m.first_token_samples+'）'+
   ' · 總時 p50 '+msOrNA(m.total_p50_ms)+' / p95 '+msOrNA(m.total_p95_ms)+'</div>'}).join('');
  el.innerHTML='<div class="item"><h3>⚡ 速度儀表（實測 '+r.sample_count+' 筆）</h3>'+rows+
   '<div class="hint">'+esc(r.note)+'</div>'+
   '<div class="hint">Pi 預熱池：'+esc((r.pi_pool||{}).summary||'')+'；Context 快取命中 '+((r.context||{}).hits||0)+' / 未命中 '+((r.context||{}).misses||0)+'，修剪省下 '+((r.context||{}).chars_saved||0)+' 字（本次執行）</div></div>'}).catch(function(){el.innerHTML='<div class="item"><h3>⚡ 速度儀表</h3><div class="hint">載入失敗，稍後再試。</div></div>'})}
function loadCost(){loadSpeed();api('cost').then(function(r){document.getElementById('askChiefDefault').checked=(r.ask_default==='chief-of-staff');
 if(r.error){document.getElementById('costBody').innerHTML=esc(r.error);return}
 var alert=r.alert==='over'?'<div class="warn">🔴 已超過每週額度</div>':(r.alert==='warn90'?'<div class="warn">🟠 已用超過 90% 額度</div>':(r.alert==='warn70'?'<div class="warn">🟡 已用超過 70% 額度</div>':''));
 document.getElementById('costBody').innerHTML='<div class="item"><b>本週額度 '+r.quota_tokens+' tokens，已用 '+r.total_tokens+'（'+r.used_pct.toFixed(1)+'%），剩餘 '+r.remaining_tokens+'</b>'+alert+
 '<div class="hint">provider 實測 '+r.measured_tokens+'、估算 '+r.estimate_tokens+'（'+r.unmeasured_tasks+' 個任務無用量回報）</div>'+
 '<div class="hint">'+(r.usd!=null?('金額 $'+r.usd.toFixed(2)+'（'+esc(r.usd_note)+'）'):esc(r.usd_note))+'</div>'+
 costBars('依 Bot',r.by_bot)+costBars('依模型',r.by_model)+costBars('依專案',r.by_project)+litellmCostHTML(r.litellm,r.weekly_budget_usd)+
 (r.suggestions||[]).map(function(s){return '<div class="hint">💡 '+esc(s)+'</div>'}).join('')+'</div>'})}
function litellmCostHTML(l,budget){if(!l)return '';
 var used=(l.used_usd==null?'拿不到（誠實顯示，不編數字）':('US$'+Number(l.used_usd).toFixed(2)));
 var pct=(l.used_pct==null?'':('（'+Number(l.used_pct).toFixed(1)+'%）'));
 var warn=(l.used_pct!=null&&l.used_pct>=80)?'<div class="warn">🟠 LiteLLM 週預算已用超過 80%</div>':'';
 return '<h3>💰 LiteLLM 週預算（已併入成本中心）</h3><div class="hint">預算 US$'+(budget||l.budget_usd||500)+'/週，已用 '+used+pct+'。'+esc(l.note||'')+'</div>'+warn+
 ((l.errors||[]).map(function(e){return '<div class="hint">ℹ️ '+esc(e)+'</div>'}).join(''))}
function saveCost(apply){
 var body={quota_tokens:parseInt(document.getElementById('costQuota').value)||0,
  cheap_model:document.getElementById('costCheap').value.trim(),
  rate_model:document.getElementById('costRateModel').value.trim(),
  rate_usd:parseFloat(document.getElementById('costRateUSD').value)||0,
  ask_default:document.getElementById('askChiefDefault').checked?'chief-of-staff':'',
  weekly_budget_usd:parseFloat(document.getElementById('costBudgetUSD').value)||0,
  apply_routing:!!apply};
 api('cost/settings',{method:'POST',body:JSON.stringify(body)}).then(function(r){
  toast(r.error?'❌ '+r.error:'✅ '+r.message);loadCost()})}
function downloadCSV(){window.location='/api/cost/csv?token='+encodeURIComponent(token)}

/* ===== UI redesign layer: theme, palette, inspector, shortcuts ===== */
var viewTitles={home:'🏠 首頁',morning:'🌅 晨報',offwork:'🌙 下班交接',weekly:'🏆 Bot 週報',wall:'🧱 私有分享牆',chat:'💬 對話',team:'👥 團隊協作',meetings:'🗣️ Bot 會議',goals:'🎯 目標',inbox:'🔔 需要你',tasks:'📋 任務',projects:'📁 專案',triggers:'⚡ 自動化',artifacts:'📦 成果庫',skills:'🎓 技能工坊',cost:'💰 成本中心',spaces:'🪟 空間',gallery:'🛍️ Gallery',settings:'⚙️ 設定'};
var currentView='home';
var _show=show;
show=function(v){var sameView=(currentView===v);currentView=v;_show(v);
 var adv=document.getElementById('advNav');
 if(adv&&['team','meetings','goals','artifacts','skills','triggers','projects','tasks','cost','settings'].indexOf(v)>=0)adv.open=true;
 var t=document.getElementById('viewTitle');if(t)t.textContent=viewTitles[v]||v;
 document.title=(needsCount>0?'('+needsCount+') ':'')+(viewTitles[v]||v)+' · HerdingCats';
 ['home','morning','offwork','weekly','wall','chat','team','meetings','goals','inbox','tasks','projects','triggers','artifacts','skills','cost','spaces','gallery','settings'].forEach(function(x){
  var b=document.getElementById('tab-'+x);if(b)b.setAttribute('aria-current',x===v?'page':'false')});
 closeSidebar();
 var m=document.getElementById('main');if(m&&!sameView)m.scrollTop=0};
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
 a.push({icon:'🎨',label:'換外觀（Gallery 商店）',hint:'客製化',run:function(){show('gallery')}});
 a.push({icon:'🏢',label:'切換辦公室場景',hint:'客製化',run:function(){show('home');toggleOffice()}});
 a.push({icon:'🛍️',label:'開啟 Gallery（mod/主題/空間）',hint:'Gallery',run:function(){show('gallery')}});
 a.push({icon:'🪟',label:'開啟 Bot 空間',hint:'空間',run:function(){show('spaces')}});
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
  return '<button class="palItem'+(i===palSel?' sel':'')+'" data-pal="'+i+'"><span>'+esc(a.icon)+'</span><span>'+esc(a.label)+'</span><small>'+esc(a.hint)+'</small></button>'}).join('')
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
 if(e.key==='Escape'){closePalette();closeHelp();toggleCat(false);closeInspector();closeSidebar();closeModal();toggleLayoutMenu(false);toggleLayoutDrawer(false);closeOfficeCard();return}
 if(typing)return;
 if(e.key==='?'){e.preventDefault();openHelp();return}
 if(pendingG){pendingG=false;
  var dest={h:'home',c:'chat',i:'inbox',t:'team',g:'goals',a:'artifacts',p:'projects',s:'settings',k:'skills'}[e.key];
  if(dest){e.preventDefault();show(dest)}return}
 if(e.key==='g'){pendingG=true;setTimeout(function(){pendingG=false},700);return}
 if(currentView==='inbox'){
  if(e.key==='j'){e.preventDefault();triageSelect(triageIdx+1)}
  else if(e.key==='k'){e.preventDefault();triageSelect(triageIdx-1)}
  else if(e.key==='a'){e.preventDefault();triageAct('approve')}
  else if(e.key==='r'){e.preventDefault();triageAct('reject')}}});

/* ---------- Skill mining: timeline, capture, patterns, draft review ---------- */
var timelineTurns=[],lastMineCheck=-1,skillSimilar=null,captureActive=false;
function loadSkillsView(){loadSkillPatterns();loadSkills();loadSkillChips();
 var sel=document.getElementById('mineBot');
 if(sel&&sel.options.length<=1){api('bots').then(function(bots){(bots||[]).forEach(function(b){
  var o=document.createElement('option');o.value=b.ID;o.textContent=b.Name;sel.appendChild(o)})})}
 loadTimeline()}
function loadSkillPatterns(){api('skills/suggestions').then(function(pats){pats=pats||[];
 var html=pats.map(function(p){
  return '<div class="item"><b>💡 '+esc(p.message)+'</b><div class="row">'+
  '<button class="green" onclick="minePattern('+jsa(JSON.stringify(p.task_ids))+')">🎓 一鍵存成技能</button>'+
  '<button class="secondary" onclick="dismissPattern('+jsa(p.key)+')">✖ 不用了</button></div></div>'}).join('');
 var a=document.getElementById('skillPatternList');if(a)a.innerHTML=html;
 var b=document.getElementById('skillPatternStrip');if(b)b.innerHTML=html}).catch(function(){})}
function dismissPattern(key){api('skills/suggestions/dismiss',{method:'POST',body:JSON.stringify({key:key})}).then(loadSkillPatterns)}
function minePattern(idsJSON){var ids=[];try{ids=JSON.parse(idsJSON)}catch(e){}
 api('skills/mine',{method:'POST',body:JSON.stringify({task_ids:ids,source:'pattern'})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}openSkillDraft(r)})}
function loadTimeline(){var bot=document.getElementById('mineBot').value;
 var topic=document.getElementById('mineTopic').value.trim();
 var days=document.getElementById('mineDays').value;
 api('skills/timeline?bot='+encodeURIComponent(bot)+'&topic='+encodeURIComponent(topic)+'&days='+days).then(function(turns){
  timelineTurns=turns||[];lastMineCheck=-1;
  var el=document.getElementById('timelineList');
  if(!timelineTurns.length){el.innerHTML='<div class="item">還沒有對話紀錄。先跟 Bot 聊幾句、做完一件事，再回來萃取。</div>';updateMineCount();return}
  el.innerHTML=timelineTurns.map(function(t,i){
   var when=(t.created_at||'').slice(0,16).replace('T',' ');
   return '<label class="item" style="display:block;cursor:pointer"><input type="checkbox" class="minePick" value="'+esc(t.task_id)+'" onclick="minePickClick(event,'+i+')"> '+
   '<b>'+esc(t.bot_name)+'</b> <span class="hint">'+esc(when)+'・'+esc(t.status)+'</span>'+
   '<div>🧑 '+esc(t.objective)+'</div>'+
   (t.result?'<div class="hint">🤖 '+esc(t.result.slice(0,180))+'</div>':'')+'</label>'}).join('');
  updateMineCount()})}
function minePickClick(ev,idx){var boxes=document.querySelectorAll('.minePick');
 if(ev.shiftKey&&lastMineCheck>=0){var lo=Math.min(lastMineCheck,idx),hi=Math.max(lastMineCheck,idx);
  for(var i=lo;i<=hi;i++)boxes[i].checked=boxes[idx].checked}
 lastMineCheck=idx;updateMineCount()}
function updateMineCount(){var n=document.querySelectorAll('.minePick:checked').length;
 var el=document.getElementById('mineSelCount');if(el)el.textContent='已選 '+n+' 輪'}
function mineSkills(useModel){var ids=[];
 document.querySelectorAll('.minePick:checked').forEach(function(b){ids.push(b.value)});
 var body={task_ids:ids,use_model:!!useModel,bot:document.getElementById('mineBot').value,
  topic:document.getElementById('mineTopic').value.trim(),days:parseInt(document.getElementById('mineDays').value)||0};
 toast('⛏️ 萃取中…');
 api('skills/mine',{method:'POST',body:JSON.stringify(body)}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  if(r.message)toast(r.message);
  openSkillDraft(r);
  if(r.job_id)pollModelDraft(r.job_id)})}
function pollModelDraft(jobId){var tries=0;
 var iv=setInterval(function(){tries++;
  api('jobs/'+jobId).then(function(r){var j=r.job||r;
   if(j.status==='done'||j.status==='error'||tries>60){clearInterval(iv);
    if(j.status!=='done')return;
    var text=j.partial_text||'';var m=text.match(/\{[\s\S]*\}/);if(!m)return;
    try{var d=JSON.parse(m[0]);
     if(d.name)document.getElementById('skName').value=d.name;
     if(d.when_to_use)document.getElementById('skWhen').value=d.when_to_use;
     if(d.steps)document.getElementById('skSteps').value=d.steps;
     if(d.output_format)document.getElementById('skOutput').value=d.output_format;
     if(d.pitfalls&&d.pitfalls.length)document.getElementById('skPitfalls').value=d.pitfalls.join('\n');
     if(d.verification)document.getElementById('skVerify').value=d.verification;
     toast('🤖 AI 精修完成，草稿已更新，檢查後再存。')}catch(e){}}}).catch(function(){clearInterval(iv)})},2000)}
function openSkillDraft(r){skillDraft=r.draft;skillSimilar=r.similar||null;
 var d=skillDraft;
 var inputs=(d.inputs||[]).map(function(i){return '{{'+i.name+'}} '+(i.label||'')}).join('、')||'（無，執行時直接做）';
 var examples=(d.examples||[]).map(function(e){return '<div class="hint">輸入：'+esc(e.input)+'<br>輸出：'+esc((e.output||'').slice(0,200))+'</div>'}).join('');
 var prov=(d.provenance||[]).length?'<div class="hint">來源對話：'+d.provenance.length+' 輪（'+esc(d.provenance.join(', '))+'）</div>':'';
 var similarHtml='';
 if(skillSimilar){similarHtml='<div class="warn">⚠️ 跟既有技能「'+esc(skillSimilar.name)+'」v'+skillSimilar.version+
  ' 很像（相似度 '+Math.round((r.similar_score||0)*100)+'%）。差異：<br>'+(r.diff||[]).map(esc).join('<br>')+
  '<div class="row"><button onclick="mergeSkillDraft()">🔀 合併進「'+esc(skillSimilar.name)+'」</button>'+
  '<span class="hint">或改個名字存成新技能。</span></div></div>'}
 var box=document.getElementById('shareModalBox');
 box.innerHTML='<h3>🎓 技能草稿（存之前都可以改）</h3>'+similarHtml+
 '<label>技能名稱</label><input type="text" id="skName" value="'+esc(d.name)+'">'+
 '<label>什麼時候用（觸發時機）</label><input type="text" id="skWhen" value="'+esc(d.when_to_use||'')+'">'+
 '<div class="hint">輸入變數：'+esc(inputs)+'</div>'+
 '<label>步驟</label><textarea id="skSteps" style="min-height:150px">'+esc(d.steps)+'</textarea>'+
 '<label>輸出格式</label><input type="text" id="skOutput" value="'+esc(d.output_format||'')+'">'+
 '<label>陷阱（對話中糾正過的，一行一個）</label><textarea id="skPitfalls" style="min-height:70px">'+esc((d.pitfalls||[]).join('\n'))+'</textarea>'+
 (examples?'<label>範例（來自實際對話）</label>'+examples:'')+prov+
 '<label>怎麼驗證</label><input type="text" id="skVerify" value="'+esc(d.verification||'')+'">'+
 '<label>🧪 試跑範例輸入（存之前先試）</label><div class="row"><input type="text" id="skSample" placeholder="例如：這週的專案進度" style="flex:1">'+
 '<button class="secondary" onclick="testSkillDraft()">🧪 試跑</button></div><div id="skTestResult"></div>'+
 '<div class="row"><button class="green" onclick="saveSkillDraft()">💾 存成技能</button>'+
 '<button class="secondary" onclick="closeModal()">取消</button></div>';
 document.getElementById('shareModal').style.display='flex'}
function readSkillDraftForm(){skillDraft.name=document.getElementById('skName').value;
 skillDraft.when_to_use=document.getElementById('skWhen').value;
 skillDraft.steps=document.getElementById('skSteps').value;
 skillDraft.output_format=document.getElementById('skOutput').value;
 skillDraft.pitfalls=document.getElementById('skPitfalls').value.split('\n').map(function(x){return x.trim()}).filter(Boolean);
 skillDraft.verification=document.getElementById('skVerify').value;return skillDraft}
function mergeSkillDraft(){if(!skillSimilar)return;readSkillDraftForm();
 api('skills/merge',{method:'POST',body:JSON.stringify({existing_id:skillSimilar.id,draft:skillDraft})}).then(function(r){
  closeModal();toast(r.error?'❌ '+r.error:r.message||'🎓 已合併');loadSkills();loadSkillPatterns()})}
function testSkillDraft(){readSkillDraftForm();
 var sample=document.getElementById('skSample').value.trim();
 var el=document.getElementById('skTestResult');el.innerHTML='<div class="hint">🧪 試跑中…</div>';
 api('skills/draft/test',{method:'POST',body:JSON.stringify({draft:skillDraft,sample:sample,bot:currentBot})}).then(function(r){
  if(r.error){el.innerHTML='<div class="errbox">❌ '+esc(r.error)+'</div>';return}
  var tries=0;var iv=setInterval(function(){tries++;
   api('jobs/'+r.job_id).then(function(jr){var j=jr.job||jr;
    if(j.status==='done'||j.status==='error'||tries>60){clearInterval(iv);
     el.innerHTML='<div class="item"><b>🧪 試跑結果</b><div>'+esc(j.partial_text||j.error||'（無輸出）')+'</div>'+
     '<div class="hint">滿意就按「存成技能」；不滿意直接改步驟再試。</div></div>'}}).catch(function(){clearInterval(iv)})},2000)})}
function toggleCapture(){if(!currentBot){toast('先選一位 Bot 聊聊，再開始錄製');return}
 if(!captureActive){api('skills/capture/start',{method:'POST',body:JSON.stringify({bot:currentBot})}).then(function(r){
   if(r.error){toast('❌ '+r.error);return}captureActive=true;renderCaptureBtn();toast(r.message)})}
 else{api('skills/capture/stop',{method:'POST',body:JSON.stringify({bot:currentBot})}).then(function(r){
   captureActive=false;renderCaptureBtn();
   if(r.error){toast('❌ '+r.error);return}
   toast('⏹️ 錄製完成，已整理成技能草稿');openSkillDraft(r)})}}
function renderCaptureBtn(){var b=document.getElementById('captureBtn');if(!b)return;
 b.textContent=captureActive?'⏹️ 停止錄製，整理成技能':'⏺️ 開始錄製技能';
 b.className=captureActive?'green':'secondary';
 var h=document.getElementById('captureHint');
 if(h)h.textContent=captureActive?'🔴 錄製中：自然地做完這件事，糾正也會記成陷阱。':'錄製後自然地跟 Bot 做完一件事，停止後自動整理成技能（糾正會變成陷阱提醒）。'}
function refreshCapture(){if(!currentBot)return;
 api('skills/capture/status?bot='+encodeURIComponent(currentBot)).then(function(r){
  captureActive=!!r.active;renderCaptureBtn()}).catch(function(){})}
function loadSkillChips(){api('skills').then(function(ss){var el=document.getElementById('skillChips');if(!el)return;
 el.innerHTML=(ss||[]).slice(0,6).map(function(sk){
  return '<button class="chip" onclick="applySkillChip('+jsa(sk.name)+')">🎓 '+esc(sk.name)+'</button>'}).join('')}).catch(function(){})}
function applySkillChip(name){var el=document.getElementById('chatText');
 el.value='/skill '+name+' ';el.focus();toast('補上這次的輸入，送出就套用技能')}


/* ---------- Customization + office mod ---------- */
var curTheme=null,themePresetsCache=[],savedThemesCache=[],lastHome=null;
function applyThemeVars(t){if(!t)return;curTheme=t;
 var r=document.documentElement.style;
 r.setProperty('--bg',safeColor(t.bg,'#fff'));r.setProperty('--sidebar',safeColor(t.sidebar,'#eee'));
 r.setProperty('--surface',safeColor(t.surface,'#fff'));r.setProperty('--surface2',safeColor(t.surface2,'#eee'));
 r.setProperty('--ink',safeColor(t.ink,'#111'));r.setProperty('--muted',safeColor(t.muted,'#666'));
 r.setProperty('--accent',safeColor(t.accent,'#36c'));r.setProperty('--accent-ink',safeColor(t.accent_ink,'#fff'));
 r.setProperty('--line',safeColor(t.line,'#ddd'));r.setProperty('--focus',t.accent);
 r.setProperty('--r',t.radius+'px');r.setProperty('--r-sm',Math.max(4,t.radius-4)+'px');
 r.setProperty('--font-scale',t.font_scale);r.setProperty('--sidebar-w',t.sidebar_width+'px');
 r.setProperty('--avatar-scale',t.avatar_scale);window.__avatarScale=t.avatar_scale;
 document.documentElement.setAttribute('data-theme',t.mode||'light');
 document.body.classList.toggle('density-compact',t.density==='compact');
 document.body.classList.toggle('layout-list',t.layout==='list');
 document.body.classList.toggle('anim-none',t.anim==='none');
 document.body.classList.toggle('anim-lively',t.anim==='lively');
 document.body.classList.toggle('font-mono',t.font==='mono');
 document.body.classList.toggle('font-serif',t.font==='serif');
 document.body.classList.toggle('effect-christmas',t.effect==='christmas');
 document.body.classList.toggle('effect-kpop',t.effect==='kpop');
 renderFestiveLayers(t);
 var scene=document.getElementById('officeScene');
 if(scene){scene.classList.toggle('on',t.scene==='office');
  scene.setAttribute('data-variant',t.scene_variant||'office');
  var hour=new Date().getHours();
  var night=t.scene_time==='night'||(t.scene_time==='auto'&&(hour>=19||hour<6));
  scene.classList.toggle('night',!!night);
  var titles={office:'🏢 Bot 辦公室',cafe:'☕ 貓咪咖啡館',space:'🚀 太空站控制台',notebook:'🌸 春日手帳小屋',beach:'🏖️ 海邊小屋辦公室',newspaper:'📰 報紙編輯室',game:'🎮 遊戲任務板',muse:'🐱 Muse 風格辦公室',grok:'⚡ Grok Bot 風格辦公室',orca:'🐋 Orca 風格辦公室',herdr:'⌨️ herdr app 風格辦公室',starship:'🚀 星艦艦橋',cyberpunk:'🌃 賽博龐克霓虹辦公室',retro:'🪟 復古 98 辦公室',holiday:'🎄 節慶小屋',christmas:'🎄 聖誕節慶辦公室',kpop:'💜 K-pop Neon 舞台'};
  var tt=document.getElementById('officeTitle');if(tt)tt.textContent=titles[t.scene_variant]||titles.office}
 var tog=document.getElementById('officeToggle');
 if(tog)tog.textContent=t.scene==='office'?'📋 經典版面':'🏢 辦公室場景';
 if(lastHome)renderOffice(lastHome)}
function themeMsg(m){var el=document.getElementById('themeMsg');if(el)el.textContent=m||''}
function loadTheme(){api('theme').then(function(r){if(!r||r.error)return;
 themePresetsCache=r.presets||[];savedThemesCache=r.saved||[];
 applyThemeVars(r.theme);
 // Onboarding first: never stack the theme guide modal over the
 // welcome card (30-second first result + role packs come first).
 if(!r.onboarded)setTimeout(function(){var w=document.getElementById('welcome');
  if(!w||w.style.display==='none')openThemeGuide(true)},900)}).catch(function(){})}
function themeChip(p){document.getElementById('themePrompt').value=p;applyThemePrompt()}
function applyThemePrompt(){var el=document.getElementById('themePrompt');var p=el.value.trim();
 if(!p){toast('打一句話，例如「深海夜晚、辦公室場景」');el.focus();return}
 api('theme/prompt',{method:'POST',body:JSON.stringify({prompt:p})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  applyThemeVars(r.theme);themeMsg(r.message||'');toast(r.message||'🎨 已套用');
  if(r.layout){renderLayout(r.layout,true);layoutShowAfterSwitch(r.layout)}})}
function applyPreset(id,promptElId){var p=promptElId?document.getElementById(promptElId).value.trim():'';
 var preset=null;themePresetsCache.forEach(function(x){if(x.id===id)preset=x});
 if(preset&&p&&p!==preset.prompt){
  api('theme/prompt',{method:'POST',body:JSON.stringify({prompt:p})}).then(function(r){
   if(r.error){toast('❌ '+r.error);return}
   applyThemeVars(r.theme);themeMsg(r.message||'');closeModal();toast(r.message||'🎨 已套用')});
  return}
 api('theme/preset',{method:'POST',body:JSON.stringify({preset_id:id})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  applyThemeVars(r.theme);themeMsg(r.message||'');closeModal();toast(r.message||'🎨 已套用')})}
function applySavedTheme(i){var t=savedThemesCache[i];if(!t)return;
 api('theme/apply',{method:'POST',body:JSON.stringify({theme:t})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  applyThemeVars(r.theme);closeModal();toast(r.message||'🎨 已套用')})}
function undoTheme(){api('theme/undo',{method:'POST',body:'{}'}).then(function(r){
 if(r.theme)applyThemeVars(r.theme);themeMsg(r.message||'');toast(r.message||'')})}
function resetTheme(){api('theme/reset',{method:'POST',body:'{}'}).then(function(r){
 if(r.theme)applyThemeVars(r.theme);themeMsg(r.message||'');toast(r.message||'')})}
function toggleOffice(){if(!curTheme){loadTheme();return}
 var t=Object.assign({},curTheme);
 t.scene=t.scene==='office'?'classic':'office';
 api('theme/apply',{method:'POST',body:JSON.stringify({theme:t})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  applyThemeVars(r.theme);
  toast(r.theme.scene==='office'?'🏢 辦公室場景開了，Bot 都在座位上':'📋 回到經典版面')})}
function saveTheme(){var name=prompt('幫這個主題取個名字：',(curTheme&&curTheme.name)||'我的主題');
 if(!name)return;
 api('theme/save',{method:'POST',body:JSON.stringify({name:name})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  savedThemesCache=r.saved||savedThemesCache;toast(r.message||'💾 已存')})}
function exportTheme(){api('theme/export',{method:'POST',body:'{}'}).then(function(r){
 if(r.error){toast('❌ '+r.error);return}
 openModal('<h2>📦 主題 mod 包</h2><div class="hint">複製下面整段給同事，他在預設畫廊按「匯入 mod 包」貼上，就能用同一套版面。</div>'+
  '<textarea id="themePackOut" style="min-height:220px">'+esc(r.content||r.pack||'')+'</textarea>'+
  '<div class="row"><button class="green" onclick="copyThemePack()">📋 複製</button>'+
  '<button class="secondary" onclick="closeModal()">完成</button></div>')})}
function copyThemePack(){var el=document.getElementById('themePackOut');el.select();
 try{navigator.clipboard.writeText(el.value);toast('📋 已複製 mod 包')}catch(e){document.execCommand('copy');toast('📋 已複製 mod 包')}}
function importTheme(){var el=document.getElementById('themePackIn');var v=el.value.trim();
 if(!v){toast('先貼上同事給的 mod 包');return}
 api('theme/import',{method:'POST',body:JSON.stringify({pack:v})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  applyThemeVars(r.theme);closeModal();toast(r.message||'📥 已匯入')})}
function openPresetGallery(){api('theme').then(function(r){
 themePresetsCache=r.presets||themePresetsCache;savedThemesCache=r.saved||[];
 var cards=themePresetsCache.map(function(p,i){var t=p.theme;
  return '<div class="presetCard"><b>'+esc(p.emoji)+' '+esc(p.name)+'</b>'+
  '<div class="hint">'+esc(p.desc)+'</div>'+
  '<div class="swatches"><span class="sw" style="background:'+safeColor(t.bg,'#eee')+'"></span>'+
  '<span class="sw" style="background:'+safeColor(t.surface,'#eee')+'"></span>'+
  '<span class="sw" style="background:'+safeColor(t.accent,'#eee')+'"></span>'+
  '<span class="sw" style="background:'+safeColor(t.ink,'#eee')+'"></span></div>'+
  '<label class="hint">對應的 prompt（可以改）</label>'+
  '<textarea id="presetPrompt'+i+'">'+esc(p.prompt)+'</textarea>'+
  '<button class="green" onclick="applyPreset('+jsa(p.id)+','+jsa('presetPrompt'+i)+')">✨ 立刻套用看變化</button></div>'}).join('');
 var saved=savedThemesCache.map(function(t,i){
  return '<button class="chip" onclick="applySavedTheme('+i+')">💾 '+esc(t.name)+'</button>'}).join('');
 openModal('<h2>🖼️ 預設畫廊：一點就變</h2>'+
  '<div class="hint">每個預設都附對應的 prompt，改幾個字再套用，馬上學會怎麼用一句話客製化。</div>'+
  '<div class="presetGrid">'+cards+'</div>'+
  (saved?'<h3>我存的主題</h3><div class="chips">'+saved+'</div>':'')+
  '<div class="row"><button class="green" onclick="saveTheme()">💾 存目前主題</button>'+
  '<button class="secondary" onclick="exportTheme()">📦 匯出 mod 包</button>'+
  '<button class="secondary" onclick="openThemeGuide()">？ 新手引導</button></div>'+
  '<h3>📥 匯入同事的 mod 包</h3>'+
  '<textarea id="themePackIn" placeholder="貼上 herdingcats-theme-mod JSON"></textarea>'+
  '<div class="row"><button onclick="importTheme()">📥 匯入並套用</button>'+
  '<button class="secondary" onclick="closeModal()">關閉</button></div>')})}
var guideStep=0;
function openThemeGuide(firstRun){guideStep=0;renderThemeGuide(firstRun)}
function renderThemeGuide(firstRun){var steps=[
 {t:'🐱 第 1 步：選一個預設，馬上看變化',b:'點下面任何一個，首頁立刻變樣。不喜歡隨時按首頁的「↩️ 復原」。',
  acts:themePresetsCache.slice(1,4).map(function(p){
   return '<button class="chip" onclick="applyPreset('+jsa(p.id)+');guideNext()">'+esc(p.emoji)+' '+esc(p.name)+'</button>'}).join('')},
 {t:'✏️ 第 2 步：改一句 prompt',b:'在首頁「🎨 換個樣子」打一句話就好，例如「深海夜晚、卡片大一點」或「粉彩、舒適、頭像放大」。',
  acts:'<button class="chip" onclick="guideTryPrompt()">🌊 試試：深海夜晚、辦公室場景</button>'},
 {t:'🏢 第 3 步：辦公室場景＋存主題',b:'辦公室裡每位 Bot 都在座位上：忙碌打字、閒置喝咖啡、需要你時舉手、團隊任務圍會議桌。喜歡的樣子按「💾 存主題」，還能匯出 mod 包分享。',
  acts:'<button class="chip" onclick="closeModal();if(curTheme&&curTheme.scene!==\'office\')toggleOffice()">🏢 開辦公室場景</button>'+
       '<button class="chip" onclick="saveTheme()">💾 存目前主題</button>'}];
 var s=steps[guideStep];
 openModal('<h2>🎨 客製化引導（貓咪小幫手陪你）</h2>'+
  '<div class="item"><b>'+esc(s.t)+'</b><div>'+esc(s.b)+'</div>'+
  '<div class="chips">'+s.acts+'</div></div>'+
  '<div class="row">'+(guideStep>0?'<button class="secondary" onclick="guideStep--;renderThemeGuide()">⬅️ 上一步</button>':'')+
  (guideStep<2?'<button class="green" onclick="guideNext()">下一步 ➤</button>'
   :'<button class="green" onclick="finishThemeGuide()">🎉 完成，開始玩</button>')+
  '<button class="secondary" onclick="finishThemeGuide()">跳過引導</button></div>'+
  '<div class="hint">之後隨時點首頁「？引導」重看，或問右下角貓咪小幫手。</div>')}
function guideNext(){guideStep=Math.min(2,guideStep+1);renderThemeGuide()}
function guideTryPrompt(){closeModal();show('home');
 var el=document.getElementById('themePrompt');el.value='深海夜晚、辦公室場景';applyThemePrompt()}
function finishThemeGuide(){closeModal();
 api('theme/onboarded',{method:'POST',body:'{}'}).catch(function(){})}
/* Gather-Town-like top-down office map (canvas, no external assets).
   Real state drives targets: busy -> own desk typing, idle -> lounge/pantry
   wander, needs-you -> standing with ! bubble, meeting -> walk into the
   meeting room and sit around the table, speaker bubble + ring. */
var office={chars:{},cam:{x:0,y:0,z:1},raf:0,last:0,fitDone:false,drag:null,moved:false,dragBot:null,deskOrder:[]};
var OW=1240,OH=780;
var officePalettes={
 office:{floor:'#e3cda6',floor2:'#dcc096',carpet:'#9db8a4',wall:'#8a6f4d',wallTop:'#a98a63',desk:'#b98a5a',deskTop:'#cfa06e',chair:'#5b7a8c',table:'#8a5a38',sofa:'#7d9b76',plant:'#3f7d44',label:'#5d4a33',rug:'#c46b4a'},
 cafe:{floor:'#e8c9a0',floor2:'#dfba8a',carpet:'#d9a05b',wall:'#7a4a28',wallTop:'#96603a',desk:'#a06a3c',deskTop:'#bb8750',chair:'#8c5a3c',table:'#7a4a28',sofa:'#b5651d',plant:'#4a7d3a',label:'#5d3a1e',rug:'#a34a2e'},
 space:{floor:'#232c4a',floor2:'#1d2540',carpet:'#2c3a63',wall:'#3d4f7d',wallTop:'#54679a',desk:'#33436e',deskTop:'#42558a',chair:'#38bdf8',table:'#2c3a63',sofa:'#3d5a8a',plant:'#2dd4bf',label:'#bcd2ff',rug:'#1e3a5f'},
 beach:{floor:'#f0dcb0',floor2:'#e8d09c',carpet:'#7fc8bc',wall:'#b08a5a',wallTop:'#c8a878',desk:'#c49a68',deskTop:'#d9b47e',chair:'#2a9d8f',table:'#a87c4f',sofa:'#48b8a8',plant:'#3a9d5c',label:'#6b5232',rug:'#e8845c'},
 notebook:{floor:'#f6e3e8',floor2:'#f0d5dd',carpet:'#f2b8c6',wall:'#c48a9c',wallTop:'#d8a8b8',desk:'#d8a0ae',deskTop:'#e8bcc6',chair:'#e5638c',table:'#c48a9c',sofa:'#f0a8bc',plant:'#6fae7d',label:'#7d4a5c',rug:'#e88ca8'},
 newspaper:{floor:'#d8d8d2',floor2:'#cbcbc4',carpet:'#a8a8a0',wall:'#555550',wallTop:'#777770',desk:'#8a8a84',deskTop:'#a0a098',chair:'#333330',table:'#666660',sofa:'#888880',plant:'#5a7d5a',label:'#333330',rug:'#999990'},
 game:{floor:'#372a5c',floor2:'#2e2450',carpet:'#4a3a7d',wall:'#5c4a99',wallTop:'#7563b3',desk:'#4a3a7d',deskTop:'#5c4a99',chair:'#a3e635',table:'#3d2f66',sofa:'#6d4ac8',plant:'#3ddc84',label:'#d9ccff',rug:'#7c3aed'},
 muse:{floor:'#ead9bd',floor2:'#e2cdaa',carpet:'#b7c4a8',wall:'#9a7c58',wallTop:'#b5946e',desk:'#c09a6b',deskTop:'#d4af7e',chair:'#7d8f6d',table:'#9a6f45',sofa:'#93a583',plant:'#4a7d44',label:'#65503a',rug:'#d97742'},
 grok:{floor:'#161616',floor2:'#101010',carpet:'#262626',wall:'#3a3a3a',wallTop:'#555555',desk:'#222222',deskTop:'#2e2e2e',chair:'#f5f5f5',table:'#1c1c1c',sofa:'#333333',plant:'#8a8a8a',label:'#d8d8d8',rug:'#444444'},
 orca:{floor:'#d7e6f2',floor2:'#c8dcee',carpet:'#7fb3dd',wall:'#3d6b99',wallTop:'#5488b8',desk:'#8fb6d9',deskTop:'#a9c8e6',chair:'#0e7fd6',table:'#2e5f8a',sofa:'#4a9fd8',plant:'#2a9d6e',label:'#1e4568',rug:'#0e7fd6'},
 starship:{floor:'#1c2440',floor2:'#161d33',carpet:'#27335c',wall:'#3d4f7d',wallTop:'#5b74ad',desk:'#2e3c63',deskTop:'#3d5084',chair:'#f59e0b',table:'#27335c',sofa:'#35507e',plant:'#2dd4bf',label:'#c7d8ff',rug:'#7c2d12'},
 cyberpunk:{floor:'#17102e',floor2:'#120b24',carpet:'#2a1650',wall:'#3b1d6e',wallTop:'#5b2ea6',desk:'#241243',deskTop:'#33195e',chair:'#ff2e88',table:'#2a1650',sofa:'#3d1a63',plant:'#22d3ee',label:'#f0abfc',rug:'#831843'},
 retro:{floor:'#b8b0a0',floor2:'#a89f8d',carpet:'#7d8a99',wall:'#6b6558',wallTop:'#8a8474',desk:'#9a8f7a',deskTop:'#b3a78e',chair:'#555f6b',table:'#7a6f5c',sofa:'#6f7d6a',plant:'#4a7d44',label:'#33302a',rug:'#8a4a3a'},
 holiday:{floor:'#e6d9bd',floor2:'#dcc9a4',carpet:'#7d9b76',wall:'#7a4a3a',wallTop:'#96604a',desk:'#a06a4a',deskTop:'#bb875e',chair:'#b91c1c',table:'#7a4a38',sofa:'#4a7d44',plant:'#2e6b34',label:'#5d3a2e',rug:'#b91c1c'},
 christmas:{floor:'#1d3a2a',floor2:'#17301f',carpet:'#7d1f2d',wall:'#5d3a2e',wallTop:'#7a4a3a',desk:'#6b4a2f',deskTop:'#85603c',chair:'#b91c1c',table:'#5d3a2e',sofa:'#2e6b34',plant:'#22c55e',label:'#fde68a',rug:'#b91c1c'},
 kpop:{floor:'#241040',floor2:'#1c0b2e',carpet:'#ff4ecd',wall:'#46237a',wallTop:'#6d28d9',desk:'#30165a',deskTop:'#46237a',chair:'#22d3ee',table:'#2a1650',sofa:'#7c3aed',plant:'#ff4ecd',label:'#fdf4ff',rug:'#831843'},
 herdr:{floor:'#16211c',floor2:'#121c17',carpet:'#1e3329',wall:'#2c4a3a',wallTop:'#3a5f4a',desk:'#1c2e26',deskTop:'#263e33',chair:'#3ddc84',table:'#1a2c24',sofa:'#274236',plant:'#3ddc84',label:'#9fe8c0',rug:'#1e4a34'}};
function officePal(){var v=(curTheme&&curTheme.scene_variant)||'office';return officePalettes[v]||officePalettes.office}
function deskPos(i){var col=i%6,row=Math.floor(i/6);return{x:105+col*118,y:150+row*138}}
function meetingSeat(i,n){var cx=1000,cy=225;var a=(i/Math.max(n,1))*Math.PI*2-Math.PI/2;
 return{x:cx+Math.cos(a)*150,y:cy+Math.sin(a)*92}}
var idleSpots=[{x:880,y:560},{x:960,y:610},{x:1060,y:560},{x:1140,y:620},{x:920,y:680},{x:1080,y:690},
 {x:120,y:660},{x:220,y:690},{x:300,y:650},{x:520,y:660},{x:620,y:690},{x:700,y:650}];
function officeRoute(from,to){
 /* Waypoints through the central corridor + meeting-room door gap. */
 var pts=[];var inMeet=function(p){return p.x>800&&p.y<400};
 var door={x:782,y:352};
 if(inMeet(from)&&!inMeet(to))pts.push({x:835,y:352},door);
 if(!inMeet(from)&&inMeet(to))pts.push(door,{x:835,y:352});
 if(Math.abs(from.y-to.y)>90&&pts.length===0)pts.push({x:from.x,y:578},{x:to.x,y:578});
 pts.push({x:to.x,y:to.y});return pts}
function renderOffice(h){lastHome=h;
 if(!curTheme||curTheme.scene!=='office')return; /* office OFF by default: zero canvas work until opened */
 if(h.desk_order)office.deskOrder=h.desk_order;
 var bots=orderedOfficeBots();var meeting={};(h.meeting||[]).forEach(function(id){meeting[id]=true});
 var meetList=h.meeting||[];var seat={};
 bots.forEach(function(b,i){seat[b.id]=i});
 bots.forEach(function(b,i){
  var c=office.chars[b.id];
  if(!c){var d=deskPos(i);c=office.chars[b.id]={x:d.x,y:d.y+34,path:[],phase:(officeHash(b.id)%628)/100,wanderAt:0}}
  c.bot=b;c.idx=i;c.seat=i;
  var target;
  if(meeting[b.id])target=meetingSeat(meetList.indexOf(b.id),meetList.length);
  else if(b.helper_for&&seat[b.helper_for]!=null&&b.state!=='needs-you'){
   /* Delegated helper stands by the parent Bot desk. */
   var pd=deskPos(seat[b.helper_for]);target={x:pd.x+64,y:pd.y+46}}
  else if(b.state==='busy'||b.state==='needs-you'){var dd=deskPos(i);target={x:dd.x,y:dd.y+34}}
  else{if(c.idleIdx==null)c.idleIdx=i%idleSpots.length;
   if(!c.path.length&&performance.now()>c.wanderAt&&!officeReduced()){
    c.wanderAt=performance.now()+11000+(officeHash(b.id)%7000);
    c.idleIdx=(c.idleIdx+5)%idleSpots.length}
   target=idleSpots[c.idleIdx]}
  var end=c.path.length?c.path[c.path.length-1]:c;
  if(Math.hypot(end.x-target.x,end.y-target.y)>8){
   if(officeReduced()){c.x=target.x;c.y=target.y;c.path=[]}
   else c.path=officeRoute(c,target)}
  c.speaking=!!(h.meeting_id&&h.meeting_speaker===b.id);
  c.inMeeting=!!meeting[b.id]});
 Object.keys(office.chars).forEach(function(id){
  if(!bots.some(function(b){return b.id===id}))delete office.chars[id]});
 officeStart()}
function officeReduced(){return (curTheme&&curTheme.anim==='none')||
 (window.matchMedia&&window.matchMedia('(prefers-reduced-motion: reduce)').matches)}
function officeStart(){if(!curTheme||curTheme.scene!=='office')return;
 var cv=document.getElementById('officeCanvas');if(!cv)return;
 if(!office.fitDone||office.cam.z<0.1){officeFit()}
 if(office.raf)return;office.last=performance.now();
 var step=function(now){office.raf=0;
  var scene=document.getElementById('officeScene');
  if(!scene||!scene.classList.contains('on'))return;
  var dt=Math.min(50,now-office.last);office.last=now;
  if(!document.hidden){officeTick(dt);officeDraw()}
  if(!officeReduced()&&!document.hidden)office.raf=requestAnimationFrame(step)};
 office.raf=requestAnimationFrame(step)}
function officeTick(dt){var speed=(curTheme&&curTheme.anim==='lively'?0.24:0.16)*dt;
 Object.keys(office.chars).forEach(function(id){var c=office.chars[id];
  c.moving=false;
  while(c.path.length){var t=c.path[0];var dx=t.x-c.x,dy=t.y-c.y;var d=Math.hypot(dx,dy);
   if(d<3){c.path.shift();continue}
   var step=Math.min(d,speed);c.x+=dx/d*step;c.y+=dy/d*step;c.moving=true;c.dir=dx<0?-1:1;break}})}
function rr(ctx,x,y,w,h,r){ctx.beginPath();ctx.moveTo(x+r,y);ctx.arcTo(x+w,y,x+w,y+h,r);
 ctx.arcTo(x+w,y+h,x,y+h,r);ctx.arcTo(x,y+h,x,y,r);ctx.arcTo(x,y,x+w,y,r);ctx.closePath()}
function officeDraw(){var cv=document.getElementById('officeCanvas');if(!cv)return;
 var wrap=document.getElementById('officeWrap');var W=wrap.clientWidth,H=cv.clientHeight;
 var dpr=window.devicePixelRatio||1;
 if(cv.width!==Math.round(W*dpr)){cv.width=Math.round(W*dpr);cv.height=Math.round(H*dpr)}
 var ctx=cv.getContext('2d');ctx.setTransform(dpr,0,0,dpr,0,0);
 var pal=officePal();var cam=office.cam;
 ctx.fillStyle=pal.floor2;ctx.fillRect(0,0,W,H);
 ctx.translate(cam.x,cam.y);ctx.scale(cam.z,cam.z);
 var now=performance.now()/1000;
 /* floor tiles */
 var vx0=Math.floor((-cam.x/cam.z)/62)*62-62,vy0=Math.floor((-cam.y/cam.z)/62)*62-62;
 var vx1=vx0+(W/cam.z)+124,vy1=vy0+(H/cam.z)+124;
 for(var tx=vx0;tx<vx1;tx+=62)for(var ty=vy0;ty<vy1;ty+=62){
  ctx.fillStyle=(Math.round(ty/62)%2===0)?pal.floor:pal.floor2;
  ctx.fillRect(tx,ty,62,62)}
 /* carpet zones */
 ctx.fillStyle=pal.carpet;rr(ctx,820,430,360,290,24);ctx.fill();
 ctx.globalAlpha=0.55;rr(ctx,45,575,715,165,24);ctx.fill();ctx.globalAlpha=1;
 /* rugs */
 ctx.fillStyle=pal.rug;ctx.globalAlpha=0.5;
 ctx.beginPath();ctx.ellipse(1000,225,205,130,0,0,7);ctx.fill();
 ctx.beginPath();ctx.ellipse(1000,590,150,78,0,0,7);ctx.fill();ctx.globalAlpha=1;
 /* windows top */
 for(var wx=70;wx<740;wx+=130){ctx.fillStyle='rgba(190,225,245,0.85)';rr(ctx,wx,14,104,44,8);ctx.fill();
  ctx.strokeStyle=pal.wall;ctx.lineWidth=4;ctx.stroke();
  ctx.beginPath();ctx.moveTo(wx+52,14);ctx.lineTo(wx+52,58);ctx.stroke()}
 /* walls: meeting room with door gap on left wall bottom */
 ctx.fillStyle=pal.wall;
 ctx.fillRect(796,44,14,240);ctx.fillRect(796,352,14,52);
 ctx.fillRect(796,44,420,14);ctx.fillRect(1202,44,14,360);ctx.fillRect(796,390,420,14);
 ctx.fillStyle=pal.wallTop;ctx.fillRect(796,44,420,5);ctx.fillRect(796,44,5,240);
 /* outer walls */
 ctx.fillStyle=pal.wall;ctx.fillRect(0,0,OW,10);ctx.fillRect(0,OH-10,OW,10);
 ctx.fillRect(0,0,10,OH);ctx.fillRect(OW-10,0,10,OH);
 /* room labels */
 ctx.fillStyle=pal.label;ctx.font='600 15px sans-serif';ctx.textAlign='left';
 var roomNames=officeRoomNames();
 ctx.fillText(roomNames[0],48,92);ctx.fillText(roomNames[1],830,92);
 ctx.fillText(roomNames[2],830,462);ctx.fillText(roomNames[3],48,612);
 ctx.fillText(roomNames[4],470,612);
 /* whiteboard */
 ctx.fillStyle='#fdfdf8';rr(ctx,905,66,190,58,6);ctx.fill();
 ctx.strokeStyle=pal.wall;ctx.lineWidth=3;ctx.stroke();
 ctx.strokeStyle='#7aa7c7';ctx.lineWidth=3;
 ctx.beginPath();ctx.moveTo(925,88);ctx.lineTo(1010,88);ctx.moveTo(925,104);ctx.lineTo(1065,104);ctx.stroke();
 /* meeting table */
 ctx.fillStyle='rgba(0,0,0,0.16)';ctx.beginPath();ctx.ellipse(1004,238,158,84,0,0,7);ctx.fill();
 ctx.fillStyle=pal.table;ctx.beginPath();ctx.ellipse(1000,228,158,84,0,0,7);ctx.fill();
 ctx.fillStyle=pal.deskTop;ctx.beginPath();ctx.ellipse(1000,220,146,76,0,0,7);ctx.fill();
 ctx.font='26px sans-serif';ctx.textAlign='center';ctx.fillText('📋💻☕',1000,232);
 /* desks */
 var bots=orderedOfficeBots();
 bots.forEach(function(b,i){var d=deskPos(i);
  ctx.fillStyle='rgba(0,0,0,0.14)';rr(ctx,d.x-48,d.y-16,100,54,10);ctx.fill();
  ctx.fillStyle=pal.desk;rr(ctx,d.x-50,d.y-24,100,54,10);ctx.fill();
  ctx.fillStyle=pal.deskTop;rr(ctx,d.x-50,d.y-24,100,14,7);ctx.fill();
  officeMonitor(ctx,b,d,now);
  ctx.fillStyle='#222';ctx.fillRect(d.x-2,d.y-14,4,6);
  ctx.fillStyle=pal.chair;ctx.beginPath();ctx.arc(d.x,d.y+42,15,0,7);ctx.fill();
  ctx.font='15px sans-serif';ctx.textAlign='center';ctx.fillText(i%3===0?'🪴':(i%3===1?'☕':'📚'),d.x+36,d.y+2)});
 /* lounge sofas + pantry + bookshelf + plants */
 var sofa=function(x,y,w){ctx.fillStyle='rgba(0,0,0,0.14)';rr(ctx,x,y+8,w,52,16);ctx.fill();
  ctx.fillStyle=pal.sofa;rr(ctx,x,y,w,52,16);ctx.fill();
  ctx.globalAlpha=0.35;ctx.fillStyle='#fff';rr(ctx,x+8,y+8,w/2-14,20,9);ctx.fill();
  rr(ctx,x+w/2+6,y+8,w/2-14,20,9);ctx.fill();ctx.globalAlpha=1};
 sofa(845,500,150);sofa(1030,500,150);sofa(935,650,170);
 ctx.fillStyle=pal.desk;rr(ctx,45,632,300,44,10);ctx.fill();
 ctx.font='24px sans-serif';ctx.textAlign='center';ctx.fillText('☕ 🍵 🥐 🍰',195,662);
 ctx.fillStyle=pal.table;rr(ctx,470,632,260,44,8);ctx.fill();
 ctx.font='22px sans-serif';ctx.fillText('📚📖📕📗📘📙',600,662);
 var plant=function(x,y,s){ctx.font=(s||34)+'px sans-serif';ctx.textAlign='center';ctx.fillText('🪴',x,y)};
 plant(770,110);plant(1175,430);plant(845,715);plant(1160,715,40);plant(400,715);plant(60,540,30);plant(760,540,30);
 officeDecor(ctx,pal,now);officeHelperLines(ctx);
 /* characters sorted by y */
 var chars=Object.keys(office.chars).map(function(id){return office.chars[id]})
  .sort(function(a,b){return a.y-b.y});
 chars.forEach(function(c){officeChar(ctx,c,now,pal)});
 if(office.dragBot&&office.dragBot.moved){
  var db=office.dragBot;
  ctx.save();ctx.globalAlpha=0.85;
  ctx.fillStyle='rgba(217,108,44,0.25)';
  ctx.beginPath();ctx.arc(db.x,db.y,34,0,7);ctx.fill();
  ctx.font='30px sans-serif';ctx.textAlign='center';
  ctx.fillText(db.emoji||'🤖',db.x,db.y+10);
  ctx.fillStyle='#26221d';ctx.font='700 13px sans-serif';
  ctx.fillText('放開換座位',db.x,db.y+52);ctx.restore()}
 var variantNow=officeVariant();
 if(variantNow==='retro'||variantNow==='herdr'||variantNow==='newspaper'){
  ctx.fillStyle='rgba(20,40,30,0.10)';
  for(var sy=0;sy<OH;sy+=4)ctx.fillRect(0,sy,OW,1.6)}
 if(variantNow==='cyberpunk'){
  ctx.fillStyle='rgba(255,46,136,0.05)';ctx.fillRect(0,0,OW,OH)}
 /* night overlay + lamp glows */
 var scene=document.getElementById('officeScene');
 if(scene&&scene.classList.contains('night')){
  ctx.fillStyle='rgba(10,16,40,0.34)';ctx.fillRect(0,0,OW,OH);
  [[200,180],[600,180],[1000,200],[1000,580],[200,650]].forEach(function(L){
   var g=ctx.createRadialGradient(L[0],L[1],10,L[0],L[1],190);
   g.addColorStop(0,'rgba(255,214,140,0.4)');g.addColorStop(1,'rgba(255,214,140,0)');
   ctx.fillStyle=g;ctx.beginPath();ctx.arc(L[0],L[1],190,0,7);ctx.fill()})}}
function officeChar(ctx,c,now,pal){var b=c.bot;if(!b)return;
 var bob=c.moving?Math.abs(Math.sin(now*11+c.phase))*4
  :(b.state==='busy'&&!c.inMeeting?Math.sin(now*9+c.phase)*1.6:Math.sin(now*2+c.phase)*1.2);
 var x=c.x,y=c.y-bob;
 ctx.fillStyle='rgba(0,0,0,0.22)';ctx.beginPath();ctx.ellipse(c.x,c.y+24,17,6,0,0,7);ctx.fill();
 if(c.speaking){ctx.strokeStyle='#f5a623';ctx.lineWidth=3.5;
  ctx.beginPath();ctx.arc(x,y-4,30+Math.sin(now*5)*3,0,7);ctx.stroke()}
 /* legs when walking */
 ctx.strokeStyle='#3a3a44';ctx.lineWidth=5;ctx.lineCap='round';
 var swing=c.moving?Math.sin(now*11+c.phase)*8:3;
 ctx.beginPath();ctx.moveTo(x-5,y+12);ctx.lineTo(x-5+swing,y+24);
 ctx.moveTo(x+5,y+12);ctx.lineTo(x+5-swing,y+24);ctx.stroke();
 /* body */
 ctx.fillStyle=safeColor(b.color);rr(ctx,x-14,y-6,28,24,10);ctx.fill();
 ctx.strokeStyle='rgba(0,0,0,0.18)';ctx.lineWidth=1.5;ctx.stroke();
 /* arms: typing / raised hand / coffee */
 ctx.strokeStyle='#e8b88a';ctx.lineWidth=5;
 if(b.state==='needs-you'&&!c.inMeeting){
  ctx.beginPath();ctx.moveTo(x+12,y);ctx.lineTo(x+22,y-20+Math.sin(now*8)*3);ctx.stroke();
  ctx.font='16px sans-serif';ctx.textAlign='center';ctx.fillText('✋',x+24,y-24+Math.sin(now*8)*3)}
 else if(b.state==='busy'&&!c.inMeeting){
  ctx.beginPath();ctx.moveTo(x-12,y+4);ctx.lineTo(x-18,y-8+Math.sin(now*13+c.phase)*3);
  ctx.moveTo(x+12,y+4);ctx.lineTo(x+18,y-8+Math.cos(now*13+c.phase)*3);ctx.stroke()}
 else{ctx.beginPath();ctx.moveTo(x-13,y+2);ctx.lineTo(x-19,y+12);
  ctx.moveTo(x+13,y+2);ctx.lineTo(x+19,y+12);ctx.stroke();
  if(!c.inMeeting&&b.state==='idle'){var act=officeActivity(c,now);
   ctx.font='15px sans-serif';ctx.textAlign='center';
   if(act==='coffee')ctx.fillText('☕',x+24,y+14);
   else if(act==='read')ctx.fillText('📖',x+22,y+16);
   else if(act==='nap')ctx.fillText('💤',x+24,y-6)}}
 /* head */
 ctx.fillStyle='#ffe0bd';ctx.beginPath();ctx.arc(x,y-20,15,0,7);ctx.fill();
 ctx.strokeStyle='rgba(0,0,0,0.15)';ctx.lineWidth=1.2;ctx.stroke();
 ctx.font='19px sans-serif';ctx.textAlign='center';ctx.fillText(b.emoji||'🤖',x,y-13);
 var hat={holiday:'🎅',christmas:'🎅',kpop:'🎤',cafe:'☕',starship:'🖖',space:'🖖',cyberpunk:'🕶️',retro:'🧢',beach:'👒'}[officeVariant()];
 if(hat&&officeHash(b.id)%3===0){ctx.font='14px sans-serif';ctx.fillText(hat,x+13,y-30)}
 if(officeActivity(c,now)==='nap'){
  ctx.fillStyle='rgba(70,90,160,0.9)';ctx.font='700 '+(13+Math.sin(now*2+c.phase)*2)+'px sans-serif';
  ctx.fillText('Z z z',x+26,y-34-Math.sin(now*1.6+c.phase)*4)}
 /* name tag */
 ctx.font='700 12px sans-serif';var nw=ctx.measureText(b.name).width+14;
 ctx.fillStyle='rgba(30,25,18,0.78)';rr(ctx,x-nw/2,y+28,nw,18,9);ctx.fill();
 ctx.fillStyle='#fff8ec';ctx.fillText(b.name,x,y+41);
 /* status bubble */
 var bubble='';
 if(c.speaking&&lastHome&&lastHome.meeting_speech)bubble='🎤 '+lastHome.meeting_speech;
 else if(b.state==='needs-you')bubble='🙋 需要你！';
 else if(c.inMeeting)bubble='🤝 開會中';
 else if(b.state==='busy'&&b.detail)bubble='💻 '+b.detail;
 else if(b.helper_for_name&&!c.inMeeting)bubble='🤝 幫 '+b.helper_for_name+' 忙';
 else{var social=officeSocialLine(c,now);if(social)bubble='💬 '+social}
 if(bubble){if(bubble.length>26)bubble=bubble.slice(0,26)+'…';
  ctx.font='12.5px sans-serif';var bw=Math.min(230,ctx.measureText(bubble).width+18);
  ctx.fillStyle='rgba(255,253,250,0.96)';rr(ctx,x-bw/2,y-72,bw,24,12);ctx.fill();
  ctx.strokeStyle='rgba(0,0,0,0.14)';ctx.lineWidth=1;ctx.stroke();
  ctx.beginPath();ctx.moveTo(x-5,y-48);ctx.lineTo(x+5,y-48);ctx.lineTo(x,y-40);ctx.closePath();
  ctx.fillStyle='rgba(255,253,250,0.96)';ctx.fill();
  ctx.fillStyle='#33302a';ctx.fillText(bubble,x,y-56)}}
/* Office completion: lounge social, per-variant decor, monitors, helpers. */
function officeVariant(){return (curTheme&&curTheme.scene_variant)||'office'}
function officeHash(s){var h=0;for(var i=0;i<s.length;i++)h=(h*31+s.charCodeAt(i))>>>0;return h}
var officeSmallTalk=['今天咖啡不錯耶 ☕','你那個 bug 修好了嗎？','休息一下，腦袋比較清楚','等等一起 review 嗎？','我剛學到一個新技能 🎓','午餐吃什麼好？','這週的週報我寫好了 📰','貓咪小幫手又在巡邏了 🐱','窗邊陽光真好 🌤️','我先瞇五分鐘…','你桌上的盆栽長大了 🪴','開會前先喝口水 💧'];
function officeActivity(c,now){
 if(!c.bot||c.bot.state!=='idle'||c.inMeeting||c.moving)return '';
 var bucket=Math.floor(now/18);
 return ['nap','coffee','read','chat'][(officeHash(c.bot.id)+bucket)%4]}
function officeSocialLine(c,now){
 if(officeActivity(c,now)!=='chat')return '';
 var best=null,bd=190;
 Object.keys(office.chars).forEach(function(id){var o=office.chars[id];
  if(o===c||!o.bot||o.bot.state!=='idle'||o.inMeeting||o.moving)return;
  var d=Math.hypot(o.x-c.x,o.y-c.y);if(d<bd){bd=d;best=o}});
 if(!best)return '';
 /* Only one of the pair speaks at a time; speaker alternates by time bucket. */
 var bucket=Math.floor(now/9);
 var pair=[c.bot.id,best.bot.id].sort().join('|');
 var speaker=(officeHash(pair)+bucket)%2===0?pair.split('|')[0]:pair.split('|')[1];
 if(speaker!==c.bot.id)return '';
 return officeSmallTalk[(officeHash(pair)+bucket)%officeSmallTalk.length]}
function orderedOfficeBots(){
 var bots=((lastHome&&lastHome.bots)||[]).slice();
 var order=(lastHome&&lastHome.desk_order)||office.deskOrder||[];
 if(!order.length)return bots;
 var rank={};order.forEach(function(id,i){rank[id]=i});
 return bots.sort(function(a,b){
  var ra=(a.id in rank)?rank[a.id]:1000+bots.indexOf(a);
  var rb=(b.id in rank)?rank[b.id]:1000+bots.indexOf(b);
  return ra-rb})}
function officeRoomNames(){
 var v=officeVariant();
 var names={
  cafe:['☕ 吧台座位','🛋️ 包廂','🌿 沙發區','🍰 咖啡吧','📖 閱讀角'],
  space:['🚀 艦橋','🖖 Ready Room','🌌 艦員休息室','🍵 複製機區','🔭 觀景窗'],
  starship:['🚀 艦橋','🖖 Ready Room','🌌 艦員休息室','🍵 複製機區','🔭 觀景窗'],
  cyberpunk:['🌃 駭客窩','🔒 密談室','💜 霓虹休息區','🥤 能量飲吧','🖥️ 伺服器角'],
  retro:['🪟 辦公桌區','📺 會議室','🛋️ 休息區','☕ 茶水間','🗄️ 檔案櫃'],
  holiday:['🎄 節慶座位','🎁 禮物會議室','🔥 壁爐休息區','🍫 熱可可吧','⭐ 聖誕樹角'],
  christmas:['🎄 聖誕座位','🎁 禮物會議室','🔥 壁爐休息區','🍫 熱可可吧','⭐ 聖誕樹角'],
  kpop:['🎤 舞台座位','💜 應援會議室','✨ 粉絲休息區','🧋 珍奶吧','📸 小卡牆'],
  beach:['🏖️ 海邊座位','🐚 會議小屋','🌴 吊床區','🍹 果汁吧','📚 閱讀角'],
  game:['🎮 任務座位','🏆 公會會議室','🛋️ 存檔點','🧪 藥水吧','📜 任務牆']};
 return names[v]||['💼 開放座位區','🗣️ 會議室','🛋️ 休息區','☕ 茶水間','📚 專注角']}
function officeDecor(ctx,pal,now){
 var v=officeVariant();
 ctx.textAlign='center';
 if(v==='cafe'){
  ctx.fillStyle='#3d2b1a';rr(ctx,430,66,220,54,8);ctx.fill();
  ctx.fillStyle='#ffe9c9';ctx.font='700 17px sans-serif';
  ctx.fillText('☕ MENU 拿鐵 · 抹茶 · 貓咪餅乾',540,90);
  ctx.font='13px sans-serif';ctx.fillText('今日特調：專注拿鐵',540,110);
  [180,420,660,1000].forEach(function(x,i){
   ctx.strokeStyle='rgba(90,60,30,0.7)';ctx.lineWidth=2;
   ctx.beginPath();ctx.moveTo(x,10);ctx.lineTo(x,44);ctx.stroke();
   ctx.font='24px sans-serif';ctx.fillText('💡',x,68+Math.sin(now*2+i)*2)});
  ctx.font='30px sans-serif';ctx.fillText('🐱',760,470);ctx.fillText('🧁🍰',250,610)}
 else if(v==='space'||v==='starship'){
  for(var i=0;i<70;i++){var sx=(officeHash('star'+i)%1200)+20;
   var sy=(officeHash('stary'+i)%700)+20;
   ctx.fillStyle='rgba(190,225,255,'+(0.35+0.3*Math.sin(now*3+i))+')';
   ctx.fillRect(sx,sy,3,3)}
  ctx.font='34px sans-serif';ctx.fillText('🪐',1120,120);ctx.fillText('🌍',90,520);
  [150,350,550].forEach(function(x,j){
   ctx.fillStyle=(Math.floor(now*2)+j)%2?'#38bdf8':'#2dd4bf';
   ctx.beginPath();ctx.arc(x,96,6,0,7);ctx.fill()});
  ctx.fillStyle='#bcd2ff';ctx.font='700 16px monospace';
  ctx.fillText('USS HERDINGCATS · NCC-貓',540,84)}
 else if(v==='cyberpunk'){
  ctx.shadowColor='#ff2e88';ctx.shadowBlur=18;
  ctx.fillStyle='#ff5ca8';ctx.font='700 30px sans-serif';
  ctx.fillText('🐱 貓咪營業中',540,96);
  ctx.shadowColor='#22d3ee';ctx.fillStyle='#67e8f9';
  ctx.font='700 22px sans-serif';ctx.fillText('NEON OFFICE 24H',1000,470);
  ctx.shadowBlur=0;
  ctx.strokeStyle='rgba(103,232,249,0.35)';ctx.lineWidth=2;
  for(var r=0;r<26;r++){var rx=(officeHash('rain'+r)%1220)+10;
   var ry=((officeHash('rainy'+r)+Math.floor(now*160))%760)+10;
   ctx.beginPath();ctx.moveTo(rx,ry);ctx.lineTo(rx-4,ry+16);ctx.stroke()}
  ctx.font='28px sans-serif';ctx.fillText('🤖',760,470)}
 else if(v==='retro'||v==='newspaper'||v==='herdr'){
  ctx.fillStyle='#c0c0c0';rr(ctx,420,58,260,62,3);ctx.fill();
  ctx.strokeStyle='#ffffff';ctx.lineWidth=3;ctx.stroke();
  ctx.fillStyle='#000080';ctx.fillRect(424,62,252,20);
  ctx.fillStyle='#ffffff';ctx.font='700 13px monospace';ctx.textAlign='left';
  ctx.fillText('HerdingCats 98',432,77);ctx.textAlign='center';
  ctx.fillStyle='#141414';ctx.font='15px monospace';
  ctx.fillText('C:/CATS> run team.exe',550,104);
  ctx.font='30px sans-serif';ctx.fillText('💾',760,470);ctx.fillText('📠',250,610)}
 else if(v==='holiday'||v==='christmas'){
  ctx.font='86px sans-serif';ctx.fillText('🎄',1140,520);
  var cols=['#e11d48','#f59e0b','#22c55e','#3b82f6','#eab308'];
  for(var t=0;t<16;t++){var tx=1108+(t%4)*22,ty=462+Math.floor(t/4)*26;
   ctx.fillStyle=cols[(t+Math.floor(now*3))%cols.length];
   ctx.beginPath();ctx.arc(tx,ty,4.5,0,7);ctx.fill()}
  for(var g=0;g<28;g++){var gx=40+g*43,gy=26+Math.sin(g*1.2)*7;
   ctx.fillStyle=cols[(g+Math.floor(now*2))%cols.length];
   ctx.beginPath();ctx.arc(gx,gy,4,0,7);ctx.fill()}
  ctx.font='30px sans-serif';ctx.fillText('🎁',860,720);ctx.fillText('🧦',90,470);
  ctx.fillText('⛄',700,720)}
 else if(v==='kpop'){
  ctx.shadowColor='#ff4ecd';ctx.shadowBlur=22;
  ctx.fillStyle='#fdf4ff';ctx.font='700 34px sans-serif';
  ctx.fillText('💜 K-POP NEON STAGE ✨',540,92);
  ctx.shadowColor='#22d3ee';ctx.fillStyle='#a5f3fc';
  ctx.font='700 20px sans-serif';ctx.fillText('🎤 COMEBACK STAGE 🎤',1000,470);
  ctx.shadowBlur=0;
  var beamCols=['rgba(255,78,205,0.20)','rgba(34,211,238,0.20)','rgba(168,85,247,0.20)'];
  [240,540,840].forEach(function(x,i){
   ctx.fillStyle=beamCols[(i+Math.floor(now))%3];
   ctx.beginPath();ctx.moveTo(x,30);ctx.lineTo(x-150,560);ctx.lineTo(x+150,560);ctx.closePath();ctx.fill();
   ctx.font='30px sans-serif';ctx.fillText('💡',x,52)});
  ctx.font='30px sans-serif';ctx.fillText('🪩',1140,150);ctx.fillText('💖',90,520);
  ctx.fillText('⭐',760,470);ctx.fillText('🎧',250,610)}
 else if(v==='beach'){
  ctx.font='40px sans-serif';ctx.fillText('⛱️',760,470);ctx.fillText('🐚',250,610)}
 else if(v==='game'){
  ctx.font='34px sans-serif';ctx.fillText('🏆',760,470);ctx.fillText('⚔️',250,610)}
 ctx.textAlign='left'}
function officeMonitor(ctx,b,d,now){
 var needs=b.state==='needs-you',busy=b.state==='busy';
 ctx.fillStyle=needs?'#fde68a':(busy?'#bfe8ff':'#20242c');
 rr(ctx,d.x-21,d.y-42,42,28,4);ctx.fill();
 ctx.strokeStyle='rgba(0,0,0,0.35)';ctx.lineWidth=1.5;ctx.stroke();
 ctx.textAlign='left';
 if(needs){
  if(Math.floor(now*2)%2===0){ctx.fillStyle='#92400e';ctx.font='700 8.5px monospace';
   ctx.fillText('APPROVE?',d.x-18,d.y-29);ctx.fillText('🔔 需要你',d.x-18,d.y-19)}}
 else if(busy){
  ctx.fillStyle='rgba(140,220,255,0.35)';rr(ctx,d.x-25,d.y-46,50,36,6);ctx.fill();
  ctx.fillStyle='#1e5f7a';ctx.font='8px monospace';
  var snip=(b.task_title||b.detail||'working').slice(0,9);
  ctx.fillText('> '+snip,d.x-18,d.y-30);
  ctx.fillText('> '+(Math.floor(now*3)%2?'▮':'…'),d.x-18,d.y-20)}
 else{
  /* Idle screensaver: drifting dots + cat, deterministic per desk. */
  for(var i=0;i<7;i++){
   var px=d.x-16+((officeHash(b.id+i)+Math.floor(now*14))%32);
   var py=d.y-38+((officeHash(i+b.id)+Math.floor(now*9))%20);
   ctx.fillStyle=['#7dd3fc','#f0abfc','#86efac'][i%3];
   ctx.fillRect(px,py,2.5,2.5)}
  ctx.font='11px sans-serif';ctx.textAlign='center';
  ctx.fillText('🐱',d.x,d.y-20);ctx.textAlign='left'}}
function officeHelperLines(ctx){
 var bots=orderedOfficeBots();var seat={};
 bots.forEach(function(b,i){seat[b.id]=i});
 ctx.save();ctx.setLineDash([6,6]);ctx.strokeStyle='rgba(217,108,44,0.75)';
 ctx.lineWidth=2.5;
 bots.forEach(function(b){
  if(!b.helper_for||!(b.helper_for in seat))return;
  var c=office.chars[b.id];if(!c||c.inMeeting)return;
  var d=deskPos(seat[b.helper_for]);
  ctx.beginPath();ctx.moveTo(c.x,c.y-10);ctx.lineTo(d.x,d.y+6);ctx.stroke()});
 ctx.restore()}

function officeFit(){var cv=document.getElementById('officeCanvas');if(!cv)return;
 var wrap=document.getElementById('officeWrap');var W=wrap.clientWidth,H=cv.clientHeight;
 if(W<50||H<50)return;
 var z=Math.min(W/OW,H/OH);office.cam.z=z;office.fitDone=true;
 office.cam.x=(W-OW*z)/2;office.cam.y=(H-OH*z)/2;officeDraw()}
function officeZoom(f){var cv=document.getElementById('officeCanvas');if(!cv)return;
 var wrap=document.getElementById('officeWrap');
 officeZoomAt(wrap.clientWidth/2,cv.clientHeight/2,f)}
function officeZoomAt(px,py,f){var cam=office.cam;
 var wx=(px-cam.x)/cam.z,wy=(py-cam.y)/cam.z;
 cam.z=Math.max(0.3,Math.min(2.6,cam.z*f));
 cam.x=px-wx*cam.z;cam.y=py-wy*cam.z;officeDraw()}
(function(){var cv=document.getElementById('officeCanvas');if(!cv)return;
 function worldPos(e){var rect=cv.getBoundingClientRect();
  return{x:(e.clientX-rect.left-office.cam.x)/office.cam.z,
   y:(e.clientY-rect.top-office.cam.y)/office.cam.z}}
 function botAt(w){var best=null,bd=48;
  Object.keys(office.chars).forEach(function(id){var c=office.chars[id];
   var d=Math.hypot(c.x-w.x,c.y-w.y);if(d<bd){bd=d;best=c}});
  return best}
 function deskSeatAt(w){var bots=orderedOfficeBots();var found=-1;
  bots.forEach(function(b,i){var d=deskPos(i);
   if(Math.abs(w.x-d.x)<56&&w.y>d.y-52&&w.y<d.y+58)found=i});
  return found}
 function inMeetingRoom(w){return w.x>796&&w.x<1216&&w.y>44&&w.y<404}
 cv.addEventListener('pointerdown',function(e){
  var w=worldPos(e);var c=botAt(w);var seat=deskSeatAt(w);
  office.moved=false;
  /* Bots seated in the meeting room are not draggable desks: a click
     there must enter the meeting, not open a bot card / start a drag. */
  if(inMeetingRoom(w)&&(lastHome&&(lastHome.meeting_id||(lastHome.meeting||[]).length))){
   office.dragBot=null;office.drag={x:e.clientX,y:e.clientY};
   cv.setPointerCapture(e.pointerId);return}
  if(c||seat>=0){
   var bots=orderedOfficeBots();
   var bot=c?c.bot:bots[seat];
   if(bot)office.dragBot={id:bot.id,name:bot.name,emoji:bot.emoji,
    fromSeat:(c?c.seat:seat),x:w.x,y:w.y,startX:e.clientX,startY:e.clientY,moved:false};
  }
  office.drag={x:e.clientX,y:e.clientY};
  cv.setPointerCapture(e.pointerId)});
 cv.addEventListener('pointermove',function(e){if(!office.drag)return;
  var dx=e.clientX-office.drag.x,dy=e.clientY-office.drag.y;
  if(Math.abs(e.clientX-(office.dragBot?office.dragBot.startX:e.clientX))+
     Math.abs(e.clientY-(office.dragBot?office.dragBot.startY:e.clientY))>7)
   office.moved=true;
  if(office.dragBot&&office.moved){
   var w=worldPos(e);office.dragBot.x=w.x;office.dragBot.y=w.y;
   office.dragBot.moved=true;officeDraw();return}
  if(!office.dragBot){
   if(Math.abs(dx)+Math.abs(dy)>4)office.moved=true;
   office.cam.x+=dx;office.cam.y+=dy;officeDraw()}
  office.drag={x:e.clientX,y:e.clientY}});
 cv.addEventListener('pointerup',function(e){
  var wasDrag=office.moved;var dragBot=office.dragBot;
  office.drag=null;office.dragBot=null;
  var w=worldPos(e);
  if(dragBot&&dragBot.moved){
   var targetSeat=deskSeatAt(w);
   var over=botAt(w);
   if(over&&over.bot.id!==dragBot.id)targetSeat=over.seat;
   var bots=orderedOfficeBots();
   if(targetSeat>=0&&targetSeat!==dragBot.fromSeat&&bots[targetSeat]){
    var order=bots.map(function(b){return b.id});
    var tmp=order[dragBot.fromSeat];
    order[dragBot.fromSeat]=order[targetSeat];order[targetSeat]=tmp;
    office.deskOrder=order;
    if(lastHome)lastHome.desk_order=order;
    renderOffice(lastHome);
    api('office/desk-order',{method:'POST',body:JSON.stringify({order:order})})
     .then(function(r){toast(r.error?'❌ '+r.error:
      '🪑 '+dragBot.name+' 和 '+bots[targetSeat].name+' 換座位了（已存好）')})
     .catch(function(){toast('❌ 座位沒存成功')});
   }else officeDraw();
   return}
  if(wasDrag)return;
  if(inMeetingRoom(w)){closeOfficeCard();officeMeetingClick();return}
  var best=botAt(w);
  if(best){
   if(best.inMeeting&&lastHome&&lastHome.meeting_id){enterMeetingUI(lastHome.meeting_id);return}
   openOfficeCard(best.bot.id);return}
  var seat=deskSeatAt(w);
  if(seat>=0){var seatBot=orderedOfficeBots()[seat];
   if(seatBot){openOfficeCard(seatBot.id);return}}
  closeOfficeCard()});
 cv.addEventListener('wheel',function(e){e.preventDefault();
  var rect=cv.getBoundingClientRect();
  officeZoomAt(e.clientX-rect.left,e.clientY-rect.top,e.deltaY<0?1.12:0.89)},{passive:false});
 window.addEventListener('resize',function(){if(office.fitDone)officeDraw()})})();
document.addEventListener('visibilitychange',function(){
 if(!document.hidden)officeStart()});


/* ---------- Layout files: window-tree renderer + hot-reload ----------
   Blocks move the existing DOM sections into panes; classic restores the
   original DOM exactly. Text blocks render via textContent only. */
var layoutState={active:'classic',effective:'classic',etag:'',layouts:[],blocks:{},legacy:true,error:'',stackSel:{}};
var layoutBlockViews={'home-zones':'home',chat:'chat','team-board':'team',inbox:'inbox',tasks:'tasks',artifacts:'artifacts',cost:'cost'};
var layoutBlockLabels={sidebar:'🧭 側邊欄',office:'🏢 辦公室','home-zones':'🏠 首頁四區',chat:'💬 對話','team-board':'👥 團隊任務板',inbox:'🔔 需要你',tasks:'📋 任務',artifacts:'📦 成果庫',cost:'💰 成本中心','cat-helper':'🐱 貓咪小幫手',text:'📝 文字'};
var layoutOrig={};
function layoutNodeEl(block){
 var ids={sidebar:'sidebar',office:'officeScene','home-zones':'view-home',chat:'view-chat','team-board':'view-team',inbox:'view-inbox',tasks:'view-tasks',artifacts:'view-artifacts',cost:'view-cost','cat-helper':'catPanel'};
 var el=ids[block]?document.getElementById(ids[block]):null;
 if(!el&&layoutOrig[block])el=layoutOrig[block].el;
 return el}
function layoutRememberOrig(){
 Object.keys(layoutBlockLabels).forEach(function(b){
  if(layoutOrig[b])return;var el=layoutNodeEl(b);
  if(el&&el.parentNode)layoutOrig[b]={el:el,parent:el.parentNode,next:el.nextSibling}})}
function layoutRestoreNodes(){
 layoutRememberOrig();
 Object.keys(layoutOrig).forEach(function(b){var o=layoutOrig[b];
  if(o.next&&o.next.parentNode===o.parent)o.parent.insertBefore(o.el,o.next);
  else o.parent.appendChild(o.el)});
 var scene=document.getElementById('officeScene');
 if(scene&&curTheme)scene.classList.toggle('on',curTheme.scene==='office');
 if(typeof applyCatState==='function')applyCatState();
 var sb=document.getElementById('sidebar');if(sb)sb.classList.remove('open');
 var scrim=document.getElementById('scrim');if(scrim)scrim.classList.remove('on')}
function layoutCollectBlocks(node,out){
 if(!node)return out;
 if(node.type==='block'&&node.block)out[node.block]=true;
 (node.children||[]).forEach(function(c){layoutCollectBlocks(c,out)});
 return out}
function layoutMountBlock(node){
 var wrap=document.createElement('div');wrap.className='layoutBlock';
 wrap.setAttribute('data-block',node.block||'text');
 if(node.block&&node.block.indexOf('space:')===0){
  var spaceID=node.block.slice(6);
  var shead=document.createElement('div');shead.className='layoutBlockHead';
  shead.textContent=node.title||('🪟 空間：'+spaceID);wrap.appendChild(shead);
  var sbody=document.createElement('div');sbody.className='layoutBlockBody';
  sbody.setAttribute('data-space-host',spaceID);wrap.appendChild(sbody);
  setTimeout(function(){mountSpace(sbody,spaceID)},30);return wrap}
 if(node.block&&node.block.indexOf('mod:')===0){
  var modName=node.block.slice(4);
  var mhead=document.createElement('div');mhead.className='layoutBlockHead';
  mhead.textContent=node.title||('🧱 mod：'+modName);wrap.appendChild(mhead);
  var mbody=document.createElement('div');mbody.className='layoutBlockBody';
  mbody.setAttribute('data-mod-host',modName);wrap.appendChild(mbody);
  setTimeout(function(){mountMod(mbody,modName)},30);return wrap}
 if(node.block==='text'){
  var tx=document.createElement('div');tx.className='layoutText';
  if(node.title){var h=document.createElement('h3');h.textContent=node.title;tx.appendChild(h)}
  var body=document.createElement('div');body.textContent=node.text||'';tx.appendChild(body);
  wrap.appendChild(tx);return wrap}
 var el=layoutNodeEl(node.block);
 if(!el){var miss=document.createElement('div');miss.className='layoutText';
  miss.textContent='找不到區塊：'+(node.block||'');wrap.appendChild(miss);return wrap}
 if(node.block!=='sidebar'&&node.block!=='office'){
  var head=document.createElement('div');head.className='layoutBlockHead';
  head.textContent=node.title||layoutBlockLabels[node.block]||node.block;wrap.appendChild(head);
  var bd=document.createElement('div');bd.className='layoutBlockBody';bd.appendChild(el);wrap.appendChild(bd)}
 else wrap.appendChild(el);
 el.style.display=(node.block==='sidebar'||node.block==='office')?'flex':'block';
 if(node.block==='office'){el.classList.add('on')}
 /* Cat helper: mounting into a layout block must never pop it open;
    visibility is owned solely by toggleCat()/applyCatState(). */
 if(node.block==='cat-helper'&&typeof applyCatState==='function')applyCatState();
 return wrap}
function layoutRenderNode(node,path){
 if(!node)return document.createElement('div');
 if(node.type==='block')return layoutMountBlock(node);
 if(node.type==='stack'){
  var wrap=document.createElement('div');wrap.className='layoutStack';
  var tabs=document.createElement('div');tabs.className='layoutTabs';
  var body=document.createElement('div');body.className='layoutStackBody';
  var kids=node.children||[];
  var sel=layoutState.stackSel[path]||0;if(sel>=kids.length)sel=0;
  kids.forEach(function(kid,i){
   var btn=document.createElement('button');btn.type='button';
   btn.textContent=kid.title||layoutBlockLabels[kid.block]||kid.type;
   if(i===sel)btn.className='on';
   btn.onclick=function(){layoutState.stackSel[path]=i;
    Array.prototype.forEach.call(tabs.children,function(b,j){b.className=(j===i?'on':'')});
    while(body.firstChild)body.removeChild(body.firstChild);
    body.appendChild(layoutRenderNode(kid,path+'/'+i));
    layoutAfterMount()};
   tabs.appendChild(btn)});
  if(kids.length)body.appendChild(layoutRenderNode(kids[sel],path+'/'+sel));
  wrap.appendChild(tabs);wrap.appendChild(body);return wrap}
 var box=document.createElement('div');
 box.className=(node.type==='column')?'layoutCol':'layoutRow';
 (node.children||[]).forEach(function(kid,i){
  if(kid.floating)return;
  var pane=document.createElement('div');pane.className='layoutPane';
  pane.style.flex=(kid.weight||1)+' 1 0';
  if(kid.min_w)pane.style.minWidth=kid.min_w+'px';
  if(kid.min_h)pane.style.minHeight=kid.min_h+'px';
  pane.appendChild(layoutRenderNode(kid,path+'/'+i));box.appendChild(pane)});
 return box}
function layoutFloatingNode(layout){
 if(layout.floating)return layout.floating;
 var found=null;
 (function walk(n){if(!n||found)return;
  if(n.type==='block'&&n.floating){found=n;return}
  (n.children||[]).forEach(walk)})(layout.root);
 return found}
function layoutAfterMount(){
 if(layoutState.blocks.office){office.fitDone=false;
  setTimeout(function(){officeFit();if(lastHome)renderOffice(lastHome)},60)}
 if(layoutState.blocks.inbox)loadInbox();
 if(layoutState.blocks.tasks)loadTasks();
 if(layoutState.blocks.artifacts)loadArtifacts();
 if(layoutState.blocks.cost)loadCost();
 if(layoutState.blocks['team-board'])loadTeam();
 if(layoutState.blocks['home-zones']||layoutState.blocks.office)loadHome();
 document.querySelectorAll('[data-mod-host]').forEach(function(el){
  if(!el.querySelector('iframe'))mountMod(el,el.getAttribute('data-mod-host'))});
 document.querySelectorAll('[data-space-host]').forEach(function(el){
  if(!el.querySelector('iframe'))mountSpace(el,el.getAttribute('data-space-host'))})}
var layoutMigrating=false,layoutMigrateAt=0;
function layoutPayloadIsClassic(payload){
 if(!payload)return true;
 var name=(payload.layout&&payload.layout.name)||payload.effective||payload.active||'classic';
 return name==='classic'&&(payload.active||'classic')==='classic'&&
  (payload.effective||payload.active||'classic')==='classic'}
function migrateLayoutToClassic(payload,quiet){
 /* Stored non-classic layout -> classic on load. Render classic DOM
    immediately (no flash of the old layout, no cat pop), then persist
    the migration through the existing reset endpoint. */
 layoutState.active='classic';layoutState.effective='classic';
 layoutState.legacy=true;layoutState.blocks={};layoutState.error='';
 layoutRememberOrig();layoutRestoreNodes();
 var root=document.getElementById('layoutRoot');
 if(root){root.style.display='none';root.innerHTML=''}
 var mainEl=document.getElementById('mainScroll');if(mainEl)mainEl.style.display='';
 var drawer=document.getElementById('layoutDrawer');
 if(drawer)drawer.classList.remove('open');
 var dt=document.getElementById('layoutDrawerToggle');if(dt)dt.style.display='none';
 document.body.classList.remove('layout-retro98');
 layoutUpdateButton();
 if(typeof applyCatState==='function')applyCatState();
 if(layoutMigrating||Date.now()-layoutMigrateAt<15000)return;
 layoutMigrating=true;layoutMigrateAt=Date.now();
 api('layouts/reset',{method:'POST',body:'{}'}).then(function(r){
  layoutMigrating=false;
  if(r&&r.layout&&layoutPayloadIsClassic(r))renderLayout(r,true);
 }).catch(function(){layoutMigrating=false})}
function renderLayout(payload,quiet){
 if(!payload||!payload.layout)return;
 if(!layoutPayloadIsClassic(payload)){migrateLayoutToClassic(payload,quiet);return}
 var prevError=layoutState.error;
 layoutState.active=payload.active||'classic';
 layoutState.effective=payload.effective||layoutState.active;
 layoutState.etag=payload.etag||payload.version||'';
 layoutState.error=payload.error||'';
 if(payload.layouts)layoutState.layouts=payload.layouts;
 var layout=payload.layout;
 var isClassicTree=(layoutState.effective==='classic'&&layout.name==='classic');
 layoutState.legacy=isClassicTree;
 layoutRememberOrig();
 layoutRestoreNodes();
 var root=document.getElementById('layoutRoot');
 var mainEl=document.getElementById('mainScroll');
 var drawer=document.getElementById('layoutDrawer');
 var drawerToggle=document.getElementById('layoutDrawerToggle');
 document.body.classList.toggle('layout-retro98',layout.style==='retro98'||layout.name==='retro98');
 if(isClassicTree){
  layoutState.blocks={};
  root.style.display='none';root.innerHTML='';
  if(mainEl)mainEl.style.display='';
  drawer.classList.remove('open');drawerToggle.style.display='none';
  document.getElementById('layoutDrawerBody').innerHTML='';
 }else{
  layoutState.blocks=layoutCollectBlocks(layout.root,{});
  var floating=layoutFloatingNode(layout);
  if(floating&&floating.block)layoutState.blocks[floating.block]=true;
  if(layoutState.blocks.office&&layoutState.blocks['home-zones']){
   var sceneEl=layoutNodeEl('office');
   if(sceneEl&&sceneEl.parentNode)sceneEl.parentNode.removeChild(sceneEl)}
  while(root.firstChild)root.removeChild(root.firstChild);
  root.appendChild(layoutRenderNode(layout.root,'root'));
  root.style.display='block';
  if(mainEl)mainEl.style.display='none';
  var dbody=document.getElementById('layoutDrawerBody');
  while(dbody.firstChild)dbody.removeChild(dbody.firstChild);
  if(floating){
   document.getElementById('layoutDrawerTitle').textContent=
    floating.title||layoutBlockLabels[floating.block]||'抽屜';
   dbody.appendChild(layoutMountBlock(floating));
   drawerToggle.textContent='🧩 '+(layoutBlockLabels[floating.block]||'抽屜');
   drawerToggle.style.display='block';
  }else{drawer.classList.remove('open');drawerToggle.style.display='none'}
  layoutAfterMount();
 }
 layoutUpdateButton();layoutRenderMenu();
 if(typeof applyCatState==='function')applyCatState();
 if(!quiet&&payload.message&&layoutPayloadIsClassic(payload))toast(payload.message)}
function layoutUpdateButton(){
 var btn=document.getElementById('layoutBtn');if(!btn)return;
 btn.style.display='none';btn.setAttribute('aria-hidden','true');btn.tabIndex=-1;
 btn.textContent='🧩 版面：經典 ▾'}
function layoutRenderMenu(){
 var menu=document.getElementById('layoutMenu');if(!menu)return;
 var html='<div class="hint" style="padding:4px 8px">版面是 ~/.herdingcats/layouts/*.json，改檔存檔即時生效（hot-reload）。Ctrl+Shift+L 輪切。</div>';
 layoutState.layouts.forEach(function(l){
  html+='<button class="layItem'+(l.name===layoutState.active?' on':'')+'" onclick="switchLayout('+jsa(l.name)+')">'+
   '<span><b>'+esc(l.label||l.name)+'</b>'+(l.name===layoutState.active?' ✅':'')+
   (l.valid===false?' ⚠️ 有問題':'')+
   '<small>'+esc(l.description||l.error||l.name)+'</small></span></button>'});
 html+='<div class="layFoot">'+
  '<button class="secondary" onclick="exportLayout()">📦 匯出目前版面</button>'+
  '<button class="secondary" onclick="openImportLayout()">📥 匯入版面</button>'+
  '<button class="secondary" onclick="resetLayout()">🐱 重置回經典</button></div>';
 menu.innerHTML=html}
function toggleLayoutMenu(force){
 var menu=document.getElementById('layoutMenu');
 if(menu){menu.classList.remove('open');menu.style.display='none'}}
function layoutFirstView(layout){
 var found=null;
 (function walk(n){if(!n||found)return;
  if(n.type==='block'&&layoutBlockViews[n.block]){found=layoutBlockViews[n.block];return}
  (n.children||[]).forEach(walk)})(layout&&layout.root);
 return found}
function layoutShowAfterSwitch(payload){
 var blocks=layoutState.blocks||{};
 var curInLayout=Object.keys(layoutBlockViews).some(function(b){
  return layoutBlockViews[b]===currentView&&blocks[b]});
 if(layoutState.legacy||curInLayout){show(currentView||'home');return}
 show(layoutFirstView(payload&&payload.layout)||'home')}
function switchLayout(name){
 /* Classic is the only visible/default layout; other layout code is
    retained but no UI path may switch to it. */
 toggleLayoutMenu(false);
 if(name&&name!=='classic'){migrateLayoutToClassic(null,true);return}
 api('layouts/reset',{method:'POST',body:'{}'}).then(function(r){
  if(r&&r.layout)renderLayout(r,true)}).catch(function(){})}
function cycleLayout(){switchLayout('classic')}
function resetLayout(){
 toggleLayoutMenu(false);
 api('layouts/reset',{method:'POST',body:'{}'}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  renderLayout(r);show('home')})}
function exportLayout(){
 toggleLayoutMenu(false);
 api('layouts/export',{method:'POST',body:JSON.stringify({name:layoutState.active})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  openModal('<h3>📦 匯出版面 '+esc(r.filename)+'</h3>'+
   '<div class="hint">存成 layouts/'+esc(r.filename)+'，或貼給同事匯入。</div>'+
   '<textarea readonly style="min-height:260px;font-size:13px">'+esc(r.content)+'</textarea>'+
   '<button onclick="navigator.clipboard&&navigator.clipboard.writeText(this.previousElementSibling.value);toast(\'📋 已複製\')">📋 複製 JSON</button> '+
   '<button class="secondary" onclick="closeModal()">關閉</button>')})}
function openImportLayout(){
 toggleLayoutMenu(false);
 openModal('<h3>📥 匯入版面</h3>'+
  '<div class="hint">貼上版面 JSON。會先驗證：block 名稱、樹深度、純文字（擋 HTML/script），數值自動 clamp。</div>'+
  '<input type="text" id="layoutImportName" placeholder="版面名稱（選填，用 JSON 裡的 name）">'+
  '<textarea id="layoutImportText" style="min-height:220px;font-size:13px" placeholder="{&quot;name&quot;:&quot;my-layout&quot;,&quot;root&quot;:{...}}"></textarea>'+
  '<button class="green" onclick="doImportLayout()">📥 匯入並套用</button> '+
  '<button class="secondary" onclick="closeModal()">取消</button>')}
function doImportLayout(){
 var name=document.getElementById('layoutImportName').value.trim();
 var content=document.getElementById('layoutImportText').value.trim();
 if(!content){toast('先貼上版面 JSON');return}
 api('layouts/import',{method:'POST',body:JSON.stringify({name:name,content:content})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  closeModal();renderLayout(r);layoutShowAfterSwitch(r)})}
function loadLayout(){
 api('layouts').then(function(r){if(r&&r.layout)renderLayout(r,true)}).catch(function(){})}
function pollLayout(){
 api('layouts/active').then(function(r){
  if(!r||!r.layout)return;
  if(!layoutPayloadIsClassic(r)){migrateLayoutToClassic(r,true);return}
  if(r.etag!==layoutState.etag||r.active!==layoutState.active){
   api('layouts').then(function(full){renderLayout(full||r,true)})}
 }).catch(function(){})}
function toggleLayoutDrawer(force){
 var d=document.getElementById('layoutDrawer');
 var open=(typeof force==='boolean')?force:!d.classList.contains('open');
 d.classList.toggle('open',open)}
/* show() hook: views mounted as layout blocks stay visible together;
   a view outside the layout temporarily shows the classic main column. */
function layoutShowHook(v){
 if(layoutState.legacy)return;
 var root=document.getElementById('layoutRoot');
 var mainEl=document.getElementById('mainScroll');
 var block=null;
 Object.keys(layoutBlockViews).forEach(function(b){
  if(layoutBlockViews[b]===v&&layoutState.blocks[b])block=b});
 if(block){root.style.display='block';if(mainEl)mainEl.style.display='none';
  var el=layoutNodeEl(block);if(el)el.style.display='block';
  if(block==='office')setTimeout(function(){officeFit();if(lastHome)renderOffice(lastHome)},40)}
 else{root.style.display='none';if(mainEl)mainEl.style.display=''}}

/* ---------- Office bot card (click a bot) ---------- */
var officeCardBot='';
function enterMeetingUI(id){
 if(!id){show('meetings');return}
 closeOfficeCard();show('meetings');openMeeting(id);
 setTimeout(function(){var room=document.getElementById('meetingRoom');
  if(room)room.scrollIntoView({block:'start'})},60)}
function officeMeetingClick(){
 if(lastHome&&lastHome.meeting_id){enterMeetingUI(lastHome.meeting_id);return true}
 if(lastHome&&(lastHome.meeting||[]).length){show('team');return true}
 show('meetings');return true}
function openOfficeCard(botId){
 var bots=(lastHome&&lastHome.bots)||[];
 var b=null;bots.forEach(function(x){if(x.id===botId)b=x});
 if(!b)return;
 officeCardBot=botId;
 var card=document.getElementById('officeCard');if(!card)return;
 var stateDot=b.state==='busy'?'🟠 忙碌中':(b.state==='needs-you'?'🔴 需要你':'🟢 閒置');
 var html='<button class="ocClose" onclick="closeOfficeCard()" aria-label="關閉 Bot 卡片">✕</button>'+
  '<h3>'+esc(b.emoji||'🤖')+' '+esc(b.name)+'</h3>'+
  '<div class="hint">'+stateDot+(b.tone?' · '+esc(b.tone):'')+'</div>'+
  '<div class="ocRow"><b>目前任務：</b>'+esc(b.task_title||b.detail||'目前沒有進行中的任務，在休息區待命')+'</div>'+
  '<div class="ocRow"><b>模型：</b>'+esc(b.model||'未知（Bot 設定與目前任務都沒寫模型）')+'</div>';
 if(b.helper_for_name)html+='<div class="ocRow"><b>🤝 幫忙中：</b>站在 '+esc(b.helper_for_name)+' 桌邊協助委派子任務</div>';
 if(b.context_known){
  html+='<div class="ocRow"><b>🧠 對話記憶：</b>'+b.context_pct+'%'+
   '<div class="ctxBarOuter"><div class="ctxBarInner" style="width:'+Math.min(100,b.context_pct)+'%"></div></div></div>'}
 else html+='<div class="ocRow"><b>🧠 對話記憶：</b>未知（還沒有對話段落）</div>';
 if(b.needs_id){
  html+='<div class="ocNeeds"><b>🔔 需要你決定</b><div><b>'+esc(b.needs_title||'')+'</b></div>'+
   (b.needs_body?'<div>'+esc(b.needs_body)+'</div>':'')+
   '<div class="ocBtns">'+
   '<button class="green" onclick="officeCardAct(this,'+jsa(b.needs_id)+','+jsa(b.needs_kind||'inbox')+',\'approve\')">✅ 核准</button>'+
   '<button class="secondary" onclick="officeCardAct(this,'+jsa(b.needs_id)+','+jsa(b.needs_kind||'inbox')+',\'reject\')">✖ 拒絕</button>';
  if(b.needs_kind!=='candidate')
   html+='<button class="secondary" onclick="officeCardAnswer('+jsa(b.needs_id)+')">💬 回答</button>';
  html+='</div></div>'}
 var inMeet=lastHome&&(lastHome.meeting||[]).indexOf(b.id)>=0;
 if(inMeet)html+='<div class="ocRow"><b>🗣️ 開會中：</b>'+esc(lastHome.meeting_goal||'Bot 會議進行中')+'</div>';
 html+='<div class="ocBtns">'+
  (inMeet&&lastHome.meeting_id?'<button class="green" onclick="enterMeetingUI('+jsa(lastHome.meeting_id)+')">🗣️ 進入會議</button>':'')+
  '<button onclick="closeOfficeCard();openChat('+jsa(b.id)+','+jsa(b.name)+')">💬 開對話</button>'+
  '<button class="secondary" onclick="closeOfficeCard()">關閉</button></div>'+
  '<div class="hint" style="margin-top:8px">拖曳 Bot 或桌子到另一張桌子可以換座位（會存起來）。</div>';
 card.innerHTML=html;card.classList.add('open')}
function closeOfficeCard(){
 var card=document.getElementById('officeCard');
 if(card)card.classList.remove('open');officeCardBot=''}
function officeCardAct(btn,id,kind,act){
 if(btn){btn.disabled=true;btn.textContent='⏳ 處理中…'}
 var path=(kind==='candidate')?('growth/candidates/'+id):('inbox/'+id+'/'+act);
 var body=(kind==='candidate')?JSON.stringify({action:act}):'{}';
 api(path,{method:'POST',body:body}).then(function(r){
  toast(r.error?'❌ '+r.error:r.message||'✅ 處理好了');
  loadHome();loadInbox();setTimeout(loadHealth,300);
  setTimeout(function(){if(officeCardBot)openOfficeCard(officeCardBot)},700);
 }).catch(function(){toast('❌ 連線出問題')})}
function officeCardAnswer(id){
 var t=prompt('你的回答：');if(!t)return;
 api('inbox/'+id+'/answer',{method:'POST',body:JSON.stringify({answer:t})}).then(function(r){
  toast(r.error?'❌ '+r.error:r.message||'✅ 已回答，Bot 執行中');
  loadHome();loadInbox();setTimeout(loadHealth,300);
  setTimeout(function(){if(officeCardBot)openOfficeCard(officeCardBot)},700)})}


/* ---------- Bot meetings (live room) ---------- */
var meetingId='',meetingES=null,meetingPoll=null;
var meetingSpeechSig='',meetingLastView=null,meetingExpanded={},meetingResultShownFor='';
var meetingPhases=[['agenda','📋 議程'],['proposals','💡 提案'],['critique','🔍 批判'],['revision','✏️ 修訂'],['vote','🗳️ 投票'],['decision','⚖️ 決策'],['done','✅ 結束']];
function meetingPhaseName(ph){var m={agenda:'📋 議程',proposals:'💡 提案',critique:'🔍 批判',revision:'✏️ 修訂',vote:'🗳️ 投票',decision:'⚖️ 決策',done:'✅ 結束',cancelled:'🛑 已取消',escalated:'🔔 需要你決定'};return m[ph]||ph}
function meetingBotMeta(view,id){if(view&&view.bots&&view.bots[id])return view.bots[id];
 var b=(botsCache||[]).filter(function(x){return x.ID===id})[0];
 return b?{name:b.Name,emoji:b.Emoji,color:b.Color}:{name:id,emoji:'🤖',color:'#ffe3cc'}}
function loadMeetings(){
 var sel=document.getElementById('meetingChair');
 if(sel&&!sel.options.length){api('bots').then(function(bots){botsCache=bots;
  sel.innerHTML=bots.map(function(b){return '<option value="'+esc(b.ID)+'"'+(b.ID==='chief-of-staff'?' selected':'')+'>主席：'+esc(b.Name)+'</option>'}).join('')})}
 api('meetings').then(function(rows){
  document.getElementById('meetingHistory').innerHTML=(rows||[]).slice().reverse().map(function(m){
   return '<div class="item"><b>'+esc(m.phase_zh)+'</b> '+esc(m.topic)+(m.demo?' <span class="hint">DEMO</span>':'')+
   '<div class="hint">'+esc(m.id)+' · 主席 '+esc(m.chair)+' · 參加者 '+esc((m.participants||[]).join('、'))+' · '+m.speeches+' 發言</div>'+
   '<button class="secondary" onclick="openMeeting('+jsa(m.id)+')">'+(m.status==='running'?'👀 即時觀看':'▶️ 重播紀錄')+'</button> '+
   (m.status==='running'?'':'<button class="secondary" onclick="meetingQuickView(this,'+jsa(m.id)+')">⚡ 快速看結果</button>')+
   '<div class="meetingQuick" style="display:none"></div></div>'}).join('')
   ||'<div class="hint">還沒有會議，在上面開第一場吧。</div>';
  var live=(rows||[]).filter(function(m){return m.status==='running'})[0];
  if(live&&!meetingId)openMeeting(live.id)})}
function meetingFormBody(){var bots=document.getElementById('meetingBots').value.split(/[,，、\s]+/).filter(function(x){return x});
 return {topic:document.getElementById('meetingTopic').value.trim(),participants:bots,
  chair:document.getElementById('meetingChair').value||'chief-of-staff',
  max_rounds:parseInt(document.getElementById('meetingRounds').value)||1}}
function startMeetingUI(){var body=meetingFormBody();if(!body.topic){toast('請先輸入會議議題');return}
 api('meetings',{method:'POST',body:JSON.stringify(body)}).then(function(r){
  if(r.error){document.getElementById('meetingStartResult').innerHTML='<div class="errbox">❌ '+esc(r.error)+'</div>';return}
  document.getElementById('meetingStartResult').innerHTML='';
  openMeeting(r.meeting.id);toast('🗣️ 會議開始，即時觀看中')})}
function proposeMeetingUI(){var body=meetingFormBody();if(!body.topic){toast('請先輸入會議議題');return}
 body.by='chief-of-staff';
 api('meetings/propose',{method:'POST',body:JSON.stringify(body)}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  toast('🤖 Bot 已提議開會，進「需要你」等你核准');loadMeetings();loadHealth()})}
function meetingIsTerminal(m){
 return m&&(m.status!=='running'||['done','cancelled','escalated'].indexOf(m.phase)>=0)}
function meetingResultHTML(view){
 var m=view.meeting;if(!m)return '';
 var t=view.tally||{approve:0,reject:0,abstain:0};
 var acts=m.action_items||[];
 var html='<div class="meetingResultCard"><h3>⚡ 會議結果速覽</h3>';
 html+='<div><b>狀態：</b>'+esc(meetingPhaseName(m.phase))+(m.demo?' · DEMO 模擬':'')+
  ' · 🗳️ ✅ '+t.approve+' / ❌ '+t.reject+' / ➖ '+t.abstain+
  ' · 💬 '+(m.speeches||[]).length+' 則發言</div>';
 if(m.decision)html+='<div class="meetingDecisionText"><b>⚖️ 決策：</b>'+esc(m.decision)+'</div>';
 else html+='<div class="hint">尚無決策文字。</div>';
 if((m.proposals||[]).length)
  html+='<div><b>💡 提案：</b>'+m.proposals.map(function(pr){
   var b=meetingBotMeta(view,pr.bot_id);
   return esc(b.emoji)+' '+esc(pr.title)}).join('；')+'</div>';
 if(acts.length)html+='<div><b>✅ 行動項目（'+acts.length+'）：</b><ul class="meetingActList">'+
  acts.map(function(ai){var b=meetingBotMeta(view,ai.bot_id);
   return '<li>'+(ai.risk==='high'?'🔔 ':'')+esc(ai.title)+' <span class="hint">負責 '+esc(b.name)+' · '+esc(ai.status)+
    (ai.status==='held'?'（到「需要你」核准後才執行）':'')+'</span></li>'}).join('')+'</ul></div>';
 else html+='<div class="hint">沒有行動項目。</div>';
 if(m.minutes_artifact_id)
  html+='<button class="secondary" onclick="show(\'artifacts\');setTimeout(function(){openArtifact('+jsa(m.minutes_artifact_id)+')},300)">📦 看會議紀錄成果</button>';
 return html+'</div>'}
function meetingQuickView(btn,id){
 var slot=btn.parentNode.querySelector('.meetingQuick');if(!slot)return;
 if(slot.style.display!=='none'){slot.style.display='none';btn.textContent='⚡ 快速看結果';return}
 slot.style.display='block';slot.innerHTML='<div class="hint">載入結果中…</div>';
 btn.textContent='⚡ 收起結果';
 api('meetings/'+id).then(function(r){
  slot.innerHTML=r.error?('<div class="warn">❌ '+esc(r.error)+'</div>'):meetingResultHTML(r);
 }).catch(function(){slot.innerHTML='<div class="warn">❌ 載入失敗</div>'})}
function toggleMeetingSpeech(seq){
 meetingExpanded[seq]=!meetingExpanded[seq];
 if(meetingLastView)renderMeeting(meetingLastView,true)}
function openMeeting(id){meetingId=id;meetingSpeechSig='';meetingExpanded={};
 document.getElementById('meetingRoom').style.display='block';
 refreshMeeting();connectMeetingES();
 clearInterval(meetingPoll);meetingPoll=setInterval(function(){
  if(document.getElementById('view-meetings').style.display!=='none')refreshMeeting()},3000)}
function refreshMeeting(){if(!meetingId)return;api('meetings/'+meetingId).then(function(r){if(!r.error)renderMeeting(r)})}
function renderMeeting(view,forceSpeeches){var m=view.meeting;if(!m)return;
 meetingLastView=view;
 document.getElementById('meetingTitle').textContent='🗣️ '+m.topic+'（'+meetingPhaseName(m.phase)+(m.demo?' · DEMO 模擬發言':'')+'）';
 /* Internal stages live in a collapsed <details> (see HTML): live view
    shows only the Slack-like bot chat below. */
 document.getElementById('meetingPhases').innerHTML=meetingPhases.map(function(p){
  return '<span class="phaseChip'+(p[0]===m.phase?' on':'')+'">'+p[1]+'</span>'}).join('')+
  (m.phase==='cancelled'||m.phase==='escalated'?'<span class="phaseChip on">'+meetingPhaseName(m.phase)+'</span>':'');
 var votes={};(m.votes||[]).forEach(function(v){votes[v.bot_id]=v.choice});
 var voteIcon={approve:'✅ 贊成',reject:'❌ 反對',abstain:'➖ 棄權'};
 var seats=[m.chair].concat(m.participants||[]);
 document.getElementById('meetingSeats').innerHTML=seats.map(function(id){
  var b=meetingBotMeta(view,id);var speaking=m.current_speaker===id;
  return '<div class="seat'+(speaking?' speaking':'')+'">'+avatarHTML(b.emoji,b.color,52)+
   '<b>'+esc(b.name)+'</b><small>'+(id===m.chair?'🧭 主席':esc(id))+(speaking?' · 🎤 發言中':'')+'</small>'+
   (votes[id]?'<span class="voteBadge">'+voteIcon[votes[id]]+'</span>':'')+'</div>'}).join('');
 var t=view.tally||{approve:0,reject:0,abstain:0};
 document.getElementById('meetingTally').innerHTML='<div class="item">🗳️ 票數：✅ 贊成 <b>'+t.approve+'</b> · ❌ 反對 <b>'+t.reject+'</b> · ➖ 棄權 <b>'+t.abstain+'</b>'+
  (m.current_speaker?' · 🎤 目前發言：<b>'+esc(meetingBotMeta(view,m.current_speaker).name)+'</b>':'')+'</div>';
 document.getElementById('meetingProposals').innerHTML=(m.proposals||[]).map(function(p){
  var b=meetingBotMeta(view,p.bot_id);
  return '<div class="tcard"><div class="st">'+esc(b.emoji)+' '+esc(b.name)+'</div><b>'+esc(p.title)+'</b>'+
   '<div class="hint" style="white-space:pre-wrap">'+esc((p.body||'').slice(0,300))+'</div></div>'}).join('')
  ||'<div class="hint">提案進行中…</div>';
 document.getElementById('meetingDecision').innerHTML=m.decision?
  '<div class="item"><b>⚖️ 決策</b><div>'+esc(m.decision)+'</div>'+
  (m.minutes_artifact_id?'<div class="hint">📦 會議紀錄已存成果庫：'+esc(m.minutes_artifact_id)+'</div>':'')+'</div>':'';
 document.getElementById('meetingActions').innerHTML=(m.action_items||[]).map(function(ai){
  var b=meetingBotMeta(view,ai.bot_id);
  return '<div class="item"><span class="'+(ai.risk==='high'?'riskHigh':'riskLow')+'">'+(ai.risk==='high'?'🔔 高風險':'✅ 低風險')+'</span> '+
   esc(ai.title)+'<div class="hint">負責 '+esc(b.name)+' · 狀態 '+esc(ai.status)+(ai.task_id?' · 任務 '+esc(ai.task_id):'')+
   (ai.risk_why?' · '+esc(ai.risk_why):'')+(ai.status==='held'?'（到「需要你」核准後才執行）':'')+'</div></div>'}).join('')
  ||'<div class="hint">決策後會列出行動項目。</div>';
 /* Result quick view appears as soon as the meeting ends. */
 var resultEl=document.getElementById('meetingResult');
 if(resultEl){
  if(meetingIsTerminal(m)){
   resultEl.innerHTML=meetingResultHTML(view);resultEl.style.display='block';
   if(meetingResultShownFor!==m.id){meetingResultShownFor=m.id;
    toast('⚡ 會議結束，結果速覽在會議室上方')}}
  else{resultEl.style.display='none';resultEl.innerHTML=''}}
 /* Slack-like chat: avatar + name + phase/time, plain text. Re-render
    only when speeches actually change (poll/SSE/heartbeat must not
    rebuild the DOM or yank scroll), and keep the reader's place. */
 var speeches=m.speeches||[],inter=m.interjections||[];
 var sig=m.id+'|'+speeches.length+'|'+(speeches.length?speeches[speeches.length-1].seq:0)+
  '|'+inter.length+'|'+m.status+'|'+(m.current_speaker||'');
 if(!forceSpeeches&&sig===meetingSpeechSig)return;
 meetingSpeechSig=sig;
 var items=speeches.map(function(sp){return {at:sp.at,sp:sp}});
 inter.forEach(function(x){items.push({at:x.at,user:x.text})});
 items.sort(function(a,b){return String(a.at)<String(b.at)?-1:1});
 var lastSeq=speeches.length?speeches[speeches.length-1].seq:0;
 var box=document.getElementById('meetingSpeeches');
 var pinned=(box.scrollHeight-box.scrollTop-box.clientHeight)<160;
 var prevTop=box.scrollTop;
 box.innerHTML=items.map(function(it){
  if(it.user)return '<div class="meetSpeech slack me">'+avatarHTML('🙋','#ffe3cc',40)+
   '<div class="meetBody"><div class="meetHead"><span class="who">你</span><span class="ph">插話</span></div>'+
   '<div class="meetText">'+esc(it.user)+'</div></div></div>';
  var sp=it.sp;var b=meetingBotMeta(view,sp.bot_id);
  var text=String(sp.text||'');
  var long=text.length>1200&&!meetingExpanded[sp.seq];
  var shown=long?text.slice(0,1200)+'…':text;
  return '<div class="meetSpeech slack'+(sp.seq===lastSeq&&m.status==='running'?' latest':'')+'">'+
   avatarHTML(b.emoji,b.color,40)+
   '<div class="meetBody"><div class="meetHead"><span class="who">'+esc(b.name)+'</span>'+
   '<span class="ph">'+meetingPhaseName(sp.phase)+(sp.demo?' · DEMO':'')+'</span></div>'+
   '<div class="meetText">'+esc(shown)+'</div>'+
   (text.length>1200?'<button type="button" class="bubbleToggle" onclick="toggleMeetingSpeech('+sp.seq+')">'+
    (long?('📄 已折疊（共 '+text.length+' 字）· 點此展開'):'📄 收合')+'</button>':'')+
   '</div></div>'}).join('')||'<div class="hint">會議開始中…</div>';
 box.scrollTop=pinned?box.scrollHeight:prevTop}
function connectMeetingES(){if(meetingES)meetingES.close();
 meetingES=new EventSource('/api/meetings/'+meetingId+'/events?token='+encodeURIComponent(token));
 ['speech','phase','vote','decision','action','interjection'].forEach(function(t){
  meetingES.addEventListener(t,function(){refreshMeeting()})});
 meetingES.addEventListener('heartbeat',function(){refreshMeeting()});
 meetingES.addEventListener('done',function(){refreshMeeting();loadMeetings();loadHealth();if(meetingES)meetingES.close()})}
function meetingAct(act){if(!meetingId)return;
 api('meetings/'+meetingId+'/'+act,{method:'POST',body:'{}'}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  renderMeeting(r);toast(act==='veto'?'🚫 已否決決策行動':'🛑 會議停止中');loadHealth()})}
function sendMeetingInterject(){var el=document.getElementById('meetingSay');var t=el.value.trim();
 if(!t||!meetingId)return;el.value='';
 api('meetings/'+meetingId+'/interject',{method:'POST',body:JSON.stringify({text:t})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}renderMeeting(r);toast('🙋 已插話，下一位 Bot 會回應')})}
(function(){var el=document.getElementById('meetingSay');if(!el)return;var composing=false;
 el.addEventListener('compositionstart',function(){composing=true});
 el.addEventListener('compositionend',function(){composing=false});
 el.addEventListener('keydown',function(e){
  if(e.key==='Enter'&&!e.shiftKey&&!composing&&!e.isComposing&&e.keyCode!==229){e.preventDefault();sendMeetingInterject()}})})();

/* ---------- Cat helper ---------- */
var catOpened=false,catBusy=false,catIsOpen=false;
function applyCatState(){
 var panel=document.getElementById('catPanel');if(!panel)return;
 panel.classList.toggle('open',catIsOpen);
 panel.style.display=catIsOpen?'flex':'none';
 panel.setAttribute('aria-hidden',catIsOpen?'false':'true');
 var btn=document.getElementById('catBtn');
 if(btn){btn.setAttribute('aria-expanded',catIsOpen?'true':'false');
  btn.title=catIsOpen?'縮小貓咪小幫手':'貓咪小幫手，問我任何使用問題喵'}}
function setCatOpen(open){
 catIsOpen=!!open;
 try{localStorage.setItem('hc-cat-open',catIsOpen?'1':'0')}catch(e){}
 applyCatState();
 if(catIsOpen){var inp=document.getElementById('catInput');if(inp)inp.focus();
  if(!catOpened){catOpened=true;catGreet()}}}
var catPageNames={home:'首頁',morning:'晨報',offwork:'下班交接',chat:'對話',team:'團隊協作',meetings:'Bot 會議',goals:'目標',inbox:'需要你',tasks:'任務',projects:'專案',triggers:'觸發器',artifacts:'成果庫',skills:'技能工坊',cost:'成本中心',settings:'設定'};
function catBubble(text,who){var d=document.createElement('div');d.className='catMsg '+who;d.textContent=text;
 var box=document.getElementById('catMsgs');box.appendChild(d);box.scrollTop=box.scrollHeight;return d}
function toggleCat(force){
 /* Minimize always works, in every layout: state lives here, not in
    layout CSS. Only an explicit toggle opens the panel. */
 setCatOpen((typeof force==='boolean')?force:!catIsOpen)}
/* No auto-open on load, even if a previous session left it open:
   start minimized and record that choice. */
try{localStorage.setItem('hc-cat-open','0')}catch(e){}
applyCatState();
function catGreet(){api('health').then(function(h){
 var page=catPageNames[currentView]||'首頁';
 var msg='喵！我是貓咪小幫手 🐱 你現在在「'+page+'」頁面。\n';
 if(h.demo||!h.ai_configured)msg+='我發現 AI 還沒連上，先用內建常見問題陪你；到「設定」連上 AI 後我會更聰明喵。';
 else msg+='AI 已連線，有什麼使用問題儘管問我喵！';
 var nn=(typeof h.needs_you==='number')?h.needs_you:h.inbox_open;if(nn>0)msg+='\n另外提醒：有 '+nn+' 件事在「需要你」等你決定喵。';
 catBubble(msg,'cat');
 document.getElementById('catSub').textContent=(h.ai_configured&&!h.demo)?'AI 已連線，隨叫隨到喵':'練習模式中，先用常見問題陪你喵';
}).catch(function(){catBubble('喵！我是貓咪小幫手 🐱 使用問題都可以問我！','cat')});
 var chips=['怎麼開始？','連不上 AI','Bot 空間怎麼用？','聖誕節風格','LiteLLM 用量','Bot 怎麼開會？','怎麼建立技能？','Gallery 怎麼安裝？','Bot 卡住了','快捷鍵'];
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


/* ---------- Bot Spaces + festive effects ---------- */
var spacesCache=[];
function renderFestiveLayers(t){
 var snow=document.getElementById('snowLayer');
 if(snow){
  var n=(t&&t.effect==='christmas')?(t.snow||70):0;
  if(snow.childElementCount!==n){
   var html='';
   for(var i=0;i<n;i++){
    var left=(i*37)%100,size=10+(i*13)%18,dur=7+(i*7)%9,delay=-((i*11)%12);
    html+='<span class="flake" style="left:'+left+'%;font-size:'+size+'px;animation-duration:'+dur+'s;animation-delay:'+delay+'s">'+(i%5===0?'❄':'•')+'</span>'}
   snow.innerHTML=html}}
 var kp=document.getElementById('kpopLayer');
 if(kp){
  var want=(t&&t.effect==='kpop')?34:0;
  if(kp.childElementCount!==want){
   var icons=['💜','💖','⭐','✨','🪄','💗'];
   var h2='';
   for(var j=0;j<want;j++){
    h2+='<span class="kpopParticle" style="left:'+((j*29)%100)+'%;font-size:'+(14+(j*11)%20)+'px;animation-duration:'+(6+(j*5)%8)+'s;animation-delay:-'+((j*7)%10)+'s">'+icons[j%icons.length]+'</span>'}
   kp.innerHTML=h2}}}
function loadSpaces(){return api('spaces').then(function(r){
 spacesCache=r.spaces||[];
 var side=document.getElementById('sideSpaces');
 if(side)side.innerHTML=spacesCache.length?spacesCache.map(function(sp){
  return '<button class="secondary" onclick="openSpace('+jsa(sp.id)+')">'+esc(sp.emoji||'🪟')+' '+esc(sp.label)+'</button>'}).join('')
  :'<span class="hint">還沒有空間，點「🪟 空間」建立</span>';
 var tpl=document.getElementById('spaceTemplates');
 if(tpl)tpl.innerHTML=(r.templates||[]).map(function(t){
  return '<button class="chip" onclick="createSpaceTemplate('+jsa(t.id)+')">'+esc(t.emoji)+' '+esc(t.label)+'</button>'}).join('');
 var list=document.getElementById('spaceList');
 if(list)list.innerHTML=spacesCache.length?spacesCache.map(function(sp){
  var perms=(sp.permissions||[]).join('、')||'只有自己的資料';
  return '<div class="galCard spaceCard" onclick="openSpace('+jsa(sp.id)+')"><b>'+esc(sp.emoji||'🪟')+' '+esc(sp.label)+'</b>'+
  '<div class="hint">'+esc(sp.description||'')+'</div>'+
  '<div class="hint">資料表：'+esc((sp.tables||[]).map(function(t){return t.label}).join('、'))+' · v'+sp.version+'</div>'+
  '<div class="galPerms">🔐 '+esc(perms)+'</div></div>'}).join('')
  :'<div class="item">還沒有空間。打一句話，或點上面的範本建立第一個。</div>';
 return r}).catch(function(){})}
function createSpace(){
 var v=document.getElementById('spacePrompt').value.trim();
 if(!v){toast('打一句話，例如「幫我做一個 sprint 看板」');return}
 api('spaces/create',{method:'POST',body:JSON.stringify({prompt:v})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  toast(r.message||'🪟 空間建好了');loadSpaces().then(function(){openSpace(r.space.id)})})}
function createSpaceTemplate(id){
 api('spaces/create',{method:'POST',body:JSON.stringify({template:id})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  toast(r.message||'🪟 空間建好了');loadSpaces().then(function(){openSpace(r.space.id)})})}
function artifactToSpace(id){
 api('spaces/from-artifact',{method:'POST',body:JSON.stringify({artifact_id:id})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  toast(r.message||'🪟 已變成空間');show('spaces');
  loadSpaces().then(function(){openSpace(r.space.id)})})}
function openSpace(id){show('spaces');
 var stage=document.getElementById('spaceStage');if(!stage)return;
 var sp=spacesCache.filter(function(x){return x.id===id})[0];
 stage.innerHTML='<div class="item"><div class="row"><b>'+esc(sp?sp.emoji:'🪟')+' '+esc(sp?sp.label:id)+'</b>'+
  '<span class="hint">'+esc(sp?sp.description:'')+'</span><span style="flex:1"></span>'+
  '<button class="secondary" onclick="spaceVersions('+jsa(id)+')">🕘 版本</button>'+
  '<button class="secondary" onclick="spaceExport('+jsa(id)+',false)">📦 匯出 pack</button>'+
  '<button class="secondary" onclick="spaceExport('+jsa(id)+',true)">📦 含資料匯出</button>'+
  '<button class="secondary" onclick="spaceDelete('+jsa(id)+')">🗑️ 刪除</button></div>'+
  '<div data-space-host="'+esc(id)+'"></div><div id="spaceMeta"></div></div>';
 var host=stage.querySelector('[data-space-host]');
 mountSpace(host,id);stage.scrollIntoView()}
function mountSpace(host,id){
 if(!host||host.querySelector('iframe'))return;
 api('spaces/'+encodeURIComponent(id)+'/code').then(function(r){
  if(r.error){host.innerHTML='<div class="warn">'+esc(r.error)+'</div>';return}
  var bridge='<script>(function(){var seq=0,pending={};'+
   'window.addEventListener("message",function(e){var d=e.data||{};'+
   'if(d.type!=="hc-space-result")return;var p=pending[d.id];if(!p)return;delete pending[d.id];'+
   'if(d.error)p.reject(new Error(d.error));else p.resolve(d.result)});'+
   'function call(method,params){return new Promise(function(resolve,reject){'+
   'var id=++seq;pending[id]={resolve:resolve,reject:reject};'+
   'parent.postMessage({type:"hc-space-call",id:id,method:method,params:params||{}},"*")})}'+
   'window.hc={space:{tables:function(){return call("space.tables")},'+
   'list:function(t){return call("space.list",{table:t})},'+
   'insert:function(t,row){return call("space.insert",{table:t,row:row})},'+
   'update:function(t,rowId,patch){return call("space.update",{table:t,id:rowId,patch:patch})},'+
   'remove:function(t,rowId){return call("space.remove",{table:t,id:rowId})},'+
   'kvGet:function(k){return call("space.kvGet",{key:k})},'+
   'kvSet:function(k,v){return call("space.kvSet",{key:k,value:v})},'+
   'tasks:function(){return call("space.tasks")},inbox:function(){return call("space.inbox")},'+
   'askBot:function(bot,prompt){return call("space.askBot",{bot:bot,prompt:prompt})}}};})();<\/script>';
  var doc='<!DOCTYPE html><html><head><meta charset="utf-8">'+
   '<meta http-equiv="Content-Security-Policy" content="default-src \'none\'; style-src \'unsafe-inline\'; script-src \'unsafe-inline\'; img-src data:; connect-src \'none\'">'+
   '</head><body>'+bridge+r.html+'</body></html>';
  var frame=document.createElement('iframe');
  frame.className='spaceFrame';
  frame.setAttribute('sandbox','allow-scripts');
  frame.setAttribute('title','Bot 空間 '+id);
  frame.srcdoc=doc;
  host.appendChild(frame);
  if(!window.__spaceBridgeBound){window.__spaceBridgeBound=true;
   window.addEventListener('message',function(e){
    var d=e.data||{};if(d.type!=='hc-space-call')return;
    var frames=document.querySelectorAll('iframe.spaceFrame'),owner=null;
    frames.forEach(function(f){if(f.contentWindow===e.source)owner=f});
    if(!owner)return;
    var holder=owner.closest('[data-space-host]');
    var sid=holder?holder.getAttribute('data-space-host'):'';
    api('spaces/'+encodeURIComponent(sid)+'/call',{method:'POST',
     body:JSON.stringify({method:d.method,params:d.params||{}})})
    .then(function(res){
     owner.contentWindow.postMessage({type:'hc-space-result',id:d.id,
      error:res.error||'',result:res.result},'*')})
    .catch(function(){
     owner.contentWindow.postMessage({type:'hc-space-result',id:d.id,
      error:'空間橋接失敗',result:null},'*')})})}
 }).catch(function(){host.innerHTML='<div class="warn">空間載入失敗</div>'})}
function spaceVersions(id){
 api('spaces/'+encodeURIComponent(id)+'/versions').then(function(r){
  var meta=document.getElementById('spaceMeta');if(!meta)return;
  meta.innerHTML='<h4>🕘 版本歷史</h4>'+((r.versions||[]).map(function(v){
   return '<div class="row"><span>v'+v.version+' · '+esc(v.note||'')+' · '+esc(v.actor||'')+'</span>'+
   '<button class="secondary" onclick="spaceRestore('+jsa(id)+','+v.version+')">還原</button></div>'}).join('')
   ||'<div class="hint">還沒有舊版本</div>')})}
function spaceRestore(id,v){
 if(!confirm('還原到 v'+v+'？目前狀態會先自動備份。'))return;
 api('spaces/'+encodeURIComponent(id)+'/restore',{method:'POST',body:JSON.stringify({version:v})}).then(function(r){
  toast(r.error?'❌ '+r.error:(r.message||'已還原'));
  loadSpaces().then(function(){openSpace(id)})})}
function spaceExport(id,withData,confirmIt){
 api('spaces/'+encodeURIComponent(id)+'/export',{method:'POST',body:JSON.stringify({include_data:!!withData,confirm:!!confirmIt})}).then(function(r){
  if(r.needs_confirm){if(confirm((r.message||'匯出掃描發現疑似機密')+'\n\n確認仍要匯出？'))spaceExport(id,withData,true);return}
  if(r.error){toast('❌ '+r.error);return}
  openModal('<h2>📦 空間 pack（私有分享）</h2><div class="hint">存成 .json 放 private GitLab/Azure，同事在 Gallery 私有匯入區貼網址或選檔案。'+(withData?'含資料，已通過機密掃描。':'不含資料。')+'</div>'+
  '<textarea style="min-height:220px">'+esc(r.pack)+'</textarea>'+
  '<div class="row"><button class="secondary" onclick="closeModal()">完成</button></div>')})}
function spaceDelete(id){
 if(!confirm('刪除這個空間與它的資料？'))return;
 api('spaces/'+encodeURIComponent(id)+'/delete',{method:'POST',body:'{}'}).then(function(r){
  toast(r.error?'❌ '+r.error:(r.message||'已刪除'));
  document.getElementById('spaceStage').innerHTML='';loadSpaces()})}


/* ---------- Gallery + sandboxed mods ----------
   Mods run in sandbox="allow-scripts" iframes (null origin) with CSP
   connect-src 'none'. The only way out is window.hc.call, bridged here
   and re-checked server-side against declared permissions. */
var galEntries=[],galFilter='all',modEtags={},modFrames={};
function loadGallery(){api('gallery').then(function(r){
 galEntries=r.entries||[];renderGallery();renderModShelf(r.mods||[])})
 .catch(function(){toast('❌ Gallery 載入失敗')})}
function galPreview(e){
 var cols=e.colors||['#f5f5f7','#c2511f','#ffffff','#1d1d1f'];
 var bg=safeColor(cols[0],'#f5f5f7'),acc=safeColor(cols[1],'#c2511f'),surf=safeColor(cols[2],'#fff'),ink=safeColor(cols[3],'#1d1d1f');
 var parts=(e.sketch&&e.sketch.length)?e.sketch:[e.label];
 var cards=parts.slice(0,3).map(function(t){return '<div class="gtCard" style="background:'+surf+';color:'+ink+'">'+esc(t)+'</div>'}).join('');
 return '<div class="galThumb" style="background:'+bg+'" aria-hidden="true"><div class="gtSide" style="background:'+surf+'">'+
  '<div class="gtBar" style="background:'+acc+';width:70%"></div><div class="gtBar" style="background:'+ink+';opacity:.35"></div><div class="gtBar" style="background:'+ink+';opacity:.2;width:80%"></div><div class="gtBar" style="background:'+ink+';opacity:.2;width:60%"></div></div>'+
  '<div class="gtMain"><div class="gtBar" style="background:'+acc+';width:45%"></div>'+cards+'</div></div>'}
function renderGallery(){
 var q=(document.getElementById('galSearch').value||'').toLowerCase();
 var list=galEntries.filter(function(e){
  if(e.kind==='layout')return false; /* classic-only: no gallery layouts */
  if(galFilter!=='all'&&e.kind!==galFilter)return false;
  return !q||(e.label+e.description+e.category+e.name).toLowerCase().indexOf(q)>=0});
 document.getElementById('galGrid').innerHTML=list.length?list.map(function(e){
  var perms=(e.permission_labels||[]).map(function(p){return esc(p.label)}).join('、');
  return '<div class="galCard">'+galPreview(e)+
   '<div><b>'+esc(e.emoji)+' '+esc(e.label)+'</b> <span class="hint">'+esc(e.kind)+' · '+esc(e.category)+'</span></div>'+
   '<div class="hint">'+esc(e.description)+'</div>'+
   (perms?'<div class="galPerms">🔐 權限：'+perms+'</div>':'')+
   '<div class="row">'+(e.installed
     ?'<button class="secondary" disabled>✅ 已安裝</button><button class="secondary" onclick="galleryUninstall('+jsa(e.id)+')">移除</button>'
     :'<button class="green" onclick="galleryInstall('+jsa(e.id)+')">⬇️ 一鍵安裝（離線）</button>')+
   '</div></div>'}).join(''):'<div class="item">找不到符合的項目，換個關鍵字試試。</div>'}
function galleryInstall(id){
 var e=galEntries.filter(function(x){return x.id===id})[0];
 if(e&&e.kind==='mod'&&(e.permission_labels||[]).length){
  var perms=e.permission_labels.map(function(p){return '• '+p.label+'（'+p.id+'）'}).join('\n');
  if(!confirm('安裝 mod「'+e.label+'」？\n它會在沙箱裡執行，不能連網/讀檔/執行程式。\n它要求的權限：\n'+perms))return}
 api('gallery/install',{method:'POST',body:JSON.stringify({id:id})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  toast(r.message||'✅ 已安裝');
  if(r.theme&&typeof applyThemeVars==='function')applyThemeVars(r.theme);
  if(r.layout&&typeof renderLayout==='function'){renderLayout(r.layout);layoutShowAfterSwitch(r.layout)}
  loadGallery();if(typeof loadSpaces==='function')loadSpaces()}).catch(function(){toast('❌ 安裝失敗，連線出問題')})}
function galleryUninstall(id){
 if(!confirm('移除這個項目？'))return;
 api('gallery/uninstall',{method:'POST',body:JSON.stringify({id:id})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  toast(r.message||'已移除');
  if(r.theme&&typeof applyThemeVars==='function')applyThemeVars(r.theme);
  if(r.layout&&typeof renderLayout==='function'){renderLayout(r.layout);layoutShowAfterSwitch(r.layout)}
  loadGallery()}).catch(function(){toast('❌ 移除失敗')})}
function galleryImport(confirmIt,allowHost){
 var src=document.getElementById('galImportSource').value.trim();
 if(!src){toast('先貼私有 GitLab/Azure 網址或本機路徑');return}
 api('gallery/import',{method:'POST',body:JSON.stringify({source:src,confirm:!!confirmIt,allow_private_host:allowHost||''})}).then(function(r){
  var box=document.getElementById('galImportResult');
  if(r.needs_private_confirm){
   box.innerHTML='<div class="item"><b>⚠️ 私有主機確認</b><div>'+esc(r.message)+'</div>'+
    '<div class="hint">只有你信任這個公司私有主機（'+esc(r.host)+'）時才確認；確認後只允許這一個主機。</div></div>';
   var btn=document.createElement('button');btn.className='green';btn.textContent='我確認信任 '+r.host+'，繼續匯入';
   btn.onclick=function(){galleryImport(true,r.host)};box.firstChild.appendChild(btn);return}
  if(r.error){box.innerHTML='<div class="warn">❌ '+esc(r.error)+'</div>';return}
  if(r.needs_confirm){
   var a=r.audit||{};
   var perms=(a.permission_labels||[]).map(function(p){return '• '+esc(p.label)+'（'+esc(p.id)+'）'}).join('<br>');
   var warns=(a.warnings||[]).map(function(w){return '⚠️ '+esc(w)}).join('<br>');
   box.innerHTML='<div class="item"><b>審查結果：'+esc(a.kind)+'「'+esc(a.label||a.name)+'」</b>'+
    (perms?'<div>🔐 要求權限：<br>'+perms+'</div>':'')+
    (warns?'<div>'+warns+'</div>':'')+
    '<div class="hint">mod 跑在沙箱裡（不能連網/讀檔/執行程式），動作權限仍要你點頭。</div>'+
    '<button class="green" onclick="galleryImport(true,'+jsa(allowHost||'')+')">我確認來源可信，安裝</button></div>';
   return}
  box.innerHTML='<div class="item">✅ '+esc(r.message||'已安裝')+'</div>';
  if(r.theme&&typeof applyThemeVars==='function')applyThemeVars(r.theme);
  if(r.layout&&typeof renderLayout==='function'){renderLayout(r.layout);layoutShowAfterSwitch(r.layout)}
  loadGallery()}).catch(function(){toast('❌ 匯入失敗，連線出問題')})}
function renderModShelf(mods){
 var shelf=document.getElementById('modShelf');if(!shelf)return;
 if(!mods.length){shelf.innerHTML='<div class="item">還沒有 mod，從上面 Gallery 一鍵安裝，或從公司私有 Git 匯入。</div>';return}
 mods.forEach(function(m){modEnabledCache[m.name]=!!m.enabled});
 shelf.innerHTML=mods.map(function(m){
  var perms=(m.permission_labels||[]).map(function(p){return esc(p.label)}).join('、');
  return '<div class="galCard"><div><b>'+esc(m.emoji)+' '+esc(m.label)+'</b> <span class="hint">'+esc(m.name)+' '+(m.enabled?'· 啟用':'· 停用')+'</span></div>'+
   '<div class="hint">'+esc(m.description||'')+'</div>'+
   (perms?'<div class="galPerms">🔐 '+perms+'</div>':'')+
   (m.valid?'':'<div class="warn">⚠️ '+(m.problems||[]).map(esc).join('；')+'</div>')+
   '<div class="row"><button class="secondary" onclick="modToggle('+jsa(m.name)+','+(m.enabled?'false':'true')+')">'+(m.enabled?'⏸️ 停用':'▶️ 啟用')+'</button>'+
   '<button class="secondary" onclick="modExport('+jsa(m.name)+')">📦 匯出 pack</button>'+
   '<button class="secondary" onclick="modRemove('+jsa(m.name)+')">🗑️ 移除</button></div>'+
   (m.enabled&&m.valid?'<div data-mod-host="'+esc(m.name)+'"></div>':'')+'</div>'}).join('');
 shelf.querySelectorAll('[data-mod-host]').forEach(function(el){
  mountMod(el,el.getAttribute('data-mod-host'))})}
function modToggle(name,enable){
 api('mods/'+name+'/'+(enable?'enable':'disable'),{method:'POST',body:'{}'}).then(function(r){
  toast(r.message||'好了');loadGallery()})}
function modRemove(name){
 if(!confirm('移除 mod「'+name+'」？它的 storage 資料也會刪掉。'))return;
 api('mods/'+name+'/remove',{method:'POST',body:'{}'}).then(function(r){
  toast(r.message||'已移除');loadGallery()})}
function modExport(name,confirmIt){
 api('gallery/export',{method:'POST',body:JSON.stringify({kind:'mod',name:name,confirm:!!confirmIt})}).then(function(r){
  if(r.needs_confirm){if(confirm((r.message||'匯出掃描發現疑似機密')+'\n\n確認仍要匯出？'))modExport(name,true);return}
  if(r.error){toast('❌ '+r.error);return}
  var blob=new Blob([r.content],{type:'application/json'});
  var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=r.filename;a.click();
  toast('📦 pack 已下載，commit 到公司私有 GitLab/Azure 分享')})}
var modEnabledCache={};
function mountMod(el,name){
 if(!el)return;
 if(modEnabledCache[name]===false){el.innerHTML='<div class="hint">⏸️ mod 已停用，不會載入。</div>';delete modFrames[name];return}
 api('mods/'+name+'/code').then(function(r){
  if(r.error){el.innerHTML='<div class="warn">⚠️ '+esc(r.error)+'</div>';return}
  modEtags[name]=r.etag;
  var bridge='<script>window.hc={_pending:{},call:function(method,params){'+
   'return new Promise(function(resolve,reject){'+
   'var buf=new Uint8Array(16);(window.crypto||{}).getRandomValues?crypto.getRandomValues(buf):buf.forEach(function(_,i){buf[i]=Math.floor(Math.random()*256)});'+
   'var id=Array.prototype.map.call(buf,function(b){return ("0"+b.toString(16)).slice(-2)}).join("");'+
   'window.hc._pending[id]={resolve:resolve,reject:reject};'+
   'parent.postMessage({hc:1,id:id,method:method,params:params||{}},"*")})}};'+
   'window.addEventListener("message",function(e){if(e.source!==window.parent)return;var d=e.data;if(!d||d.hc!==2)return;'+
   'var p=window.hc._pending[d.id];if(!p)return;delete window.hc._pending[d.id];'+
   'if(d.error)p.reject(new Error(d.error));else p.resolve(d.result)});<\/script>';
  var style='<style>:root{color-scheme:light dark}body{font-family:-apple-system,BlinkMacSystemFont,"SF Pro Text","PingFang TC","Microsoft JhengHei",sans-serif;margin:0;padding:16px;font-size:14px;line-height:1.55;color:#1d1d1f;background:transparent;letter-spacing:-.005em}'+
   'h3{margin:0 0 12px;font-size:15px;font-weight:650;letter-spacing:-.01em}.row{display:flex;gap:8px;align-items:center;padding:7px 0;flex-wrap:wrap}'+
   '.item{padding:10px 0;border-bottom:1px solid rgba(128,128,128,.18)}.mut{opacity:.62}.tag{background:rgba(128,128,128,.14);border-radius:999px;padding:2px 9px;font-size:11.5px;font-weight:600}'+
   '.empty{opacity:.55;padding:20px 0;text-align:center}.err{color:#d92d20}.hint{opacity:.6;font-size:12px;margin-top:10px;line-height:1.6}'+
   '.stats{display:flex;gap:16px;font-weight:650;margin:8px 0;flex-wrap:wrap}.big{font-size:20px}'+
   'button{cursor:pointer;border-radius:10px;border:1px solid rgba(128,128,128,.3);background:rgba(128,128,128,.08);color:inherit;padding:7px 14px;font:inherit;font-weight:600;min-height:36px}'+
   'input,textarea{border:1px solid rgba(128,128,128,.3);border-radius:11px;padding:9px 12px;font:inherit;background:transparent;color:inherit;box-sizing:border-box}'+
   '@media(prefers-color-scheme:dark){body{color:#f5f5f7}}'+'</style>';
  var doc='<!DOCTYPE html><html><head><meta charset="utf-8">'+
   '<meta http-equiv="Content-Security-Policy" content="default-src \'none\'; script-src \'unsafe-inline\'; style-src \'unsafe-inline\'; img-src data: blob:; connect-src \'none\'; form-action \'none\'; base-uri \'none\'">'+
   style+'</head><body><div id="app">載入中…</div>'+bridge+
   '<script>'+r.js+'<\/script></body></html>';
  var iframe=document.createElement('iframe');
  iframe.className='modFrame';iframe.setAttribute('sandbox','allow-scripts');
  iframe.setAttribute('title','mod '+name);
  iframe.style.height=((r.manifest&&r.manifest.height)||320)+'px';
  iframe.srcdoc=doc;
  el.innerHTML='';el.appendChild(iframe);
  modFrames[name]=iframe;
 }).catch(function(){el.innerHTML='<div class="warn">⚠️ mod 載入失敗</div>'})}
window.addEventListener('message',function(e){
 var d=e.data;if(!d||d.hc!==1)return;
 if(typeof d.id!=='string'||!/^[0-9a-f]{32}$/.test(d.id))return;
 if(typeof d.method!=='string'||!d.method)return;
 var name=null,frame=null;
 Object.keys(modFrames).forEach(function(n){
  if(modFrames[n]&&modFrames[n].contentWindow===e.source){name=n;frame=modFrames[n]}});
 if(!name||!frame)return;
 if(modEnabledCache[name]===false)return;
 api('mods/'+name+'/call',{method:'POST',body:JSON.stringify({method:d.method,params:d.params||{}})})
  .then(function(r){
   frame.contentWindow.postMessage({hc:2,id:d.id,error:r.error||null,result:r.result},'*')})
  .catch(function(){frame.contentWindow.postMessage({hc:2,id:d.id,error:'host 連線失敗'},'*')})});
setInterval(function(){
 var hosts=document.querySelectorAll('[data-mod-host]');
 if(!hosts.length||document.hidden)return;
 api('mods').then(function(r){
  (r.mods||[]).forEach(function(m){
   if(modEtags[m.name]&&m.etag&&modEtags[m.name]!==m.etag&&m.enabled&&m.valid){
    hosts.forEach(function(el){
     if(el.getAttribute('data-mod-host')===m.name)mountMod(el,m.name)})}})})
  .catch(function(){})},5000);


/* ===== Design phase 2: SVG icon system (currentColor) ===== */
var ICONS={home:'M3 11l9-8 9 8v10a1 1 0 0 1-1 1h-5v-7h-6v7H4a1 1 0 0 1-1-1z',chat:'M4 4h16v12H8l-4 4z',bell:'M12 3a6 6 0 0 1 6 6c0 5 2 6 2 6H4s2-1 2-6a6 6 0 0 1 6-6zM10 19a2 2 0 0 0 4 0',grid:'M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z',store:'M4 7l1-3h14l1 3v3a3 3 0 0 1-6 0 3 3 0 0 1-6 0 3 3 0 0 1-4-3zM5 13v8h14v-8',team:'M8 11a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM2 20c0-3 3-5 6-5s6 2 6 5M16 11a3 3 0 1 0-1-5.8M17 15c3 .3 5 2.2 5 5',box:'M3 8l9-5 9 5v8l-9 5-9-5zM3 8l9 5 9-5M12 13v8',zap:'M13 2L4 14h6l-1 8 9-12h-6z',folder:'M3 6a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z',list:'M8 6h13M8 12h13M8 18h13M4 6h.01M4 12h.01M4 18h.01',coin:'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM12 7v10M15 9.5c-.6-1-1.7-1.5-3-1.5-1.7 0-3 .9-3 2s1 1.8 3 2.2 3 1 3 2.3-1.3 2-3 2c-1.3 0-2.4-.5-3-1.5',gear:'M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6zM19 12a7 7 0 0 0-.1-1.2l2-1.5-2-3.4-2.3 1a7 7 0 0 0-2-1.2L14.2 3h-4l-.4 2.7a7 7 0 0 0-2 1.2l-2.3-1-2 3.4 2 1.5A7 7 0 0 0 5 12c0 .4 0 .8.1 1.2l-2 1.5 2 3.4 2.3-1a7 7 0 0 0 2 1.2l.4 2.7h4l.4-2.7a7 7 0 0 0 2-1.2l2.3 1 2-3.4-2-1.5c.1-.4.1-.8.1-1.2z',search:'M11 5a6 6 0 1 0 0 12 6 6 0 0 0 0-12zM16 16l5 5',plus:'M12 5v14M5 12h14',moon:'M20 14A8 8 0 1 1 10 4a6.5 6.5 0 0 0 10 10z',target:'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8zM12 12h.01',book:'M5 4h14v16H5zM9 4v16',spark:'M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8z'};
function icon(n){return '<svg class="ic" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="'+(ICONS[n]||ICONS.grid)+'"/></svg>'}
function hydrateIcons(){var map={home:'home',chat:'chat',inbox:'bell',spaces:'grid',gallery:'store',team:'team',meetings:'team',goals:'target',artifacts:'box',skills:'book',triggers:'zap',projects:'folder',tasks:'list',cost:'coin',settings:'gear'};
 document.querySelectorAll('.tabs button').forEach(function(b){var m=(b.getAttribute('onclick')||'').match(/show\('([^']+)'\)/);if(!m||!map[m[1]]||b.querySelector('.ic'))return;
  b.innerHTML=b.innerHTML.replace(/^[^A-Za-z\u4e00-\u9fff]+/,'');b.insertAdjacentHTML('afterbegin',icon(map[m[1]])+' ')})}
document.addEventListener('DOMContentLoaded',hydrateIcons);setTimeout(hydrateIcons,300);

/* ===== Artifacts preview collaboration ===== */
function artRender(a,content){
 if(a.kind==='html')return '<iframe sandbox="" title="HTML 預覽" srcdoc="'+esc(content).replace(/"/g,'&quot;')+'"></iframe>';
 if(a.kind==='csv'||a.kind==='chart'){var rows=content.trim().split('\n').map(function(l){return l.split(',')});
  var nums=rows.slice(1).map(function(r){return parseFloat(r[1])}).filter(function(n){return !isNaN(n)});
  var chart='';if(nums.length){var mx=Math.max.apply(null,nums.concat([1]));
   chart=rows.slice(1).map(function(r){var n=parseFloat(r[1]);if(isNaN(n))return '';
    return '<div class="chartRow"><span style="width:110px">'+esc(r[0])+'</span><div class="bar" style="width:'+Math.max(2,n/mx*55)+'%"></div><b>'+esc(r[1])+'</b></div>'}).join('')}
  return chart+'<table>'+rows.map(function(r,i){return '<tr>'+r.map(function(c){return (i?'<td>':'<th>')+esc(c)+(i?'</td>':'</th>')}).join('')+'</tr>'}).join('')+'</table>'}
 if(a.kind==='json'){try{return '<pre>'+esc(JSON.stringify(JSON.parse(content),null,2))+'</pre>'}catch(e){return '<pre>'+esc(content)+'</pre>'}}
 return '<div style="white-space:pre-wrap">'+mdSafe(content)+'</div>'}
function artifactEdit(id){var cur=currentArtifact;var v=(cur.versions||[]).filter(function(x){return x.version===cur.current_version})[0]||{};
 openModal('<h2>編輯成果</h2><textarea id="artEditText" style="min-height:320px">'+esc(v.content||'')+'</textarea><div class="row"><button class="green" onclick="artifactSaveEdit('+jsa(id)+')">存成新版</button><button class="secondary" onclick="closeModal()">取消</button></div>')}
function artifactSaveEdit(id){api('artifacts/edit',{method:'POST',body:JSON.stringify({id:id,content:document.getElementById('artEditText').value})}).then(function(r){
 if(r.error){toast('❌ '+r.error);return}closeModal();toast('✅ '+r.message);loadArtifacts();openArtifact(id)})}
function artifactComment(id){var t=prompt('留言給這份成果（Bot 改版時會看到）：');if(!t)return;
 api('artifacts/comment',{method:'POST',body:JSON.stringify({id:id,body:t})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}toast('✅ 已留言');openArtifact(id)})}
function artifactRevise(id){var ins=prompt('請 Bot 怎麼改？例如：把結論放前面、補上風險段落');if(!ins)return;
 var bot=(currentArtifact&&currentArtifact.bot_id)||'code-reviewer';
 api('artifacts/handoff',{method:'POST',body:JSON.stringify({id:id,bot:bot,instruction:ins})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}toast('✅ '+r.message);show('chat');followJob(r.job,'')})}

// ---- v0.17 friction: quick dispatch / drag-drop / friendly errors / weekly / wall ----
function openQuick(){document.getElementById('quickModal').style.display='block';
 api('friction/hotkey').then(function(h){document.getElementById('hotkeyHint').textContent='全域熱鍵 '+(h.combo||'')+(h.on?'（啟用）':'（未啟用）')+'：'+(h.instructions||'')}).catch(function(){});
 setTimeout(function(){document.getElementById('quickText').focus()},50)}
function closeQuick(){document.getElementById('quickModal').style.display='none'}
function quickSend(){var v=document.getElementById('quickText').value.trim();if(!v)return;
 api('daily/dispatch',{method:'POST',body:JSON.stringify({objective:v})}).then(function(r){
  document.getElementById('quickMsg').textContent=r.message||r.error||'';
  if(!r.error){document.getElementById('quickText').value='';setTimeout(closeQuick,700);loadHome()}})}
document.addEventListener('keydown',function(e){
 if(e.ctrlKey&&e.shiftKey&&(e.key==='D'||e.key==='d')){e.preventDefault();openQuick()}
 if(e.key==='Escape'){closeQuick();closeDrop()}
 if(e.key==='Enter'&&document.activeElement&&document.activeElement.id==='quickText'&&!e.isComposing)quickSend()});
var dropState=null;
function closeDrop(){var m=document.getElementById('dropModal');if(m)m.style.display='none';dropState=null}
document.addEventListener('dragover',function(e){var t=e.target.closest?e.target.closest('[data-drop-bot]'):null;
 if(t){e.preventDefault();t.style.outline='3px dashed #c2511f'}});
document.addEventListener('dragleave',function(e){var t=e.target.closest?e.target.closest('[data-drop-bot]'):null;
 if(t)t.style.outline=''});
document.addEventListener('drop',function(e){var t=e.target.closest?e.target.closest('[data-drop-bot]'):null;
 if(!t||!e.dataTransfer||!e.dataTransfer.files.length)return;
 e.preventDefault();t.style.outline='';
 var files=Array.prototype.slice.call(e.dataTransfer.files);
 dropState={bot:t.getAttribute('data-drop-bot'),name:t.getAttribute('data-drop-name'),files:files,paths:[]};
 document.getElementById('dropTitle').textContent='📎 把檔案派給 '+dropState.name+'？';
 document.getElementById('dropFiles').innerHTML=files.map(function(f){return '• '+esc(f.name)+'（'+Math.round(f.size/1024)+' KB）'}).join('<br>');
 document.getElementById('dropMsg').textContent='確認後才上傳＋派工，不會直接執行。';
 document.getElementById('dropModal').style.display='block'});
function dropConfirm(){if(!dropState)return;var st=dropState;
 document.getElementById('dropMsg').textContent='上傳中…';
 var chain=Promise.resolve([]);
 st.files.forEach(function(f){chain=chain.then(function(paths){
  var fd=new FormData();fd.append('file',f);
  return fetch('/api/upload',{method:'POST',headers:{'X-HC-Token':token},body:fd})
   .then(function(r){return r.json()}).then(function(r){
    if(r.error)throw new Error(r.error);paths.push(r.path);return paths})})});
 chain.then(function(paths){
  return api('friction/drop',{method:'POST',body:JSON.stringify({bot:st.bot,
   objective:document.getElementById('dropObjective').value,attachments:paths})})})
 .then(function(r){document.getElementById('dropMsg').textContent=r.message||r.error||'';
  if(!r.error)setTimeout(function(){closeDrop();loadHome()},800)})
 .catch(function(err){showFriendlyError(String(err&&err.message||err))})}
var errFixCode='';
function showFriendlyError(raw){api('friction/translate',{method:'POST',body:JSON.stringify({error:String(raw||'')})})
 .then(function(f){document.getElementById('errTitle').textContent='⚠️ '+f.title;
  document.getElementById('errExplain').textContent=f.explain;
  document.getElementById('errRaw').textContent=f.raw||raw;
  errFixCode=f.fix;document.getElementById('errFixBtn').textContent='🔧 '+f.fix_text;
  document.getElementById('errMsg').textContent='';
  document.getElementById('errModal').style.display='block'})
 .catch(function(){toast('❌ '+raw)})}
function errFix(){api('friction/fix',{method:'POST',body:JSON.stringify({fix:errFixCode})}).then(function(r){
 document.getElementById('errMsg').textContent=r.message||r.error||'';
 var go={setup:'settings','retry-setup':'settings','mcp-settings':'settings',cost:'cost','needs-you':'inbox'}[errFixCode];
 if(go&&!r.error)setTimeout(function(){document.getElementById('errModal').style.display='none';show(go)},600)})}
function loadWeekly(){api('friction/weekly').then(function(r){
 var h='<div class="item"><b>'+esc(r.week)+'</b>（'+esc(r.from)+' ~ '+esc(r.to)+'）<br>'+
 (r.highlights||[]).map(function(x){return esc(x)}).join('<br>')+
 '<div class="hint">'+esc(r.assumption)+'</div></div><div class="cards">';
 h+=(r.bots||[]).map(function(b){return '<div class="card"><div class="name">'+esc(b.emoji)+' '+esc(b.name)+'</div>'+
  '<div class="job">✅ 完成 '+b.tasks_done+' · ❌ 失敗 '+b.tasks_failed+'<br>🎓 新技能 '+
  esc((b.new_skills||[]).join('、')||'—')+' · 🧠 新記憶 '+b.new_memories+
  '<br>⏱️ 估省約 '+b.est_saved_min+' 分鐘</div></div>'}).join('');
 document.getElementById('weeklyBody').innerHTML=h+'</div>'})}
function loadWall(){api('friction/wall').then(function(rows){
 document.getElementById('wallList').innerHTML=(rows&&rows.length)?rows.map(function(e){
  var stars='';for(var i=1;i<=5;i++)stars+='<button class="secondary" onclick="wallRate('+jsa(e.id)+','+i+')" aria-label="評 '+i+' 分">'+(i<=e.rating?'⭐':'☆')+'</button>';
  return '<div class="card"><div class="name">🧱 '+esc(e.title)+'</div><div class="job">'+esc(e.kind)+
   (e.author?' · by '+esc(e.author):'')+' · 匯入 '+e.imports+' 次<br>'+esc(e.description||'')+
   (e.source?'<br><small>'+esc(e.source)+'</small>':'')+'</div>'+
   '<div class="row"><button class="green" onclick="wallImport('+jsa(e.id)+')">⬇️ 匯入</button>'+stars+'</div></div>'}).join('')
  :'<div class="hint">分享牆還空著——貼上第一個同事的 pack 吧。</div>'})}
function wallAdd(){api('friction/wall',{method:'POST',body:JSON.stringify({
 title:document.getElementById('wallTitle').value,author:document.getElementById('wallAuthor').value,
 source:document.getElementById('wallSource').value,pack:document.getElementById('wallPack').value,kind:'bot'})})
 .then(function(r){document.getElementById('wallMsg').textContent=r.error||'✅ 已貼上分享牆';loadWall()})}
function wallImport(id,confirmIt,allowHost){
 api('friction/wall/import',{method:'POST',body:JSON.stringify({id:id,confirm:!!confirmIt,allow_private_host:allowHost||''})}).then(function(r){
  if(r.needs_private_confirm){
   if(confirm('⚠️ 私有主機確認\n'+(r.message||'')+'\n\n只有你信任這個公司私有主機（'+r.host+'）時才確認；確認後只允許這一個主機。'))wallImport(id,true,r.host);
   return}
  if(r.error){showFriendlyError(r.error);return}
  if(r.needs_confirm){
   var a=r.audit||{},lines=['審查結果：'+(a.kind||'')+'「'+(a.label||a.name||'')+'」'];
   (a.permission_labels||[]).forEach(function(p){lines.push('🔐 要求權限：'+p.label+'（'+p.id+'）')});
   (a.permissions||[]).forEach(function(p){if(!a.permission_labels)lines.push('🔐 要求權限：'+p)});
   (r.warnings||a.warnings||[]).forEach(function(w){lines.push('⚠️ '+w)});
   lines.push('','確認來源可信才匯入；信任等級重置為 supervised。');
   if(confirm(lines.join('\n')))wallImport(id,true,allowHost||'');
   return}
  toast(r.message||'✅ 已匯入');loadWall();loadBots()})}
function wallRate(id,n){api('friction/wall/rate',{method:'POST',body:JSON.stringify({id:id,rating:n})}).then(loadWall)}

/* ---------- Minimal mode (v0.19) ---------- */
function openWeeklyBot(){openChat('weekly-reporter','週報 Bot')}
function loadBotToggles(){api('bots?all=1').then(function(bots){
 var el=document.getElementById('botToggles');if(!el)return;
 el.innerHTML=(bots||[]).map(function(b){
  return '<label style="display:flex;gap:8px;align-items:center;padding:4px 0">'+
  '<input type="checkbox" '+(b.Enabled?'checked':'')+' onchange="toggleBotEnabled('+jsa(b.ID)+',this.checked)">'+
  esc(b.Emoji||'🤖')+' '+esc(b.Name)+' <small>'+esc(b.ID)+'</small></label>'}).join('')}).catch(function(){})}
function toggleBotEnabled(id,on){
 api('bots/'+encodeURIComponent(id)+'/enabled',{method:'POST',body:JSON.stringify({enabled:on})})
 .then(function(){toast(on?'✅ 已啟用':'🙈 已隱藏');loadBots();loadHome()})}

function spaceToArtifact(id){api('spaces/'+encodeURIComponent(id)+'/to-artifact',{method:'POST',body:'{}'})
 .then(function(r){toast(r.error?'❌ '+r.error:r.message);if(!r.error)show('artifacts')})}

// ---------- v0.24 context memory + proactive ----------
function loadContextMemory(){api('context-memory').then(function(r){
 var el=document.getElementById('contextMemoryList');if(!el)return;
 var mems=(r.memories||[]).filter(function(m){return m.status==='active'});
 el.innerHTML=mems.length?mems.map(function(m){
  return '<div class="item" style="margin:6px 0"><b>['+esc(m.category)+']</b> '+esc(m.fact)+
  ' <button class="secondary" onclick="editStructuredMemory('+jsa(m.id)+','+jsa(m.fact)+')">編輯</button>'+
  ' <button class="secondary" onclick="deleteStructuredMemory('+jsa(m.id)+')">刪除</button></div>'}).join('')
  :'<div class="hint">還沒有結構化記憶。對助理說「記住：我偏好…」或在下面新增。</div>';
 var p=r.proactive||{};
 document.getElementById('proEnabled').checked=!!p.enabled;
 document.getElementById('proCompletion').checked=!!p.completion_notify;
 document.getElementById('proFollowUp').checked=!!p.follow_up;
 document.getElementById('proReminders').checked=!!p.reminders;
 document.getElementById('proQuietStart').value=(p.quiet_start==null?22:p.quiet_start);
 document.getElementById('proQuietEnd').value=(p.quiet_end==null?8:p.quiet_end);
}).catch(function(e){var el=document.getElementById('contextMemoryList');if(el)el.textContent='載入失敗：'+e.message})}
function addStructuredMemory(){var f=document.getElementById('smemFact').value.trim();if(!f)return;
 api('context-memory',{method:'POST',body:JSON.stringify({category:document.getElementById('smemCategory').value,fact:f})})
 .then(function(){document.getElementById('smemFact').value='';loadContextMemory()})
 .catch(function(e){document.getElementById('contextMemoryResult').textContent=e.message})}
function editStructuredMemory(id,oldFact){var f=prompt('更正這條記憶（舊的會被取代並保留歷史）：',oldFact);if(!f)return;
 api('context-memory/'+encodeURIComponent(id)+'/edit',{method:'POST',body:JSON.stringify({fact:f})}).then(loadContextMemory)}
function deleteStructuredMemory(id){if(!confirm('刪除這條記憶？'))return;
 api('context-memory/'+encodeURIComponent(id)+'/delete',{method:'POST',body:'{}'}).then(loadContextMemory)}
function saveProactive(){api('context-memory/proactive',{method:'POST',body:JSON.stringify({
 enabled:document.getElementById('proEnabled').checked,
 completion_notify:document.getElementById('proCompletion').checked,
 follow_up:document.getElementById('proFollowUp').checked,
 reminders:document.getElementById('proReminders').checked,
 quiet_start:parseInt(document.getElementById('proQuietStart').value,10)||0,
 quiet_end:parseInt(document.getElementById('proQuietEnd').value,10)||0})})
 .then(function(){document.getElementById('contextMemoryResult').textContent='✅ 主動跟進設定已儲存'})
 .catch(function(e){document.getElementById('contextMemoryResult').textContent=e.message})}
