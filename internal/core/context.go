package core

// Context management (anti "Dumb Zone"): per bot+project conversation
// segments with usage tracking, threshold actions (40% trim tool outputs,
// 60% checkpoint summary, 70% rotate to a new segment with handoff), and
// layered-memory labels. Usage comes from Pi usage fields when available,
// otherwise a clearly-labeled character estimate — never fabricated as
// measured. Real Pi usage field shapes are live-unverified (see
// docs/integration-contracts.md).

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func (a *app) contextSettings() *ContextSettings {
	if a.store.State.ContextSettings == nil {
		a.store.State.ContextSettings = &ContextSettings{}
	}
	s := a.store.State.ContextSettings
	if s.TrimPct <= 0 {
		s.TrimPct = 40
	}
	if s.CheckpointPct <= 0 {
		s.CheckpointPct = 60
	}
	if s.RotatePct <= 0 {
		s.RotatePct = 70
	}
	return s
}

// estimateTokens: rough, labeled estimate. ASCII ~4 chars/token,
// CJK ~0.7 token/char.
func estimateTokens(s string) int64 {
	var ascii, other int64
	for _, r := range s {
		if r < 128 {
			ascii++
		} else if unicode.IsSpace(r) {
			ascii++
		} else {
			other++
		}
	}
	n := ascii/4 + other*7/10
	if n < 1 && s != "" {
		n = 1
	}
	return n
}

