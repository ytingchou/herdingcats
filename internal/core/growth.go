package core

// Bot growth pack: visible/editable Bot memory (SOUL.md + MEMORY.md +
// memory/ topics), proactive read-only look-around suggestions, and
// teach-once skills distilled from successful tasks.
//
// Memory files live in the Bot's own directory so users can read/edit them
// with any editor. Candidates extracted from tasks/feedback wait for user
// confirmation by default. Look-around NEVER writes to projects/Jira/etc:
// it only records suggestion cards; approving one creates a normal task
// (trust/budget gates still apply).

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ---------- Bot memory files ----------

func (a *app) growthSettings() *GrowthSettings {
	if a.store.State.Growth == nil {
		a.store.State.Growth = &GrowthSettings{LookFrequency: "daily"}
	}
	return a.store.State.Growth
}

func botMemoryPath(bot *Bot) string { return filepath.Join(bot.Dir, "MEMORY.md") }

// ensureBotMemory creates MEMORY.md + memory/ if missing (idempotent).
func ensureBotMemory(bot *Bot) error {
	if err := os.MkdirAll(filepath.Join(bot.Dir, "memory"), 0o700); err != nil {
		return err
	}
	p := botMemoryPath(bot)
	if _, err := os.Stat(p); os.IsNotExist(err) {
		head := fmt.Sprintf("# %s — MEMORY\n\n<!-- 一行一件事。Bot 會在工作前讀相關的記憶；你可以直接編輯這個檔案。 -->\n\n", bot.Name)
		return os.WriteFile(p, []byte(head), 0o600)
	}
	return nil
}

// readBotMemories returns fact lines ("- fact") from MEMORY.md.
func readBotMemories(bot *Bot) []string {
	data, err := os.ReadFile(botMemoryPath(bot))
	if err != nil {
		return nil
	}
	var facts []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "- ") {
			f := strings.TrimSpace(line[2:])
			if f != "" {
				facts = append(facts, f)
			}
		}
	}
	return facts
}

// snapshotMemory saves current MEMORY.md for one-step undo.
func snapshotMemory(bot *Bot) {
	data, err := os.ReadFile(botMemoryPath(bot))
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Join(bot.Dir, "memory"), 0o700)
	os.WriteFile(filepath.Join(bot.Dir, "memory", ".undo-MEMORY.md"), data, 0o600)
}

func writeBotMemories(bot *Bot, facts []string) error {
	if err := ensureBotMemory(bot); err != nil {
		return err
	}
	snapshotMemory(bot)
	var b strings.Builder
	fmt.Fprintf(&b, "# %s — MEMORY\n\n<!-- 一行一件事。Bot 會在工作前讀相關的記憶；你可以直接編輯這個檔案。 -->\n\n", bot.Name)
	for _, f := range facts {
		fmt.Fprintf(&b, "- %s\n", strings.ReplaceAll(strings.TrimSpace(f), "\n", " "))
	}
	return os.WriteFile(botMemoryPath(bot), []byte(b.String()), 0o600)
}

func normalizeFact(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.Trim(s, " 。.!！")), " "))
}

// factSubject extracts a rough subject key for conflict detection:
// text before 是/用/改用/採用/： or first 8 runes.
func factSubject(s string) string {
	clean := func(x string) string {
		x = normalizeFact(x)
		for _, adv := range []string{"一律", "固定", "永遠", "以後", "請", "都"} {
			x = strings.ReplaceAll(x, adv, "")
		}
		return strings.TrimSpace(x)
	}
	for _, sep := range []string{"：", ":", "改用", "採用", "使用", "用", "是"} {
		if i := strings.Index(s, sep); i > 0 && len([]rune(s[:i])) <= 24 {
			return clean(s[:i])
		}
	}
	r := []rune(normalizeFact(s))
	if len(r) > 8 {
		r = r[:8]
	}
	return string(r)
}

// addBotMemory appends a fact; returns superseded old fact if a conflicting
// fact (same subject, different content) was replaced.
func addBotMemory(bot *Bot, fact string) (superseded string, err error) {
	fact = strings.TrimSpace(Redact(fact))
	if fact == "" {
		return "", fmt.Errorf("記憶內容不能是空的")
	}
	facts := readBotMemories(bot)
	nf := normalizeFact(fact)
	for _, f := range facts {
		if normalizeFact(f) == nf {
			return "", nil // dedupe: already known
		}
	}
	subj := factSubject(fact)
	out := facts[:0:0]
	for _, f := range facts {
		if subj != "" && factSubject(f) == subj {
			superseded = f
			continue
		}
		out = append(out, f)
	}
	out = append(out, fact)
	return superseded, writeBotMemories(bot, out)
}

