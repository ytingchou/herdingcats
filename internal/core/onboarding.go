package core

// Onboarding bundle (v0.16.0):
//   4. 30-second first result — a brand-new user clicks once and gets a
//      visible artifact, with NO AI setup. It is a deterministic local
//      DEMO (sample meeting notes -> structured summary + action table),
//      labeled DEMO everywhere; it never pretends an AI ran. Afterwards
//      the UI guides them to connect LiteLLM / existing Pi.
//   5. Role packs — PM / engineer / QA / manager one-click combos:
//      Bot team + group + layout + example tasks (+ weekly schedule
//      where it fits), with preview before apply and one-click undo
//      that restores the previous layout/preset and removes only the
//      schedule the pack itself created.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ---------- state ----------

type OnboardingState struct {
	DemoArtifactID         string    `json:"demo_artifact_id,omitempty"`
	DemoTaskID             string    `json:"demo_task_id,omitempty"`
	DemoDoneAt             time.Time `json:"demo_done_at,omitempty"`
	RolePack               string    `json:"role_pack,omitempty"`
	PrevLayout             string    `json:"prev_layout,omitempty"`
	PrevPreset             string    `json:"prev_preset,omitempty"`
	CreatedScheduleID      string    `json:"created_schedule_id,omitempty"`
	AppliedAt              time.Time `json:"applied_at,omitempty"`
	WeeklyDashboardAsked   bool      `json:"weekly_dashboard_asked,omitempty"`
	WeeklyDashboardEnabled bool      `json:"weekly_dashboard_enabled,omitempty"`
	WeeklySpaceID          string    `json:"weekly_space_id,omitempty"`
	WeeklyUpdatedAt        time.Time `json:"weekly_updated_at,omitempty"`
}

func (a *app) onboardingState() *OnboardingState {
	if a.store.State.Onboarding == nil {
		a.store.State.Onboarding = &OnboardingState{}
	}
	return a.store.State.Onboarding
}

// ---------- 4. 30-second first result (DEMO) ----------

const demoSampleNotes = `產品週會記錄（範例文件，DEMO 用）
日期：週一上午
參加：小安、小傑、阿芬
決定：新版登入頁週五上線，先開 10% 流量觀察
決定：客服 FAQ 由阿芬本週更新完成
待辦：小安確認登入錯誤率監控告警門檻，週三前
待辦：小傑準備上線檢查清單，週四前
待辦：阿芬整理常見問題前十名，週五前
風險：第三方簡訊供應商尖峰時段可能延遲
下次會議：週五下午回顧上線結果`

// demoFirstResultContent is a deterministic, local, rule-based summary of
// the bundled sample notes. No model, no network, no token spend — and
// it says so. This is the "first visible result" before any setup.
func demoFirstResultContent() string {
	var decisions, todos, risks []string
	for _, line := range strings.Split(demoSampleNotes, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "決定："):
			decisions = append(decisions, strings.TrimPrefix(line, "決定："))
		case strings.HasPrefix(line, "待辦："):
			todos = append(todos, strings.TrimPrefix(line, "待辦："))
		case strings.HasPrefix(line, "風險："):
			risks = append(risks, strings.TrimPrefix(line, "風險："))
		}
	}
	var b strings.Builder
	b.WriteString("# 🎉 你的第一個成果（DEMO）\n\n")
	b.WriteString("> 這是 **DEMO 示範成果**：用內建範例會議記錄、在你的電腦上以本機規則整理，")
	b.WriteString("沒有連 AI、沒有花 token、沒有動你的任何檔案。連上公司 AI 後，Bot 就能對你的真實文件做同樣的事。\n\n")
	b.WriteString("## 會議重點整理\n\n### ✅ 已決定\n")
	for _, d := range decisions {
		b.WriteString("- " + d + "\n")
	}
	b.WriteString("\n### 📌 待辦清單\n\n| 待辦 | 內容 |\n|---|---|\n")
	for i, t := range todos {
		b.WriteString(fmt.Sprintf("| %d | %s |\n", i+1, t))
	}
	b.WriteString("\n### ⚠️ 風險\n")
	for _, r := range risks {
		b.WriteString("- " + r + "\n")
	}
	b.WriteString("\n## 原始範例文件\n\n```\n" + demoSampleNotes + "\n```\n\n")
	b.WriteString("## 下一步（約一分鐘）\n\n")
	b.WriteString("1. 連上 AI：首頁歡迎卡選「使用現有的 Pi 設定」，或到「設定」填公司 LiteLLM 網址＋金鑰。\n")
	b.WriteString("2. 選你的職務範本包（PM／工程師／QA／主管），團隊與版面一次設定好。\n")
	b.WriteString("3. 用中文打一句話派工，例如「幫我整理這週的會議記錄成待辦清單」。\n")
	return b.String()
}

