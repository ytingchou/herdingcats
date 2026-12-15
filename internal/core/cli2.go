package core

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

func (a *app) cmdDoctor(args []string) error {
	_, doctorFlags := parseArgs(args)
	bots, botErrs := LoadBots(a.store.Home)
	groups, _ := LoadGroups(a.store.Home)
	git := LookPath("git")
	if git.Installed {
		git.Version = probeVersion(git.Path, "--version")
	}
	ssh := LookPath("ssh")
	caps := []Capability{git, HerdrCapability(), PiCapability(), ssh}
	cfg, liteKey, liteKeySet := a.effectiveLiteLLM()
	liteReport := map[string]any{"configured": cfg.Configured(), "base_url": cfg.BaseURL,
		"model": cfg.Model, "cheap_model": cfg.CheapModel, "thinking": cfg.Thinking,
		"key_set": liteKeySet, "key_masked": maskKey(liteKey)}
	if doctorFlags["online"] == "true" && cfg.Configured() {
		if models, err := fetchLiteLLMModels(cfg.BaseURL, a.resolveSetupKey("", cfg.BaseURL), cfg.InsecureSkipVerify); err != nil {
			liteReport["online"] = false
			liteReport["online_error"] = redactExact(err.Error(), liteKey)
		} else {
			liteReport["online"] = true
			liteReport["online_models"] = len(models)
		}
	}
	det := detectPiFiles()
	report := map[string]any{
		"herdingcats": Version, "os": runtime.GOOS, "arch": runtime.GOARCH,
		"home": a.store.Home, "bots": len(bots), "groups": len(groups),
		"capabilities": caps, "demo_mode": os.Getenv("HERDINGCATS_DEMO") == "1",
		"ai_source": a.aiSource(), "ai_configured": a.aiConfigured(),
		"existing_pi": map[string]any{"installed": det.Installed, "configured": det.Configured,
			"default_provider": det.DefaultProvider, "default_model": det.DefaultModel,
			"providers": det.Providers, "auth_providers": det.AuthProviders, "env_keys": det.EnvKeys,
			"models_cached": len(a.store.State.PiDetection.ModelsOrNil())},
		"litellm": liteReport,
	}
	if a.json {
		a.printJSON(report)
		return nil
	}
	a.printf("HerdingCats %s on %s/%s", Version, runtime.GOOS, runtime.GOARCH)
	a.printf("Home: %s (bots=%d groups=%d)", a.store.Home, len(bots), len(groups))
	for _, e := range botErrs {
		a.printf("  invalid bot definition: %v", e)
	}
	for _, c := range caps {
		status := "NOT FOUND"
		if c.Installed {
			status = "ok " + c.Path
			if c.Version != "" {
				status += " (" + truncate(c.Version, 60) + ")"
			}
		}
		a.printf("%-8s %s %s", c.Name, status, c.Detail)
	}
	switch a.aiSource() {
	case "existing-pi":
		sel := a.store.State.ExistingPi
		if sel != nil && sel.UsePiDefault {
			a.printf("ai       沿用現有的 Pi 設定（直接用 Pi 預設模型；Pi 檔案未被修改）")
		} else if sel != nil {
			a.printf("ai       沿用現有的 Pi 設定：%s/%s（思考：%s）", sel.Provider, sel.Model, thinkingLabel(sel.Thinking))
		}
	case "litellm":
		// printed below
	default:
		if det.Configured {
			a.printf("ai       這台電腦已有 Pi 設定（%s）：執行 herdingcats setup 一鍵沿用，不用填金鑰", det.summaryZh())
		}
	}
	if cfg.Configured() && a.aiSource() == "litellm" {
		a.printf("litellm  公司 AI 連線已設定：%s 模型 %s 金鑰 %s（herdingcats setup show）", cfg.BaseURL, cfg.Model, maskKey(liteKey))
		if doctorFlags["online"] == "true" {
			if liteReport["online"] == true {
				a.printf("litellm  線上測試成功：伺服器回傳 %v 個模型", liteReport["online_models"])
			} else {
				a.printf("litellm  線上測試失敗：%v", liteReport["online_error"])
			}
		}
	} else if a.aiSource() == "" && !det.Configured {
		a.printf("litellm  尚未設定 AI 連線：執行 herdingcats setup（沿用現有 Pi 或填公司 LiteLLM）")
	}
	if !PiCapability().Installed {
		a.printf("Pi not detected: chat/run use the labeled DEMO runtime (no tokens). Install Pi to enable real execution.")
	}
	if !HerdrCapability().Installed {
		a.printf("Herdr not detected: interactive workers unavailable; headless/demo still work.")
	}
	return nil
}

