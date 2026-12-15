package core

// Embedded web UI (zh-TW default, IME-safe). No external assets.
const webHTML = `<!DOCTYPE html>
<html lang="zh-TW">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>HerdingCats 貓咪團隊</title>
<style>
:root{--font-scale:1;--sidebar-w:264px;--avatar-scale:1;--bg:#f6f4ef;--sidebar:#efece5;--surface:#fffdfa;--surface2:#f3efe7;--ink:#26221d;--muted:#7c7468;--accent:#d96c2c;--accent-ink:#fff;--green:#2d9d78;--red:#d9534f;--amber:#e0a32e;--line:#e4ddd1;--shadow:0 1px 2px rgba(60,45,25,.06),0 8px 24px rgba(60,45,25,.07);--shadow-lg:0 12px 40px rgba(40,30,15,.22);--r:14px;--r-sm:10px;--focus:#d96c2c}
html[data-theme=dark]{--bg:#171512;--sidebar:#1e1b17;--surface:#23201b;--surface2:#2b2721;--ink:#f0eadf;--muted:#a79c8c;--accent:#e8843f;--line:#38322a;--shadow:0 1px 2px rgba(0,0,0,.4),0 8px 24px rgba(0,0,0,.35);--shadow-lg:0 12px 40px rgba(0,0,0,.6)}
*{box-sizing:border-box}
html,body{height:100%}
body{margin:0;font-size:calc(16.5px * var(--font-scale,1));font-family:-apple-system,BlinkMacSystemFont,"SF Pro Text","PingFang TC","Microsoft JhengHei","Noto Sans TC",sans-serif;background:var(--bg);color:var(--ink);line-height:1.55;-webkit-font-smoothing:antialiased}
#app{display:flex;height:100vh;height:100dvh;overflow:hidden}
/* ---------- Sidebar ---------- */
#sidebar{width:var(--sidebar-w,264px);flex:none;background:var(--sidebar);border-right:1px solid var(--line);display:flex;flex-direction:column;padding:18px 14px 12px;overflow-y:auto;z-index:40}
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
.advNav{margin-top:6px}.advNav summary{cursor:pointer;font-size:13px;font-weight:700;letter-spacing:.08em;color:var(--muted);padding:10px;list-style:none}.advNav summary::-webkit-details-marker{display:none}.advNav .navLabel{padding-top:8px}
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
.composerWrap{position:relative}
.mentionList{position:absolute;left:0;right:0;top:100%;background:var(--surface);border:1px solid var(--line);border-radius:var(--r);z-index:30;min-width:260px;display:none;box-shadow:var(--shadow-lg);overflow:hidden;max-height:320px;overflow-y:auto}
.mentionList div{padding:11px 15px;cursor:pointer;font-size:15.5px}
.mentionList div:hover,.mentionList div.sel{background:var(--surface2)}
.mentionList small{color:var(--muted)}
.attachChips{display:flex;flex-wrap:wrap;gap:8px;margin:10px 0}
.attachChip{display:flex;align-items:center;gap:8px;background:var(--surface2);border:1px solid var(--line);border-radius:12px;padding:6px 8px 6px 12px;font-size:14px;max-width:100%}
.attachChip img{width:44px;height:44px;object-fit:cover;border-radius:8px}
.attachChip button{min-height:32px;padding:2px 10px;font-size:13px}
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



/* ---------- Customization + office mod ---------- */
body.density-compact .item,body.density-compact .zone,body.density-compact .card{padding:10px 12px;margin:7px 0}
body.density-compact main{padding-top:12px}
body.density-compact .tabs button{min-height:34px;padding:6px 10px}
body.layout-list .zones{grid-template-columns:1fr}
body.layout-list .cards{grid-template-columns:1fr}
body.anim-none *{animation:none!important}
#customBar{background:var(--surface);border:1px solid var(--line);border-radius:18px;padding:14px 16px;margin:0 0 16px;box-shadow:var(--shadow)}
#customBar .row input{flex:1;min-width:200px;margin:0}
.presetGrid{display:grid;grid-template-columns:repeat(auto-fill,minmax(210px,1fr));gap:13px;margin:13px 0}
.presetCard{border:1px solid var(--line);border-radius:16px;padding:14px;background:var(--surface);box-shadow:var(--shadow)}
.presetCard .swatches{display:flex;gap:6px;margin:9px 0}
.presetCard .sw{width:26px;height:26px;border-radius:8px;border:1px solid var(--line)}
.presetCard textarea{min-height:56px;font-size:14px;padding:9px 11px}
.presetCard button{width:100%;margin-top:9px}
#officeScene{display:none;border:1px solid var(--line);border-radius:20px;overflow:hidden;margin:0 0 18px;box-shadow:var(--shadow);background:var(--surface)}
#officeScene.on{display:block}
.officeHead{display:flex;gap:9px;align-items:center;padding:10px 14px;flex-wrap:wrap}
.officeHead b{font-size:17px}
#officeWrap{position:relative;background:#d9c7a7}
#officeCanvas{display:block;width:100%;height:560px;touch-action:none;cursor:grab}
#officeCanvas:active{cursor:grabbing}
.officeTools{position:absolute;right:10px;bottom:10px;display:flex;gap:6px}
.officeTools button{padding:6px 11px;min-height:34px;background:rgba(255,253,250,.94);color:#26221d}
#officeHint{position:absolute;left:10px;bottom:10px;background:rgba(30,25,18,.72);color:#fff8ec;border-radius:999px;padding:4px 12px;font-size:12.5px;pointer-events:none}
@media(max-width:640px){#officeCanvas{height:430px}}
body.font-mono{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,"Noto Sans Mono TC",monospace}
body.font-serif{font-family:Georgia,"Songti TC","PMingLiU",serif}


/* ---------- Bot meetings ---------- */
#meetingRoom{margin-top:16px}
.phaseBar{display:flex;gap:6px;flex-wrap:wrap;margin:10px 0}
.phaseChip{background:var(--surface2);border:1px solid var(--line);border-radius:999px;padding:5px 13px;font-size:14px;color:var(--muted)}
.phaseChip.on{background:var(--accent);color:var(--accent-ink);border-color:var(--accent);font-weight:700}
.meetSeats{display:flex;gap:12px;flex-wrap:wrap;margin:12px 0}
.seat{display:flex;flex-direction:column;align-items:center;gap:3px;background:var(--surface);border:1.5px solid var(--line);border-radius:16px;padding:12px 14px;min-width:104px;box-shadow:var(--shadow);text-align:center}
.seat small{color:var(--muted);font-size:12.5px}
.seat.speaking{border-color:var(--accent);outline:2.5px solid var(--accent);transform:translateY(-3px)}
.seat .voteBadge{font-size:13px;font-weight:700}
#meetingSpeeches{max-height:520px;overflow:auto;background:var(--surface);border:1px solid var(--line);border-radius:16px;padding:14px;margin:12px 0}
.meetSpeech{display:flex;gap:11px;margin:12px 0;align-items:flex-start}
.meetSpeech .bubble{margin:0;max-width:88%}
.meetSpeech.latest .bubble{outline:2px solid var(--accent)}
.meetSpeech .who{font-weight:700;font-size:14.5px}
.meetSpeech .ph{color:var(--muted);font-size:12.5px;margin-left:7px}
.riskHigh{color:var(--red);font-weight:700}
.riskLow{color:var(--green);font-weight:700}

/* ---------- Layout files (window tree) + office card ---------- */
#layoutBtn{white-space:nowrap}
#layoutMenu{display:none;position:absolute;right:16px;top:58px;z-index:60;width:min(340px,92vw);background:var(--surface);border:1px solid var(--line);border-radius:16px;box-shadow:var(--shadow-lg);padding:10px}
#layoutMenu.open{display:block}
#layoutMenu .layItem{display:flex;gap:9px;align-items:flex-start;width:100%;background:transparent;border:0;color:var(--ink);text-align:left;padding:10px 11px;border-radius:11px;cursor:pointer;min-height:44px}
#layoutMenu .layItem:hover{background:var(--surface2)}
#layoutMenu .layItem.on{background:var(--surface2);outline:1.5px solid var(--accent)}
#layoutMenu .layItem small{display:block;color:var(--muted);font-size:12.5px;font-weight:400}
#layoutMenu .layFoot{display:flex;gap:7px;flex-wrap:wrap;border-top:1px solid var(--line);padding-top:10px;margin-top:6px}
#layoutMenu .layFoot button{padding:7px 12px;min-height:38px;font-size:13.5px}
#layoutRoot{height:calc(100dvh - 66px);padding:12px;box-sizing:border-box}
.layoutRow{display:flex;flex-direction:row;gap:12px;height:100%;min-height:0;min-width:0}
.layoutCol{display:flex;flex-direction:column;gap:12px;height:100%;min-height:0;min-width:0}
.layoutPane{min-height:0;min-width:0;display:flex}
.layoutPane>*{flex:1;min-height:0;min-width:0}
.galGrid{display:grid;grid-template-columns:repeat(auto-fill,minmax(240px,1fr));gap:14px;margin:12px 0}
.galCard{background:var(--surface);border:1px solid var(--line);border-radius:16px;padding:14px;box-shadow:var(--shadow);display:flex;flex-direction:column;gap:8px}
.galPreview{height:86px;border-radius:12px;border:1px solid var(--line);display:flex;overflow:hidden}
.galPreview div{flex:1;display:flex;align-items:center;justify-content:center;font-size:12px;padding:4px;text-align:center}
.galSwatches{display:flex;gap:6px}
.galSwatches span{width:26px;height:26px;border-radius:8px;border:1px solid var(--line)}
.galPerms{font-size:12.5px;color:var(--muted)}
.modFrame{width:100%;border:1px solid var(--line);border-radius:14px;background:var(--surface)}
.modShelf{display:grid;grid-template-columns:repeat(auto-fill,minmax(320px,1fr));gap:14px;margin:12px 0}
.layoutBlock{background:var(--surface);border:1px solid var(--line);border-radius:16px;box-shadow:var(--shadow);overflow:auto;display:flex;flex-direction:column;min-height:0}
.layoutBlockHead{flex:none;display:flex;align-items:center;gap:8px;padding:8px 14px;border-bottom:1px solid var(--line);font-weight:700;font-size:14.5px;background:var(--surface2);border-radius:16px 16px 0 0}
.layoutBlockBody{flex:1;min-height:0;overflow:auto;padding:6px 14px 14px}
.layoutBlock[data-block=sidebar]{overflow:hidden;padding:0}
.layoutBlock[data-block=sidebar] #sidebar{width:100%;height:100%;border-right:0;position:static;transform:none;box-shadow:none}
.layoutBlock[data-block=office]{overflow:hidden}
.layoutBlock[data-block=office] #officeScene{border:0;border-radius:0;box-shadow:none;margin:0;height:100%;display:flex;flex-direction:column}
.layoutBlock[data-block=office] #officeWrap{flex:1;min-height:0}
.layoutBlock[data-block=office] #officeCanvas{height:100%;min-height:320px}
.layoutBlock[data-block=cat-helper] #catPanel{position:static;display:flex;width:100%;height:100%;min-height:380px;border:0;border-radius:0;box-shadow:none}
.layoutStack{display:flex;flex-direction:column;min-height:0;min-width:0}
.layoutTabs{flex:none;display:flex;gap:5px;flex-wrap:wrap;padding:0 2px 7px}
.layoutTabs button{background:var(--surface2);color:var(--ink);border:1px solid var(--line);border-radius:999px;padding:6px 14px;min-height:36px;font-size:13.5px}
.layoutTabs button.on{background:var(--accent);color:var(--accent-ink);border-color:var(--accent);font-weight:700}
.layoutStackBody{flex:1;min-height:0;display:flex}
.layoutStackBody>*{flex:1;min-height:0;min-width:0}
.layoutText{padding:16px 18px;white-space:pre-wrap;line-height:1.65}
.layoutText h3{margin:0 0 8px}
#layoutDrawerToggle{position:fixed;right:100px;bottom:22px;z-index:89;border-radius:999px;box-shadow:var(--shadow-lg);display:none}
#layoutDrawer{position:fixed;top:0;right:0;height:100dvh;width:min(420px,94vw);z-index:88;background:var(--surface);border-left:1px solid var(--line);box-shadow:var(--shadow-lg);transform:translateX(105%);transition:transform .28s cubic-bezier(.32,.72,.24,1);display:flex;flex-direction:column}
#layoutDrawer.open{transform:translateX(0)}
#layoutDrawerHead{flex:none;display:flex;align-items:center;gap:9px;padding:13px 16px;border-bottom:1px solid var(--line)}
#layoutDrawerHead b{flex:1}
#layoutDrawerBody{flex:1;min-height:0;overflow:auto;padding:8px 14px 14px}
#layoutDrawerBody #catPanel{position:static;display:flex;width:100%;height:100%;min-height:420px;border:0;box-shadow:none}
body.layout-retro98{background:#008080}
body.layout-retro98 #topbar{background:#c0c0c0;border-bottom:2px outset #ffffff}
body.layout-retro98 .layoutBlock,body.layout-retro98 #sidebar,body.layout-retro98 .item,body.layout-retro98 .zone,body.layout-retro98 .card{border:2px outset #ffffff;border-radius:2px;box-shadow:2px 2px 0 rgba(0,0,0,.35)}
body.layout-retro98 .layoutBlockHead{background:#000080;color:#fff;border-radius:0}
body.layout-retro98 button{border:2px outset #ffffff;border-radius:2px}
body.layout-retro98 .layoutTabs button.on{background:#000080;color:#fff}
#officeCard{display:none;position:absolute;right:12px;top:12px;z-index:5;width:min(330px,calc(100% - 24px));max-height:calc(100% - 24px);overflow:auto;background:rgba(255,253,250,.97);color:#26221d;border:1px solid rgba(0,0,0,.16);border-radius:16px;box-shadow:0 14px 38px rgba(30,20,10,.3);padding:15px 16px}
#officeCard.open{display:block}
#officeCard h3{margin:0 34px 4px 0;font-size:18px}
#officeCard .ocClose{position:absolute;right:9px;top:9px;background:transparent;color:#7c7468;min-height:34px;padding:3px 9px;font-size:17px}
#officeCard .ocRow{margin:7px 0;font-size:14.5px}
#officeCard .ocNeeds{background:#fff4e0;border:1.5px solid #e0a32e;border-radius:12px;padding:11px 12px;margin:10px 0}
#officeCard .ocBtns{display:flex;gap:7px;flex-wrap:wrap;margin-top:11px}
#officeCard .ocBtns button{padding:8px 14px;min-height:40px;font-size:14px}
#officeCard .ctxBarOuter{height:9px;background:#e9e2d4;border-radius:99px;overflow:hidden;margin-top:4px}
#officeCard .ctxBarInner{height:100%;background:#2d9d78;border-radius:99px}
@media(max-width:900px){#layoutRoot{height:auto;min-height:calc(100dvh - 66px)}.layoutRow{flex-direction:column;height:auto}.layoutBlock{min-height:300px}}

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
.spaceFrame{width:100%;height:620px;border:1px solid var(--line);border-radius:16px;background:#fff}
.spaceCard{cursor:pointer}.spaceCard:hover{border-color:var(--accent)}
#sideSpaces button{display:flex;width:100%;text-align:left;gap:8px;align-items:center}
/* Christmas effect */
#snowLayer{position:fixed;inset:0;pointer-events:none;z-index:90;overflow:hidden;display:none}
body.effect-christmas #snowLayer{display:block}
.flake{position:absolute;top:-24px;color:#fff;text-shadow:0 0 6px rgba(180,220,255,.9);animation:snowFall linear infinite}
@keyframes snowFall{to{transform:translateY(110vh) translateX(46px) rotate(320deg)}}
#santaClimb{position:fixed;left:calc(var(--sidebar-w) - 34px);bottom:-70px;font-size:44px;z-index:91;display:none;pointer-events:none;animation:santaClimb 26s ease-in-out infinite;filter:drop-shadow(0 4px 6px rgba(0,0,0,.35))}
body.effect-christmas #santaClimb{display:block}
@keyframes santaClimb{0%{transform:translateY(0) rotate(-6deg)}38%{transform:translateY(-62vh) rotate(5deg)}46%{transform:translateY(-64vh) rotate(-14deg)}54%{transform:translateY(-62vh) rotate(8deg)}100%{transform:translateY(0) rotate(-6deg)}}
#reindeerWall{position:fixed;right:10px;top:86px;font-size:46px;z-index:91;display:none;pointer-events:none;animation:deerWiggle 3.2s ease-in-out infinite}
body.effect-christmas #reindeerWall{display:block}
@keyframes deerWiggle{0%,100%{transform:rotate(-7deg)}50%{transform:rotate(6deg) translateY(5px)}}
body.effect-christmas .item,body.effect-christmas .zone,body.effect-christmas .galCard{position:relative}
body.effect-christmas .item::before,body.effect-christmas .galCard::before{content:'🦌';position:absolute;right:8px;top:-16px;font-size:22px;animation:deerWiggle 3.6s ease-in-out infinite;pointer-events:none}
body.effect-christmas button.green{background:repeating-linear-gradient(45deg,#c81e3a 0 12px,#fff7ed 12px 24px);color:#7f1d1d;border-color:#c81e3a;font-weight:800}
body.effect-christmas #catBadge{background:#b45309;animation:bellShake 1.4s ease-in-out infinite}
body.effect-christmas #catBtn::after{content:'🦌';position:absolute;top:-22px;right:-8px;font-size:26px}
@keyframes bellShake{0%,100%{transform:rotate(-10deg)}50%{transform:rotate(12deg) scale(1.12)}}
body.effect-christmas .bar,body.effect-christmas progress{background:repeating-linear-gradient(90deg,#e11d48 0 10px,#f59e0b 10px 20px,#22c55e 20px 30px,#3b82f6 30px 40px)}
body.effect-christmas #tab-inbox{animation:giftBounce 1.8s ease-in-out infinite}
@keyframes giftBounce{0%,100%{transform:translateY(0)}50%{transform:translateY(-3px)}}
/* K-pop neon effect */
#kpopLayer{position:fixed;inset:0;pointer-events:none;z-index:89;overflow:hidden;display:none}
body.effect-kpop #kpopLayer{display:block}
.kpopParticle{position:absolute;bottom:-30px;animation:kpopFloat linear infinite;text-shadow:0 0 12px #ff4ecd,0 0 22px #22d3ee}
@keyframes kpopFloat{to{transform:translateY(-112vh) rotate(300deg)}}
body.effect-kpop .item,body.effect-kpop .zone,body.effect-kpop .galCard,body.effect-kpop .presetCard{border:1.5px solid #ff4ecd;box-shadow:0 0 14px rgba(255,78,205,.45),0 0 28px rgba(34,211,238,.28);transform:rotate(-.4deg)}
body.effect-kpop .item:nth-child(even),body.effect-kpop .galCard:nth-child(even){transform:rotate(.5deg);border-color:#22d3ee}
body.effect-kpop h2,body.effect-kpop #viewTitle{background:linear-gradient(90deg,#ff4ecd,#a855f7,#22d3ee);-webkit-background-clip:text;background-clip:text;color:transparent;text-shadow:none}
body.effect-kpop button.green{background:linear-gradient(90deg,#ff4ecd,#7c3aed,#06b6d4);border-color:#ff4ecd;box-shadow:0 0 16px rgba(255,78,205,.65)}
body.effect-kpop #sidebar{box-shadow:inset -3px 0 18px rgba(255,78,205,.5)}
body.effect-kpop #catBtn{box-shadow:0 0 22px rgba(255,78,205,.85),0 0 34px rgba(34,211,238,.55)}
body.anim-none #snowLayer,body.anim-none #santaClimb,body.anim-none #reindeerWall,body.anim-none #kpopLayer{display:none!important}
@media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}#snowLayer,#santaClimb,#reindeerWall,#kpopLayer{display:none!important}}
/* ===== Design System v2 — Apple-grade refinement =====
   8pt spacing, neutral color ramp, hairline borders, layered elevation,
   restrained accent. Theme palettes tint; structure stays constant. */
:root{--shadow:0 1px 2px rgba(16,24,40,.05),0 4px 16px rgba(16,24,40,.05);--shadow-lg:0 24px 64px rgba(16,24,40,.22),0 4px 16px rgba(16,24,40,.10);--green:#177a4c;--red:#d92d20;--amber:#b54708}
html[data-theme=dark]{--green:#32b67a;--red:#f97066;--amber:#fdb022;--shadow:0 1px 2px rgba(0,0,0,.35),0 6px 20px rgba(0,0,0,.28)}
body{font-size:calc(15.5px * var(--font-scale,1));letter-spacing:-.006em;background:radial-gradient(1200px 600px at 85% -10%,color-mix(in srgb,var(--accent) 7%,transparent),transparent 60%),var(--bg)}
#sidebar{background:color-mix(in srgb,var(--sidebar) 88%,transparent);backdrop-filter:blur(20px) saturate(1.4);padding:20px 12px 12px}
.logo{padding:2px 10px 16px}.logo .mark{width:36px;height:36px;display:flex;align-items:center;justify-content:center;background:var(--surface);border:1px solid var(--line);border-radius:11px;font-size:21px;box-shadow:var(--shadow)}
.logo b{font-size:17px;letter-spacing:-.02em}.logo small{font-size:12px}
.paletteBtn{border-radius:11px;padding:8px 12px;font-size:13.5px;box-shadow:none;background:color-mix(in srgb,var(--surface) 72%,transparent)}
.navLabel{font-size:11px;letter-spacing:.09em;text-transform:uppercase;padding:16px 10px 5px;opacity:.85}
.tabs{gap:1px}.tabs button{font-size:14.5px;padding:7px 10px;min-height:36px;border-radius:9px;gap:9px}
.tabs button.on{background:color-mix(in srgb,var(--accent) 13%,var(--surface));box-shadow:none;color:var(--ink);font-weight:650}
.tabs button.on::before{content:"";width:3px;height:18px;border-radius:2px;background:var(--accent);margin-left:-13px;margin-right:4px}
#sideRoster .roster{font-size:13.5px;padding:5px 10px;border-radius:9px}
#projectBar{font-size:12.5px}#projectBar select{font-size:14px;border-radius:10px;padding:8px 10px}
#health{font-size:12.5px;border-radius:12px;background:color-mix(in srgb,var(--surface) 78%,transparent)}
#topbar{padding:12px 32px;background:color-mix(in srgb,var(--bg) 78%,transparent);backdrop-filter:blur(20px) saturate(1.5)}
#viewTitle{font-size:19px;letter-spacing:-.02em;font-weight:700}
main{max-width:1080px;padding:28px 32px 88px}
h1{font-size:32px;letter-spacing:-.025em}h2{font-size:20px;letter-spacing:-.018em;margin:32px 0 12px}h3{font-size:15.5px;letter-spacing:-.01em}
button{font-size:14.5px;font-weight:600;padding:9px 18px;border-radius:11px;min-height:40px;letter-spacing:-.005em}
button.secondary{background:color-mix(in srgb,var(--surface) 85%,transparent)}
.chip{min-height:34px;padding:6px 14px;font-size:13.5px}
.card,.item,.zone,.tcard,.presetCard,.galCard{border-radius:18px;box-shadow:var(--shadow)}
.card{padding:20px}.item{padding:18px 20px;margin:12px 0}.zone{padding:20px}
.askbox{border-radius:22px;padding:20px;box-shadow:var(--shadow)}
textarea{font-size:16px;border-radius:16px;padding:14px 16px;background:color-mix(in srgb,var(--surface2) 55%,var(--surface))}
input[type=text],input[type=password],input[type=url]{border-radius:12px;font-size:15px;padding:11px 14px}
.hint{font-size:12.5px;line-height:1.6}
.bubble{border-radius:20px;padding:12px 17px}
.zone .cnt{font-size:12px;padding:1px 8px;vertical-align:2px}
.roster{border-radius:999px;padding:6px 14px 6px 8px;box-shadow:none}
#welcome{border:1px solid var(--line);border-radius:22px;padding:24px}
#customBar{border-radius:18px;padding:12px 16px}#customBar .chips{margin:8px 0 2px;gap:6px}#customBar .chip{min-height:30px;padding:4px 11px;font-size:12.5px}
.galGrid{grid-template-columns:repeat(auto-fill,minmax(258px,1fr));gap:16px}
.galCard{padding:16px;gap:9px;transition:transform .18s ease,box-shadow .18s ease}
.galCard:hover{transform:translateY(-2px);box-shadow:var(--shadow-lg)}
.galPreview{height:104px;border-radius:14px;border:0;position:relative;box-shadow:inset 0 0 0 1px rgba(16,24,40,.08)}
.galPreview div{font-size:11.5px;font-weight:600;letter-spacing:.01em}
.galCard b{font-size:15px;letter-spacing:-.01em}
.layoutBlock{border-radius:18px}.layoutBlockHead{background:transparent;font-size:13px;letter-spacing:.02em;padding:11px 16px}
#officeScene{border-radius:22px}
.officeHead{padding:12px 18px}.officeHead b{font-size:16px;letter-spacing:-.015em}
#officeWrap{background:#e8e2d5}
.modalbox{border-radius:24px;padding:28px}
.palette{border-radius:20px}
#catBtn{width:56px;height:56px;font-size:27px;border:1px solid var(--line);animation:none}
#catBtn:hover{transform:scale(1.05)}
#catPanel{border-radius:22px}
pre{background:#1c1c1e;color:#f5f5f7;border-radius:14px}
#toast{background:rgba(28,28,30,.94);color:#f5f5f7;border-radius:999px;padding:11px 20px;font-size:14px;backdrop-filter:blur(12px)}
body.effect-kpop .item,body.effect-kpop .zone,body.effect-kpop .galCard,body.effect-kpop .presetCard{transform:none;border-width:1px;box-shadow:0 0 0 1px rgba(255,78,205,.35),0 12px 32px rgba(124,58,237,.28)}
body.effect-kpop .item:nth-child(even),body.effect-kpop .galCard:nth-child(even){transform:none}
body.effect-christmas button.green{background:linear-gradient(135deg,#c81e3a,#9f1239);color:#fff;border-color:transparent}
@media(max-width:900px){main{padding:20px 16px 72px}#topbar{padding:10px 16px}}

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

<div class="navLabel">每天用</div>
<nav aria-label="主要導覽">
<div class="tabs">
<button aria-label="導覽" id="tab-home" class="on" onclick="show('home')">🏠 首頁</button>
<button aria-label="導覽" id="tab-chat" onclick="show('chat')">💬 對話</button>
<button aria-label="導覽" id="tab-inbox" onclick="show('inbox')">🔔 需要你</button>
<button aria-label="導覽" id="tab-spaces" onclick="show('spaces')">🪟 空間</button>
<button aria-label="導覽" id="tab-gallery" onclick="show('gallery')">🛍️ Gallery</button>
</div>
<details class="advNav" id="advNav"><summary>▸ 進階</summary>
<div class="navLabel">協作</div><div class="tabs">
<button aria-label="導覽" id="tab-team" onclick="show('team')">👥 團隊協作</button>
<button aria-label="導覽" id="tab-meetings" onclick="show('meetings')">🗣️ Bot 會議</button>
<button aria-label="導覽" id="tab-goals" onclick="show('goals')">🎯 目標</button>
</div>
<div class="navLabel">成果與技能</div><div class="tabs">
<button aria-label="導覽" id="tab-artifacts" onclick="show('artifacts')">📦 成果庫</button>
<button aria-label="導覽" id="tab-skills" onclick="show('skills')">🎓 技能工坊</button>
</div>
<div class="navLabel">自動化與管理</div><div class="tabs">
<button aria-label="導覽" id="tab-triggers" onclick="show('triggers')">⚡ 自動化</button>
<button aria-label="導覽" id="tab-projects" onclick="show('projects')">📁 專案</button>
<button aria-label="導覽" id="tab-tasks" onclick="show('tasks')">📋 任務</button>
<button aria-label="導覽" id="tab-cost" onclick="show('cost')">💰 成本中心</button>
<button aria-label="導覽" id="tab-settings" onclick="show('settings')">⚙️ 設定</button>
</div>
</details>
</nav>
<div class="navLabel">🪟 空間</div>
<div id="sideSpaces"><span class="hint">還沒有空間</span></div>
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
<button class="secondary" id="layoutBtn" onclick="toggleLayoutMenu()" aria-label="切換版面（Ctrl+Shift+L）">🧩 版面：經典 ▾</button>
<div id="layoutMenu" role="menu" aria-label="版面選單"></div>
<span style="flex:1"></span>
<button class="secondary" onclick="openPalette()">🔍 搜尋 <kbd>⌘K</kbd></button>
<button class="green" onclick="openWizard()">✨ 新 Bot</button>
</div>
<div id="layoutRoot" style="display:none" aria-label="版面區"></div>
<main id="mainScroll">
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
<div id="customBar">
<div class="row"><b>🎨 換個樣子</b><span class="hint">一句話改整個首頁版面與風格，立刻生效</span>
<span style="flex:1"></span>
<button class="secondary" onclick="toggleOffice()" id="officeToggle">🏢 辦公室場景</button>
<button class="secondary" onclick="openThemeGuide()" aria-label="客製化引導">？引導</button></div>
<div class="row" style="margin-top:10px">
<input type="text" id="themePrompt" placeholder="例如：深海夜晚、卡片大一點、辦公室場景（或：貓咪咖啡館）" aria-label="主題 prompt">
<button class="green" onclick="applyThemePrompt()">✨ 套用</button>
<button class="secondary" onclick="show('gallery')">🛍️ Gallery 外觀商店</button>
<button class="secondary" onclick="undoTheme()">↩️ 復原</button>
<button class="secondary" onclick="resetTheme()">🐱 重置</button>
</div>
<div class="chips">
<button class="chip" onclick="themeChip('貓咪咖啡館')">☕ 貓咪咖啡館</button>
<button class="chip" onclick="themeChip('太空站控制台')">🚀 太空站</button>
<button class="chip" onclick="themeChip('深海夜晚、緊湊、辦公室場景')">🌊 深海夜晚</button>
<button class="chip" onclick="themeChip('海邊小屋辦公室、白天場景')">🏖️ 海邊小屋</button>
<button class="chip" onclick="themeChip('遊戲任務板')">🎮 遊戲任務板</button>
<button class="chip" onclick="themeChip('使用 Muse 風格')">🐱 Muse 風格</button>
<button class="chip" onclick="themeChip('使用 Grok Bot 風格')">⚡ Grok Bot 風格</button>
<button class="chip" onclick="themeChip('使用 Orca 風格')">🐋 Orca 風格</button>
<button class="chip" onclick="themeChip('使用 herdr app 風格')">⌨️ herdr app 風格</button>
<button class="chip" onclick="themeChip('聖誕節風格')">🎄 聖誕節慶</button>
<button class="chip" onclick="themeChip('K-pop neon 風格')">💜 K-pop Neon</button>
</div>
<div id="themeMsg" class="hint"></div>
</div>
<div id="officeScene" data-variant="office" aria-label="Bot 辦公室地圖">
<div class="officeHead"><b id="officeTitle">🏢 Bot 辦公室</b><span class="hint" id="officeSub">俯視地圖：Bot 會走動、工作、開會，狀態是真的</span>
<span style="flex:1"></span><button class="secondary" onclick="officeFit()">🎯 全圖</button><button class="secondary" onclick="toggleOffice()">📋 經典版面</button></div>
<div id="officeWrap"><canvas id="officeCanvas" aria-label="辦公室地圖，點 Bot 看卡片，拖 Bot 換座位，點會議室看會議"></canvas>
<div id="officeCard" role="dialog" aria-label="Bot 卡片"></div>
<div id="officeHint">拖曳平移 · 滾輪縮放 · 點 Bot 看卡片 · 拖 Bot 換座位 · 點會議室看會議</div>
<div class="officeTools"><button onclick="officeZoom(1.2)" aria-label="放大">＋</button><button onclick="officeZoom(0.83)" aria-label="縮小">－</button><button onclick="officeFit()">全圖</button></div></div>
</div>
<div class="askbox">
<label for="askText" style="font-size:23px;font-weight:700">想請 Bot 團隊幫什麼忙？用中文打就好</label>
<div class="composerWrap">
<textarea id="askText" placeholder="例如：幫我修登入逾時的 bug（打 @ 可以選 Bot 交棒）"></textarea>
<div class="mentionList" id="mentionList" role="listbox" aria-label="選擇 Bot"></div>
</div>
<div class="chips">
<button class="chip" onclick="chip('幫我修這個 bug：')">🔧 修 bug</button>
<button class="chip" onclick="chip('產生這週的週報')">📰 寫週報</button>
<button class="chip" onclick="chip('查 Jira 有哪些逾期工單')">📋 查 Jira</button>
<button class="chip" onclick="chip('幫我設計一個 API：')">🏗️ 設計 API</button>
<button class="chip" onclick="chip('review 我的 code，找問題')">🔍 review 我的 code</button>
</div>
<div class="attachChips" id="attachArea"></div>
<button class="secondary" onclick="document.getElementById('fileInput').click()">📎 附加檔案/圖片</button>
<input type="file" id="fileInput" multiple style="display:none">
<button onclick="sendAsk()">送出 ➤</button>
<button class="secondary" onclick="sendChief()">🧭 交給統籌分派</button>
<div class="hint">Enter 送出（中文選字時不會誤送），Shift+Enter 換行。可以拖放檔案、直接貼上圖片（Ctrl+V），或打 @ 選 Bot。圖片會以檔案路徑交給 Bot，模型能不能看圖取決於它是否支援視覺。</div>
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
<div id="skillPatternStrip"></div>
<div class="hint">技能從連續對話裡萃取：在「🎓 技能工坊」勾選多輪對話、或聊天時按「錄製技能」，下次同類的事一鍵重做，也可以分享給同事。<button class="secondary" onclick="show('skills')">🎓 打開技能工坊</button></div>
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
<div class="row"><button class="secondary" id="captureBtn" onclick="toggleCapture()">⏺️ 開始錄製技能</button>
<span class="hint" id="captureHint">錄製後自然地跟 Bot 做完一件事，停止後自動整理成技能（糾正會變成陷阱提醒）。</span></div>
<div id="skillChips" class="chips"></div>
<div class="askbox">
<div class="composerWrap">
<textarea id="chatText" placeholder="繼續問，或 @ 某位 Bot 交棒…"></textarea>
<div class="mentionList" id="chatMentionList" role="listbox" aria-label="選擇 Bot"></div>
</div>
<div class="attachChips" id="chatAttachArea"></div>
<div class="hint">Enter 送出（選字中不會誤送），Shift+Enter 換行，輸入 @ 可以選 Bot（中文名或 id 都可搜尋），/skill 技能名稱 輸入 直接套用技能。可以貼上圖片（Ctrl+V）、拖放或附加檔案；圖片以路徑交給 Bot，模型能不能看圖取決於視覺支援。</div>
<button class="secondary" onclick="document.getElementById('chatFileInput').click()">📎 附加檔案/圖片</button>
<input type="file" id="chatFileInput" multiple style="display:none">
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
<section id="view-triggers" style="display:none"><h2>⚡ 自動化：觸發器、排程、巡邏、今日建議</h2>
<div class="hint">統一入口：觸發器是引擎，排程是時間觸發器，巡邏是內建範本，今日建議是自動化產出。舊排程/巡邏已自動遷移成觸發器（原紀錄停用保留，不會重複跑）。</div>
<div class="chips"><button class="chip" onclick="show('home')">🌅 看今日建議（首頁）</button><button class="chip" onclick="triggerExample('schedule')">⏰ 新增排程</button></div>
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

<section id="view-meetings" style="display:none"><h2>🗣️ Bot 會議：自主討論、投票、決策</h2>
<div class="hint">給一個議題，Bot 們會自己開會：主席開場 → 各自提案 → 互相批判 → 修訂 → 投票 → 決策。低風險行動自動建立任務執行，高風險（刪除/花費/對外/正式環境）先進「需要你」等你核准。你可以隨時插話、停止或否決。DEMO 練習模式的發言會標示 DEMO 模擬。</div>
<div class="askbox">
<label>會議議題</label>
<textarea id="meetingTopic" placeholder="例如：要不要把登入逾時從 30 分鐘改成 8 小時？"></textarea>
<div class="row"><input type="text" id="meetingBots" placeholder="參加者 bot id（逗號分隔，留空自動挑相關 Bot）" style="flex:2">
<select id="meetingChair" style="flex:1;font-size:16px;padding:11px;border-radius:12px" aria-label="會議主席"></select>
<input type="text" id="meetingRounds" value="1" style="width:90px" aria-label="批判修訂輪數"></div>
<div class="hint">右邊數字是批判＋修訂輪數（1–3，越多越花 token）。主席預設統籌 Chief of Staff。</div>
<button class="green" onclick="startMeetingUI()">🚀 開始會議（即時觀看）</button>
<button class="secondary" onclick="proposeMeetingUI()">🤖 請 Bot 提議開會（先進需要你核准）</button>
<div id="meetingStartResult"></div></div>
<div id="meetingRoom" style="display:none">
<h3 id="meetingTitle"></h3>
<div class="phaseBar" id="meetingPhases"></div>
<div class="meetSeats" id="meetingSeats"></div>
<div id="meetingTally"></div>
<h3>💡 提案</h3><div class="board" id="meetingProposals"></div>
<h3>💬 發言（即時）</h3><div id="meetingSpeeches"></div>
<div id="meetingDecision"></div>
<h3>✅ 行動項目</h3><div id="meetingActions"></div>
<textarea id="meetingSay" placeholder="隨時插話：下一位發言的 Bot 會看到並回應" style="min-height:64px"></textarea>
<div class="row"><button onclick="sendMeetingInterject()">送出插話 ➤</button>
<button class="secondary" onclick="meetingAct('stop')">🛑 停止會議</button>
<button class="secondary" onclick="meetingAct('veto')">🚫 否決決策行動</button></div>
<div class="hint">否決會取消尚未執行的行動任務；已完成的行動不會自動還原。</div>
</div>
<h3>過去的會議（點開重播紀錄）</h3><div id="meetingHistory"></div></section>
<section id="view-artifacts" style="display:none"><h2>📦 成果庫：Bot 的工作成果都在這裡</h2>
<div class="hint">Bot 完成任務後成果自動保存、版本化。可以預覽、複製、下載、比較版本、回復舊版，或交給另一位 Bot 審查改進（自動變新版）。</div>
<div id="artifactList"><div class="item">載入中…</div></div>
<div id="artifactDetail"></div></section>

<section id="view-skills" style="display:none">
<h2>🎓 技能工坊：從對話裡挖出可重複的做法</h2>
<div class="hint">技能很少只藏在一句回覆裡——它藏在「問 → 糾正 → 調整 → 確認」的連續對話裡。三種方式：勾選多輪對話萃取、聊天時錄製、或等系統發現你重複問同類問題時一鍵存。</div>
<div id="skillPatternList"></div>
<div class="item"><h3>⛏️ 從對話歷史萃取</h3>
<div class="row"><select id="mineBot" style="flex:1"><option value="">全部 Bot</option></select>
<input type="text" id="mineTopic" placeholder="主題關鍵字（選填）" style="flex:1">
<select id="mineDays"><option value="0">全部時間</option><option value="7">最近 7 天</option><option value="30">最近 30 天</option><option value="90">最近 90 天</option></select>
<button class="secondary" onclick="loadTimeline()">🔍 載入對話</button></div>
<div class="hint">勾選要萃取的對話（Shift+點選可連續選取一段）。不勾選就用上面的篩選範圍萃取。</div>
<div id="timelineList"><div class="hint">按「載入對話」看你跟 Bot 的對話時間軸。</div></div>
<div class="row"><span id="mineSelCount" class="hint">已選 0 輪</span>
<button class="green" onclick="mineSkills(false)">⛏️ 萃取成技能草稿</button>
<button onclick="mineSkills(true)">🤖 萃取＋AI 精修</button></div>
<div class="hint">規則萃取立刻給草稿；AI 精修在背景進行，完成自動換上，失敗就用規則版，不會卡住。</div></div>
<div class="item"><h3>📚 技能庫</h3>
<div class="row"><input type="text" id="skillSearch" placeholder="搜尋技能名稱、用途、步驟…" style="flex:1" oninput="loadSkills()"></div>
<div id="skillLibrary"><div class="hint">載入中…</div></div></div>
</section>
<section id="view-cost" style="display:none"><h2>💰 成本中心：本週額度與用量</h2>
<div id="costBody"><div class="item">載入中…</div></div>
<div class="item"><h3>設定</h3>
<div class="row"><input type="text" id="costQuota" placeholder="每週額度 tokens（例如 5000000）" style="flex:1">
<input type="text" id="costBudgetUSD" placeholder="LiteLLM 週預算 US$（預設 500）" style="flex:1">
<input type="text" id="costCheap" placeholder="便宜模型名稱（智慧路由用）" style="flex:1"></div>
<div class="row"><input type="text" id="costRateModel" placeholder="費率模型名稱" style="flex:1">
<input type="text" id="costRateUSD" placeholder="每百萬 token 美元（你自己輸入，我們不猜價格）" style="flex:1"></div>
<label><input type="checkbox" id="askChiefDefault"> 之後 ask 預設交給統籌 Chief of Staff 分派</label>
<div class="row"><button class="green" onclick="saveCost(false)">儲存設定</button>
<button onclick="saveCost(true)">⚡ 儲存並套用智慧路由</button>
<button class="secondary" onclick="downloadCSV()">⬇️ 匯出 CSV</button></div>
<div class="hint">金額只來自 provider 回報或你輸入的費率；沒有費率就只顯示 token，不猜價格。估算與實測分開標示。</div></div></section>
<section id="view-spaces" style="display:none">
<h2>🪟 Bot 空間：互動小 app</h2>
<div class="hint">一句話建立，資料持久化，人和 Bot 都能更新。空間跑在沙箱裡：不能連網/讀檔，只能透過權限橋讀寫自己的資料。</div>
<div class="item"><b>✨ 一句話建立空間</b>
<div class="row"><input type="text" id="spacePrompt" placeholder="例如：幫我做一個 sprint 看板" style="flex:1" aria-label="空間 prompt">
<button class="green" onclick="createSpace()">建立空間</button></div>
<div class="chips" id="spaceTemplates"></div></div>
<div id="spaceList" class="galGrid"><div class="item">載入中…</div></div>
<div id="spaceStage"></div>
</section>
<section id="view-gallery" style="display:none">
<h2>🛍️ Gallery：版面、mod、主題、空間（內建離線）</h2>
<div class="hint">全部內建在程式裡，一鍵安裝不用連外網、不用 GitHub，公司 VM 離線也能用。原創受啟發作品，無第三方素材。mod 跑在沙箱裡：不能連網、不能讀檔、不能執行程式，只能透過你核准的權限橋存取資料。</div>
<div class="row"><input type="text" id="galSearch" placeholder="搜尋 Gallery…" oninput="renderGallery()" style="flex:1">
<button class="chip" onclick="galFilter='all';renderGallery()">全部</button>
<button class="chip" onclick="galFilter='layout';renderGallery()">🧩 版面</button>
<button class="chip" onclick="galFilter='mod';renderGallery()">🧱 Mod</button>
<button class="chip" onclick="galFilter='theme';renderGallery()">🎨 主題</button>
<button class="chip" onclick="galFilter='space';renderGallery()">🪟 空間</button></div>
<div id="galGrid" class="galGrid"><div class="item">載入中…</div></div>
<h3>🧱 已安裝的 mod</h3>
<div class="hint">啟用的 mod 顯示在下面；也可以把 mod 放進版面：在 layout JSON 加 {"type":"block","block":"mod:名稱"}。改 mod 的 main.js 存檔會自動 hot-reload。</div>
<div id="modShelf" class="modShelf"></div>
<h3>📥 從公司私有 Git 安裝</h3>
<div class="item"><div class="hint">貼私有 GitLab/Azure 的 pack 網址（raw 檔案或 .zip），或本機資料夾/.zip/.json 路徑。安裝前會先審查權限與程式碼提醒，確認才安裝。不需要、也不會連 GitHub 或外網。</div>
<div class="row"><input type="text" id="galImportSource" placeholder="https://gitlab.company.local/.../pack.json 或 C:\packs\my-mod" style="flex:1">
<button class="green" onclick="galleryImport(false)">審查並安裝</button></div>
<div id="galImportResult"></div></div>
</section>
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

<h2>🔌 MCP 工具（所有 Bot 共用）</h2>
<div class="hint">MCP（Model Context Protocol）讓 Bot 使用外部工具：檔案、資料庫、GitHub、公司內部系統等。設定存在本機 mcp.json（Claude Desktop 相容格式），金鑰用 $環境變數 引用，不要把明文金鑰寫進來。看起來會改變外部狀態的工具（刪除/寫入/執行）Bot 呼叫前需要你核准（autonomous 信任除外）。</div>
<div id="mcpList"><div class="item">載入中…</div></div>
<div class="item"><b>➕ 新增 MCP server</b>
<label>名稱（英文小寫，例如 files、github）</label>
<input type="text" id="mcpName" placeholder="files">
<label>類型</label>
<select id="mcpType" onchange="mcpTypeChange()" style="font-size:16px;padding:10px;border-radius:12px;width:100%">
<option value="stdio">本機程式（stdio）</option>
<option value="http">遠端 HTTP（streamable）</option>
<option value="sse">遠端 SSE（legacy）</option></select>
<div id="mcpStdioFields">
<label>指令</label><input type="text" id="mcpCommand" placeholder="npx">
<label>參數（一行一個）</label><textarea id="mcpArgs" style="min-height:64px" placeholder="-y&#10;@modelcontextprotocol/server-filesystem&#10;/path/to/folder"></textarea>
<label>環境變數（一行一個 KEY=$VAR，金鑰用 $ 引用）</label><textarea id="mcpEnv" style="min-height:52px" placeholder="API_KEY=$MY_API_KEY"></textarea>
</div>
<div id="mcpHttpFields" style="display:none">
<label>URL</label><input type="url" id="mcpUrl" placeholder="https://example.com/mcp">
<label>Headers（一行一個 Name: 值，金鑰用 $ 引用）</label><textarea id="mcpHeaders" style="min-height:52px" placeholder="Authorization: Bearer $MY_TOKEN"></textarea>
</div>
<button class="green" onclick="addMCP()">🔌 加入並測試</button>
<div id="mcpAddResult" style="margin-top:10px"></div></div>
<div class="item"><b>🎛️ 每位 Bot 能用的 MCP 工具</b>
<div class="hint">預設全部可用。勾選後只有勾的能用（存本機覆寫；也可以在 bot.yaml 寫 spec.mcp_tools）。先按上面 server 的「測試」載入工具清單。</div>
<div class="row"><select id="mcpBotSelect" onchange="renderMCPBotTools()" style="flex:1;font-size:16px;padding:10px;border-radius:12px"></select>
<button class="secondary" onclick="saveMCPBotTools(true)">全部可用（清除限制）</button>
<button class="green" onclick="saveMCPBotTools(false)">儲存勾選</button></div>
<div id="mcpBotTools"><div class="hint">載入中…</div></div>
<div id="mcpBotResult"></div></div>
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
<button id="layoutDrawerToggle" onclick="toggleLayoutDrawer()" aria-label="開關版面抽屜">🧩 抽屜</button>
<div id="layoutDrawer" aria-label="版面抽屜"><div id="layoutDrawerHead"><b id="layoutDrawerTitle">抽屜</b><button class="secondary" onclick="toggleLayoutDrawer(false)" aria-label="關閉抽屜">✕ 關閉</button></div><div id="layoutDrawerBody"></div></div>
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
<tr><td><kbd>Ctrl</kbd> <kbd>Shift</kbd> <kbd>L</kbd></td><td>輪切版面（layouts/*.json）</td></tr>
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
<div id="snowLayer" aria-hidden="true"></div><div id="santaClimb" aria-hidden="true" title="聖誕老人爬牆中">🎅</div><div id="reindeerWall" aria-hidden="true" title="麋鹿巴著牆">🦌</div><div id="kpopLayer" aria-hidden="true"></div>
<div id="toast"></div>
<script>
var token=new URLSearchParams(location.search).get('token')||'';
var currentBot='',currentGroup='',attachments=[],botsCache=[];
function api(path,opts){opts=opts||{};opts.headers=Object.assign({'X-HC-Token':token,'Content-Type':'application/json'},opts.headers||{});
 return fetch('/api/'+path,opts).then(function(r){return r.json()})}
function esc(s){return String(s||'').replace(/[&<>"']/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]})}
function safeColor(c,fb){return /^#[0-9a-fA-F]{6}$/.test(String(c||''))?String(c):(fb||'#ffe3cc')}
function jsa(s){return esc(JSON.stringify(String(s==null?'':s)))}
function show(v){['home','chat','team','meetings','goals','inbox','tasks','projects','triggers','artifacts','skills','cost','spaces','gallery','settings'].forEach(function(x){
 var mounted=(typeof layoutState!=='undefined'&&!layoutState.legacy&&
  Object.keys(layoutBlockViews).some(function(b){return layoutBlockViews[b]===x&&layoutState.blocks[b]}));
 document.getElementById('view-'+x).style.display=(x===v||mounted?'block':'none');
 document.getElementById('tab-'+x).className=(x===v?'on':'')});
 if(typeof layoutShowHook==='function')layoutShowHook(v);
 if(v==='home')loadHome(); if(v==='team')loadTeam(); if(v==='meetings')loadMeetings(); if(v==='goals')loadGoals(); if(v==='chat')loadContext(); if(v==='inbox')loadInbox(); if(v==='tasks')loadTasks(); if(v==='projects')loadProjects(); if(v==='triggers')loadTriggers(); if(v==='artifacts')loadArtifacts(); if(v==='skills')loadSkillsView(); if(v==='cost')loadCost(); if(v==='spaces')loadSpaces(); if(v==='gallery')loadGallery(); if(v==='settings'){loadSetup();loadPatience();loadMCP()} loadHealth()}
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
  '<button class="secondary" onclick="runEval('+jsa(b.ID)+','+jsa(b.Name)+')">🧪 評測分頁</button>'+
  '<button class="secondary" onclick="currentBot='+jsa(b.ID)+';show(\'chat\');loadContext()">🧠 Context 分頁</button>'+
  '<button class="secondary" onclick="show(\'artifacts\')">📦 報告/成果分頁</button>'+
  '<button class="secondary" onclick="openAppearance('+jsa(b.ID)+','+jsa(b.Name)+','+jsa(b.Emoji)+','+jsa((b.Color||'#ffe3cc'))+','+jsa((b.Tone||''))+')">🎨 頭像</button>'+
  '<label style="align-self:center"><input type="checkbox" class="sharePick" value="'+esc(b.ID)+'"> 勾選</label></div></div>'}).join('')});
 api('groups').then(function(gs){document.getElementById('groups').innerHTML=(gs||[]).map(function(g){
  return '<div class="card"><div class="emoji">👥</div><div class="name">'+esc(g.name)+'</div><div class="job">'+esc((g.members||[]).join('、'))+'</div>'+
  '<div class="row"><button onclick="openGroup('+jsa(g.id)+','+jsa(g.name)+')">💬 群聊</button>'+
  '<button class="secondary" onclick="shareBots([],'+jsa(g.id)+')">📤 分享群組</button></div></div>'}).join('')})}
function openChat(id,name){currentBot=id;currentGroup='';document.getElementById('chatTitle').textContent='💬 '+name;show('chat');loadContext();refreshCapture();loadSkillChips();document.getElementById('chatText').focus()}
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
  return '<option value="'+esc(b.ID)+'">'+esc(b.Name)+'</option>'}).join('');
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
     '<button class="secondary" onclick="teachSkill('+jsa(r.job.task_id)+')">🎓 在技能工坊存成技能</button>';
     document.getElementById('messages').appendChild(fb);maybeScroll(fb)}
    loadBriefing()})}}
 ['text','tool','status','notice','done','error','heartbeat'].forEach(function(t){
  es.addEventListener(t,onEv)});
 es.onerror=function(){/* EventSource auto-reconnects with Last-Event-ID */}}
function doSend(text,chief){show('chat');addBubble(text,'me');setProgress('🤔 思考中…');
 var body={text:text,bot:currentBot,group:currentGroup,attachments:attachments.map(function(a){return a.path}),chief:!!chief};
 attachments=[];renderAttachments();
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
  return '<span class="attachChip">'+(a.url?'<img src="'+a.url+'" alt="">':'📎')+
  '<span>'+esc(a.name)+'</span>'+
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
   attachments.push({path:r.path,name:r.name||file.name,url:isImg?URL.createObjectURL(file):''});
   renderAttachments();
   toast('📎 已附加：'+(r.name||file.name)+(isImg?'（圖片以路徑交給 Bot，模型需支援視覺才看得到）':''))}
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

loadHealth();loadBots();loadSpaces();loadTheme();loadLayout();loadWelcome();reattachJobs();loadProjects();loadBriefing();loadSkills();loadSkillPatterns();loadHome();
setInterval(loadHealth,15000);
setInterval(pollLayout,3000);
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
 '<div id="artifactBody" style="white-space:pre-wrap">'+mdSafe(cur.content||'')+'</div>'+
 '<div class="row"><button onclick="navigator.clipboard&&navigator.clipboard.writeText(document.getElementById(\'artifactBody\').innerText);toast(\'📋 已複製\')">📋 複製</button>'+
 '<button class="secondary" onclick="handoffArtifact('+jsa(a.id)+')">🤝 交給 Bot 繼續改</button>'+
 '<button class="green" onclick="artifactToSpace('+jsa(a.id)+')">🪟 一鍵變空間</button></div>'+
 '<h4>版本歷史</h4>'+vers+'<div id="artifactDiff"></div></div>';
 document.getElementById('artifactDetail').scrollIntoView()})}
function artifactVersion(id,v){api('artifacts/'+id).then(function(r){
 var ver=(r.artifact.versions||[]).filter(function(x){return x.version===v})[0];
 if(ver)document.getElementById('artifactBody').innerHTML=mdSafe(ver.content)})}
function artifactDiff(id,from,to){api('artifacts/diff',{method:'POST',body:JSON.stringify({id:id,from:from,to:to})}).then(function(r){
 document.getElementById('artifactDiff').innerHTML='<h4>🔀 v'+from+' → v'+to+'</h4><pre style="white-space:pre-wrap">'+esc((r.diff||[]).join('\n'))+'</pre>'})}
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
function loadCost(){api('cost').then(function(r){document.getElementById('askChiefDefault').checked=(r.ask_default==='chief-of-staff');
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
var viewTitles={home:'🏠 首頁',chat:'💬 對話',team:'👥 團隊協作',meetings:'🗣️ Bot 會議',goals:'🎯 目標',inbox:'🔔 需要你',tasks:'📋 任務',projects:'📁 專案',triggers:'⚡ 自動化',artifacts:'📦 成果庫',skills:'🎓 技能工坊',cost:'💰 成本中心',spaces:'🪟 空間',gallery:'🛍️ Gallery',settings:'⚙️ 設定'};
var currentView='home';
var _show=show;
show=function(v){currentView=v;_show(v);
 var adv=document.getElementById('advNav');
 if(adv&&['team','meetings','goals','artifacts','skills','triggers','projects','tasks','cost','settings'].indexOf(v)>=0)adv.open=true;
 var t=document.getElementById('viewTitle');if(t)t.textContent=viewTitles[v]||v;
 document.title=(needsCount>0?'('+needsCount+') ':'')+(viewTitles[v]||v)+' · HerdingCats';
 ['home','chat','team','meetings','goals','inbox','tasks','projects','triggers','artifacts','skills','cost','spaces','gallery','settings'].forEach(function(x){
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
 a.push({icon:'🎨',label:'換外觀（Gallery 商店）',hint:'客製化',run:function(){show('gallery')}});
 a.push({icon:'🏢',label:'切換辦公室場景',hint:'客製化',run:function(){show('home');toggleOffice()}});
 a.push({icon:'🛍️',label:'開啟 Gallery（版面/mod/主題/空間）',hint:'Gallery',run:function(){show('gallery')}});
 a.push({icon:'🪟',label:'開啟 Bot 空間',hint:'空間',run:function(){show('spaces')}});
 a.push({icon:'🧩',label:'輪切版面（Ctrl+Shift+L）',hint:'版面',run:function(){cycleLayout()}});
 (layoutState.layouts||[]).forEach(function(l){a.push({icon:'🧩',label:'使用 '+l.name+' layout',hint:'版面',run:function(){switchLayout(l.name)}})});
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
 if(e.ctrlKey&&e.shiftKey&&e.key.toLowerCase()==='l'){e.preventDefault();cycleLayout();return}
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
 if(!r.onboarded)setTimeout(function(){openThemeGuide(true)},900)}).catch(function(){})}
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
  '<textarea id="themePackOut" style="min-height:220px">'+esc(r.pack)+'</textarea>'+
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
  '<div class="hint">之後隨時點首頁「？引導」重看，或問右下角貓咪小幫手「怎麼換版面」。</div>')}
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
function officeStart(){var cv=document.getElementById('officeCanvas');if(!cv)return;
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
 cv.addEventListener('pointerdown',function(e){
  var w=worldPos(e);var c=botAt(w);var seat=deskSeatAt(w);
  office.moved=false;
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
  var best=botAt(w);
  if(best){openOfficeCard(best.bot.id);return}
  var seat=deskSeatAt(w);
  if(seat>=0){var seatBot=orderedOfficeBots()[seat];
   if(seatBot){openOfficeCard(seatBot.id);return}}
  closeOfficeCard();
  if(w.x>796&&w.x<1216&&w.y>44&&w.y<404){
   if(lastHome&&lastHome.meeting_id){show('meetings');openMeeting(lastHome.meeting_id)}
   else show('team')}});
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
 var cat=document.getElementById('catPanel');if(cat)cat.classList.remove('open');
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
 el.style.display=(node.block==='sidebar'||node.block==='office'||node.block==='cat-helper')?'flex':'block';
 if(node.block==='office'){el.classList.add('on')}
 if(node.block==='cat-helper'){el.classList.add('open')}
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
function renderLayout(payload,quiet){
 if(!payload||!payload.layout)return;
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
 if(layoutState.error&&layoutState.error!==prevError){
  toast('⚠️ '+layoutState.error+'（按 Ctrl+Shift+L 或版面選單可切換）')}
 else if(!quiet&&payload.message)toast(payload.message)}
function layoutUpdateButton(){
 var btn=document.getElementById('layoutBtn');if(!btn)return;
 var label=layoutState.active;
 layoutState.layouts.forEach(function(l){if(l.name===layoutState.active)label=l.label||l.name});
 btn.textContent='🧩 版面：'+label+' ▾'}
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
 var open=(typeof force==='boolean')?force:!menu.classList.contains('open');
 menu.classList.toggle('open',open);if(open)layoutRenderMenu()}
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
 toggleLayoutMenu(false);
 api('layouts/switch',{method:'POST',body:JSON.stringify({name:name})}).then(function(r){
  if(r.error){toast('❌ '+r.error);return}
  renderLayout(r);layoutShowAfterSwitch(r)}).catch(function(){toast('❌ 連線出問題')})}
function cycleLayout(){
 var names=layoutState.layouts.filter(function(l){return l.valid!==false})
  .map(function(l){return l.name});
 if(!names.length)names=['classic','office-first','board','chat-focus','retro98'];
 var i=names.indexOf(layoutState.active);
 switchLayout(names[(i+1)%names.length])}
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
  if(r.etag!==layoutState.etag||r.active!==layoutState.active||(r.error||'')!==layoutState.error){
   api('layouts').then(function(full){
    renderLayout(full||r,true);
    toast('🧩 版面已更新（hot-reload）：'+layoutState.active)})}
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
 html+='<div class="ocBtns"><button onclick="closeOfficeCard();openChat('+jsa(b.id)+','+jsa(b.name)+')">💬 開對話</button>'+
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
   '<button class="secondary" onclick="openMeeting('+jsa(m.id)+')">'+(m.status==='running'?'👀 即時觀看':'▶️ 重播紀錄')+'</button></div>'}).join('')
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
function openMeeting(id){meetingId=id;document.getElementById('meetingRoom').style.display='block';
 refreshMeeting();connectMeetingES();
 clearInterval(meetingPoll);meetingPoll=setInterval(function(){
  if(document.getElementById('view-meetings').style.display!=='none')refreshMeeting()},3000)}
function refreshMeeting(){if(!meetingId)return;api('meetings/'+meetingId).then(function(r){if(!r.error)renderMeeting(r)})}
function renderMeeting(view){var m=view.meeting;if(!m)return;
 document.getElementById('meetingTitle').textContent='🗣️ '+m.topic+'（'+meetingPhaseName(m.phase)+(m.demo?' · DEMO 模擬發言':'')+'）';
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
 var items=(m.speeches||[]).map(function(sp){return {at:sp.at,sp:sp}});
 (m.interjections||[]).forEach(function(x){items.push({at:x.at,user:x.text})});
 items.sort(function(a,b){return String(a.at)<String(b.at)?-1:1});
 var lastSeq=(m.speeches||[]).length?(m.speeches[m.speeches.length-1].seq):0;
 document.getElementById('meetingSpeeches').innerHTML=items.map(function(it){
  if(it.user)return '<div class="meetSpeech"><div class="bubble me"><span class="who">🙋 你（插話）</span><div>'+esc(it.user)+'</div></div></div>';
  var sp=it.sp;var b=meetingBotMeta(view,sp.bot_id);
  return '<div class="meetSpeech'+(sp.seq===lastSeq&&m.status==='running'?' latest':'')+'">'+avatarHTML(b.emoji,b.color,44)+
   '<div class="bubble bot"><span class="who">'+esc(b.name)+'</span><span class="ph">'+meetingPhaseName(sp.phase)+(sp.demo?' · DEMO':'')+'</span>'+
   '<div>'+esc(sp.text)+'</div></div></div>'}).join('')||'<div class="hint">會議開始中…</div>';
 var box=document.getElementById('meetingSpeeches');box.scrollTop=box.scrollHeight;
 document.getElementById('meetingDecision').innerHTML=m.decision?
  '<div class="item"><b>⚖️ 決策</b><div>'+esc(m.decision)+'</div>'+
  (m.minutes_artifact_id?'<div class="hint">📦 會議紀錄已存成果庫：'+esc(m.minutes_artifact_id)+'</div>':'')+'</div>':'';
 document.getElementById('meetingActions').innerHTML=(m.action_items||[]).map(function(ai){
  var b=meetingBotMeta(view,ai.bot_id);
  return '<div class="item"><span class="'+(ai.risk==='high'?'riskHigh':'riskLow')+'">'+(ai.risk==='high'?'🔔 高風險':'✅ 低風險')+'</span> '+
   esc(ai.title)+'<div class="hint">負責 '+esc(b.name)+' · 狀態 '+esc(ai.status)+(ai.task_id?' · 任務 '+esc(ai.task_id):'')+
   (ai.risk_why?' · '+esc(ai.risk_why):'')+(ai.status==='held'?'（到「需要你」核准後才執行）':'')+'</div></div>'}).join('')
  ||'<div class="hint">決策後會列出行動項目。</div>'}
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
var catOpened=false,catBusy=false;
var catPageNames={home:'首頁',chat:'對話',team:'團隊協作',meetings:'Bot 會議',goals:'目標',inbox:'需要你',tasks:'任務',projects:'專案',triggers:'觸發器',artifacts:'成果庫',skills:'技能工坊',cost:'成本中心',settings:'設定'};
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
function spaceExport(id,withData){
 api('spaces/'+encodeURIComponent(id)+'/export',{method:'POST',body:JSON.stringify({include_data:!!withData})}).then(function(r){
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
 if(e.kind==='theme'){return '<div class="galPreview">'+(e.colors||[]).map(function(c){
   return '<div style="background:'+safeColor(c,'#eee')+'"></div>'}).join('')+'</div>'}
 var cols=e.colors||['#eee','#ddd'];
 var parts=(e.sketch&&e.sketch.length)?e.sketch:[e.emoji+' '+e.label];
 return '<div class="galPreview">'+parts.map(function(t,i){
  return '<div style="background:'+safeColor(cols[i%cols.length],'#eee')+'">'+esc(t)+'</div>'}).join('')+'</div>'}
function renderGallery(){
 var q=(document.getElementById('galSearch').value||'').toLowerCase();
 var list=galEntries.filter(function(e){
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
function modExport(name){
 api('gallery/export',{method:'POST',body:JSON.stringify({kind:'mod',name:name})}).then(function(r){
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

</script>
</body>
</html>
`