func removeBotMemory(bot *Bot, match string) (removed string, err error) {
	facts := readBotMemories(bot)
	var out []string
	for _, f := range facts {
		if removed == "" && (f == match || strings.Contains(f, match)) {
			removed = f
			continue
		}
		out = append(out, f)
	}
	if removed == "" {
		return "", fmt.Errorf("找不到這條記憶：%s", match)
	}
	return removed, writeBotMemories(bot, out)
}

// undoBotMemory swaps MEMORY.md with the undo snapshot (so undo is redoable).
func undoBotMemory(bot *Bot) error {
	undoPath := filepath.Join(bot.Dir, "memory", ".undo-MEMORY.md")
	prev, err := os.ReadFile(undoPath)
	if err != nil {
		return fmt.Errorf("沒有可還原的記憶變更")
	}
	cur, _ := os.ReadFile(botMemoryPath(bot))
	if err := os.WriteFile(botMemoryPath(bot), prev, 0o600); err != nil {
		return err
	}
	return os.WriteFile(undoPath, cur, 0o600)
}

func readSoul(bot *Bot) string {
	data, _ := os.ReadFile(filepath.Join(bot.Dir, "SOUL.md"))
	return string(data)
}

func writeSoul(bot *Bot, soul string) error {
	if strings.TrimSpace(soul) == "" {
		return fmt.Errorf("SOUL 不能是空的（第一段是這個 Bot 的職責）")
	}
	return os.WriteFile(filepath.Join(bot.Dir, "SOUL.md"), []byte(soul), 0o600)
}

// memoryContext builds the prompt injection: relevant facts only,
// secret-redacted, truncated. Empty when the Bot has no memories.
func memoryContext(bot *Bot, objective string) string {
	facts := readBotMemories(bot)
	if len(facts) == 0 {
		return ""
	}
	type scored struct {
		fact  string
		score int
		idx   int
	}
	lowerObj := strings.ToLower(objective)
	var ss []scored
	for i, f := range facts {
		score := 0
		for _, tok := range tokenize(f) {
			if len([]rune(tok)) >= 2 && strings.Contains(lowerObj, tok) {
				score++
			}
		}
		ss = append(ss, scored{f, score, i})
	}
	sort.SliceStable(ss, func(i, j int) bool {
		if ss[i].score != ss[j].score {
			return ss[i].score > ss[j].score
		}
		return ss[i].idx > ss[j].idx // newer first on ties
	})
	if len(ss) > 8 {
		ss = ss[:8]
	}
	var b strings.Builder
	b.WriteString("## 這個 Bot 記得的事（使用者確認過的記憶，工作時請遵守）\n")
	for _, s := range ss {
		fmt.Fprintf(&b, "- %s\n", Redact(s.fact))
	}
	out := b.String()
	if len(out) > 2000 {
		out = out[:2000]
	}
	return out
}

func tokenize(s string) []string {
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return r == ' ' || r == '，' || r == '。' || r == ',' || r == '.' || r == '：' || r == ':' || r == '、' || r == '/' || r == '（' || r == '）'
	})
	// CJK bigrams help relevance for Chinese facts without spaces.
	var out []string
	out = append(out, fields...)
	for _, f := range fields {
		r := []rune(f)
		for i := 0; i+1 < len(r); i++ {
			out = append(out, string(r[i:i+2]))
		}
	}
	return out
}

// ---------- Memory extraction & feedback ----------

var memoryCuePatterns = []struct {
	kind string
	re   *regexp.Regexp
}{
	{"correction", regexp.MustCompile(`(?i)(以後|下次|記住|不要再|別再|糾正|更正).{2,80}`)},
	{"preference", regexp.MustCompile(`(?i)(我偏好|我喜歡|我習慣|請用|請以|一律|永遠|每次都|固定用).{2,80}`)},
	{"decision", regexp.MustCompile(`(?i)(決定|採用|改用|選用|定案).{2,80}`)},
	{"convention", regexp.MustCompile(`(?i)(慣例|規範|約定|命名規則|格式固定).{2,80}`)},
}

// extractMemoryCandidates uses rules over objective+result. An optional
// model pass is deliberately NOT run automatically (it would spend tokens
// on every task); rules + feedback are the honest baseline.
func extractMemoryCandidates(bot *Bot, t *Task) []*MemoryCandidate {
	text := t.Objective + "\n" + t.Result
	var out []*MemoryCandidate
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(strings.Trim(line, "-*• "))
		if len([]rune(line)) < 6 || len([]rune(line)) > 120 {
			continue
		}
		for _, p := range memoryCuePatterns {
			if p.re.MatchString(line) {
				fact := strings.Trim(line, " 。")
				nf := normalizeFact(fact)
				if seen[nf] {
					break
				}
				seen[nf] = true
				out = append(out, &MemoryCandidate{
					BotID: bot.ID, Fact: Redact(fact), Kind: p.kind,
					Source: "task", TaskID: t.ID, Status: "pending", Risk: "low",
				})
				break
			}
		}
		if len(out) >= 3 {
			break
		}
	}
	return out
}