func (a *app) cmdHerdr(args []string) error {
	sub := "doctor"
	if len(args) > 0 {
		sub = args[0]
	}
	_, flags := parseArgs(args)
	switch sub {
	case "doctor":
		c := HerdrCapability()
		if a.json {
			a.printJSON(c)
			return nil
		}
		if !c.Installed {
			a.printf("herdr: NOT FOUND in PATH. Interactive Herdr workers unavailable (not simulating success).")
			a.printf("Install Herdr, then re-run: herdingcats herdr doctor")
			return nil
		}
		a.printf("herdr: %s %s", c.Path, c.Version)
		a.printf("%s", c.Detail)
		return nil
	case "status":
		out, err := HerdrControl([]string{"workspace", "list"}, flags["force-external"] == "true")
		if err != nil {
			return err
		}
		a.printf("%s", strings.TrimSpace(out))
		return nil
	}
	return usageErr("herdr doctor|status")
}

func (a *app) cmdPi(args []string) error {
	sub := "doctor"
	if len(args) > 0 {
		sub = args[0]
	}
	_, flags := parseArgs(args)
	switch sub {
	case "models":
		d := a.detectExistingPi(flags["refresh"] == "true")
		if a.json {
			a.printJSON(d)
			return nil
		}
		if !d.Installed {
			a.printf("pi: NOT FOUND in PATH。安裝 Pi 後再跑 herdingcats pi models。")
			return nil
		}
		a.printf("Pi 模型（來源：%s，偵測時間 %s%s）", map[bool]string{true: "快取，--refresh 重新偵測", false: "剛偵測"}[d.FromCache],
			d.DetectedAt.Format("15:04:05"), map[bool]string{true: "，清單可能不完整（partial）", false: ""}[d.ParsePartial])
		if d.ListModelsError != "" {
			a.printf("⚠️ %s", d.ListModelsError)
		}
		if len(d.Models) == 0 {
			a.printf("（沒有偵測到模型。先在 Pi 裡設定 provider/model，或執行 herdingcats setup 設定公司 LiteLLM）")
			return nil
		}
		provider := ""
		for _, m := range d.Models {
			if m.Provider != provider {
				provider = m.Provider
				a.printf("[%s]", provider)
			}
			mark := ""
			if m.Default {
				mark = " ⭐ Pi 預設"
			}
			ctx := ""
			if m.Context != "" {
				ctx = " context=" + m.Context
			}
			a.printf("  %s/%s%s%s", m.Provider, m.ID, ctx, mark)
		}
		a.printf("沿用：herdingcats setup --use-existing-pi --provider <provider> --model <model>")
		return nil
	case "doctor":
		c := PiCapability()
		d := detectPiFiles()
		if a.json {
			a.printJSON(map[string]any{"capability": c, "existing": d, "source": a.aiSource()})
			return nil
		}
		if !c.Installed {
			a.printf("pi: NOT FOUND in PATH. Headless Pi RPC unavailable; demo runtime will be used and labeled.")
			return nil
		}
		a.printf("pi: %s %s", c.Path, c.Version)
		a.printf("Headless mode: pi --mode rpc (JSONL). Model/provider config is reused from Pi; HerdingCats stores no provider credentials.")
		a.printf("現有 Pi 設定：%s（agent dir: %s）", d.summaryZh(), d.AgentDir)
		if d.Configured && a.aiSource() == "" {
			a.printf("👉 一鍵沿用：herdingcats setup（選 1），不用填金鑰")
		}
		a.printf("模型清單：herdingcats pi models")
		return nil
	}
	return usageErr("pi doctor | pi models [--refresh]")
}

