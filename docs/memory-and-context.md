# Memory and context

A Bot feels persistent without one infinitely growing Pi session: durable
memory lives outside conversation history.

Scopes: global, project, bot, group, task. v0.1 storage: structured
records in `state.json` + human-editable Markdown append files under
`~/.herdingcats/memory/<scope>.md`; token/substring search (FTS5 arrives with
the SQLite migration; no vector database by design).

```sh
herdingcats memory add --scope project --title "API convention" "Errors use RFC 7807 problem details"
herdingcats memory search "problem details"
herdingcats memory list
herdingcats memory export memory-backup.md   # redacted
```

Context policy (tunable heuristics, documented not yet automated in v0.1):
45% context → eligible for checkpoint; 60% → prepare handoff; 75% → prefer
fresh session at a safe boundary. A handoff preserves objective,
constraints, completed/outstanding work, decisions, modified files, Git
refs, artifacts, test results, known errors, and next actions — not raw
conversation history. The Pi extension's `create_checkpoint` tool already
writes checkpoint memories for this flow.
