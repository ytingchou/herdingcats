# Status — v0.10.0 (2026-12-16)

Classification per spec section 31. Environment: Linux VM, Go 1.27.5,
Git + SSH present, **Herdr and Pi NOT installed** — live integration is
unverified by construction, never simulated.

## Fully implemented and tested
- v0.10.0 bundle (2026-12-16): Bot Spaces (one-sentence create, sidebar,
  sandboxed iframe, declared persistent tables, hc.space bridge,
  Bot update CLI/API/Pi tools, versions/restore, artifact->space,
  layout space:<id>, Gallery spaces, private pack share); Gallery mods
  clock/CPU-RAM(read:system)/pomodoro/LiteLLM usage(read:litellm,
  /spend/logs+/key/info, weekly budget default US$500 configurable,
  honest errors); Christmas style (snowfall adjustable, climbing Santa,
  clinging reindeer, office tree/hats, candy/bell/light-string, cat
  antlers) + K-pop Neon (neon stage, particles, photocards, spotlights),
  both Gallery theme+layout, reduced-motion off. Gallery 46 entries.
  Playwright screenshots spaces/mods/christmas/kpop verified, zero
  console errors. Unverified: real company LiteLLM, Windows CPU/RAM
  live, real Pi space tools.
- Audit batch C perf/docs/start (2026-12-16): shared Pi/Herdr capability
  cache for /api/health + /api/home (one probe per 30s TTL process-wide,
  singleflight, stale-while-revalidate, refresh outside healthMu/a.mu);
  ETag/If-None-Match 304 on health/home/tasks/layouts-active polls;
  /api/tasks summary+pagination (default 100 newest, max 500,
  ?limit/offset/status/bot_id, X-Total-Count; detail endpoint full);
  home zone cards capped at 50 with true-total counts + truncated flags,
  desk_order/meeting sanitized to known deduped Bots; start.bat/.sh and
  install.ps1/.sh rebuild from source when Go is present (incremental),
  arch-correct prebuilt only (windows/linux/darwin amd64+arm64 in
  build.sh), version+arch verification, install.ps1 UTF-8 BOM (start.bat
  deliberately no BOM + chcp 65001); README badges/status/bot table
  (cat-helper)/CLI overview/docs table synced to v0.9.0, broken
  for-colleagues link fixed. Remaining: office visual overflow with many
  real Bots is web_ui-owned; Windows .bat/.ps1 live run unverified.
- Mod API + built-in offline Gallery (2026-12-16): sandboxed JS mods
  (mods/<name>/{mod.json,main.js}, iframe allow-scripts only + CSP
  connect-src 'none', window.hc.call bridge validated by host and
  re-checked server-side against declared permissions
  read:bots/tasks/inbox/cost/meetings/artifacts/skills,
  action:approve/chat/meeting, storage; undeclared = 403), install-time
  permission consent, enable/disable/remove, hot-reload etag, layout
  block mod:<name>, CLI mod list/check/enable/disable/remove/install.
  Offline Gallery catalog bundled in binary (34 original inspired-by
  entries: 10 layouts, 10 mods, 14 themes incl. light variants),
  one-click install/uninstall zero network/GitHub. Private GitLab/Azure
  sharing: herdingcats-pack export, import from private URL/local
  folder/zip/pack with permission+JS audit and explicit confirmation
  for risky packs; zip traversal + cloud metadata URLs refused.
  Playwright screenshots gallery/mod-panel (+svg); full vet+test,
  windows/linux cross-compile, node --check, zero double backslash.
  Live Pi/Windows/private-Git unverified (httptest stand-in).
