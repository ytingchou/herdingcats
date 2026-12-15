package core

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"herdingcats/templates"
)

var idRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

func ValidID(id string) bool { return idRe.MatchString(id) }

// InstallTemplates copies embedded built-in bots/groups into HERDINGCATS_HOME
// without overwriting existing (possibly customized) definitions.
func InstallTemplates(home string) (bots, groups int, err error) {
	err = fs.WalkDir(templates.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		dest := filepath.Join(home, filepath.FromSlash(path))
		if _, serr := os.Stat(dest); serr == nil {
			return nil // preserve user customization
		}
		data, rerr := templates.FS.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		if merr := os.MkdirAll(filepath.Dir(dest), 0o700); merr != nil {
			return merr
		}
		if strings.HasPrefix(path, "bots/") && strings.HasSuffix(path, "bot.yaml") {
			bots++
		}
		if strings.HasPrefix(path, "groups/") {
			groups++
		}
		return os.WriteFile(dest, data, 0o600)
	})
	return bots, groups, err
}

func ParseBotYAML(data []byte, dir string) (*Bot, error) {
	raw, err := ParseYAML(data)
	if err != nil {
		return nil, err
	}
	if err := RejectEmbeddedCredentials(raw, ""); err != nil {
		return nil, err
	}
	if av := getStr(raw, "apiVersion"); av != "" && av != "herdingcats/v1" {
		return nil, fmt.Errorf("unsupported apiVersion %q (want herdingcats/v1)", av)
	}
	if k := getStr(raw, "kind"); k != "" && k != "Bot" {
		return nil, fmt.Errorf("kind must be Bot, got %q", k)
	}
	meta := getMap(raw, "metadata")
	spec := getMap(raw, "spec")
	b := &Bot{
		ID: getStr(meta, "id"), Name: getStr(meta, "name"),
		Version: getStr(meta, "version"), Description: getStr(meta, "description"),
		Tags: getStrSlice(meta, "tags"), Dir: dir, Raw: raw,
		Emoji: getStr(meta, "emoji"), Color: getStr(meta, "color"), Tone: getStr(meta, "tone"),
	}
	if b.ID == "" {
		return nil, fmt.Errorf("metadata.id is required")
	}
	if !ValidID(b.ID) {
		return nil, fmt.Errorf("metadata.id %q must match [a-z][a-z0-9_-]*", b.ID)
	}
	if b.Name == "" {
		return nil, fmt.Errorf("metadata.name is required for bot %s", b.ID)
	}
	b.Role = getStr(spec, "role")
	rt := getMap(spec, "runtime")
	b.Models = getStrSlice(rt, "model")
	if len(b.Models) == 0 {
		b.Models = []string{"inherit"}
	}
	b.Model = b.Models[0]
	b.Thinking = getStr(rt, "thinking")
	if b.Thinking == "" {
		b.Thinking = "medium"
	}
	b.Skills = getStrSlice(spec, "skills")
	b.MCPTools = getStrSlice(spec, "mcp_tools")
	if len(b.MCPTools) == 0 {
		b.MCPTools = getStrSlice(spec, "mcpTools")
	}
	exec := getMap(spec, "execution")
	b.Capabilities = getStrSlice(exec, "requiredCapabilities")
	// "none" placeholder means no required capabilities
	var caps []string
	for _, c := range b.Capabilities {
		if c != "none" && c != "" {
			caps = append(caps, c)
		}
	}
	b.Capabilities = caps
	collab := getMap(spec, "collaboration")
	b.MaxDelegationDepth = getInt(collab, "maxDelegationDepth", 3)
	workers := getMap(spec, "workers")
	b.MaxConcurrency = getInt(workers, "maxConcurrency", 1)
	perms := getMap(spec, "permissions")
	if perms != nil {
		b.Permissions = map[string]string{}
		for k := range perms {
			b.Permissions[k] = getStr(perms, k)
		}
	}
	return b, nil
}

