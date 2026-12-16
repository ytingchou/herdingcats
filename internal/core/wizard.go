package core

// Bot creation wizard （建立 Bot 精靈）: describe the job in plain Chinese,
// answer 3-5 big-button questions, preview the card, test-drive, create.
//
// Intent analysis is rule-based keyword matching (deterministic, offline,
// no tokens). Pi-assisted refinement is intentionally NOT wired: there is
// no existing runtime hook that returns a structured draft, and inventing
// one would fake integration. The draft says so honestly (Notes field).
// Everything the wizard creates is a normal Bot directory (bot.yaml +
// SOUL.md + AGENTS.md + examples.md); patrol/trigger/schedule suggestions
// are created DISABLED and only when the user opts in.

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ---------- draft model ----------

type WizardOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Desc  string `json:"desc,omitempty"`
}

type WizardQuestion struct {
	ID       string         `json:"id"`
	Question string         `json:"question"`
	Why      string         `json:"why,omitempty"`
	Options  []WizardOption `json:"options"`
	Default  string         `json:"default"` // used when skipped
}

// AutomationSuggestion is a patrol/trigger/schedule the wizard proposes.
// Enabled is always false in a draft: automation never starts by itself.
type AutomationSuggestion struct {
	Kind        string `json:"kind"` // patrol|trigger|schedule
	Name        string `json:"name"`
	Description string `json:"description"`
	Cron        string `json:"cron,omitempty"`
	Check       string `json:"check,omitempty"`     // patrol check type
	Condition   string `json:"condition,omitempty"` // trigger condition
	Prompt      string `json:"prompt,omitempty"`
	Enabled     bool   `json:"enabled"` // always false until user enables
}

type BotDraft struct {
	Description   string                `json:"description"`
	Intent        string                `json:"intent"`
	IntentLabel   string                `json:"intent_label"`
	ID            string                `json:"id"`
	Name          string                `json:"name"`
	Emoji         string                `json:"emoji"`
	AvatarChoices []string              `json:"avatar_choices"`
	Color         string                `json:"color"`
	ColorChoices  []string              `json:"color_choices"`
	Tone          string                `json:"tone"` // 專業|親切|簡潔|幽默
	ToneChoices   []string              `json:"tone_choices"`
	Role          string                `json:"role"`
	Purpose       string                `json:"purpose"`
	Soul          string                `json:"soul"`
	Skills        []string              `json:"skills"`
	Tools         []string              `json:"tools"`
	Model         string                `json:"model"` // inherit = follow user's AI setup
	ModelNote     string                `json:"model_note"`
	Thinking      string                `json:"thinking"` // low|medium|high
	GroupID       string                `json:"group_id,omitempty"`
	GroupName     string                `json:"group_name,omitempty"`
	Examples      []string              `json:"examples"`
	Patrol        *AutomationSuggestion `json:"patrol,omitempty"`
	Trigger       *AutomationSuggestion `json:"trigger,omitempty"`
	Questions     []WizardQuestion      `json:"questions"`
	Answers       map[string]string     `json:"answers,omitempty"`
	Duplicate     bool                  `json:"duplicate,omitempty"`
	SuggestedID   string                `json:"suggested_id,omitempty"`
	Notes         []string              `json:"notes,omitempty"`
}

var wizardTones = []string{"專業", "親切", "簡潔", "幽默"}
var wizardColors = []string{"#ffe3cc", "#d9f2e3", "#dbeafe", "#f3e8ff", "#ffe4e6", "#fef3c7", "#e0e7ff", "#dcfce7"}

var wizardExampleChips = []string{
	"幫我盯 Airflow 有沒有失敗的 DAG",
	"每週五幫我整理週報",
	"幫我 review PR，找 bug 和風險",
	"盯 Jira 快到期的工單提醒我",
	"幫我寫測試，補齊覆蓋率",
	"每天早上整理今天要做的事",
}

// toneInstruction is written into SOUL.md so personality actually steers
// replies, not just the card.
func toneInstruction(tone string) string {
	switch tone {
	case "親切":
		return "語氣親切溫暖，像可靠的同事：先講結論，再用白話解釋，適度鼓勵，不用艱澀術語。"
	case "簡潔":
		return "語氣簡潔：只講重點，用條列，每句話都要有資訊量，不寒暄、不重複。"
	case "幽默":
		return "語氣輕鬆幽默，可以適度開玩笑，但結論、數字與風險必須認真準確，不拿錯誤開玩笑。"
	default: // 專業
		return "語氣專業嚴謹：結論先行，附證據與不確定性說明，不誇大、不臆測。"
	}
}

// ---------- rule-based intent analysis ----------

type wizardIntent struct {
	id, label, botID, name, role, tone, thinking, groupID, groupName string
	keywords                                                         []string
	avatars                                                          []string
	color                                                            string
	skills, tools, examples                                          []string
	purpose                                                          string
	monitor                                                          bool // asks frequency question first
	patrol                                                           *AutomationSuggestion
	trigger                                                          *AutomationSuggestion
}

