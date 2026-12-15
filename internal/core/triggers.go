package core

// Triggers: file change / schedule / Jira / git / webhook -> Bot task.
// Safety: created disabled by default, dry-run test, cooldown + debounce,
// max runs/day, loop protection (baseline refreshed after a run so
// trigger-caused changes don't retrigger), budget+trust gates still apply,
// failures land in the inbox. Triggers run while `herdingcats watch` or
// the web UI is open (honest note in UI/docs; no OS service claimed).

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type triggerEngine struct {
	mu        sync.Mutex
	snapshots map[string]map[string]string // triggerID -> relpath -> sig
	pending   map[string]pendingChange
	running   map[string]bool
	sem       chan struct{}
}

type pendingChange struct {
	files []string
	since time.Time
}

func (a *app) engine() *triggerEngine {
	a.trigMu.Lock()
	defer a.trigMu.Unlock()
	if a.trig == nil {
		a.trig = &triggerEngine{
			snapshots: map[string]map[string]string{},
			pending:   map[string]pendingChange{},
			running:   map[string]bool{},
			sem:       make(chan struct{}, 2), // max concurrent trigger tasks
		}
	}
	return a.trig
}

func (a *app) findTrigger(idOrName string) *Trigger {
	for _, t := range a.store.State.Triggers {
		if t.ID == idOrName || t.Name == idOrName || strings.HasPrefix(t.ID, idOrName) {
			return t
		}
	}
	return nil
}

func renderTemplate(tmpl string, vars map[string]string) string {
	out := tmpl
	for k, v := range vars {
		out = strings.ReplaceAll(out, "{{"+k+"}}", v)
	}
	return out
}

// createTrigger validates and stores a trigger (disabled unless enable).
func (a *app) createTrigger(t *Trigger, enable bool) (*Trigger, string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if t.Name == "" {
		return nil, "", fmt.Errorf("觸發器要有名字（例如「改了就跑測試」）")
	}
	switch t.Type {
	case "file", "schedule", "jira", "git", "webhook":
	default:
		return nil, "", fmt.Errorf("觸發器類型只能是 file（檔案變更）/ schedule（排程）/ jira / git / webhook")
	}
	if strings.TrimSpace(t.Prompt) == "" {
		return nil, "", fmt.Errorf("觸發器要寫交給 Bot 的任務內容（可用 {{file}} {{ticket}} {{branch}} 變數）")
	}
	if t.BotID == "" && t.GroupID == "" {
		return nil, "", fmt.Errorf("觸發器要指定交給哪位 Bot 或哪個團隊")
	}
	if t.BotID != "" {
		if _, err := FindBot(a.store.Home, t.BotID); err != nil {
			return nil, "", err
		}
	}
	if t.GroupID != "" {
		if _, err := FindGroup(a.store.Home, t.GroupID); err != nil {
			return nil, "", err
		}
	}
	if t.ProjectID != "" && a.findProject(t.ProjectID) == nil {
		// allow name lookup
		if p := a.findProject(t.ProjectID); p != nil {
			t.ProjectID = p.ID
		} else {
			return nil, "", fmt.Errorf("找不到專案 %q（先 project add 綁定）", t.ProjectID)
		}
	}
	if (t.Type == "file" || t.Type == "git") && t.ProjectID == "" {
		if p := a.currentProject(); p != nil {
			t.ProjectID = p.ID
		} else {
			return nil, "", fmt.Errorf("檔案/Git 觸發器需要專案：先 project add <路徑>，或指定 --project")
		}
	}
	if t.Type == "schedule" {
		if t.Cron == "" {
			return nil, "", fmt.Errorf("排程觸發器要填 cron（例如每天早上 9 點：0 9 * * *）")
		}
		c, err := ParseCron(t.Cron)
		if err != nil {
			return nil, "", err
		}
		if t.Timezone == "" {
			t.Timezone = "Asia/Taipei"
		}
		loc, err := LoadTZ(t.Timezone)
		if err != nil {
			return nil, "", fmt.Errorf("時區看不懂：%s", t.Timezone)
		}
		t.NextRun = c.Next(time.Now(), loc)
		t.Condition = t.Cron + " " + t.Timezone
	}
	if t.CooldownSec <= 0 {
		t.CooldownSec = 300
	}
	if t.DebounceSec < 0 {
		t.DebounceSec = 0 // explicit 0 via CLI sentinel -1
	} else if t.Type == "file" && t.DebounceSec == 0 {
		t.DebounceSec = 3
	}
	if t.MaxRunsPerDay <= 0 {
		t.MaxRunsPerDay = 20
	}
	t.ID = a.store.NextID("trig")
	t.CreatedAt = time.Now()
	t.Enabled = enable // default disabled: user enables explicitly
	plainToken := ""
	if t.Type == "webhook" {
		b := make([]byte, 16)
		rand.Read(b)
		plainToken = hex.EncodeToString(b)
		sum := sha256.Sum256([]byte(plainToken))
		t.WebhookTokenHash = hex.EncodeToString(sum[:])
	}
	a.store.State.Triggers = append(a.store.State.Triggers, t)
	a.store.Audit("trigger.create", t.ID+" "+t.Type+" "+t.Name)
	a.store.Save()
	return t, plainToken, nil
}