// recordMemoryCandidates dedupes against existing facts + pending
// candidates, marks supersedes, auto-saves low-risk when enabled.
func (a *app) recordMemoryCandidates(bot *Bot, cands []*MemoryCandidate) []*MemoryCandidate {
	existing := map[string]bool{}
	for _, f := range readBotMemories(bot) {
		existing[normalizeFact(f)] = true
	}
	for _, c := range a.store.State.MemoryCandidates {
		if c.BotID == bot.ID && c.Status == "pending" {
			existing[normalizeFact(c.Fact)] = true
		}
	}
	var kept []*MemoryCandidate
	for _, c := range cands {
		if existing[normalizeFact(c.Fact)] {
			continue
		}
		// conflict preview: same subject as an existing fact
		subj := factSubject(c.Fact)
		for _, f := range readBotMemories(bot) {
			if subj != "" && factSubject(f) == subj && normalizeFact(f) != normalizeFact(c.Fact) {
				c.Supersedes = f
			}
		}
		c.ID = a.store.NextID("memcand")
		c.CreatedAt = time.Now()
		if a.growthSettings().MemoryAutoSave && c.Risk == "low" && c.Supersedes == "" {
			if _, err := addBotMemory(bot, c.Fact); err == nil {
				c.Status = "auto-saved"
			}
		}
		a.store.State.MemoryCandidates = append(a.store.State.MemoryCandidates, c)
		kept = append(kept, c)
	}
	if len(kept) > 0 {
		a.store.Save()
	}
	return kept
}

// onTaskCompleted extracts memory candidates (called from applyResult).
func (a *app) onTaskCompleted(bot *Bot, t *Task) {
	if t.Status != "Completed" {
		return
	}
	a.recordMemoryCandidates(bot, extractMemoryCandidates(bot, t))
}

// recordFeedback turns 👍/👎 + correction into a memory candidate.
func (a *app) recordFeedback(bot *Bot, taskID, verdict, correction string) (*MemoryCandidate, error) {
	correction = strings.TrimSpace(correction)
	if verdict != "up" && verdict != "down" {
		return nil, fmt.Errorf("verdict 必須是 up 或 down")
	}
	if correction == "" {
		if verdict == "up" {
			return nil, nil // plain thumbs-up: trust signal only, no memory
		}
		return nil, fmt.Errorf("按 👎 時請寫一句哪裡不對，Bot 才學得起來")
	}
	fact := correction
	if verdict == "down" && !strings.Contains(fact, "不要") && !strings.Contains(fact, "以後") {
		fact = "以後避免：" + fact
	}
	cands := a.recordMemoryCandidates(bot, []*MemoryCandidate{{
		BotID: bot.ID, Fact: Redact(fact), Kind: "feedback",
		Source: "feedback", TaskID: taskID, Status: "pending", Risk: "low",
	}})
	if len(cands) == 0 {
		return nil, nil
	}
	return cands[0], nil
}

func (a *app) pendingCandidates(botID string) []*MemoryCandidate {
	var out []*MemoryCandidate
	for _, c := range a.store.State.MemoryCandidates {
		if c.Status == "pending" && (botID == "" || c.BotID == botID) {
			cp := *c // copy: callers marshal outside a.mu
			out = append(out, &cp)
		}
	}
	return out
}

func (a *app) decideCandidate(id, action, editedFact string) (*MemoryCandidate, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, c := range a.store.State.MemoryCandidates {
		if c.ID != id {
			continue
		}
		if c.Status != "pending" {
			return deepCopy(c), fmt.Errorf("這條候選記憶已經處理過了（%s）", c.Status)
		}
		switch action {
		case "approve":
			bot, err := FindBot(a.store.Home, c.BotID)
			if err != nil {
				return deepCopy(c), err
			}
			fact := c.Fact
			if strings.TrimSpace(editedFact) != "" {
				fact = strings.TrimSpace(editedFact)
				c.Fact = fact
			}
			sup, err := addBotMemory(bot, fact)
			if err != nil {
				return deepCopy(c), err
			}
			if sup != "" {
				c.Supersedes = sup
			}
			c.Status = "approved"
		case "reject":
			c.Status = "rejected"
		default:
			return deepCopy(c), fmt.Errorf("action 必須是 approve 或 reject")
		}
		a.store.Save()
		return deepCopy(c), nil
	}
	return nil, fmt.Errorf("找不到候選記憶 %s", id)
}

