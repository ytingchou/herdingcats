package core

// Skill mining: skills rarely live in one reply — they live across a
// conversation (ask → correct → refine → confirm) and across repeated
// similar requests. Three capture paths feed one draft-review flow:
//
//  1. Mine history: per-Bot conversation timeline, multi-select turns
//     across sessions (or a time range / topic), extract a structured
//     draft (name, trigger, inputs, steps, output format, pitfalls,
//     examples from the actual turns, provenance task ids).
//  2. Capture mode: 「開始錄製技能」 while chatting; do the task
//     naturally, stop, and the span becomes a draft. Corrections given
//     during the span become pitfalls.
//  3. Pattern suggestion: repeated similar requests are clustered and
//     proactively suggested (「你問過 3 次類似的，要存成技能嗎」).
//
// Extraction is rule-based and honest by default; when AI is connected
// the user can ask the model to refine the draft (async job), with the
// rule draft kept as fallback if the model reply is unusable.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ConversationTurn is one user→Bot exchange (a Task) on the timeline.
type ConversationTurn struct {
	TaskID    string    `json:"task_id"`
	BotID     string    `json:"bot_id"`
	BotName   string    `json:"bot_name"`
	Objective string    `json:"objective"`
	Result    string    `json:"result,omitempty"`
	Status    string    `json:"status"`
	Source    string    `json:"source,omitempty"`
	Project   string    `json:"project,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// conversationTimeline returns turns newest-last (reading order),
// optionally filtered by bot, topic keyword, and recency in days.
func (a *app) conversationTimeline(botID, topic string, days int) []ConversationTurn {
	botNames := map[string]string{}
	if bots, err := LoadBots(a.store.Home); err == nil {
		for _, b := range bots {
			botNames[b.ID] = b.Name
		}
	}
	var cutoff time.Time
	if days > 0 {
		cutoff = time.Now().AddDate(0, 0, -days)
	}
	topic = strings.ToLower(strings.TrimSpace(topic))
	var out []ConversationTurn
	for _, t := range a.store.State.Tasks {
		if t.Temporary || t.Objective == "" {
			continue
		}
		// Skill-mining model calls and skill runs are meta-work, not
		// conversation material (avoid mining our own mining).
		if strings.HasPrefix(t.Source, "skill") {
			continue
		}
		if botID != "" && t.BotID != botID {
			continue
		}
		if days > 0 && t.CreatedAt.Before(cutoff) {
			continue
		}
		if topic != "" && !strings.Contains(strings.ToLower(t.Objective+" "+t.Result), topic) {
			continue
		}
		out = append(out, ConversationTurn{
			TaskID: t.ID, BotID: t.BotID, BotName: firstNonEmpty(botNames[t.BotID], t.BotID),
			Objective: t.Objective, Result: truncateRunes(t.Result, 1200),
			Status: t.Status, Source: t.Source, Project: t.ProjectName,
			CreatedAt: t.CreatedAt,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	if len(out) > 300 {
		out = out[len(out)-300:]
	}
	if out == nil {
		out = []ConversationTurn{}
	}
	return out
}

func (a *app) turnsByIDs(ids []string) []*Task {
	seen := map[string]bool{}
	var out []*Task
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		if t := a.store.FindTask(id); t != nil {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

var correctionCues = []string{
	"不對", "不是這樣", "不要", "別", "改成", "改用", "應該", "修正", "重來",
	"錯了", "太長", "太短", "格式不對", "少了", "漏了", "以後都", "記住",
	"wrong", "instead", "don't", "do not", "fix it",
}

func isCorrection(text string) bool {
	lower := strings.ToLower(text)
	for _, c := range correctionCues {
		if strings.Contains(lower, c) {
			return true
		}
	}
	return false
}

var (
	quotedRe  = regexp.MustCompile(`[「『"']([^」』"']{2,40})[」』"']`)
	jiraKeyRe = regexp.MustCompile(`\b[A-Z][A-Z0-9]+-\d+\b`)
	pathRe    = regexp.MustCompile(`(?:[A-Za-z]:\\|/)[\w\-./\\]+`)
	urlRe     = regexp.MustCompile(`https?://\S+`)
)