var wizardIntents = []wizardIntent{
	{
		id: "airflow-watch", label: "盯 Airflow / 資料管線", botID: "airflow-watcher",
		name: "Airflow 守護員", role: "airflow-watcher", tone: "簡潔", thinking: "medium",
		groupID: "data-engineering-team", groupName: "資料工程團隊", monitor: true,
		keywords: []string{"airflow", "dag", "etl", "資料管線", "data pipeline", "排程失敗"},
		avatars:  []string{"🌬️", "🌀", "🚨", "🦉"}, color: "#dbeafe",
		skills: []string{"airflow", "dag-design", "data-quality", "scheduling"},
		tools:  []string{"讀取 log", "查排程狀態", "整理失敗原因"},
		examples: []string{"檢查今天有沒有失敗的 DAG，整理原因和影響範圍",
			"這個 DAG 為什麼一直 retry？給我修法", "幫我看 backfill 會不會重複寫入"},
		purpose: "盯住 Airflow DAG 的健康：發現失敗先整理原因、影響範圍與建議修法，讓人不必自己翻 log。",
		patrol: &AutomationSuggestion{Kind: "patrol", Name: "airflow-daily-check",
			Description: "每天早上巡邏失敗任務（建立後預設停用，你啟用才跑）",
			Cron:        "0 9 * * 1-5", Check: "failed-tasks"},
	},
	{
		id: "weekly-report", label: "整理週報 / 彙報", botID: "weekly-helper",
		name: "週報小幫手", role: "weekly-reporter", tone: "親切", thinking: "low",
		groupID: "project-management-team", groupName: "專案管理團隊", monitor: true,
		keywords: []string{"週報", "weekly", "彙報", "月報", "日報", "整理報告"},
		avatars:  []string{"📰", "🗞️", "✍️", "🐰"}, color: "#fef3c7",
		skills: []string{"weekly-report", "summarization", "git-history"},
		tools:  []string{"讀 Git 紀錄", "整理任務清單", "寫成條列報告"},
		examples: []string{"整理我這週完成的工作，寫成週報",
			"把這週的會議結論整理成三個重點", "幫我寫給主管看的進度彙報"},
		purpose: "把一週的工作（Git 紀錄、任務、會議結論）整理成清楚的週報：完成什麼、卡在哪、下週做什麼。",
		trigger: &AutomationSuggestion{Kind: "schedule", Name: "weekly-report-friday",
			Description: "每週五早上自動產生週報草稿（建立後預設停用，你啟用才跑）",
			Cron:        "0 9 * * 5", Prompt: "整理我這週完成的工作，產生週報草稿：完成事項、進行中、下週計畫。"},
	},
	{
		id: "pr-review", label: "Review PR / Code", botID: "pr-review-bot",
		name: "PR 審查員", role: "code-reviewer", tone: "專業", thinking: "high",
		groupID: "engineering-team", groupName: "工程團隊",
		keywords: []string{"review", "pr", "pull request", "審查", "code review", "看 code"},
		avatars:  []string{"🔍", "🧐", "🦊", "📐"}, color: "#f3e8ff",
		skills: []string{"code-review", "bug-hunting", "security-review"},
		tools:  []string{"讀 diff", "查呼叫端影響", "列風險清單"},
		examples: []string{"review 我目前的變更，找 bug 和風險",
			"這個 PR 有沒有漏改的地方？", "幫我看這段程式的效能與安全問題"},
		purpose: "仔細審查程式變更：找正確性 bug、漏改的呼叫端、安全與效能風險，每個問題附檔案與理由，不挑格式小毛病。",
		trigger: &AutomationSuggestion{Kind: "trigger", Name: "main-commit-review",
			Description: "main 有新 commit 就自動 review（建立後預設停用，你啟用才跑）",
			Condition:   "main", Prompt: "main 有新 commit {{commit}}，review 這次變更並回報風險。"},
	},
	{
		id: "jira-watch", label: "盯 Jira 工單", botID: "jira-watcher",
		name: "Jira 守護員", role: "jira-pm", tone: "簡潔", thinking: "low",
		groupID: "project-management-team", groupName: "專案管理團隊", monitor: true,
		keywords: []string{"jira", "工單", "ticket", "到期", "逾期", "sprint", "backlog"},
		avatars:  []string{"📋", "🎫", "⏰", "🦉"}, color: "#d9f2e3",
		skills: []string{"jira", "prioritization", "status-report"},
		tools:  []string{"查 Jira（唯讀）", "整理到期清單", "排優先順序"},
		examples: []string{"查我有哪些快到期的 Jira 工單",
			"整理今天最重要的三件工單", "這個 sprint 還剩什麼沒做完？"},
		purpose: "盯住 Jira 工單：快到期、逾期、卡住的先整理出來並排優先順序，讓人一早知道先做什麼。只讀不寫，不會亂改工單。",
		patrol: &AutomationSuggestion{Kind: "patrol", Name: "jira-overdue-daily",
			Description: "每天早上巡邏逾期工單（建立後預設停用，你啟用才跑）",
			Cron:        "0 9 * * 1-5", Check: "jira-overdue"},
	},
	{
		id: "write-tests", label: "寫測試 / 驗證", botID: "test-writer",
		name: "測試工程師", role: "verification-engineer", tone: "專業", thinking: "medium",
		groupID: "engineering-team", groupName: "工程團隊",
		keywords: []string{"測試", "test", "覆蓋率", "coverage", "驗證", "qa", "unit test"},
		avatars:  []string{"✅", "🧪", "🎯", "🐢"}, color: "#dcfce7",
		skills: []string{"testing", "test-design", "coverage"},
		tools:  []string{"讀程式碼", "寫測試", "跑測試驗證"},
		examples: []string{"幫這個模組補齊單元測試",
			"找出沒有測試覆蓋的關鍵路徑", "這個 bug 寫一個能重現的測試"},
		purpose: "為程式補上真正有用的測試：先找關鍵路徑與邊界情況，寫完實際跑過，失敗就老實回報，不假裝通過。",
	},
	{
		id: "frontend", label: "前端開發", botID: "frontend-helper",
		name: "前端小幫手", role: "frontend-engineer", tone: "親切", thinking: "medium",
		groupID: "design-quality-team", groupName: "設計品質團隊",
		keywords: []string{"前端", "frontend", "react", "vue", "css", "網頁", "ui 元件"},
		avatars:  []string{"🖥️", "🎨", "🦄", "🐱"}, color: "#ffe4e6",
		skills:   []string{"frontend", "css", "accessibility"},
		tools:    []string{"讀專案程式", "改畫面與互動", "檢查響應式版面"},
		examples: []string{"幫我做一個登入頁面", "這個版面在手機上跑掉了，幫我修", "把這個元件拆小一點"},
		purpose:  "協助前端開發：畫面、互動、響應式與無障礙，改完說明怎麼驗證。",
	},
	{
		id: "java", label: "Java 後端", botID: "java-helper",
		name: "Java 小幫手", role: "java-engineer", tone: "專業", thinking: "medium",
		groupID: "java-fullstack-team", groupName: "Java 全端團隊",
		keywords: []string{"java", "spring", "maven", "gradle", "jvm"},
		avatars:  []string{"☕", "🌋", "🦉", "🐘"}, color: "#ffe3cc",
		skills:   []string{"java", "spring", "jvm-tuning"},
		tools:    []string{"讀專案程式", "查 stack trace", "寫修法與測試"},
		examples: []string{"這個 Spring 錯誤幫我找原因", "幫我寫一個 REST API", "這段 Java 有沒有效能問題？"},
		purpose:  "協助 Java/Spring 開發與除錯：先看 stack trace 與專案慣例，再給最小修法與驗證方式。",
	},
	{
		id: "python", label: "Python 開發", botID: "python-helper",
		name: "Python 小幫手", role: "python-engineer", tone: "親切", thinking: "medium",
		groupID: "python-fullstack-team", groupName: "Python 全端團隊",
		keywords: []string{"python", "fastapi", "flask", "django", "pytest", "腳本"},
		avatars:  []string{"🐍", "🌿", "🦎", "🐱"}, color: "#d9f2e3",
		skills:   []string{"python", "automation-scripts", "data-processing"},
		tools:    []string{"讀專案程式", "寫腳本", "跑測試驗證"},
		examples: []string{"幫我寫一個整理 Excel 的腳本", "這個 Python 錯誤幫我找原因", "幫我把這段程式改快一點"},
		purpose:  "協助 Python 開發與自動化腳本：寫完實際跑過驗證，錯誤老實回報。",
	},
	{
		id: "reminder", label: "提醒 / 自動化", botID: "reminder-helper",
		name: "提醒小幫手", role: "automation", tone: "親切", thinking: "low",
		groupID: "project-management-team", groupName: "專案管理團隊", monitor: true,
		keywords: []string{"提醒", "每天早上", "定時", "排程", "自動化", "remind", "schedule"},
		avatars:  []string{"⏰", "🔔", "🐓", "🌞"}, color: "#fef3c7",
		skills:   []string{"automation", "scheduling", "briefing"},
		tools:    []string{"整理待辦", "定時彙報", "檢查狀態"},
		examples: []string{"整理今天要做的事，排優先順序", "檢查有沒有卡住的任務", "彙整昨天的進度"},
		purpose:  "定時整理與提醒：把待辦、卡住的事、快到期的事整理成一早就能看的清單。",
		trigger: &AutomationSuggestion{Kind: "schedule", Name: "morning-briefing",
			Description: "平日早上 9 點整理今日待辦（建立後預設停用，你啟用才跑）",
			Cron:        "0 9 * * 1-5", Prompt: "整理今天要做的事：待辦、卡住的任務、快到期的事項，排優先順序。"},
	},
	{
		id: "uiux", label: "UI/UX 設計", botID: "design-helper",
		name: "設計小幫手", role: "uiux-designer", tone: "親切", thinking: "medium",
		groupID: "design-quality-team", groupName: "設計品質團隊",
		keywords: []string{"設計", "ux", "wireframe", "介面", "使用者體驗", "layout"},
		avatars:  []string{"🎨", "✏️", "🦄", "🐰"}, color: "#ffe4e6",
		skills:   []string{"uiux", "wireframe", "usability"},
		tools:    []string{"分析流程", "提版面建議", "寫文案"},
		examples: []string{"幫我設計設定頁的版面", "這個流程哪裡讓使用者卡住？", "幫我寫錯誤訊息文案"},
		purpose:  "協助 UI/UX：先理解使用者目標，再給版面與文案建議，說明取捨。",
	},
	{
		id: "architect", label: "架構設計", botID: "arch-helper",
		name: "架構小幫手", role: "architect", tone: "專業", thinking: "high",
		groupID: "engineering-team", groupName: "工程團隊",
		keywords: []string{"架構", "architecture", "系統設計", "api 設計", "技術選型"},
		avatars:  []string{"🏗️", "🧭", "🦉", "📐"}, color: "#e0e7ff",
		skills:   []string{"architecture", "api-design", "tradeoff-analysis"},
		tools:    []string{"讀專案結構", "比較方案", "寫決策紀錄"},
		examples: []string{"幫我設計這個系統的架構", "這兩個方案哪個好？列取捨", "幫我設計 API 介面"},
		purpose:  "協助架構決策：先看現有系統與限制，比較方案取捨，給可落地的建議與風險。",
	},
}