func (a *app) triggerRunsToday(t *Trigger, now time.Time) int {
	n := 0
	for _, r := range a.store.State.TriggerRuns {
		if r.TriggerID == t.ID && (r.Status == "completed" || r.Status == "failed") &&
			r.CreatedAt.Year() == now.Year() && r.CreatedAt.YearDay() == now.YearDay() {
			n++
		}
	}
	return n
}

// recordTriggerRun locks a.mu itself and returns a snapshot.
func (a *app) recordTriggerRun(t *Trigger, status, reason, taskID, detail string, vars map[string]string) *TriggerRun {
	a.mu.Lock()
	defer a.mu.Unlock()
	r := &TriggerRun{ID: a.store.NextID("trun"), TriggerID: t.ID, Status: status,
		Reason: reason, TaskID: taskID, Detail: detail, Vars: vars, CreatedAt: time.Now()}
	a.store.State.TriggerRuns = append(a.store.State.TriggerRuns, r)
	if len(a.store.State.TriggerRuns) > 500 {
		a.store.State.TriggerRuns = a.store.State.TriggerRuns[len(a.store.State.TriggerRuns)-500:]
	}
	a.store.Save()
	return deepCopy(r)
}

// fireTrigger runs one trigger task (or dry-run preview). Enforces
// cooldown, max/day, max-concurrent; failures go to inbox. Locking:
// state checks/updates take a.mu in short segments; bot lookup and
// task execution run unlocked. eng.mu and a.mu are never held at the
// same time (lock-ordering rule for this file).
func (a *app) fireTrigger(t *Trigger, reason string, vars map[string]string, dryRun bool) (*TriggerRun, error) {
	now := time.Now()
	if vars == nil {
		vars = map[string]string{}
	}
	a.mu.Lock()
	if p := a.findProject(t.ProjectID); p != nil {
		vars["project"] = p.Name
	}
	vars["event"] = reason
	prompt := renderTemplate(t.Prompt, vars)
	cooldown, maxPerDay := t.CooldownSec, t.MaxRunsPerDay
	lastRun := t.LastRunAt
	runsToday := a.triggerRunsToday(t, now)
	a.mu.Unlock()
	if dryRun {
		r := a.recordTriggerRun(t, "dry-run", reason, "", "（試跑，不會真的派工）"+prompt, vars)
		return r, nil
	}
	if !lastRun.IsZero() && now.Sub(lastRun) < time.Duration(cooldown)*time.Second {
		return a.recordTriggerRun(t, "skipped", reason, "",
			fmt.Sprintf("冷卻中（%d 秒內只跑一次），這次先跳過", cooldown), vars), nil
	}
	if runsToday >= maxPerDay {
		return a.recordTriggerRun(t, "skipped", reason, "",
			fmt.Sprintf("已達每日上限 %d 次，明天再跑", maxPerDay), vars), nil
	}
	eng := a.engine()
	eng.mu.Lock()
	if eng.running[t.ID] {
		eng.mu.Unlock()
		return a.recordTriggerRun(t, "skipped", reason, "", "上一次還在跑，先跳過（防迴圈）", vars), nil
	}
	eng.running[t.ID] = true
	eng.mu.Unlock()
	defer func() {
		eng.mu.Lock()
		delete(eng.running, t.ID)
		eng.mu.Unlock()
	}()
	select {
	case eng.sem <- struct{}{}:
		defer func() { <-eng.sem }()
	default:
		return a.recordTriggerRun(t, "skipped", reason, "", "同時跑的觸發任務已達上限，先跳過", vars), nil
	}

	a.mu.Lock()
	botID, groupID, trigType, projectID := t.BotID, t.GroupID, t.Type, t.ProjectID
	a.mu.Unlock()
	if groupID != "" {
		g, err := FindGroup(a.store.Home, groupID)
		if err != nil {
			return a.failTrigger(t, reason, vars, err)
		}
		botID = g.Coordinator
	}
	bot, err := FindBot(a.store.Home, botID)
	if err != nil {
		return a.failTrigger(t, reason, vars, err)
	}
	a.mu.Lock()
	t.LastRunAt = now
	a.store.Save()
	a.mu.Unlock()
	task, runErr := a.executeTaskOpts(bot, prompt, nil, groupID, execOptions{
		source: "trigger", projectID: projectID,
		useCurrentProject: projectID == "", route: "cheap-first"})
	// Loop protection: absorb changes the Bot itself just made.
	if trigType == "file" {
		a.mu.Lock()
		var projPath string
		if p := a.findProject(projectID); p != nil {
			projPath = p.Path
		}
		trigSnap := deepCopy(t)
		a.mu.Unlock()
		if projPath != "" {
			snap := snapshotTriggerFiles(projPath, trigSnap) // walk unlocked
			eng.mu.Lock()
			eng.snapshots[t.ID] = snap
			delete(eng.pending, t.ID)
			eng.mu.Unlock()
			a.mu.Lock()
			t.FileSnapshot = snap
			a.store.Save()
			a.mu.Unlock()
		}
	}
	if runErr != nil || task == nil || task.Status == "Failed" {
		msg := errString(runErr)
		if task != nil && task.Error != "" {
			msg = task.Error
		}
		a.mu.Lock()
		t.LastResult, t.LastError = "failed", msg
		a.mu.Unlock()
		r := a.recordTriggerRun(t, "failed", reason, taskIDOf(task), msg, vars)
		a.mu.Lock()
		a.addInboxItem(&InboxItem{Kind: "trigger", BotID: botID, TaskID: taskIDOf(task),
			Title: "觸發器「" + t.Name + "」失敗", Body: msg,
			SourceKey: "trigger:" + r.ID})
		a.store.Save()
		a.mu.Unlock()
		return r, nil
	}
	a.mu.Lock()
	t.LastResult, t.LastError = "completed", ""
	a.mu.Unlock()
	r := a.recordTriggerRun(t, "completed", reason, task.ID,
		"任務 "+task.ID+" ["+task.Status+"]", vars)
	a.store.Audit("trigger.fire", t.ID+" "+reason+" task="+task.ID)
	return r, nil
}