- Layout files + office completion (2026-12-16): agent-editable
  window-tree JSON in HERDINGCATS_HOME/layouts/<name>.json
  (row/column/stack/block, weight/min_w/min_h, floating drawer, plain-text
  blocks only), built-ins classic/office-first/board/chat-focus/retro98
  installed on init without overwriting edits + layouts/README.md agent
  guide, API list/switch/active-etag/export/import(validate+clamp)/
  reset, invalid active falls back to classic with problems surfaced,
  hot-reload polling, header menu + Ctrl+Shift+L + theme-prompt switch,
  active persisted. Office: lounge social (nap/coffee/read/small talk),
  click-Bot card with inline needs-you actions, drag-to-swap seats
  persisted (desk_order), cafe/starship/cyberpunk/retro/holiday decor +
  room names, desk monitors (snippet/APPROVE?/screensaver), delegated
  helpers by parent desk. Playwright screenshots layout-switcher/
  office-card/office-lounge (+svg embeds); full go vet+test, windows/
  linux amd64 cross-compile, node --check, zero double backslash.
  Live Pi/Windows unverified (same as below).
- Artifacts + Bot Evaluation + Cost Center + Chief of Staff: versioned
  artifact library (auto-capture on completion, kind detection, preview/
  copy/download/diff/restore/handoff-to-Bot as new version, web 📦 tab +
  CLI), per-Bot eval cases/assertions with starter cases, history +
  regression warnings, share-pack cases+last-results (sanitized) and
  import 在本機驗證 before update, cost center (weekly quota, per-bot/
  model/project, 70/90% alerts, smart-routing apply, CSV; USD only
  provider/user-rate, measured vs estimate labeled), chief-of-staff +
  incident-doctor + meeting-assistant + pr-reviewer templates (17 Bots),
  ask --chief + ask-default + briefing snapshot. 98 tests pass;
  live Pi/Windows web UI unverified.
- Context management + Goal Mode: per bot+project segments, chat-header
  meter (Pi usage or labeled estimate, window from pi --list-models cache
  or configurable), 40/60/70 thresholds (trim/checkpoint/rotate+handoff
  injection), manual compact/rotate/temporary, five memory layers
  (personal never shared, project shared, team TEAM.md opt-in), session
  resume mapping + interrupted notices. Goal Mode web+CLI: criteria
  draft/edit, subtask plan, checkpoints, budget/time needs-you,
  no-progress notice, alternate-Bot retry once, evidence gates
  (command/diff/manual/result, never faked), pause/resume across
  restart, criterion-by-criterion report. 92 tests pass; real Pi usage
  fields + Windows web UI live-unverified.
- Team collaboration: web 團隊協作 room + CLI `team run/board/list/
  pause/resume/cancel/say/reassign`; rule-based DAG decomposition onto a
  shared task board, bounded parallel execution, dependency handoffs
  (summary/artifacts/evidence), SSE chat stream + history replay, @bot
  interjection (steer/constrain/add-task), reassign, coordinator
  synthesis + needs-you inbox for unresolved. Rails: fan-out/member/
  parallel caps, max rounds, duplicate detection, file-conflict
  serialization + worktree isolation + merge-review inbox, per-run
  budget pre-confirm. Race-detector clean on team tests; DEMO parallel
  labeled; live Pi parallel + cross-process control unverified/partial
  (pause/interject apply in-process; other-process CLI only records).
- Bot creation wizard + Bot home page: web 3-step wizard (zh-TW free-text
  describe + example chips -> rule-based draft: name/avatar emoji+color/
  tone 專業/親切/簡潔/幽默/SOUL/skills/tools/thinking/group/patrol+
  trigger suggestions default OFF -> 3-5 adaptive big-button interview,
  skippable defaults written into SOUL preferences -> preview card +
  editable soul + test-drive via async job path, DEMO-labeled) with
  duplicate-id 409+suggested suffix, clone + from-template; CLI
  `bot new` interactive/--yes. Home four zones （需要你決定/進行中/
  等待中/已規劃） web landing with 5s polling, inline approve/reject/
  answer/view-stream/cancel/retry/open-bot, 今日建議， recent
  completions, roster strip, project + AI-source banner, mobile
  single-column; CLI `home`/`status` text zones (+--json). Avatar
  emoji/color/tone persisted in bot.yaml metadata, tone synced to
  SOUL.md, shown on cards/home, editable via wizard + 🎨 頭像， carried
  in share packs. 80 tests pass; draft is rules-only (Pi refinement
  NOT wired — no structured-draft runtime hook exists), live
  Pi/Windows unverified.
