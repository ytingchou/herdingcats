# Test results — v0.1.0 (2026-12-15, Linux VM, Go 1.27.5)

Herdr and Pi are NOT installed in this VM; doctor output below shows the
honest capability check. Fake-fixture tests cover the Pi RPC and Herdr
probe contracts; live validation is pending (STATUS.md).

## Automated

```
$ go vet ./...            # clean
$ go test ./...
?   herdingcats/cmd/herdingcats   [no test files]
ok  herdingcats/internal/core
?   herdingcats/templates     [no test files]
```

Coverage areas: YAML parse/invalid, credential rejection, task
transitions, cron next-run + timezone, store persistence + .bak recovery,
message dedup, schedule duplicate prevention, delegation cycle/depth/
fan-out/duplicate, redaction, 12 bots + 6 groups install, registry local
scan, Herdr outside-pane refusal + agent-name validation, SSH command
safety, fake Pi RPC (text + usage), fake Herdr probe, Jira mock pagination.

## Cross-compile (scripts/build.sh v0.1.0)

- dist/herdingcats-linux-amd64 — 8,069,280 bytes —
  sha256 beb7b412ac7240dae199d98442acd89dc0ddb6fd3df49cd7743149faac949fea
- dist/herdingcats-windows-amd64.exe — 8,329,216 bytes —
  sha256 7a2d4b371e52bc06d3742c4f08c7c7ce1d40b46daafbb9367232c5d57b47b5ce

## Smoke demo (temp HERDINGCATS_HOME, real output)

