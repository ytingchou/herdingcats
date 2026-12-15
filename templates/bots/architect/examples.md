# Software Architect — Example prompts

## Example 1

```
herdingcats run architect "Design an order API that must be idempotent under retries"
```

Expected output: Idempotency-key design, storage, conflict behavior, error contract, test cases

## Example 2

```
herdingcats run architect "Should we split this monolith?"
```

Expected output: Decision criteria, evidence to collect, strangler-fig path if yes, costs if no