- Bot growth pack: per-Bot SOUL.md/MEMORY.md/memory topics visible+editable
  (web 個性與記憶 + CLI bot memory/soul/feedback), rules-based candidate
  extraction from completed tasks + feedback (pending confirmation default,
  dedupe/supersede/undo, low-risk auto-save opt-in), relevant-memory prompt
  injection (redacted), share memory opt-in only (sanitized). Proactive
  read-only look-around （今日建議： stale branches/long-dirty/failed+flaky
  tasks/inbox backlog/failing triggers/stale worktrees/Jira due-soon),
  approve creates gated task, dismissal learning, daily schedule + quiet
  hours. Teach-once skills from successful tasks (draft/edit/approve,
  SKILL.md, attach, ask matching, run+inputs, stats, version history,
  sanitized share/import). (growth pack landed at 71 tests); live Pi/Jira/Windows unverified.
- Project binding + triggers: project add/list/use/pin/note/default,
  web header selector + projects tab, git/stack/README/AGENTS detection,
  cwd + worktree-default + truncated/redacted conventions injection,
  per-project defaults. Triggers file/schedule/jira/git/webhook with
  template vars, disabled-by-default, dry-run, cooldown/debounce
  (persisted baseline+pending, restart-safe), max/day, loop protection,
  inbox failures; watch + web/daemon polling. Tested with temp git
  repos, jira fixture, httptest webhook; live Jira/Windows tray unverified.
- Streaming replies + stuck detection: async web jobs + SSE
  (replay/heartbeat/token), defensive Pi delta/tool parsing, DEMO
  word-by-word streaming, CLI --stream (tty default), watchdog
  (idle/long-tool/long-total, patience fast/normal/patient) with
  inbox+chat notices and wait/steer/switch-bot/cheap-rerun/cancel
  actions, job persistence + interrupted-on-restart marking.
  Fake-Pi + httptest SSE tested; live Pi event shapes unverified.
- Existing-Pi reuse: detection (pi --list-models cached, settings
  defaults, models.json names/host only, auth.json provider names only,
  env key names only), wizard two-option choice (web + CLI), grouped
  model picker, selection in HerdingCats state only (Pi files untouched,
  test-asserted), runtime --provider/--model wiring, pi models command.
  Fake-pi fixture tested; live Pi unverified.
- v0.4 company LiteLLM setup wizard: web UI (welcome lead + Settings
  page) and `herdingcats setup` CLI; URL normalize, key only in Pi
  models.json (merge/backup/0600/masked), /v1/models test with zh-TW
  errors, model picker + cheap model + thinking, test message,
  doctor --online, Pi RPC --provider litellm wiring. Mock-LiteLLM
  httptest-tested; live Pi/company LiteLLM unverified.
- v0.3 original five: interrupt stack (checkpoint push/pop/resume,
  depth 5), trust ladder (supervised default, promote/demote/revoke,
  propose-only prompt+gate), evidence gate (diff/command/waiver,
  failing command fails task), budget guardrail (reported usage only)
  + cheap-first model routing, patrol Bots (silent unless anomaly).
- v0.3 local web UI: loopback+token server, zh-TW embedded UI,
  IME composition guard, @mention autocomplete, upload/attachments,
  inbox/tasks/health API (httptest-tested); Windows double-click +
  desktop shortcut (shortcut creation untested on real Windows).
- v0.3 ease-of-use: bare-command friendly home (auto-init, zh-TW/en,
  non-tty safe), ask auto-routing + auto-worktree, presets by job,
  no-management defaults, health, share/import-pack roundtrip, tour,
  friendly errors. Tested in v03_test.go + easy_test.go.