```
$ herdingcats init
HerdingCats home: /tmp/tmp.mp9LEhFl4L/herdingcats-home
Installed Bots: 12, Bot Groups: 6
Next: herdingcats doctor   then   herdingcats chat assistant "Hello"

$ herdingcats doctor
HerdingCats 0.1.0 on linux/amd64
Home: /tmp/tmp.mp9LEhFl4L/herdingcats-home (bots=12 groups=6)
git      ok /usr/bin/git (git version 2.43.0) 
herdr    NOT FOUND not found in PATH [not inside Herdr pane: control commands refused without --force-external]
pi       NOT FOUND not found in PATH
ssh      ok /usr/bin/ssh 
Pi not detected: chat/run use the labeled DEMO runtime (no tokens). Install Pi to enable real execution.
Herdr not detected: interactive workers unavailable; headless/demo still work.

$ herdingcats bot list
airflow-engineer         Airflow Engineer             model=inherit skills=airflow,dag-design,data-quality,scheduling
architect                Software Architect           model=inherit skills=system-design,api-design,database-design,adr,mermaid
assistant                General Assistant            model=inherit skills=writing,translation,summarization,brainstorming,research
automation               Automation Bot               model=inherit skills=scheduling,cron,reminders,workflow-automation
code-reviewer            Code Reviewer                model=inherit skills=code-review,security-review,regression-analysis
frontend-engineer        Frontend Engineer            model=inherit skills=react,nextjs,typescript,tailwind,frontend-testing
java-engineer            Java Backend Engineer        model=inherit skills=java,spring-boot,jpa,maven,junit
jira-pm                  Jira Project Manager         model=inherit skills=jira,jql,sprint-planning,backlog-refinement
python-engineer          Python Backend Engineer      model=inherit skills=python,fastapi,pydantic,sqlalchemy,pytest
uiux-designer            UI/UX Designer               model=inherit skills=ux-design,design-systems,accessibility,wireframing
verification-engineer    Verification Engineer        model=inherit skills=test-planning,acceptance-testing,e2e,contract-testing
weekly-reporter          Weekly Report Bot            model=inherit skills=weekly-report,activity-analysis,git-history
(12 bots)

$ herdingcats group list
data-engineering-team        Data Engineering Team        coordinator=architect members=architect,python-engineer,airflow-engineer,verification-engineer
design-quality-team          Design and Quality Team      coordinator=uiux-designer members=uiux-designer,frontend-engineer,code-reviewer,verification-engineer
engineering-team             Engineering Team             coordinator=architect members=architect,uiux-designer,frontend-engineer,python-engineer,java-engineer,code-reviewer,verification-engineer
java-fullstack-team          Java Full-Stack Team         coordinator=architect members=architect,uiux-designer,frontend-engineer,java-engineer,verification-engineer,code-reviewer
project-management-team      Project Management Team      coordinator=jira-pm members=jira-pm,weekly-reporter,automation,assistant
python-fullstack-team        Python Full-Stack Team       coordinator=architect members=architect,uiux-designer,frontend-engineer,python-engineer,verification-engineer,code-reviewer
(6 groups)

$ herdingcats run assistant "Plan my week"
[task task-1797323401-0001 | bot assistant | Completed]
[DEMO runtime — Pi not used, no model tokens consumed]
Bot: General Assistant (assistant, role: general-assistant)
Objective: Plan my week

Demo execution plan:
1. Interpret the objective against the Bot's SOUL.md/AGENTS.md boundaries.
2. Gather evidence (files, Git, tools) before acting.
3. Execute the smallest complete slice; delegate to other Bots when useful.
4. Verify against acceptance criteria and report evidence.

This is a deterministic offline demonstration. Install Pi Coding Agent and
re-run to execute with a real model; HerdingCats will detect it automatically
(herdingcats doctor). Task history, delegation, and scheduling work identically
in demo mode so you can evaluate the workflow without consuming tokens.

$ herdingcats run architect "Design a paginated orders API" --json (task id captured)
{
  "id": "task-1797323401-0003",
  "root_id": "task-1797323401-0003",
  "bot_id": "architect",
  "objective": "Design a paginated orders API",
  "status": "Completed",
  "attempts": 1,
  "depth": 0,
  "chain": [
    "architect"
  ],
  "worker_id": "worker-1797323401-0004",
  "model": "inherit",
  "result": "[DEMO runtime — Pi not used, no model tokens consumed]\nBot: Software Architect (architect, role: software-architect)\nObjective: Design a paginated orders API\n\nDemo execution plan:\n1. Interpret the objective against the Bot's SOUL.md/AGENTS.md boundaries.\n2. Gather evidence (files, 

$ herdingcats delegate --from architect --to code-reviewer --task task-1797323401-0003 "Review the design"
[delegated architect -> code-reviewer | child task task-1797323401-0005 | Completed]
[DEMO runtime — Pi not used, no model tokens consumed]
Bot: Code Reviewer (code-reviewer, role: code-reviewer)
Objective: Review the design

Demo execution plan:
1. Interpret the objective against the Bot's SOUL.md/AGENTS.md boundaries.
2. Gather evidence (files, Git, tools) before acting.

$ herdingcats delegate cycle attempt (code-reviewer -> architect) — must be refused
error: circular delegation detected: architect already in chain [architect code-reviewer]
(refused as expected, exit 1)

$ herdingcats task list
task-1797323401-0001 [Completed] bot=assistant depth=0 Plan my week
task-1797323401-0003 [Completed] bot=architect depth=0 Design a paginated orders API
task-1797323401-0005 [Completed] bot=code-reviewer depth=1 Review the design

$ herdingcats message list
msg-1797323401-0006 [delegate] architect -> code-reviewer task=task-1797323401-0005 Review the design
msg-1797323401-0008 [complete] code-reviewer ->  task=task-1797323401-0005 Task task-1797323401-0005 Completed

$ herdingcats schedule create --cron "0 9 * * 5" --bot weekly-reporter --prompt "Summarize my week"
created schedule sched-1797323401-0009 (weekly-reporter schedule) cron="0 9 * * 5" tz=Asia/Taipei bot=weekly-reporter
  next run 1: 2026-12-18 09:00 Fri CST
  next run 2: 2026-12-25 09:00 Fri CST
  next run 3: 2027-01-01 09:00 Fri CST
Run the scheduler with: herdingcats daemon   (or herdingcats schedule run sched-1797323401-0009)

$ herdingcats schedule list
sched-1797323401-0009 [enabled] "0 9 * * 5" tz=Asia/Taipei bot=weekly-reporter next=2026-12-18 09:00 +0800 prompt=Summarize my week

$ herdingcats bot create --from-description "Senior Python engineer specializing in FastAPI"
Generated Bot proposal from description (local template generation; review before use):
  id=senior-python-engineer-specializing name=Senior Python Engineer Specializing role=custom
  description: Senior Python engineer specializing in FastAPI
created bot senior-python-engineer-specializing at /tmp/tmp.mp9LEhFl4L/herdingcats-home/bots/senior-python-engineer-specializing
Try: herdingcats chat senior-python-engineer-specializing "Hello"

$ herdingcats registry add example ./examples/team-registry && registry search && bot install example/release-manager
added registry example (local) with 1 bots; no scripts were executed
example/release-manager  Release Manager — Coordinates releases: changelog, version bump, tag checklist, rollback…
Install preview: example/release-manager (Release Manager) v1.0.0
  skills: release-engineering, changelog
  required capabilities: git
  permissions: map[externalWrite:ask gitCommit:ask gitPush:ask read:allow write:workspace]
installed bot release-manager from registry example (no scripts executed; personal memory/config untouched)

$ herdingcats memory add/search
memory mem-1797323401-0010 saved (scope=project)
mem-1797323401-0010 [project/] API convention — Errors use RFC 7807 problem details

$ herdingcats usage
Tasks: 3 (measured by Pi: 0, usage unavailable: 3)
Tokens/cost: unavailable (no Pi-measured tasks yet; HerdingCats does not fabricate usage)
  architect                1 tasks
  assistant                1 tasks
  code-reviewer            1 tasks

$ herdingcats report weekly | head -20
# 週報 (2026-12-08 ~ 2026-12-15)

## 已完成（有任務證據） (3)
- [assistant] Plan my week
- [architect] Design a paginated orders API
- [code-reviewer] Review the design

## 進行中 (0)

## 失敗/取消（需關注） (0)

## Git 提交證據（目前目錄）
（此目錄無 Git 歷史或期間內無提交）

> 分類原則：僅依任務/提交證據列為完成；未驗證者不宣稱完成。Pi/OpenCode 活動紀錄介接為 v0.1 部分實作，見 docs/weekly-reporter.md。

$ echo q | herdingcats tui
================================================================
 HerdingCats 0.1.0 — dashboard
 Bots 14 | Groups 6 | Tasks 3 map[Completed:3]
 Workers 3 | Hosts 0 | Schedules 1 | Messages 2
 Pi: not detected (demo/headless fallback) | Herdr: not detected (demo/headless fallback)
----------------------------------------------------------------
 Commands: bots | groups | tasks | schedules | doctor | chat <bot> <msg> | q
herdingcats> 
$ herdingcats status
Home: /tmp/tmp.mp9LEhFl4L/herdingcats-home
Bots: 14  Groups: 6  Hosts: 0  Schedules: 1
Tasks: 3 map[Completed:3]  Workers: 3  Messages: 2
```
