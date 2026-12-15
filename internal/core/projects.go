package core

// Project binding: bind a local folder so Bots know where to work.
// cwd = project path (isolated worktree by default for code-changing tasks
// in git projects), AGENTS.md/README conventions injected truncated+redacted,
// per-project memory notes and default Bot/Group/model.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// expandUserPath handles ~, quotes, and Windows-style separators typed or
// pasted by colleagues (filepath handles native separators; on Windows both
// / and \ work, on POSIX a pasted C:\ path simply won't exist and errors
// plainly).
func expandUserPath(p string) string {
	p = strings.Trim(strings.TrimSpace(p), "\"'")
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, p[1:])
		}
	}
	return p
}

// validateProjectPath resolves and checks a folder. Symlinks are resolved
// explicitly and the resolved target is what gets stored (never silently
// followed later); filesystem roots are refused.
func validateProjectPath(p string) (string, error) {
	p = expandUserPath(p)
	if p == "" {
		return "", fmt.Errorf("請填專案資料夾路徑（例如把資料夾路徑貼上來）")
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("路徑看不懂：%s", p)
	}
	fi, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("找不到這個資料夾：%s（檢查路徑，或先在檔案總管複製路徑再貼上）", abs)
	}
	if !fi.IsDir() {
		return "", fmt.Errorf("這不是資料夾：%s（請綁定專案的資料夾，不是單一檔案）", abs)
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err == nil {
		abs = resolved
	}
	if abs == filepath.Dir(abs) {
		return "", fmt.Errorf("不能把整個磁碟根目錄綁成專案，請選專案資料夾")
	}
	return abs, nil
}

var stackHints = []struct{ file, label string }{
	{"go.mod", "Go"}, {"package.json", "Node.js"}, {"pom.xml", "Java/Maven"},
	{"build.gradle", "Java/Gradle"}, {"build.gradle.kts", "Kotlin/Gradle"},
	{"requirements.txt", "Python"}, {"pyproject.toml", "Python"},
	{"Cargo.toml", "Rust"}, {"composer.json", "PHP"}, {"Gemfile", "Ruby"},
	{"Dockerfile", "Docker"}, {"docker-compose.yml", "Docker Compose"},
	{"tsconfig.json", "TypeScript"}, {"angular.json", "Angular"},
	{"vite.config.ts", "Vite"}, {"next.config.js", "Next.js"},
}

// detectProject inspects a folder (read-only): git branch/dirty, stack
// hints, README/AGENTS.md presence.
func detectProject(path string) *Project {
	p := &Project{Path: path, Name: filepath.Base(path)}
	for _, h := range stackHints {
		if _, err := os.Stat(filepath.Join(path, h.file)); err == nil {
			p.Stack = append(p.Stack, h.label)
		}
	}
	for _, n := range []string{"README.md", "README.zh-TW.md", "README.txt", "README"} {
		if _, err := os.Stat(filepath.Join(path, n)); err == nil {
			p.HasReadme = true
			break
		}
	}
	if _, err := os.Stat(filepath.Join(path, "AGENTS.md")); err == nil {
		p.HasAgents = true
	}
	if top, _, err := ValidateRepo(path); err == nil {
		p.Git = true
		_ = top
		if br, err := gitRun(path, "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
			p.Branch = strings.TrimSpace(br)
		}
		if st, err := gitRun(path, "status", "--porcelain"); err == nil {
			p.Dirty = strings.TrimSpace(st) != ""
		}
	}
	return p
}

func projectIDFor(path, name string) string {
	sum := sha256.Sum256([]byte(path))
	base := slugify(name)
	if base == "" {
		base = "project"
	}
	return base + "-" + hex.EncodeToString(sum[:])[:6]
}

// addProject binds (or re-detects) a folder and makes it current.
func (a *app) addProject(path, name string) (*Project, error) {
	abs, err := validateProjectPath(path)
	if err != nil {
		return nil, err
	}
	det := detectProject(abs)
	now := time.Now()
	for _, p := range a.store.State.Projects {
		if p.Path == abs {
			// refresh detection, keep user settings
			p.Git, p.Branch, p.Dirty, p.Stack = det.Git, det.Branch, det.Dirty, det.Stack
			p.HasReadme, p.HasAgents = det.HasReadme, det.HasAgents
			if name != "" {
				p.Name = name
			}
			p.LastUsedAt = now
			a.store.State.CurrentProjectID = p.ID
			a.store.Save()
			return p, nil
		}
	}
	p := det
	if name != "" {
		p.Name = name
	}
	p.ID = projectIDFor(abs, p.Name)
	p.CreatedAt, p.LastUsedAt = now, now
	a.store.State.Projects = append(a.store.State.Projects, p)
	a.store.State.CurrentProjectID = p.ID
	a.store.Audit("project.add", p.ID+" "+abs)
	a.store.Save()
	return p, nil
}

