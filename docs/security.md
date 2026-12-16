# Security and privacy

- **No embedded credentials:** Bot/group/config validation rejects
  credential literals; use `env:VAR_NAME`. Provider credentials stay in
  Pi's configuration; Jira token is
  env-only. HerdingCats stores none of them.
- **Redaction:** audit log, weekly reports, and memory export pass through
  secret-pattern redaction.
- **Pack safety:** Gallery/private-pack installs preview
  skills/capabilities/permissions and never execute scripts from a
  downloaded pack. Zip import guards against path traversal.
- **Delegation:** depth/cycle/fan-out/dedup limits and permission
  non-escalation are enforced in code. Prompt instructions (SOUL/AGENTS)
  are advisory; code limits are the technical enforcement — HerdingCats does
  not claim sandbox isolation it does not implement.
- **Local IPC / state concurrency:** CLI, web UI and watch
  coordinate via the local store. Write commands hold a cross-process
  lock file (owner token + heartbeat) for their whole run and fail
  clearly on contention instead of proceeding best-effort; read-only
  commands (`status`, `home`, …) take no lock. Long-running web/watch
  release the lock after load — every save then takes it briefly
  and three-way merges external on-disk changes, so a CLI edit made
  while the web UI is open is never clobbered. State writes are atomic
  (unique temp + fsync + rename) with `state.json.bak` as the previous
  good state; a corrupt/missing `state.json` recovers from the backup,
  and a `schema_version` newer than the binary supports refuses to
  load/save rather than downgrading data.
- **Honesty:** demo execution is labeled; unavailable usage is shown as
  unavailable; missing Herdr/Pi is reported, never simulated.

- **Share/export allowlist:** Bot export, team share packs and clone copy only `bot.yaml`/`SOUL.md`/`AGENTS.md`/
  `examples.md` through the sanitizing pipeline. Bot memory is **never**
  shared or imported (even with legacy opt-in flags), and credentials,
  scripts and other private files never travel. Import drops smuggled
  memory/credential/script entries; zip imports cap file count and
  per-file/total uncompressed size and reject symlinks/traversal.
- **SSRF:** pack import from URLs resolves DNS first and refuses
  loopback/private/link-local/metadata addresses, re-validating every
  redirect and pinning validated IPs. A private GitLab/Azure host works
  only with explicit confirmation **plus** an exact host allowlist
  (`--allow-private-host <host>` with `--yes`, web confirm dialog, or
  `HERDINGCATS_ALLOW_PRIVATE_HOSTS` — the env list alone never bypasses
  confirmation). Metadata endpoints are always refused.
- **MCP approval:** `destructiveHint` is honored; unknown verbs are
  default-denied (only exact read-verb first tokens, or `readOnlyHint`
  with no destructive token, skip approval). Approvals bind the exact
  arguments (hash), are single-use, expire in 30 minutes, and show
  redacted argument values. Omitting a Bot never means "human": the Pi
  extension must pass its Bot (validated server-side); only CLI/web
  internal paths may pass an explicit human flag. Stdio servers get a
  minimal environment plus declared `env`; SSE endpoints must stay
  same-origin; config display redacts command/args/URL.
- **Mods:** a mod cannot approve work it triggered itself; bridge calls
  are rate-limited per mod; disabled mods are neither mounted nor
  served; bridge messages require the exact iframe source and random
  ids; read permissions warn at install like action permissions.
- **Web:** constant-time token comparison, CSP + `nosniff`/
  `no-referrer`/`no-store` headers, `MaxBytesReader` body caps
  (upload 20MB). Toasts render via `textContent`; colors are validated
  before reaching CSS/canvas.
- **Files:** home is `0700`; state/audit/MCP config/memory are `0600`.
  Stored LiteLLM keys are only reused for the same host they were
  stored for.
