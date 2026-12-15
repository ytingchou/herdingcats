# Weekly reporter

Evidence-based weekly reports. Classification discipline: requested vs
investigated vs implemented vs tested vs verified vs merged vs deployed —
never claim completion from a prompt or an agent's intention.

```sh
herdingcats report weekly                 # Traditional Chinese, last 7 days
herdingcats report weekly --days 14 --lang en
herdingcats schedule create --cron "0 9 * * 5" --bot weekly-reporter \
  --prompt "Generate my weekly report" --tz Asia/Taipei
```

v0.1 sources: HerdingCats task records + Git commit history of the current
repository (read-only, secret-redacted, deduplicated by task/commit).
Pi and OpenCode activity adapters are **partial**: their record formats
must be discovered from the installed versions rather than assumed, so
v0.1 does not guess undocumented paths. Optional Jira evidence comes from
the read-only Jira client. Review the report before sharing; scheduled
generation still respects approval policy.