func LoadBots(home string) ([]*Bot, []error) {
	entries, _ := os.ReadDir(filepath.Join(home, "bots"))
	var bots []*Bot
	var errs []error
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(home, "bots", e.Name())
		data, err := os.ReadFile(filepath.Join(dir, "bot.yaml"))
		if err != nil {
			continue
		}
		b, err := ParseBotYAML(data, dir)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", e.Name(), err))
			continue
		}
		bots = append(bots, b)
	}
	return SortedBots(bots), errs
}

func FindBot(home, id string) (*Bot, error) {
	bots, _ := LoadBots(home)
	for _, b := range bots {
		if b.ID == id {
			return b, nil
		}
	}
	return nil, fmt.Errorf("bot %q not found (run: herdingcats bot list)", id)
}

// BotInstructions concatenates SOUL.md + AGENTS.md for prompt composition.
func BotInstructions(b *Bot) string {
	var parts []string
	for _, f := range []string{"SOUL.md", "AGENTS.md"} {
		if data, err := os.ReadFile(filepath.Join(b.Dir, f)); err == nil {
			parts = append(parts, string(data))
		}
	}
	return strings.Join(parts, "\n\n")
}

func ParseGroupYAML(data []byte) (*Group, error) {
	raw, err := ParseYAML(data)
	if err != nil {
		return nil, err
	}
	if err := RejectEmbeddedCredentials(raw, ""); err != nil {
		return nil, err
	}
	if k := getStr(raw, "kind"); k != "" && k != "BotGroup" {
		return nil, fmt.Errorf("kind must be BotGroup, got %q", k)
	}
	meta := getMap(raw, "metadata")
	spec := getMap(raw, "spec")
	g := &Group{
		ID: getStr(meta, "id"), Name: getStr(meta, "name"),
		Description: getStr(meta, "description"),
		Coordinator: getStr(spec, "coordinator"),
		Members:     getStrSlice(spec, "members"), Raw: raw,
	}
	if g.ID == "" || !ValidID(g.ID) {
		return nil, fmt.Errorf("metadata.id is required and must match [a-z][a-z0-9_-]*")
	}
	if len(g.Members) == 0 {
		return nil, fmt.Errorf("group %s: spec.members must not be empty", g.ID)
	}
	collab := getMap(spec, "collaboration")
	g.MaxConcurrentWorkers = getInt(collab, "maxConcurrentWorkers", 4)
	g.MaxDelegationDepth = getInt(collab, "maxDelegationDepth", 3)
	g.MaxTaskRetries = getInt(collab, "maxTaskRetries", 2)
	return g, nil
}

func LoadGroups(home string) ([]*Group, []error) {
	entries, _ := os.ReadDir(filepath.Join(home, "groups"))
	var groups []*Group
	var errs []error
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(home, "groups", e.Name()))
		if err != nil {
			continue
		}
		g, err := ParseGroupYAML(data)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", e.Name(), err))
			continue
		}
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].ID < groups[j].ID })
	return groups, errs
}

func FindGroup(home, id string) (*Group, error) {
	groups, _ := LoadGroups(home)
	for _, g := range groups {
		if g.ID == id {
			return g, nil
		}
	}
	return nil, fmt.Errorf("group %q not found (run: herdingcats group list)", id)
}

// WriteBotFiles creates a bot directory from fields (wizard/clone/create).
func WriteBotFiles(dir, id, name, role, desc string, skills []string, soul, agents string) error {
	return WriteBotFilesAppearance(dir, id, name, role, desc, skills, soul, agents, "", "", "", "medium", "")
}