// detectSkillInputs finds the parts that vary between similar requests
// (quoted names, Jira keys, paths, URLs) and turns them into inputs.
func detectSkillInputs(turns []*Task) []SkillInput {
	var inputs []SkillInput
	add := func(name, label string) {
		for _, in := range inputs {
			if in.Name == name {
				return
			}
		}
		inputs = append(inputs, SkillInput{Name: name, Label: label, Required: true})
	}
	quoted := map[string]bool{}
	for _, t := range turns {
		for _, m := range quotedRe.FindAllStringSubmatch(t.Objective, -1) {
			quoted[m[1]] = true
		}
		if jiraKeyRe.MatchString(t.Objective) {
			add("ticket", "工單編號（例如 PROJ-123）")
		}
		if pathRe.MatchString(t.Objective) {
			add("path", "檔案或資料夾路徑")
		}
		if urlRe.MatchString(t.Objective) {
			add("url", "連結")
		}
	}
	if len(quoted) >= 1 && len(turns) >= 1 {
		add("topic", "主題 / 名稱")
	}
	if len(inputs) == 0 && len(turns) > 1 {
		// Repeated requests with no obvious variable: the differing
		// detail is the input.
		add("input", "這次要處理的內容")
	}
	return inputs
}

// commonPhrase finds the longest shared phrase across objectives —
// far more human-readable than bigrams for Chinese requests
// (「幫我整理專案 X 的週報進度彙整」 -> 「週報進度彙整」).
func commonPhrase(turns []*Task) string {
	if len(turns) < 2 {
		return ""
	}
	phrase := longestCommonSubstring(turns[0].Objective, turns[1].Objective)
	for _, t := range turns[2:] {
		if phrase == "" {
			break
		}
		phrase = longestCommonSubstring(phrase, t.Objective)
	}
	for changed := true; changed; {
		changed = false
		for _, stop := range []string{"幫我整理", "幫我", "請幫我", "請", "整理", "的", "一下", " ", "，", "「", "」"} {
			if strings.HasPrefix(phrase, stop) || strings.HasSuffix(phrase, stop) {
				phrase = strings.TrimSuffix(strings.TrimPrefix(phrase, stop), stop)
				changed = true
			}
		}
	}
	phrase = strings.TrimSpace(phrase)
	generic := map[string]bool{"專案": true, "事情": true, "工作": true, "問題": true, "資料": true}
	if len([]rune(phrase)) < 2 || len([]rune(phrase)) > 16 || generic[phrase] {
		return ""
	}
	return phrase
}

func longestCommonSubstring(a, b string) string {
	ra, rb := []rune(a), []rune(b)
	if len(ra) > 200 {
		ra = ra[:200]
	}
	if len(rb) > 200 {
		rb = rb[:200]
	}
	best, bestEnd := 0, 0
	prev := make([]int, len(rb)+1)
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		for j := 1; j <= len(rb); j++ {
			if ra[i-1] == rb[j-1] {
				cur[j] = prev[j-1] + 1
				if cur[j] > best {
					best, bestEnd = cur[j], i
				}
			}
		}
		prev = cur
	}
	if best == 0 {
		return ""
	}
	return string(ra[bestEnd-best : bestEnd])
}

