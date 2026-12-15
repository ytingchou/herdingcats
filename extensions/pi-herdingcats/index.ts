// HerdingCats Pi extension bridge.
//
// IMPORTANT — verification status: the Pi extension API surface used here
// (default-export factory receiving an extension API with registerTool)
// MUST be verified against the installed Pi version before relying on it.
// HerdingCats was developed in an environment without Pi installed, so this
// bridge is written defensively: if the expected registration API is not
// present, it throws loudly instead of silently pretending tools exist.
//
// Design: every tool shells out to the `herdingcats` CLI with --json, so all
// state, delegation limits, dedup, and audit live in one place (the CLI /
// daemon store), never duplicated in the extension. No credentials are
// read or stored here; Pi's own provider configuration is reused.
import { execFile } from "node:child_process";

type ToolResult = { content: { type: "text"; text: string }[] };

function runHerdingCats(args: string[]): Promise<string> {
  return new Promise((resolve, reject) => {
    execFile("herdingcats", [...args, "--json"], { timeout: 120_000 }, (err, stdout, stderr) => {
      if (err) reject(new Error(`herdingcats ${args.join(" ")} failed: ${stderr || err.message}`));
      else resolve(stdout.trim());
    });
  });
}

function text(s: string): ToolResult {
  return { content: [{ type: "text", text: s }] };
}

const TOOLS: Record<string, { description: string; run: (p: any) => Promise<string> }> = {
  list_bots: {
    description: "List HerdingCats Bots available for collaboration/delegation.",
    run: () => runHerdingCats(["bot", "list"]),
  },
  get_bot_info: {
    description: "Show one Bot's role, skills, capabilities, and permissions. Params: {id}",
    run: (p) => runHerdingCats(["bot", "show", String(p.id)]),
  },
  send_message: {
    description: "Send a durable message to another Bot. Params: {from,to,body}",
    run: (p) => runHerdingCats(["message", "send", "--from", String(p.from), "--to", String(p.to), String(p.body)]),
  },
  delegate_task: {
    description: "Delegate a child task to another Bot (depth/cycle/fan-out limits enforced). Params: {from,to,task,objective}",
    run: (p) => runHerdingCats(["delegate", "--from", String(p.from), "--to", String(p.to), "--task", String(p.task), String(p.objective)]),
  },
  get_task_status: {
    description: "Show a HerdingCats task's status and result. Params: {id}",
    run: (p) => runHerdingCats(["task", "show", String(p.id)]),
  },
  request_review: {
    description: "Ask code-reviewer to review. Params: {from,task,objective}",
    run: (p) => runHerdingCats(["delegate", "--from", String(p.from), "--to", "code-reviewer", "--task", String(p.task), String(p.objective)]),
  },
  report_progress: {
    description: "Record a progress message on a task. Params: {from,to,body}",
    run: (p) => runHerdingCats(["message", "send", "--from", String(p.from), "--to", String(p.to), `[progress] ${String(p.body)}`]),
  },
  request_human: {
    description: "Escalate to the human via the needs-you inbox (approval message). Params: {from,body,task?}",
    run: (p) => runHerdingCats(["message", "send", "--from", String(p.from), "--to", "assistant", "--type", "approval", ...(p.task ? ["--task", String(p.task)] : []), String(p.body)]),
  },
  complete_task: {
    description: "Report task completion status (evidence preserved in task record). Params: {id}",
    run: (p) => runHerdingCats(["task", "show", String(p.id)]),
  },
  create_checkpoint: {
    description: "Save a checkpoint memory for handoff. Params: {title,body}",
    run: (p) => runHerdingCats(["memory", "add", "--scope", "task", "--title", String(p.title ?? "checkpoint"), String(p.body)]),
  },
  publish_artifact: {
    description: "Publish an artifact note (file path reference) as a message. Params: {from,to,path}",
    run: (p) => runHerdingCats(["message", "send", "--from", String(p.from), "--to", String(p.to), `[artifact] ${String(p.path)}`]),
  },
  mcp_list: {
    description: "List MCP tools available to a Bot (shared pool, per-Bot allowlist applied). Params: {bot} — bot is REQUIRED; omitting it is never treated as a human caller.",
    run: (p) => {
      if (!p.bot) throw new Error("mcp_list requires {bot}: the calling Bot identity is mandatory");
      return runHerdingCats(["mcp", "tools", "--bot", String(p.bot)]);
    },
  },
  mcp_call: {
    description: "Call an MCP tool. Params: {bot,server,tool,args?,approved_id?} — bot is REQUIRED; omitting it is never treated as a human caller. Destructive/unknown tools need human approval unless the Bot is autonomous: on needs_approval, ask the user to approve in the needs-you inbox, then retry with the SAME args and approved_id (approval is args-bound, single-use, expiring).",
    run: (p) => {
      if (!p.bot) throw new Error("mcp_call requires {bot}: the calling Bot identity is mandatory");
      return runHerdingCats(["mcp", "call", String(p.server), String(p.tool),
        "--bot", String(p.bot),
        "--args-json", JSON.stringify(p.args ?? {}),
        ...(p.approved_id ? ["--approved", String(p.approved_id)] : [])]);
    },
  },
  create_space: {
    description: "Create a Bot Space (persistent interactive mini-app in the sidebar) from one sentence. Params: {bot,prompt}",
    run: (p) => runHerdingCats(["space", "create", String(p.prompt), "--bot", String(p.bot ?? "")]),
  },
  read_space: {
    description: "Read a Bot Space manifest + its data tables. Params: {id}",
    run: (p) => runHerdingCats(["space", "data", String(p.id)]),
  },
  update_space_data: {
    description: "Replace one data table in a Bot Space (old version kept for restore). Params: {id,table,rows,bot?}",
    run: (p) => runHerdingCats(["space", "update-data", String(p.id), "--table", String(p.table),
      "--rows-json", JSON.stringify(p.rows ?? []), "--bot", String(p.bot ?? "")]),
  },
  read_artifact: {
    description: "List recent messages/artifacts. (message log is the artifact index.)",
    run: () => runHerdingCats(["message", "list"]),
  },
};

export default function herdingcatsExtension(pi: any): void {
  const register =
    pi?.registerTool?.bind(pi) ?? pi?.tools?.register?.bind(pi?.tools);
  if (typeof register !== "function") {
    throw new Error(
      "herdingcats extension: Pi extension API not recognized (no registerTool). " +
        "Verify against your installed Pi version; see docs/pi-integration.md. " +
        "Tools were NOT registered."
    );
  }
  for (const [name, tool] of Object.entries(TOOLS)) {
    register({
      name,
      description: tool.description,
      // Permissive schema: HerdingCats CLI validates arguments and errors clearly.
      parameters: { type: "object", additionalProperties: true },
      async execute(_id: string, params: any): Promise<ToolResult> {
        return text(await tool.run(params ?? {}));
      },
    });
  }
}
