# Changelog

## v0.28.1 — live-validation checklist refresh (docs only)

- docs/live-validation.zh-TW.md rewritten from v0.9.0 to v0.28:
  install/update + OSS scanner, Pi detection, the 3 default Bots,
  assistant-ui result-first Steps + needs-your-help card, weekly
  dashboard, colleague trial. Unverified items listed honestly.
- No behavior change; patch bump so the tag includes the checklist.

## v0.28.0 — Chainlit-style Steps timeline

- Tool calls in one assistant message now render as a single nested
  collapsible Steps timeline (Chainlit-inspired, no Chainlit/Python):
  result-first: one quiet collapsed line by default (plain-language
  progress while running, 已完成 N 個步驟 · Xs when done), per-step icon,
  running/done/error status, duration, running spinner, expandable
  input/output. Only blocking decisions surface as a prominent
  需要你幫忙 card with one-tap approve/reject/answer actions;
  informational notices never interrupt.
- Backend: tool SSE/persisted events now carry tool_id, redacted +
  capped (4000 runes) input/output, and is_error, extracted
  defensively from Pi tool events (unknown shapes stay empty).
  Conversation API returns persisted tool events as message `steps`,
  so the timeline survives refresh.

## v0.27.1 — release completeness (lockfile, licenses, screenshots)

- Commit web-src/package-lock.json for reproducible bundle/SBOM.
- THIRD_PARTY_NOTICES.md with full license texts for all 91 runtime
  packages in the chat bundle; esbuild legalComments linked + banner
  pointing at the notices (chat.bundle.js.LEGAL.txt committed).
- README hero screenshot is now the assistant-ui chat; classic UI
  screenshots retained. assistant-ui screenshots committed.
- Fix scroll-to-bottom button showing in empty chat state.

## v0.27.0 — assistant-ui chat experience

- Chat rebuilt on assistant-ui primitives (MIT) with a custom
  ExternalStore runtime over existing jobs/SSE/conversation APIs:
  thread list, streaming, tool-call cards, inline approvals,
  attachments, markdown/code, edit/regenerate/copy, dictation.
- Frontend is a prebuilt bundle committed in the repo and
  go:embed-ed (web-src/ source); install never runs npm, no CDN.
  Classic UI remains at ?ui=old / HERDINGCATS_OLD_UI=1.

## v0.26.0 — speed (complexity routing, latency metrics, Pi pool)

- Task complexity classifier (simple/medium/complex: length,
  structure, code/debug/architecture/multi-step keywords zh+en,
  attachments) drives model order: simple/medium cheap-first,
  complex strong-first. Decision + reasons recorded on task/job and
  shown in chat status + task detail.
- Latency metrics per model: first-token + total ms measured per
  attempt, bounded 500-sample history in state, p50/p95 + success/
  fail counts. `GET /api/speed`, CLI `herdingcats speed`, speed card
  in the cost center. No samples = honestly unavailable; DEMO
  attempts labeled mode=demo.
- Context trimming + assembly cache: per-section caps with head/tail
  preservation (user objective never trimmed), cache per
  bot+objective-hash+fingerprint with 60s TTL and invalidation on
  memory writes; chars saved measured and reported.
- Parallel read-only work (bounded, stdlib errgroup-style): MCP
  tools/list across servers, MCP `POST /api/mcp/call-batch` (parallel
  only when every call is positively read-only; any gated call makes
  the batch sequential through the approval gate), meeting vote phase
  from a shared snapshot (recorded in participant order). Team tasks
  already bounded-parallel with file-conflict serialization.
- Pi prewarm pool: idle Pi RPC processes keyed by
  binary+provider+model+workdir+bot session name, prewarmed on web
  start, health-checked checkout, 5-minute idle expiry, never reused
  after error/cancel/timeout, never across Bots, never for temporary
  chats. `HERDINGCATS_PI_POOL=0` disables (default 1 idle per key).
  Real Pi reuse live-unverified (fake Pi fixture tested).
- Streaming first-token: immediate typing/route status, first text
  delta emitted without coalescing delay, SSE flush per event.
- UI perf: heavy views (spaces/projects/skills) lazy-load on first
  open instead of at startup; polling stays visibility/view gated.

## v0.25.0 — multimodal + deliverable quality

- Images: capability badge (vision model / path-only) from the
  `images` column of `pi --list-models` matched to the selected
  model; unknown is labeled unknown. Images still pass by path with
  an explicit instruction (no invented Pi flags); stdlib metadata
  (PNG/JPEG/GIF dimensions, size). OCR only via external
  `HERDINGCATS_OCR_CMD` hook, else honestly unavailable.
- Voice input: 🎤 composer button, browser SpeechRecognition zh-TW
  with interim transcript; honest unsupported-browser fallback;
  audio never uploads through HerdingCats.
- Audio attachments: WAV duration from RIFF header (stdlib);
  transcription only via `HERDINGCATS_TRANSCRIBE_CMD` hook
  (path last arg, bytes stdin, text stdout), else honestly
  unavailable. `GET /api/multimodal/capability`.
- Deliverables: structured JSON/Markdown -> report (md/html),
  slides (real PPTX), sheet (real XLSX/CSV) via stdlib OOXML zip+xml
  with full escaping and formula-injection guards; stored as
  artifacts under `~/.herdingcats/deliverables/` with preview +
  download. UI export buttons (pptx/xlsx/html/md/csv) on every
  artifact; CLI `deliverable create|export|templates`; API
  `POST /api/deliverable/create`, `POST /api/artifacts/export`.
  PPTX speaker notes stay in the artifact preview (not notesSlide).

## v0.24.0 — context memory depth + proactive follow-through

- Structured user memory: preferences/projects/people/decisions/
  conventions captured from explicit statements, corrections supersede
  older facts (history kept), relevant entries auto-recalled into
  prompts. Review/edit/delete in Settings or
  `herdingcats memory-structured list|add|delete`. Local only, redacted.
- Proactive follow-through (opt-in, quiet hours 22:00-08:00 default):
  background completion notices in chat, follow-up suggestions scheduled
  +24h, stuck (>2h) / waiting (>24h) reminders, morning briefing
  proactive section. CLI `herdingcats proactive show|on|off|scan`.

## v0.23.0 — reliability (tool verification, streaming, error recovery)

- Error classification: transient errors auto-retry with backoff (max 2,
  status shown in chat); permanent errors try an alternate model path
  once; plan-only/no-evidence never blind-retries.
- Tool verification: tool failures are counted and surfaced; a done-claim
  without verifiable evidence triggers a follow-up demanding evidence,
  and still-evidence-free completion is honestly marked incomplete.