// commonTopicTokens returns shared topic phrases/tokens across
// objectives — the shared subject of the conversation span.
func commonTopicTokens(turns []*Task) []string {
	if phrase := commonPhrase(turns); phrase != "" {
		return []string{phrase}
	}
	freq := map[string]int{}
	stop := map[string]bool{"幫我": true, "請幫": true, "一下": true, "這個": true,
		"那個": true, "可以": true, "需要": true, "我要": true, "幫忙": true,
		"幫我整理": true, "整理": true, "專案": true, "我整": true, "幫我整": true, "the": true, "and": true,
		"for": true, "please": true}
	for _, t := range turns {
		seen := map[string]bool{}
		for _, tok := range tokenize(t.Objective) {
			if len([]rune(tok)) < 2 || len([]rune(tok)) > 5 || stop[tok] || seen[tok] ||
				strings.ContainsAny(tok, "「」『』《》【】") || strings.HasPrefix(tok, "的") || strings.HasPrefix(tok, "了") {
				continue
			}
			seen[tok] = true
			freq[tok]++
		}
	}
	type kv struct {
		k string
		n int
	}
	var kvs []kv
	for k, n := range freq {
		if len(turns) == 1 || n >= 2 {
			kvs = append(kvs, kv{k, n})
		}
	}
	sort.Slice(kvs, func(i, j int) bool {
		if kvs[i].n != kvs[j].n {
			return kvs[i].n > kvs[j].n
		}
		if len([]rune(kvs[i].k)) != len([]rune(kvs[j].k)) {
			return len([]rune(kvs[i].k)) > len([]rune(kvs[j].k))
		}
		return kvs[i].k < kvs[j].k // deterministic: pattern keys must be stable
	})
	var out []string
	for _, e := range kvs {
		overlap := false
		for _, o := range out {
			if strings.Contains(o, e.k) || strings.Contains(e.k, o) {
				overlap = true
			}
		}
		if !overlap {
			out = append(out, e.k)
		}
		if len(out) >= 3 {
			break
		}
	}
	return out
}

// detectOutputFormat infers the deliverable shape from bot results.
func detectOutputFormat(turns []*Task) string {
	var headings []string
	hasTable, hasList := false, false
	for _, t := range turns {
		for _, line := range strings.Split(t.Result, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "#") {
				h := strings.TrimSpace(strings.Trim(line, "# "))
				dup := false
				for _, e := range headings {
					if e == h {
						dup = true
					}
				}
				if h != "" && !dup && len(headings) < 6 {
					headings = append(headings, h)
				}
			}
			if strings.HasPrefix(line, "|") && strings.Contains(line, "|") {
				hasTable = true
			}
			if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "• ") {
				hasList = true
			}
		}
	}
	switch {
	case len(headings) >= 2:
		return "用以下段落結構輸出：" + strings.Join(headings, "、")
	case hasTable:
		return "用 Markdown 表格輸出，欄位與範例一致"
	case hasList:
		return "用條列清單輸出，每點一行、重點在前"
	default:
		return "簡潔回報結論與證據（改了什麼、怎麼驗證）"
	}
}

