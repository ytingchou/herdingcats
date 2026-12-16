# Jira Data Center integration

Target: **Jira Data Center** (not Cloud assumptions). Read-only by default.

The direct `herdingcats jira` CLI was removed in the convergence.
Jira is reached through **Jira triggers** (Web 自動化 page, or
`herdingcats trigger add --type jira`) and **MCP tools**; the read-only
client remains as the trigger engine.

```sh
export HERDINGCATS_JIRA_URL="https://jira.example.corp"
export HERDINGCATS_JIRA_TOKEN=<redacted>
herdingcats trigger add --name "Jira 逾期" --type jira \
  --condition "project = PROJ AND status != Done ORDER BY updated DESC" \
  --bot jira-pm --prompt "處理 {{ticket}} {{summary}}"
herdingcats watch                 # foreground polling (Ctrl+C to stop)
```

- JQL polling paginates (`startAt`/`maxResults`) until `total` is
  reached; first poll baselines existing tickets (no flood), later
  polls fire only on new/updated issues. Mock-server tested.
- Agile API availability and custom field IDs are never assumed or
  hardcoded — field mappings are configuration.
- Writes (create/update/comment/assign/transition/bulk) are **not
  enabled**. The design requires preview + human approval and
  per-issue results (bulk is not transactional). The `jira-pm` Bot
  drafts issue text and analysis; a human applies changes.
- Corporate TLS: uses the OS trust store via Go's default transport.
- Connection failures surface once per distinct error in the
  needs-you inbox instead of spamming every poll.
