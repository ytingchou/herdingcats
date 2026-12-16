package core

// Setup wizard: company LiteLLM connection (URL + API key + model).
//
// Verified Pi contract (docs/integration-contracts.md, documented but
// live-unverified): Pi reads ~/.pi/agent/models.json;
// providers.<id> {name, baseUrl, apiKey (literal or "$ENV_VAR"), api:
// "openai-completions", authHeader, models:[{id,name}]}. LiteLLM exposes
// GET /v1/models with an auth header
//
// Security: the API key is written ONLY into Pi's models.json (mode 0600,
// timestamped backup). HerdingCats state stores baseUrl/model/thinking
// only. The key never appears in logs, audit, API responses (masked
// last-4), share packs, or memory.

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// LiteLLMConfig is HerdingCats' own (key-free) record of the setup.
type LiteLLMConfig struct {
	BaseURL            string    `json:"base_url"`
	Model              string    `json:"model"`
	CheapModel         string    `json:"cheap_model,omitempty"`
	Thinking           string    `json:"thinking,omitempty"` // low|medium|high
	InsecureSkipVerify bool      `json:"insecure_skip_verify,omitempty"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (c *LiteLLMConfig) Configured() bool {
	return c != nil && c.BaseURL != "" && c.Model != ""
}

// piModelsPath: <agent dir>/models.json (see piAgentDir).
func piModelsPath() string {
	return filepath.Join(piAgentDir(), "models.json")
}

// normalizeLiteLLMURL validates and normalizes a user-typed LiteLLM URL:
// adds https:// when the scheme is missing, strips trailing slashes and a
// trailing /v1 (we append /v1 ourselves). Returns the root base URL.
func normalizeLiteLLMURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("請填入公司 LiteLLM 網址（例如 https://litellm.company.com）")
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("網址看起來不完整，請確認格式，例如 https://litellm.company.com")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("網址開頭要是 http:// 或 https://")
	}
	if u.User != nil {
		return "", fmt.Errorf("網址裡不要放帳號密碼；API Key 請填在下一步的欄位")
	}
	p := strings.TrimRight(u.Path, "/")
	for strings.HasSuffix(p, "/v1") {
		p = strings.TrimSuffix(p, "/v1")
	}
	u.Path = p
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimRight(u.String(), "/"), nil
}

func maskKey(key string) string {
	if key == "" {
		return ""
	}
	if len(key) <= 4 {
		return "••••"
	}
	return "••••" + key[len(key)-4:]
}

// redactExact removes an exact secret value from a string (error paths).
func redactExact(s, secret string) string {
	if secret == "" {
		return Redact(s)
	}
	return Redact(strings.ReplaceAll(s, secret, "[REDACTED]"))
}

// --- Pi models.json read/merge ---

func readPiModels() (map[string]any, error) {
	data, err := os.ReadFile(piModelsPath())
	if os.IsNotExist(err) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("Pi 的 models.json 不是合法 JSON，請先修好它再設定：%w", err)
	}
	if m == nil {
		m = map[string]any{}
	}
	return m, nil
}

func piProvider(m map[string]any, id string) map[string]any {
	providers, _ := m["providers"].(map[string]any)
	if providers == nil {
		return nil
	}
	p, _ := providers[id].(map[string]any)
	return p
}

// existingLiteLLM reads any pre-existing providers.litellm entry so the
// wizard can prefill and keep the key when the field is left blank.
func existingLiteLLM() (cfg *LiteLLMConfig, key string, keySet bool) {
	m, err := readPiModels()
	if err != nil {
		return nil, "", false
	}
	p := piProvider(m, "litellm")
	if p == nil {
		return nil, "", false
	}
	cfg = &LiteLLMConfig{}
	if base, _ := p["baseUrl"].(string); base != "" {
		if n, err := normalizeLiteLLMURL(base); err == nil {
			cfg.BaseURL = n
		}
	}
	if models, _ := p["models"].([]any); len(models) > 0 {
		if first, _ := models[0].(map[string]any); first != nil {
			cfg.Model, _ = first["id"].(string)
		}
		if len(models) > 1 {
			if second, _ := models[1].(map[string]any); second != nil {
				cfg.CheapModel, _ = second["id"].(string)
			}
		}
	}
	if k, _ := p["apiKey"].(string); k != "" {
		keySet = true
		if strings.HasPrefix(k, "$") {
			key = os.Getenv(strings.TrimPrefix(k, "$"))
		} else {
			key = k
		}
	}
	return cfg, key, keySet
}

// effectiveLiteLLM merges HerdingCats state with any existing Pi config.
func (a *app) effectiveLiteLLM() (cfg *LiteLLMConfig, key string, keySet bool) {
	existing, key, keySet := existingLiteLLM()
	if a.store.State.LiteLLM != nil && a.store.State.LiteLLM.BaseURL != "" {
		cfg = a.store.State.LiteLLM
	} else {
		cfg = existing
	}
	if cfg == nil {
		cfg = &LiteLLMConfig{}
	}
	return cfg, key, keySet
}

func backupPiModels() {
	path := piModelsPath()
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return
	}
	bak := path + ".bak-" + time.Now().Format("20060102-150405")
	_ = os.WriteFile(bak, data, 0o600)
}

// saveLiteLLM merges providers.litellm into Pi models.json (preserving all
// other providers/fields), backs up first, writes 0600. If key is empty
// the existing key (if any) is preserved. Also records key-free config in
// HerdingCats state.
func (a *app) saveLiteLLM(cfg *LiteLLMConfig, key string) error {
	base, err := normalizeLiteLLMURL(cfg.BaseURL)
	if err != nil {
		return err
	}
	cfg.BaseURL = base
	if strings.TrimSpace(cfg.Model) == "" {
		return fmt.Errorf("請選擇一個模型")
	}
	m, err := readPiModels()
	if err != nil {
		return err
	}
	providers, _ := m["providers"].(map[string]any)
	if providers == nil {
		providers = map[string]any{}
	}
	entry, _ := providers["litellm"].(map[string]any)
	if entry == nil {
		entry = map[string]any{}
	}
	if key == "" {
		// Preserving the stored key while pointing at a different host
		// would send that key to the new host. Require a fresh key.
		if oldBase, _ := entry["baseUrl"].(string); oldBase != "" {
			if oldKey, _ := entry["apiKey"].(string); oldKey != "" &&
				!sameLiteLLMHost(oldBase, base) {
				return fmt.Errorf("網址主機已變更（%s → %s），不能沿用原本的 API Key；請填入新主機的金鑰",
					redactURLForDisplay(oldBase), redactURLForDisplay(base))
			}
		}
	}
	entry["name"] = "公司 LiteLLM"
	entry["baseUrl"] = base + "/v1"
	entry["api"] = "openai-completions"
	entry["authHeader"] = true
	if key != "" {
		entry["apiKey"] = key
	}
	models := []any{map[string]any{"id": cfg.Model, "name": cfg.Model}}
	if cfg.CheapModel != "" && cfg.CheapModel != cfg.Model {
		models = append(models, map[string]any{"id": cfg.CheapModel, "name": cfg.CheapModel})
	}
	entry["models"] = models
	providers["litellm"] = entry
	m["providers"] = providers

	backupPiModels()
	path := piModelsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	_ = os.Chmod(path, 0o600) // Windows: best-effort

	cfg.UpdatedAt = time.Now()
	a.store.State.LiteLLM = cfg
	a.store.State.AISource = "litellm"
	a.store.Audit("setup.litellm", fmt.Sprintf("url=%s model=%s cheap=%s thinking=%s insecure=%v key=%s",
		cfg.BaseURL, cfg.Model, cfg.CheapModel, cfg.Thinking, cfg.InsecureSkipVerify, maskKey(key)))
	return a.store.Save()
}

// removeLiteLLM deletes providers.litellm (with backup) and clears state.
func (a *app) removeLiteLLM() error {
	m, err := readPiModels()
	if err != nil {
		return err
	}
	if providers, _ := m["providers"].(map[string]any); providers != nil {
		if _, ok := providers["litellm"]; ok {
			backupPiModels()
			delete(providers, "litellm")
			m["providers"] = providers
			data, _ := json.MarshalIndent(m, "", "  ")
			path := piModelsPath()
			tmp := path + ".tmp"
			if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
				return err
			}
			if err := os.Rename(tmp, path); err != nil {
				return err
			}
			_ = os.Chmod(path, 0o600)
		}
	}
	a.store.State.LiteLLM = nil
	if a.store.State.AISource == "litellm" {
		a.store.State.AISource = ""
	}
	a.store.Audit("setup.litellm.remove", "")
	return a.store.Save()
}

// --- LiteLLM HTTP client (system CA + HTTPS_PROXY respected) ---

var liteLLMTimeout = 10 * time.Second

func liteLLMClient(insecure bool) *http.Client {
	tr := &http.Transport{Proxy: http.ProxyFromEnvironment}
	if insecure {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // explicit user opt-in, warned in UI
	}
	return &http.Client{Timeout: liteLLMTimeout, Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("重新導向太多次")
			}
			if !sameOrigin(via[0].URL.String(), req.URL.String()) {
				return fmt.Errorf("LiteLLM 重新導向到不同來源，已拒絕（不轉送 API Key）")
			}
			return nil
		}}
}

type LiteLLMModel struct {
	ID          string `json:"id"`
	Recommended bool   `json:"recommended,omitempty"`
}

// friendlyLiteLLMError maps failures to plain zh-TW with a next step.
func friendlyLiteLLMError(err error, status int, key string) string {
	if status == 401 || status == 403 {
		return "API Key 不正確或沒有權限（401）。請確認金鑰有沒有複製完整、是不是公司發的那把。"
	}
	if status == 404 {
		return "找不到這個網址的 LiteLLM 服務（404）。請確認網址是不是公司 IT 給的 LiteLLM 網址。"
	}
	if status >= 500 {
		return fmt.Sprintf("公司 LiteLLM 伺服器回報錯誤（%d），可能正在維護，稍後再試或問 IT。", status)
	}
	if status != 0 {
		return fmt.Sprintf("連線失敗（HTTP %d），請確認網址與金鑰，或問公司 IT。", status)
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "deadline exceeded") || strings.Contains(msg, "Timeout") || strings.Contains(msg, "timeout"):
		return "連線逾時。請確認你在公司網路或 VPN 裡面，網址也沒有打錯，再試一次。"
	case strings.Contains(msg, "certificate") || strings.Contains(msg, "x509"):
		return "公司憑證驗證失敗。可以先問 IT 要正確憑證；真的不行，再勾選進階選項「公司憑證有問題時略過驗證」（有安全風險）。"
	case strings.Contains(msg, "no such host") || strings.Contains(msg, "dial") || strings.Contains(msg, "connection refused"):
		return "連不上這個網址。請確認網址正確、你在公司網路或 VPN 裡面。"
	}
	return "連線失敗：" + redactExact(msg, key)
}

func fetchLiteLLMModels(baseURL, key string, insecure bool) ([]LiteLLMModel, error) {
	base, err := normalizeLiteLLMURL(baseURL)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), liteLLMTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", base+"/v1/models", nil)
	if err != nil {
		return nil, err
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := liteLLMClient(insecure).Do(req)
	if err != nil {
		if ne, ok := err.(net.Error); ok && ne.Timeout() {
			return nil, fmt.Errorf("%s", friendlyLiteLLMError(fmt.Errorf("timeout"), 0, key))
		}
		return nil, fmt.Errorf("%s", friendlyLiteLLMError(err, 0, key))
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%s", friendlyLiteLLMError(nil, resp.StatusCode, key))
	}
	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	var ids []string
	if err := json.Unmarshal(body, &parsed); err == nil && len(parsed.Data) > 0 {
		for _, d := range parsed.Data {
			if d.ID != "" {
				ids = append(ids, d.ID)
			}
		}
	} else {
		var arr []struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(body, &arr); err == nil {
			for _, d := range arr {
				if d.ID != "" {
					ids = append(ids, d.ID)
				}
			}
		}
	}
	sort.Strings(ids)
	models := make([]LiteLLMModel, 0, len(ids))
	for _, id := range ids {
		l := strings.ToLower(id)
		models = append(models, LiteLLMModel{ID: id,
			Recommended: strings.Contains(l, "opus") || strings.Contains(l, "sonnet")})
	}
	// recommended first, then alphabetical
	sort.SliceStable(models, func(i, j int) bool {
		return models[i].Recommended && !models[j].Recommended
	})
	return models, nil
}

// testLiteLLMMessage sends one tiny chat completion to verify the model.
func testLiteLLMMessage(baseURL, key, model string, insecure bool) (string, error) {
	base, err := normalizeLiteLLMURL(baseURL)
	if err != nil {
		return "", err
	}
	payload, _ := json.Marshal(map[string]any{
		"model":      model,
		"messages":   []map[string]string{{"role": "user", "content": "請只回覆兩個字：你好"}},
		"max_tokens": 16,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", base+"/v1/chat/completions", strings.NewReader(string(payload)))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := liteLLMClient(insecure).Do(req)
	if err != nil {
		return "", fmt.Errorf("%s", friendlyLiteLLMError(err, 0, key))
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("%s", friendlyLiteLLMError(nil, resp.StatusCode, key))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &parsed); err == nil && len(parsed.Choices) > 0 {
		return truncate(strings.TrimSpace(parsed.Choices[0].Message.Content), 200), nil
	}
	return "（模型有回應，但格式看不懂）", nil
}

// sameLiteLLMHost reports whether two URLs share scheme+host (port
// included). A stored key may only be reused for its own host: sending
// it to a different host (typo, pasted URL, attacker link) leaks it.
func sameLiteLLMHost(a, b string) bool {
	na, err1 := normalizeLiteLLMURL(a)
	nb, err2 := normalizeLiteLLMURL(b)
	if err1 != nil || err2 != nil {
		return false
	}
	ua, _ := url.Parse(na)
	ub, _ := url.Parse(nb)
	return strings.EqualFold(ua.Scheme, ub.Scheme) && strings.EqualFold(ua.Host, ub.Host)
}

// resolveSetupKey: provided > LITELLM_API_KEY env > existing stored key
// ONLY when targetURL is the same host the key was stored for. With no
// target (or a different host) the stored key is never returned.
func (a *app) resolveSetupKey(provided, targetURL string) string {
	if strings.TrimSpace(provided) != "" {
		return strings.TrimSpace(provided)
	}
	if k := os.Getenv("LITELLM_API_KEY"); k != "" {
		return k
	}
	cfg, key, _ := existingLiteLLM()
	if cfg == nil || cfg.BaseURL == "" || targetURL == "" ||
		!sameLiteLLMHost(cfg.BaseURL, targetURL) {
		return ""
	}
	return key
}

func thinkingLabel(level string) string {
	switch level {
	case "low":
		return "快速"
	case "high":
		return "深入"
	default:
		return "平衡"
	}
}

func parseThinking(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "low", "快速", "fast":
		return "low"
	case "high", "深入", "deep":
		return "high"
	default:
		return "medium"
	}
}

// --- CLI: herdingcats setup [show|remove] ---

func (a *app) cmdSetup(args []string) error {
	pos, flags := parseArgs(args)
	if _, bad := flags["api-key"]; bad {
		return fmt.Errorf("不要把 API Key 寫在指令裡（會留在 shell 歷史）。請用互動輸入，或設定環境變數 LITELLM_API_KEY")
	}
	sub := ""
	if len(pos) > 0 {
		sub = pos[0]
	}
	switch sub {
	case "transport":
		// setup transport [preset] — show detected transport or set preset.
		if len(pos) >= 2 {
			if !validACPPreset(pos[1]) {
				return fmt.Errorf("preset 必須是 pi/claude/codex/opencode")
			}
			a.store.State.ACPPreset = pos[1]
			if err := a.store.Save(); err != nil {
				return err
			}
		}
		info := a.transport()
		if a.json {
			a.printJSON(info)
			return nil
		}
		a.printf("Transport：%s（%s）preset=%s", info.Label, info.Kind, info.Preset)
		if info.Binary != "" {
			a.printf("執行檔：%s", info.Binary)
		}
		a.printf("%s", info.Reason)
		a.printf("切換 preset：herdingcats setup transport pi|claude|codex|opencode")
		return nil
	case "pi-path":
		// setup pi-path [path|clear] — explicit Pi location when PATH
		// lookup fails (npm/scoop/choco installs, GUI PATH capture).
		if len(pos) < 2 {
			st := a.piStatus(nil)
			if a.json {
				a.printJSON(map[string]any{"pi_status": st, "configured_path": st.ConfiguredPath,
					"env_path": st.EnvPath, "path": st.Path, "source": st.Source})
				return nil
			}
			if st.Installed {
				a.printf("Pi：%s（來源：%s）", st.Path, st.Source)
			} else {
				a.printf("⚠️ %s", st.Reason)
				a.printf("已查位置：%s", strings.Join(st.SearchedPaths, ", "))
			}
			if st.ConfiguredPath != "" {
				a.printf("已儲存的指定路徑：%s（清除：herdingcats setup pi-path clear）", st.ConfiguredPath)
			}
			if st.EnvPath != "" {
				a.printf("環境變數 HERDINGCATS_PI_PATH=%s（優先於儲存設定）", st.EnvPath)
			}
			a.printf("指定：herdingcats setup pi-path <pi 執行檔或所在資料夾>")
			return nil
		}
		target := strings.Join(pos[1:], " ")
		st, err := a.setPiPath(target)
		if err != nil {
			return err
		}
		if a.json {
			a.printJSON(map[string]any{"ok": true, "pi_status": st})
			return nil
		}
		if target == "clear" {
			a.printf("✅ 已清除指定 Pi 路徑，改回自動偵測（env > PATH > 常見安裝位置）。")
		} else {
			a.printf("✅ 已儲存 Pi 路徑：%s", st.Path)
		}
		if st.Demo || st.ReasonCode != "" {
			a.printf("⚠️ %s", st.Reason)
		} else {
			a.printf("Pi 已就緒，Bot 會真的執行任務。")
		}
		return nil
	case "show":
		cfg, key, keySet := a.effectiveLiteLLM()
		source := a.aiSource()
		sel := a.store.State.ExistingPi
		if a.json {
			out := map[string]any{"source": source, "configured": a.aiConfigured(), "pi_status": a.piStatus(nil),
				"litellm": map[string]any{"configured": cfg.Configured(), "base_url": cfg.BaseURL,
					"model": cfg.Model, "cheap_model": cfg.CheapModel, "thinking": cfg.Thinking,
					"insecure_skip_verify": cfg.InsecureSkipVerify,
					"key_set":              keySet, "key_masked": maskKey(key), "pi_models": piModelsPath()}}
			if sel != nil {
				out["existing_pi"] = sel
			}
			a.printJSON(out)
			return nil
		}
		switch source {
		case "existing-pi":
			a.printf("AI 連線來源：現有的 Pi 設定（不需填金鑰，Pi 設定檔不會被修改）")
			if sel != nil && sel.UsePiDefault {
				a.printf("模型：直接用 Pi 預設")
			} else if sel != nil {
				a.printf("模型：%s/%s（思考：%s）", sel.Provider, sel.Model, thinkingLabel(sel.Thinking))
				if sel.CheapModel != "" {
					a.printf("快速/便宜模型：%s/%s", sel.CheapProvider, sel.CheapModel)
				}
			}
			a.printf("切換到公司 LiteLLM：herdingcats setup（選 2）")
			return nil
		case "litellm":
			a.printf("AI 連線來源：公司 LiteLLM")
			a.printf("公司 LiteLLM：%s", cfg.BaseURL)
			a.printf("模型：%s（思考：%s）", cfg.Model, thinkingLabel(cfg.Thinking))
			if cfg.CheapModel != "" {
				a.printf("快速/便宜模型：%s", cfg.CheapModel)
			}
			a.printf("API Key：%s（只存在 %s）", maskKey(key), piModelsPath())
			if cfg.InsecureSkipVerify {
				a.printf("⚠️ 已略過憑證驗證（公司憑證問題的暫時作法）")
			}
			return nil
		}
		d := a.detectPiFiles()
		st := a.piStatus(d)
		if st.Demo || st.ReasonCode != "" {
			a.printf("⚠️ %s", st.Reason)
		}
		if d.Configured {
			a.printf("尚未選擇 AI 連線來源。這台電腦已有 Pi 設定（%s），執行 herdingcats setup 一鍵沿用。", d.summaryZh())
		} else {
			a.printf("尚未設定 AI 連線。執行 herdingcats setup，或在網頁介面點「⚙️ 設定」。")
		}
		return nil
	case "remove":
		if flags["yes"] != "true" {
			return usageErr("setup remove --yes（移除目前 AI 連線選擇；LiteLLM 模式會移除金鑰並先備份，現有 Pi 模式不動 Pi 檔案）")
		}
		if a.aiSource() == "existing-pi" {
			a.store.State.ExistingPi = nil
			a.store.State.AISource = ""
			a.store.Audit("setup.existing_pi.remove", "")
			if err := a.store.Save(); err != nil {
				return err
			}
			a.printf("✅ 已取消沿用現有 Pi 設定（Pi 設定檔完全沒動）。")
			return nil
		}
		if err := a.removeLiteLLM(); err != nil {
			return err
		}
		a.printf("✅ 已移除公司 LiteLLM 設定（models.json 已備份）。")
		return nil
	case "":
		return a.cmdSetupWizard(flags)
	}
	return usageErr("setup [--use-existing-pi] | setup show | setup pi-path [<path>|clear] | setup remove --yes")
}

func (a *app) cmdSetupWizard(flags map[string]string) error {
	// Source choice: existing Pi (recommended when detected) vs LiteLLM.
	if flags["use-existing-pi"] == "true" || flags["use-pi-default"] == "true" {
		return a.cmdUseExistingPi(flags)
	}
	if flags["url"] == "" && flags["model"] == "" {
		if d := a.detectExistingPi(flags["refresh"] == "true"); d.Configured {
			reader := bufio.NewReader(a.in)
			a.printf("🐱 這台電腦已經設定好 Pi 了（%s）", d.summaryZh())
			a.printf("  1) 使用現有的 Pi 設定（推薦，不用填金鑰，不會修改 Pi 設定）")
			a.printf("  2) 設定公司 LiteLLM（填網址 + API Key + 選模型）")
			a.printf("選 1 或 2（直接 Enter 用 1）：")
			line, _ := reader.ReadString('\n')
			if strings.TrimSpace(line) != "2" {
				return a.cmdUseExistingPiInteractive(d, reader)
			}
			// fall through to LiteLLM wizard; reuse reader via a.in replacement is
			// unnecessary since bufio may buffer — pass remaining input through.
			a.in = reader
		}
	}
	cfg, _, keySet := a.effectiveLiteLLM()
	reader := bufio.NewReader(a.in)
	ask := func(prompt, def string) string {
		if def != "" {
			a.printf("%s [%s]", prompt, def)
		} else {
			a.printf("%s", prompt)
		}
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "" {
			return def
		}
		return line
	}
	a.printf("🐱 公司 AI 連線設定（LiteLLM）")
	a.printf("網址和金鑰通常由公司 IT 提供；金鑰只存在這台電腦的 Pi 設定檔，不會上傳或分享。")
	urlIn := flags["url"]
	if urlIn == "" {
		urlIn = ask("1) 公司 LiteLLM 網址（例如 https://litellm.company.com）：", cfg.BaseURL)
	}
	base, err := normalizeLiteLLMURL(urlIn)
	if err != nil {
		return err
	}
	key := os.Getenv("LITELLM_API_KEY")
	if key == "" {
		hint := "2) API Key（貼上後按 Enter）："
		if keySet && sameLiteLLMHost(cfg.BaseURL, base) {
			hint = "2) API Key（已設定且主機相同，直接按 Enter 保留原本的）："
		} else if keySet {
			hint = "2) API Key（主機已變更，不能沿用原本的金鑰，請填新主機的金鑰）："
		}
		key = a.readSecret(reader, hint)
	}
	key = a.resolveSetupKey(key, base)
	if key == "" {
		return fmt.Errorf("需要 API Key 才能連線。請向公司 IT 索取，或設定環境變數 LITELLM_API_KEY")
	}
	insecure := flags["insecure"] == "true" || cfg.InsecureSkipVerify
	a.printf("正在測試連線…")
	models, err := fetchLiteLLMModels(base, key, insecure)
	if err != nil {
		return fmt.Errorf("%s", redactExact(err.Error(), key))
	}
	a.printf("✅ 連線成功，找到 %d 個模型。", len(models))
	model := flags["model"]
	if model == "" {
		if len(models) == 0 {
			model = ask("伺服器沒有回傳模型清單，請手動輸入模型名稱：", cfg.Model)
		} else {
			for i, m := range models {
				mark := ""
				if m.Recommended {
					mark = " ⭐推薦"
				}
				a.printf("  %d) %s%s", i+1, m.ID, mark)
			}
			choice := ask("3) 選主要模型（輸入編號，或直接打模型名稱）：", cfg.Model)
			model = choice
			var n int
			if _, serr := fmt.Sscanf(choice, "%d", &n); serr == nil && n >= 1 && n <= len(models) {
				model = models[n-1].ID
			}
		}
	}
	if strings.TrimSpace(model) == "" {
		return fmt.Errorf("請選擇一個模型")
	}
	cheap := flags["cheap-model"]
	if cheap == "" && flags["model"] == "" {
		cheap = ask("快速/便宜模型（選填，簡單任務先用它；直接 Enter 跳過）：", cfg.CheapModel)
	}
	thinking := flags["thinking"]
	if thinking == "" && flags["model"] == "" {
		thinking = ask("思考深度：快速 / 平衡 / 深入（直接 Enter 用平衡）：", thinkingLabel(cfg.Thinking))
	}
	newCfg := &LiteLLMConfig{BaseURL: base, Model: model, CheapModel: cheap,
		Thinking: parseThinking(thinking), InsecureSkipVerify: insecure}
	if flags["test-only"] == "true" {
		a.printf("（--test-only：只測試，不儲存）網址 %s、模型 %s、金鑰 %s", base, model, maskKey(key))
		return nil
	}
	if err := a.saveLiteLLM(newCfg, key); err != nil {
		return fmt.Errorf("%s", redactExact(err.Error(), key))
	}
	a.printf("✅ 設定完成！網址 %s、模型 %s、金鑰 %s", base, model, maskKey(key))
	a.printf("之後 Bot 會透過公司 LiteLLM 工作。查看：herdingcats setup show；移除：herdingcats setup remove --yes")
	return nil
}

// cmdUseExistingPi: non-interactive selection from flags.
func (a *app) cmdUseExistingPi(flags map[string]string) error {
	sel := &ExistingPiSelection{
		Provider: flags["provider"], Model: flags["model"],
		CheapProvider: flags["cheap-provider"], CheapModel: flags["cheap-model"],
		Thinking: flags["thinking"], UsePiDefault: flags["use-pi-default"] == "true",
	}
	if err := a.useExistingPi(sel); err != nil {
		return err
	}
	if a.json {
		a.printJSON(map[string]any{"ok": true, "source": "existing-pi", "selection": sel})
		return nil
	}
	if sel.UsePiDefault {
		a.printf("✅ 已沿用現有的 Pi 設定（直接用 Pi 預設模型）。Pi 設定檔沒有被修改。")
	} else {
		a.printf("✅ 已沿用現有的 Pi 設定：%s/%s（思考：%s）。Pi 設定檔沒有被修改。", sel.Provider, sel.Model, thinkingLabel(sel.Thinking))
	}
	a.printf("查看：herdingcats setup show；換模型：herdingcats pi models")
	return nil
}

// cmdUseExistingPiInteractive: pick from detected models (grouped).
func (a *app) cmdUseExistingPiInteractive(d *PiDetection, reader *bufio.Reader) error {
	ask := func(prompt, def string) string {
		if def != "" {
			a.printf("%s [%s]", prompt, def)
		} else {
			a.printf("%s", prompt)
		}
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "" {
			return def
		}
		return line
	}
	a.printf("使用現有的 Pi 設定（不會修改 Pi 設定檔，也不用填金鑰）")
	defChoice := "0"
	if d.DefaultModel != "" {
		a.printf("  0) 直接用 Pi 預設（%s/%s）", d.DefaultProvider, d.DefaultModel)
	} else {
		a.printf("  0) 直接用 Pi 預設")
	}
	provider := ""
	for i, m := range d.Models {
		if m.Provider != provider {
			provider = m.Provider
			a.printf(" [%s]", provider)
		}
		mark := ""
		if m.Default {
			mark = " ⭐ Pi 預設"
			defChoice = fmt.Sprintf("%d", i+1)
		}
		a.printf("  %d) %s/%s%s", i+1, m.Provider, m.ID, mark)
	}
	choice := ask("選模型編號（0 = Pi 預設，或打 provider/模型）：", defChoice)
	sel := &ExistingPiSelection{}
	if choice == "0" {
		sel.UsePiDefault = true
	} else {
		var n int
		if _, err := fmt.Sscanf(choice, "%d", &n); err == nil && n >= 1 && n <= len(d.Models) {
			sel.Provider, sel.Model = d.Models[n-1].Provider, d.Models[n-1].ID
		} else {
			sel.Model = choice // provider/id parsed in useExistingPi
		}
		cheap := ask("快速/便宜模型（選填，編號或 provider/模型；Enter 跳過）：", "")
		if cheap != "" {
			var cn int
			if _, err := fmt.Sscanf(cheap, "%d", &cn); err == nil && cn >= 1 && cn <= len(d.Models) {
				sel.CheapProvider, sel.CheapModel = d.Models[cn-1].Provider, d.Models[cn-1].ID
			} else {
				sel.CheapModel = cheap
			}
		}
		sel.Thinking = ask("思考深度：快速 / 平衡 / 深入（Enter 用平衡）：", thinkingLabel(d.DefaultThinking))
	}
	if err := a.useExistingPi(sel); err != nil {
		return err
	}
	if sel.UsePiDefault {
		a.printf("✅ 完成！Bot 會直接用你 Pi 的預設模型。")
	} else {
		a.printf("✅ 完成！Bot 會用 %s/%s。", sel.Provider, sel.Model)
	}
	return nil
}

// readSecret reads a line with terminal echo disabled when possible
// (Unix stty; Windows best-effort with a warning).
func (a *app) readSecret(reader *bufio.Reader, prompt string) string {
	a.printf("%s", prompt)
	restore := func() {}
	if a.isTTY() {
		if runtime.GOOS == "windows" {
			a.printf("（提醒：這個終端機無法隱藏輸入，請確認旁邊沒人看螢幕）")
		} else if err := exec.Command("stty", "-echo").Run(); err == nil {
			restore = func() { exec.Command("stty", "echo").Run(); fmt.Fprintln(a.out) }
		}
	}
	line, _ := reader.ReadString('\n')
	restore()
	return strings.TrimSpace(line)
}

// piProviderModel resolves Pi --provider/--model args for the active
// AI source. existing-pi: selected provider/model, or NO flags when the
// user chose Pi defaults (inherit). litellm: provider=litellm + selected
// model. Bot-specific non-inherit models pass through as --model only
// (unless given as provider/id). Thinking suffix appended when selected.
func (a *app) piProviderModel(model string) (provider, piModel string) {
	source, selProvider, selModel, cheapProvider, cheapModel, thinking, useDefault := a.effectiveSelection()
	if source == "" {
		return "", model
	}
	appendThinking := func(m string) string {
		if thinking != "" && m != "" && !strings.Contains(m, ":") {
			return m + ":" + thinking
		}
		return m
	}
	// provider/id form (cheap-first routing encodes existing-pi this way)
	if strings.Contains(model, "/") && source == "existing-pi" {
		parts := strings.SplitN(model, "/", 2)
		return parts[0], appendThinking(parts[1])
	}
	if model == "" || model == "inherit" || model == selModel || model == cheapModel {
		if useDefault || selModel == "" {
			return "", "" // inherit Pi defaults: no flags
		}
		p := selProvider
		m := selModel
		if model == cheapModel && cheapModel != "" && model != selModel {
			p, m = cheapProvider, cheapModel
			if p == "" {
				p = selProvider
			}
		}
		return p, appendThinking(m)
	}
	// Bot-specific model: let Pi resolve it against existing providers.
	return "", model
}