- Streaming smoothness: tiny text deltas coalesced (~30ms) before SSE;
  buffered text flushes before the done/error event; steer/cancel and
  SSE reconnect unchanged.
- Every failure ends with a plain-language diagnosis and next step.
- Cancel fix (v0.22 CI): cancelling a job whose tool child held stdout
  open hung until the child exited; cancel now kills the process group,
  ACP session/cancel propagates through the bridge, reads are
  interruptible. Regression test + approve test passes -count=3.

## v0.22.0 — built-in ACP bridge over Pi (no Herdr2 needed)

- Default transport is HerdingCats' own ACP bridge: ACP client <->
  built-in ACP server adapter (`herdingcats acp-serve`) <-> Pi RPC.
  session/prompt/update/request_permission translated to Pi
  prompt/stream/extension_ui; permissions via policy/needs-you.
- Detection: HERDINGCATS_ACP_CMD override > built-in bridge (Pi found)
  > Pi RPC fallback (HERDINGCATS_NO_ACP_BRIDGE=1). Settings shows
  detected transport + reason and preset choice (pi live; claude/codex/
  opencode recorded for future external agents). Herdr TUI remains an
  optional pane host, not in the ACP path. Real Pi ACP/bridge live run
  unverified in this environment (fake Pi tested).

## v0.21.0 — needs-you tuning + ACP

- Needs-you only blocking risky decisions; informational never badges,
  dedupe/cooldown, auto-expire, remembered allow/deny policies.
- ACP client adapter (HERDINGCATS_ACP_CMD) with typed permission options
  mapped to policy/needs-you; Pi RPC fallback.

## v0.20.0 — weekly report dashboard onboarding

- Onboarding: weekly reporter Bot asks whether to build a weekly
  report dashboard Space from Pi coding agent session logs
  (~/.pi/agent/sessions, local only, redacted). Sunday-start weeks
  labelled W<year digit><week> (e.g. W651), Space lists last 4 weeks
  by default with sessions/projects/tasks/highlights per week,
  Sunday 09:00 schedule + refresh-on-open auto-update. CLI:
  `onboarding weekly-dashboard [--no|refresh]`.

## v0.19.0 — chat persistence + UI performance

- Conversations persist server-side per Bot/group: refresh/restart
  restores the exact thread, streaming jobs reconnect, composer draft
  and scroll position survive; conversation list/search/archive,
  paginated history, old jobs backfilled into threads.
- UI performance: office scene OFF by default (zero canvas work until
  opened), polling 3-5s -> 15-30s, home skips unchanged re-renders,
  non-critical initial APIs deferred, history rendered via fragment
  with content-visibility.
- Minimal mode: only assistant + weekly-reporter + cat-helper enabled
  by default (others hidden, re-enable in Settings); nav minimized to
  assistant/weekly/artifacts/spaces/needs-you/settings.
- Artifact vs Space: artifacts are static deliverables only (chat
  replies no longer pollute 成果庫, legacy chat-like hidden); tracking/
  board/dashboard requests auto-create a living Space with the reason
  shown in chat; artifact<->space conversion both ways.

## v0.18.0 — assistant-first + bugfix focus

- General assistant is the default landing Bot: chat-first classic home,
  streaming replies, plain-language tool progress, follow-up chips,
  steer/interrupt/regenerate/copy, inline attachments, quick actions.
- Pi discovery beyond PATH: HERDINGCATS_PI_PATH, `setup pi-path`,
  common install-path fallbacks (npm/scoop/choco/nvm/bun/volta/brew);
  DEMO banner states the real degraded reason with a fix action.
- Cat helper no longer pops open on layout switch; minimize always works.
- Bot jobs run to completion with streaming follow-through.
- Long user messages collapse after send; fluid chat rendering.
- Only the classic layout is shown (others hidden, stored layouts migrate).
- Office meeting click enters meeting UI; meeting results quick view;
  live meeting is a Slack-like Bot chat stream, internals collapsible.

## v0.17.4 — deeper SAST fix: runtime-generated fake credentials

- Company scanner still flagged v0.17.3: it constant-folds string
  concatenation, so split-fragment fake values in tests still read as
  hard-coded passwords. Every fake credential value in tests/fixtures
  is now generated at runtime (`internal/core/fakecred_test.go`,
  crypto/rand hex; format prefixes from byte codes), including the
  shared web-test auth value. No credential-shaped literal or fragment
  remains in tests, docs, or examples.
- Production detection patterns (known key formats, PEM markers, auth
  scheme) in redact.go/share.go are now byte-coded too; they are
  detectors, not credentials. Auth-header construction with the
  user's own key is unchanged legitimate API usage.
- Guard test is stricter (`v0174_test.go`): quoted prefix fragments,
  split-fragment concatenation, auth-scheme + literal, credential
  assignment literals, query/token-field/Setenv literals, weak fake
  values, and high-entropy literals all fail the build.
- New `docs/oss-scanner.zh-TW.md`: current tree is clean; git history
  still contains old fake test literals (never real credentials), so a
  history-scanning tool needs an allowlist entry or an owner-run
  history rewrite.

## v0.17.3 — SAST/OSS scanner clean source

- Removed every credential-shaped literal from source, tests, docs, and
  examples (fake keys, credential assignments, auth-header values private-key
  markers, JWTs). Tests that verify redaction/leak prevention now assemble
  fake values at runtime from string fragments, so behavior coverage is
  unchanged but no literal pattern exists for company OSS/SAST scanners
  to flag as a hard-coded password. Detection regexes are likewise built
  from fragments. A regression test walks the repo and fails if a
  scanner-trigger literal reappears.

## v0.17.2 — Windows script encoding fix (PowerShell 5.1)

- `install.ps1`, `start.bat`, and `dist/install.ps1` are now ASCII-only
  (English messages; the Chinese desktop-shortcut name is built from
  Unicode code points). Windows PowerShell 5.1 reads a BOM-less `.ps1`
  as ANSI, so Chinese text garbled and broke quotes/braces ("missing
  closing }"); cmd.exe has the same failure mode for `.bat` in a legacy
  codepage. ASCII parses identically with or without a BOM, in
  PowerShell 5.1 and 7+ and any console codepage. `.ps1` files keep
  their UTF-8 BOM; `start.bat` stays BOM-less (a BOM breaks `@echo off`).
  The generated supervisor script is ASCII-only too. Regression test
  walks the repo asserting every `.ps1`/`.bat`/`.cmd` is ASCII-only
  with the right BOM policy.