func genericIntent() wizardIntent {
	return wizardIntent{
		id: "general", label: "通用助理", botID: "my-helper",
		name: "我的小幫手", role: "custom", tone: "親切", thinking: "medium",
		avatars: []string{"🐱", "🤖", "🦊", "🌟"}, color: "#ffe3cc",
		skills:   []string{"general"},
		tools:    []string{"整理資訊", "寫文件", "查專案內容"},
		examples: []string{"幫我整理這份資料的重點", "幫我寫一封信", "解釋這個概念給我聽"},
		purpose:  "協助處理日常工作：整理、撰寫、查詢與分析，結論先行、附依據。",
	}
}

// draftFromDescription is the rule-based Step-1 analysis. Pure function
// except duplicate marking, which needs the home dir.
func (a *app) draftFromDescription(desc string) *BotDraft {
	desc = strings.TrimSpace(desc)
	lower := strings.ToLower(desc)
	intent := genericIntent()
	best := 0
	for _, in := range wizardIntents {
		score := 0
		for _, kw := range in.keywords {
			if strings.Contains(lower, strings.ToLower(kw)) {
				score++
			}
		}
		if score > best {
			best, intent = score, in
		}
	}
	d := &BotDraft{
		Description: desc, Intent: intent.id, IntentLabel: intent.label,
		ID: intent.botID, Name: intent.name, Emoji: intent.avatars[0],
		AvatarChoices: intent.avatars, Color: intent.color, ColorChoices: wizardColors,
		Tone: intent.tone, ToneChoices: wizardTones, Role: intent.role,
		Purpose: intent.purpose, Skills: intent.skills, Tools: intent.tools,
		Model: "inherit", Thinking: intent.thinking,
		ModelNote: "跟隨你的 AI 設定（不用另外選）；思考深度已依工作性質建議，可在預覽改。",
		GroupID:   intent.groupID, GroupName: intent.groupName,
		Examples: intent.examples, Patrol: intent.patrol, Trigger: intent.trigger,
		Notes: []string{"這份草稿由本機規則產生（關鍵字判斷，不花 token）；還沒接 Pi 精修，你可以在預覽直接改。"},
	}
	if desc != "" && intent.id == "general" {
		// Keep the user's own words as the purpose for unmatched jobs.
		d.Purpose = desc
	}
	d.Soul = buildSoul(d)
	d.Questions = interviewQuestions(intent, a)
	if a != nil {
		if _, err := FindBot(a.store.Home, d.ID); err == nil {
			d.Duplicate = true
			d.SuggestedID = a.uniqueBotID(d.ID)
		}
	}
	return d
}

