# Bot configuration

A Bot is a folder: `bot.yaml` (machine-readable), `SOUL.md` (expertise and
working style), `AGENTS.md` (hard boundaries), `examples.md`, optional
`skills/` and `workflows/`.

```yaml
apiVersion: herdingcats/v1
kind: Bot
metadata:
  id: backend-engineer
  name: Backend Engineer
  version: 1.0.0
  description: "..."
spec:
  role: backend-engineer
  runtime:
    type: pi
    model: inherit        # or a configured alias; never a hardcoded provider secret
    thinking: medium
  instructions:
    soul: SOUL.md
    rules: AGENTS.md
  skills: [spring-boot, api-design, testing]
  execution:
    requiredCapabilities: [git, java, maven]
  memory: {enabled: true, scope: project}   # note: flow maps are NOT in the v0.1 YAML subset; use block style
  collaboration:
    enabled: true
    maxDelegationDepth: 3
  workers:
    maxConcurrency: 2
  permissions:
    read: allow
    write: workspace
    gitCommit: allow
    gitPush: ask
    externalWrite: ask
```

**YAML subset (v0.1):** indentation maps, lists (incl. list-of-maps),
scalars, quoted strings, inline lists `[a, b]`, block scalars `|`/`>`,
comments. Not supported: anchors/aliases, tags, flow maps `{..}`,
multi-document. Unsupported input errors loudly with line numbers.
JSON Schema for editors: `schemas/bot.schema.json`.

**Credentials are forbidden** in Bot definitions (shared via Git).
Validation rejects non-empty literals under credential-like keys
(`api_key`, `token`, `password`, `secret`, …); use `env:VAR_NAME`.