// parseContextWindow parses pi --list-models context strings: 200k, 1M,
// 128000, 200K tokens etc. 0 when unknown.
func parseContextWindow(s string) int64 {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.TrimSuffix(s, "tokens")
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", ""))
	if s == "" {
		return 0
	}
	mult := int64(1)
	switch {
	case strings.HasSuffix(s, "k"):
		mult, s = 1000, strings.TrimSuffix(s, "k")
	case strings.HasSuffix(s, "m"):
		mult, s = 1000000, strings.TrimSuffix(s, "m")
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || f <= 0 {
		return 0
	}
	return int64(f) * mult
}

// contextWindowFor: env override > settings > pi --list-models cache for
// the selected model > 200k default.
func (a *app) contextWindowFor(bot *Bot) int64 {
	if v := os.Getenv("HERDINGCATS_CONTEXT_WINDOW"); v != "" {
		if n := parseContextWindow(v); n > 0 {
			return n
		}
	}
	if s := a.contextSettings(); s.WindowTokens > 0 {
		return s.WindowTokens
	}
	if d := a.store.State.PiDetection; d != nil {
		_, selProvider, selModel, _, _, _, _ := a.effectiveSelection()
		want := selModel
		if bot != nil && bot.Model != "" && bot.Model != "inherit" {
			want = bot.Model
		}
		for _, m := range d.Models {
			if (want == "" || m.ID == want || m.Provider+"/"+m.ID == want) &&
				(selProvider == "" || m.Provider == selProvider || want != selModel) {
				if n := parseContextWindow(m.Context); n > 0 {
					return n
				}
			}
		}
	}
	return 200000
}

func (a *app) activeSession(botID, projectID string) *BotSession {
	for i := len(a.store.State.Sessions) - 1; i >= 0; i-- {
		s := a.store.State.Sessions[i]
		if s.BotID == botID && s.ProjectID == projectID && s.Status == "active" {
			return s
		}
	}
	return nil
}

func (a *app) ensureSession(bot *Bot, projectID string) *BotSession {
	if s := a.activeSession(bot.ID, projectID); s != nil {
		if s.WindowTokens <= 0 {
			s.WindowTokens = a.contextWindowFor(bot)
		}
		return s
	}
	seg := 1
	for _, s := range a.store.State.Sessions {
		if s.BotID == bot.ID && s.ProjectID == projectID && s.Segment >= seg {
			seg = s.Segment + 1
		}
	}
	now := time.Now()
	s := &BotSession{
		ID: a.store.NextID("session"), BotID: bot.ID, ProjectID: projectID,
		Segment: seg, Status: "active", UsageSource: "estimate",
		PiSessionName: fmt.Sprintf("herdingcats-%s-%d", bot.ID, seg),
		WindowTokens:  a.contextWindowFor(bot),
		CreatedAt:     now, UpdatedAt: now,
	}
	a.store.State.Sessions = append(a.store.State.Sessions, s)
	return s
}

func sessionPct(s *BotSession) int {
	if s == nil || s.WindowTokens <= 0 {
		return 0
	}
	return int(s.UsedTokens * 100 / s.WindowTokens)
}

// contextHealthLabel: plain zh-TW meter label.
func contextHealthLabel(pct int) string {
	switch {
	case pct >= 70:
		return "🔴 建議交接（會自動開新段落）"
	case pct >= 60:
		return "🟠 偏高（已做交接摘要）"
	case pct >= 40:
		return "🟡 偏高（已清理工具輸出）"
	default:
		return "🟢 健康"
	}
}

var filePathRe = regexp.MustCompile(`[\w./\\-]+\.(go|ts|tsx|js|jsx|py|java|md|json|yaml|yml|toml|sql|html|css|sh|ps1)\b`)

// buildCheckpointSummary: rule-based summary (no model tokens spent):
// decisions, files, open questions, next steps, recent exchanges.
func buildCheckpointSummary(s *BotSession) string {
	var decisions, questions, next []string
	files := map[string]bool{}
	var recent []string
	for _, t := range s.Turns {
		for _, line := range strings.Split(t.Text, "\n") {
			l := strings.TrimSpace(line)
			if l == "" {
				continue
			}
			low := strings.ToLower(l)
			switch {
			case strings.Contains(l, "決定") || strings.Contains(low, "decision") || strings.Contains(l, "採用") || strings.Contains(l, "結論"):
				decisions = append(decisions, truncateRunes(l, 160))
			case strings.HasSuffix(l, "?") || strings.HasSuffix(l, "？"):
				questions = append(questions, truncateRunes(l, 160))
			case strings.Contains(l, "下一步") || strings.Contains(low, "todo") || strings.Contains(l, "待辦"):
				next = append(next, truncateRunes(l, 160))
			}
			for _, f := range filePathRe.FindAllString(l, -1) {
				files[f] = true
			}
		}
	}
	for i := len(s.Turns) - 1; i >= 0 && len(recent) < 4; i-- {
		t := s.Turns[i]
		recent = append([]string{fmt.Sprintf("- [%s] %s", t.Role, truncateRunes(strings.ReplaceAll(t.Text, "\n", " "), 200))}, recent...)
	}
	uniq := func(in []string, max int) []string {
		seen := map[string]bool{}
		var out []string
		for _, v := range in {
			if !seen[v] {
				seen[v] = true
				out = append(out, "- "+v)
			}
			if len(out) >= max {
				break
			}
		}
		if len(out) == 0 {
			out = []string{"- （無）"}
		}
		return out
	}
	var fl []string
	for f := range files {
		fl = append(fl, f)
	}
	sort.Strings(fl)
	if len(fl) > 12 {
		fl = fl[:12]
	}
	if len(fl) == 0 {
		fl = []string{"（無）"}
	}
	return Redact(strings.Join([]string{
		fmt.Sprintf("## 交接摘要（%s 第 %d 段，%d 輪對話）", s.BotID, s.Segment, len(s.Turns)),
		"", "### 決策", strings.Join(uniq(decisions, 8), "\n"),
		"", "### 相關檔案", "- " + strings.Join(fl, "、"),
		"", "### 未解問題", strings.Join(uniq(questions, 6), "\n"),
		"", "### 下一步", strings.Join(uniq(next, 6), "\n"),
		"", "### 最近對話", strings.Join(recent, "\n"),
	}, "\n"))
}

func (a *app) saveCheckpoint(s *BotSession, reason string) *ContextCheckpoint {
	cp := &ContextCheckpoint{
		ID: a.store.NextID("ctx"), SessionID: s.ID, BotID: s.BotID,
		ProjectID: s.ProjectID, Reason: reason,
		Summary: buildCheckpointSummary(s), UsedPct: sessionPct(s),
		CreatedAt: time.Now(),
	}
	a.store.State.ContextCheckpts = append(a.store.State.ContextCheckpts, cp)
	s.CheckpointID = cp.ID
	a.store.Audit("context.checkpoint", fmt.Sprintf("%s bot=%s reason=%s pct=%d", cp.ID, s.BotID, reason, cp.UsedPct))
	return cp
}

// trimSessionToolOutputs （40% 門檻）: shrink stored tool outputs and very
// long assistant turns; returns chars saved.
func trimSessionToolOutputs(s *BotSession) int {
	saved := 0
	for i := range s.Turns {
		t := &s.Turns[i]
		if len([]rune(t.ToolOutput)) > 600 {
			old := len([]rune(t.ToolOutput))
			t.ToolOutput = truncateRunes(t.ToolOutput, 300) + "\n…（工具輸出已清理）…\n" + tailRunes(t.ToolOutput, 200)
			saved += old - len([]rune(t.ToolOutput))
			t.Trimmed = true
		}
		if t.Role == "assistant" && len([]rune(t.Text)) > 6000 {
			old := len([]rune(t.Text))
			t.Text = truncateRunes(t.Text, 2500) + "\n…（長回覆已清理，重點在交接摘要）…\n" + tailRunes(t.Text, 1000)
			saved += old - len([]rune(t.Text))
			t.Trimmed = true
		}
	}
	return saved
}

func tailRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[len(r)-n:])
}