func buildSoul(d *BotDraft) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s — SOUL\n\n", d.Name)
	fmt.Fprintf(&b, "## 職責\n\n%s\n\n", d.Purpose)
	if d.Description != "" && d.Description != d.Purpose {
		fmt.Fprintf(&b, "使用者原話：「%s」\n\n", d.Description)
	}
	fmt.Fprintf(&b, "## 個性與語氣（%s）\n\n%s\n\n", d.Tone, toneInstruction(d.Tone))
	b.WriteString("## 工作方式\n\n1. 先確認目標與限制，不清楚就問一句關鍵問題。\n2. 做之前先看現有資料/程式，不憑空假設。\n3. 結論先行，附證據；不確定就老實說，不編造結果。\n4. 需要改東西或對外送出時，先讓使用者核准。\n")
	if len(d.Examples) > 0 {
		b.WriteString("\n## 典型任務\n\n")
		for _, e := range d.Examples {
			b.WriteString("- " + e + "\n")
		}
	}
	return b.String()
}

// interviewQuestions builds 3-5 adaptive big-button questions. Every
// question has a safe default so the whole step is skippable.
func interviewQuestions(intent wizardIntent, a *app) []WizardQuestion {
	var qs []WizardQuestion
	if intent.monitor {
		qs = append(qs, WizardQuestion{
			ID: "frequency", Question: "多久檢查一次？", Why: "決定巡邏/排程節奏（建立後預設停用，你啟用才跑）",
			Default: "daily",
			Options: []WizardOption{
				{"15min", "⏱️ 每 15 分鐘", "盯得很緊，適合重要系統"},
				{"hourly", "🕐 每小時", "平衡及時與打擾"},
				{"daily", "🌅 每天早上", "一早看一次就好（預設）"},
				{"manual", "🖐️ 手動就好", "我叫它才做，不自動跑"},
			}})
	} else {
		qs = append(qs, WizardQuestion{
			ID: "frequency", Question: "什麼時候叫它做事？", Default: "manual",
			Options: []WizardOption{
				{"manual", "🖐️ 我叫它才做", "手動派工（預設）"},
				{"daily", "🌅 每天早上先整理", "建立每日排程（預設停用）"},
				{"weekly", "🗓️ 每週一次", "建立每週排程（預設停用）"},
			}})
	}
	qs = append(qs, WizardQuestion{
		ID: "action", Question: "發現問題時，先通知你還是直接修？", Why: "決定它能不能自己動手",
		Default: "notify",
		Options: []WizardOption{
			{"notify", "🔔 先通知我", "只整理原因與建議，你拍板（預設，最安全）"},
			{"propose", "📝 先寫好修法等我核准", "草稿先做好，你按核准才執行"},
			{"fix", "🔧 直接修，修完回報", "信任它自己處理，事後看結果"},
		}})
	qs = append(qs, WizardQuestion{
		ID: "format", Question: "回報想要什麼格式？", Default: "bullets",
		Options: []WizardOption{
			{"bullets", "📋 條列重點", "三到五個重點（預設）"},
			{"detail", "📖 詳細報告", "原因、證據、下一步都寫清楚"},
			{"short", "⚡ 一句話結論", "只講結論，需要再追問"},
		}})
	scopeOpts := []WizardOption{{"current", "📁 目前專案", "在你綁定的專案裡工作（預設）"},
		{"any", "🌐 不限專案", "哪裡都能幫忙"},
		{"ask", "❓ 每次先問我", "動手前先確認範圍"}}
	scopeDefault := "current"
	if a == nil || a.currentProject() == nil {
		scopeOpts[0].Desc = "之後綁定專案就自動在那工作"
	}
	qs = append(qs, WizardQuestion{
		ID: "scope", Question: "工作範圍是？", Default: scopeDefault, Options: scopeOpts})
	qs = append(qs, WizardQuestion{
		ID: "tone", Question: "說話風格想要？", Default: intent.tone,
		Options: []WizardOption{
			{"專業", "🎩 專業", "嚴謹、附證據"},
			{"親切", "😊 親切", "像可靠同事，白話解釋"},
			{"簡潔", "⚡ 簡潔", "只講重點"},
			{"幽默", "😄 幽默", "輕鬆，但結論認真"},
		}})
	return qs
}

