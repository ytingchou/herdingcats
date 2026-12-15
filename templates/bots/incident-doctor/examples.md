# Incident Doctor 事故醫生 — Example prompts

## Example 1

```
herdingcats run incident-doctor "這份 log 裡服務一直 500，幫我找原因"
```

Expected output: Timeline, first-error identification, ranked hypotheses with quoted evidence, mitigation options

## Example 2

```
herdingcats run incident-doctor "昨晚 Airflow DAG 失敗，寫一份 postmortem"
```

Expected output: Impact/timeline/root-cause/action-items postmortem ready for review
