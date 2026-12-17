// HerdingCats chat experience, rebuilt on assistant-ui primitives
// (MIT, github.com/assistant-ui/assistant-ui): Thread / Message /
// Composer / ThreadList / ActionBar with a custom ExternalStore
// runtime adapter over the existing HerdingCats APIs:
//   GET  /api/conversations?bot=        thread list (persisted)
//   GET  /api/conversations/<id>        messages + running job
//   POST /api/jobs                      send (async job)
//   GET  /api/jobs/<id>/events          SSE streaming text/tool/status
//   POST /api/jobs/<id>/action          cancel / regenerate / steer
//   POST /api/upload                    attachments
//   GET  /api/inbox, POST /api/inbox/<id>/approve|reject  approvals
// The bundle is prebuilt and go:embed-ed; no npm/CDN at install time.
import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  AssistantRuntimeProvider,
  useExternalStoreRuntime,
  ThreadPrimitive,
  MessagePrimitive,
  ComposerPrimitive,
  ThreadListPrimitive,
  ThreadListItemPrimitive,
  AttachmentPrimitive,
  ActionBarPrimitive,
} from "@assistant-ui/react";

const token = new URLSearchParams(location.search).get("token") || "";
const BOTS = [
  { id: "assistant", name: "通用助理", emoji: "💬" },
  { id: "weekly-reporter", name: "週報 Bot", emoji: "📊" },
  { id: "cat-helper", name: "貓咪小幫手", emoji: "🐱" },
];
const api = async (path, opts = {}) => {
  const r = await fetch(path, {
    ...opts,
    headers: { "Content-Type": "application/json", "X-HC-Token": token, ...(opts.headers || {}) },
  });
  const data = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(data.error || `HTTP ${r.status}`);
  return data;
};
const esc = (s) =>
  String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

// Minimal safe markdown: code fences, inline code, bold, headings,
// lists, links (http/https only). Everything else is escaped text.
function md(src) {
  const blocks = String(src || "").split(/```(\w*)\n?/);
  let html = "";
  for (let i = 0; i < blocks.length; i++) {
    if (i % 3 === 2) {
      html += `<pre class="hc-code"><code>${esc(blocks[i])}</code></pre>`;
      continue;
    }
    if (i % 3 === 1) continue;
    html += esc(blocks[i])
      .replace(/^### (.*)$/gm, "<h4>$1</h4>")
      .replace(/^## (.*)$/gm, "<h3>$1</h3>")
      .replace(/^# (.*)$/gm, "<h2>$1</h2>")
      .replace(/\*\*([^*]+)\*\*/g, "<b>$1</b>")
      .replace(/`([^`]+)`/g, "<code>$1</code>")
      .replace(/\[([^\]]+)\]\((https?:[^)\s]+)\)/g, '<a href="$2" target="_blank" rel="noreferrer">$1</a>')
      .replace(/^- (.*)$/gm, "• $1")
      .replace(/\n/g, "<br>");
  }
  return html;
}

function TextPart({ text }) {
  return <div className="hc-md" dangerouslySetInnerHTML={{ __html: md(text) }} />;
}

