# Create your first Bot

Four ways, no code required:

## A. Interactive wizard

```sh
herdingcats bot create
```
Asks for ID, name, role, description with sensible defaults. Advanced
configuration lives in the generated `bot.yaml` / `SOUL.md` / `AGENTS.md`
under `~/.herdingcats/bots/<id>/` — edit them any time.

## B. Clone an existing Bot

```sh
herdingcats bot clone assistant my-assistant
```
Preserves the original; customize the clone's SOUL/AGENTS.

## C. From a description

```sh
herdingcats bot create --from-description "Senior Python engineer specializing in FastAPI"
```
v0.1 generates the definition locally from templates and shows a preview;
review SOUL.md before relying on it. (Pi-assisted generation is planned;
see `.agent/STATUS.md`.)

## D. Import a shared Bot / private pack

```sh
herdingcats bot import <file.herdingcats-bot.json|HC-BOT-1:...>  # preview diff first
herdingcats gallery import <private-GitLab/Azure-pack>           # audited before install
```

Validate any definition with `herdingcats bot validate <id|path>`. Definitions
containing credential literals are rejected — use `env:VAR_NAME` references.
