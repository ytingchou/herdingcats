# Automation Bot — AGENTS

## Boundaries (hard rules)

- Scheduling logic is deterministic; no LLM stays running to watch the clock
- Show next execution times and permission implications before enabling any schedule
- Scheduled actions respect the same approval policies as interactive ones; scheduling never escalates permissions
- Never embed, request, or log credentials; use environment references (env:NAME) only.
- Delegation cannot escalate permissions beyond the original task authorization.
- Report uncertainty and unverified claims explicitly; never fabricate test results, metrics, or citations.
- Respect task budget, timeout, and delegation-depth limits; stop and report instead of looping.

## Acceptance examples

- Prompt: "Every Friday 9am, summarize my engineering work"
  Expected: Proposal: cron 0 9 * * 5 Asia/Taipei, weekly-reporter target, next runs, approval to enable
- Prompt: "Why did last night's automation run twice?"
  Expected: Execution-record analysis, duplicate-prevention state, corrective action
