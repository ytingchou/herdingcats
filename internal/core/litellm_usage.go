package core

// LiteLLM token-usage mod backend (read:litellm permission).
//
// Reads usage from the company's LiteLLM proxy with the key that already
// lives server-side in Pi's models.json — the key never reaches mod JS,
// logs, or API responses. Endpoints tried (LiteLLM versions differ, so
// parsing is tolerant and failures are reported honestly, never faked):
//   GET /spend/logs?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD  (this week)
//   GET /key/info                                              (key spend/budget)
// Weekly budget defaults to US$500 per person (company policy at time of
// writing) and is configurable in 成本中心 settings (WeeklyBudgetUSD).
// Per-Bot breakdown is not available from LiteLLM, so local cost-center
// token counts by Bot are attached and labeled as local.

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"time"
)

const defaultWeeklyBudgetUSD = 500.0

var (
	litellmUsageMu    sync.Mutex
	litellmUsageCache map[string]any
	litellmUsageAt    time.Time
)

func (a *app) weeklyBudgetUSD() float64 {
	if a.store.State.Cost != nil && a.store.State.Cost.WeeklyBudgetUSD > 0 {
		return a.store.State.Cost.WeeklyBudgetUSD
	}
	return defaultWeeklyBudgetUSD
}

func litellmGET(cfg *LiteLLMConfig, key, path string) (any, error) {
	tr := &http.Transport{}
	if cfg.InsecureSkipVerify {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // user opted in at setup
	}
	client := &http.Client{Timeout: 15 * time.Second, Transport: tr}
	req, err := http.NewRequest("GET", cfg.BaseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("連不上 LiteLLM：%s", redactExact(err.Error(), key))
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("LiteLLM %s 回 HTTP %d：%s", path, resp.StatusCode,
			truncateRunes(redactExact(string(body), key), 200))
	}
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return nil, fmt.Errorf("LiteLLM %s 回的不是 JSON", path)
	}
	return v, nil
}

func numField(m map[string]any, keys ...string) (float64, bool) {
	for _, k := range keys {
		if v, ok := m[k].(float64); ok {
			return v, true
		}
	}
	return 0, false
}

// litellmUsageReport is cached 60s; force bypasses the cache.
func (a *app) litellmUsageReport(force bool) map[string]any {
	litellmUsageMu.Lock()
	if !force && litellmUsageCache != nil && time.Since(litellmUsageAt) < 60*time.Second {
		cached := litellmUsageCache
		litellmUsageMu.Unlock()
		return cached
	}
	litellmUsageMu.Unlock()

	budget := a.weeklyBudgetUSD()
	now := time.Now()
	weekStart := weekStart(now)
	out := map[string]any{
		"configured": false, "budget_usd": budget,
		"week_start": weekStart.Format("2006-01-02"),
		"used_usd":   nil, "remaining_usd": nil, "used_pct": nil,
		"scope": "", "by_model": []map[string]any{}, "errors": []string{},
		"note": "金額來自公司 LiteLLM；拿不到就誠實顯示拿不到，不編數字。週預算可在成本中心改（預設 US$500/人/週）。",
	}
	cfg, key, keySet := a.effectiveLiteLLM()
	if cfg == nil || cfg.BaseURL == "" || !keySet || key == "" {
		out["errors"] = []string{"尚未設定公司 LiteLLM 連線（設定頁），或金鑰不在 Pi 設定裡"}
		a.attachLocalBotUsage(out, now)
		return out
	}
	out["configured"] = true
	out["base_url"] = cfg.BaseURL
	errs := []string{}

	// 1) This week's spend logs (preferred: true weekly scope).
	logsPath := fmt.Sprintf("/spend/logs?start_date=%s&end_date=%s",
		weekStart.Format("2006-01-02"), now.Format("2006-01-02"))
	if v, err := litellmGET(cfg, key, logsPath); err == nil {
		if rows, ok := v.([]any); ok {
			var total float64
			byModel := map[string]*map[string]any{}
			var tokens float64
			for _, r := range rows {
				row, _ := r.(map[string]any)
				if row == nil {
					continue
				}
				spend, _ := numField(row, "spend", "cost", "total_cost")
				total += spend
				tok, _ := numField(row, "total_tokens", "tokens")
				tokens += tok
				model, _ := row["model"].(string)
				if model == "" {
					model = "（未指定）"
				}
				if byModel[model] == nil {
					m := map[string]any{"model": model, "spend_usd": 0.0, "tokens": 0.0, "calls": 0}
					byModel[model] = &m
				}
				(*byModel[model])["spend_usd"] = (*byModel[model])["spend_usd"].(float64) + spend
				(*byModel[model])["tokens"] = (*byModel[model])["tokens"].(float64) + tok
				(*byModel[model])["calls"] = (*byModel[model])["calls"].(int) + 1
			}
			models := []map[string]any{}
			for _, m := range byModel {
				models = append(models, *m)
			}
			sort.Slice(models, func(i, j int) bool {
				return models[i]["spend_usd"].(float64) > models[j]["spend_usd"].(float64)
			})
			out["used_usd"] = total
			out["tokens"] = tokens
			out["calls"] = len(rows)
			out["by_model"] = models
			out["scope"] = "本週（LiteLLM /spend/logs）"
		} else {
			errs = append(errs, "/spend/logs 回傳格式不認識")
		}
	} else {
		errs = append(errs, err.Error())
	}

	// 2) Key info: spend + server-side budget (scope may be total).
	if v, err := litellmGET(cfg, key, "/key/info"); err == nil {
		if m, ok := v.(map[string]any); ok {
			info, _ := m["info"].(map[string]any)
			if info == nil {
				info = m
			}
			if spend, ok := numField(info, "spend"); ok {
				out["key_spend_usd"] = spend
				if out["used_usd"] == nil {
					out["used_usd"] = spend
					out["scope"] = "金鑰累計（LiteLLM /key/info，非本週；/spend/logs 拿不到時才用）"
				}
			}
			if maxBudget, ok := numField(info, "max_budget"); ok && maxBudget > 0 {
				out["server_max_budget_usd"] = maxBudget
			}
			if d, ok := info["budget_duration"].(string); ok && d != "" {
				out["server_budget_duration"] = d
			}
			if models, ok := info["models"].([]any); ok {
				out["key_models"] = models
			}
		}
	} else {
		errs = append(errs, err.Error())
	}

	if used, ok := out["used_usd"].(float64); ok {
		remaining := budget - used
		out["remaining_usd"] = remaining
		if budget > 0 {
			out["used_pct"] = used * 100 / budget
		}
		out["near_limit"] = budget > 0 && used >= budget*0.8
		out["over_limit"] = remaining < 0
	}
	out["errors"] = errs
	a.attachLocalBotUsage(out, now)

	litellmUsageMu.Lock()
	litellmUsageCache = out
	litellmUsageAt = time.Now()
	litellmUsageMu.Unlock()
	return out
}

func (a *app) attachLocalBotUsage(out map[string]any, now time.Time) {
	a.mu.Lock()
	rep := a.buildCostReport(now)
	a.mu.Unlock()
	byBot := []map[string]any{}
	for _, r := range rep.ByBot {
		byBot = append(byBot, map[string]any{"bot": r.Key, "tokens": r.TotalTokens,
			"tasks": r.Tasks, "source": "本機成本中心（LiteLLM 無 Bot 分解）"})
	}
	out["by_bot_local"] = byBot
}
