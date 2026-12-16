package core

// 成果庫 (Artifacts): every completed Bot output is saved as a versioned
// artifact that lives independently of chat history — preview, copy,
// download, version diff, restore, hand to another Bot (@bot review this
// artifact vN), or keep editing through a Bot. Restore/handoff append new
// versions; history is never destroyed.

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

const maxArtifactBytes = 512 << 10

var artifactKinds = map[string]string{
	"markdown": "📄 文件", "mermaid": "🗺️ 架構圖", "api-spec": "🔌 API Spec",
	"sql": "🗄️ SQL", "report": "📊 報告", "diff": "🔀 Code Diff",
	"test-report": "🧪 測試報告", "html": "🌐 HTML 原型",
	"csv": "🧮 表格", "json": "🧾 JSON", "chart": "📈 圖表",
	"slides": "📽️ 簡報", "sheet": "🧮 試算表",
}

func detectArtifactKind(content, objective string) string {
	lower := strings.ToLower(content)
	obj := strings.ToLower(objective)
	switch {
	case strings.Contains(lower, "```mermaid") || strings.HasPrefix(strings.TrimSpace(lower), "flowchart") ||
		strings.HasPrefix(strings.TrimSpace(lower), "sequencediagram"):
		return "mermaid"
	case strings.Contains(lower, "openapi:") || strings.Contains(lower, "\"openapi\"") ||
		(strings.Contains(obj, "api") && (strings.Contains(lower, "paths:") || strings.Contains(lower, "endpoint"))):
		return "api-spec"
	case strings.Contains(content, "\n@@ ") || (strings.Contains(content, "--- a/") && strings.Contains(content, "+++ b/")):
		return "diff"
	case strings.HasPrefix(strings.TrimSpace(lower), "{") || strings.HasPrefix(strings.TrimSpace(lower), "["):
		return "json"
	case isCSVContent(content):
		return "csv"
	case strings.Contains(lower, "<!doctype html") || strings.Contains(lower, "<html"):
		return "html"
	case strings.Contains(obj, "sql") || strings.HasPrefix(strings.TrimSpace(lower), "select ") ||
		strings.Contains(lower, "\nselect ") && strings.Contains(lower, " from "):
		return "sql"
	case strings.Contains(obj, "測試") && (strings.Contains(lower, "pass") || strings.Contains(lower, "fail") || strings.Contains(content, "通過")):
		return "test-report"
	case strings.Contains(obj, "週報") || strings.Contains(obj, "報告") || strings.Contains(obj, "report") || strings.Contains(obj, "摘要"):
		return "report"
	default:
		return "markdown"
	}
}

func artifactTitle(objective string) string {
	t := strings.TrimSpace(strings.Split(objective, "\n")[0])
	t = strings.TrimPrefix(t, "## 任務")
	if t == "" {
		t = "未命名成果"
	}
	return truncateRunes(t, 60)
}

func (a *app) findArtifact(id string) *Artifact {
	for _, art := range a.store.State.Artifacts {
		if art.ID == id {
			return art
		}
	}
	return nil
}

func (art *Artifact) version(n int) *ArtifactVersion {
	for i := range art.Versions {
		if art.Versions[i].Version == n {
			return &art.Versions[i]
		}
	}
	return nil
}

func (art *Artifact) current() *ArtifactVersion { return art.version(art.CurrentVersion) }

func (a *app) createArtifact(title, kind, content, botID, taskID, projectID, projectName, note string) *Artifact {
	if kind == "" {
		kind = detectArtifactKind(content, title)
	}
	if _, ok := artifactKinds[kind]; !ok {
		kind = "markdown"
	}
	if len(content) > maxArtifactBytes {
		content = content[:maxArtifactBytes] + "\n\n…（內容過長，成果庫只保存前段；完整內容在任務紀錄）"
	}
	now := time.Now()
	art := &Artifact{
		ID: a.store.NextID("artifact"), Title: title, Kind: kind,
		BotID: botID, TaskID: taskID, ProjectID: projectID, ProjectName: projectName,
		CurrentVersion: 1, CreatedAt: now, UpdatedAt: now,
		Versions: []ArtifactVersion{{Version: 1, Content: content, Note: note, BotID: botID, TaskID: taskID, CreatedAt: now}},
	}
	a.store.State.Artifacts = append(a.store.State.Artifacts, art)
	a.store.Audit("artifact.create", art.ID+" kind="+kind+" bot="+botID)
	return art
}

func (a *app) addArtifactVersion(art *Artifact, content, note, botID, taskID string) *ArtifactVersion {
	if len(content) > maxArtifactBytes {
		content = content[:maxArtifactBytes] + "\n\n…（內容過長，成果庫只保存前段）"
	}
	n := 1
	for _, v := range art.Versions {
		if v.Version >= n {
			n = v.Version + 1
		}
	}
	art.Versions = append(art.Versions, ArtifactVersion{
		Version: n, Content: content, Note: note, BotID: botID, TaskID: taskID, CreatedAt: time.Now(),
	})
	art.CurrentVersion = n
	art.UpdatedAt = time.Now()
	if botID != "" {
		art.BotID = botID
	}
	a.store.Audit("artifact.version", fmt.Sprintf("%s v%d %s", art.ID, n, note))
	return &art.Versions[len(art.Versions)-1]
}