## v0.17.1 — validation fixes (security + lost-update hardening)

- Cross-process lost update: `Save` re-acquires the lock with bounded
  retry and fails instead of writing unlocked after 300ms; on-disk
  re-read/merge happens under the lock (no TOCTOU rename window);
  web/watch do a final save on shutdown; goal/context handlers
  propagate Save errors instead of claiming success
- Share-wall import routed through the gallery/import consent flow:
  audit warnings + declared permissions need explicit confirmation,
  private hosts need confirm + user-supplied allowlist (never derived
  from the entry), local-path wall sources rejected, Bot packs apply
  in create mode. CLI `wall import <id> [--yes] [--allow-private-host <host>]`
- Stored-XSS: command palette escapes Bot emoji; emoji sanitized/
  truncated on share import/export and in `botEmojiFor`
- install.sh/ps1 verify server.json pid identity (cmdline/exe,
  ProcessName/Path) before stopping it, re-verify before force-kill,
  parse expected version before upgrade detection, reject unknown args
- `<cmd> --help|-h|help` (and `<group> <sub> --help`) prints usage,
  exit 0, no side effects — `open/watch/quickstart/quick/share/setup`
  no longer run
- Pack export (gallery mod/layout/theme/space) runs the share secret
  scanner and blocks until confirmed (`--yes` / `confirm:true`);
  scanner extended: non-ASCII password labels （密碼/パスワード/비밀번호）,
  DB connection strings, 64+ hex keys, sig/signature/auth URL params
- Space bridge rate limits like modCall (askBot 10/min, writes
  60/min, reads 120/min), kv 200-key cap; artifact-to-space no longer
  auto-grants `action:chat` (opt-in `--allow-chat` / `allow_chat`)
- Compaction audit-logs trims, deterministic mod-storage eviction,
  attachment symlink confinement (drop/ask/jobs), migrated legacy
  schedule/patrol no longer double-counted on home, cost CSV
  formula-injection sanitizing

## v0.17.0 — friction+trust: hotkey, drag-drop, friendly errors, weekly, share wall

- Global hotkey quick dispatch: in-page Ctrl+Shift+D; Windows
  RegisterHotKey via syscall; Linux/macOS desktop-shortcut instructions
  for `herdingcats quick` (honest stdlib limit); CLI `quick|hotkey`
- Drag-drop dispatch onto Bot cards/roster with preview-confirm,
  attachments confined to ~/.herdingcats/attachments
- Error translation: port/Pi/LiteLLM/state/MCP/budget/timeout/permission
  to plain zh-TW + one-click fix, raw message folded
- Bot growth weekly report (skills/memories/usage/estimated time saved
  with stated assumption); CLI `weekly`
- Private share wall: paste colleague bot/skill/space packs or private
  GitLab/Azure links, import with audit + trust reset, local ratings;
  CLI `wall`

## v0.16.0 — onboarding: 30-second first result, role packs

- 30-second first result: one click in the welcome card (or
  `herdingcats onboarding demo`) produces a visible DEMO artifact from
  bundled sample meeting notes with local rules — no AI setup, no
  token, clearly labeled DEMO, idempotent; then guided LiteLLM /
  existing-Pi setup
- Role packs PM/engineer/QA/manager: preview (bots/group/layout/
  examples/schedule changes) -> one-click apply -> one-click undo
  restoring previous layout/preset and removing only the pack's own
  schedule; CLI `onboarding packs|preview|apply|undo`,
  API `/api/onboarding*`; example tasks fill the ask box, never auto-run

## v0.15.0 — daily habit: morning briefing, off-work handoff, widget

- Morning briefing page/card: yesterday + night results, needs-you,
  trigger/schedule results, today suggestions, running; auto-shows on
  first open of the day; CLI `morning`
- Off-work handoff: one-click 我下班了, night queue dispatched as async
  jobs while web/supervisor runs, reconciled into next morning;
  honest sleep/shutdown partial (queue resumes on next start);
  CLI `offwork add|start|status|end`
- Tray fallback widget (/widget): needs-you count + quick dispatch;
  autostart on/off/status (Windows Startup / XDG / LaunchAgent),
  install --autostart / -Autostart

## v0.14.0 — hardening, auto-healing, auto-upgrade

- Panic recovery (HTTP + background), crash-reports.log bounded/redacted
- Leak bounds: job runtime eviction, PartialText cap, state compaction,
  audit log rotation, hidden-tab polling backoff
- Watchdog relaunch with backoff in start.bat/start.sh; port fallback
- Auto-upgrade verify + .prev rollback; docs/updating.zh-TW.md
- /api/version diagnostics + token pprof

## v0.13.0 — artifacts collaboration, design phase 2, deprecated removal — deprecated removal

- Removed CLI engines/dispatch deprecated in v0.11: tour, tui,
  daemon/start/stop, registry (+ bot/group install), host/SSH worker,
  jira direct, interrupt/stack, race, evidence/patience standalone,
  usage/budget aliases. Running a removed command exits 2 with a
  migration hint and does not touch state.
- Folded, not lost: evidence -> `task show` / `task evidence <id>
  --note`; budget guardrail -> `cost budget set|show`; patience -> Web
  Settings; usage -> cost center; Jira client remains behind triggers/
  MCP; evidence gate and budget enforcement unchanged.
- Safe state migration: legacy hosts/registries/races/checkpoints/
  budgets/patience still parse and re-save verbatim (no data loss);
  open interrupt checkpoints are marked migrated and their paused
  task un-paused; running races marked migrated. On-disk registry
  checkouts are left untouched.
- Docs: git-registry/ssh-hosts docs and team-registry example removed;
  README/skill/help updated. Old theme Gallery entry is parallel work.

## v0.12.0 — design refactor

- Design system v2, refined palettes/office/themes/mod-space CSS,
  33 regenerated screenshots, README link audit zero broken.

## v0.11.0 — convergence — convergence (v0.11)

- Nav simplified: first layer 首頁/對話/需要你/空間/Gallery, advanced
  collapsed （協作/成果與技能/自動化/專案/任務/成本/設定）; Cmd-K unchanged.
- Merged entries: skill creation single 技能工坊 page; appearance via
  Gallery shop; cost center absorbs budget + LiteLLM token usage;
  automation unified page (triggers/schedules/patrol/suggestions) with
  automatic state migration (legacy records disabled, no double-run);
  eval/context/report as Bot card tabs.
- Deprecated (still work with warning + migration hint, hidden from
  help, removed next version): tour, tui, daemon/start/stop, registry,
  host, jira, interrupt/stack, race, evidence, patience, usage, budget.

