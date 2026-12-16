package core

// Web API for 成果庫 / Bot 評測 / 成本中心 / 統籌預設入口.
// Token auth enforced by ws.api before dispatch.

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (ws *webServer) packAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	parts := strings.Split(strings.Trim(path, "/"), "/")

	// Async execution paths manage their own locking.
	if path == "artifacts/handoff" && r.Method == "POST" {
		var body struct {
			ID          string `json:"id"`
			Bot         string `json:"bot"`
			Instruction string `json:"instruction"`
			Version     int    `json:"version"`
		}
		decodeBody(r, &body)
		a.mu.Lock()
		art := a.findArtifact(body.ID)
		var objective, title string
		if art != nil {
			v := art.current()
			if body.Version > 0 {
				if vv := art.version(body.Version); vv != nil {
					v = vv
				}
			}
			instruction := body.Instruction
			if instruction == "" {
				instruction = "請審查這份成果，指出問題並產出改進後的新版（完整內容，不要只給意見）。"
			}
			objective = fmt.Sprintf("%s\n\n## 成果：%s（%s v%d）\n\n%s", instruction, art.Title, art.ID, v.Version, v.Content)
			title = art.Title
		}
		a.mu.Unlock()
		if art == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這份成果"})
			return
		}
		bot, err := FindBot(a.store.Home, body.Bot)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": "找不到這位 Bot"})
			return
		}
		job, err := a.startJob(bot, objective, "", "🤝 成果交接："+title,
			execOptions{source: "artifact-handoff", route: "cheap-first", useCurrentProject: true, artifactID: body.ID}, "")
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": friendlyError(err)})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "job": a.jobView(job),
			"message": "已交給 " + bot.Name + "，完成後成果會自動變成新版"})
		return
	}
	if strings.HasPrefix(path, "eval/") && strings.HasSuffix(path, "/run") && r.Method == "POST" {
		botID := parts[1]
		bot, err := FindBot(a.store.Home, botID)
		if err != nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這位 Bot"})
			return
		}
		if !a.spawn(func() { _, _ = a.runEval(bot, false) }) {
			writeJSON(w, 503, map[string]any{"error": "程式正在關閉，評測未開始"})
			return
		}
		writeJSON(w, 202, map[string]any{"ok": true, "accepted": true,
			"message": "🧪 評測執行中，完成後再打開評測看結果"})
		return
	}
	if path == "eval/verify-pack" && r.Method == "POST" {
		// 在本機驗證：分享包評測案例跑目前本機 Bot（更新前先看品質）。
		var body struct {
			Content string `json:"content"`
		}
		decodeBody(r, &body)
		pack, _, err := parseShareInput(a, body.Content)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		type vres struct {
			BotID   string   `json:"bot_id"`
			Message string   `json:"message"`
			Run     *EvalRun `json:"run,omitempty"`
		}
		var out []vres
		for _, sb := range pack.Bots {
			if len(sb.Evals) == 0 {
				out = append(out, vres{sb.ID, "分享包沒有附評測案例", nil})
				continue
			}
			local, ferr := FindBot(a.store.Home, sb.ID)
			if ferr != nil {
				out = append(out, vres{sb.ID, "本機還沒有這個 Bot，先建立後再驗證", nil})
				continue
			}
			var cases []*EvalCase
			for i, se := range sb.Evals {
				cases = append(cases, &EvalCase{ID: fmt.Sprintf("pack-%d", i), BotID: sb.ID,
					Name: se.Name, Prompt: se.Prompt, Assertions: se.Assertions})
			}
			run, rerr := a.runEvalCases(local, cases, false, false)
			if rerr != nil {
				out = append(out, vres{sb.ID, "驗證失敗：" + rerr.Error(), nil})
				continue
			}
			out = append(out, vres{sb.ID, fmt.Sprintf("本機驗證（%s）：✅%d ❌%d 👀%d", run.Mode, run.Passed, run.Failed, run.Manual), run})
		}
		writeJSON(w, 200, map[string]any{"ok": true, "results": out})
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case path == "artifacts" && r.Method == "GET":
		type row struct {
			*Artifact
			KindLabel string `json:"kind_label"`
			Preview   string `json:"preview"`
		}
		var rows []row
		for _, art := range sortedArtifacts(a.store.State.Artifacts) {
			if r.URL.Query().Get("all") != "1" && isChatLikeArtifact(art) {
				continue // legacy chat transcripts are not deliverables
			}
			preview := ""
			if v := art.current(); v != nil {
				preview = truncateRunes(strings.TrimSpace(v.Content), 160)
			}
			cp := *art
			cp.Versions = nil // list view: no full contents
			rows = append(rows, row{&cp, artifactKinds[art.Kind], preview})
		}
		if rows == nil {
			rows = []row{}
		}
		writeJSON(w, 200, rows)
	case len(parts) == 2 && parts[0] == "artifacts" && r.Method == "GET":
		art := a.findArtifact(parts[1])
		if art == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這份成果"})
			return
		}
		writeJSON(w, 200, map[string]any{"artifact": art, "kind_label": artifactKinds[art.Kind]})
	case len(parts) == 3 && parts[0] == "artifacts" && parts[2] == "download" && r.Method == "GET":
		art := a.findArtifact(parts[1])
		if art == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這份成果"})
			return
		}
		v := art.current()
		if n, err := strconv.Atoi(r.URL.Query().Get("version")); err == nil && n > 0 {
			if vv := art.version(n); vv != nil {
				v = vv
			}
		}
		format := r.URL.Query().Get("format")
		// v0.25 generated deliverables: serve the stored file by
		// default; explicit format generates from artifact content.
		if format == "" && v.FileRel != "" {
			if data, err := a.deliverableFileBytes(v.FileRel); err == nil {
				media := v.MediaType
				if media == "" {
					media = "application/octet-stream"
				}
				w.Header().Set("Content-Type", media)
				w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", v.FileName))
				w.Write(data)
				return
			}
		}
		if format == "pptx" || format == "xlsx" || format == "csv" || format == "md" {
			if v.FileRel != "" && strings.HasSuffix(strings.ToLower(v.FileName), "."+format) {
				if data, err := a.deliverableFileBytes(v.FileRel); err == nil {
					w.Header().Set("Content-Type", v.MediaType)
					w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", v.FileName))
					w.Write(data)
					return
				}
			}
			data, ext, media, gerr := generateExport(inputFromArtifact(art), format)
			if gerr != nil {
				writeJSON(w, 400, map[string]any{"error": gerr.Error()})
				return
			}
			w.Header().Set("Content-Type", media)
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", sanitizeFileName(art.Title)+"."+ext))
			w.Write(data)
			return
		}
		if format == "html" || format == "print" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if format == "html" {
				w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", sanitizeFileName(art.Title)+".html"))
			}
			if art.Kind == "html" && v.FileRel == "" {
				fmt.Fprint(w, v.Content)
				return
			}
			fmt.Fprint(w, inputFromArtifact(art).htmlReport())
			return
		}
		ext := "md"
		switch art.Kind {
		case "sql":
			ext = "sql"
		case "html":
			ext = "html"
		case "diff":
			ext = "diff"
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", art.ID+"-v"+strconv.Itoa(v.Version)+"."+ext))
		fmt.Fprint(w, v.Content)
	case path == "artifacts/edit" && r.Method == "POST":
		var body struct {
			ID      string `json:"id"`
			Content string `json:"content"`
			Note    string `json:"note"`
		}
		decodeBody(r, &body)
		art := a.findArtifact(body.ID)
		if art == nil || strings.TrimSpace(body.Content) == "" {
			writeJSON(w, 400, map[string]any{"error": "找不到成果或內容空白"})
			return
		}
		note := body.Note
		if note == "" {
			note = "就地編輯"
		}
		v := a.addArtifactVersion(art, body.Content, note, "human", "")
		a.store.Save()
		writeJSON(w, 200, map[string]any{"ok": true, "version": v.Version, "message": fmt.Sprintf("已存成 v%d", v.Version)})
	case path == "artifacts/comment" && r.Method == "POST":
		var body struct {
			ID     string `json:"id"`
			Body   string `json:"body"`
			Author string `json:"author"`
		}
		decodeBody(r, &body)
		art := a.findArtifact(body.ID)
		if art == nil || strings.TrimSpace(body.Body) == "" {
			writeJSON(w, 400, map[string]any{"error": "找不到成果或留言空白"})
			return
		}
		author := body.Author
		if author == "" {
			author = "human"
		}
		art.Comments = append(art.Comments, ArtifactComment{ID: a.store.NextID("comment"), Author: author, Body: truncateRunes(body.Body, 2000), Version: art.CurrentVersion, CreatedAt: time.Now()})
		art.UpdatedAt = time.Now()
		a.store.Save()
		writeJSON(w, 200, map[string]any{"ok": true, "comments": art.Comments})
	case path == "artifacts/diff" && r.Method == "POST":
		var body struct {
			ID   string `json:"id"`
			From int    `json:"from"`
			To   int    `json:"to"`
		}
		decodeBody(r, &body)
		art := a.findArtifact(body.ID)
		if art == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這份成果"})
			return
		}
		ov, nv := art.version(body.From), art.version(body.To)
		if ov == nil || nv == nil {
			writeJSON(w, 400, map[string]any{"error": "版本不存在"})
			return
		}
		writeJSON(w, 200, map[string]any{"diff": diffLines(ov.Content, nv.Content)})
	case path == "artifacts/restore" && r.Method == "POST":
		var body struct {
			ID      string `json:"id"`
			Version int    `json:"version"`
		}
		decodeBody(r, &body)
		art := a.findArtifact(body.ID)
		if art == nil || art.version(body.Version) == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到成果或版本"})
			return
		}
		v := a.addArtifactVersion(art, art.version(body.Version).Content,
			fmt.Sprintf("回復到 v%d", body.Version), art.BotID, "")
		a.store.Save()
		writeJSON(w, 200, map[string]any{"ok": true, "version": v.Version,
			"message": fmt.Sprintf("已回復，現在是 v%d（歷史都還在）", v.Version)})
	case len(parts) == 2 && parts[0] == "eval" && r.Method == "GET":
		cases := a.evalCasesFor(parts[1])
		a.store.Save()
		writeJSON(w, 200, map[string]any{"cases": cases, "last_run": a.lastEvalRun(parts[1])})
	case path == "cost/csv" && r.Method == "GET":
		rep := a.buildCostReport(time.Now())
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=herdingcats-cost.csv")
		cw := csv.NewWriter(w)
		cw.Write([]string{"dimension", "key", "tasks", "measured_tokens", "estimate_tokens", "total_tokens", "share_pct", "usd", "usd_source"})
		write := func(dim string, rows []CostRow) {
			for _, row := range rows {
				usd := ""
				if row.USD != nil {
					usd = strconv.FormatFloat(*row.USD, 'f', 4, 64)
				}
				cw.Write([]string{dim, row.Key, strconv.Itoa(row.Tasks),
					strconv.FormatInt(row.MeasuredTokens, 10), strconv.FormatInt(row.EstimateTokens, 10),
					strconv.FormatInt(row.TotalTokens, 10), strconv.FormatFloat(row.SharePct, 'f', 1, 64), usd, row.USDSource})
			}
		}
		write("bot", rep.ByBot)
		write("model", rep.ByModel)
		write("project", rep.ByProject)
		cw.Flush()
	case path == "cost" && r.Method == "GET":
		rep := a.buildCostReport(time.Now())
		rep.WeeklyBudgetUSD = a.weeklyBudgetUSD()
		rep.LiteLLM = a.litellmUsageReport(false)
		writeJSON(w, 200, rep)
	case path == "cost/settings" && r.Method == "POST":
		var body struct {
			QuotaTokens  int64   `json:"quota_tokens"`
			CheapModel   string  `json:"cheap_model"`
			RateModel    string  `json:"rate_model"`
			RateUSD      float64 `json:"rate_usd"`
			AskDefault   string  `json:"ask_default"` // ""|chief-of-staff
			BudgetUSD    float64 `json:"weekly_budget_usd"`
			ApplyRouting bool    `json:"apply_routing"`
		}
		decodeBody(r, &body)
		settings := a.costSettings()
		if body.QuotaTokens > 0 {
			settings.WeeklyQuotaTokens = body.QuotaTokens
		}
		if body.BudgetUSD > 0 {
			settings.WeeklyBudgetUSD = body.BudgetUSD
		}
		if body.CheapModel != "" {
			settings.CheapModel = body.CheapModel
		}
		if body.RateModel != "" && body.RateUSD >= 0 {
			if settings.RatesPerMillion == nil {
				settings.RatesPerMillion = map[string]float64{}
			}
			settings.RatesPerMillion[body.RateModel] = body.RateUSD
		}
		if body.AskDefault == "chief-of-staff" || body.AskDefault == "" {
			a.store.State.AskDefault = body.AskDefault
		}
		settings.UpdatedAt = time.Now()
		msg := "成本設定已儲存"
		if body.ApplyRouting {
			changed, err := a.applySmartRouting()
			if err != nil {
				writeJSON(w, 400, map[string]any{"error": err.Error()})
				return
			}
			msg = fmt.Sprintf("已套用智慧路由：%d 位 Bot 先用便宜模型 %s", len(changed), settings.CheapModel)
		}
		a.store.Save()
		writeJSON(w, 200, map[string]any{"ok": true, "message": msg, "report": a.buildCostReport(time.Now()),
			"ask_default": a.store.State.AskDefault})
	default:
		writeJSON(w, 404, map[string]any{"error": "unknown pack endpoint"})
	}
}