- v0.2 top-5 (Orca gap analysis): parallel worktree lifecycle
  (`run --worktree --repo`, `worktree list|show|cleanup`, dirty/unmerged
  cleanup refusal, invalid repo fails pre-task), review loop (`review`
  diff, `--note` same-Bot follow-up in same worktree, `--commit-message`
  draft), @mention handoff (group chat / message send / Bot replies,
  depth/cycle/fan-out/dedup enforced, self/unknown reported,
  source=mention), needs-you inbox (WaitingForHuman + approval messages
  + failed tasks, approve/reject/answer with valid transitions,
  HERDINGCATS_BELL), agent race (parallel goroutines, per-racer
  worktrees, comparison table, pick winner/losers). Tested in
  internal/core/v02_test.go against temp Git repos + DEMO runtime.
- CLI surface: init/doctor/version/home/status/tui; bot new/list/show/create
  (wizard+flags+from-description)/clone/validate/export/import/remove/
  install; group list/show/create/chat; chat/run; delegate; message
  list/send; task list/show/cancel/retry/fork/logs; worker list; host
  add/list/doctor/remove; registry add/list/search/sync; schedule
  create/list/pause/resume/run/history + daemon tick; memory
  add/search/list/export; usage; config show; report weekly; jira
  doctor/search; herdr/pi doctor. --json where sensible; exit codes 0/1/2.
- Exactly 17 built-in Bots + 6 Groups embedded, installed by init,
  substantive SOUL/AGENTS/examples each.
- Durable store: atomic JSON + .bak recovery + JSONL audit (redacted),
  task state machine with enforced transitions, idempotent message dedup,
  schedule duplicate prevention, delegation depth/cycle/fan-out limits.
- YAML-subset parser + credential-literal rejection; cron parser with
  timezone-aware next-run (Asia/Taipei default, embedded tzdata).
- Demo runtime (labeled, deterministic); Pi RPC client and Herdr adapter
  against fake fixtures; Jira Data Center client against mock server;
  Git registry local-folder scan/install + lock file; SSH -G parsing and
  BatchMode probe construction; secret redaction.
- Docs EN + zh-TW quick starts and 18 topic docs; install.sh/.ps1;
  cross-compiled windows/linux amd64 binaries with SHA256SUMS.

## Implemented, requires live integration validation
- Pi RPC against real Pi (prompt field name, event/usage shapes assumed
  from documented contract; defensive parsing).
- Herdr control (workspace/agent list/start/prompt) inside a real Herdr
  pane; interactive worker attach.
- Pi extension bridge registration API against installed Pi.
- SSH probe against a real remote host; Git registry clone/pull against a
  real remote (local folder path is tested).
- Jira against a real Data Center instance (mock-tested only).
- GitHub Actions workflow (prepared locally, not yet run).

## Partially implemented
- TUI: line-command dashboard, not full Bubble Tea UI (stdlib constraint).
- Bot creation from description: rule-based wizard draft, not Pi-assisted (no structured-draft Pi hook; draft states this).
- Group install from registry: manual copy + per-bot install.
- Weekly report: HerdingCats tasks + Git evidence; Pi/OpenCode activity
  adapters not yet (formats must be discovered from installed versions).
- Memory: token search, no FTS5/embeddings; context handoff policy
  documented, checkpoint tool exists, automation not wired.
- Registry: no tag/SHA pinning, rollback, or version compare yet.
- Acceptance verification: evidence gate implemented v0.3; richer
  configurable acceptance checks still next.
- Remote execution: host management/probe only; remote worker lifecycle
  and reconnect reconciliation not yet.
- v0.2 partials: demo runtime makes no file changes, so worktree diffs
  are empty until a real Pi worker edits files; review diff is plain
  text (no line-comment UI); inbox has terminal bell only (no Windows
  toast yet); race comparison is CLI table only.
- First-run wizard: init + doctor guidance, not a full interactive wizard.

## Not implemented
- SQLite storage (JSON store by decision D1), full Bubble Tea TUI,
  per-Bot concurrency enforcement, Jira writes, OS service installation for daemon, sandbox isolation
  (not claimed), provider capability discovery beyond Pi detection.

- v0.3 partials: trust propose-only is prompt-level + workflow gate, not
  sandbox; budget cannot enforce when Pi reports no usage; ask routing
  is keyword rules, not LLM intent; patrol jira-overdue needs real Jira
  config to validate; home screen choice prompt only on a real tty.