// extractSkillDraft builds a structured draft from a span of turns.
// Corrections become pitfalls; the final accepted result anchors the
// steps; earlier user instructions become the procedure in order.
func extractSkillDraft(turns []*Task, source string) *LearnedSkill {
	if len(turns) == 0 {
		return nil
	}
	topics := commonTopicTokens(turns)
	name := ""
	if len(topics) > 0 {
		name = strings.Join(topics[:min(2, len(topics))], " ") + " 處理流程"
	} else {
		name = truncateRunes(turns[0].Objective, 24)
	}
	var steps []string
	var pitfalls []string
	var examples []SkillExample
	botIDs := map[string]bool{}
	var provenance []string
	n := 1
	for _, t := range turns {
		botIDs[t.BotID] = true
		provenance = append(provenance, t.ID)
		obj := strings.TrimSpace(t.Objective)
		if isCorrection(obj) && t != turns[0] {
			pitfalls = append(pitfalls, truncateRunes(obj, 120))
			continue
		}
		if len(steps) < 8 {
			step := generalizeObjective(obj)
			dup := false
			for _, e := range steps {
				if strings.Contains(e, step) {
					dup = true
				}
			}
			if !dup {
				steps = append(steps, fmt.Sprintf("%d. %s", n, truncateRunes(step, 140)))
				n++
			}
		}
		if t.Status == "Completed" && t.Result != "" && len(examples) < 3 {
			examples = append(examples, SkillExample{
				Input: truncateRunes(obj, 200), Output: truncateRunes(t.Result, 400), TaskID: t.ID,
			})
		}
	}
	// Fold the last successful result's structure into the steps so the
	// skill carries the accepted way of working, not just the asks.
	for i := len(turns) - 1; i >= 0; i-- {
		t := turns[i]
		if t.Status != "Completed" || t.Result == "" {
			continue
		}
		added := 0
		for _, line := range strings.Split(t.Result, "\n") {
			line = strings.TrimSpace(strings.Trim(line, "-*•0123456789.、 "))
			if len([]rune(line)) >= 10 && added < 3 && len(steps) < 10 {
				steps = append(steps, fmt.Sprintf("%d. %s", n, truncateRunes(line, 140)))
				n++
				added++
			}
		}
		break
	}
	steps = append(steps, fmt.Sprintf("%d. 回報結果與證據（改了什麼、怎麼驗證）。", n))
	when := "當需要做類似「" + truncateRunes(turns[0].Objective, 40) + "」的事時"
	if len(topics) > 0 {
		when = "當使用者提到" + strings.Join(topics, "、") + "相關需求時"
	}
	var bots []string
	for b := range botIDs {
		bots = append(bots, b)
	}
	sort.Strings(bots)
	return &LearnedSkill{
		Name: name, WhenToUse: when, Steps: strings.Join(steps, "\n"),
		Inputs: detectSkillInputs(turns), OutputFormat: detectOutputFormat(turns),
		Pitfalls: dedupeStrings(pitfalls), Examples: examples,
		Verification: "確認結果符合目標與輸出格式，並附上驗證方式（測試輸出/diff/截圖）。",
		BotIDs:       bots, Version: 1, Source: source,
		SourceTaskID: turns[len(turns)-1].ID, Provenance: provenance,
	}
}

// generalizeObjective replaces the varying parts of a request with
// input placeholders so steps read as a reusable procedure.
func generalizeObjective(obj string) string {
	out := quotedRe.ReplaceAllString(obj, "「{{topic}}」")
	out = jiraKeyRe.ReplaceAllString(out, "{{ticket}}")
	out = urlRe.ReplaceAllString(out, "{{url}}")
	out = pathRe.ReplaceAllString(out, "{{path}}")
	return out
}

func dedupeStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// similarSkill finds the closest existing skill to a draft and a simple
// line diff, so the review UI can offer merge/update/new honestly.
func (a *app) similarSkill(draft *LearnedSkill) (*LearnedSkill, float64, []string) {
	var best *LearnedSkill
	bestScore := 0.0
	draftToks := map[string]bool{}
	for _, tok := range tokenize(draft.Name + " " + draft.WhenToUse + " " + draft.Steps) {
		draftToks[tok] = true
	}
	for _, sk := range a.store.State.LearnedSkills {
		if draft.ID != "" && sk.ID == draft.ID {
			continue
		}
		shared, total := 0, 0
		seen := map[string]bool{}
		for _, tok := range tokenize(sk.Name + " " + sk.WhenToUse + " " + sk.Steps) {
			if seen[tok] {
				continue
			}
			seen[tok] = true
			total++
			if draftToks[tok] {
				shared++
			}
		}
		if total == 0 {
			continue
		}
		score := float64(shared) / float64(total)
		if score > bestScore {
			bestScore, best = score, sk
		}
	}
	if best == nil || bestScore < 0.25 {
		return nil, bestScore, nil
	}
	var diff []string
	oldLines := map[string]bool{}
	for _, l := range strings.Split(best.Steps, "\n") {
		oldLines[strings.TrimSpace(l)] = true
	}
	for _, l := range strings.Split(draft.Steps, "\n") {
		if l = strings.TrimSpace(l); l != "" && !oldLines[l] {
			diff = append(diff, "+ "+l)
		}
	}
	for _, p := range draft.Pitfalls {
		found := false
		for _, op := range best.Pitfalls {
			if op == p {
				found = true
			}
		}
		if !found {
			diff = append(diff, "+ 陷阱："+p)
		}
	}
	if len(diff) > 12 {
		diff = diff[:12]
	}
	return best, bestScore, diff
}

