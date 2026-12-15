# AGENTS.md — HerdingCats development rules

Read `.agent/STATUS.md` and `.agent/NEXT.md` before starting work.
Read `docs/integration-contracts.md` before touching Herdr/Pi integration.

## Hard rules

- Never invent Herdr/Pi CLI flags, protocol fields, or APIs. Verify against
  the installed binary (`--help`), official docs, or type definitions.
  Capability-check and degrade gracefully; never fake integration success.
- Stdlib-only Go (see `.agent/DECISIONS.md`) until a decision record says
  otherwise. Zero external dependencies keeps corporate offline builds and
  Windows/Linux cross-compilation working.
- Bot/group definitions must never contain credentials; validation rejects
  credential literals. Provider credentials stay in Pi's own configuration.
- Delegation limits (depth/cycle/fan-out/dedup) are enforced in code.
- Demo/fake execution is always labeled DEMO. Usage metrics that are
  unavailable are displayed as unavailable, never fabricated.
- Every user-facing feature updates docs, help text, examples, and tests.
- Run `go test ./...` and `go vet ./...`; cross-compile windows+linux
  before claiming a release is ready. Report unverified live integrations
  honestly in `.agent/STATUS.md`.
- Do not push branches/tags or publish artifacts without repository
  authorization.

## Agent skill

`skills/herdingcats/SKILL.md` (mirrored at `.pi/skills/herdingcats/SKILL.md`)
teaches Pi/OpenCode/any coding agent how to interact with HerdingCats.
Keep both copies identical and update them when CLI/API/Bot formats change.
Install instructions: `docs/agent-skill.zh-TW.md`.
