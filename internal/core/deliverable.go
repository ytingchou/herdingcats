package core

// Artifact vs Space decision (v0.19). The distinction users feel:
//   Artifact 成果 = one static deliverable file/report: versioned,
//     previewable, downloadable. One-off output.
//   Space 空間 = a living interactive app/board/dashboard whose data
//     keeps updating and gets used repeatedly.
//   Chat = conversational reply; NOT saved as an artifact (that was
//     the bug: 成果庫 filled with chat transcripts).
// The assistant decides itself and shows the reason in chat; the user
// can convert artifact<->space either way.

import "strings"

type outputDecision struct {
	Kind    string // artifact|space|chat
	Reason  string
	Content string // extracted deliverable (artifact only)
}

var spaceSignals = []string{
	"追蹤", "看板", "儀表板", "dashboard", "kanban", "持續更新", "一直更新",
	"每天更新", "每週更新", "進度管理", "待辦管理", "任務管理", "記帳",
	"庫存管理", "名單管理", "管理清單", "長期記錄", "持續記錄", "追蹤表",
	"tracker", "tracking board",
}

var artifactSignals = []string{
	"報告", "週報", "文件", "寫一篇", "文章", "摘要文件", "規格", "計畫書",
	"企劃", "簡報", "程式碼", "code", "csv", "json", "html", "表格",
	"清單文件", "會議記錄", "整理成", "產出", "交付", "report", "document",
}

func decideOutput(objective, result string) outputDecision {
	obj := strings.ToLower(objective)
	for _, kw := range spaceSignals {
		if strings.Contains(obj, kw) {
			return outputDecision{Kind: "space",
				Reason: "這需要持續更新與反覆使用（「" + kw + "」），所以做成活的空間，而不是一次性檔案。"}
		}
	}
	content, structured := extractDeliverable(result)
	kind := detectArtifactKind(content, objective)
	for _, kw := range artifactSignals {
		if strings.Contains(obj, kw) {
			return outputDecision{Kind: "artifact", Content: content,
				Reason: "這是一次性的交付物（「" + kw + "」），存進成果庫可預覽、下載與版本管理。"}
		}
	}
	if kind != "markdown" || structured {
		return outputDecision{Kind: "artifact", Content: content,
			Reason: "產出是結構化的文件/程式/表格，存進成果庫可預覽與下載。"}
	}
	return outputDecision{Kind: "chat",
		Reason: "這是一般對話回覆，只留在對話紀錄，不塞進成果庫。"}
}

// extractDeliverable pulls the deliverable out of a chat reply: the
// largest fenced block when present, else from the first heading,
// else the whole text. structured reports document-like shape.
func extractDeliverable(result string) (string, bool) {
	text := strings.TrimSpace(result)
	best := ""
	rest := text
	for {
		i := strings.Index(rest, "```")
		if i < 0 {
			break
		}
		rest = rest[i+3:]
		if nl := strings.Index(rest, "\n"); nl >= 0 {
			rest = rest[nl+1:]
		}
		j := strings.Index(rest, "```")
		if j < 0 {
			break
		}
		if block := strings.TrimSpace(rest[:j]); len(block) > len(best) {
			best = block
		}
		rest = rest[j+3:]
	}
	if len(best) >= 80 {
		return best, true
	}
	headings := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			headings++
		}
	}
	if headings >= 2 && len(text) > 600 {
		if i := strings.Index(text, "#"); i > 0 {
			return strings.TrimSpace(text[i:]), true
		}
		return text, true
	}
	tableRows := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "|") {
			tableRows++
		}
	}
	if tableRows >= 3 {
		return text, true
	}
	return text, false
}

// isChatLikeArtifact identifies legacy artifacts that are really chat
// transcripts (pre-v0.19 every reply was captured). Hidden by default.
func isChatLikeArtifact(art *Artifact) bool {
	if art.Kind != "markdown" && art.Kind != "report" {
		return false
	}
	v := art.current()
	if v == nil {
		return true
	}
	_, structured := extractDeliverable(v.Content)
	if art.Kind == "report" && strings.Contains(v.Content, "#") {
		return false
	}
	return !structured && len(v.Content) < 800
}