// rotateSession closes the segment and opens the next with handoff summary
// injected on the next run. The user keeps talking to the same Bot.
func (a *app) rotateSession(bot *Bot, s *BotSession, reason string) *BotSession {
	cp := a.saveCheckpoint(s, reason)
	s.Status = "rotated"
	s.UpdatedAt = time.Now()
	now := time.Now()
	ns := &BotSession{
		ID: a.store.NextID("session"), BotID: s.BotID, ProjectID: s.ProjectID,
		Segment: s.Segment + 1, Status: "active", UsageSource: "estimate",
		PiSessionName:  fmt.Sprintf("herdingcats-%s-%d", s.BotID, s.Segment+1),
		WindowTokens:   a.contextWindowFor(bot),
		HandoffSummary: cp.Summary, HandoffPending: true,
		CheckpointID: cp.ID,
		LastNotice:   fmt.Sprintf("已自動開新段落（第 %d 段）並帶上交接摘要，Bot 記得重點，你不用重新交代。", s.Segment+1),
		CreatedAt:    now, UpdatedAt: now,
	}
	ns.UsedTokens = estimateTokens(cp.Summary)
	a.store.State.Sessions = append(a.store.State.Sessions, ns)
	a.store.Audit("context.rotate", fmt.Sprintf("%s -> %s bot=%s reason=%s", s.ID, ns.ID, s.BotID, reason))
	return ns
}

// recordContextTurn appends a completed exchange and applies thresholds.
// Caller holds a.mu. Temporary tasks never write session/memory.
func (a *app) recordContextTurn(bot *Bot, t *Task, result string, usage *Usage) {
	if t.Temporary || bot == nil {
		return
	}
	s := a.ensureSession(bot, t.ProjectID)
	if s.Temporary {
		return // 暫時對話: nothing recorded
	}
	now := time.Now()
	s.Turns = append(s.Turns,
		SessionTurn{Role: "user", Text: truncateRunes(t.Objective, 8000), Tokens: estimateTokens(t.Objective), TaskID: t.ID, At: now},
		SessionTurn{Role: "assistant", Text: truncateRunes(result, 12000), Tokens: estimateTokens(result), TaskID: t.ID, At: now})
	if usage != nil && usage.InputTokens != nil && *usage.InputTokens > 0 {
		// Pi-reported input tokens ≈ current context occupancy.
		s.UsedTokens = *usage.InputTokens
		if usage.OutputTokens != nil {
			s.UsedTokens += *usage.OutputTokens
		}
		s.UsageSource = "pi"
	} else {
		var sum int64
		for _, tn := range s.Turns {
			sum += tn.Tokens + estimateTokens(tn.ToolOutput)
		}
		if s.HandoffSummary != "" {
			sum += estimateTokens(s.HandoffSummary)
		}
		s.UsedTokens = sum
		s.UsageSource = "estimate"
	}
	s.UpdatedAt = now
	set := a.contextSettings()
	pct := sessionPct(s)
	switch {
	case pct >= set.RotatePct:
		a.rotateSession(bot, s, "rotate")
	case pct >= set.CheckpointPct:
		if s.CheckpointID == "" || s.LastNotice == "" {
			cp := a.saveCheckpoint(s, "threshold")
			_ = cp
			s.LastNotice = "對話有點長了，已自動整理交接摘要（決策/檔案/未解問題/下一步），繼續聊沒問題。"
		}
		trimSessionToolOutputs(s)
	case pct >= set.TrimPct:
		if trimSessionToolOutputs(s) > 0 && s.LastNotice == "" {
			s.LastNotice = "已清理舊的工具輸出，讓 Bot 保持清醒。"
		}
	}
}