func (a *app) cmdHost(args []string) error {
	if len(args) == 0 {
		return usageErr("host add|list|doctor|remove")
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "add":
		if len(pos) < 2 {
			return usageErr("host add <name> <ssh-target> [--capabilities java,maven,git]")
		}
		for _, h := range a.store.State.Hosts {
			if h.Name == pos[0] {
				return fmt.Errorf("host %q already exists", pos[0])
			}
		}
		h := &Host{Name: pos[0], SSHTarget: pos[1], CreatedAt: time.Now()}
		if flags["capabilities"] != "" {
			h.Capabilities = strings.Split(flags["capabilities"], ",")
		}
		// resolve via ssh -G if possible; failure is reported, not hidden
		if hn, user, port, err := SSHResolve(pos[1]); err == nil {
			h.Hostname, h.User, h.Port = hn, user, port
		} else {
			a.printf("warning: could not resolve ssh config for %q: %v (host saved anyway)", pos[1], err)
		}
		a.store.State.Hosts = append(a.store.State.Hosts, h)
		a.store.Audit("host.add", h.Name+" "+h.SSHTarget)
		a.store.Save()
		a.printf("added host %s -> %s (hostname=%s user=%s port=%s) capabilities=%v", h.Name, h.SSHTarget, h.Hostname, h.User, h.Port, h.Capabilities)
		a.printf("No credentials stored; existing SSH config/keys are reused. Probe with: herdingcats host doctor %s", h.Name)
		return nil
	case "list":
		if a.json {
			a.printJSON(a.store.State.Hosts)
			return nil
		}
		if len(a.store.State.Hosts) == 0 {
			a.printf("(no hosts; add one: herdingcats host add linux-vm my-ssh-alias)")
		}
		for _, h := range a.store.State.Hosts {
			a.printf("%-20s target=%s hostname=%s capabilities=%s", h.Name, h.SSHTarget, h.Hostname, strings.Join(h.Capabilities, ","))
		}
		return nil
	case "doctor":
		if len(pos) < 1 {
			return usageErr("host doctor <name>")
		}
		for _, h := range a.store.State.Hosts {
			if h.Name == pos[0] {
				a.printf("probing %s (%s) via SSH BatchMode (no password prompt, host-key verification preserved)...", h.Name, h.SSHTarget)
				out, err := SSHProbe(h.SSHTarget)
				a.printf("%s", strings.TrimSpace(out))
				if err != nil {
					return err
				}
				a.printf("host %s reachable; see probe output for herdr/pi/git presence", h.Name)
				return nil
			}
		}
		return fmt.Errorf("host %q not found", pos[0])
	case "remove":
		if len(pos) < 1 {
			return usageErr("host remove <name>")
		}
		for i, h := range a.store.State.Hosts {
			if h.Name == pos[0] {
				a.store.State.Hosts = append(a.store.State.Hosts[:i], a.store.State.Hosts[i+1:]...)
				a.store.Save()
				a.printf("removed host %s", pos[0])
				return nil
			}
		}
		return fmt.Errorf("host %q not found", pos[0])
	}
	return usageErr("host add|list|doctor|remove")
}

// --- Git-native registry ---

// validateGitSource rejects git transport tricks: ext::/fd:: run local
// commands, leading-dash sources parse as options (--upload-pack=…).
// Only plain URLs, scp-like SSH, and local paths are accepted.
func validateGitSource(source string) error {
	src := strings.TrimSpace(source)
	if src == "" || src != source {
		return fmt.Errorf("registry 來源不合法")
	}
	if strings.HasPrefix(src, "-") {
		return fmt.Errorf("registry 來源不能以 - 開頭（會被 git 當成選項）")
	}
	lower := strings.ToLower(src)
	if strings.Contains(lower, "::") {
		return fmt.Errorf("registry 來源含 :: 傳輸語法（ext::/fd:: 可執行本機指令），已拒絕")
	}
	for _, bad := range []string{"--upload-pack", "--receive-pack", "--config", "--exec", "-c "} {
		if strings.Contains(lower, bad) {
			return fmt.Errorf("registry 來源含危險 git 選項 %s，已拒絕", bad)
		}
	}
	if strings.ContainsAny(src, " \t\r\n") {
		return fmt.Errorf("registry 來源不能含空白")
	}
	if strings.Contains(src, "://") {
		scheme := lower[:strings.Index(lower, "://")]
		switch scheme {
		case "https", "http", "ssh", "git":
		default:
			return fmt.Errorf("registry 來源 scheme %q 不支援（只接受 https/http/ssh/git、git@host:path 或本機路徑）", scheme)
		}
	}
	return nil
}