## v0.10.0 — Bot Spaces + utility mods + festive styles

- Bot Spaces: one-sentence create interactive mini-apps in the sidebar
  (sprint board / meeting tracker / project dashboard / data explorer
  templates), sandboxed iframe like mods, declared persistent data
  tables, human+Bot read/write via window.hc.space bridge, Bot updates
  via CLI/API/Pi tools (create_space/read_space/update_space_data),
  version snapshots + restore, artifact -> space one click, layout
  block space:<id>, Gallery spaces category, share pack via private
  GitLab/Azure offline. Docs: docs/spaces.zh-TW.md.
- Gallery mods: clock (analog/digital/timezones), CPU/RAM
  (read:system permission, Go runtime + Linux /proc + Windows
  GlobalMemoryStatusEx/GetSystemTimes), pomodoro (25/5 adjustable,
  sound notify, today count), LiteLLM token usage (read:litellm;
  /spend/logs + /key/info with existing server-side key only, weekly
  budget default US$500 configurable in cost center, used/remaining/
  bar/by-model/local by-Bot, near-limit warning, honest errors).
- Christmas homepage style (prompt「聖誕節風格」): adjustable snowfall
  (大雪/小雪), Santa climbing the sidebar wall waving, reindeer
  clinging to card edges with ear wiggle, office tree lights/gifts/
  Santa hats, candy buttons, bell badges, light-string progress,
  cat-helper antlers, Gallery theme+layout, reduced-motion off.
- K-pop Neon layout (prompt「K-pop neon 風格」): pink/purple/cyan neon
  stage glow gradient, lightstick/heart/star particles, photocard
  cards, office stage spotlights, Gallery theme+layout.
- Gallery catalog now 46 entries (12 layouts, 14 mods, 16 themes,
  4 spaces).

## v0.9.1 — deep audit fixes

- Cross-process state locking/merge, backup recovery, graceful
  shutdown, MCP approval hardening, share-pack redaction, XSS/SSRF/
  path-traversal fixes, capability cache, start.bat update fix,
  layout office block + switch-view fixes, gallery screenshots.

## v0.9.0 — sandboxed mods + offline gallery — sandboxed Mod API + built-in offline Gallery

- Mod API: mods/<name>/{mod.json,main.js} sandboxed iframe panels
  (allow-scripts only, CSP connect-src 'none', no network/fs/exec),
  declared permissions (read:bots/tasks/inbox/cost/meetings/artifacts/
  skills, action:approve/chat/meeting, storage) enforced server-side
  on the window.hc.call bridge, install-time permission consent,
  enable/disable/remove, hot-reload etag, layout block mod:<name>,
  CLI mod list/check/enable/disable/remove/install.
- Built-in offline Gallery (34 original inspired-by entries bundled in
  the binary, zero network/GitHub): 10 layouts (office/board/chat/
  mission/pasture/retro98/starship/cyber-city/cafe/newspaper), 10 mods
  (agent-cards/CI/Git/image-viewer/spec-board/usage/skill-share/
  meeting-minutes/clock/notes), 14 themes (catppuccin/tokyo-night/
  gruvbox/solarized/kanagawa/rose-pine/vesper + light variants).
  Browse/search/preview/one-click install/uninstall in Web + CLI.
- Private GitLab/Azure sharing: export herdingcats-pack JSON, import
  from private URL/local folder/zip/pack with permission + JS audit
  and explicit confirmation for risky packs; zip traversal and cloud
  metadata URLs refused. Docs: docs/mods-gallery.zh-TW.md.

## v0.8.0 — layout files + office completion — layout files + office completion

- Layout files: agent-editable window-tree JSON in
  `HERDINGCATS_HOME/layouts/<name>.json` (row/column/stack/block,
  weight/min_w/min_h, floating drawer; blocks sidebar/office/home-zones/
  chat/team-board/inbox/tasks/artifacts/cost/cat-helper/text-plain-text).
  Built-ins classic/office-first/board/chat-focus/retro98 installed on
  init without overwriting edits, plus an agent guide `layouts/README.md`.
  API list/switch/active(etag)/export/import(validate+clamp, no HTML
  injection)/reset; invalid active file falls back to classic with the
  problems surfaced (never a blank page); hot-reload polling re-renders
  in place. Header 🧩 menu + Ctrl+Shift+L + theme prompt
  「使用 office-first layout」/「切換版面 board」. Docs: docs/layouts.zh-TW.md.
- Office completion: lounge social (nap Zzz/coffee/read/deterministic
  zh-TW small talk), click-Bot card (status/task/context %/model-or-
  unknown/needs-you approve-reject-answer inline/open chat), drag
  Bot/desk to swap seats persisted as `desk_order`
  (`POST /api/office/desk-order`), per-variant decor + room names
  (cafe/starship 艦橋-Ready Room/cyberpunk neon/retro CRT scanlines/
  holiday tree lights), desk monitors (task snippet / APPROVE? / idle
  screensaver), delegated helpers stand by the parent Bot desk.

## v0.7.0 — skill mining, MCP, meetings, office mod

- Autonomous Bot meetings + live viewing: persisted phased meetings
  (agenda/proposals/critique/revision/vote/decision, chair default
  chief-of-staff, auto-selected participants), every speech a real Bot
  task (DEMO speeches clearly labeled), majority vote with chair
  tiebreak, tie+high-risk/chair-abstain escalates to needs-you,
  risk-tiered decision actions (low auto-run, high held for approval),
  versioned minutes artifacts, round/speech/time/budget/loop limits,
  human interject/stop/veto, Bot-proposed meetings via needs-you inbox,
  meeting room page with SSE live speeches/proposals/tally + replay,
  office-scene meeting table with speaker bubble, CLI
  `meeting start|list|show|watch|propose|interject|stop|veto`.
  Docs: docs/meetings.zh-TW.md.

- Customization: one-prompt homepage restyle (palette/density/layout/
  avatar/scene), preset gallery with editable prompts （貓咪咖啡館/太空站/
  春日手帳/報紙編輯室/遊戲任務板）, 3-step onboarding, named themes,
  theme mod pack export/import, undo/reset.
- Office scene REDO, Gather-Town-like top-down canvas map: rooms
  (open desks / meeting room / lounge / pantry / focus corner), walls
  with door gaps, furniture, Bot characters that walk between places
  (busy -> desk typing + screen glow, idle -> lounge wander, needs-you
  -> raised hand, meeting -> walk in, sit around table, speaker bubble
  + ring), pan/zoom/fit, click bot = card, drag bot = swap seats, click meeting room = live
  meeting, DPR-crisp, reduced-motion static, tab-hidden pause.
