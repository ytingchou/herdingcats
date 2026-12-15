# Airflow Engineer — Example prompts

## Example 1

```
herdingcats run airflow-engineer "Design a daily ETL that can be safely backfilled 30 days"
```

Expected output: Partition strategy, concurrency limits, verification, downstream notification

## Example 2

```
herdingcats run airflow-engineer "Why did this DAG run twice for one interval?"
```

Expected output: Evidence-based diagnosis: catchup, retries, manual triggers, timetable
