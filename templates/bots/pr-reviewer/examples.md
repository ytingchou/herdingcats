# PR Reviewer — Example prompts

## Example 1

```
herdingcats run pr-reviewer "Review 這個 PR 的 diff，找問題"
```

Expected output: Ranked findings with file:line, must-fix first, unverified areas stated

## Example 2

```
herdingcats run pr-reviewer "這個 MR 改了 DB schema，風險在哪？"
```

Expected output: Migration/compat/rollback risk analysis with evidence
