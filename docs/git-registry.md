# Git-native Bot registry

Share Bots, groups, and skills through ordinary Git repositories — GitHub,
GitLab, internal mirrors, or a local folder. No central service.

Registry layout:

```
team-bots/
  registry.yaml        # optional metadata
  bots/<bot-id>/bot.yaml, SOUL.md, AGENTS.md, examples.md
  groups/<group-id>.yaml
  skills/  workflows/  examples/  README.md
```

```sh
herdingcats registry add team ~/team-bots            # local folder
herdingcats registry add team git@gitlab.corp:team/team-bots.git
herdingcats registry list
herdingcats registry search python
herdingcats registry sync team                       # git pull --ff-only
herdingcats bot install team/backend-engineer        # preview, then install + lock entry
```

Installs record `herdingcats.lock` (bot, version, registry, source) and never
execute scripts from the registry. Requested skills/capabilities/
permissions are shown before activation. Registry updates preserve your
personal credentials (none are stored), model preferences, memory,
conversation history, host mappings, and schedules — definitions and
personal data are separate trees. Version pinning by tag/SHA and rollback
are planned; v0.1 installs the registry's current checkout.