// ---------- Proactive look-around (read-only) ----------

func (a *app) suggestionPriority(kind string, base int) int {
	dismissals := 0
	if a.store.State.SuggestionPrefs != nil {
		dismissals = a.store.State.SuggestionPrefs[kind]
	}
	// Learn from dismissals: same type dismissed 3+ times sinks hard.
	return base - dismissals*10
}

// lookAround scans local state + bound projects (git read-only) + Jira
// (read-only, only if configured). It writes ONLY suggestion cards.
// Locking: snapshot inputs under a.mu, scan (git/Jira subprocesses and
// network) WITHOUT a.mu, then merge results under a.mu. Previously the
// whole scan ran under a.mu in the trigger loop/briefing refresh and
// froze every web request behind git/Jira latency. Callers must not
// hold a.mu. Returns live suggestion pointers (CLI prints them; the
// web briefing handler uses openSuggestions copies instead).
func (a *app) lookAround(now time.Time) []*Suggestion {
	a.mu.Lock()
	snapProjects := deepCopy(a.store.State.Projects)
	snapTasks := deepCopy(a.store.State.Tasks)
	snapInbox := deepCopy(a.store.State.Inbox)
	snapTriggers := deepCopy(a.store.State.Triggers)
	prefs := deepCopy(a.store.State.SuggestionPrefs)
	a.mu.Unlock()
	var found []*Suggestion
	add := func(s *Suggestion) {
		s.Priority = s.Priority - prefs[s.Kind]*10
		found = append(found, s)
	}
	// Bound projects: stale branches, long-dirty worktrees.
	for _, p := range snapProjects {
		if !p.Git {
			continue
		}
		if out, err := gitRun(p.Path, "for-each-ref", "--format=%(refname:short) %(committerdate:unix)", "refs/heads"); err == nil {
			for _, line := range strings.Split(out, "\n") {
				parts := strings.Fields(line)
				if len(parts) != 2 {
					continue
				}
				ts, _ := strconv.ParseInt(parts[1], 10, 64)
				ageDays := int(now.Sub(time.Unix(ts, 0)).Hours() / 24)
				branch := parts[0]
				if ageDays >= 30 && branch != p.Branch && branch != "main" && branch != "master" {
					add(&Suggestion{
						Key: "stale-branch:" + p.ID + ":" + branch, Kind: "stale-branch",
						Title:    fmt.Sprintf("分支 %s 已 %d 天沒動", branch, ageDays),
						Why:      "放太久的分支容易跟主線脫節，之後合併更痛。",
						Evidence: fmt.Sprintf("專案 %s，分支 %s 最後提交 %d 天前", p.Name, branch, ageDays),
						BotID:    "architect", ProjectID: p.ID, Priority: 30,
						Prompt: fmt.Sprintf("檢查專案 %s 的分支 %s（%d 天沒動）：跟主線差多少、還有沒有價值，給我保留/合併/刪除的建議，先不要真的刪除。", p.Name, branch, ageDays),
					})
				}
			}
		}
		if st, err := gitRun(p.Path, "status", "--porcelain"); err == nil && strings.TrimSpace(st) != "" {
			oldest := time.Duration(0)
			n := 0
			for _, line := range strings.Split(st, "\n") {
				if len(line) < 4 {
					continue
				}
				n++
				f := strings.TrimSpace(line[3:])
				if fi, err := os.Stat(filepath.Join(p.Path, f)); err == nil {
					if d := now.Sub(fi.ModTime()); d > oldest {
						oldest = d
					}
				}
			}
			if oldest > 3*24*time.Hour {
				add(&Suggestion{
					Key: "long-dirty:" + p.ID, Kind: "long-dirty",
					Title:    fmt.Sprintf("專案 %s 有 %d 個檔案改了沒提交（最久 %d 天）", p.Name, n, int(oldest.Hours()/24)),
					Why:      "未提交的修改放太久容易忘記在做什麼，也沒備份。",
					Evidence: fmt.Sprintf("%s 未提交變更 %d 個", p.Name, n),
					BotID:    "assistant", ProjectID: p.ID, Priority: 50,
					Prompt: fmt.Sprintf("看一下專案 %s 目前未提交的修改，整理成摘要並建議怎麼分批提交（先給我看，不要直接 commit）。", p.Name),
				})
			}
		}
	}
	// Failed tasks (recent) + flaky hint (same objective failed and completed).
	byObjective := map[string]map[string]int{}
	for _, t := range snapTasks {
		if byObjective[t.Objective] == nil {
			byObjective[t.Objective] = map[string]int{}
		}
		byObjective[t.Objective][t.Status]++
		if t.Status == "Failed" && now.Sub(t.UpdatedAt) < 7*24*time.Hour {
			add(&Suggestion{
				Key: "failed-task:" + t.ID, Kind: "failed-task",
				Title:    fmt.Sprintf("任務失敗還沒處理：%s", truncateRunes(t.Objective, 40)),
				Why:      "失敗放著不會自己好，趁上下文還在處理掉。",
				Evidence: fmt.Sprintf("Bot %s，錯誤：%s", t.BotID, truncateRunes(t.Error, 120)),
				BotID:    t.BotID, ProjectID: t.ProjectID, Priority: 70,
				Prompt: fmt.Sprintf("上次這個任務失敗了：「%s」錯誤是：%s。請分析原因並重做一次，先說明你打算怎麼避開同樣錯誤。", t.Objective, truncateRunes(t.Error, 200)),
			})
		}
		if t.Worktree != "" && !t.WorktreeRemoved && now.Sub(t.UpdatedAt) > 7*24*time.Hour &&
			(t.Status == "Completed" || t.Status == "Failed" || t.Status == "Cancelled") {
			add(&Suggestion{
				Key: "stale-worktree:" + t.ID, Kind: "stale-worktree",
				Title:    fmt.Sprintf("舊 worktree 還留著：%s", truncateRunes(t.Objective, 36)),
				Why:      "任務結束超過一週的 worktree 佔空間，也容易搞混。",
				Evidence: fmt.Sprintf("任務 %s 狀態 %s，worktree %s", t.ID, t.Status, t.Worktree),
				BotID:    "assistant", Priority: 20,
				Prompt: fmt.Sprintf("檢查任務 %s 的 worktree 是否還有未合併的修改，給我清理建議（不要直接刪）。", t.ID),
			})
		}
	}
	for obj, counts := range byObjective {
		if counts["Failed"] > 0 && counts["Completed"] > 0 {
			add(&Suggestion{
				Key: "flaky:" + shortHash(obj), Kind: "flaky",
				Title:    fmt.Sprintf("疑似不穩定：%s", truncateRunes(obj, 40)),
				Why:      "同樣的任務有時成功有時失敗，通常是 flaky test 或環境問題。",
				Evidence: fmt.Sprintf("成功 %d 次、失敗 %d 次", counts["Completed"], counts["Failed"]),
				BotID:    "verification-engineer", Priority: 60,
				Prompt: fmt.Sprintf("調查為什麼「%s」有時成功有時失敗，找出不穩定的原因並給修復建議。", obj),
			})
		}
	}
	// Inbox backlog.
	open := 0
	var oldestOpen time.Time
	for _, it := range snapInbox {
		if it.Status == "open" {
			open++
			if oldestOpen.IsZero() || it.CreatedAt.Before(oldestOpen) {
				oldestOpen = it.CreatedAt
			}
		}
	}
	if open >= 5 || (open > 0 && now.Sub(oldestOpen) > 3*24*time.Hour) {
		add(&Suggestion{
			Key: "inbox-backlog", Kind: "inbox-backlog",
			Title:    fmt.Sprintf("有 %d 件待你決定的事", open),
			Why:      "Bot 在等你拍板，堆越久上下文越冷。",
			Evidence: fmt.Sprintf("最舊的一件等了 %d 天", int(now.Sub(oldestOpen).Hours()/24)),
			BotID:    "assistant", Priority: 80,
			Prompt: "把目前待我決定的事項整理成一份清單，每件給一句話摘要和你的建議選項。",
		})
	}
	// Failing triggers.
	for _, tr := range snapTriggers {
		if tr.Enabled && tr.LastError != "" {
			add(&Suggestion{
				Key: "trigger-failing:" + tr.ID, Kind: "trigger-failing",
				Title:    fmt.Sprintf("觸發器「%s」最近失敗", tr.Name),
				Why:      "自動化壞掉通常沒人發現，直到該做的事沒做。",
				Evidence: truncateRunes(tr.LastError, 160),
				BotID:    firstNonEmpty(tr.BotID, "automation"), Priority: 65,
				Prompt: fmt.Sprintf("觸發器「%s」失敗了，錯誤：%s。請分析原因並建議怎麼修。", tr.Name, truncateRunes(tr.LastError, 200)),
			})
		}
	}
	// Jira due soon / overdue (only when configured; read-only).
	if client, err := NewJiraFromEnv(); err == nil {
		if issues, _, err := client.Search("assignee = currentUser() AND statusCategory != Done AND due <= 3d ORDER BY due ASC", 20); err == nil {
			for _, is := range issues {
				add(&Suggestion{
					Key: "jira-due:" + is.Key, Kind: "jira-due",
					Title:    fmt.Sprintf("Jira %s 快到期：%s", is.Key, truncateRunes(is.Summary, 40)),
					Why:      "三天內到期的工單先排進今天的計畫比較不慌。",
					Evidence: fmt.Sprintf("%s 狀態 %s", is.Key, is.Status),
					BotID:    "jira-pm", Priority: 75,
					Prompt: fmt.Sprintf("看一下 Jira %s「%s」，整理目前狀態、還缺什麼、建議下一步。", is.Key, is.Summary),
				})
			}
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	// Merge with existing: dedupe by Key, respect dismissed/snoozed/done.
	existing := map[string]*Suggestion{}
	for _, s := range a.store.State.Suggestions {
		existing[s.Key] = s
	}
	var openSuggestions []*Suggestion
	for _, s := range found {
		if ex, ok := existing[s.Key]; ok {
			if ex.Status == "open" || (ex.Status == "snoozed" && now.After(ex.SnoozeTill)) {
				ex.Status = "open"
				ex.UpdatedAt = now
				ex.Priority = s.Priority
				openSuggestions = append(openSuggestions, ex)
			}
			continue
		}
		s.ID = a.store.NextID("sugg")
		s.Status = "open"
		s.CreatedAt, s.UpdatedAt = now, now
		a.store.State.Suggestions = append(a.store.State.Suggestions, s)
		openSuggestions = append(openSuggestions, s)
	}
	// Also surface still-open suggestions not re-found this round.
	seenIDs := map[string]bool{}
	for _, s := range openSuggestions {
		seenIDs[s.ID] = true
	}
	for _, s := range a.store.State.Suggestions {
		if s.Status == "open" && !seenIDs[s.ID] {
			openSuggestions = append(openSuggestions, s)
		}
	}
	sort.SliceStable(openSuggestions, func(i, j int) bool {
		return openSuggestions[i].Priority > openSuggestions[j].Priority
	})
	a.growthSettings().LastLookAt = now
	a.store.Save()
	return openSuggestions
}

// openSuggestions returns copies of currently-open suggestions without
// scanning. Caller holds a.mu. Copies (not state pointers) because the
// briefing handler marshals after unlocking while the background
// refresh mutates the originals — returning pointers was a data race.
func (a *app) openSuggestions() []*Suggestion {
	var out []*Suggestion
	for _, s := range a.store.State.Suggestions {
		if s.Status == "open" {
			cp := *s
			out = append(out, &cp)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Priority > out[j].Priority })
	if out == nil {
		out = []*Suggestion{}
	}
	return out
}

func shortHash(s string) string {
	h := 0
	for _, r := range s {
		h = h*31 + int(r)
	}
	return strconv.Itoa(h)
}

func truncateRunes(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}

func (a *app) findSuggestion(id string) *Suggestion {
	for _, s := range a.store.State.Suggestions {
		if s.ID == id {
			return s
		}
	}
	return nil
}

// decideSuggestion: dismiss (learns), snooze, or approve (creates task).
// Approve runs the task synchronously when run=true (CLI); web uses async job.
func (a *app) decideSuggestion(id, action string) (*Suggestion, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.findSuggestion(id)
	if s == nil {
		return nil, fmt.Errorf("找不到建議 %s", id)
	}
	switch action {
	case "dismiss":
		s.Status = "dismissed"
		if a.store.State.SuggestionPrefs == nil {
			a.store.State.SuggestionPrefs = map[string]int{}
		}
		a.store.State.SuggestionPrefs[s.Kind]++
	case "snooze":
		s.Status = "snoozed"
		s.SnoozeTill = time.Now().Add(24 * time.Hour)
	case "approve":
		// caller executes; here just mark done after task creation elsewhere
		s.Status = "done"
	default:
		return deepCopy(s), fmt.Errorf("action 必須是 approve、dismiss 或 snooze")
	}
	s.UpdatedAt = time.Now()
	a.store.Save()
	return deepCopy(s), nil
}

// lookDue reports whether scheduled look-around should run now.
func (a *app) lookDue(now time.Time) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	g := a.growthSettings()
	var interval time.Duration
	switch g.LookFrequency {
	case "daily":
		interval = 24 * time.Hour
	case "twice-daily":
		interval = 12 * time.Hour
	default:
		return false
	}
	if g.QuietSet {
		h := now.Hour()
		if g.QuietStart <= g.QuietEnd {
			if h >= g.QuietStart && h < g.QuietEnd {
				return false
			}
		} else if h >= g.QuietStart || h < g.QuietEnd {
			return false
		}
	}
	return g.LastLookAt.IsZero() || now.Sub(g.LastLookAt) >= interval
}

// ---------- Teach-once skills ----------

func skillDir(home, id string) string { return filepath.Join(home, "skills", id) }

func (a *app) findSkill(id string) *LearnedSkill {
	for _, s := range a.store.State.LearnedSkills {
		if s.ID == id || s.Name == id {
			return s
		}
	}
	return nil
}

// draftSkillFromTask distills a skill draft from a completed task.
func draftSkillFromTask(bot *Bot, t *Task) *LearnedSkill {
	name := truncateRunes(t.Objective, 24)
	var steps []string
	steps = append(steps, "1. 理解目標："+t.Objective)
	n := 2
	for _, line := range strings.Split(t.Result, "\n") {
		line = strings.TrimSpace(strings.Trim(line, "-*• "))
		if len([]rune(line)) >= 8 && len(steps) < 8 {
			steps = append(steps, fmt.Sprintf("%d. %s", n, truncateRunes(line, 140)))
			n++
		}
	}
	steps = append(steps, fmt.Sprintf("%d. 回報結果與證據（改了什麼、怎麼驗證）。", n))
	return &LearnedSkill{
		Name: name, WhenToUse: "當需要做類似「" + truncateRunes(t.Objective, 40) + "」的事時",
		Steps:        strings.Join(steps, "\n"),
		Verification: "確認結果符合目標，並附上驗證方式（測試輸出/diff/截圖）。",
		BotIDs:       []string{bot.ID}, Version: 1, SourceTaskID: t.ID,
	}
}

// saveSkill persists (create or update with version history) + SKILL.md file.
// Locks a.mu itself (reentrant): callers include web handlers holding
// a.mu, CLI, share import, and tests — previously unlocked callers raced
// async job goroutines mutating state (TestSkillMiningWebAPI -race).
// Returns a snapshot, not the live state pointer.
func (a *app) saveSkill(sk *LearnedSkill) (*LearnedSkill, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	sk.Name = strings.TrimSpace(sk.Name)
	if sk.Name == "" || strings.TrimSpace(sk.Steps) == "" {
		return nil, fmt.Errorf("技能需要名稱和步驟")
	}
	now := time.Now()
	if sk.ID == "" {
		base := slugify(sk.Name)
		if base == "" || base == "custom-bot" {
			base = "skill-" + shortHash(sk.Name)
			if strings.HasPrefix(base, "skill--") {
				base = "skill" + base[len("skill-"):]
			}
		}
		sk.ID = base
		for i := 2; a.findSkill(sk.ID) != nil; i++ {
			sk.ID = fmt.Sprintf("%s-%d", base, i)
		}
		sk.Version = 1
		sk.CreatedAt = now
		sk.History = []SkillVersion{{Version: 1, Steps: sk.Steps, Note: "建立", CreatedAt: now}}
		a.store.State.LearnedSkills = append(a.store.State.LearnedSkills, sk)
	} else {
		ex := a.findSkill(sk.ID)
		if ex == nil {
			return nil, fmt.Errorf("找不到技能 %s", sk.ID)
		}
		ex.Name, ex.WhenToUse, ex.Verification, ex.Inputs = sk.Name, sk.WhenToUse, sk.Verification, sk.Inputs
		ex.OutputFormat, ex.Pitfalls, ex.Examples = sk.OutputFormat, sk.Pitfalls, sk.Examples
		if len(sk.Provenance) > 0 {
			ex.Provenance = dedupeStrings(append(ex.Provenance, sk.Provenance...))
		}
		if sk.Source != "" {
			ex.Source = sk.Source
		}
		if len(sk.BotIDs) > 0 {
			ex.BotIDs = sk.BotIDs
		}
		lastSteps := ""
		if len(ex.History) > 0 {
			lastSteps = ex.History[len(ex.History)-1].Steps
		}
		if lastSteps != sk.Steps {
			ex.Steps = sk.Steps
			ex.Version++
			ex.History = append(ex.History, SkillVersion{Version: ex.Version, Steps: sk.Steps, Note: "更新", CreatedAt: now})
		}
		ex.UpdatedAt = now
		sk = ex
	}
	sk.UpdatedAt = now
	dir := skillDir(a.store.Home, sk.ID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return deepCopy(sk), err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 技能：%s\n\n## 什麼時候用\n%s\n\n## 步驟\n%s\n", sk.Name, sk.WhenToUse, sk.Steps)
	if sk.OutputFormat != "" {
		fmt.Fprintf(&b, "\n## 輸出格式\n%s\n", sk.OutputFormat)
	}
	if len(sk.Pitfalls) > 0 {
		b.WriteString("\n## 陷阱（之前糾正過的）\n")
		for _, pf := range sk.Pitfalls {
			fmt.Fprintf(&b, "- %s\n", pf)
		}
	}
	if len(sk.Examples) > 0 {
		b.WriteString("\n## 範例\n")
		for _, ex := range sk.Examples {
			fmt.Fprintf(&b, "- 輸入：%s\n  輸出：%s\n", ex.Input, ex.Output)
		}
	}
	fmt.Fprintf(&b, "\n## 驗證\n%s\n", sk.Verification)
	if len(sk.Provenance) > 0 {
		fmt.Fprintf(&b, "\n<!-- 來源對話任務：%s -->\n", strings.Join(sk.Provenance, ", "))
	}
	if len(sk.Inputs) > 0 {
		b.WriteString("\n## 輸入\n")
		for _, in := range sk.Inputs {
			fmt.Fprintf(&b, "- {{%s}} %s\n", in.Name, in.Label)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(b.String()), 0o600); err != nil {
		return deepCopy(sk), err
	}
	if err := a.store.Save(); err != nil {
		return deepCopy(sk), err
	}
	return deepCopy(sk), nil
}

// matchSkills suggests skills relevant to a free-text ask.
func (a *app) matchSkills(text string) []*LearnedSkill {
	lower := strings.ToLower(text)
	type scored struct {
		sk    *LearnedSkill
		score int
	}
	var ss []scored
	for _, sk := range a.store.State.LearnedSkills {
		score := 0
		for _, tok := range tokenize(sk.Name + " " + sk.WhenToUse) {
			if len([]rune(tok)) >= 2 && strings.Contains(lower, tok) {
				score++
			}
		}
		if score >= 2 {
			ss = append(ss, scored{sk, score})
		}
	}
	sort.SliceStable(ss, func(i, j int) bool { return ss[i].score > ss[j].score })
	var out []*LearnedSkill
	for _, s := range ss {
		out = append(out, s.sk)
	}
	if len(out) > 3 {
		out = out[:3]
	}
	return out
}

// renderSkillPrompt fills {{input}} placeholders.
func renderSkillPrompt(sk *LearnedSkill, inputs map[string]string) (string, error) {
	prompt := fmt.Sprintf("請用技能「%s」完成這件事。\n\n## 步驟\n%s", sk.Name, sk.Steps)
	if sk.OutputFormat != "" {
		prompt += "\n\n## 輸出格式\n" + sk.OutputFormat
	}
	if len(sk.Pitfalls) > 0 {
		prompt += "\n\n## 陷阱（之前糾正過，不要重犯）\n- " + strings.Join(sk.Pitfalls, "\n- ")
	}
	prompt += "\n\n## 驗證\n" + sk.Verification
	for _, in := range sk.Inputs {
		v := inputs[in.Name]
		if v == "" {
			v = in.Default
		}
		if v == "" && in.Required {
			return "", fmt.Errorf("技能需要輸入「%s」", firstNonEmpty(in.Label, in.Name))
		}
		prompt = strings.ReplaceAll(prompt, "{{"+in.Name+"}}", v)
	}
	// Any remaining {{x}} from steps get filled from inputs map too.
	for k, v := range inputs {
		prompt = strings.ReplaceAll(prompt, "{{"+k+"}}", v)
	}
	return prompt, nil
}

// runSkill executes a skill with a Bot and records stats.
func (a *app) runSkill(sk *LearnedSkill, botID string, inputs map[string]string, forceDemo bool) (*Task, error) {
	if botID == "" && len(sk.BotIDs) > 0 {
		botID = sk.BotIDs[0]
	}
	if botID == "" {
		botID = "assistant"
	}
	bot, err := FindBot(a.store.Home, botID)
	if err != nil {
		return nil, err
	}
	prompt, err := renderSkillPrompt(sk, inputs)
	if err != nil {
		return nil, err
	}
	t, runErr := a.executeTaskOpts(bot, prompt, nil, "", execOptions{
		forceDemo: forceDemo, source: "skill", useCurrentProject: true,
	})
	a.mu.Lock()
	live := a.findSkill(sk.ID) // sk may be a snapshot; stats belong on live state
	if live == nil {
		live = sk
	}
	live.Runs++
	live.LastUsedAt = time.Now()
	if runErr == nil && t != nil && t.Status == "Completed" {
		live.Success++
	} else {
		live.Failure++
	}
	live.UpdatedAt = time.Now()
	a.store.Save()
	a.mu.Unlock()
	return t, runErr
}
