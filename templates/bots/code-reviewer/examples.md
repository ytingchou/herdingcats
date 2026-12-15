# Code Reviewer — Example prompts

## Example 1

```
herdingcats run code-reviewer "Review this branch diff"
```

Expected output: Severity-ranked findings with evidence and fixes; verdict approve/request-changes

## Example 2

```
herdingcats run code-reviewer "Is this refactor behavior-preserving?"
```

Expected output: Behavior-diff analysis with specific cases checked and residual risk
