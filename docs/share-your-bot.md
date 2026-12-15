# Share your Bot with coworkers

1. Create or clone: `herdingcats bot clone assistant my-assistant`, then edit
   `~/.herdingcats/bots/my-assistant/SOUL.md` and `AGENTS.md`.
2. Validate: `herdingcats bot validate my-assistant`
   (credential literals are rejected — safe to share).
3. Export or commit to a team registry:

```sh
herdingcats bot export my-assistant ./team-bots/bots   # folder layout for Git
# or: herdingcats bot export my-assistant my-assistant.zip
cd team-bots && git add bots/my-assistant && git commit -m "Add my-assistant" && git push
```

4. Coworkers install:

```sh
herdingcats registry add team <git-url>
herdingcats bot install team/my-assistant
```

Keep personal data out of the shared definition: no hostnames, usernames,
project paths, credentials, or memory. Those live in each engineer's own
`~/.herdingcats` and are preserved across registry updates.