// captureArtifact is called from applyResult (store lock held) when a task
// completes: the output becomes a new artifact, or a new version of the
// handoff target. Eval/temporary tasks never pollute the library.
func (a *app) captureArtifact(bot *Bot, t *Task, result string) {
	if t.Temporary || t.Source == "eval" || strings.TrimSpace(result) == "" {
		return
	}
	if t.ArtifactID != "" {
		if art := a.findArtifact(t.ArtifactID); art != nil {
			a.addArtifactVersion(art, result, "由 "+bot.ID+" 交接處理", bot.ID, t.ID)
			t.Artifacts = appendUnique(t.Artifacts, art.ID)
			t.OutputKind, t.OutputReason = "artifact", "交接成果的新版本。"
			return
		}
	}
	for _, art := range a.store.State.Artifacts {
		if art.TaskID == t.ID {
			return // already captured (retry/resume)
		}
	}
	if t.SpaceID != "" {
		return
	}
	dec := decideOutput(t.Objective, result)
	t.OutputKind, t.OutputReason = dec.Kind, dec.Reason
	switch dec.Kind {
	case "space":
		m, problems := a.createSpaceFromPrompt(t.Objective, bot.ID)
		if len(problems) == 0 {
			t.SpaceID = m.ID
		} else {
			// Space creation failed: fall back to artifact, say so.
			art := a.createArtifact(artifactTitle(t.Objective), "", dec.Content, bot.ID, t.ID, t.ProjectID, t.ProjectName, "空間建立失敗，改存成果")
			t.Artifacts = appendUnique(t.Artifacts, art.ID)
			t.OutputKind = "artifact"
			t.OutputReason = "原本想做成空間但建立失敗（" + problems[0] + "），先存成成果。"
		}
	case "artifact":
		art := a.createArtifact(artifactTitle(t.Objective), "", dec.Content, bot.ID, t.ID, t.ProjectID, t.ProjectName, "交付物自動保存")
		t.Artifacts = appendUnique(t.Artifacts, art.ID)
	case "chat":
		// Conversational reply: stays in conversation history only.
	}
}

func appendUnique(in []string, v string) []string {
	for _, x := range in {
		if x == v {
			return in
		}
	}
	return append(in, v)
}