func taskIDOf(t *Task) string {
	if t == nil {
		return ""
	}
	return t.ID
}

func (a *app) failTrigger(t *Trigger, reason string, vars map[string]string, err error) (*TriggerRun, error) {
	a.mu.Lock()
	t.LastResult, t.LastError = "failed", err.Error()
	name := t.Name
	a.mu.Unlock()
	r := a.recordTriggerRun(t, "failed", reason, "", err.Error(), vars)
	a.mu.Lock()
	a.addInboxItem(&InboxItem{Kind: "trigger", Title: "觸發器「" + name + "」失敗",
		Body: err.Error(), SourceKey: "trigger:" + r.ID})
	a.store.Save()
	a.mu.Unlock()
	return r, nil
}

// --- file watcher (poll-based, stdlib) ---

var ignoredDirs = map[string]bool{
	".git": true, "node_modules": true, "dist": true, "build": true,
	"target": true, ".next": true, "__pycache__": true, ".idea": true,
	"vendor": true, ".herdingcats": true,
}

func matchAny(patterns []string, rel string) bool {
	for _, pat := range patterns {
		pat = filepath.ToSlash(strings.TrimSpace(pat))
		if pat == "" {
			continue
		}
		if ok, _ := filepath.Match(pat, rel); ok {
			return true
		}
		if ok, _ := filepath.Match(pat, filepath.Base(rel)); ok {
			return true
		}
		// **/x and dir/** conveniences
		if strings.HasPrefix(pat, "**/") {
			if ok, _ := filepath.Match(pat[3:], filepath.Base(rel)); ok {
				return true
			}
		}
		if strings.HasSuffix(pat, "/**") && strings.HasPrefix(rel, strings.TrimSuffix(pat, "/**")+"/") {
			return true
		}
		if strings.Contains(rel, pat) && !strings.ContainsAny(pat, "*?[") {
			return true
		}
	}
	return false
}