// --- Chainlit-style Steps timeline -------------------------------------
// All tool calls in one assistant message collapse into a single nested
// timeline: summary header, per-step icon/name/status/duration, and
// expandable input/output. Running steps show a spinner; once every
// step finishes the timeline auto-collapses to the summary line
// (click to re-open). Data comes from job SSE tool events live, and
// from persisted job events (conversation API `steps`) after refresh.
function stepIcon(name) {
  const t = String(name || "").toLowerCase();
  if (/read|cat|view|open/.test(t)) return "📖";
  if (/edit|write|patch|create/.test(t)) return "✏️";
  if (/bash|shell|exec|command|run/.test(t)) return "⚙️";
  if (/grep|search|find|glob/.test(t)) return "🔍";
  if (/test/.test(t)) return "🧪";
  if (/web|fetch|http/.test(t)) return "🌐";
  return "🛠️";
}
function fmtDur(ms) {
  if (ms == null || isNaN(ms)) return "";
  if (ms < 1000) return Math.round(ms) + "ms";
  return (ms / 1000).toFixed(ms < 10000 ? 1 : 0) + "s";
}
// Fold one tool event (SSE or persisted) into the steps array.
function applyToolEvent(steps, e) {
  const at = e.at ? Date.parse(e.at) : Date.now();
  const name = e.tool || e.name || "tool";
  const key = e.tool_id || "";
  const next = steps.map((s) => ({ ...s }));
  const findRunning = () => {
    for (let i = next.length - 1; i >= 0; i--) {
      const s = next[i];
      if (s.status !== "running") continue;
      if (key && s.key === key) return i;
      if (!key && s.name === name) return i;
    }
    return -1;
  };
  if (e.phase === "end" || e.phase === "update") {
    const i = findRunning();
    if (i >= 0) {
      if (e.input) next[i].input = e.input;
      if (e.output) next[i].output = e.output;
      if (e.label) next[i].label = e.label;
      if (e.phase === "end") {
        next[i].status = e.is_error ? "error" : "done";
        next[i].endedAt = at;
      }
      return next;
    }
    if (e.phase === "update") return next;
    // end without a seen start (reconnect): show it as a finished step
    next.push({
      key: key || name + at, name, label: e.label || "", status: e.is_error ? "error" : "done",
      startedAt: null, endedAt: at, input: e.input || "", output: e.output || "",
    });
    return next;
  }
  next.push({
    key: key || name + at + next.length, name, label: e.label || "", status: "running",
    startedAt: at, endedAt: null, input: e.input || "", output: e.output || "",
  });
  return next;
}
function stepsFromEvents(events) {
  return (events || []).reduce(applyToolEvent, []);
}

function StepRow({ step, now }) {
  const [open, setOpen] = useState(false);
  const dur = step.startedAt
    ? fmtDur((step.endedAt || now) - step.startedAt)
    : "";
  const hasDetail = step.input || step.output;
  return (
    <div className={"hc-step " + step.status}>
      <button type="button" className="hc-step-head" disabled={!hasDetail}
        onClick={() => setOpen(!open)} aria-expanded={open}>
        <span className="hc-step-dot">
          {step.status === "running" ? <span className="hc-spinner" /> :
            step.status === "error" ? "❌" : "✓"}
        </span>
        <span className="hc-step-icon">{stepIcon(step.name)}</span>
        <span className="hc-step-name">{step.name}</span>
        {step.label && <span className="hc-step-label">{step.label.replace(/^[^\w\u4e00-\u9fff]+/, "").replace(/…$/, "")}</span>}
        <span className="hc-step-meta">
          {step.status === "running" ? "執行中" : step.status === "error" ? "失敗" : "完成"}
          {dur && " · " + dur}
          {hasDetail && (open ? " ▾" : " ▸")}
        </span>
      </button>
      {open && hasDetail && (
        <div className="hc-step-detail">
          {step.input && (<><div className="hc-step-io">輸入</div><pre>{step.input}</pre></>)}
          {step.output && (<><div className="hc-step-io">輸出</div><pre>{step.output}</pre></>)}
        </div>
      )}
    </div>
  );
}