func (a *app) findProject(idOrName string) *Project {
	for _, p := range a.store.State.Projects {
		if p.ID == idOrName || p.Name == idOrName || strings.HasPrefix(p.ID, idOrName) {
			return p
		}
	}
	return nil
}

func (a *app) currentProject() *Project {
	if a.store.State.CurrentProjectID == "" {
		return nil
	}
	return a.findProject(a.store.State.CurrentProjectID)
}

// sortedProjects: pinned first, then most recently used.
func (a *app) sortedProjects() []*Project {
	out := append([]*Project{}, a.store.State.Projects...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Pinned != out[j].Pinned {
			return out[i].Pinned
		}
		return out[i].LastUsedAt.After(out[j].LastUsedAt)
	})
	return out
}

// refreshProject re-detects git/stack state for display.
func (a *app) refreshProject(p *Project) {
	det := detectProject(p.Path)
	p.Git, p.Branch, p.Dirty, p.Stack = det.Git, det.Branch, det.Dirty, det.Stack
	p.HasReadme, p.HasAgents = det.HasReadme, det.HasAgents
}

// projectContext builds the conventions block injected into Bot prompts:
// AGENTS.md first, README excerpt, per-project notes. Truncated and
// secret-redacted; never the whole repo.
func (a *app) projectContext(p *Project) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## 專案：%s\n工作目錄：%s\n", p.Name, p.Path)
	if p.Git {
		fmt.Fprintf(&b, "Git 分支：%s%s\n", p.Branch, map[bool]string{true: "（有未提交變更）", false: ""}[p.Dirty])
	}
	if len(p.Stack) > 0 {
		fmt.Fprintf(&b, "技術棧：%s\n", strings.Join(p.Stack, "、"))
	}
	read := func(name string, limit int) {
		data, err := os.ReadFile(filepath.Join(p.Path, name))
		if err != nil {
			return
		}
		text := strings.TrimSpace(string(data))
		if len([]rune(text)) > limit {
			text = string([]rune(text)[:limit]) + "\n…（節錄）"
		}
		fmt.Fprintf(&b, "\n### %s\n%s\n", name, text)
	}
	if p.HasAgents {
		read("AGENTS.md", 3000)
	}
	if p.HasReadme {
		for _, n := range []string{"README.md", "README.zh-TW.md", "README.txt", "README"} {
			if _, err := os.Stat(filepath.Join(p.Path, n)); err == nil {
				read(n, 1500)
				break
			}
		}
	}
	if len(p.Notes) > 0 {
		b.WriteString("\n### 專案筆記\n")
		for _, n := range p.Notes {
			b.WriteString("- " + n + "\n")
		}
	}
	// per-project memories (scope=project, owner=project id)
	for _, m := range a.store.State.Memories {
		if m.Scope == "project" && m.Owner == p.ID {
			fmt.Fprintf(&b, "- （記憶）%s：%s\n", m.Title, truncate(m.Body, 300))
		}
	}
	out := Redact(b.String())
	if len([]rune(out)) > 6000 {
		out = string([]rune(out)[:6000]) + "\n…（專案上下文已截斷）"
	}
	return out
}

func projectView(p *Project, currentID string) map[string]any {
	return map[string]any{
		"id": p.ID, "name": p.Name, "path": p.Path, "git": p.Git,
		"branch": p.Branch, "dirty": p.Dirty, "stack": p.Stack,
		"has_readme": p.HasReadme, "has_agents": p.HasAgents, "pinned": p.Pinned,
		"default_bot": p.DefaultBot, "default_group": p.DefaultGroup,
		"default_model": p.DefaultModel, "notes": p.Notes,
		"current": p.ID == currentID, "last_used_at": p.LastUsedAt,
	}
}