func (a *app) cmdRegistry(args []string) error {
	if len(args) == 0 {
		return usageErr("registry add|list|search|sync")
	}
	pos, _ := parseArgs(args[1:])
	switch args[0] {
	case "add":
		if len(pos) < 2 {
			return usageErr("registry add <name> <local-path-or-git-url>")
		}
		name, source := pos[0], pos[1]
		if !ValidID(name) {
			return fmt.Errorf("registry 名稱 %q 不合法：小寫英數開頭，含 - _，最長 41 字", name)
		}
		if err := validateGitSource(source); err != nil {
			return err
		}
		for _, r := range a.store.State.Registries {
			if r.Name == name {
				return fmt.Errorf("registry %q already exists", name)
			}
		}
		reg := &Registry{Name: name, Source: source, CreatedAt: time.Now()}
		if fi, err := os.Stat(source); err == nil && fi.IsDir() {
			abs, _ := filepath.Abs(source)
			reg.Type, reg.Path = "local", abs
		} else {
			reg.Type = "git"
			regPath, cerr := containedJoin(a.store.Home, "registries", name)
			if cerr != nil {
				return cerr
			}
			reg.Path = regPath
			a.printf("cloning %s -> %s (system git; your SSH/HTTPS credentials are reused, none stored)", redactURLForDisplay(source), reg.Path)
			cmd := exec.Command("git", "-c", "protocol.ext.allow=never", "-c", "protocol.fd.allow=never",
				"clone", "--depth", "1", "--", source, reg.Path)
			cmd.Stdout, cmd.Stderr = a.out, a.errw
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("git clone failed: %w", err)
			}
		}
		a.store.State.Registries = append(a.store.State.Registries, reg)
		a.store.Audit("registry.add", name+" "+redactURLForDisplay(source))
		a.store.Save()
		bots := scanRegistryBots(reg.Path)
		a.printf("added registry %s (%s) with %d bots; no scripts were executed", name, reg.Type, len(bots))
		return nil
	case "list":
		if a.json {
			a.printJSON(a.store.State.Registries)
			return nil
		}
		if len(a.store.State.Registries) == 0 {
			a.printf("(no registries; add one: herdingcats registry add team ~/team-bots  or a git URL)")
		}
		for _, r := range a.store.State.Registries {
			a.printf("%-20s %-6s %s (%d bots)", r.Name, r.Type, r.Source, len(scanRegistryBots(r.Path)))
		}
		return nil
	case "search":
		query := strings.ToLower(strings.Join(pos, " "))
		type hit struct {
			Registry, BotID, Name, Description string
		}
		var hits []hit
		for _, r := range a.store.State.Registries {
			for _, b := range scanRegistryBots(r.Path) {
				hay := strings.ToLower(b.ID + " " + b.Name + " " + b.Description + " " + strings.Join(b.Skills, " "))
				if query == "" || strings.Contains(hay, query) {
					hits = append(hits, hit{r.Name, b.ID, b.Name, b.Description})
				}
			}
		}
		if a.json {
			a.printJSON(hits)
			return nil
		}
		if len(hits) == 0 {
			a.printf("(no matching bots in registries)")
		}
		for _, h := range hits {
			a.printf("%s/%s  %s — %s", h.Registry, h.BotID, h.Name, truncate(h.Description, 70))
		}
		return nil
	case "sync":
		for _, r := range a.store.State.Registries {
			if len(pos) > 0 && r.Name != pos[0] {
				continue
			}
			if r.Type == "git" {
				if !ValidID(r.Name) {
					return fmt.Errorf("registry 名稱 %q 不合法，拒絕 sync", r.Name)
				}
				want, cerr := containedJoin(a.store.Home, "registries", r.Name)
				if cerr != nil || filepath.Clean(r.Path) != want {
					return fmt.Errorf("registry %s 路徑不在 registries 目錄內，拒絕 sync", r.Name)
				}
				cmd := exec.Command("git", "-c", "protocol.ext.allow=never", "-c", "protocol.fd.allow=never",
					"-C", r.Path, "pull", "--ff-only")
				out, err := cmd.CombinedOutput()
				a.printf("%s: %s", r.Name, strings.TrimSpace(string(out)))
				if err != nil {
					return fmt.Errorf("registry sync %s: %w", r.Name, err)
				}
			} else {
				a.printf("%s: local folder, %d bots (nothing to pull)", r.Name, len(scanRegistryBots(r.Path)))
			}
		}
		return nil
	}
	return usageErr("registry add|list|search|sync")
}