// mergeSkillDraft folds a draft into an existing skill (steps replaced
// only when longer/more detailed, pitfalls/examples/provenance union).
func mergeSkillDraft(existing, draft *LearnedSkill) *LearnedSkill {
	out := *existing
	if len([]rune(draft.Steps)) > len([]rune(existing.Steps)) {
		out.Steps = draft.Steps
	}
	if out.OutputFormat == "" {
		out.OutputFormat = draft.OutputFormat
	}
	out.Pitfalls = dedupeStrings(append(append([]string{}, existing.Pitfalls...), draft.Pitfalls...))
	out.Examples = append(append([]SkillExample{}, existing.Examples...), draft.Examples...)
	if len(out.Examples) > 5 {
		out.Examples = out.Examples[len(out.Examples)-5:]
	}
	out.Provenance = dedupeStrings(append(append([]string{}, existing.Provenance...), draft.Provenance...))
	if len(out.Inputs) == 0 {
		out.Inputs = draft.Inputs
	}
	return &out
}

// ---------- Pattern suggestion ----------

type SkillPattern struct {
	Key     string   `json:"key"`
	Topic   string   `json:"topic"`
	Count   int      `json:"count"`
	BotID   string   `json:"bot_id"`
	TaskIDs []string `json:"task_ids"`
	Message string   `json:"message"`
}

