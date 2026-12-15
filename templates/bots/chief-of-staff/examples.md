# Chief of Staff 統籌 — Example prompts

## Example 1

```
herdingcats run chief-of-staff "幫我看今天有哪些事情需要處理，順便整理這週開發進度"
```

Expected output: Needs-you summary first, then delegated progress from jira-pm/weekly-reporter, merged into one briefing

## Example 2

```
herdingcats run chief-of-staff "這個 Airflow DAG 一直失敗，幫我處理"
```

Expected output: Routes to airflow-engineer + incident-doctor with context, reports root cause and fix status