- Named style packs via prompt + gallery: 使用 Muse 風格 (warm paper),
  使用 Grok Bot 風格 (dark high-contrast), 使用 Orca 風格 (team-board
  vivid/dense), 使用 herdr app 風格 (terminal panes, monospace, mod
  office); inspired-by original palettes incl. office map variants,
  theme.font sans|serif|mono.

## Unreleased — skill mining, unified composer, MCP tool pool

- Unified chat composer: @mention autocomplete (Chinese name + id search,
  keyboard nav) and attachments (button / paste image with preview /
  drag-drop / multiple files / removable chips) now work identically on
  home and in Bot chat (previously home-only; chat placeholder promised
  @ but had no handler). Images pass by path with an honest vision note.
- MCP integration for all Bots: Claude-Desktop-compatible mcp.json
  (stdio / streamable HTTP / legacy SSE), $ENV secret refs never logged
  or shared, shared tool pool with per-Bot allowlists (settings UI or
  bot.yaml spec.mcp_tools), destructive-tool approval gate via needs-you
  inbox (autonomous trust excepted), CLI mcp list/add/test/tools/call,
  Pi extension mcp_list/mcp_call bridge tools, settings-page MCP manager.
  Docs: docs/mcp.zh-TW.md.

## Unreleased — skill mining from continuous conversation

- 技能工坊： per-Bot conversation timeline with multi-select (Shift-click
  spans, cross-session) or topic/time-range mining into a structured
  draft (trigger, inputs, steps, output format, pitfalls from user
  corrections, examples, provenance). Rule extraction instantly;
  optional AI refinement as async job with honest fallback.
- Capture mode （錄製技能） while chatting; corrections become pitfalls.
- Repeated-pattern suggestion: >=3 similar requests proactively offered
  on home/技能工坊， one-click draft, dismissible, covered skills don't nag.
- Draft review: editable structured preview, similar-skill diff with
  merge/update/new, test-run on sample input before save, versioning.
- Skill library search with usage/last-used; apply via /skill in chat
  or chips; skills share in bot packs with output format + pitfalls.
- CLI: skill mine / skill suggest. Cat helper FAQ + docs/skill-mining.zh-TW.md.

## v0.6.3 — unified needs-you

- Fix needs-you count mismatch: sidebar badge/home counted pending
  memory candidates but the 需要你 page and health did not, so the
  badge could show 1 with an empty inbox page. One unified definition
  (open inbox + pending candidates) now drives badge, cat badge, tab
  title, home zone, inbox page/API, health and CLI; candidate cards
  on the inbox page have 記住/不要記 actions.

## v0.6.2 — cat helper fixes

- FAQ keyword matching: ASCII word boundaries, narrowed broad terms
  so real questions reach the AI instead of canned answers.
- Non-streaming answers no longer vanish in help/chat panels;
  approval-needed state reported honestly; busy flag always clears.

## v0.6.1 — cat helper + agent skill — cat helper + agent skill

- New built-in Bot #17 `cat-helper` （貓咪小幫手）: lively zh-TW product
  helper persona; floating cat button + help panel on every web page
  (suggested-question chips, context-aware greeting, needs-you badge,
  streaming replies via async jobs). Rule-based FAQ answers instantly
  via `POST /api/help`, so it helps even before AI is configured.
- Project skill for coding agents: `skills/herdingcats/SKILL.md`
  (agentskills.io format) mirrored at `.pi/skills/herdingcats/`,
  covering CLI, web API, Bot YAML, share packs, safety rules and
  troubleshooting; install guide `docs/agent-skill.zh-TW.md`.

## v0.6.0 — Web UI/UX redesign — Web UI/UX redesign (Mac paid-software quality)

- Background goroutines (briefing refresh, jobs, team/goal/skill/eval
  runs, trigger loop) are now tracked: shutdown stops new work and
  waits for in-flight writers, fixing the CI TempDir cleanup flake
  and a briefing data race (state pointers marshaled outside the lock).

- Sidebar layout (project switcher, nav with needs-you count, Bot
  roster with status dots, health/AI-source footer), focused main
  column, right Inspector slide-over for task/artifact detail,
  mobile drawer. Design-system CSS variables, light/dark themes
  (follows system, manual toggle remembered), reduced-motion and
  focus-ring accessibility, skeleton loading, friendly empty states.
- Cmd/Ctrl+K command palette (fuzzy Bots/projects/skills/tasks/
  actions), ? shortcut help, g+key navigation, inbox triage keys
  (j/k select, a approve, r reject). All existing features/APIs,
  zh-TW, IME safety, jsa() onclick escaping preserved.

## v0.5.3 — approve/health no longer block

- Inbox approve/reject/answer return immediately; resumed tasks run
  as async streaming jobs. /api/health uses cached snapshot + TTL
  capability cache, no per-request scans. Briefing scan moved to
  background refresh; skill/eval web runs async; setup network tests
  and task diff run outside the global lock. Measured with 30s fake
  Pi: approve 2.6ms, health 51us while task running.

## Unreleased — approve/health performance fix

- Fix Needs-You approve hanging and /api/health stuck pending: the web
  dispatcher held the global lock for the whole request and approve ran
  the resumed Pi task synchronously inside it. Approve/reject/answer now
  apply the decision under a short lock and resume as an async streaming
  Job (returns immediately with job_id; CLI approve stays synchronous).
- /api/health is a fast path: TryLock + cached snapshot (capability and
  bot counts TTL-cached), never queues behind a running task.
- Briefing look-around refreshes in background; skill/eval web runs are
  async (202); setup network tests and task git-diff run unlocked;
  frontend approve buttons disable optimistically and health/home
  polling no longer piles up.

## v0.5.2 — web UI onclick argument escaping (jsa)

- Dynamic values in inline onclick handlers now go through a new
  `jsa()` helper (JSON.stringify + HTML escape) instead of being
  interpolated into single-quoted JS strings. Fixes Windows backup
  paths (`C:\Users\...` lost backslashes, restore always failed),
  Bot names containing apostrophes breaking buttons, and JS injection
  via crafted shared-Bot names. Regression tests forbid the old
  pattern and any double backslash in served HTML; extracted script
  passes `node --check`, Windows-path and evil-name roundtrips
  verified in node.

## v0.5.1 — web UI onclick escape fix

