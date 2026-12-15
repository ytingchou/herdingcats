package core

import (
	"archive/zip"
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func (a *app) cmdBot(args []string) error {
	if len(args) == 0 {
		return usageErr("bot new|list|show|create|clone|validate|export|import|share|restore-backup|remove|install|memory|soul|feedback|eval")
	}
	pos, flags := parseArgs(args[1:])
	if handled, err := a.cmdBotGrowth(args[0], pos, flags); handled {
		return err
	}
	switch args[0] {
	case "eval":
		return a.cmdBotEval(pos, flags)
	case "new":
		return a.cmdBotNew(pos, flags)
	case "list":
		bots, errs := LoadBots(a.store.Home)
		for _, e := range errs {
			fmt.Fprintln(a.errw, "warning: invalid bot:", e)
		}
		if a.json {
			a.printJSON(bots)
			return nil
		}
		for _, b := range bots {
			a.printf("%s %-24s %-28s model=%s skills=%s", botEmojiFor(b), b.ID, b.Name, b.Model, strings.Join(b.Skills, ","))
		}
		a.printf("(%d bots)", len(bots))
		return nil
	case "show":
		if len(pos) < 1 {
			return usageErr("bot show <id>")
		}
		b, err := FindBot(a.store.Home, pos[0])
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(b)
			return nil
		}
		a.printf("%s %s (%s) v%s", botEmojiFor(b), b.Name, b.ID, b.Version)
		if b.Tone != "" || b.Color != "" {
			a.printf("avatar: %s color=%s tone=%s", botEmojiFor(b), botColorFor(b), b.Tone)
		}
		a.printf("%s", b.Description)
		a.printf("role=%s model=%s thinking=%s maxConcurrency=%d maxDelegationDepth=%d", b.Role, b.Model, b.Thinking, b.MaxConcurrency, b.MaxDelegationDepth)
		a.printf("skills: %s", strings.Join(b.Skills, ", "))
		a.printf("required capabilities: %s", strings.Join(b.Capabilities, ", "))
		a.printf("permissions: %v", b.Permissions)
		a.printf("dir: %s", b.Dir)
		return nil
	case "validate":
		if len(pos) < 1 {
			return usageErr("bot validate <id|path-to-bot.yaml-or-dir>")
		}
		path := pos[0]
		if b, err := FindBot(a.store.Home, pos[0]); err == nil {
			path = filepath.Join(b.Dir, "bot.yaml")
		} else if fi, serr := os.Stat(path); serr == nil && fi.IsDir() {
			path = filepath.Join(path, "bot.yaml")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		b, err := ParseBotYAML(data, filepath.Dir(path))
		if err != nil {
			return fmt.Errorf("invalid bot definition %s: %w", path, err)
		}
		for _, f := range []string{"SOUL.md", "AGENTS.md"} {
			if _, err := os.Stat(filepath.Join(filepath.Dir(path), f)); err != nil {
				return fmt.Errorf("bot %s missing %s", b.ID, f)
			}
		}
		a.printf("bot %s (%s) is valid", b.ID, b.Name)
		return nil
	case "create":
		return a.botCreate(pos, flags)
	case "clone":
		if len(pos) < 2 {
			return usageErr("bot clone <src-id> <new-id>")
		}
		src, err := FindBot(a.store.Home, pos[0])
		if err != nil {
			return err
		}
		if !ValidID(pos[1]) {
			return fmt.Errorf("new bot id %q must match [a-z][a-z0-9_-]*", pos[1])
		}
		dst := filepath.Join(a.store.Home, "bots", pos[1])
		if _, err := os.Stat(dst); err == nil {
			return fmt.Errorf("bot %q already exists", pos[1])
		}
		if err := copyBotDirAllowlist(src.Dir, dst); err != nil {
			return err
		}
		// rewrite id in cloned bot.yaml
		p := filepath.Join(dst, "bot.yaml")
		data, _ := os.ReadFile(p)
		re := regexp.MustCompile(`(?m)^(\s*id:\s*).*$`)
		data = re.ReplaceAll(data, []byte("${1}"+pos[1]))
		os.WriteFile(p, data, 0o600)
		a.store.Audit("bot.clone", pos[0]+" -> "+pos[1])
		a.printf("cloned %s -> %s at %s (edit SOUL.md/AGENTS.md to customize)", pos[0], pos[1], dst)
		return nil
	case "remove":
		if len(pos) < 1 {
			return usageErr("bot remove <id> --yes")
		}
		if flags["yes"] != "true" {
			return fmt.Errorf("refusing to remove bot %q without --yes", pos[0])
		}
		b, err := FindBot(a.store.Home, pos[0])
		if err != nil {
			return err
		}
		if err := os.RemoveAll(b.Dir); err != nil {
			return err
		}
		a.store.Audit("bot.remove", pos[0])
		a.printf("removed bot %s (re-run herdingcats init to restore built-in templates)", pos[0])
		return nil
	case "export":
		if len(pos) < 2 {
			return usageErr("bot export <id> <dest.zip|dest-dir>")
		}
		b, err := FindBot(a.store.Home, pos[0])
		if err != nil {
			return err
		}
		dest := pos[1]
		// Sanitized allowlist pipeline: never copy the raw Bot folder
		// (it may hold memory/credentials/scripts).
		staging, err := os.MkdirTemp("", "herdingcats-export-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(staging)
		staged := filepath.Join(staging, b.ID)
		redactions, err := a.writeSanitizedBotDir(b.ID, staged)
		if err != nil {
			return err
		}
		printRedactions(a, redactions)
		if strings.HasSuffix(dest, ".zip") {
			if err := zipDir(staged, dest); err != nil {
				return err
			}
		} else {
			if err := copyBotDirAllowlist(staged, filepath.Join(dest, b.ID)); err != nil {
				return err
			}
			dest = filepath.Join(dest, b.ID)
		}
		a.store.Audit("bot.export", b.ID)
		a.printf("exported bot %s to %s (sanitized allowlist: bot.yaml/SOUL/AGENTS/examples only; no memory/credentials)", b.ID, dest)
		return nil
	case "share":
		return a.cmdBotShare(pos, flags)
	case "restore-backup":
		if len(pos) < 1 {
			return usageErr("bot restore-backup <id>")
		}
		ts, err := a.restoreBotBackup(pos[0])
		if err != nil {
			return err
		}
		a.printf("✅ 已還原 Bot %s 的備份（%s）。目前版本也已先備份，可再次還原切換。", pos[0], ts)
		return nil
	case "import":
		if len(pos) < 1 {
			return usageErr("bot import <path-to-bot-dir-or-zip|file.herdingcats-bot.json|HC-BOT-1:...>")
		}
		if isShareInput(pos[0]) {
			return a.cmdBotImportShare(pos[0], flags)
		}
		return a.botImport(pos[0], flags["yes"] == "true")
	case "install":
		if len(pos) < 1 {
			return usageErr("bot install <registry>/<bot-id>  (see: herdingcats registry list)")
		}
		return a.botInstall(pos[0])
	}
	return usageErr("bot new|list|show|create|clone|validate|export|import|share|restore-backup|remove|install|memory|soul|feedback|eval")
}

// zipDir zips only allowlisted Bot definition files from src.
func zipDir(src, dest string) error {
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	defer zw.Close()
	for _, name := range botAllowlistFiles {
		path := filepath.Join(src, name)
		fi, err := os.Lstat(path)
		if err != nil {
			continue
		}
		if fi.Mode()&os.ModeSymlink != 0 || fi.IsDir() {
			return fmt.Errorf("refusing to zip unsafe file %s", name)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		w, err := zw.Create(filepath.ToSlash(filepath.Join(filepath.Base(src), name)))
		if err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return zw.Close()
}

func (a *app) botImport(path string, yes bool) error {
	srcDir := path
	tmp := ""
	if strings.HasSuffix(path, ".zip") {
		r, err := zip.OpenReader(path)
		if err != nil {
			return err
		}
		defer r.Close()
		tmp, err = os.MkdirTemp("", "herdingcats-import-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		if len(r.File) > maxZipFiles {
			return fmt.Errorf("zip 檔案太多（上限 %d）", maxZipFiles)
		}
		remaining := int64(maxZipTotalBytes)
		for _, f := range r.File {
			if f.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("unsafe symlink in zip: %s", f.Name)
			}
			// path traversal guard (containment, incl. symlinks)
			target, cerr := containedJoin(tmp, filepath.FromSlash(f.Name))
			if cerr != nil {
				return fmt.Errorf("unsafe path in zip: %s", f.Name)
			}
			if f.FileInfo().IsDir() {
				os.MkdirAll(target, 0o755)
				continue
			}
			os.MkdirAll(filepath.Dir(target), 0o700)
			rc, err := f.Open()
			if err != nil {
				return err
			}
			data, rerr := readZipEntryLimited(rc, &remaining)
			rc.Close()
			if rerr != nil {
				return rerr
			}
			if err := os.WriteFile(target, data, 0o600); err != nil {
				return err
			}
		}
		// find bot.yaml
		srcDir = tmp
		filepath.Walk(tmp, func(p string, info os.FileInfo, err error) error {
			if err == nil && info.Name() == "bot.yaml" {
				srcDir = filepath.Dir(p)
			}
			return nil
		})
	}
	data, err := os.ReadFile(filepath.Join(srcDir, "bot.yaml"))
	if err != nil {
		return fmt.Errorf("no bot.yaml found in %s", path)
	}
	b, err := ParseBotYAML(data, srcDir) // includes credential rejection
	if err != nil {
		return fmt.Errorf("invalid bot definition: %w", err)
	}
	// Preview requested capabilities/permissions; never auto-execute scripts.
	a.printf("Import preview: %s (%s) v%s", b.Name, b.ID, b.Version)
	a.printf("  skills: %s", strings.Join(b.Skills, ", "))
	a.printf("  required capabilities: %s", strings.Join(b.Capabilities, ", "))
	a.printf("  permissions: %v", b.Permissions)
	dst, err := containedJoin(a.store.Home, "bots", b.ID)
	if err != nil {
		return err
	}
	if _, err := os.Stat(dst); err == nil && !yes {
		return fmt.Errorf("bot %q already exists; pass --yes to overwrite", b.ID)
	}
	// Allowlist only: memory/credentials/scripts in the source never import.
	if err := copyBotDirAllowlist(srcDir, dst); err != nil {
		return err
	}
	a.store.Audit("bot.import", b.ID+" from "+path)
	a.printf("imported bot %s to %s (no scripts were executed)", b.ID, dst)
	return nil
}

func (a *app) botCreate(pos []string, flags map[string]string) error {
	id, name, role, desc := flags["id"], flags["name"], flags["role"], flags["description"]
	if d := flags["from-description"]; d != "" {
		// Deterministic local generation in v0.1 (Pi-assisted generation is
		// partial; see STATUS.md). Preview + validation still apply.
		desc = d
		if id == "" {
			id = slugify(d)
		}
		if name == "" {
			name = titleCase(strings.ReplaceAll(id, "-", " "))
		}
		if role == "" {
			role = "custom"
		}
		a.printf("Generated Bot proposal from description (local template generation; review before use):")
		a.printf("  id=%s name=%s role=%s", id, name, role)
		a.printf("  description: %s", desc)
	}
	if id == "" {
		// interactive wizard (line-based; works piped and in any terminal)
		sc := bufio.NewScanner(a.in)
		ask := func(label, def string) string {
			fmt.Fprintf(a.out, "%s [%s]: ", label, def)
			if sc.Scan() {
				if v := strings.TrimSpace(sc.Text()); v != "" {
					return v
				}
			}
			return def
		}
		a.printf("Create a Bot (Enter accepts defaults; advanced config stays in bot.yaml)")
		id = ask("Bot ID (lowercase, hyphens)", "my-bot")
		name = ask("Display name", titleCase(strings.ReplaceAll(id, "-", " ")))
		role = ask("Role", "custom")
		desc = ask("Description", "A custom HerdingCats assistant.")
	}
	if !ValidID(id) {
		return fmt.Errorf("bot id %q must match [a-z][a-z0-9_-]*", id)
	}
	if name == "" {
		name = titleCase(strings.ReplaceAll(id, "-", " "))
	}
	if role == "" {
		role = "custom"
	}
	if desc == "" {
		desc = "A custom HerdingCats assistant."
	}
	dst := filepath.Join(a.store.Home, "bots", id)
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("bot %q already exists", id)
	}
	var skills []string
	if flags["skills"] != "" {
		skills = strings.Split(flags["skills"], ",")
	}
	soul := ""
	if flags["from-description"] != "" {
		soul = fmt.Sprintf("# %s — SOUL\n\n%s\n\n## Expertise\n\n- Deep, practical expertise in the described specialty; verify versions and conventions before acting.\n- Explain trade-offs and cite evidence for recommendations.\n\n## Working style\n\n1. Clarify goal, constraints, and acceptance criteria.\n2. Inspect existing code/context before changing anything.\n3. Deliver the smallest complete slice with tests or verification.\n4. Report results, uncertainty, and follow-ups honestly.\n", name, desc)
	}
	if err := WriteBotFiles(dst, id, name, role, desc, skills, soul, ""); err != nil {
		return err
	}
	if _, err := FindBot(a.store.Home, id); err != nil {
		return fmt.Errorf("created bot failed validation: %w", err)
	}
	a.store.Audit("bot.create", id)
	a.printf("created bot %s at %s", id, dst)
	a.printf("Try: herdingcats chat %s \"Hello\"", id)
	return nil
}

func slugify(s string) string {
	s = strings.ToLower(s)
	s = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	words := strings.Split(s, "-")
	if len(words) > 4 {
		words = words[:4]
	}
	out := strings.Join(words, "-")
	if out == "" || !(out[0] >= 'a' && out[0] <= 'z') {
		out = "custom-bot"
	}
	return out
}

func titleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

func (a *app) cmdGroup(args []string) error {
	if len(args) == 0 {
		return usageErr("group list|show|create|chat|share|restore-backup|install")
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "eval":
		return a.cmdBotEval(pos, flags)
	case "new":
		return a.cmdBotNew(pos, flags)
	case "list":
		groups, errs := LoadGroups(a.store.Home)
		for _, e := range errs {
			fmt.Fprintln(a.errw, "warning: invalid group:", e)
		}
		if a.json {
			a.printJSON(groups)
			return nil
		}
		for _, g := range groups {
			a.printf("%-28s %-28s coordinator=%s members=%s", g.ID, g.Name, g.Coordinator, strings.Join(g.Members, ","))
		}
		a.printf("(%d groups)", len(groups))
		return nil
	case "show":
		if len(pos) < 1 {
			return usageErr("group show <id>")
		}
		g, err := FindGroup(a.store.Home, pos[0])
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(g)
			return nil
		}
		a.printf("%s (%s)\n%s", g.Name, g.ID, g.Description)
		a.printf("coordinator: %s", g.Coordinator)
		a.printf("members: %s", strings.Join(g.Members, ", "))
		a.printf("limits: maxConcurrentWorkers=%d maxDelegationDepth=%d maxTaskRetries=%d", g.MaxConcurrentWorkers, g.MaxDelegationDepth, g.MaxTaskRetries)
		return nil
	case "create":
		id, name := flags["id"], flags["name"]
		members := strings.Split(flags["members"], ",")
		if id == "" || flags["members"] == "" {
			return usageErr("group create --id <id> --name \"<name>\" --members bot1,bot2 [--coordinator bot1]")
		}
		if !ValidID(id) {
			return fmt.Errorf("group id %q must match [a-z][a-z0-9_-]*", id)
		}
		for _, m := range members {
			if _, err := FindBot(a.store.Home, strings.TrimSpace(m)); err != nil {
				return err
			}
		}
		coord := flags["coordinator"]
		if coord == "" {
			coord = strings.TrimSpace(members[0])
		}
		if name == "" {
			name = titleCase(strings.ReplaceAll(id, "-", " "))
		}
		var mem strings.Builder
		for _, m := range members {
			mem.WriteString("    - " + strings.TrimSpace(m) + "\n")
		}
		content := fmt.Sprintf("apiVersion: herdingcats/v1\nkind: BotGroup\n\nmetadata:\n  id: %s\n  name: %s\n  version: 1.0.0\n  description: %q\n\nspec:\n  coordinator: %s\n  members:\n%s  collaboration:\n    maxConcurrentWorkers: 4\n    maxDelegationDepth: 3\n    maxTaskRetries: 2\n",
			id, name, flags["description"], coord, mem.String())
		p := filepath.Join(a.store.Home, "groups", id+".yaml")
		if _, err := os.Stat(p); err == nil {
			return fmt.Errorf("group %q already exists", id)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return err
		}
		a.store.Audit("group.create", id)
		a.printf("created group %s (coordinator %s, %d members)", id, coord, len(members))
		return nil
	case "chat":
		if len(pos) < 2 {
			return usageErr("group chat <group-id> \"<message>\"")
		}
		g, err := FindGroup(a.store.Home, pos[0])
		if err != nil {
			return err
		}
		coord, err := FindBot(a.store.Home, g.Coordinator)
		if err != nil {
			return err
		}
		userMsg := strings.Join(pos[1:], " ")
		objective := fmt.Sprintf("[Group %s, coordinator %s, members %s] %s",
			g.ID, g.Coordinator, strings.Join(g.Members, ","), userMsg)
		t, err := a.executeTaskOpts(coord, objective, nil, g.ID, execOptions{forceDemo: flags["demo"] == "true", source: "group", waiveEvidence: firstNonEmpty(flags["waive-evidence"], flags["no-evidence"])})
		if a.json {
			a.printJSON(t)
			if err == nil {
				a.processMentions(coord, t, userMsg, flags["demo"] == "true")
				a.processResultMentionsExcluding(coord, t, userMsg, flags["demo"] == "true")
			}
			return err
		}
		a.printf("[group %s via coordinator %s | task %s | %s]", g.ID, g.Coordinator, t.ID, t.Status)
		a.printf("%s", t.Result)
		if err == nil {
			// @mentions in the user's group message hand off from the coordinator;
			// new @mentions in the coordinator's reply hand off too.
			a.reportMentions(a.processMentions(coord, t, userMsg, flags["demo"] == "true"))
			a.reportMentions(a.processResultMentionsExcluding(coord, t, userMsg, flags["demo"] == "true"))
		}
		return err
	case "share":
		if len(pos) < 1 {
			return usageErr("group share <group-id> [--out file] [--code] [--yes]")
		}
		flags["group"] = pos[0]
		return a.cmdBotShare(nil, flags)
	case "restore-backup":
		if len(pos) < 1 {
			return usageErr("group restore-backup <group-id>")
		}
		ts, err := a.restoreGroupBackup(pos[0])
		if err != nil {
			return err
		}
		a.printf("✅ 已還原群組 %s 的備份（%s）。", pos[0], ts)
		return nil
	case "install":
		return fmt.Errorf("group install from registry is partial: add the registry (herdingcats registry add), then copy groups/<id>.yaml into %s and install member bots with `herdingcats bot install <registry>/<bot>`", filepath.Join(a.store.Home, "groups"))
	}
	return usageErr("group list|show|create|chat|share|restore-backup|install")
}