// applyAnswers folds interview answers (missing = defaults) into the draft:
// tone, automation cron, and a preferences section in SOUL.
func applyAnswers(d *BotDraft, answers map[string]string) *BotDraft {
	if answers == nil {
		answers = map[string]string{}
	}
	get := func(id string) string {
		if v := strings.TrimSpace(answers[id]); v != "" {
			return v
		}
		for _, q := range d.Questions {
			if q.ID == id {
				return q.Default
			}
		}
		return ""
	}
	d.Answers = map[string]string{}
	for _, q := range d.Questions {
		d.Answers[q.ID] = get(q.ID)
	}
	if t := get("tone"); t != "" {
		d.Tone = t
	}
	cronByFreq := map[string]string{
		"15min": "*/15 * * * *", "hourly": "0 * * * *",
		"daily": "0 9 * * 1-5", "weekly": "0 9 * * 5",
	}
	if cron, ok := cronByFreq[get("frequency")]; ok {
		if d.Patrol != nil {
			d.Patrol.Cron = cron
		}
		if d.Trigger != nil && d.Trigger.Kind == "schedule" {
			d.Trigger.Cron = cron
		}
		if d.Patrol == nil && d.Trigger == nil {
			d.Trigger = &AutomationSuggestion{Kind: "schedule", Name: d.ID + "-schedule",
				Description: "定時執行典型任務（建立後預設停用，你啟用才跑）",
				Cron:        cron, Prompt: firstExample(d)}
		}
	}
	// Rebuild SOUL with preferences appended (idempotent: strip old block).
	soul := d.Soul
	if i := strings.Index(soul, "\n## 使用者偏好"); i >= 0 {
		soul = soul[:i]
	}
	if strings.TrimSpace(soul) == "" {
		soul = buildSoul(d)
	}
	label := func(id, val string) string {
		for _, q := range d.Questions {
			if q.ID == id {
				for _, o := range q.Options {
					if o.Value == val {
						return o.Label
					}
				}
			}
		}
		return val
	}
	d.Soul = strings.TrimRight(soul, "\n") + fmt.Sprintf(
		"\n\n## 使用者偏好（建立精靈訪談）\n\n- 檢查/執行節奏：%s\n- 發現問題時：%s\n- 回報格式：%s\n- 工作範圍：%s\n- 語氣：%s — %s\n",
		label("frequency", get("frequency")), label("action", get("action")),
		label("format", get("format")), label("scope", get("scope")),
		d.Tone, toneInstruction(d.Tone))
	return d
}

func firstExample(d *BotDraft) string {
	if len(d.Examples) > 0 {
		return d.Examples[0]
	}
	return d.Purpose
}

func (a *app) uniqueBotID(base string) string {
	if _, err := FindBot(a.store.Home, base); err != nil {
		return base
	}
	for i := 2; i < 1000; i++ {
		id := fmt.Sprintf("%s-%d", base, i)
		if _, err := FindBot(a.store.Home, id); err != nil {
			return id
		}
	}
	return base + "-new"
}

var colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func validateDraft(d *BotDraft) error {
	if !ValidID(d.ID) {
		return fmt.Errorf("Bot 代號 %q 不合法：要用小寫英文開頭，只能含小寫英文、數字、-、_（例如 airflow-watcher）", d.ID)
	}
	if strings.TrimSpace(d.Name) == "" {
		return fmt.Errorf("請給 Bot 一個名字")
	}
	if d.Color != "" && !colorRe.MatchString(d.Color) {
		return fmt.Errorf("顏色格式不對（要像 #ffe3cc）")
	}
	switch d.Thinking {
	case "", "low", "medium", "high":
	default:
		return fmt.Errorf("思考深度只能是 low / medium / high")
	}
	return nil
}

// createBotFromDraft writes the Bot directory (+ optional disabled
// automation). mode: "" = error on duplicate with suggestion,
// "suffix" = auto-suffix the id.
func (a *app) createBotFromDraft(d *BotDraft, mode string, withAutomation bool) (*Bot, []string, error) {
	if d.Answers != nil || len(d.Questions) > 0 {
		applyAnswers(d, d.Answers)
	}
	if err := validateDraft(d); err != nil {
		return nil, nil, err
	}
	if _, err := FindBot(a.store.Home, d.ID); err == nil {
		if mode == "suffix" {
			d.ID = a.uniqueBotID(d.ID)
		} else {
			return nil, nil, &duplicateBotError{ID: d.ID, Suggested: a.uniqueBotID(d.ID)}
		}
	}
	dst := filepath.Join(a.store.Home, "bots", d.ID)
	agents := fmt.Sprintf("# %s — AGENTS\n\n- Never embed, request, or log credentials; use env:NAME references only.\n- Delegation cannot escalate permissions.\n- Never fabricate test results, metrics, or citations.\n- 語氣：%s。%s\n", d.Name, d.Tone, toneInstruction(d.Tone))
	if err := WriteBotFilesAppearance(dst, d.ID, d.Name, firstNonEmpty(d.Role, "custom"),
		firstNonEmpty(d.Purpose, d.Description), d.Skills, d.Soul, agents,
		d.Emoji, d.Color, d.Tone, firstNonEmpty(d.Thinking, "medium"), firstNonEmpty(d.Model, "inherit")); err != nil {
		return nil, nil, err
	}
	// examples.md with the draft's example tasks
	if len(d.Examples) > 0 {
		var b strings.Builder
		fmt.Fprintf(&b, "# %s — 範例任務\n\n", d.Name)
		for _, e := range d.Examples {
			fmt.Fprintf(&b, "```\nherdingcats run %s %q\n```\n\n", d.ID, e)
		}
		os.WriteFile(filepath.Join(dst, "examples.md"), []byte(b.String()), 0o644)
	}
	bot, err := FindBot(a.store.Home, d.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("建立後驗證失敗：%w", err)
	}
	a.store.Audit("bot.create.wizard", d.ID+" intent="+d.Intent)
	var created []string
	if withAutomation {
		created = a.createDraftAutomation(bot, d)
	}
	a.store.Save()
	return bot, created, nil
}

type duplicateBotError struct{ ID, Suggested string }

func (e *duplicateBotError) Error() string {
	return fmt.Sprintf("已經有一位 Bot 叫 %q 了。可以用 %q，或改個名字。", e.ID, e.Suggested)
}

