# Share your Bot with coworkers

1. Create or clone: `herdingcats bot clone assistant my-assistant`, then edit
   `~/.herdingcats/bots/my-assistant/SOUL.md` and `AGENTS.md`.
2. Validate: `herdingcats bot validate my-assistant`
   (credential literals are rejected — safe to share).
3. Export a sanitized share file, or commit the export to a private repo:

```sh
herdingcats bot share my-assistant                    # sanitized file + redaction report
# or: herdingcats bot export my-assistant my-assistant.zip
```

4. Coworkers import (preview diff, then create/update with backup):

```sh
herdingcats bot import <file.herdingcats-bot.json|HC-BOT-1:...>
# Gallery packs via private GitLab/Azure:
herdingcats gallery import <private-pack-url-or-folder>
```

Keep personal data out of the shared definition: no hostnames, usernames,
project paths, credentials, or memory. Those live in each engineer's own
`~/.herdingcats` and are preserved across share-pack updates.