function StepsTimeline({ steps }) {
  // Result-first (like Muse): process stays in the background.
  // Default is ONE quiet line; details only when the user asks.
  const allDone = steps.every((s) => s.status !== "running");
  const [open, setOpen] = useState(false);
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    if (allDone) return;
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(t);
  }, [allDone]);
  const errors = steps.filter((s) => s.status === "error").length;
  const total = steps.reduce((acc, s) =>
    s.startedAt ? acc + ((s.endedAt || now) - s.startedAt) : acc, 0);
  const running = [...steps].reverse().find((s) => s.status === "running");
  const plain = running
    ? (running.label || "").replace(/^[^\w\u4e00-\u9fff]+/, "") || "正在工作…"
    : "";
  const summary = allDone
    ? `已完成 ${steps.length} 個步驟${total ? " · " + fmtDur(total) : ""}${errors ? ` · ${errors} 個失敗` : ""}`
    : plain;
  return (
    <div className="hc-steps">
      <button type="button" className="hc-steps-head" aria-expanded={open}
        title="點開看過程細節" onClick={() => setOpen(!open)}>
        {!allDone && <span className="hc-spinner" />}
        <span>{summary}</span>
        <span className="hc-steps-chev">{open ? "▾" : "▸"}</span>
      </button>
      {open && (
        <div className="hc-steps-list">
          {steps.map((s, i) => <StepRow key={s.key + i} step={s} now={now} />)}
        </div>
      )}
    </div>
  );
}

// Tool-call part renderer: the grouped Steps timeline, with a plain
// fallback card for any unexpected tool part.
function ToolCard({ toolName, argsText, result, isError }) {
  const [open, setOpen] = useState(false);
  if (toolName === "__hc_steps") {
    let steps = [];
    try { steps = JSON.parse(argsText || "[]"); } catch { steps = []; }
    if (steps.length) return <StepsTimeline steps={steps} />;
    return null;
  }
  return (
    <div className={"hc-tool" + (isError ? " err" : "")}>
      <button type="button" onClick={() => setOpen(!open)}>
        🔧 {toolName} {result ? (isError ? "❌" : "✅") : "⏳"}
      </button>
      {open && <pre>{argsText || ""}{result ? "\n" + String(result) : ""}</pre>}
    </div>
  );
}

function UserMessage() {
  return (
    <MessagePrimitive.Root className="hc-msg user">
      <div className="hc-bubble">
        <MessagePrimitive.Parts components={{ Text: TextPart }} />
      </div>
      <ActionBarPrimitive.Root className="hc-actions">
        <ActionBarPrimitive.Copy>複製</ActionBarPrimitive.Copy>
        <ActionBarPrimitive.Edit>編輯</ActionBarPrimitive.Edit>
      </ActionBarPrimitive.Root>
    </MessagePrimitive.Root>
  );
}
function AssistantMessage() {
  return (
    <MessagePrimitive.Root className="hc-msg bot">
      <div className="hc-bubble">
        <MessagePrimitive.Parts
          components={{ Text: TextPart, tools: { Fallback: ToolCard } }}
        />
        <MessagePrimitive.Error>
          <div className="hc-error">這則回覆失敗了，可以按重新產生再試一次。</div>
        </MessagePrimitive.Error>
      </div>
      <ActionBarPrimitive.Root className="hc-actions">
        <ActionBarPrimitive.Copy>複製</ActionBarPrimitive.Copy>
        <ActionBarPrimitive.Reload>重新產生</ActionBarPrimitive.Reload>
      </ActionBarPrimitive.Root>
    </MessagePrimitive.Root>
  );
}

// The one prominent interruption: only blocking decisions / approvals
// / missing information surface here, with one-tap actions. Everything
// else (process, informational notices) stays out of the way.
function NeedsHelp({ card, onAct }) {
  const [answer, setAnswer] = useState("");
  const isQuestion = card.kind === "question" || card.status === "question";
  return (
    <section className="hc-needshelp" aria-label="需要你幫忙">
      <div className="hc-needshelp-title">🙋 需要你幫忙</div>
      <div className="hc-needshelp-what">{card.title || "Bot 需要你做決定才能繼續"}</div>
      {card.body && <div className="hc-needshelp-body">{card.body}</div>}
      {isQuestion ? (
        <div className="hc-needshelp-actions">
          <input value={answer} onChange={(e) => setAnswer(e.target.value)}
            placeholder="補上資料或選一個方案…" aria-label="你的回答"
            onKeyDown={(e) => { if (e.key === "Enter" && answer.trim()) onAct(card.id, "answer", answer.trim()); }} />
          <button className="hc-needshelp-primary" disabled={!answer.trim()}
            onClick={() => onAct(card.id, "answer", answer.trim())}>送出，繼續工作</button>
        </div>
      ) : (
        <div className="hc-needshelp-actions">
          <button className="hc-needshelp-primary" onClick={() => onAct(card.id, "approve")}>核准，繼續工作</button>
          <button onClick={() => onAct(card.id, "reject")}>拒絕</button>
          <button className="hc-needshelp-quiet" onClick={() => onAct(card.id, "approve-always")}>以後同類都核准</button>
        </div>
      )}
    </section>
  );
}