func snapshotTriggerFiles(root string, t *Trigger) map[string]string {
	out := map[string]string{}
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil || rel == "." {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if ignoredDirs[d.Name()] || strings.HasPrefix(d.Name(), ".") && d.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if len(out) > 20000 {
			return filepath.SkipAll
		}
		if len(t.Include) > 0 && !matchAny(t.Include, rel) {
			return nil
		}
		if len(t.Exclude) > 0 && matchAny(t.Exclude, rel) {
			return nil
		}
		if fi, err := d.Info(); err == nil {
			out[rel] = fmt.Sprintf("%d:%d", fi.Size(), fi.ModTime().UnixNano())
		}
		return nil
	})
	return out
}

func diffSnapshot(old, new map[string]string) []string {
	var changed []string
	for k, v := range new {
		if old[k] != v {
			changed = append(changed, k)
		}
	}
	for k := range old {
		if _, ok := new[k]; !ok {
			changed = append(changed, k)
		}
	}
	sort.Strings(changed)
	return changed
}

// pollTriggers checks every enabled trigger once; returns runs created.
// Called by `watch`, daemon, and the web server loop. It never holds
// a.mu across file walks, Jira/Git calls, or task execution: trigger
// list is snapshotted under a.mu and each poll locks only to read/
// update trigger fields. Firing runs in the caller's goroutine (the
// web loop spawns it as tracked background work — see startTriggerLoop).
func (a *app) pollTriggers(now time.Time) []*TriggerRun {
	a.mu.Lock()
	trigs := append([]*Trigger{}, a.store.State.Triggers...)
	a.mu.Unlock()
	var runs []*TriggerRun
	for _, t := range trigs {
		a.mu.Lock()
		enabled, typ := t.Enabled, t.Type
		a.mu.Unlock()
		if !enabled {
			continue
		}
		switch typ {
		case "file":
			if r := a.pollFileTrigger(t, now); r != nil {
				runs = append(runs, r)
			}
		case "schedule":
			if r := a.pollScheduleTrigger(t, now); r != nil {
				runs = append(runs, r)
			}
		case "jira":
			runs = append(runs, a.pollJiraTrigger(t)...)
		case "git":
			if r := a.pollGitTrigger(t); r != nil {
				runs = append(runs, r)
			}
		}
	}
	return runs
}

func (a *app) pollScheduleTrigger(t *Trigger, now time.Time) *TriggerRun {
	a.mu.Lock()
	if t.NextRun.IsZero() || t.NextRun.After(now) {
		a.mu.Unlock()
		return nil
	}
	slot := t.NextRun
	if c, err := ParseCron(t.Cron); err == nil {
		loc, _ := LoadTZ(t.Timezone)
		t.NextRun = c.Next(now, loc)
		a.store.Save()
	}
	a.mu.Unlock()
	r, _ := a.fireTrigger(t, "排程時間到（"+slot.Format("2006-01-02 15:04")+"）",
		map[string]string{"time": slot.Format("2006-01-02 15:04")}, false)
	return r
}