// createDraftAutomation creates patrol/trigger/schedule records DISABLED.
func (a *app) createDraftAutomation(bot *Bot, d *BotDraft) []string {
	var out []string
	now := time.Now()
	loc, _ := LoadTZ("Asia/Taipei")
	next := func(cron string) time.Time {
		if c, err := ParseCron(cron); err == nil && loc != nil {
			return c.Next(now, loc)
		}
		return time.Time{}
	}
	if p := d.Patrol; p != nil {
		a.store.State.Patrols = append(a.store.State.Patrols, &Patrol{
			ID: a.store.NextID("patrol"), Name: p.Name, Cron: p.Cron, Timezone: "Asia/Taipei",
			Check: p.Check, BotID: bot.ID, Days: 7, Enabled: false,
			NextRun: next(p.Cron), CreatedAt: now})
		out = append(out, "巡邏「"+p.Name+"」（已建立，預設停用）")
	}
	if tr := d.Trigger; tr != nil {
		switch tr.Kind {
		case "schedule":
			a.store.State.Schedules = append(a.store.State.Schedules, &Schedule{
				ID: a.store.NextID("sched"), Name: tr.Name, Cron: tr.Cron, Timezone: "Asia/Taipei",
				BotID: bot.ID, Prompt: tr.Prompt, Enabled: false,
				NextRun: next(tr.Cron), CreatedAt: now})
			out = append(out, "排程「"+tr.Name+"」（已建立，預設停用）")
		case "trigger":
			a.store.State.Triggers = append(a.store.State.Triggers, &Trigger{
				ID: a.store.NextID("trig"), Name: tr.Name, Type: "git", Condition: tr.Condition,
				BotID: bot.ID, Prompt: tr.Prompt, Enabled: false,
				CooldownSec: 300, MaxRunsPerDay: 10, CreatedAt: now})
			out = append(out, "觸發器「"+tr.Name+"」（已建立，預設停用）")
		}
	}
	return out
}

// cloneBotWizard copies an existing Bot (or built-in template) with new
// id/name/avatar. Duplicate handling mirrors create.
func (a *app) cloneBotWizard(srcID, newID, name, emoji, color, tone, mode string) (*Bot, error) {
	src, err := FindBot(a.store.Home, srcID)
	if err != nil {
		return nil, err
	}
	if newID == "" {
		newID = a.uniqueBotID(srcID + "-copy")
	}
	if !ValidID(newID) {
		return nil, fmt.Errorf("Bot 代號 %q 不合法：要用小寫英文開頭，只能含小寫英文、數字、-、_", newID)
	}
	if _, err := FindBot(a.store.Home, newID); err == nil {
		if mode == "suffix" {
			newID = a.uniqueBotID(newID)
		} else {
			return nil, &duplicateBotError{ID: newID, Suggested: a.uniqueBotID(newID)}
		}
	}
	dst := filepath.Join(a.store.Home, "bots", newID)
	if err := copyBotDirAllowlist(src.Dir, dst); err != nil {
		return nil, err
	}
	if name == "" {
		name = src.Name + "（複製）"
	}
	if err := rewriteBotYAML(dst, map[string]string{
		"id": newID, "name": name, "emoji": emoji, "color": color, "tone": tone,
	}); err != nil {
		return nil, err
	}
	if tone != "" {
		// keep SOUL tone line in sync
		if data, err := os.ReadFile(filepath.Join(dst, "SOUL.md")); err == nil {
			os.WriteFile(filepath.Join(dst, "SOUL.md"),
				[]byte(string(data)+"\n\n## 語氣（"+tone+"）\n\n"+toneInstruction(tone)+"\n"), 0o644)
		}
	}
	bot, err := FindBot(a.store.Home, newID)
	if err != nil {
		return nil, fmt.Errorf("複製後驗證失敗：%w", err)
	}
	a.store.Audit("bot.clone.wizard", srcID+" -> "+newID)
	return bot, nil
}

// rewriteBotYAML sets metadata scalar fields in bot.yaml, inserting missing
// ones under metadata:. Values are quoted; empty value = leave unchanged.
func rewriteBotYAML(dir string, fields map[string]string) error {
	p := filepath.Join(dir, "bot.yaml")
	data, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	done := map[string]bool{}
	inMeta := false
	metaEnd := -1
	for i, ln := range lines {
		trim := strings.TrimSpace(ln)
		if trim == "metadata:" {
			inMeta = true
			continue
		}
		if inMeta {
			if len(ln) > 0 && ln[0] != ' ' && trim != "" {
				inMeta = false
				metaEnd = i
			} else if key, _, ok := splitKey(trim); ok {
				if v, want := fields[key]; want && v != "" {
					lines[i] = "  " + key + ": " + strconv.Quote(v)
					done[key] = true
				}
			}
		}
	}
	var insert []string
	for _, key := range []string{"id", "name", "emoji", "color", "tone"} {
		if v := fields[key]; v != "" && !done[key] {
			insert = append(insert, "  "+key+": "+strconv.Quote(v))
		}
	}
	if len(insert) > 0 {
		if metaEnd < 0 {
			metaEnd = len(lines)
		}
		lines = append(lines[:metaEnd], append(insert, lines[metaEnd:]...)...)
	}
	return os.WriteFile(p, []byte(strings.Join(lines, "\n")), 0o644)
}

// updateBotAppearance persists emoji/color/tone for an existing Bot
// (Bot edit in web UI) and syncs the SOUL tone note.
func (a *app) updateBotAppearance(botID, emoji, color, tone string) (*Bot, error) {
	bot, err := FindBot(a.store.Home, botID)
	if err != nil {
		return nil, err
	}
	if color != "" && !colorRe.MatchString(color) {
		return nil, fmt.Errorf("顏色格式不對（要像 #ffe3cc）")
	}
	if tone != "" {
		ok := false
		for _, t := range wizardTones {
			if t == tone {
				ok = true
			}
		}
		if !ok {
			return nil, fmt.Errorf("語氣只能是：%s", strings.Join(wizardTones, "、"))
		}
	}
	if err := rewriteBotYAML(bot.Dir, map[string]string{
		"emoji": emoji, "color": color, "tone": tone}); err != nil {
		return nil, err
	}
	if tone != "" && tone != bot.Tone {
		if data, err := os.ReadFile(filepath.Join(bot.Dir, "SOUL.md")); err == nil {
			s := string(data)
			if i := strings.Index(s, "\n## 語氣（"); i >= 0 {
				s = s[:i]
			}
			os.WriteFile(filepath.Join(bot.Dir, "SOUL.md"),
				[]byte(strings.TrimRight(s, "\n")+"\n\n## 語氣（"+tone+"）\n\n"+toneInstruction(tone)+"\n"), 0o644)
		}
	}
	a.store.Audit("bot.appearance", botID)
	return FindBot(a.store.Home, botID)
}