// handoffPrefix returns (and consumes) the pending handoff injection.
func (a *app) handoffPrefix(botID, projectID string) string {
	s := a.activeSession(botID, projectID)
	if s == nil || !s.HandoffPending || s.HandoffSummary == "" {
		return ""
	}
	s.HandoffPending = false
	return "## 上一段對話交接摘要（自動帶入，請延續，不要要求使用者重述）\n\n" + s.HandoffSummary + "\n"
}

// compactSession （整理記憶）: checkpoint + collapse old turns into one
// summary turn, freeing estimated context.
func (a *app) compactSession(bot *Bot, projectID string) (*BotSession, *ContextCheckpoint) {
	s := a.ensureSession(bot, projectID)
	cp := a.saveCheckpoint(s, "manual")
	keep := 4
	if len(s.Turns) > keep {
		summary := SessionTurn{Role: "summary", Text: cp.Summary, Tokens: estimateTokens(cp.Summary), At: time.Now()}
		s.Turns = append([]SessionTurn{summary}, s.Turns[len(s.Turns)-keep:]...)
	}
	trimSessionToolOutputs(s)
	var sum int64
	for _, tn := range s.Turns {
		sum += tn.Tokens
	}
	s.UsedTokens = sum
	s.UsageSource = "estimate"
	s.LastNotice = "已整理記憶：舊對話濃縮成交接摘要，Bot 記得重點。"
	s.UpdatedAt = time.Now()
	return s, cp
}

// markInterruptedSessions: after restart, sessions whose last task was
// running are honestly marked interrupted with a recovery notice; the
// segment itself remains resumable (mapping bot+project -> segment).
func (a *app) markInterruptedSessions() {
	running := map[string]bool{}
	for _, t := range a.store.State.Tasks {
		if t.Status == "Running" {
			running[t.BotID+"|"+t.ProjectID] = true
		}
	}
	for _, s := range a.store.State.Sessions {
		if s.Status == "active" && running[s.BotID+"|"+s.ProjectID] {
			s.LastNotice = "上次工作被中斷（程式重新啟動），對話段落已保留，可以直接繼續聊或重跑任務。"
			a.store.Audit("context.interrupted", s.ID+" bot="+s.BotID)
		}
	}
}

// layeredMemory labels the five memory layers for the memory page.
// Personal memory is never shared by default; project memory is shared
// across Bots in the same project; team memory is an opt-in file.
func (a *app) layeredMemory(bot *Bot, projectID string) []map[string]any {
	s := a.activeSession(bot.ID, projectID)
	working := "（尚無對話）"
	if s != nil {
		working = fmt.Sprintf("第 %d 段對話，%d 輪，context %d%%（%s）", s.Segment, len(s.Turns), sessionPct(s), contextHealthLabel(sessionPct(s)))
	}
	personal := readBotMemories(bot)
	var projectFacts []string
	projName := ""
	if p := a.findProject(projectID); p != nil {
		projName = p.Name
		projectFacts = append(projectFacts, p.Notes...)
	}
	// project-scoped memories in state are shared across bots
	for _, m := range a.store.State.Memories {
		if m.Scope == "project" && (projectID == "" || m.Owner == projectID) {
			projectFacts = append(projectFacts, m.Title+": "+m.Body)
		}
	}
	team := a.teamMemoryFacts()
	var skills []string
	for _, sk := range a.store.State.LearnedSkills {
		for _, id := range sk.BotIDs {
			if id == bot.ID {
				skills = append(skills, sk.Name)
			}
		}
	}
	return []map[string]any{
		{"layer": "working", "label": "🧵 工作記憶（當前對話）", "detail": working, "shared": false},
		{"layer": "personal", "label": "🔒 個人記憶（只屬於這位 Bot，預設不分享）", "facts": personal, "shared": false},
		{"layer": "project", "label": "📁 專案記憶（同專案 Bot 共用）" + projName, "facts": projectFacts, "shared": true},
		{"layer": "team", "label": "👥 團隊記憶（opt-in 檔案 TEAM.md）", "facts": team, "shared": len(team) > 0},
		{"layer": "skill", "label": "🎓 技能記憶（已驗證流程）", "facts": skills, "shared": false},
	}
}