// WriteBotFilesAppearance is WriteBotFiles plus avatar/personality:
// emoji+color+tone persist in bot.yaml metadata; thinking/model are the
// wizard's suggestions ("inherit" model = follow the user's AI setup).
func WriteBotFilesAppearance(dir, id, name, role, desc string, skills []string, soul, agents, emoji, color, tone, thinking, model string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	sk := ""
	for _, s := range skills {
		sk += "    - " + s + "\n"
	}
	if sk == "" {
		sk = "    - general\n"
	}
	if thinking == "" {
		thinking = "medium"
	}
	if model == "" {
		model = "inherit"
	}
	appearance := ""
	if emoji != "" {
		appearance += fmt.Sprintf("  emoji: %q\n", emoji)
	}
	if color != "" {
		appearance += fmt.Sprintf("  color: %q\n", color)
	}
	if tone != "" {
		appearance += fmt.Sprintf("  tone: %q\n", tone)
	}
	yaml := fmt.Sprintf(`apiVersion: herdingcats/v1
kind: Bot

metadata:
  id: %s
  name: %q
  version: 1.0.0
  description: %q
%s
spec:
  role: %q
  runtime:
    type: pi
    model: %s
    thinking: %s
  instructions:
    soul: SOUL.md
    rules: AGENTS.md
  skills:
%s  execution:
    requiredCapabilities:
      - none
  memory:
    enabled: true
    scope: project
  workspace:
    strategy: git-worktree
  collaboration:
    enabled: true
    maxDelegationDepth: 3
  workers:
    maxConcurrency: 1
  permissions:
    read: allow
    write: workspace
    gitCommit: ask
    gitPush: ask
    externalWrite: ask
`, id, name, desc, appearance, role, model, thinking, sk)
	if err := os.WriteFile(filepath.Join(dir, "bot.yaml"), []byte(yaml), 0o600); err != nil {
		return err
	}
	if soul == "" {
		soul = fmt.Sprintf("# %s — SOUL\n\n%s\n\n## Working style\n\n1. Clarify the goal and constraints.\n2. Do the work with evidence.\n3. Report results, uncertainty, and next steps.\n", name, desc)
	}
	if agents == "" {
		agents = fmt.Sprintf("# %s — AGENTS\n\n- Never embed, request, or log credentials; use env:NAME references only.\n- Delegation cannot escalate permissions.\n- Never fabricate test results, metrics, or citations.\n", name)
	}
	if err := os.WriteFile(filepath.Join(dir, "SOUL.md"), []byte(soul), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(agents), 0o600); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "examples.md"),
		[]byte(fmt.Sprintf("# %s — Example prompts\n\n```\nherdingcats run %s \"Describe your task here\"\n```\n", name, id)), 0o600)
}

// CopyDir copies a directory tree, refusing symlinks (a planted link
// must not pull files from outside the tree into a backup/restore) and
// enforcing file-count/total-size caps.
func CopyDir(src, dst string) error {
	files := 0
	var total int64
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("拒絕複製 symlink：%s", path)
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		files++
		total += info.Size()
		if files > 5000 || total > 128<<20 {
			return fmt.Errorf("目錄太大，拒絕複製（上限 5000 檔 / 128MB）")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o600)
	})
}

// botAllowlistFiles are the only files that may travel between Bots /
// machines. Memory, credentials, scripts and state never copy.
var botAllowlistFiles = []string{"bot.yaml", "SOUL.md", "AGENTS.md", "examples.md"}

// copyBotDirAllowlist copies only allowlisted definition files.
func copyBotDirAllowlist(src, dst string) error {
	if err := os.MkdirAll(dst, 0o700); err != nil {
		return err
	}
	for _, name := range botAllowlistFiles {
		srcPath := filepath.Join(src, name)
		fi, err := os.Lstat(srcPath)
		if err != nil {
			continue
		}
		if fi.Mode()&os.ModeSymlink != 0 || fi.IsDir() {
			return fmt.Errorf("拒絕複製不安全的 Bot 檔案：%s", name)
		}
		if fi.Size() > 2<<20 {
			return fmt.Errorf("Bot 檔案 %s 太大（上限 2MB）", name)
		}
		data, err := os.ReadFile(srcPath)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dst, name), data, 0o600); err != nil {
			return err
		}
	}
	return nil
}
