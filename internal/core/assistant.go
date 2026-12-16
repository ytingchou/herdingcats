package core

// General Assistant excellence (v0.18): the default Bot must always
// exist, remember the conversation, actually complete work (see
// executionContract + follow-through in runtime.go), and offer honest
// rule-based follow-up suggestions + quick actions the UI can reuse.

import (
	"os"
	"path/filepath"
	"strings"

	"herdingcats/templates"
)

// ensureAssistantBot reinstalls the built-in assistant template if the
// Bot was deleted/never installed, so default routing never dead-ends.
// Existing (customized) assistant files are never overwritten.
func (a *app) ensureAssistantBot() (*Bot, error) {
	if bot, err := FindBot(a.store.Home, "assistant"); err == nil {
		return bot, nil
	}
	dir := filepath.Join(a.store.Home, "bots", "assistant")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	for _, name := range []string{"bot.yaml", "SOUL.md", "AGENTS.md", "examples.md"} {
		dest := filepath.Join(dir, name)
		if _, err := os.Stat(dest); err == nil {
			continue
		}
		data, err := templates.FS.ReadFile("bots/assistant/" + name)
		if err != nil {
			continue
		}
		if err := os.WriteFile(dest, data, 0o600); err != nil {
			return nil, err
		}
	}
	a.store.Audit("assistant.ensure", "reinstalled built-in assistant template")
	return FindBot(a.store.Home, "assistant")
}

// conversationPrefix injects recent turns of this Bot's session so a
// fresh Pi RPC process still remembers the conversation. Bounded
// (last 12 turns / ~9000 runes), excludes the current task's own
// turns, redacted. Caller holds a.mu (runTaskOpts segment).
func (a *app) conversationPrefix(botID, projectID, currentTaskID string) string {
	s := a.activeSession(botID, projectID)
	if s == nil || s.Temporary || len(s.Turns) == 0 {
		return ""
	}
	var turns []SessionTurn
	for _, tn := range s.Turns {
		if tn.TaskID == currentTaskID && currentTaskID != "" {
			continue
		}
		if strings.TrimSpace(tn.Text) == "" {
			continue
		}
		turns = append(turns, tn)
	}
	if len(turns) > 12 {
		turns = turns[len(turns)-12:]
	}
	if len(turns) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("## 先前對話（同一位 Bot 的記憶，請延續上下文，不要要求使用者重述）\n\n")
	budget := 9000
	for _, tn := range turns {
		who := "使用者"
		switch tn.Role {
		case "assistant":
			who = "你（Bot）"
		case "summary":
			who = "摘要"
		}
		text := truncateRunes(Redact(tn.Text), 1500)
		line := who + "：" + text + "\n"
		if budget-len([]rune(line)) < 0 {
			break
		}
		budget -= len([]rune(line))
		b.WriteString(line)
	}
	return b.String()
}

// FollowUpSuggestion is one rule-based next-step chip for the UI.
// Text is a ready-to-send follow-up prompt (job action follow-up or a
// new job); Action is the job action to invoke when applicable.
type FollowUpSuggestion struct {
	Label  string `json:"label"`
	Text   string `json:"text"`
	Action string `json:"action"` // follow-up|regenerate|retry
}

// followUpSuggestions derives honest next steps from objective/result/
// status. Rule-based only: it never claims the Bot suggested these.
func followUpSuggestions(objective, result, status string) []FollowUpSuggestion {
	obj := strings.ToLower(objective)
	res := strings.ToLower(result)
	var out []FollowUpSuggestion
	add := func(label, text, action string) {
		if len(out) < 4 {
			out = append(out, FollowUpSuggestion{Label: label, Text: text, Action: action})
		}
	}
	switch status {
	case "error", "failed", "interrupted", "cancelled":
		add("🔁 重跑一次", "", "retry")
		add("🔍 先分析失敗原因再做", "先分析上次失敗的原因（不要重複同樣做法），說明後再實際完成原本的任務。", "follow-up")
		return out
	case "running":
		return nil
	}
	// Completed-ish: tailor by content.
	if strings.Contains(obj, "翻譯") || strings.Contains(obj, "translate") {
		add("🌐 換個語氣再譯一次", "把剛才的譯文改成更正式/更口語的版本（選一種並說明），保留術語一致。", "follow-up")
		add("📝 附上術語對照表", "列出剛才翻譯用到的關鍵術語對照表（原文/譯文/為什麼這樣譯）。", "follow-up")
	}
	if strings.Contains(obj, "摘要") || strings.Contains(obj, "總結") || strings.Contains(obj, "整理") || strings.Contains(obj, "summary") {
		add("✅ 整理成待辦清單", "把剛才的重點整理成待辦清單：事項/負責人（不明寫待確認）/期限（不明寫待確認）。", "follow-up")
		add("🔎 展開其中一點", "挑剛才最重要的一點深入說明，附理由與風險。", "follow-up")
	}
	if looksCodeChanging(objective) || strings.Contains(res, "```") {
		add("🧪 補測試並跑過", "為剛才的修改補上測試並實際執行，把結果（通過/失敗輸出）回報給我。", "follow-up")
		add("👀 自我審查一次", "審查剛才的修改：找 bug、邊界情況與未驗證的部分，實際修正後回報證據。", "follow-up")
	}
	if strings.Contains(obj, "週報") || strings.Contains(obj, "report") || strings.Contains(obj, "報表") {
		add("📊 加上本週數字", "在剛才的報告補上本週關鍵數字（有來源才寫，沒有就標待確認，不要編造）。", "follow-up")
	}
	add("✂️ 精簡成重點版", "把剛才的回覆精簡成 5 行以內的重點版。", "follow-up")
	add("🔄 換個做法重做", "", "regenerate")
	return out
}