// diffLines returns a capped unified-style line diff (LCS based).
func diffLines(oldText, newText string) []string {
	oldL := strings.Split(oldText, "\n")
	newL := strings.Split(newText, "\n")
	if len(oldL) > 400 || len(newL) > 400 {
		return promptDiffSummary("內容", oldText, newText)
	}
	// LCS table
	dp := make([][]int, len(oldL)+1)
	for i := range dp {
		dp[i] = make([]int, len(newL)+1)
	}
	for i := len(oldL) - 1; i >= 0; i-- {
		for j := len(newL) - 1; j >= 0; j-- {
			if oldL[i] == newL[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var out []string
	i, j := 0, 0
	for i < len(oldL) && j < len(newL) {
		switch {
		case oldL[i] == newL[j]:
			out = append(out, "  "+oldL[i])
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			out = append(out, "- "+oldL[i])
			i++
		default:
			out = append(out, "+ "+newL[j])
			j++
		}
	}
	for ; i < len(oldL); i++ {
		out = append(out, "- "+oldL[i])
	}
	for ; j < len(newL); j++ {
		out = append(out, "+ "+newL[j])
	}
	if len(out) > 300 {
		out = append(out[:300], "…（diff 過長，只顯示前 300 行）")
	}
	return out
}

func sortedArtifacts(in []*Artifact) []*Artifact {
	out := append([]*Artifact{}, in...)
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out
}

// ---------- CLI ----------

func (a *app) cmdArtifact(args []string) error {
	if len(args) == 0 {
		return usageErr("artifact list|show <id> [--version N]|diff <id> [v1 v2]|restore <id> <version>|handoff <id> <bot> [\"指示\"]|add --title \"...\" [--kind markdown] [--file path|\"內容\"]")
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "list":
		arts := sortedArtifacts(a.store.State.Artifacts)
		if a.json {
			a.printJSON(arts)
			return nil
		}
		if len(arts) == 0 {
			a.printf("📦 成果庫是空的。Bot 完成任務後，成果會自動保存到這裡。")
			return nil
		}
		for _, art := range arts {
			a.printf("%s %s [%s] v%d bot=%s project=%s %s", art.ID, art.Title, artifactKinds[art.Kind],
				art.CurrentVersion, art.BotID, art.ProjectName, art.UpdatedAt.Format("2006-01-02 15:04"))
		}
		return nil
	case "show":
		if len(pos) < 1 {
			return usageErr("artifact show <id> [--version N]")
		}
		art := a.findArtifact(pos[0])
		if art == nil {
			return fmt.Errorf("找不到成果 %s（artifact list 看清單）", pos[0])
		}
		v := art.current()
		if flags["version"] != "" {
			var n int
			fmt.Sscanf(flags["version"], "%d", &n)
			v = art.version(n)
			if v == nil {
				return fmt.Errorf("成果 %s 沒有 v%d（目前共 %d 版）", art.ID, n, len(art.Versions))
			}
		}
		if a.json {
			a.printJSON(map[string]any{"artifact": art, "version": v})
			return nil
		}
		a.printf("%s %s [%s] v%d/%d bot=%s task=%s", art.ID, art.Title, artifactKinds[art.Kind],
			v.Version, len(art.Versions), v.BotID, v.TaskID)
		a.printf("---")
		a.printf("%s", v.Content)
		return nil
	case "diff":
		if len(pos) < 1 {
			return usageErr("artifact diff <id> [舊版 新版]")
		}
		art := a.findArtifact(pos[0])
		if art == nil {
			return fmt.Errorf("找不到成果 %s", pos[0])
		}
		from, to := art.CurrentVersion-1, art.CurrentVersion
		if len(pos) >= 3 {
			fmt.Sscanf(pos[1], "%d", &from)
			fmt.Sscanf(pos[2], "%d", &to)
		}
		ov, nv := art.version(from), art.version(to)
		if ov == nil || nv == nil {
			return fmt.Errorf("版本不存在（共 %d 版，目前 v%d）", len(art.Versions), art.CurrentVersion)
		}
		lines := diffLines(ov.Content, nv.Content)
		if a.json {
			a.printJSON(map[string]any{"id": art.ID, "from": from, "to": to, "diff": lines})
			return nil
		}
		a.printf("🔀 %s v%d → v%d", art.Title, from, to)
		for _, l := range lines {
			a.printf("%s", l)
		}
		return nil
	case "restore":
		if len(pos) < 2 {
			return usageErr("artifact restore <id> <version>")
		}
		art := a.findArtifact(pos[0])
		if art == nil {
			return fmt.Errorf("找不到成果 %s", pos[0])
		}
		var n int
		fmt.Sscanf(pos[1], "%d", &n)
		old := art.version(n)
		if old == nil {
			return fmt.Errorf("成果 %s 沒有 v%d", art.ID, n)
		}
		v := a.addArtifactVersion(art, old.Content, fmt.Sprintf("回復到 v%d", n), art.BotID, "")
		a.store.Save()
		a.printf("↩️ 已回復：%s 現在是 v%d（內容等同 v%d，歷史版本都還在）", art.Title, v.Version, n)
		return nil
	case "add":
		content := strings.Join(pos, " ")
		if flags["file"] != "" {
			data, err := os.ReadFile(flags["file"])
			if err != nil {
				return err
			}
			content = string(data)
		}
		if strings.TrimSpace(content) == "" {
			return usageErr("artifact add --title \"標題\" [--kind markdown] [--file path|\"內容\"]")
		}
		title := flags["title"]
		if title == "" {
			title = artifactTitle(content)
		}
		art := a.createArtifact(title, flags["kind"], content, flags["bot"], "", "", "", "手動新增")
		a.store.Save()
		a.printf("📦 已保存到成果庫：%s %s [%s] v1", art.ID, art.Title, artifactKinds[art.Kind])
		return nil
	case "handoff":
		if len(pos) < 2 {
			return usageErr("artifact handoff <id> <bot> [\"指示，預設請審查並改進\"] [--version N] [--demo]")
		}
		art := a.findArtifact(pos[0])
		if art == nil {
			return fmt.Errorf("找不到成果 %s", pos[0])
		}
		bot, err := FindBot(a.store.Home, pos[1])
		if err != nil {
			return err
		}
		v := art.current()
		if flags["version"] != "" {
			var n int
			fmt.Sscanf(flags["version"], "%d", &n)
			if vv := art.version(n); vv != nil {
				v = vv
			}
		}
		instruction := "請審查這份成果，指出問題並產出改進後的新版（完整內容，不要只給意見）。"
		if len(pos) > 2 {
			instruction = strings.Join(pos[2:], " ")
		}
		objective := fmt.Sprintf("%s\n\n## 成果：%s（%s v%d）\n\n%s", instruction, art.Title, art.ID, v.Version, v.Content)
		a.printf("🤝 交給 %s 處理成果「%s」v%d…", bot.ID, art.Title, v.Version)
		t, runErr := a.executeTaskOpts(bot, objective, nil, "", execOptions{
			forceDemo: flags["demo"] == "true", source: "artifact-handoff", artifactID: art.ID,
			useCurrentProject: true,
		})
		if t != nil && t.Status == "Completed" {
			a.printf("✅ 完成，成果「%s」已更新到 v%d（artifact diff %s 看差異）", art.Title, art.CurrentVersion, art.ID)
		}
		return runErr
	}
	return usageErr("artifact list|show|diff|restore|handoff|add")
}

func isCSVContent(content string) bool {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	if len(lines) < 2 {
		return false
	}
	n := strings.Count(lines[0], ",")
	return n >= 1 && strings.Count(lines[1], ",") == n && !strings.Contains(lines[0], " ")
}