func (a *app) pollFileTrigger(t *Trigger, now time.Time) *TriggerRun {
	a.mu.Lock()
	p := a.findProject(t.ProjectID)
	var projPath string
	if p != nil {
		projPath = p.Path
	}
	trigSnap := deepCopy(t)
	a.mu.Unlock()
	if projPath == "" {
		return nil
	}
	cur := snapshotTriggerFiles(projPath, trigSnap) // walk unlocked
	eng := a.engine()
	eng.mu.Lock()
	base, ok := eng.snapshots[t.ID]
	if !ok && len(trigSnap.FileSnapshot) > 0 {
		base, ok = trigSnap.FileSnapshot, true // restart-safe persisted baseline
		eng.snapshots[t.ID] = base
	}
	if !ok {
		eng.snapshots[t.ID] = cur // baseline: existing files don't fire
		eng.mu.Unlock()
		a.mu.Lock()
		t.FileSnapshot = cur
		a.store.Save()
		a.mu.Unlock()
		return nil
	}
	changed := diffSnapshot(base, cur)
	if len(changed) == 0 {
		delete(eng.pending, t.ID)
		eng.mu.Unlock()
		a.mu.Lock()
		if !t.PendingSince.IsZero() || t.PendingFiles != nil {
			t.PendingSince, t.PendingFiles = time.Time{}, nil
			a.store.Save()
		}
		a.mu.Unlock()
		return nil
	}
	eng.mu.Unlock()
	a.mu.Lock()
	if t.PendingSince.IsZero() {
		t.PendingSince = now
	}
	t.PendingFiles = changed
	pendingSince, debounce := t.PendingSince, t.DebounceSec
	a.store.Save()
	a.mu.Unlock()
	if now.Sub(pendingSince) < time.Duration(debounce)*time.Second {
		return nil // debounce: wait for edits to settle
	}
	eng.mu.Lock()
	eng.snapshots[t.ID] = cur
	delete(eng.pending, t.ID)
	eng.mu.Unlock()
	a.mu.Lock()
	t.PendingSince, t.PendingFiles = time.Time{}, nil
	t.FileSnapshot = cur
	a.store.Save()
	a.mu.Unlock()
	vars := map[string]string{"file": changed[0], "files": strings.Join(changed, ", "),
		"count": strconv.Itoa(len(changed))}
	r, _ := a.fireTrigger(t, "檔案變更："+strings.Join(changed, ", "), vars, false)
	return r
}

// jiraPoller is injectable for tests.
var jiraSearchFn = func(jql string) ([]JiraIssue, error) {
	client, err := NewJiraFromEnv()
	if err != nil {
		return nil, err
	}
	issues, _, err := client.Search(jql, 50)
	return issues, err
}

func (a *app) pollJiraTrigger(t *Trigger) []*TriggerRun {
	a.mu.Lock()
	jql := t.Condition
	a.mu.Unlock()
	if jql == "" {
		jql = "assignee = currentUser() ORDER BY updated DESC"
	}
	issues, err := jiraSearchFn(jql) // network unlocked
	if err != nil {
		// record once per distinct error to avoid inbox spam
		a.mu.Lock()
		already := t.LastError == err.Error()
		if !already {
			t.LastError = err.Error()
		}
		name := t.Name
		a.mu.Unlock()
		if already {
			return nil
		}
		r := a.recordTriggerRun(t, "failed", "Jira 查詢失敗", "", err.Error(), nil)
		a.mu.Lock()
		a.addInboxItem(&InboxItem{Kind: "trigger", Title: "觸發器「" + name + "」連不上 Jira",
			Body:      err.Error() + "（檢查 HERDINGCATS_JIRA_URL / HERDINGCATS_JIRA_TOKEN 與公司網路）",
			SourceKey: "trigger-jira:" + t.ID + ":" + err.Error()})
		a.store.Save()
		a.mu.Unlock()
		return []*TriggerRun{r}
	}
	type toFire struct{ key, summary, status string }
	var fires []toFire
	a.mu.Lock()
	seen := map[string]bool{}
	for _, s := range t.Seen {
		seen[s] = true
	}
	for _, is := range issues {
		key := is.Key + "@" + is.Updated
		if seen[key] {
			continue
		}
		seen[key] = true
		t.Seen = append(t.Seen, key)
		if !t.Baselined {
			continue // first poll: baseline existing tickets, don't flood
		}
		fires = append(fires, toFire{is.Key, is.Summary, is.Status})
	}
	if len(t.Seen) > 1000 {
		t.Seen = t.Seen[len(t.Seen)-1000:]
	}
	t.Baselined = true
	a.store.Save()
	a.mu.Unlock()
	var runs []*TriggerRun
	for _, f := range fires {
		vars := map[string]string{"ticket": f.key, "summary": f.summary, "status": f.status}
		if r, _ := a.fireTrigger(t, "Jira "+f.key+" "+f.summary, vars, false); r != nil {
			runs = append(runs, r)
		}
	}
	return runs
}

