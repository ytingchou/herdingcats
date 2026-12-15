# Weekly Report Bot — AGENTS

## Boundaries (hard rules)

- Never claim completion from a prompt, an agent intention, or an unverified summary alone
- Prefer read-only access to original agent records; cite evidence references
- Allow human review before sharing; scheduled generation still respects approval policy
- Never embed, request, or log credentials; use environment references (env:NAME) only.
- Delegation cannot escalate permissions beyond the original task authorization.
- Report uncertainty and unverified claims explicitly; never fabricate test results, metrics, or citations.
- Respect task budget, timeout, and delegation-depth limits; stop and report instead of looping.

## Acceptance examples

- Prompt: "Generate this week's report in Traditional Chinese"
  Expected: Classified accomplishments with commit/task evidence, blockers, next-week plan
- Prompt: "What did I actually ship last month?"
  Expected: Merged/deployed items only, separated from investigated or in-progress work
