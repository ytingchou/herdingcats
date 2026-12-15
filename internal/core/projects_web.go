package core

// Web API for projects + triggers + localhost webhook.

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

func triggerView(t *Trigger) map[string]any {
	return map[string]any{
		"id": t.ID, "name": t.Name, "type": t.Type, "project_id": t.ProjectID,
		"condition": t.Condition, "include": t.Include, "exclude": t.Exclude,
		"cron": t.Cron, "timezone": t.Timezone, "bot_id": t.BotID, "group_id": t.GroupID,
		"prompt": t.Prompt, "enabled": t.Enabled, "cooldown_sec": t.CooldownSec,
		"debounce_sec": t.DebounceSec, "max_runs_per_day": t.MaxRunsPerDay,
		"next_run": t.NextRun, "last_run_at": t.LastRunAt,
		"last_result": t.LastResult, "last_error": t.LastError,
	}
}

func (ws *webServer) projectsTriggersAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	decode := func(v any) {
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
	}
	// Webhook: authenticated by per-trigger token, not the UI token.
	// (Server is loopback by default; --lan users were warned at startup.)
	if strings.HasPrefix(path, "webhook/") && r.Method == "POST" {
		id := strings.TrimPrefix(path, "webhook/")
		a.mu.Lock()
		t := a.findTrigger(id)
		a.mu.Unlock()
		if t == nil || t.Type != "webhook" {
			writeJSON(w, 404, map[string]any{"error": "找不到這個 webhook 觸發器"})
			return
		}
		got := sha256.Sum256([]byte(r.URL.Query().Get("token")))
		want, _ := hex.DecodeString(t.WebhookTokenHash)
		if subtle.ConstantTimeCompare(got[:], want) != 1 {
			writeJSON(w, 401, map[string]any{"error": "webhook token 不對"})
			return
		}
		if !t.Enabled {
			writeJSON(w, 409, map[string]any{"error": "觸發器目前停用中，先在介面啟用"})
			return
		}
		var body map[string]any
		decode(&body)
		vars := map[string]string{}
		for k, v := range body {
			if s, ok := v.(string); ok && len(k) < 40 {
				vars[k] = truncate(s, 500)
			}
		}
		run, _ := a.fireTrigger(t, "webhook 收到通知", vars, false)
		writeJSON(w, 200, map[string]any{"ok": true, "run": run})
		return
	}
	if !ws.authorized(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "需要 token，請用完整連結開啟"})
		return
	}

	switch {
	case path == "projects" && r.Method == "GET":
		a.mu.Lock()
		defer a.mu.Unlock()
		var views []map[string]any
		for _, p := range a.sortedProjects() {
			a.refreshProject(p)
			views = append(views, projectView(p, a.store.State.CurrentProjectID))
		}
		if views == nil {
			views = []map[string]any{}
		}
		cur := ""
		if p := a.currentProject(); p != nil {
			cur = p.ID
		}
		writeJSON(w, 200, map[string]any{"projects": views, "current_id": cur})
	case path == "projects" && r.Method == "POST":
		var body struct {
			Path string `json:"path"`
			Name string `json:"name"`
		}
		decode(&body)
		a.mu.Lock()
		defer a.mu.Unlock()
		p, err := a.addProject(body.Path, body.Name)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "project": projectView(p, a.store.State.CurrentProjectID),
			"message": "📁 已綁定「" + p.Name + "」，之後 Bot 自動在這裡工作"})
	case strings.HasPrefix(path, "projects/") && r.Method == "POST":
		parts := strings.Split(strings.TrimPrefix(path, "projects/"), "/")
		if len(parts) != 2 {
			writeJSON(w, 400, map[string]any{"error": "格式錯誤"})
			return
		}
		var body struct {
			Note         string `json:"note"`
			DefaultBot   string `json:"default_bot"`
			DefaultGroup string `json:"default_group"`
			DefaultModel string `json:"default_model"`
		}
		decode(&body)
		a.mu.Lock()
		defer a.mu.Unlock()
		p := a.findProject(parts[0])
		if p == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這個專案"})
			return
		}
		switch parts[1] {
		case "use":
			a.store.State.CurrentProjectID = p.ID
			p.LastUsedAt = time.Now()
		case "pin":
			p.Pinned = !p.Pinned
		case "remove":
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
		case "note":
			if strings.TrimSpace(body.Note) == "" {
				writeJSON(w, 400, map[string]any{"error": "筆記不能是空的"})
				return
			}
			p.Notes = append(p.Notes, body.Note)
		case "default":
			p.DefaultBot, p.DefaultGroup, p.DefaultModel = body.DefaultBot, body.DefaultGroup, body.DefaultModel
		default:
			writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
			return
		}
		a.store.Save()
		writeJSON(w, 200, map[string]any{"ok": true, "project": projectView(p, a.store.State.CurrentProjectID)})
	case path == "triggers" && r.Method == "GET":
		a.mu.Lock()
		defer a.mu.Unlock()
		var views []map[string]any
		for _, t := range a.store.State.Triggers {
			views = append(views, triggerView(t))
		}
		if views == nil {
			views = []map[string]any{}
		}
		runs := a.store.State.TriggerRuns
		if len(runs) > 50 {
			runs = runs[len(runs)-50:]
		}
		writeJSON(w, 200, map[string]any{"triggers": views, "runs": runs,
			"note": "觸發器在網頁介面開著（或 herdingcats watch 執行中）時運作，關閉就停止，不會偷偷常駐。"})
	case path == "triggers" && r.Method == "POST":
		var body struct {
			Name          string `json:"name"`
			Type          string `json:"type"`
			ProjectID     string `json:"project_id"`
			Condition     string `json:"condition"`
			BotID         string `json:"bot_id"`
			GroupID       string `json:"group_id"`
			Prompt        string `json:"prompt"`
			Cron          string `json:"cron"`
			CooldownSec   int    `json:"cooldown_sec"`
			MaxRunsPerDay int    `json:"max_runs_per_day"`
			Enabled       bool   `json:"enabled"`
		}
		decode(&body)
		t := &Trigger{Name: body.Name, Type: body.Type, ProjectID: body.ProjectID,
			BotID: body.BotID, GroupID: body.GroupID, Prompt: body.Prompt,
			Cron: body.Cron, CooldownSec: body.CooldownSec, MaxRunsPerDay: body.MaxRunsPerDay}
		switch body.Type {
		case "file":
			if body.Condition != "" {
				t.Include = strings.Split(body.Condition, ",")
			}
			t.Condition = body.Condition
		case "jira", "git":
			t.Condition = body.Condition
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		created, plainToken, err := a.createTrigger(t, body.Enabled)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "trigger": triggerView(created),
			"webhook_token_once": plainToken,
			"message":            "⚡ 觸發器已建立" + map[bool]string{true: "並啟用", false: "（預設停用，先試跑再啟用）"}[created.Enabled]})
	case strings.HasPrefix(path, "triggers/") && r.Method == "POST":
		parts := strings.Split(strings.TrimPrefix(path, "triggers/"), "/")
		if len(parts) != 2 {
			writeJSON(w, 400, map[string]any{"error": "格式錯誤"})
			return
		}
		a.mu.Lock()
		t := a.findTrigger(parts[0])
		if t == nil {
			a.mu.Unlock()
			writeJSON(w, 404, map[string]any{"error": "找不到這個觸發器"})
			return
		}
		switch parts[1] {
		case "enable":
			t.Enabled = true
			a.store.Save()
			a.mu.Unlock()
			writeJSON(w, 200, map[string]any{"ok": true, "trigger": triggerView(t)})
		case "disable":
			t.Enabled = false
			a.store.Save()
			a.mu.Unlock()
			writeJSON(w, 200, map[string]any{"ok": true, "trigger": triggerView(t)})
		case "remove":
			kept := a.store.State.Triggers[:0]
			for _, x := range a.store.State.Triggers {
				if x.ID != t.ID {
					kept = append(kept, x)
				}
			}
			a.store.State.Triggers = kept
			a.store.Save()
			a.mu.Unlock()
			writeJSON(w, 200, map[string]any{"ok": true})
		case "test":
			a.mu.Unlock()
			vars := map[string]string{"file": "example.go", "files": "example.go",
				"ticket": "PROJ-123", "summary": "範例票", "branch": "main", "commit": "abc1234"}
			run, err := a.fireTrigger(t, "手動試跑", vars, true)
			if err != nil {
				writeJSON(w, 400, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "run": run,
				"message": "🧪 試跑完成（沒有真的派工）：" + run.Detail})
		default:
			a.mu.Unlock()
			writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
		}
	default:
		writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
	}
}