function App() {
  const [bot, setBot] = useState("assistant");
  const [threads, setThreads] = useState([]);
  const [threadId, setThreadId] = useState(null);
  const [messages, setMessages] = useState([]);
  const [running, setRunning] = useState(false);
  const [approvals, setApprovals] = useState([]);
  const [notice, setNotice] = useState("");
  const jobRef = useRef(null);
  const esRef = useRef(null);
  const attachPaths = useRef(new Map());

  const loadThreads = useCallback(async (b) => {
    const list = await api(`/api/conversations?bot=${encodeURIComponent(b)}`);
    setThreads(list);
    return list;
  }, []);

  const loadThread = useCallback(async (id) => {
    const data = await api(`/api/conversations/${id}?limit=100`);
    setThreadId(id);
    setMessages(
      (data.messages || []).map((m) => ({
        id: m.id,
        role: m.role === "user" ? "user" : "assistant",
        body: m.body || "",
        jobId: m.job_id,
        status: m.status,
        steps: stepsFromEvents(m.steps),
      }))
    );
    if (data.running_job) attachJob(data.running_job.id, true);
  }, []);

  useEffect(() => {
    loadThreads(bot).then((list) => {
      if (list.length) loadThread(list[0].id);
      else { setThreadId(null); setMessages([]); }
    }).catch((e) => setNotice(e.message));
    const loadApprovals = () => api("/api/inbox").then((cards) =>
      setApprovals((cards || []).filter((c) => !c.severity || c.severity === "blocking"))
    ).catch(() => {});
    loadApprovals();
    const poll = setInterval(loadApprovals, 15000);
    return () => clearInterval(poll);
  }, [bot]);

  const attachJob = useCallback((jobId, reconnect = false) => {
    jobRef.current = jobId;
    setRunning(true);
    const es = new EventSource(`/api/jobs/${jobId}/events?token=${encodeURIComponent(token)}`);
    esRef.current = es;
    const upsert = (fn) =>
      setMessages((prev) => {
        const idx = prev.findIndex((m) => m.jobId === jobId && m.role === "assistant");
        if (idx < 0) return [...prev, fn({ id: "job-" + jobId, role: "assistant", body: "", jobId, steps: [], status: "running" })];
        const next = [...prev];
        next[idx] = fn({ ...next[idx], steps: [...(next[idx].steps || [])] });
        return next;
      });
    es.onmessage = (ev) => {
      let e;
      try { e = JSON.parse(ev.data); } catch { return; }
      if (e.type === "text") upsert((m) => ({ ...m, body: m.body + (e.text || "") }));
      else if (e.type === "tool")
        upsert((m) => ({ ...m, steps: applyToolEvent(m.steps || [], e) }));
      else if (e.type === "status" || e.type === "notice") {
        /* process chatter stays out of the result bubble */
      }
      else if (e.type === "done" || e.type === "error") {
        es.close();
        setRunning(false);
        jobRef.current = null;
        if (threadId) loadThread(threadId).catch(() => {});
        loadThreads(bot).catch(() => {});
      }
    };
    es.onerror = () => { /* EventSource auto-reconnects with Last-Event-ID */ };
  }, [bot, threadId, loadThread, loadThreads]);

  const send = useCallback(async (text, attachments) => {
    const paths = (attachments || []).map((a) => attachPaths.current.get(a.id)).filter(Boolean);
    setMessages((p) => [...p, { id: "u-" + Date.now(), role: "user", body: text, steps: [] }]);
    const data = await api("/api/jobs", {
      method: "POST",
      body: JSON.stringify({ text, bot, conversation_id: threadId || "", attachments: paths }),
    });
    attachJob(data.job.id);
  }, [bot, threadId, attachJob]);

  const runtime = useExternalStoreRuntime({
    messages,
    isRunning: running,
    convertMessage: (m) => ({
      id: m.id,
      role: m.role,
      content: [
        ...((m.role === "assistant" && (m.steps || []).length) ? [{
          type: "tool-call", toolCallId: "steps-" + m.id, toolName: "__hc_steps",
          argsText: JSON.stringify(m.steps),
          result: m.steps.every((s) => s.status !== "running") ? "done" : undefined,
        }] : []),
        { type: "text", text: m.body || (m.status === "running" ? "思考中…" : "") },
      ],
      status: m.status === "error" ? { type: "incomplete", reason: "error" } : undefined,
    }),
    onNew: async (msg) => {
      const text = msg.content.filter((p) => p.type === "text").map((p) => p.text).join("\n");
      await send(text, msg.attachments);
    },
    onEdit: async (msg) => {
      const text = msg.content.filter((p) => p.type === "text").map((p) => p.text).join("\n");
      await send(text, []);
    },
    onReload: async () => {
      const lastUser = [...messages].reverse().find((m) => m.role === "user");
      if (lastUser) await send(lastUser.body, []);
    },
    onCancel: async () => {
      if (jobRef.current) {
        await api(`/api/jobs/${jobRef.current}/action`, {
          method: "POST", body: JSON.stringify({ action: "cancel" }),
        }).catch(() => {});
      }
      esRef.current?.close();
      setRunning(false);
    },
    adapters: {
      attachments: {
        accept: "*",
        add: async ({ file }) => ({
          id: "att-" + Date.now() + "-" + file.name, type: "file",
          name: file.name, contentType: file.type, file,
          status: { type: "requires-action", reason: "composer-send" },
        }),
        remove: async () => {},
        send: async (att) => {
          const form = new FormData();
          form.append("file", att.file);
          const r = await fetch("/api/upload", {
            method: "POST", headers: { "X-HC-Token": token }, body: form,
          });
          const data = await r.json();
          if (!r.ok) throw new Error(data.error || "上傳失敗");
          attachPaths.current.set(att.id, data.path || data.attachment?.path || "");
          return { ...att, status: { type: "complete" },
            content: [{ type: "text", text: `[附件 ${att.name}]` }] };
        },
      },
      threadList: {
        threadId: threadId || undefined,
        threads: threads.map((t) => ({ status: "regular", id: t.id, title: t.title })),
        onSwitchToNewThread: async () => {
          const data = await api("/api/conversations", {
            method: "POST", body: JSON.stringify({ bot }),
          });
          await loadThreads(bot);
          await loadThread(data.conversation.id);
        },
        onSwitchToThread: async (id) => loadThread(id),
        onArchive: async (id) => {
          await api(`/api/conversations/${id}/archive`, {
            method: "POST", body: JSON.stringify({ archived: true }),
          });
          await loadThreads(bot);
        },
      },
    },
  });

  const actApproval = async (id, act, answer) => {
    await api(`/api/inbox/${id}/${act}`, {
      method: "POST", body: JSON.stringify(answer ? { answer } : {}),
    }).catch((e) => setNotice(e.message));
    setApprovals((p) => p.filter((c) => c.id !== id));
  };

  return (
    <AssistantRuntimeProvider runtime={runtime}>
      <div className="hc-shell">
        <aside className="hc-side">
          <div className="hc-logo">🐱 HerdingCats</div>
          {BOTS.map((b) => (
            <button key={b.id} className={"hc-bot" + (bot === b.id ? " on" : "")}
              onClick={() => setBot(b.id)}>{b.emoji} {b.name}</button>
          ))}
          <ThreadListPrimitive.Root className="hc-threads">
            <ThreadListPrimitive.New className="hc-new">＋ 新對話</ThreadListPrimitive.New>
            <ThreadListPrimitive.Items
              components={{
                ThreadListItem: () => (
                  <ThreadListItemPrimitive.Root className="hc-thread">
                    <ThreadListItemPrimitive.Trigger className="hc-thread-main">
                      <ThreadListItemPrimitive.Title />
                    </ThreadListItemPrimitive.Trigger>
                    <ThreadListItemPrimitive.Archive className="hc-thread-arch">封存</ThreadListItemPrimitive.Archive>
                  </ThreadListItemPrimitive.Root>
                ),
              }}
            />
          </ThreadListPrimitive.Root>
          <nav className="hc-nav">
            <a href={`/?ui=old&token=${token}`}>📊 週報</a>
            <a href={`/?ui=old&token=${token}`}>📦 成果</a>
            <a href={`/?ui=old&token=${token}`}>🪟 空間</a>
            <a href={`/?ui=old&token=${token}`}>🔔 需要你</a>
            <a href={`/?ui=old&token=${token}`}>⚙️ 設定</a>
            <a href={`/?ui=old&token=${token}`}>↩ 舊版介面</a>
          </nav>
        </aside>
        <main className="hc-main">
          {notice && <div className="hc-notice">{notice}</div>}
          {approvals.map((c) => (
            <NeedsHelp key={c.id} card={c} onAct={actApproval} />
          ))}
          <ThreadPrimitive.Root className="hc-thread-root">
            <ThreadPrimitive.Viewport className="hc-viewport">
              <ThreadPrimitive.Empty>
                <div className="hc-empty">
                  <h2>{BOTS.find((b) => b.id === bot)?.emoji} {BOTS.find((b) => b.id === bot)?.name}</h2>
                  <p>直接打字跟 Bot 說話就好，它會把工作做完。</p>
                </div>
              </ThreadPrimitive.Empty>
              <ThreadPrimitive.Messages components={{ UserMessage, AssistantMessage }} />
              <ThreadPrimitive.If empty={false}><ThreadPrimitive.ScrollToBottom className="hc-scrollbtn">↓ 回到底部</ThreadPrimitive.ScrollToBottom></ThreadPrimitive.If>
            </ThreadPrimitive.Viewport>
            <ComposerPrimitive.Root className="hc-composer">
              <ComposerPrimitive.Attachments
                components={{ Attachment: () => (
                  <AttachmentPrimitive.Root className="hc-att">
                    <AttachmentPrimitive.Name />
                    <AttachmentPrimitive.Remove>✕</AttachmentPrimitive.Remove>
                  </AttachmentPrimitive.Root>
                ) }}
              />
              <ComposerPrimitive.Input
                className="hc-input" rows={2}
                placeholder="跟 Bot 說話…（Enter 送出，Shift+Enter 換行）"
                submitMode="enter"
              />
              <div className="hc-composer-bar">
                <ComposerPrimitive.AddAttachment className="hc-iconbtn">📎</ComposerPrimitive.AddAttachment>
                <ComposerPrimitive.Dictate className="hc-iconbtn">🎤</ComposerPrimitive.Dictate>
                <ThreadPrimitive.If running={false}>
                  <ComposerPrimitive.Send className="hc-send">送出</ComposerPrimitive.Send>
                </ThreadPrimitive.If>
                <ThreadPrimitive.If running>
                  <ComposerPrimitive.Cancel className="hc-send stop">停止</ComposerPrimitive.Cancel>
                </ThreadPrimitive.If>
              </div>
            </ComposerPrimitive.Root>
          </ThreadPrimitive.Root>
        </main>
      </div>
    </AssistantRuntimeProvider>
  );
}

const el = document.getElementById("root");
try {
  createRoot(el).render(<App />);
} catch (e) {
  el.innerHTML = '<div style="padding:24px">新版對話介面載入失敗，<a href="/?ui=old&token=' +
    encodeURIComponent(token) + '">改用舊版介面</a></div>';
}