// QuickAction is a one-tap starter the UI renders; sending it reuses
// POST /api/jobs {text, bot} — no separate execution path.
type QuickAction struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Text  string `json:"text"`
	Bot   string `json:"bot"`
}

func quickActions() []QuickAction {
	return []QuickAction{
		{ID: "summarize", Label: "📝 整理重點", Text: "幫我把下面內容整理成重點、待辦與待確認事項：\n", Bot: "assistant"},
		{ID: "translate", Label: "🌐 翻譯", Text: "把下面內容翻成繁體中文，保留術語並附術語對照：\n", Bot: "assistant"},
		{ID: "draft", Label: "✉️ 寫一封信/訊息", Text: "幫我寫一封禮貌清楚的訊息，主旨是：", Bot: "assistant"},
		{ID: "explain", Label: "💡 解釋概念", Text: "用簡單例子解釋這個概念，並給一個實際應用：", Bot: "assistant"},
		{ID: "plan", Label: "🗂️ 規劃步驟", Text: "幫我把這件事拆成可執行步驟，標出先後順序與風險：", Bot: "assistant"},
		{ID: "fix-bug", Label: "🐛 修 bug", Text: "幫我修這個 bug，先重現、找根因、修正並跑測試驗證：", Bot: "assistant"},
		{ID: "weekly", Label: "📊 寫週報", Text: "幫我整理本週工作週報（完成/進行中/下週計畫/風險）：", Bot: "weekly-reporter"},
		{ID: "meeting", Label: "🎙️ 會議記錄整理", Text: "把下面會議記錄整理成決策、待辦（負責人/期限）與未解問題：\n", Bot: "meeting-assistant"},
	}
}

// assistantPayload is GET /api/assistant: default Bot + pi_status +
// quick actions + conversation memory summary for the home/chat UI.
func (a *app) assistantPayload() map[string]any {
	bot, err := a.ensureAssistantBot()
	// Cached snapshot: this runs under the web dispatch lock and must
	// never exec pi per request.
	status := a.piStatusCached(sharedCapabilities(), a.aiConfigured(), a.aiSource())
	out := map[string]any{
		"pi_status": status, "demo": status.Demo,
		"demo_reason_code": status.ReasonCode, "demo_reason": status.Reason,
		"quick_actions": quickActions(),
		"default_bot":   "assistant",
	}
	if err != nil || bot == nil {
		out["error"] = "通用助理 Bot 不存在且無法自動建立"
		return out
	}
	out["bot"] = botView(bot)
	a.mu.Lock()
	s := a.activeSession(bot.ID, "")
	turns := 0
	var recent []map[string]any
	if s != nil {
		turns = len(s.Turns)
		start := 0
		if len(s.Turns) > 6 {
			start = len(s.Turns) - 6
		}
		for _, tn := range s.Turns[start:] {
			recent = append(recent, map[string]any{
				"role": tn.Role, "text": truncateRunes(Redact(tn.Text), 500),
				"task_id": tn.TaskID, "at": tn.At})
		}
	}
	a.mu.Unlock()
	if recent == nil {
		recent = []map[string]any{}
	}
	out["conversation"] = map[string]any{"turns": turns, "recent": recent,
		"memory_persisted": true}
	return out
}