// scanRegistryBots finds bots/*/bot.yaml (or bot.yaml at root) in a registry.
func scanRegistryBots(root string) []*Bot {
	var bots []*Bot
	candidates := []string{filepath.Join(root, "bots")}
	if _, err := os.Stat(filepath.Join(root, "bot.yaml")); err == nil {
		if data, err := os.ReadFile(filepath.Join(root, "bot.yaml")); err == nil {
			if b, err := ParseBotYAML(data, root); err == nil {
				bots = append(bots, b)
			}
		}
	}
	for _, base := range candidates {
		entries, _ := os.ReadDir(base)
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			dir := filepath.Join(base, e.Name())
			data, err := os.ReadFile(filepath.Join(dir, "bot.yaml"))
			if err != nil {
				continue
			}
			if b, err := ParseBotYAML(data, dir); err == nil {
				bots = append(bots, b)
			}
		}
	}
	return SortedBots(bots)
}

func (a *app) botInstall(spec string) error {
	parts := strings.SplitN(spec, "/", 2)
	if len(parts) != 2 || !ValidID(parts[0]) || !ValidID(parts[1]) {
		return usageErr("bot install <registry>/<bot-id>（名稱需為合法 id）")
	}
	for _, r := range a.store.State.Registries {
		if r.Name != parts[0] {
			continue
		}
		for _, b := range scanRegistryBots(r.Path) {
			if b.ID == parts[1] {
				a.printf("Install preview: %s/%s (%s) v%s", r.Name, b.ID, b.Name, b.Version)
				a.printf("  skills: %s", strings.Join(b.Skills, ", "))
				a.printf("  required capabilities: %s", strings.Join(b.Capabilities, ", "))
				a.printf("  permissions: %v", b.Permissions)
				if !ValidID(b.ID) {
					return fmt.Errorf("registry 裡的 bot id %q 不合法", b.ID)
				}
				dst, cerr := containedJoin(a.store.Home, "bots", b.ID)
				if cerr != nil {
					return cerr
				}
				if _, err := os.Stat(dst); err == nil {
					return fmt.Errorf("bot %q already installed; remove it first or clone under a new id", b.ID)
				}
				if err := copyBotDirAllowlist(b.Dir, dst); err != nil {
					return err
				}
				// lock file entry
				lock := filepath.Join(a.store.Home, "herdingcats.lock")
				f, _ := os.OpenFile(lock, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
				if f != nil {
					fmt.Fprintf(f, "%s %s %s %s\n", b.ID, b.Version, r.Name, redactURLForDisplay(r.Source))
					f.Close()
				}
				a.store.Audit("bot.install", spec)
				a.printf("installed bot %s from registry %s (no scripts executed; personal memory/config untouched)", b.ID, r.Name)
				return nil
			}
		}
		return fmt.Errorf("bot %q not found in registry %q (try: herdingcats registry search)", parts[1], parts[0])
	}
	return fmt.Errorf("registry %q not found (try: herdingcats registry list)", parts[0])
}

// --- Scheduler ---

func (a *app) cmdSchedule(args []string) error {
	if len(args) == 0 {
		return usageErr("schedule create|list|pause|resume|run|history")
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "create":
		cronExpr, botID, prompt := flags["cron"], flags["bot"], flags["prompt"]
		if cronExpr == "" || botID == "" || prompt == "" {
			return usageErr("schedule create --cron \"0 9 * * 5\" --bot <id> --prompt \"...\" [--name X] [--tz Asia/Taipei]")
		}
		if _, err := FindBot(a.store.Home, botID); err != nil {
			return err
		}
		c, err := ParseCron(cronExpr)
		if err != nil {
			return err
		}
		tz := flags["tz"]
		if tz == "" {
			tz = "Asia/Taipei"
		}
		loc, err := LoadTZ(tz)
		if err != nil {
			return fmt.Errorf("unknown timezone %q: %w", tz, err)
		}
		now := time.Now()
		s := &Schedule{
			ID: a.store.NextID("sched"), Name: flags["name"], Cron: cronExpr, Timezone: tz,
			BotID: botID, Prompt: prompt, Enabled: true, CreatedAt: now,
			NextRun: c.Next(now, loc),
		}
		if s.Name == "" {
			s.Name = botID + " schedule"
		}
		a.store.State.Schedules = append(a.store.State.Schedules, s)
		a.store.Audit("schedule.create", s.ID+" "+cronExpr+" "+tz+" bot="+botID)
		a.store.Save()
		if a.json {
			a.printJSON(s)
			return nil
		}
		a.printf("created schedule %s (%s) cron=%q tz=%s bot=%s", s.ID, s.Name, s.Cron, s.Timezone, s.BotID)
		next := s.NextRun
		for i := 0; i < 3; i++ {
			a.printf("  next run %d: %s", i+1, next.Format("2006-01-02 15:04 Mon MST"))
			next = c.Next(next, loc)
		}
		a.printf("Run the scheduler with: herdingcats daemon   (or herdingcats schedule run %s)", s.ID)
		return nil
	case "list":
		if a.json {
			a.printJSON(a.store.State.Schedules)
			return nil
		}
		if len(a.store.State.Schedules) == 0 {
			a.printf("(no schedules)")
		}
		for _, s := range a.store.State.Schedules {
			state := "enabled"
			if !s.Enabled {
				state = "paused"
			}
			a.printf("%s [%s] %q tz=%s bot=%s next=%s prompt=%s", s.ID, state, s.Cron, s.Timezone, s.BotID,
				s.NextRun.Format("2006-01-02 15:04 MST"), truncate(s.Prompt, 50))
		}
		return nil
	case "pause", "resume", "run":
		if len(pos) < 1 {
			return usageErr("schedule %s <id>", args[0])
		}
		for _, s := range a.store.State.Schedules {
			if s.ID != pos[0] && !strings.HasPrefix(s.ID, pos[0]) {
				continue
			}
			switch args[0] {
			case "pause":
				s.Enabled = false
				a.store.Save()
				a.printf("schedule %s paused", s.ID)
				return nil
			case "resume":
				s.Enabled = true
				c, _ := ParseCron(s.Cron)
				loc, _ := LoadTZ(s.Timezone)
				s.NextRun = c.Next(time.Now(), loc)
				a.store.Save()
				a.printf("schedule %s resumed; next run %s", s.ID, s.NextRun.Format("2006-01-02 15:04 MST"))
				return nil
			case "run":
				return a.runSchedule(s, "manual:"+time.Now().Format("2006-01-02T15:04"))
			}
		}
		return fmt.Errorf("schedule %q not found", pos[0])
	case "history":
		if a.json {
			a.printJSON(a.store.State.Executions)
			return nil
		}
		if len(a.store.State.Executions) == 0 {
			a.printf("(no executions yet)")
		}
		for _, e := range a.store.State.Executions {
			a.printf("%s schedule=%s for=%s task=%s [%s]", e.ID, e.ScheduleID, e.ScheduledFor, e.TaskID, e.Status)
		}
		return nil
	}
	return usageErr("schedule create|list|pause|resume|run|history")
}

// runSchedule executes a schedule once, preventing duplicate (schedule, slot).
func (a *app) runSchedule(s *Schedule, slot string) error {
	a.mu.Lock()
	execRec := &Execution{ID: a.store.NextID("exec"), ScheduleID: s.ID, ScheduledFor: slot, Status: "running", CreatedAt: time.Now()}
	if !a.store.TryRecordExecution(execRec) {
		a.mu.Unlock()
		a.printf("duplicate execution prevented for schedule %s slot %s", s.ID, slot)
		return nil
	}
	botID, prompt := s.BotID, s.Prompt
	a.store.Save()
	a.mu.Unlock()
	bot, err := FindBot(a.store.Home, botID)
	if err != nil {
		a.mu.Lock()
		execRec.Status = "failed"
		a.store.Save()
		a.mu.Unlock()
		return err
	}
	t, err := a.executeTaskOpts(bot, prompt, nil, "", execOptions{source: "schedule"})
	a.mu.Lock()
	if t != nil {
		execRec.TaskID = t.ID
	}
	if err != nil {
		execRec.Status = "failed"
	} else {
		execRec.Status = "completed"
	}
	s.LastRun = time.Now()
	taskID, taskStatus := "", ""
	if t != nil {
		taskID, taskStatus = t.ID, t.Status
	}
	a.store.Audit("schedule.run", s.ID+" slot="+slot+" task="+taskID)
	a.store.Save()
	a.mu.Unlock()
	a.printf("schedule %s ran: task %s [%s]", s.ID, taskID, taskStatus)
	return err
}

func (a *app) cmdDaemon(args []string) error {
	_, flags := parseArgs(args)
	once := flags["once"] == "true"
	interval := 20 * time.Second
	if v := flags["interval"]; v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			interval = time.Duration(n) * time.Second
		}
	}
	defer a.shutdownBackground()
	sig, stopSig := interruptChan()
	defer stopSig()
	a.printf("HerdingCats daemon ticking every %s (Ctrl+C to stop). Schedules are deterministic; no LLM runs while waiting.", interval)
	for {
		a.refreshExternal() // pick up CLI pause/create without dropping in-memory work
		now := time.Now()
		ran := 0
		type dueSchedule struct {
			s    *Schedule
			slot string
		}
		var due []dueSchedule
		var duePatrols []*Patrol
		a.mu.Lock()
		for _, s := range a.store.State.Schedules {
			if !s.Enabled || s.NextRun.IsZero() || s.NextRun.After(now) {
				continue
			}
			slot := s.NextRun.Format(time.RFC3339)
			// advance next run first so a crash cannot re-fire the same slot
			c, err := ParseCron(s.Cron)
			if err != nil {
				continue
			}
			loc, _ := LoadTZ(s.Timezone)
			s.NextRun = c.Next(now, loc)
			due = append(due, dueSchedule{s, slot})
		}
		if len(due) > 0 {
			a.store.Save()
		}
		for _, p := range a.store.State.Patrols {
			if p.Enabled && !p.NextRun.IsZero() && !p.NextRun.After(now) {
				duePatrols = append(duePatrols, p)
			}
		}
		a.mu.Unlock()
		for _, d := range due {
			if err := a.runSchedule(d.s, d.slot); err != nil {
				fmt.Fprintln(a.errw, "schedule error:", err)
			}
			ran++
		}
		for _, p := range duePatrols {
			run := a.runPatrol(p, false)
			if run.Result != "ok" {
				a.printf("patrol %s: %s — %s", p.Name, run.Result, run.Detail)
			}
			ran++
		}
		for _, r := range a.pollTriggers(now) {
			a.printf("trigger [%s] %s — %s", r.Status, r.Reason, r.Detail)
			ran++
		}
		if once {
			a.printf("daemon --once: ran %d due schedule(s)/patrol(s)/trigger(s)", ran)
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

// --- Memory ---

func (a *app) cmdMemory(args []string) error {
	if len(args) == 0 {
		return usageErr("memory add|search|list|export")
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "add":
		if len(pos) < 1 {
			return usageErr("memory add [--scope global|project|bot] [--owner <id>] [--title T] \"<body>\"")
		}
		scope := flags["scope"]
		if scope == "" {
			scope = "global"
		}
		m := &Memory{ID: a.store.NextID("mem"), Scope: scope, Owner: flags["owner"],
			Title: flags["title"], Body: strings.Join(pos, " "), Source: "cli", CreatedAt: time.Now()}
		if m.Title == "" {
			m.Title = truncate(m.Body, 40)
		}
		a.store.State.Memories = append(a.store.State.Memories, m)
		// also append to human-editable Markdown
		md := filepath.Join(a.store.Home, "memory", scope+".md")
		f, _ := os.OpenFile(md, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if f != nil {
			fmt.Fprintf(f, "\n## %s (%s)\n\n%s\n", m.Title, m.CreatedAt.Format("2006-01-02 15:04"), m.Body)
			f.Close()
		}
		a.store.Save()
		a.printf("memory %s saved (scope=%s)", m.ID, m.Scope)
		return nil
	case "search", "list":
		query := strings.ToLower(strings.Join(pos, " "))
		var hits []*Memory
		for _, m := range a.store.State.Memories {
			hay := strings.ToLower(m.Title + " " + m.Body + " " + m.Scope + " " + m.Owner)
			ok := true
			for _, tok := range strings.Fields(query) {
				if !strings.Contains(hay, tok) {
					ok = false
				}
			}
			if ok {
				hits = append(hits, m)
			}
		}
		if a.json {
			a.printJSON(hits)
			return nil
		}
		if len(hits) == 0 {
			a.printf("(no memories matched)")
		}
		for _, m := range hits {
			a.printf("%s [%s/%s] %s — %s", m.ID, m.Scope, m.Owner, m.Title, truncate(m.Body, 80))
		}
		return nil
	case "export":
		var b strings.Builder
		b.WriteString("# HerdingCats memory export\n\n")
		for _, m := range a.store.State.Memories {
			fmt.Fprintf(&b, "## [%s] %s\n\n%s\n\n_Source: %s, %s_\n\n", m.Scope, m.Title, Redact(m.Body), m.Source, m.CreatedAt.Format(time.RFC3339))
		}
		if len(pos) > 0 {
			if err := os.WriteFile(pos[0], []byte(b.String()), 0o644); err != nil {
				return err
			}
			a.printf("exported %d memories to %s", len(a.store.State.Memories), pos[0])
			return nil
		}
		a.printf("%s", b.String())
		return nil
	}
	return usageErr("memory add|search|list|export")
}

func (a *app) cmdUsage() error {
	var inTok, outTok int64
	var cost float64
	measured, unmeasured := 0, 0
	byBot := map[string]int{}
	for _, t := range a.store.State.Tasks {
		byBot[t.BotID]++
		if t.Usage != nil && (t.Usage.Source == "pi" || t.Usage.Source == "demo-simulated") {
			measured++
			if t.Usage.InputTokens != nil {
				inTok += *t.Usage.InputTokens
			}
			if t.Usage.OutputTokens != nil {
				outTok += *t.Usage.OutputTokens
			}
			if t.Usage.CostUSD != nil {
				cost += *t.Usage.CostUSD
			}
		} else {
			unmeasured++
		}
	}
	if a.json {
		a.printJSON(map[string]any{"tasks": len(a.store.State.Tasks), "measured_tasks": measured,
			"unmeasured_tasks": unmeasured, "input_tokens": inTok, "output_tokens": outTok,
			"cost_usd": cost, "tasks_by_bot": byBot})
		return nil
	}
	a.printf("Tasks: %d (measured: %d, usage unavailable: %d)", len(a.store.State.Tasks), measured, unmeasured)
	if measured == 0 {
		a.printf("Tokens/cost: unavailable (no Pi-measured tasks yet; HerdingCats does not fabricate usage)")
	} else {
		a.printf("Input tokens: %d  Output tokens: %d  Provider-reported cost: $%.4f", inTok, outTok, cost)
	}
	keys := make([]string, 0, len(byBot))
	for k := range byBot {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		a.printf("  %-24s %d tasks", k, byBot[k])
	}
	return nil
}

func (a *app) cmdConfig(args []string) error {
	cfg := filepath.Join(a.store.Home, "config.yaml")
	data, err := os.ReadFile(cfg)
	if err != nil {
		return fmt.Errorf("no config yet; run herdingcats init")
	}
	a.printf("# %s", cfg)
	a.printf("%s", strings.TrimSpace(string(data)))
	return nil
}