// teamMemoryFacts reads opt-in TEAM.md in HERDINGCATS_HOME (one fact/line).
func (a *app) teamMemoryFacts() []string {
	data, err := os.ReadFile(a.store.Home + "/TEAM.md")
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		l := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "- "))
		if l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

// contextStatus is the API/CLI view of one bot's context meter.
func (a *app) contextStatus(bot *Bot, projectID string) map[string]any {
	s := a.ensureSession(bot, projectID)
	pct := sessionPct(s)
	src := "估算值"
	if s.UsageSource == "pi" {
		src = "Pi 回報"
	}
	return map[string]any{
		"bot": bot.ID, "project_id": projectID, "session_id": s.ID,
		"segment": s.Segment, "turns": len(s.Turns),
		"used_tokens": s.UsedTokens, "window_tokens": s.WindowTokens,
		"pct": pct, "health": contextHealthLabel(pct),
		"usage_source": s.UsageSource, "usage_label": src,
		"notice": s.LastNotice, "checkpoint_id": s.CheckpointID,
		"temporary": s.Temporary,
		"layers":    a.layeredMemory(bot, projectID),
	}
}

func (a *app) cmdContext(args []string) error {
	pos, flags := parseArgs(args)
	if len(pos) < 2 {
		return usageErr("context show|compact|rotate|handoff <bot> [--project <id>] [--window <tokens>]")
	}
	bot, err := FindBot(a.store.Home, pos[1])
	if err != nil {
		return err
	}
	projectID := flags["project"]
	if projectID == "" {
		if p := a.currentProject(); p != nil {
			projectID = p.ID
		}
	}
	if w := flags["window"]; w != "" {
		if n := parseContextWindow(w); n > 0 {
			a.contextSettings().WindowTokens = n
		}
	}
	switch pos[0] {
	case "show":
		st := a.contextStatus(bot, projectID)
		if a.json {
			a.printJSON(st)
			return nil
		}
		a.printf("%s context：第 %d 段，%d 輪，約 %d / %d tokens（%d%%，%s，%s）",
			bot.Name, st["segment"], st["turns"], st["used_tokens"], st["window_tokens"], st["pct"], st["health"], st["usage_label"])
		if n, _ := st["notice"].(string); n != "" {
			a.printf("💡 %s", n)
		}
		for _, l := range a.layeredMemory(bot, projectID) {
			a.printf("  %s", l["label"])
			if facts, ok := l["facts"].([]string); ok {
				for _, f := range facts {
					a.printf("    - %s", f)
				}
			}
			if d, ok := l["detail"].(string); ok && d != "" {
				a.printf("    %s", d)
			}
		}
	case "compact":
		s, cp := a.compactSession(bot, projectID)
		a.store.Save()
		a.printf("✅ 已整理記憶（%s）：現在約 %d%%。交接摘要：\n%s", cp.ID, sessionPct(s), cp.Summary)
	case "rotate":
		s := a.ensureSession(bot, projectID)
		ns := a.rotateSession(bot, s, "manual")
		a.store.Save()
		a.printf("✅ 已開新段落（第 %d 段），交接摘要會自動帶入下一句對話。", ns.Segment)
	case "handoff":
		s := a.activeSession(bot.ID, projectID)
		if s == nil || s.HandoffSummary == "" {
			// fall back to latest checkpoint for this bot
			for i := len(a.store.State.ContextCheckpts) - 1; i >= 0; i-- {
				if a.store.State.ContextCheckpts[i].BotID == bot.ID {
					a.printf("%s", a.store.State.ContextCheckpts[i].Summary)
					return nil
				}
			}
			a.printf("（還沒有交接摘要）")
			return nil
		}
		a.printf("%s", s.HandoffSummary)
	default:
		return usageErr("context show|compact|rotate|handoff <bot>")
	}
	a.store.Save()
	return nil
}