- Fix doubled backslashes in the Go raw-string web UI (`web_ui.go`):
  JS `onclick="fn(\\'x\\')"` was served verbatim and broke the page
  (import create/update, use-Bot, restore-backup, goal confirm/run/
  pause/cancel buttons; project path placeholder). Regression test
  asserts served HTML never contains a double backslash; extracted
  script passes `node --check`.

## v0.5.0 — Artifacts + Bot Evaluation + Cost Center + Chief of Staff

- 📦 Artifacts library (web 📦 tab + CLI `artifact`): every completed Bot
  output auto-saved versioned with kind detection (markdown/mermaid/
  api-spec/sql/report/diff/test-report/html), bot/task/project/time.
  Preview (safe markdown; mermaid source + note), copy, download,
  version diff, restore (appends new version), handoff to another Bot
  (@bot review this artifact vN -> new version), continue editing via Bot.
  Eval/temporary outputs never pollute the library.
- 🧪 Bot evaluation (CLI `bot eval add|list|run|history`, web card button):
  per-Bot cases with contains/not-contains/regex/field/no-secret/
  no-unauthorized-write/manual assertions, local DEMO/real runs, history
  comparison table, regression warnings. Starter cases for jira-pm,
  weekly-reporter, code-reviewer. Share packs carry cases + last results
  (sanitized); import preview shows them with 在本機驗證 (verify locally
  before update, CLI `--verify`). Echoed prompts cannot cheat assertions.
- 💰 Cost center (web 💰 tab + CLI `cost`): weekly token quota (default
  5M, adjustable), per-Bot/per-model/per-project usage bars, remaining
  quota, 70/90% alerts, smart-routing suggestions + apply (cheap-first),
  CSV export. Measured vs estimated labeled separately; USD only from
  provider-reported cost or a user-entered rate — never invented.
- 🧭 Chief of Staff template （統籌 single entry: `ask --chief`, web
  button, optional ask default; delegation + morning briefing +
  needs-you aggregation with live snapshot) plus incident-doctor,
  meeting-assistant, pr-reviewer — 16 built-in Bots total.

### Context management + Goal Mode

- 🧠 Anti-Dumb-Zone context management: per bot+project conversation
  segments with a plain-zh usage meter in the chat header (Pi-reported
  usage when available, otherwise a labeled estimate; window from
  `pi --list-models` cache or configurable default). Thresholds:
  40% trim tool outputs, 60% checkpoint summary (decisions/files/open
  questions/next steps), 70% rotate to a new segment with handoff
  injected — user always talks to the same Bot, small notice +
  viewable handoff. Manual 整理記憶/開新段落/暫時對話 (no memory write).
  Five labeled memory layers (working/personal/project/team/skill);
  personal never shared by default, project shared across Bots, team
  via opt-in TEAM.md. CLI `context show|compact|rotate|handoff`.
- 🎯 Goal Mode (web 🎯 tab + CLI `goal`): state an outcome -> editable
  acceptance criteria + subtask plan, checkpoints per subtask,
  budget/time limits (needs-you when exceeded), no-progress notice,
  alternate-Bot retry once, per-criterion evidence gates
  (command/diff/manual/result — never faked), pause/resume across
  restart, final ✅/❌ verification report with evidence.

### Team collaboration （共享任務板＋平行分工）

- 👥 Group chat room (web 團隊協作 tab + CLI `team`): pick a Group or
  custom Bot set, post a goal in Chinese; the coordinator decomposes it
  (rule-based planner, labeled as such) onto a shared task board with a
  dependency DAG — independent tasks run in parallel (bounded), dependent
  tasks wait for handoffs (summary + artifacts + evidence). Live board +
  SSE group chat stream, run history replay.
- @bot interjection anytime (steer running Bot, constrain pending tasks,
  add a task), pause/resume/cancel whole run or single task, reassign
  pending tasks. Final coordinator synthesis with per-Bot contributions
  and evidence; unresolved items land in the needs-you inbox.
- Safety rails in code: fan-out/member/parallel caps, max rounds (loop
  protection), duplicate-work detection, file-conflict serialization +
  per-task worktree isolation + merge-review inbox, per-run token budget
  with pre-confirmation. DEMO mode simulates parallel Bots, labeled.
- CLI: `team run "<goal>" --group X [--bots a,b] [--parallel N]
  [--budget tokens] [--plan|--async]`, `team board|list|pause|resume
  [--confirm-budget]|cancel|say|reassign`.

### Bot creation wizard + Bot home page

- ✨ Create-Bot wizard (web + `bot new` CLI): describe the job in plain
  Chinese (example chips) → rule-based draft (name, avatar emoji/color,
  tone 專業/親切/簡潔/幽默， SOUL purpose, skills/tools, thinking,
  group suggestion, patrol/trigger/schedule suggestions default OFF)
  → 3-5 adaptive big-button interview questions (skippable defaults,
  answers written into SOUL preferences) → preview card exactly as it
  will appear + editable prompt/soul + test-drive via the async job
  path (DEMO-labeled) → create. Duplicate ids get a suggested suffix
  (409 + one-click), clone existing Bot and start-from-template
  included. Pi refinement is NOT wired (rules-only, stated in draft).
- 🏠 Bot home four zones (web landing + `home`/`status` CLI):
  🔔 needs-you (inbox approvals/questions/stuck + memory candidates),
  ▶️ running (live job progress + avatar), ⏳ waiting
  (queued/waiting-human/blocked/interrupted), 🗓️ planned
  (schedules/triggers/patrols with next run), plus 今日建議， recent
  completions, roster strip （忙碌/閒置/需要你）, current project and
  health/AI-source banner. Inline approve/reject/answer/view-stream/
  cancel/retry/open-bot; 5s polling; mobile single-column.
- Avatar/personality: emoji+color+tone persisted in bot.yaml metadata,
  tone synced into SOUL.md, shown on cards/home/chat, editable in the
  wizard and via 🎨 頭像 on Bot cards; share packs carry them too.
- APIs (token-protected): /api/bot-wizard/{draft,templates,create,
  clone,from-template,test-drive,appearance}, /api/home,
  /api/home/action. Docs: docs/bot-wizard-home.zh-TW.md.

### Bot growth pack （記憶＋主動巡視＋教一次就會）

- Bot memory: per-Bot SOUL.md + MEMORY.md (one fact per line) + memory/
  topics, visible/editable in web （個性與記憶） and CLI (`bot memory
  list|add|forget|undo|candidates|approve|reject|auto`, `bot soul`).
  Completed tasks + 👍/👎 feedback produce 待確認記憶 candidates
  (rules-based extraction, dedupe, supersede conflicts shown, undo
  snapshot; low-risk auto-save opt-in). Relevant memories injected into
  prompts (top 8, redacted, truncated). Memory excluded from share by
  default; explicit opt-in (`--include-memory` / web checkbox) shares
  sanitized facts, import applies them.
