package core

// Cost Center: weekly token quota, per-Bot/per-model/per-project usage,
// 70/90% alerts, smart-routing suggestions, CSV export. Honesty rules:
// measured usage (Pi-reported) and estimates are always labeled separately;
// USD is shown only from provider-reported cost or a rate the user entered
// themselves — prices are never invented.

import (
	"encoding/csv"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const defaultWeeklyQuotaTokens = 5_000_000

func (a *app) costSettings() *CostSettings {
	if a.store.State.Cost == nil {
		a.store.State.Cost = &CostSettings{WeeklyQuotaTokens: defaultWeeklyQuotaTokens}
	}
	if a.store.State.Cost.WeeklyQuotaTokens <= 0 {
		a.store.State.Cost.WeeklyQuotaTokens = defaultWeeklyQuotaTokens
	}
	if a.store.State.Cost.WeeklyBudgetUSD <= 0 {
		a.store.State.Cost.WeeklyBudgetUSD = defaultWeeklyBudgetUSD
	}
	return a.store.State.Cost
}

// weekStart returns Monday 00:00 local time of the week containing now.
func weekStart(now time.Time) time.Time {
	d := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	offset := (int(d.Weekday()) + 6) % 7 // Mon=0
	return d.AddDate(0, 0, -offset)
}

type CostRow struct {
	Key            string   `json:"key"`
	Tasks          int      `json:"tasks"`
	MeasuredTokens int64    `json:"measured_tokens"`
	EstimateTokens int64    `json:"estimate_tokens"`
	TotalTokens    int64    `json:"total_tokens"`
	SharePct       float64  `json:"share_pct"`
	USD            *float64 `json:"usd,omitempty"` // nil = unknown, never invented
	USDSource      string   `json:"usd_source,omitempty"`
}

type CostReport struct {
	WeekStart       time.Time      `json:"week_start"`
	QuotaTokens     int64          `json:"quota_tokens"`
	MeasuredTokens  int64          `json:"measured_tokens"`
	EstimateTokens  int64          `json:"estimate_tokens"`
	TotalTokens     int64          `json:"total_tokens"`
	RemainingTokens int64          `json:"remaining_tokens"`
	UsedPct         float64        `json:"used_pct"`
	Alert           string         `json:"alert,omitempty"` // ""|warn70|warn90|over
	UnmeasuredTasks int            `json:"unmeasured_tasks"`
	ByBot           []CostRow      `json:"by_bot"`
	ByModel         []CostRow      `json:"by_model"`
	ByProject       []CostRow      `json:"by_project"`
	USD             *float64       `json:"usd,omitempty"`
	USDNote         string         `json:"usd_note"`
	Suggestions     []string       `json:"suggestions,omitempty"`
	CheapModel      string         `json:"cheap_model,omitempty"`
	AskDefault      string         `json:"ask_default,omitempty"`
	WeeklyBudgetUSD float64        `json:"weekly_budget_usd,omitempty"`
	LiteLLM         map[string]any `json:"litellm,omitempty"` // absorbed token-usage mod data
}

func (a *app) buildCostReport(now time.Time) CostReport {
	settings := a.costSettings()
	start := weekStart(now)
	rep := CostReport{WeekStart: start, QuotaTokens: settings.WeeklyQuotaTokens, CheapModel: settings.CheapModel, AskDefault: a.store.State.AskDefault}
	bots := map[string]*CostRow{}
	models := map[string]*CostRow{}
	projects := map[string]*CostRow{}
	row := func(m map[string]*CostRow, key string) *CostRow {
		if key == "" {
			key = "（未指定）"
		}
		if m[key] == nil {
			m[key] = &CostRow{Key: key}
		}
		return m[key]
	}
	var usdTotal float64
	usdKnown := false
	for _, t := range a.store.State.Tasks {
		if t.CreatedAt.Before(start) {
			continue
		}
		measured, isMeasured := usageTokens(t.Usage)
		var estimate int64
		if !isMeasured {
			estimate = estimateTokens(t.Objective) + estimateTokens(t.Result)
			rep.UnmeasuredTasks++
		}
		rep.MeasuredTokens += measured
		rep.EstimateTokens += estimate
		for _, r := range []*CostRow{row(bots, t.BotID), row(models, t.Model), row(projects, t.ProjectName)} {
			r.Tasks++
			r.MeasuredTokens += measured
			r.EstimateTokens += estimate
			r.TotalTokens += measured + estimate
		}
		// USD: provider-reported first, then user-entered rate. Nothing else.
		var taskUSD *float64
		var src string
		if t.Usage != nil && t.Usage.CostUSD != nil {
			v := *t.Usage.CostUSD
			taskUSD, src = &v, "provider"
		} else if rate, ok := settings.RatesPerMillion[t.Model]; ok && rate > 0 {
			v := float64(measured+estimate) / 1_000_000 * rate
			taskUSD, src = &v, "user-rate"
		}
		if taskUSD != nil {
			usdTotal += *taskUSD
			usdKnown = true
			for _, r := range []*CostRow{bots[t.BotID], models[firstNonEmpty(t.Model, "（未指定）")], projects[firstNonEmpty(t.ProjectName, "（未指定）")]} {
				if r.USD == nil {
					v := 0.0
					r.USD = &v
				}
				*r.USD += *taskUSD
				r.USDSource = src
			}
		}
	}
	rep.TotalTokens = rep.MeasuredTokens + rep.EstimateTokens
	rep.RemainingTokens = rep.QuotaTokens - rep.TotalTokens
	if rep.QuotaTokens > 0 {
		rep.UsedPct = float64(rep.TotalTokens) / float64(rep.QuotaTokens) * 100
	}
	switch {
	case rep.UsedPct >= 100:
		rep.Alert = "over"
	case rep.UsedPct >= 90:
		rep.Alert = "warn90"
	case rep.UsedPct >= 70:
		rep.Alert = "warn70"
	}
	finish := func(m map[string]*CostRow) []CostRow {
		out := []CostRow{}
		for _, r := range m {
			if rep.TotalTokens > 0 {
				r.SharePct = float64(r.TotalTokens) / float64(rep.TotalTokens) * 100
			}
			out = append(out, *r)
		}
		sort.Slice(out, func(i, j int) bool { return out[i].TotalTokens > out[j].TotalTokens })
		return out
	}
	rep.ByBot, rep.ByModel, rep.ByProject = finish(bots), finish(models), finish(projects)
	if usdKnown {
		rep.USD = &usdTotal
		rep.USDNote = "金額來自 provider 回報或你自己輸入的費率"
	} else {
		rep.USDNote = "尚無金額資料：provider 未回報費用、你也還沒輸入費率，所以只顯示 token（不猜價格）。用 cost --rate 模型=每百萬token美元 輸入"
	}
	rep.Suggestions = a.costSuggestions(rep)
	return rep
}

var expensiveModelRe = regexp.MustCompile(`(?i)opus|gpt-5|o3|ultra|max`)

func (a *app) costSuggestions(rep CostReport) []string {
	var out []string
	settings := a.costSettings()
	for _, r := range rep.ByModel {
		if expensiveModelRe.MatchString(r.Key) && r.SharePct >= 30 {
			s := fmt.Sprintf("模型 %s 佔本週用量 %.0f%%：簡單問答/摘要/格式整理可改用便宜模型，複雜架構與高風險驗證再用它。", r.Key, r.SharePct)
			if settings.CheapModel != "" {
				s += fmt.Sprintf("已設定便宜模型 %s，按「套用智慧路由」讓 Bot 先用便宜的、失敗再升級。", settings.CheapModel)
			} else {
				s += "先設定便宜模型：cost --cheap <模型名稱>。"
			}
			out = append(out, s)
		}
	}
	if rep.Alert == "warn70" || rep.Alert == "warn90" || rep.Alert == "over" {
		out = append(out, fmt.Sprintf("本週已用 %.0f%% 額度：考慮把巡邏/排程改便宜模型，或調高每週額度（cost --quota）。", rep.UsedPct))
	}
	if rep.UnmeasuredTasks > 0 {
		out = append(out, fmt.Sprintf("有 %d 個任務沒有 provider 用量回報，數字含估算（已分開標示）。", rep.UnmeasuredTasks))
	}
	return out
}

// applySmartRouting prepends the cheap model to each Bot's model list in
// bot.yaml (cheap-first routing then tries it first, falls back on failure).
func (a *app) applySmartRouting() ([]string, error) {
	settings := a.costSettings()
	if settings.CheapModel == "" {
		return nil, fmt.Errorf("先設定便宜模型：herdingcats cost --cheap <模型名稱>（例如公司輕量模型）")
	}
	bots, _ := LoadBots(a.store.Home)
	var changed []string
	modelLine := regexp.MustCompile(`(?m)^(\s*model:\s*).*$`)
	for _, b := range bots {
		if len(b.Models) > 0 && b.Models[0] == settings.CheapModel {
			continue
		}
		path := b.Dir + string(os.PathSeparator) + "bot.yaml"
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		orig := "inherit"
		if len(b.Models) > 0 {
			orig = strings.Join(b.Models, ", ")
		}
		if strings.Contains(orig, settings.CheapModel) {
			continue
		}
		newData := modelLine.ReplaceAll(data, []byte("${1}["+settings.CheapModel+", "+orig+"]"))
		if string(newData) == string(data) {
			continue
		}
		if err := os.WriteFile(path, newData, 0o644); err != nil {
			return changed, err
		}
		changed = append(changed, b.ID)
	}
	a.store.Audit("cost.smart_routing", settings.CheapModel+" bots="+strings.Join(changed, ","))
	return changed, nil
}

// csvSafe neutralizes spreadsheet formula injection: a cell starting
// with = + - @ (or tab/CR before them) is prefixed with a quote so
// Excel/Sheets treat it as text, never a formula. Bot/model/project
// keys are user/Bot-controlled strings.
func csvSafe(s string) string {
	t := strings.TrimLeft(s, " \t\r\n")
	if t != "" && strings.ContainsRune("=+@-", rune(t[0])) {
		return "'" + s
	}
	return s
}

func (a *app) cmdCost(args []string) error {
	if len(args) > 0 && args[0] == "budget" {
		return a.cmdCostBudget(args[1:])
	}
	_, flags := parseArgs(args)
	settings := a.costSettings()
	changed := false
	if flags["quota"] != "" {
		n, err := strconv.ParseInt(strings.ReplaceAll(flags["quota"], ",", ""), 10, 64)
		if err != nil || n <= 0 {
			return fmt.Errorf("--quota 要是正整數 token，例如 --quota 5000000")
		}
		settings.WeeklyQuotaTokens = n
		changed = true
	}
	if flags["cheap"] != "" {
		settings.CheapModel = flags["cheap"]
		changed = true
	}
	if flags["rate"] != "" {
		model, rateStr, ok := strings.Cut(flags["rate"], "=")
		rate, err := strconv.ParseFloat(rateStr, 64)
		if !ok || model == "" || err != nil || rate < 0 {
			return fmt.Errorf("--rate 格式：--rate 模型名稱=每百萬token美元（例如 --rate sonnet=3）")
		}
		if settings.RatesPerMillion == nil {
			settings.RatesPerMillion = map[string]float64{}
		}
		settings.RatesPerMillion[model] = rate
		changed = true
	}
	if flags["apply-routing"] == "true" {
		bots, err := a.applySmartRouting()
		if err != nil {
			return err
		}
		a.printf("⚡ 已套用智慧路由：%d 位 Bot 先用便宜模型 %s，失敗自動升級（%s）", len(bots), settings.CheapModel, strings.Join(bots, ", "))
		changed = true
	}
	if changed {
		settings.UpdatedAt = time.Now()
		a.store.Save()
	}
	rep := a.buildCostReport(time.Now())
	if flags["csv"] == "true" {
		w := csv.NewWriter(a.out)
		w.Write([]string{"dimension", "key", "tasks", "measured_tokens", "estimate_tokens", "total_tokens", "share_pct", "usd", "usd_source"})
		write := func(dim string, rows []CostRow) {
			for _, r := range rows {
				usd := ""
				if r.USD != nil {
					usd = strconv.FormatFloat(*r.USD, 'f', 4, 64)
				}
				w.Write([]string{csvSafe(dim), csvSafe(r.Key), strconv.Itoa(r.Tasks),
					strconv.FormatInt(r.MeasuredTokens, 10), strconv.FormatInt(r.EstimateTokens, 10),
					strconv.FormatInt(r.TotalTokens, 10), strconv.FormatFloat(r.SharePct, 'f', 1, 64), usd, csvSafe(r.USDSource)})
			}
		}
		write("bot", rep.ByBot)
		write("model", rep.ByModel)
		write("project", rep.ByProject)
		w.Flush()
		return nil
	}
	if a.json {
		a.printJSON(rep)
		return nil
	}
	a.printf("💰 成本中心（本週自 %s 起）", rep.WeekStart.Format("2006-01-02"))
	a.printf("額度 %d tokens，已用 %d（%.1f%%），剩餘 %d", rep.QuotaTokens, rep.TotalTokens, rep.UsedPct, rep.RemainingTokens)
	a.printf("其中 provider 實測 %d、估算 %d（%d 個任務無用量回報）", rep.MeasuredTokens, rep.EstimateTokens, rep.UnmeasuredTasks)
	if rep.USD != nil {
		a.printf("金額：$%.2f（%s）", *rep.USD, rep.USDNote)
	} else {
		a.printf("金額：未知（%s）", rep.USDNote)
	}
	switch rep.Alert {
	case "warn70":
		a.printf("🟡 提醒：已用超過 70%% 每週額度")
	case "warn90":
		a.printf("🟠 警告：已用超過 90%% 每週額度")
	case "over":
		a.printf("🔴 已超過每週額度")
	}
	printRows := func(title string, rows []CostRow) {
		if len(rows) == 0 {
			return
		}
		a.printf("%s", title)
		for _, r := range rows {
			usd := ""
			if r.USD != nil {
				usd = fmt.Sprintf(" $%.2f", *r.USD)
			}
			a.printf("  %-24s %d 任務 %d tokens（%.1f%%）%s", r.Key, r.Tasks, r.TotalTokens, r.SharePct, usd)
		}
	}
	printRows("依 Bot：", rep.ByBot)
	printRows("依模型：", rep.ByModel)
	printRows("依專案：", rep.ByProject)
	for _, s := range rep.Suggestions {
		a.printf("💡 %s", s)
	}
	return nil
}