// runDemoFirstResult creates (idempotently) the DEMO artifact + a
// completed DEMO task record so home/artifacts show a real result.
// Caller holds a.mu (web) or is a single CLI process.
func (a *app) runDemoFirstResult(force bool) (map[string]any, error) {
	a.ensureDefaults()
	st := a.onboardingState()
	if st.DemoArtifactID != "" && !force {
		if art := a.findArtifact(st.DemoArtifactID); art != nil {
			return a.demoResultPayload(art, true), nil
		}
	}
	now := time.Now()
	t := &Task{
		ID: a.store.NextID("task"), BotID: "cat-helper",
		Objective: "（DEMO）整理範例會議記錄成重點與待辦清單",
		Status:    "Completed", Source: "demo",
		Result:    "DEMO：已用本機規則整理範例會議記錄（未連 AI、未花 token）。成果在成果庫。",
		CreatedAt: now, UpdatedAt: now,
	}
	a.store.State.Tasks = append(a.store.State.Tasks, t)
	art := a.createArtifact("🎉 第一個成果：會議記錄整理（DEMO）", "markdown",
		demoFirstResultContent(), "cat-helper", t.ID, "", "",
		"DEMO onboarding first result (local rules, no AI)")
	t.Artifacts = append(t.Artifacts, art.ID)
	st.DemoArtifactID = art.ID
	st.DemoTaskID = t.ID
	st.DemoDoneAt = now
	a.store.Audit("onboarding.demo", art.ID)
	if err := a.store.Save(); err != nil {
		return nil, err
	}
	return a.demoResultPayload(art, false), nil
}

func (a *app) demoResultPayload(art *Artifact, reused bool) map[string]any {
	return map[string]any{
		"ok": true, "demo": true, "reused": reused,
		"artifact_id": art.ID, "title": art.Title,
		"ai_configured": a.aiConfigured(), "ai_source": a.aiSource(),
		"next_steps": []string{
			"連上 AI：使用現有的 Pi 設定，或設定公司 LiteLLM（約一分鐘）",
			"選職務範本包：PM／工程師／QA／主管，一鍵設定團隊與版面",
			"用中文打一句話開始派工",
		},
	}
}

// ---------- 5. role packs ----------

type roleExample struct {
	Title  string `json:"title"`
	Prompt string `json:"prompt"`
	BotID  string `json:"bot_id"`
}

type rolePack struct {
	ID             string        `json:"id"`
	Emoji          string        `json:"emoji"`
	NameZh         string        `json:"name_zh"`
	NameEn         string        `json:"name_en"`
	DescZh         string        `json:"desc_zh"`
	Bots           []string      `json:"bots"`
	Group          string        `json:"group"`
	Layout         string        `json:"layout"`
	LayoutLabel    string        `json:"layout_label"`
	Examples       []roleExample `json:"examples"`
	ScheduleBot    string        `json:"-"`
	ScheduleCron   string        `json:"-"`
	SchedulePrompt string        `json:"-"`
}