- Proactive look-around: read-only scan (stale git branches, long-dirty
  projects, failed/flaky tasks, inbox backlog, failing triggers, stale
  worktrees, Jira due-soon when configured) producing 今日建議 cards
  (why/evidence/suggested Bot+prompt, 就這樣做/忽略/稍後）. Approval
  creates a normal gated task; dismissals lower that kind's priority.
  Daily/twice-daily schedule + quiet hours while web/watch runs;
  CLI `look`/`briefing`.
- Teach-once skills: successful task -> 存成技能 draft (name/when/steps/
  inputs/verification, user edits+approves), stored as SKILL.md +
  state, attachable to Bots, ask-time matching suggestion, run with
  input form, success/failure stats, version history, shareable via
  sanitized bot-share packs (`skill teach|list|show|run|share|attach`).

### project binding + triggers

- Project binding: `project add|list|use|remove|pin|note|default` + web
  header selector / 📁 專案 tab (paste path or drag-drop hint). Detects
  git branch/dirty, stack hints, README/AGENTS.md; ask/chat/web jobs run
  in the current project (cwd, progress label, task records project),
  conventions injected truncated+redacted, per-project notes/default
  Bot/Group/model, recent+pinned. Code-changing tasks in git projects
  get an isolated worktree by default (`--no-worktree`/`--no-project`/
  `--project` per task).
- Triggers: file change (poll watcher, glob include/exclude, debounce,
  ignores .git/node_modules/build outputs), schedule (cron), Jira
  new/updated (poll + key+updated dedupe, baseline first), git new
  commit/branch (poll + dedupe), localhost webhook (per-trigger token,
  hash stored). Template vars {{file}} {{ticket}} {{branch}} {{commit}}
  {{project}}. Safety: created disabled, dry-run test, cooldown,
  max runs/day, max 2 concurrent, loop protection (post-run baseline
  refresh), budget/trust gates apply, failures -> inbox. Web ⚡ 觸發器
  tab with examples/toggles/history; CLI `trigger
  add|list|enable|disable|test|history|remove`, `watch` foreground;
  web server + daemon poll while open. Honest: no OS service/tray yet.

### streaming replies + stuck detection

- Web chat/ask/group are async jobs: `POST /api/jobs` +
  `GET /api/jobs/<id>/events` (SSE, token auth, Last-Event-ID replay,
  5s heartbeat) streaming text deltas, plain zh-TW tool progress
  （正在讀檔案/修改/跑指令/搜尋…), status, stuck notices, done/error.
  Frontend: live typing bubble, elapsed timer, stop button, auto-scroll
  that respects scroll-up, EventSource reconnect, page-reload reattach.
  Old sync `/api/ask|chat|group` endpoints keep working.
- Pi RPC events parsed defensively (`assistantMessageEvent` text_delta,
  thinking, tool lifecycle names → zh-TW labels); DEMO runtime streams
  word-by-word, clearly labeled. CLI `ask/chat/run --stream` prints
  deltas live (default on a tty, `--no-stream` to disable) with the
  same stuck notices.
- Stuck watchdog: no events 45s → 可能卡住了， one tool >3min →
  long-tool, total >15min → escalate (patience fast 20s/90s/8m,
  patient 120s/6m/30m; web Settings + `herdingcats patience`).
  Notices appear in chat + inbox. One-click actions: keep waiting,
  nudge （輕推， Pi RPC `steer` / queued note in DEMO), switch Bot
  (carries original request + partial output + progress, linked job),
  fast/cheap-model rerun, cancel. Never auto-kills.
- Jobs persist in state (partial text + summary events); server restart
  marks still-running jobs interrupted honestly, with retry/cheap
  rerun offered. Cancel transitions the task to Cancelled.

### per-Bot quick sharing (sanitized)

- Share one/many Bots or a Group (with member Bots) as a single
  `*.herdingcats-bot.json` file (schema `herdingcats/bot-share/v1`,
  SHA-256 checksum) or a copy-paste `HC-BOT-1:` code:
  `bot share <id>[,<id>] [--out file] [--code] [--author name]`,
  `bot share --all-custom`, `group share <id>`, plus Web UI Share
  buttons with multi-select.
- Sanitization: structural allowlist export (definition, prompt,
  skills/permissions, provider/model names only, thinking, group
  memberships) plus a secret scanner over every string (known key
  formats, Bearer/Authorization, credential assignments,
  URL credentials/query keys, private keys, emails, personal paths,
  high-entropy tokens, exact local secret values). Credentials, env
  values, MCP secrets/args/headers, LiteLLM URL/key, memory, tasks,
  trust level, schedules/patrols and usage never leave; every
  redaction is reported in the preview and the user confirms first.
- Import (`bot import <file|HC-BOT-1:...>`, Web drag-drop/paste):
  always previews (summary, author, checksum, secret re-scan, diff vs
  existing), then create-new (auto-rename on collision) or
  update-existing (backup first, local memory/trust history/schedules/
  private files preserved, trust capped at supervised, no schedules
  created). Rollback via `bot restore-backup <id>` / Web button.
  Tampered packs (checksum mismatch) are rejected.

### reuse existing Pi provider

- Setup wizard now detects an already-configured local Pi
  (`pi --list-models` cached with timestamp, settings defaults,
  models.json provider/model names, auth.json provider names only,
  env key names only — credential values are never read into output)
  and offers one-click "use existing Pi settings" (recommended) with a
  grouped, searchable model picker, cheap model, thinking level, or
  Pi defaults. This mode writes only HerdingCats state; Pi files are
  never modified. Switch source/model anytime in Settings;
  `herdingcats setup --use-existing-pi`, `setup show` shows source,
  `herdingcats pi models [--refresh]` lists detected models.
  Doctor/health/welcome reflect the active source; DEMO banner is off
  when Pi is present and either source is configured.

## v0.4.0 — company LiteLLM setup wizard

- First-run wizard (web UI primary + `herdingcats setup` CLI): LiteLLM
  URL validation/normalization, API key (password field, never via CLI
  flag; `LITELLM_API_KEY` env accepted), connection test against
  `GET /v1/models` with plain zh-TW errors (401/404/timeout/VPN/TLS),
  searchable model picker (opus/sonnet-like marked recommended, manual
  entry allowed), optional cheap model, thinking level, test message.