func (a *app) cmdProject(args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "add":
		if len(pos) < 1 {
			return usageErr("project add <資料夾路徑> [--name 名稱]")
		}
		p, err := a.addProject(strings.Join(pos, " "), flags["name"])
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(projectView(p, a.store.State.CurrentProjectID))
			return nil
		}
		a.printf("📁 已綁定專案「%s」並設為目前專案", p.Name)
		a.printProject(p)
		a.printf("之後 ask / chat 會自動在這個專案工作；改程式的任務會開隔離 worktree（--no-worktree 可關）。")
		return nil
	case "list":
		if a.json {
			var views []map[string]any
			for _, p := range a.sortedProjects() {
				a.refreshProject(p)
				views = append(views, projectView(p, a.store.State.CurrentProjectID))
			}
			a.printJSON(views)
			return nil
		}
		if len(a.store.State.Projects) == 0 {
			a.printf("（還沒有綁定專案）herdingcats project add <資料夾路徑> 就能綁定，之後 Bot 自動知道在哪工作。")
			return nil
		}
		for _, p := range a.sortedProjects() {
			a.refreshProject(p)
			mark := "  "
			if p.ID == a.store.State.CurrentProjectID {
				mark = "👉"
			}
			pin := ""
			if p.Pinned {
				pin = " 📌"
			}
			a.printf("%s %s%s  %s", mark, p.Name, pin, p.Path)
			a.printf("     %s", projectSummary(p))
		}
		return nil
	case "show", "current":
		p := a.currentProject()
		if len(pos) > 0 {
			p = a.findProject(pos[0])
		}
		if p == nil {
			return fmt.Errorf("找不到專案（project list 看清單，或 project add <路徑> 綁定）")
		}
		a.refreshProject(p)
		if a.json {
			a.printJSON(projectView(p, a.store.State.CurrentProjectID))
			return nil
		}
		a.printProject(p)
		return nil
	case "use", "switch":
		if len(pos) < 1 {
			return usageErr("project use <專案名稱或 id>")
		}
		p := a.findProject(pos[0])
		if p == nil {
			return fmt.Errorf("找不到專案 %q（project list 看清單）", pos[0])
		}
		a.store.State.CurrentProjectID = p.ID
		p.LastUsedAt = time.Now()
		a.store.Save()
		a.printf("👉 目前專案：%s（%s）", p.Name, p.Path)
		return nil
	case "remove":
		if len(pos) < 1 {
			return usageErr("project remove <專案名稱或 id>")
		}
		p := a.findProject(pos[0])
		if p == nil {
			return fmt.Errorf("找不到專案 %q", pos[0])
		}
		kept := a.store.State.Projects[:0]
		for _, x := range a.store.State.Projects {
			if x.ID != p.ID {
				kept = append(kept, x)
			}
		}
		a.store.State.Projects = kept
		if a.store.State.CurrentProjectID == p.ID {
			a.store.State.CurrentProjectID = ""
		}
		a.store.Save()
		a.printf("已解除綁定「%s」（資料夾本身不會被動到）", p.Name)
		return nil
	case "pin", "unpin":
		if len(pos) < 1 {
			return usageErr("project %s <專案>", args[0])
		}
		p := a.findProject(pos[0])
		if p == nil {
			return fmt.Errorf("找不到專案 %q", pos[0])
		}
		p.Pinned = args[0] == "pin"
		a.store.Save()
		a.printf("📌 %s %s", p.Name, map[bool]string{true: "已釘選", false: "已取消釘選"}[p.Pinned])
		return nil
	case "note":
		// project note <專案> "<筆記>"  | project note --current "<筆記>"
		var p *Project
		var text string
		if flags["current"] == "true" {
			p, text = a.currentProject(), strings.Join(pos, " ")
		} else if len(pos) >= 2 {
			p, text = a.findProject(pos[0]), strings.Join(pos[1:], " ")
		}
		if p == nil || strings.TrimSpace(text) == "" {
			return usageErr("project note <專案> \"<筆記>\"（筆記會進 Bot 的專案上下文）")
		}
		p.Notes = append(p.Notes, text)
		a.store.Save()
		a.printf("📝 已記到「%s」（共 %d 則），Bot 之後會看到。", p.Name, len(p.Notes))
		return nil
	case "default":
		p := a.currentProject()
		if len(pos) > 0 {
			p = a.findProject(pos[0])
		}
		if p == nil {
			return fmt.Errorf("先綁定並選定專案：project add <路徑>")
		}
		if v := flags["bot"]; v != "" {
			if _, err := FindBot(a.store.Home, v); err != nil {
				return err
			}
			p.DefaultBot = v
		}
		if v := flags["group"]; v != "" {
			if _, err := FindGroup(a.store.Home, v); err != nil {
				return err
			}
			p.DefaultGroup = v
		}
		if v := flags["model"]; v != "" {
			p.DefaultModel = v
		}
		a.store.Save()
		a.printf("⚙️ 「%s」預設：Bot=%s Group=%s Model=%s", p.Name,
			firstNonEmpty(p.DefaultBot, "（自動路由）"), firstNonEmpty(p.DefaultGroup, "（無）"),
			firstNonEmpty(p.DefaultModel, "（繼承）"))
		return nil
	}
	return usageErr("project add|list|show|use|remove|pin|unpin|note|default")
}

func projectSummary(p *Project) string {
	parts := []string{}
	if p.Git {
		s := "🌿 Git " + p.Branch
		if p.Dirty {
			s += "（有未提交變更）"
		}
		parts = append(parts, s)
	} else {
		parts = append(parts, "📁 一般資料夾")
	}
	if len(p.Stack) > 0 {
		parts = append(parts, strings.Join(p.Stack, "、"))
	}
	if p.HasAgents {
		parts = append(parts, "有 AGENTS.md 規範")
	}
	if p.HasReadme {
		parts = append(parts, "有 README")
	}
	if p.DefaultBot != "" {
		parts = append(parts, "預設 Bot："+p.DefaultBot)
	}
	return strings.Join(parts, " · ")
}

func (a *app) printProject(p *Project) {
	a.printf("📁 %s  %s", p.Name, p.Path)
	a.printf("   %s", projectSummary(p))
	if len(p.Notes) > 0 {
		a.printf("   📝 筆記 %d 則", len(p.Notes))
	}
}