var rolePacks = []rolePack{
	{
		ID: "pm", Emoji: "📋", NameZh: "PM 專案經理", NameEn: "Product / Project Manager",
		DescZh: "追進度、整理會議、寫週報，不用自己盯每件事",
		Bots:   []string{"jira-pm", "meeting-assistant", "weekly-reporter", "assistant"},
		Group:  "project-management-team", Layout: "board", LayoutLabel: "📋 任務板",
		Examples: []roleExample{
			{"整理會議記錄", "把這份會議記錄整理成決定事項與待辦清單，標出負責人與期限", "meeting-assistant"},
			{"本週進度週報", "整理我這週的工作進度，寫成給主管看的週報", "weekly-reporter"},
			{"拆解需求", "把這個需求拆成可以派工的任務清單，估計優先順序", "jira-pm"},
		},
		ScheduleBot: "weekly-reporter", ScheduleCron: "0 9 * * 5",
		SchedulePrompt: "整理我這週的工作進度，寫成週報",
	},
	{
		ID: "engineer", Emoji: "🛠️", NameZh: "工程師", NameEn: "Engineer",
		DescZh: "寫 code、review、驗證一條龍，改動用 worktree 隔離",
		Bots:   []string{"architect", "frontend-engineer", "python-engineer", "code-reviewer", "verification-engineer"},
		Group:  "engineering-team", Layout: "chat-focus", LayoutLabel: "💬 對話專注",
		Examples: []roleExample{
			{"修 bug", "幫我找出登入逾時的 bug 原因，提出修法並補測試", "python-engineer"},
			{"Code review", "Review 我目前分支的改動，指出風險與可簡化之處", "code-reviewer"},
			{"架構評估", "評估把這個模組拆成兩個服務的利弊與遷移步驟", "architect"},
		},
	},
	{
		ID: "qa", Emoji: "🔍", NameZh: "QA 驗證", NameEn: "QA / Verification",
		DescZh: "獨立驗證、回歸測試、PR 把關，不自己驗自己",
		Bots:   []string{"verification-engineer", "code-reviewer", "pr-reviewer", "incident-doctor"},
		Group:  "design-quality-team", Layout: "board", LayoutLabel: "📋 任務板",
		Examples: []roleExample{
			{"驗證修復", "驗證這個 bug 修復是否完整，列出回歸測試清單", "verification-engineer"},
			{"PR 把關", "檢查這個 PR 的測試覆蓋與邊界條件，給出通過或退回理由", "pr-reviewer"},
			{"事故分析", "整理這次線上事故的時間線與根因，提出預防措施", "incident-doctor"},
		},
	},
	{
		ID: "manager", Emoji: "🧭", NameZh: "主管", NameEn: "Manager",
		DescZh: "統籌分派、會議決策、週報彙整，一眼看全隊狀態",
		Bots:   []string{"chief-of-staff", "meeting-assistant", "weekly-reporter", "jira-pm"},
		Group:  "project-management-team", Layout: "office-first", LayoutLabel: "🏢 辦公室優先",
		Examples: []roleExample{
			{"團隊週報", "彙整團隊這週的成果、風險與下週重點，寫成一頁報告", "weekly-reporter"},
			{"會議決策", "主持一場 Bot 會議討論下季優先順序，產出決策與行動項目", "chief-of-staff"},
			{"風險盤點", "盤點目前進行中任務的風險，哪些需要我親自介入", "chief-of-staff"},
		},
		ScheduleBot: "weekly-reporter", ScheduleCron: "0 9 * * 5",
		SchedulePrompt: "彙整團隊這週的成果、風險與下週重點，寫成一頁報告",
	},
}

func findRolePack(id string) *rolePack {
	for i := range rolePacks {
		if rolePacks[i].ID == id {
			return &rolePacks[i]
		}
	}
	return nil
}

// rolePackPreview is the read-only preview shown before apply: exactly
// what will change, nothing applied yet.
func (a *app) rolePackPreview(p *rolePack) map[string]any {
	type botRow struct {
		ID, Name, Emoji string
	}
	var bots []botRow
	for _, id := range p.Bots {
		name, emoji := id, botEmojiFor(&Bot{ID: id})
		if b, err := FindBot(a.store.Home, id); err == nil {
			name, emoji = b.Name, botEmojiFor(b)
		}
		bots = append(bots, botRow{id, name, emoji})
	}
	changes := []string{
		fmt.Sprintf("啟用 %d 隻 Bot（信任 supervised，重要動作先問你）", len(p.Bots)),
		"團隊群組：" + p.Group,
		"版面切換為 " + p.LayoutLabel,
		fmt.Sprintf("範例任務 %d 個（點了填入輸入框，不會自動執行）", len(p.Examples)),
	}
	if p.ScheduleBot != "" {
		changes = append(changes, "排程：週五 09:00 自動週報")
	}
	changes = append(changes, "可一鍵復原：回到目前的版面與設定")
	st := a.onboardingState()
	return map[string]any{
		"pack": p, "bots": bots, "changes": changes,
		"current_pack": st.RolePack, "current_layout": a.store.State.ActiveLayout,
		"applied": st.RolePack == p.ID,
	}
}

func (a *app) onboardingPayload() map[string]any {
	st := a.onboardingState()
	var packs []map[string]any
	for i := range rolePacks {
		packs = append(packs, a.rolePackPreview(&rolePacks[i]))
	}
	return map[string]any{
		"demo_done": st.DemoArtifactID != "", "demo_artifact_id": st.DemoArtifactID,
		"role_pack": st.RolePack, "packs": packs,
		"weekly_dashboard": a.weeklyDashboardPayload(),
		"ai_configured":    a.aiConfigured(), "ai_source": a.aiSource(),
	}
}

