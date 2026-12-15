# Jira Data Center integration

Target: **Jira Data Center** (not Cloud assumptions). Read-only by default.

```sh
export HERDINGCATS_JIRA_URL="https://jira.example.corp"
export HERDINGCATS_JIRA_TOKEN="<personal access token>"   # env only, never stored
herdingcats jira doctor                 # GET /rest/api/2/serverInfo capability discovery
herdingcats jira search "project = PROJ AND status != Done ORDER BY updated DESC"
```

- Capability discovery first (`serverInfo`); Agile API availability and
  custom field IDs are never assumed or hardcoded — field mappings are
  configuration.
- JQL search paginates (`startAt`/`maxResults`) until `total` is reached;
  mock-server tested.
- Writes (create/update/comment/assign/transition/bulk) are **not enabled
  in v0.1**. The design requires preview + human approval and per-issue
  results (bulk is not transactional). The `jira-pm` Bot drafts issue text
  and analysis; a human applies changes.
- Corporate TLS: uses the OS trust store via Go's default transport.