func (a *app) pollGitTrigger(t *Trigger) *TriggerRun {
	a.mu.Lock()
	p := a.findProject(t.ProjectID)
	var projPath string
	isGit := false
	if p != nil {
		projPath, isGit = p.Path, p.Git
	}
	a.mu.Unlock()
	if projPath == "" || !isGit {
		return nil
	}
	head, err := gitRun(projPath, "rev-parse", "HEAD") // git unlocked, timed out
	if err != nil {
		return nil
	}
	head = strings.TrimSpace(head)
	branch, _ := gitRun(projPath, "rev-parse", "--abbrev-ref", "HEAD")
	branch = strings.TrimSpace(branch)
	refsOut, _ := gitRun(projPath, "for-each-ref", "refs/heads", "--format=%(refname:short)")
	var refs []string
	for _, l := range strings.Split(strings.TrimSpace(refsOut), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			refs = append(refs, "branch:"+l)
		}
	}
	a.mu.Lock()
	seen := map[string]bool{}
	for _, s := range t.Seen {
		seen[s] = true
	}
	var newRefs []string
	for _, r := range refs {
		if !seen[r] {
			newRefs = append(newRefs, strings.TrimPrefix(r, "branch:"))
			t.Seen = append(t.Seen, r)
		}
	}
	headKey := "head:" + head
	newCommit := !seen[headKey]
	if newCommit {
		t.Seen = append(t.Seen, headKey)
	}
	wasBaselined := t.Baselined
	t.Baselined = true
	condition := t.Condition
	a.store.Save()
	a.mu.Unlock()
	if !wasBaselined {
		return nil // baseline
	}
	if condition != "" && branch != condition && len(newRefs) == 0 {
		return nil // watching a specific branch only
	}
	if newCommit {
		vars := map[string]string{"branch": branch, "commit": shortSHA(head)}
		r, _ := a.fireTrigger(t, "Git 新 commit "+shortSHA(head)+"（"+branch+"）", vars, false)
		return r
	}
	if len(newRefs) > 0 {
		vars := map[string]string{"branch": newRefs[0], "commit": shortSHA(head)}
		r, _ := a.fireTrigger(t, "Git 新分支 "+newRefs[0], vars, false)
		return r
	}
	return nil
}

// --- CLI ---

