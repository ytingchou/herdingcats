package core

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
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
	caps := []Capability{git, HerdrCapability(), a.piCapability()}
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
	det := a.detectPiFiles()
	report := map[string]any{
		"herdingcats": Version, "os": runtime.GOOS, "arch": runtime.GOARCH,
		"home": a.store.Home, "bots": len(bots), "groups": len(groups),
		"capabilities": caps, "demo_mode": os.Getenv("HERDINGCATS_DEMO") == "1",
		"ai_source": a.aiSource(), "ai_configured": a.aiConfigured(), "pi_status": a.piStatus(det),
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
	if st := a.piStatus(det); st.Demo || st.ReasonCode != "" {
		a.printf("⚠️ %s", st.Reason)
		if len(st.SearchedPaths) > 0 && !st.Installed {
			a.printf("   已查：%s", strings.Join(st.SearchedPaths, ", "))
		}
		a.printf("   修復：herdingcats setup pi-path <pi 路徑>，或 herdingcats setup 設定 AI 連線")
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
			st := a.piStatus(d)
			a.printf("⚠️ %s", st.Reason)
			a.printf("已查：%s", strings.Join(st.SearchedPaths, ", "))
			a.printf("指定路徑：herdingcats setup pi-path <pi 路徑>")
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
		c := a.piCapability()
		d := a.detectPiFiles()
		st := a.piStatus(d)
		if a.json {
			a.printJSON(map[string]any{"capability": c, "existing": d, "source": a.aiSource(), "pi_status": st})
			return nil
		}
		if !c.Installed {
			a.printf("⚠️ %s", st.Reason)
			a.printf("已查位置（searched_paths）：")
			for _, p := range st.SearchedPaths {
				a.printf("  - %s", p)
			}
			a.printf("指定路徑：herdingcats setup pi-path <pi 執行檔或資料夾>（或設 HERDINGCATS_PI_PATH）")
			return nil
		}
		a.printf("pi: %s %s（來源：%s）", c.Path, c.Version, c.Source)
		if st.Demo || st.ReasonCode != "" {
			a.printf("⚠️ %s", st.Reason)
		}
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
		a.printf("Run the scheduler with: herdingcats watch   (or herdingcats schedule run %s; legacy schedules auto-migrate to automation triggers)", s.ID)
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