// applyRolePack applies a pack, remembering previous layout/preset for
// undo. Idempotent: re-applying the same pack keeps the original undo
// snapshot. Caller holds a.mu (web) or is a single CLI process.
func (a *app) applyRolePack(id string) (map[string]any, error) {
	p := findRolePack(id)
	if p == nil {
		return nil, fmt.Errorf("找不到職務範本包 %q（pm/engineer/qa/manager）", id)
	}
	a.ensureDefaults()
	for _, botID := range p.Bots {
		if _, err := FindBot(a.store.Home, botID); err != nil {
			return nil, err
		}
	}
	if _, err := FindGroup(a.store.Home, p.Group); err != nil {
		return nil, err
	}
	st := a.onboardingState()
	if st.RolePack != p.ID {
		// Fresh apply (or switching packs): snapshot for undo only on
		// first apply so undo returns to the pre-pack state.
		if st.RolePack == "" {
			st.PrevLayout = a.store.State.ActiveLayout
			if data, err := os.ReadFile(filepath.Join(a.store.Home, "preset.txt")); err == nil {
				st.PrevPreset = strings.TrimSpace(string(data))
			}
		}
		// Remove a schedule created by the previous pack before switching.
		a.removePackSchedule(st)
	}
	for _, botID := range p.Bots {
		a.trustRecord(botID) // supervised default
	}
	if _, problems := a.switchLayoutLocked(p.Layout); len(problems) > 0 {
		return nil, fmt.Errorf("版面切換失敗：%s", strings.Join(problems, "；"))
	}
	if p.ScheduleBot != "" && st.CreatedScheduleID == "" {
		name := "rolepack-" + p.ID + " weekly report"
		exists := false
		for _, s := range a.store.State.Schedules {
			if s.Name == name {
				exists = true
			}
		}
		if !exists {
			c, _ := ParseCron(p.ScheduleCron)
			loc, _ := LoadTZ("Asia/Taipei")
			sched := &Schedule{
				ID: a.store.NextID("sched"), Name: name, Cron: p.ScheduleCron,
				Timezone: "Asia/Taipei", BotID: p.ScheduleBot,
				Prompt: p.SchedulePrompt, Enabled: true,
				NextRun: c.Next(time.Now(), loc), CreatedAt: time.Now(),
			}
			a.store.State.Schedules = append(a.store.State.Schedules, sched)
			st.CreatedScheduleID = sched.ID
		}
	}
	_ = os.WriteFile(filepath.Join(a.store.Home, "preset.txt"), []byte("rolepack-"+p.ID+"\n"), 0o644)
	st.RolePack = p.ID
	st.AppliedAt = time.Now()
	a.store.Audit("onboarding.rolepack.apply", p.ID)
	if err := a.store.Save(); err != nil {
		return nil, err
	}
	out := a.rolePackPreview(p)
	out["ok"] = true
	out["message"] = fmt.Sprintf("✅ 已套用%s範本包：%s，版面 %s。點範例任務或直接打字開始；不喜歡可一鍵復原。",
		p.NameZh, strings.Join(p.Bots, ", "), p.LayoutLabel)
	return out, nil
}

func (a *app) removePackSchedule(st *OnboardingState) {
	if st.CreatedScheduleID == "" {
		return
	}
	kept := a.store.State.Schedules[:0]
	for _, s := range a.store.State.Schedules {
		if s.ID != st.CreatedScheduleID {
			kept = append(kept, s)
		}
	}
	a.store.State.Schedules = kept
	st.CreatedScheduleID = ""
}