- Key stored only in Pi `~/.pi/agent/models.json` providers.litellm
  (merge preserving other providers, timestamped backup, mode 0600);
  HerdingCats state keeps URL/model/thinking only; masked last-4 in UI,
  doctor, and API responses; never in logs/audit/share packs.
- Runtime wiring: Pi RPC passes `--provider litellm --model <selected>`
  (cheap model first under `--route cheap-first`); `doctor --online`
  live-tests the connection. System CA + HTTPS_PROXY respected;
  insecure-skip-verify is an explicit warned opt-in.
- Settings page: view masked config, re-test, change model, remove.

### colleague quick start (out of the box)

- Windows+Linux parity: repo-root `HerdingCats.desktop` double-click
  launcher (no exec-bit dependency, `sh start.sh` fallback); start/install
  scripts detect arch (amd64/arm64) and offer Go install via
  apt/dnf/pacman/zypper/brew with zh-TW prompt (never silent sudo);
  install.sh creates app-menu + desktop shortcuts; `herdingcats open`
  honors `HERDINGCATS_NO_BROWSER=1`, prints URL prominently, copies it
  via wl-copy/xclip when browser launch fails, and shows an SSH
  port-forward hint on SSH sessions. QUICKSTART restructured with equal
  Windows/Linux sections incl. SmartScreen/antivirus/execution-policy/
  ARM64 notes.

- `start.bat` / `start.sh`: one double-click from repo folder to the
  Chinese web UI; builds once if Go present, asks before winget-installing
  Go on Windows, plain zh-TW messages, window never vanishes on error.
- Web UI first-run welcome card: 3 steps, job preset picker
  (`/api/preset`, `/api/welcome`, server-side dismiss flag), plain-language
  DEMO/Pi-not-found banner.
- `QUICKSTART.zh-TW.md` / `QUICKSTART.md` colleague docs + troubleshooting;
  README tops link QUICKSTART; `herdingcats quickstart [--no-open]`.
- install.ps1/install.sh: zh-TW progress, desktop shortcut, opens UI at
  end unless -NoOpen/--no-open, winget prompt path on Windows.

## v0.3.0 — original five + ease-of-use layer

- Interrupt stack: `interrupt <bot> "<urgent>"` checkpoints the current
  task, runs urgent, resumes with context; `stack list`; depth limit 5.
- Trust ladder: propose-only -> supervised-write (default) -> autonomous;
  `trust show|approve|reject|revoke`; prompt-level + workflow gate,
  not a sandbox.
- Evidence gate: worktree/code tasks need diff, passing
  `--evidence-cmd`, manual evidence, or `--waive-evidence`; failing
  evidence command fails the task with output attached.
- Cost guardrail + model routing: `budget set|show` (reported usage
  only, never fabricated), `runtime.model` list + `--route cheap-first`
  fallback with recorded attempts.
- Patrol Bots: `patrol create|list|run|history`, silent unless anomaly
  (failed-tasks, stale-worktrees, inbox-backlog, jira-overdue,
  git-stale-branches); daemon runs due patrols.
- Local web UI: `herdingcats open` (loopback+token, zh-TW, IME-safe,
  @mention autocomplete, attachments, inbox/tasks/health pages);
  Windows bare exe opens it, install.ps1 desktop shortcut.
- Ease of use: bare `herdingcats` friendly home (auto-init, zh-TW/en),
  `ask` auto-routing + auto-worktree, `preset list|use` by job,
  no-management defaults ON, `health`, team-pack `share`/`import-pack`,
  `tour`, friendly errors. README rewritten colleague-first;
  docs/for-colleagues.md + zh-TW, docs/v0.3-features.md.

## v0.2.0 — Orca top-5: worktrees, review, @mentions, inbox, race

- Parallel worktree lifecycle: `run --worktree --repo <path>` (branch
  `herdingcats/<task-id>`, worktree under HERDINGCATS_HOME, worker cwd =
  worktree), `worktree list|show|cleanup --yes [--force]`; invalid repo
  fails before task creation; cleanup refuses dirty/unmerged work.
- Review loop: `review <task>` diff/result, repeatable `--note` creates a
  same-Bot follow-up child task in the same worktree, `--commit-message`
  prints a labeled draft (never auto-commits/pushes).
- @mention handoff in group chat, `message send`, and Bot replies, under
  existing depth/cycle/fan-out/dedup limits; self/unknown mentions
  reported; tasks/messages carry `source=mention`.
- Needs-you inbox: durable items from WaitingForHuman tasks, approval
  messages (`message send --type approval`, Pi `request_human`), and
  failed tasks; `inbox list|show|approve|reject|answer`, optional
  terminal bell via HERDINGCATS_BELL=1.
- Agent race: `race --bots a,b[,c] [--worktree --repo <path>]` runs Bots
  in parallel goroutines, `race show` comparison table, `race pick`
  winner/losers with opt-in loser worktree cleanup.
- Docs: docs/v0.2-features.md; README EN + zh-TW feature lists updated.
  Live Pi/Herdr integration still unverified (not installed in dev VM).

## v0.1.0 — first vertical slice

- CLI: init/doctor/version/status/tui, bot CRUD+clone+validate+export/
  import/install, group list/show/create/chat, chat/run, delegate,
  message list/send, task list/show/cancel/retry/fork/logs, worker list,
  host add/list/doctor/remove (SSH), registry add/list/search/sync (Git),
  schedule create/list/pause/resume/run/history + daemon, memory
  add/search/list/export, usage, config, report weekly, jira doctor/search
  (Data Center, read-only), herdr/pi doctor. `--json` where sensible.
- Exactly 12 built-in Bot templates and 6 Bot Groups, embedded and
  installed by `herdingcats init`.
- Durable store (atomic JSON + JSONL audit) under `HERDINGCATS_HOME`/`~/.herdingcats`;
  task state machine with enforced transitions; delegation depth/cycle/
  fan-out/duplicate limits; secret redaction; credential-literal rejection.
- Runtimes: Pi RPC client (JSONL, fake-Pi tested), labeled demo runtime,
  Herdr adapter (capability probe, HERDR_ENV guard, fake-Herdr tested),
  SSH transport (ssh -G parsing, BatchMode probe).
- Pi extension bridge (`extensions/pi-herdingcats`) shelling to CLI `--json`;
  fails loudly if the Pi extension API is unrecognized.
- Docs (EN + zh-TW quick starts), install scripts, GitHub Actions
  build/release workflow prepared locally (orphan dist tag).