func (a *app) cmdTrigger(args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "add", "create":
		t := &Trigger{
			Name: flags["name"], Type: flags["type"], ProjectID: flags["project"],
			BotID: flags["bot"], GroupID: flags["group"], Prompt: flags["prompt"],
			Cron: flags["cron"], Timezone: flags["tz"],
		}
		switch t.Type {
		case "file":
			if flags["glob"] != "" {
				t.Include = strings.Split(flags["glob"], ",")
			}
			if flags["exclude"] != "" {
				t.Exclude = strings.Split(flags["exclude"], ",")
			}
			t.Condition = flags["glob"]
		case "jira":
			t.Condition = flags["jql"]
		case "git":
			t.Condition = flags["branch"]
		}
		if v := flags["cooldown"]; v != "" {
			t.CooldownSec, _ = strconv.Atoi(v)
		}
		if v := flags["debounce"]; v != "" {
			t.DebounceSec, _ = strconv.Atoi(v)
			if t.DebounceSec == 0 {
				t.DebounceSec = -1 // explicit zero, not "use default"
			}
		}
		if v := flags["max-per-day"]; v != "" {
			t.MaxRunsPerDay, _ = strconv.Atoi(v)
		}
		created, plainToken, err := a.createTrigger(t, flags["enable"] == "true")
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(map[string]any{"trigger": created, "webhook_token_once": plainToken})
			return nil
		}
		state := "⏸️ 已建立（預設停用，確認沒問題再啟用）"
		if created.Enabled {
			state = "▶️ 已建立並啟用"
		}
		a.printf("%s：%s [%s] %s", state, created.Name, created.Type, created.ID)
		if !created.Enabled {
			a.printf("   先試跑：herdingcats trigger test %s", created.ID)
			a.printf("   再啟用：herdingcats trigger enable %s", created.ID)
		}
		a.printf("   觸發器在 herdingcats watch 或網頁介面開著時運作。")
		if plainToken != "" {
			a.printf("   Webhook token（只顯示這一次，請存好）：%s", plainToken)
			a.printf("   POST /api/webhook/%s?token=<token>（本機網頁介面開著時）", created.ID)
		}
		return nil
	case "list":
		if a.json {
			a.printJSON(a.store.State.Triggers)
			return nil
		}
		if len(a.store.State.Triggers) == 0 {
			a.printf("（還沒有觸發器）範例：")
			a.printf("  trigger add --name \"改了就跑測試\" --type file --glob \"*.go\" --bot verification-engineer --prompt \"{{file}} 改了，跑測試並回報\"")
			a.printf("  trigger add --name \"早上整理 Jira\" --type schedule --cron \"0 9 * * 1-5\" --bot jira-pm --prompt \"整理我的 Jira 待辦\"")
			return nil
		}
		for _, t := range a.store.State.Triggers {
			a.printTrigger(t)
		}
		return nil
	case "enable", "disable", "test", "remove", "show":
		if len(pos) < 1 {
			return usageErr("trigger %s <id或名稱>", args[0])
		}
		t := a.findTrigger(pos[0])
		if t == nil {
			return fmt.Errorf("找不到觸發器 %q（trigger list 看清單）", pos[0])
		}
		switch args[0] {
		case "enable":
			t.Enabled = true
			a.store.Save()
			a.printf("▶️ 已啟用「%s」（watch 或網頁介面開著時運作）", t.Name)
		case "disable":
			t.Enabled = false
			a.store.Save()
			a.printf("⏸️ 已停用「%s」", t.Name)
		case "remove":
			kept := a.store.State.Triggers[:0]
			for _, x := range a.store.State.Triggers {
				if x.ID != t.ID {
					kept = append(kept, x)
				}
			}
			a.store.State.Triggers = kept
			a.store.Save()
			a.printf("已刪除觸發器「%s」", t.Name)
		case "show":
			if a.json {
				a.printJSON(t)
			} else {
				a.printTrigger(t)
				a.printf("   任務模板：%s", t.Prompt)
			}
		case "test":
			vars := map[string]string{"file": "example.go", "files": "example.go",
				"ticket": "PROJ-123", "summary": "範例票", "branch": "main", "commit": "abc1234"}
			r, err := a.fireTrigger(t, "手動試跑", vars, true)
			if err != nil {
				return err
			}
			a.printf("🧪 試跑（不會真的派工）：%s", r.Detail)
			a.printf("   沒問題就啟用：herdingcats trigger enable %s", t.ID)
		}
		return nil
	case "history":
		runs := a.store.State.TriggerRuns
		if len(pos) > 0 {
			if t := a.findTrigger(pos[0]); t != nil {
				var filtered []*TriggerRun
				for _, r := range runs {
					if r.TriggerID == t.ID {
						filtered = append(filtered, r)
					}
				}
				runs = filtered
			}
		}
		if a.json {
			a.printJSON(runs)
			return nil
		}
		if len(runs) == 0 {
			a.printf("（還沒有觸發紀錄）")
			return nil
		}
		for i := len(runs) - 1; i >= 0 && i >= len(runs)-30; i-- {
			r := runs[i]
			name := r.TriggerID
			if t := a.findTrigger(r.TriggerID); t != nil {
				name = t.Name
			}
			a.printf("%s [%s] %s — %s %s", r.CreatedAt.Format("01-02 15:04"), r.Status, name, r.Reason, r.Detail)
		}
		return nil
	}
	return usageErr("trigger add|list|enable|disable|test|history|remove|show")
}

