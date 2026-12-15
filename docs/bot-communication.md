# Bot-to-Bot communication

Durable message bus + task delegation, enforced in code:

```sh
herdingcats run architect "Design the orders API"     # -> task id
herdingcats delegate --from architect --to code-reviewer --task <id> "Review the design"
herdingcats message send --from architect --to python-engineer "API contract is ready"
herdingcats message list
herdingcats task list
```

Protections (all tested):
- **Depth limit** (default 3, per-Bot configurable)
- **Cycle detection** via the delegation chain of Bot IDs
- **Fan-out limit** per root task (default 10)
- **Duplicate suppression** via message dedup keys (same parent+target+
  objective cannot delegate twice)
- **Permission non-escalation**: child tasks inherit the original
  authorization; scheduling/delegation never raises permissions

Inside Pi, the `pi-herdingcats` extension exposes `delegate_task`,
`send_message`, `list_bots`, `request_review`, etc., shelling to the CLI
so the same limits apply. The originating Bot can keep working or wait
without burning tokens; the target Bot activates on demand.