// detectSkillPatterns clusters completed user requests by shared topic
// tokens; clusters of >=3 that no existing skill covers become
// suggestions. Dismissed patterns stay dismissed.
func (a *app) detectSkillPatterns() []SkillPattern {
	turns := a.conversationTimeline("", "", 90)
	var completed []*Task
	byID := map[string]*Task{}
	for _, t := range a.store.State.Tasks {
		byID[t.ID] = t
	}
	for _, turn := range turns {
		if t := byID[turn.TaskID]; t != nil && t.Status == "Completed" {
			completed = append(completed, t)
		}
	}
	// Greedy clustering by token overlap (Jaccard on bigrams >= 0.3).
	type cluster struct {
		tasks []*Task
		toks  map[string]bool
	}
	var clusters []*cluster
	toksOf := func(t *Task) map[string]bool {
		m := map[string]bool{}
		for _, tok := range tokenize(t.Objective) {
			if len([]rune(tok)) >= 2 {
				m[tok] = true
			}
		}
		return m
	}
	for _, t := range completed {
		toks := toksOf(t)
		placed := false
		for _, c := range clusters {
			shared := 0
			for tok := range toks {
				if c.toks[tok] {
					shared++
				}
			}
			union := len(toks) + len(c.toks) - shared
			if union > 0 && float64(shared)/float64(union) >= 0.3 {
				c.tasks = append(c.tasks, t)
				for tok := range toks {
					c.toks[tok] = true
				}
				placed = true
				break
			}
		}
		if !placed {
			clusters = append(clusters, &cluster{tasks: []*Task{t}, toks: toks})
		}
	}
	var out []SkillPattern
	for _, c := range clusters {
		if len(c.tasks) < 3 {
			continue
		}
		topics := commonTopicTokens(c.tasks)
		topic := strings.Join(topics, "、")
		if topic == "" {
			continue
		}
		key := shortHash(topic)
		if a.store.State.SkillPatternDismissals[key] {
			continue
		}
		// Already covered by an existing skill? Don't nag.
		covered := false
		for _, sk := range a.store.State.LearnedSkills {
			skToks := map[string]bool{}
			for _, tok := range tokenize(sk.Name + " " + sk.WhenToUse) {
				skToks[tok] = true
			}
			shared := 0
			for _, tok := range topics {
				for _, sub := range tokenize(tok) {
					if skToks[sub] {
						shared++
						break
					}
				}
			}
			if len(topics) > 0 && shared >= len(topics) {
				covered = true
			}
		}
		if covered {
			continue
		}
		var ids []string
		for _, t := range c.tasks {
			ids = append(ids, t.ID)
		}
		out = append(out, SkillPattern{
			Key: key, Topic: topic, Count: len(c.tasks), BotID: c.tasks[0].BotID,
			TaskIDs: ids,
			Message: fmt.Sprintf("你問過 %d 次類似「%s」的事，要存成技能嗎？下次一鍵重做。", len(c.tasks), topic),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	if len(out) > 3 {
		out = out[:3]
	}
	if out == nil {
		out = []SkillPattern{}
	}
	return out
}

// ---------- Capture mode ----------

func (a *app) activeCapture(botID string) *SkillCapture {
	for _, c := range a.store.State.SkillCaptures {
		if c.Active && (botID == "" || c.BotID == botID) {
			return c
		}
	}
	return nil
}

func (a *app) startCapture(botID, label string) *SkillCapture {
	if c := a.activeCapture(botID); c != nil {
		return c
	}
	c := &SkillCapture{
		ID: a.store.NextID("capture"), BotID: botID, Label: label,
		Active: true, StartedAt: time.Now(),
	}
	a.store.State.SkillCaptures = append(a.store.State.SkillCaptures, c)
	a.store.Save()
	return c
}

// noteCaptureTask records a newly created task into any active capture
// for that Bot. Called from task preparation.
func (a *app) noteCaptureTask(t *Task) {
	if c := a.activeCapture(t.BotID); c != nil {
		c.TaskIDs = append(c.TaskIDs, t.ID)
		a.store.Save()
	}
}

func (a *app) stopCapture(botID string) (*SkillCapture, *LearnedSkill, error) {
	c := a.activeCapture(botID)
	if c == nil {
		return nil, nil, fmt.Errorf("目前沒有進行中的技能錄製")
	}
	c.Active = false
	c.StoppedAt = time.Now()
	a.store.Save()
	turns := a.turnsByIDs(c.TaskIDs)
	if len(turns) == 0 {
		return c, nil, fmt.Errorf("錄製期間還沒有對話，先跟 Bot 做完一件事再停止錄製")
	}
	draft := extractSkillDraft(turns, "capture")
	if c.Label != "" {
		draft.Name = c.Label
	}
	return c, draft, nil
}

// modelRefinePrompt asks the model to refine a rule draft into JSON.
// The reply is parsed defensively; failure keeps the rule draft.
func modelRefinePrompt(draft *LearnedSkill, turns []*Task) string {
	var b strings.Builder
	b.WriteString("你是技能萃取助手。根據以下使用者與 Bot 的連續對話，把做法整理成可重複使用的技能。")
	b.WriteString("只回傳 JSON，不要其他文字，格式：")
	b.WriteString(`{"name":"技能名稱","when_to_use":"什麼時候用","steps":"編號步驟，每行一步","output_format":"輸出格式","pitfalls":["陷阱1"],"verification":"怎麼驗證"}`)
	b.WriteString("\n\n## 對話\n")
	for _, t := range turns {
		fmt.Fprintf(&b, "使用者：%s\nBot：%s\n\n", truncateRunes(t.Objective, 500), truncateRunes(t.Result, 800))
	}
	fmt.Fprintf(&b, "## 規則萃取的初稿（可改進）\n名稱：%s\n步驟：\n%s\n", draft.Name, draft.Steps)
	return b.String()
}
