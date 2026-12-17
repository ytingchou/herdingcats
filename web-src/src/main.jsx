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

// Generative-UI tool card: one card per tool event from the job SSE.
function ToolCard({ toolName, argsText, result, isError }) {
  const [open, setOpen] = useState(false);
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
        tools: [],
      }))
    );
    if (data.running_job) attachJob(data.running_job.id, true);
  }, []);

  useEffect(() => {
    loadThreads(bot).then((list) => {
      if (list.length) loadThread(list[0].id);
      else { setThreadId(null); setMessages([]); }
    }).catch((e) => setNotice(e.message));
    api("/api/inbox").then((cards) =>
      setApprovals((cards || []).filter((c) => c.severity === "blocking" || c.kind === "approval"))
    ).catch(() => {});
  }, [bot]);

  const attachJob = useCallback((jobId, reconnect = false) => {
    jobRef.current = jobId;
    setRunning(true);
    const es = new EventSource(`/api/jobs/${jobId}/events?token=${encodeURIComponent(token)}`);
    esRef.current = es;
    const upsert = (fn) =>
      setMessages((prev) => {
        const idx = prev.findIndex((m) => m.jobId === jobId && m.role === "assistant");
        if (idx < 0) return [...prev, fn({ id: "job-" + jobId, role: "assistant", body: "", jobId, tools: [], status: "running" })];
        const next = [...prev];
        next[idx] = fn({ ...next[idx], tools: [...(next[idx].tools || [])] });
        return next;
      });
    es.onmessage = (ev) => {
      let e;
      try { e = JSON.parse(ev.data); } catch { return; }
      if (e.type === "text") upsert((m) => ({ ...m, body: m.body + (e.text || "") }));
      else if (e.type === "tool")
        upsert((m) => {
          const tools = m.tools.filter((t) => t.id !== e.tool + e.phase);
          tools.push({ id: e.tool + e.phase, name: e.label || e.tool, phase: e.phase, result: e.phase === "end" ? "完成" : "" });
          return { ...m, tools };
        });
      else if (e.type === "status" || e.type === "notice")
        upsert((m) => ({ ...m, body: m.body || e.label || "思考中…" }));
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
    setMessages((p) => [...p, { id: "u-" + Date.now(), role: "user", body: text, tools: [] }]);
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
        ...(m.tools || []).map((t) => ({
          type: "tool-call", toolCallId: t.id, toolName: t.name,
          argsText: "", result: t.result || undefined,
        })),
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

  const actApproval = async (id, act) => {
    await api(`/api/inbox/${id}/${act}`, { method: "POST", body: "{}" }).catch((e) => setNotice(e.message));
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
            <div key={c.id} className="hc-approval">
              <span>⚠️ {c.title || c.summary || "需要你核准"}</span>
              <button onClick={() => actApproval(c.id, "approve")}>核准</button>
              <button onClick={() => actApproval(c.id, "reject")}>拒絕</button>
            </div>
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
