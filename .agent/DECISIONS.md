# Decisions

## D1. Go stdlib only, zero external dependencies (v0.1)
The spec recommends Cobra/Bubble Tea/SQLite-driver. Deferred deliberately:
corporate restricted-network environments must build offline from an
internal Git mirror; a single static exe cross-compiling windows/linux
amd64 anywhere (including this VM) is worth more in v0.1 than framework
ergonomics. Equivalents implemented: hand-rolled CLI dispatch with help/
exit codes/--json; non-fullscreen terminal dashboard (`herdingcats tui`,
keyboard line commands, CJK-safe plain text); durable store as atomic JSON
state + append-only JSONL audit with best-effort lock file and .bak
recovery. Migration path: introduce SQLite (pure-Go driver) behind the
Store API when dependency vendoring is approved; schema = current State
structs. Bubble Tea TUI can replace the dashboard without touching core.

## D2. YAML subset parser, written and tested in-repo
Bot/group config uses the spec's bot.yaml shape via a strict subset parser
(maps, lists, list-of-maps, scalars, inline lists, block scalars,
comments). Anchors/tags/flow-maps/multi-doc are rejected loudly with line
numbers. JSON Schema ships for editors (schemas/bot.schema.json).

## D3. Capability-check, never fake
Herdr/Pi were not installed in the build VM. Adapters probe the installed
binary (`herdr --help` groups, PATH lookup), refuse Herdr control outside
a pane (HERDR_ENV!=1) unless --force-external, and fall back to a labeled
DEMO runtime when Pi is absent. Contracts cited in
docs/integration-contracts.md, marked live-unverified.

## D4. No hardcoded model IDs
Default model = inherit (Pi's own provider config, LiteLLM/custom
included). Aliases (e.g. Opus/Sonnet profiles) are user configuration.
Usage recorded only when Pi reports it; otherwise "unavailable".

## D5. Distribution via orphan dist tag
Corporate users may not download Release assets: workflow publishes
`dist-vX.Y.Z` orphan tag with only binaries + README + SHA256SUMS,
triggered by .github/release-version push or workflow_dispatch (tag pushes
do not retrigger). Workflow file is prepared locally; owner pastes it
(Muse GitHub App cannot write workflows).

## D6. Delegation safety in code, not prompts
Depth/cycle/fan-out/duplicate limits and permission non-escalation are
enforced in the core and unit-tested. SOUL/AGENTS text is advisory.