func (a *app) printTrigger(t *Trigger) {
	state := "⏸️ 停用"
	if t.Enabled {
		state = "▶️ 啟用"
	}
	target := t.BotID
	if t.GroupID != "" {
		target = "團隊 " + t.GroupID
	}
	a.printf("%s %s [%s] → %s  %s", state, t.Name, t.Type, target, t.ID)
	extra := t.Condition
	if t.Type == "file" && extra == "" {
		extra = "所有檔案（已排除 .git/node_modules 等）"
	}
	a.printf("     條件：%s · 冷卻 %d 秒 · 每日上限 %d 次", extra, t.CooldownSec, t.MaxRunsPerDay)
	if !t.LastRunAt.IsZero() {
		a.printf("     上次：%s [%s] %s", t.LastRunAt.Format("01-02 15:04"), t.LastResult, t.LastError)
	}
	if t.Type == "schedule" && !t.NextRun.IsZero() {
		a.printf("     下次：%s", t.NextRun.Format("2006-01-02 15:04"))
	}
}

// cmdWatch runs trigger polling in the foreground. SIGINT/SIGTERM
// stops polling and waits for in-flight trigger jobs (graceful).
func (a *app) cmdWatch(args []string) error {
	_, flags := parseArgs(args)
	interval := 2 * time.Second
	if v := flags["interval"]; v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			interval = time.Duration(n) * time.Second
		}
	}
	a.mu.Lock()
	enabled := 0
	for _, t := range a.store.State.Triggers {
		if t.Enabled {
			enabled++
		}
	}
	a.mu.Unlock()
	defer a.shutdownBackground() // wait for jobs spawned by triggers
	sig, stopSig := interruptChan()
	defer stopSig()
	a.printf("👀 觸發器監看中（%d 個啟用，每 %s 檢查一次，Ctrl+C 停止）", enabled, interval)
	a.printf("   檔案變更 / 排程 / Jira / Git 都在這裡跑；關掉視窗就停止（不會偷偷常駐）。")
	for {
		a.refreshExternal()
		for _, r := range a.pollTriggers(time.Now()) {
			a.mu.Lock()
			name := r.TriggerID
			if t := a.findTrigger(r.TriggerID); t != nil {
				name = t.Name
			}
			a.mu.Unlock()
			a.printf("⚡ [%s] %s — %s %s", r.Status, name, r.Reason, r.Detail)
		}
		if flags["once"] == "true" {
			return nil
		}
		select {
		case <-sig:
			a.printf("收到停止訊號，等待進行中的工作結束…")
			return nil
		case <-time.After(interval):
		}
	}
}

// startTriggerLoop runs polling beside the web server. It exits when
// shutdownBackground closes the stop channel, and is tracked so
// shutdown waits for any in-flight poll. Polling/firing/look-around
// run WITHOUT a.mu (short segments inside), and each tick's work is
// spawned as tracked background work so a slow trigger task never
// delays the next tick or a web request; overlapping ticks are
// skipped while a poll is still running.
func (a *app) startTriggerLoop() {
	stop := a.bgStopChan()
	a.spawn(func() {
		var pollMu sync.Mutex
		for {
			if pollMu.TryLock() {
				started := a.spawn(func() {
					defer pollMu.Unlock()
					a.refreshExternal() // pick up CLI trigger/patience edits
					a.pollTriggers(time.Now())
					if a.lookDue(time.Now()) {
						a.lookAround(time.Now()) // 主動巡視：只產生建議，不動手
					}
				})
				if !started {
					pollMu.Unlock()
					return
				}
			}
			select {
			case <-stop:
				return
			case <-time.After(2 * time.Second):
			}
		}
	})
}
