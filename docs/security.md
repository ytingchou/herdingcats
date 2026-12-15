# Security and privacy

- **No embedded credentials:** Bot/group/config validation rejects
  credential literals; use `env:VAR_NAME`. Provider credentials stay in
  Pi's configuration; SSH keys stay in your SSH setup; Jira token is
  env-only. HerdingCats stores none of them.
- **Redaction:** audit log, weekly reports, and memory export pass through
  secret-pattern redaction.
- **Registry safety:** installs preview skills/capabilities/permissions and
  never execute scripts from a downloaded registry. Zip import guards
  against path traversal.
- **Delegation:** depth/cycle/fan-out/dedup limits and permission
  non-escalation are enforced in code. Prompt instructions (SOUL/AGENTS)
  are advisory; code limits are the technical enforcement — HerdingCats does
  not claim sandbox isolation it does not implement.
- **SSH:** existing config/keys reused, host-key verification preserved,
  BatchMode probes only on explicit `host doctor`, no silent remote installs.
- **Local IPC:** v0.1 has no network listener; CLI/daemon coordinate via
  the local store with a best-effort lock file. A future daemon IPC will
  require authentication (Unix socket / named pipe / loopback token).
- **Honesty:** demo execution is labeled; unavailable usage is shown as
  unavailable; missing Herdr/Pi is reported, never simulated.
