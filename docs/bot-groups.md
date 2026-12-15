# Bot Groups

A group is one YAML file in `~/.herdingcats/groups/`:

```yaml
apiVersion: herdingcats/v1
kind: BotGroup
metadata:
  id: engineering-team
  name: Engineering Team
spec:
  coordinator: architect
  members: [architect, uiux-designer, frontend-engineer, python-engineer,
            java-engineer, code-reviewer, verification-engineer]
  collaboration:
    maxConcurrentWorkers: 4
    maxDelegationDepth: 3
    maxTaskRetries: 2
```

Built-ins: engineering-team, python-fullstack-team, java-fullstack-team,
data-engineering-team, project-management-team, design-quality-team.

```sh
herdingcats group list
herdingcats group show engineering-team
herdingcats group chat engineering-team "Design a paginated orders API"
herdingcats group create --id my-team --name "My Team" --members architect,python-engineer
```

`group chat` runs the coordinator with group context; the coordinator (or
you) delegates to members with `herdingcats delegate`. Collaboration patterns:
direct conversation, coordinator-driven, peer-to-peer delegation, and
scheduled deterministic workflows. All delegated tasks, messages, and
results are inspectable (`task list/show`, `message list`).