// undoRolePack restores previous layout/preset and removes only the
// schedule the pack created. Bots/trust are left as-is (harmless).
func (a *app) undoRolePack() (map[string]any, error) {
	st := a.onboardingState()
	if st.RolePack == "" {
		return map[string]any{"ok": true, "message": "目前沒有套用職務範本包，不需要復原。"}, nil
	}
	prev := st.PrevLayout
	if prev == "" {
		prev = "classic"
	}
	a.removePackSchedule(st)
	if _, problems := a.switchLayoutLocked(prev); len(problems) > 0 {
		// Previous layout file may be gone; fall back to classic honestly.
		if _, problems2 := a.switchLayoutLocked("classic"); len(problems2) > 0 {
			return nil, fmt.Errorf("復原版面失敗：%s", strings.Join(problems2, "；"))
		}
		prev = "classic"
	}
	if st.PrevPreset != "" {
		_ = os.WriteFile(filepath.Join(a.store.Home, "preset.txt"), []byte(st.PrevPreset+"\n"), 0o644)
	} else {
		_ = os.Remove(filepath.Join(a.store.Home, "preset.txt"))
	}
	pack := st.RolePack
	st.RolePack = ""
	st.PrevLayout = ""
	st.PrevPreset = ""
	a.store.Audit("onboarding.rolepack.undo", pack)
	if err := a.store.Save(); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "undone": pack, "layout": prev,
		"message": "↩️ 已復原：版面回到 " + prev + "，範本包排程已移除。Bot 與你的資料都保留。"}, nil
}

// ---------- CLI ----------

func (a *app) cmdOnboarding(args []string) error {
	if len(args) == 0 {
		args = []string{"packs"}
	}
	switch args[0] {
	case "demo":
		force := len(args) > 1 && args[1] == "--force"
		out, err := a.runDemoFirstResult(force)
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(out)
			return nil
		}
		a.printf("🎉 第一個成果完成（DEMO，本機規則整理，未連 AI）：%s", out["title"])
		a.printf("   成果庫 ID：%s（herdingcats artifact show %s）", out["artifact_id"], out["artifact_id"])
		a.printf("👉 下一步：連上 AI（herdingcats setup），再選職務範本包（herdingcats onboarding packs）")
		return nil
	case "weekly-dashboard":
		enable := !(len(args) > 1 && args[1] == "--no")
		out, err := a.answerWeeklyDashboard(enable, time.Now())
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(out)
			return nil
		}
		if enable {
			a.printf("📊 %s", out["note"])
			if weeks, ok := out["weeks"].([]weekReport); ok {
				for _, w := range weeks {
					a.printf("  %s（%s）%d session · %d 專案 · %d 任務", w.Label, w.Range, w.Sessions, len(w.Projects), len(w.Tasks))
				}
			}
			a.printf("空間：%s（左側「空間」開啟）", out["space_id"])
		} else {
			a.printf("%s", out["message"])
		}
		return nil
	case "packs", "list":
		a.ensureDefaults()
		if a.json {
			a.printJSON(a.onboardingPayload())
			return nil
		}
		st := a.onboardingState()
		a.printf("%s", pick("職務範本包（一鍵設定團隊＋版面＋範例任務，可復原）：", "Role packs (one-click team + layout + examples, undoable):"))
		for i := range rolePacks {
			p := &rolePacks[i]
			mark := ""
			if st.RolePack == p.ID {
				mark = " ✅ 已套用"
			}
			a.printf("  %s %-10s %s%s", p.Emoji, p.ID, p.DescZh, mark)
			a.printf("      Bot：%s｜版面：%s", strings.Join(p.Bots, ", "), p.LayoutLabel)
		}
		a.printf("預覽：herdingcats onboarding preview <id>｜套用：herdingcats onboarding apply <id>｜復原：herdingcats onboarding undo")
		return nil
	case "preview":
		if len(args) < 2 {
			return usageErr("onboarding preview <pm|engineer|qa|manager>")
		}
		p := findRolePack(args[1])
		if p == nil {
			return fmt.Errorf("找不到職務範本包 %q（pm/engineer/qa/manager）", args[1])
		}
		a.ensureDefaults()
		prev := a.rolePackPreview(p)
		if a.json {
			a.printJSON(prev)
			return nil
		}
		a.printf("%s %s — %s", p.Emoji, p.NameZh, p.DescZh)
		for _, c := range prev["changes"].([]string) {
			a.printf("  • %s", c)
		}
		a.printf("範例任務：")
		for _, e := range p.Examples {
			a.printf("  - %s：%s", e.Title, e.Prompt)
		}
		a.printf("套用：herdingcats onboarding apply %s", p.ID)
		return nil
	case "apply":
		if len(args) < 2 {
			return usageErr("onboarding apply <pm|engineer|qa|manager>")
		}
		out, err := a.applyRolePack(args[1])
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(out)
			return nil
		}
		a.printf("%s", out["message"])
		return nil
	case "undo":
		out, err := a.undoRolePack()
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(out)
			return nil
		}
		a.printf("%s", out["message"])
		return nil
	}
	return usageErr("onboarding demo|packs|preview <id>|apply <id>|undo")
}