// sanitizeEmoji keeps an avatar plain-text and short: HTML/script
// metacharacters and controls are stripped, length capped. Imported
// Bot emoji is attacker-controlled (share packs) and rendered in the
// web UI, so it must never carry markup.
func sanitizeEmoji(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || strings.ContainsRune("<>&\"'`\\/=", r) {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
	runes := []rune(strings.TrimSpace(s))
	if len(runes) > 8 {
		runes = runes[:8]
	}
	return string(runes)
}

func botEmojiFor(b *Bot) string {
	if b != nil && b.Emoji != "" {
		if e := sanitizeEmoji(b.Emoji); e != "" {
			return e
		}
	}
	if b != nil {
		return botEmoji(b.ID)
	}
	return "🤖"
}

func botColorFor(b *Bot) string {
	if b != nil && b.Color != "" {
		return b.Color
	}
	return "#ffe3cc"
}

// builtinBotIDs (share.go) marks the 12 shipped templates.

// ---------- Web API (token enforced by ws.api before dispatch) ----------

func (ws *webServer) wizardAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	rest := strings.Trim(strings.TrimPrefix(path, "bot-wizard"), "/")
	switch {
	case rest == "draft" && r.Method == "POST":
		var body struct {
			Description string `json:"description"`
		}
		decodeBody(r, &body)
		if strings.TrimSpace(body.Description) == "" {
			writeJSON(w, 400, map[string]any{"error": "先用中文描述你想請這位 Bot 做什麼，例如「幫我盯 Airflow 失敗」"})
			return
		}
		a.mu.Lock()
		d := a.draftFromDescription(body.Description)
		a.mu.Unlock()
		writeJSON(w, 200, map[string]any{"draft": d, "chips": wizardExampleChips})
	case rest == "templates" && r.Method == "GET":
		a.mu.Lock()
		defer a.mu.Unlock()
		bots, _ := LoadBots(a.store.Home)
		type row struct {
			ID, Name, Description, Emoji, Color, Tone string
			Builtin                                   bool
		}
		var templates, mine []row
		for _, b := range bots {
			rw := row{b.ID, b.Name, b.Description, botEmojiFor(b), botColorFor(b), b.Tone, builtinBotIDs[b.ID]}
			if rw.Builtin {
				templates = append(templates, rw)
			} else {
				mine = append(mine, rw)
			}
		}
		writeJSON(w, 200, map[string]any{"templates": templates, "bots": mine, "chips": wizardExampleChips})
	case rest == "create" && r.Method == "POST":
		var body struct {
			Draft          BotDraft `json:"draft"`
			Mode           string   `json:"mode"` // ""|suffix
			WithAutomation bool     `json:"with_automation"`
		}
		decodeBody(r, &body)
		a.mu.Lock()
		bot, created, err := a.createBotFromDraft(&body.Draft, body.Mode, body.WithAutomation)
		a.mu.Unlock()
		if err != nil {
			if dup, ok := err.(*duplicateBotError); ok {
				writeJSON(w, 409, map[string]any{"error": dup.Error(), "duplicate": true,
					"id": dup.ID, "suggested_id": dup.Suggested})
				return
			}
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "bot": botView(bot), "automation": created,
			"message": fmt.Sprintf("✅ %s %s 建立好了！", botEmojiFor(bot), bot.Name)})
	case (rest == "clone" || rest == "from-template") && r.Method == "POST":
		var body struct {
			SourceID string `json:"source_id"`
			NewID    string `json:"new_id"`
			Name     string `json:"name"`
			Emoji    string `json:"emoji"`
			Color    string `json:"color"`
			Tone     string `json:"tone"`
			Mode     string `json:"mode"`
		}
		decodeBody(r, &body)
		a.mu.Lock()
		bot, err := a.cloneBotWizard(body.SourceID, body.NewID, body.Name, body.Emoji, body.Color, body.Tone, body.Mode)
		a.mu.Unlock()
		if err != nil {
			if dup, ok := err.(*duplicateBotError); ok {
				writeJSON(w, 409, map[string]any{"error": dup.Error(), "duplicate": true,
					"id": dup.ID, "suggested_id": dup.Suggested})
				return
			}
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "bot": botView(bot),
			"message": fmt.Sprintf("✅ %s %s 建立好了（複製自 %s）！", botEmojiFor(bot), bot.Name, body.SourceID)})
	case rest == "test-drive" && r.Method == "POST":
		// 試跑： run an example task through the normal async job path with
		// the not-yet-created Bot definition. DEMO when Pi/AI not set up.
		var body struct {
			Draft BotDraft `json:"draft"`
			Task  string   `json:"task"`
		}
		decodeBody(r, &body)
		d := &body.Draft
		if err := validateDraft(d); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		task := strings.TrimSpace(body.Task)
		if task == "" {
			task = firstExample(d)
		}
		bot := &Bot{ID: d.ID, Name: d.Name, Role: d.Role, Description: d.Purpose,
			Emoji: d.Emoji, Color: d.Color, Tone: d.Tone,
			Model: firstNonEmpty(d.Model, "inherit"), Models: []string{firstNonEmpty(d.Model, "inherit")},
			Thinking: firstNonEmpty(d.Thinking, "medium"), Skills: d.Skills}
		// Soul via BotInstructions (temp dir); objective stays clean.
		tdDir := filepath.Join(a.store.Home, "wizard-testdrive", d.ID)
		os.MkdirAll(tdDir, 0o755)
		os.WriteFile(filepath.Join(tdDir, "SOUL.md"), []byte(d.Soul), 0o644)
		bot.Dir = tdDir
		job, err := a.startJob(bot, task, "", d.Name+"（試跑）",
			execOptions{source: "wizard-test", route: "cheap-first"}, "")
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
			return
		}
		st := a.piStatus(nil)
		writeJSON(w, 200, map[string]any{"ok": true, "job": a.jobView(job), "demo": st.Demo,
			"pi_status": st, "demo_reason_code": st.ReasonCode, "demo_reason": st.Reason,
			"message": map[bool]string{true: "🧪 試跑中（" + st.Reason + "）", false: "🧪 試跑中"}[st.Demo]})
	case rest == "appearance" && r.Method == "POST":
		var body struct {
			BotID string `json:"bot_id"`
			Emoji string `json:"emoji"`
			Color string `json:"color"`
			Tone  string `json:"tone"`
		}
		decodeBody(r, &body)
		a.mu.Lock()
		bot, err := a.updateBotAppearance(body.BotID, body.Emoji, body.Color, body.Tone)
		a.mu.Unlock()
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "bot": botView(bot)})
	default:
		writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
	}
}

