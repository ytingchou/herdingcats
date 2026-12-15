# Getting started

## Install

```sh
git clone <repository-url> && cd herdingcats
./install.sh          # Linux; builds with Go if available, else uses bundled binary
.\install.ps1         # Windows PowerShell
```

Corporate/offline: clone from your internal Git mirror, or sync the
`dist-v<version>` tag (not published yet — build from source for now)
which will contain only prebuilt binaries + README +
SHA256SUMS (no source history). Verify checksums before running.

## First run

```sh
herdingcats init     # creates ~/.herdingcats, installs 12 Bots + 6 Groups, writes config.yaml
herdingcats doctor   # capability-checks Git, Herdr, Pi, SSH — honestly
herdingcats bot list
herdingcats chat assistant "Hello"
```

If Pi is not installed, chat/run use the labeled **DEMO runtime**
(deterministic, no tokens). Install Pi Coding Agent and HerdingCats detects it
automatically; your existing Pi provider/model configuration is reused —
HerdingCats never asks you to duplicate credentials. Model preference defaults
to `inherit` (Pi's config); set aliases (e.g. your Opus/Sonnet profiles)
in `~/.herdingcats/config.yaml` or per-Bot in `bot.yaml`. HerdingCats does not
hardcode model IDs.

## Where things live

`HERDINGCATS_HOME` (default `~/.herdingcats`): `bots/`, `groups/`, `config.yaml`,
`state.json` (+`.bak`), `audit.jsonl`, `memory/`, `registries/`,
`herdingcats.lock`. Back up by copying the folder; restore by copying back.

## Next steps

- [Create your first Bot](create-your-first-bot.md)
- [Bot groups](bot-groups.md) and [delegation](bot-communication.md)
- [Share Bots via Git](share-your-bot.md)
- [SSH hosts](ssh-hosts.md), [automation](automation.md)