func botView(b *Bot) map[string]any {
	return map[string]any{
		"id": b.ID, "name": b.Name, "description": b.Description, "role": b.Role,
		"emoji": botEmojiFor(b), "color": botColorFor(b), "tone": b.Tone,
		"model": b.Model, "thinking": b.Thinking, "skills": b.Skills,
	}
}

// ---------- CLI: bot new (interactive wizard) ----------

// cmdBotNew: herdingcats bot new ["描述"] [--yes] [--suffix] [--automation]
// Interactive on a tty/pipe: describe -> big numbered options -> preview ->
// create. --yes skips questions with defaults (scriptable / smoke tests).
func (a *app) cmdBotNew(pos []string, flags map[string]string) error {
	desc := strings.Join(pos, " ")
	sc := bufio.NewScanner(a.in)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	askLine := func(prompt string) string {
		fmt.Fprint(a.out, prompt)
		if sc.Scan() {
			return strings.TrimSpace(sc.Text())
		}
		return ""
	}
	if desc == "" {
		a.printf("✨ 建立新 Bot — 先用中文說說你想請它做什麼。")
		a.printf("  例如：%s", strings.Join(wizardExampleChips[:3], "／"))
		desc = askLine("想請這位 Bot 做什麼？ ")
	}
	if desc == "" {
		return fmt.Errorf("還沒描述工作內容。例：herdingcats bot new \"幫我盯 Airflow 失敗\"")
	}
	d := a.draftFromDescription(desc)
	a.printf("")
	a.printf("我先這樣規劃（本機規則判斷，不花 token）：")
	a.printf("  %s %s（%s）— %s", d.Emoji, d.Name, d.ID, d.IntentLabel)
	a.printf("  職責：%s", d.Purpose)
	a.printf("  語氣：%s　思考深度：%s　技能：%s", d.Tone, d.Thinking, strings.Join(d.Skills, "、"))
	if d.GroupName != "" {
		a.printf("  適合加入：%s（%s）", d.GroupName, d.GroupID)
	}
	if d.Duplicate {
		a.printf("  ⚠️ 代號 %s 已被使用，建議改用 %s", d.ID, d.SuggestedID)
	}
	answers := map[string]string{}
	if flags["yes"] != "true" {
		for _, q := range d.Questions {
			a.printf("")
			a.printf("%s（Enter 用預設）", q.Question)
			for i, o := range q.Options {
				mark := ""
				if o.Value == q.Default {
					mark = " ← 預設"
				}
				a.printf("  %d. %s%s", i+1, o.Label, mark)
			}
			line := askLine("選編號：")
			if n, err := strconv.Atoi(line); err == nil && n >= 1 && n <= len(q.Options) {
				answers[q.ID] = q.Options[n-1].Value
			}
		}
		// avatar + name tweaks
		a.printf("")
		a.printf("頭像選一個（Enter 用 %s）：%s", d.Emoji, strings.Join(d.AvatarChoices, " "))
		if line := askLine("頭像 emoji："); line != "" {
			d.Emoji = line
		}
		if line := askLine(fmt.Sprintf("名字（Enter 用「%s」）：", d.Name)); line != "" {
			d.Name = line
		}
		if d.Duplicate {
			if line := askLine(fmt.Sprintf("代號（Enter 用建議的 %s）：", d.SuggestedID)); line != "" {
				d.ID = line
			} else {
				d.ID = d.SuggestedID
			}
		}
	}
	d.Answers = answers
	applyAnswers(d, answers)
	a.printf("")
	a.printf("預覽卡片：")
	a.printf("  ┌ %s %s（%s）", d.Emoji, d.Name, d.ID)
	a.printf("  │ %s", d.Purpose)
	a.printf("  │ 語氣 %s · 思考 %s · 範例：%s", d.Tone, d.Thinking, firstExample(d))
	if d.Patrol != nil {
		a.printf("  │ 🗓️ %s", d.Patrol.Description)
	}
	if d.Trigger != nil {
		a.printf("  │ 🗓️ %s", d.Trigger.Description)
	}
	a.printf("  └")
	if flags["yes"] != "true" {
		if line := askLine("就這樣建立嗎？（Enter 建立 / n 取消）"); strings.EqualFold(line, "n") {
			a.printf("已取消，沒有建立。")
			return nil
		}
	}
	mode := ""
	if flags["suffix"] == "true" || flags["yes"] == "true" {
		mode = "suffix"
	}
	bot, created, err := a.createBotFromDraft(d, mode, flags["automation"] == "true")
	if err != nil {
		return err
	}
	if a.json {
		a.printJSON(map[string]any{"bot": botView(bot), "automation": created})
		return nil
	}
	a.printf("✅ %s %s 建立好了！試試：herdingcats chat %s %q", botEmojiFor(bot), bot.Name, bot.ID, firstExample(d))
	for _, c := range created {
		a.printf("  🗓️ %s — 到首頁「已規劃」啟用", c)
	}
	return nil
}
