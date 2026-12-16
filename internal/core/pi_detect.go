package core

// Existing Pi provider detection: reuse a Pi Coding Agent that is already
// configured on this machine instead of asking for LiteLLM URL/key again.
//
// Verified contracts (docs/integration-contracts.md, documented but
// live-unverified): `pi --list-models [search]` lists provider/model/
// context/reasoning/images then exits; `--provider` requires `--model`;
// `--model provider/id[:thinking]`; agent dir = $PI_CODING_AGENT_DIR or
// ~/.pi/agent; settings.json defaultProvider/defaultModel/
// defaultThinkingLevel; models.json providers with model id/name;
// auth.json may hold credentials.
//
// Safety: detection NEVER returns credential values. models.json is read
// for provider/model names and baseUrl host only; auth.json only provider
// names (keys of the top-level object); env only variable names. Choosing
// "use existing Pi" writes ONLY HerdingCats state — Pi files untouched.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ExistingPiSelection is HerdingCats' record of "use my existing Pi".
// No credentials, ever.
type ExistingPiSelection struct {
	Provider      string    `json:"provider,omitempty"`
	Model         string    `json:"model,omitempty"`
	CheapProvider string    `json:"cheap_provider,omitempty"`
	CheapModel    string    `json:"cheap_model,omitempty"`
	Thinking      string    `json:"thinking,omitempty"` // low|medium|high
	UsePiDefault  bool      `json:"use_pi_default,omitempty"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (s *ExistingPiSelection) Configured() bool {
	return s != nil && (s.UsePiDefault || s.Model != "")
}

type PiModelInfo struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
	Name     string `json:"name,omitempty"`
	Context  string `json:"context,omitempty"`
	Images   string `json:"images,omitempty"` // yes|no|"" unknown (list-models images column)
	Source   string `json:"source,omitempty"` // list-models|models.json
	Default  bool   `json:"default,omitempty"`
}

type PiProviderInfo struct {
	ID       string   `json:"id"`
	Name     string   `json:"name,omitempty"`
	Host     string   `json:"host,omitempty"` // baseUrl host only, never full URL with path/query
	Models   []string `json:"models,omitempty"`
	HasKey   bool     `json:"has_key,omitempty"` // presence only
	FromAuth bool     `json:"from_auth,omitempty"`
}

// PiDetection is a credential-free snapshot of the local Pi setup.
// It is cached in HerdingCats state (models + timestamp).
type PiDetection struct {
	Installed       bool             `json:"installed"`
	Path            string           `json:"path,omitempty"`
	Version         string           `json:"version,omitempty"`
	AgentDir        string           `json:"agent_dir,omitempty"`
	DefaultProvider string           `json:"default_provider,omitempty"`
	DefaultModel    string           `json:"default_model,omitempty"`
	DefaultThinking string           `json:"default_thinking,omitempty"`
	Providers       []PiProviderInfo `json:"providers,omitempty"`
	Models          []PiModelInfo    `json:"models,omitempty"`
	AuthProviders   []string         `json:"auth_providers,omitempty"` // names only
	EnvKeys         []string         `json:"env_keys,omitempty"`       // variable names only
	Configured      bool             `json:"configured"`               // existing config worth reusing
	ParsePartial    bool             `json:"parse_partial,omitempty"`  // --list-models output not fully understood
	ListModelsError string           `json:"list_models_error,omitempty"`
	DetectedAt      time.Time        `json:"detected_at,omitempty"`
	FromCache       bool             `json:"from_cache,omitempty"`
	Source          string           `json:"source,omitempty"` // env|config|path|common
	SearchedPaths   []string         `json:"searched_paths,omitempty"`
	ConfiguredPath  string           `json:"configured_path,omitempty"`
	EnvPath         string           `json:"env_path,omitempty"`
	Detail          string           `json:"detail,omitempty"`
}

// piAgentDir: $PI_CODING_AGENT_DIR, else HERDINGCATS_PI_HOME/agent
// (test/portable override), else ~/.pi/agent.
func piAgentDir() string {
	if d := os.Getenv("PI_CODING_AGENT_DIR"); d != "" {
		return d
	}
	if h := os.Getenv("HERDINGCATS_PI_HOME"); h != "" {
		return filepath.Join(h, "agent")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".pi", "agent")
}

var knownProviderEnvKeys = []string{
	"ANTHROPIC_API_KEY", "OPENAI_API_KEY", "GEMINI_API_KEY", "GOOGLE_API_KEY",
	"OPENROUTER_API_KEY", "GROQ_API_KEY", "XAI_API_KEY", "DEEPSEEK_API_KEY",
	"MISTRAL_API_KEY", "LITELLM_API_KEY", "AZURE_OPENAI_API_KEY",
	"AWS_ACCESS_KEY_ID", "COPILOT_GITHUB_TOKEN", "GITHUB_TOKEN",
}

// detectPiFiles reads settings/models/auth file metadata (no secrets).
func detectPiFiles() *PiDetection { return detectPiFilesConfigured(configuredPiPathGlobal()) }

// detectPiFiles is detectPiFiles honoring this app's saved pi path.
func (a *app) detectPiFiles() *PiDetection {
	return detectPiFilesConfigured(a.configuredPiPath())
}

func detectPiFilesConfigured(configured string) *PiDetection {
	d := &PiDetection{AgentDir: piAgentDir(), DetectedAt: time.Now()}
	cap := PiCapabilityConfigured(configured)
	d.Installed, d.Path, d.Version = cap.Installed, cap.Path, truncate(cap.Version, 80)
	d.Source, d.SearchedPaths = cap.Source, cap.SearchedPaths
	d.ConfiguredPath, d.EnvPath, d.Detail = cap.ConfiguredPath, cap.EnvPath, cap.Detail

	// settings.json: only the three non-secret default fields.
	if data, err := os.ReadFile(filepath.Join(d.AgentDir, "settings.json")); err == nil {
		var s struct {
			DefaultProvider      string `json:"defaultProvider"`
			DefaultModel         string `json:"defaultModel"`
			DefaultThinkingLevel string `json:"defaultThinkingLevel"`
		}
		if json.Unmarshal(data, &s) == nil {
			d.DefaultProvider, d.DefaultModel, d.DefaultThinking =
				s.DefaultProvider, s.DefaultModel, s.DefaultThinkingLevel
		}
	}

	// models.json: provider/model names + baseUrl host + key presence.
	if m, err := readPiModels(); err == nil {
		if providers, _ := m["providers"].(map[string]any); providers != nil {
			ids := make([]string, 0, len(providers))
			for id := range providers {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			for _, id := range ids {
				p, _ := providers[id].(map[string]any)
				if p == nil {
					continue
				}
				info := PiProviderInfo{ID: id}
				info.Name, _ = p["name"].(string)
				if base, _ := p["baseUrl"].(string); base != "" {
					if u, uerr := url.Parse(base); uerr == nil {
						info.Host = u.Host
					}
				}
				if k, _ := p["apiKey"].(string); k != "" {
					info.HasKey = true // presence only; value never stored
				}
				if models, _ := p["models"].([]any); models != nil {
					for _, raw := range models {
						mm, _ := raw.(map[string]any)
						if mm == nil {
							continue
						}
						mid, _ := mm["id"].(string)
						if mid == "" {
							continue
						}
						name, _ := mm["name"].(string)
						info.Models = append(info.Models, mid)
						d.Models = append(d.Models, PiModelInfo{
							Provider: id, ID: mid, Name: name, Source: "models.json"})
					}
				}
				d.Providers = append(d.Providers, info)
			}
		}
	}

	// auth.json: provider names only. Values are never unmarshalled into
	// anything we keep or print — only top-level keys are read.
	if data, err := os.ReadFile(filepath.Join(d.AgentDir, "auth.json")); err == nil {
		var raw map[string]json.RawMessage
		if json.Unmarshal(data, &raw) == nil {
			for name := range raw {
				d.AuthProviders = append(d.AuthProviders, name)
			}
			sort.Strings(d.AuthProviders)
		}
	}

	for _, k := range knownProviderEnvKeys {
		if os.Getenv(k) != "" {
			d.EnvKeys = append(d.EnvKeys, k) // name only
		}
	}

	d.Configured = d.Installed && (d.DefaultProvider != "" || d.DefaultModel != "" ||
		len(d.Models) > 0 || len(d.AuthProviders) > 0 || len(d.EnvKeys) > 0)
	d.markDefault()
	return d
}

func (d *PiDetection) markDefault() {
	for i := range d.Models {
		d.Models[i].Default = d.DefaultModel != "" &&
			d.Models[i].ID == d.DefaultModel &&
			(d.DefaultProvider == "" || d.Models[i].Provider == d.DefaultProvider)
	}
}

var ansiRE = regexp.MustCompile("\x1b\\[[0-9;]*m")

// parseListModels defensively parses `pi --list-models` table-ish output.
// Unknown format -> zero models + partial=true so callers fall back to
// models.json and say so. Never invents models.
func parseListModels(out string) (models []PiModelInfo, partial bool) {
	seen := map[string]bool{}
	nonEmpty := 0
	imageCol := -1 // field index of the images column, from the header row
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(ansiRE.ReplaceAllString(line, ""))
		line = strings.Trim(line, "│|")
		if line == "" {
			continue
		}
		nonEmpty++
		fields := strings.Fields(strings.ReplaceAll(line, "|", " "))
		if len(fields) == 0 {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "provider") || strings.HasPrefix(lower, "model") {
			for i, f := range fields {
				if strings.EqualFold(f, "images") || strings.EqualFold(f, "image") || strings.EqualFold(f, "vision") {
					imageCol = i
				}
			}
		}
		if strings.HasPrefix(lower, "provider") || strings.HasPrefix(lower, "model") ||
			strings.HasPrefix(line, "---") || strings.HasPrefix(line, "===") ||
			strings.Contains(lower, "available models") || strings.Contains(lower, "no models") {
			continue
		}
		var provider, id string
		var rest []string
		if strings.Contains(fields[0], "/") {
			parts := strings.SplitN(fields[0], "/", 2)
			provider, id, rest = parts[0], parts[1], fields[1:]
		} else if len(fields) >= 2 {
			provider, id, rest = fields[0], fields[1], fields[2:]
		} else {
			continue
		}
		// Reject obvious non-rows: header words, pure numbers, and
		// tokens outside the provider/model charset.
		if provider == "" || id == "" || isAllDigits(id) ||
			!validPiID(provider) || !validPiID(id) ||
			strings.EqualFold(provider, "provider") || strings.EqualFold(id, "model") {
			continue
		}
		// Two bare words are ambiguous ("more junk"): accept only when
		// the provider is a known one, or a context-like column follows.
		if !strings.Contains(fields[0], "/") && !knownPiProviders[strings.ToLower(provider)] {
			if len(rest) == 0 || !contextLike(rest[0]) {
				continue
			}
		}
		key := provider + "/" + id
		if seen[key] {
			continue
		}
		seen[key] = true
		ctx := ""
		if len(rest) > 0 {
			ctx = rest[0]
		}
		// Images column: header position when known, else the documented
		// provider/model/context/reasoning/images order (rest[2]).
		// Unrecognized tokens stay "" (unknown) — never guessed.
		images := ""
		restBase := len(fields) - len(rest)
		col := imageCol
		if strings.Contains(fields[0], "/") && col > 0 {
			col-- // provider/id combined into one field shifts columns
		}
		switch {
		case col >= restBase && col-restBase < len(rest):
			images = parseImagesToken(rest[col-restBase])
		case imageCol < 0 && len(rest) >= 3:
			images = parseImagesToken(rest[2])
		}
		models = append(models, PiModelInfo{Provider: provider, ID: id,
			Context: ctx, Images: images, Source: "list-models"})
	}
	if nonEmpty > 0 && len(models) == 0 {
		partial = true
	}
	sort.Slice(models, func(i, j int) bool {
		if models[i].Provider != models[j].Provider {
			return models[i].Provider < models[j].Provider
		}
		return models[i].ID < models[j].ID
	})
	return models, partial
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

var piListModelsTimeout = 10 * time.Second

// detectExistingPi: file detection + `pi --list-models` (cached in state;
// refresh forces a re-run). Safe outputs only. Lock split: cache read/
// write take a.mu briefly; the subprocess (up to piListModelsTimeout)
// runs unlocked so it never blocks web requests or job goroutines.
// Callers must not hold a.mu across the call if they want that benefit
// (web setup/welcome pre-detect before locking).
func (a *app) detectExistingPi(refresh bool) *PiDetection {
	d := a.detectPiFiles()
	if !d.Installed {
		return d
	}
	a.mu.Lock()
	var cached *PiDetection
	if a.store.State.PiDetection != nil {
		cached = deepCopy(a.store.State.PiDetection)
	}
	a.mu.Unlock()
	if !refresh && cached != nil && len(cached.Models) > 0 {
		// Refresh cheap file facts, reuse cached model list.
		d.Models = mergePiModels(cached.Models, d.Models)
		d.ParsePartial = cached.ParsePartial
		d.ListModelsError = cached.ListModelsError
		d.DetectedAt = cached.DetectedAt
		d.FromCache = true
		d.markDefault()
		d.Configured = d.Configured || len(d.Models) > 0
		return d
	}
	ctx, cancel := context.WithTimeout(context.Background(), piListModelsTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, d.Path, "--list-models").CombinedOutput()
	if err != nil && len(out) == 0 {
		d.ListModelsError = "pi --list-models 執行失敗（" + truncate(Redact(strings.TrimSpace(err.Error())), 200) + "），先用 models.json 的清單"
	} else {
		models, partial := parseListModels(string(out))
		d.ParsePartial = partial
		if len(models) > 0 {
			d.Models = mergePiModels(models, d.Models)
		} else if partial {
			d.ListModelsError = "pi --list-models 輸出格式看不懂，先用 models.json 的清單（partial）"
		}
	}
	d.markDefault()
	d.Configured = d.Configured || len(d.Models) > 0
	d.DetectedAt = time.Now()
	// Cache credential-free snapshot.
	cache := *d
	cache.FromCache = false
	a.mu.Lock()
	a.store.State.PiDetection = &cache
	_ = a.store.Save()
	a.mu.Unlock()
	return d
}

func mergePiModels(primary, extra []PiModelInfo) []PiModelInfo {
	seen := map[string]bool{}
	var out []PiModelInfo
	for _, m := range append(append([]PiModelInfo{}, primary...), extra...) {
		k := m.Provider + "/" + m.ID
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Provider != out[j].Provider {
			return out[i].Provider < out[j].Provider
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// aiSource: "existing-pi" | "litellm" | "" (not configured yet).
func (a *app) aiSource() string {
	if a.store.State.AISource != "" {
		return a.store.State.AISource
	}
	if cfg, _, _ := a.effectiveLiteLLM(); cfg.Configured() {
		return "litellm"
	}
	if a.store.State.ExistingPi.Configured() {
		return "existing-pi"
	}
	return ""
}

func (a *app) aiConfigured() bool {
	switch a.aiSource() {
	case "litellm":
		cfg, _, _ := a.effectiveLiteLLM()
		return cfg.Configured()
	case "existing-pi":
		return a.store.State.ExistingPi.Configured()
	}
	return false
}

// useExistingPi saves the selection in HerdingCats state ONLY.
// Pi files are never modified in this mode.
func (a *app) useExistingPi(sel *ExistingPiSelection) error {
	// Accept model as provider/id.
	if sel.Provider == "" && strings.Contains(sel.Model, "/") {
		parts := strings.SplitN(sel.Model, "/", 2)
		sel.Provider, sel.Model = parts[0], parts[1]
	}
	if sel.CheapProvider == "" && strings.Contains(sel.CheapModel, "/") {
		parts := strings.SplitN(sel.CheapModel, "/", 2)
		sel.CheapProvider, sel.CheapModel = parts[0], parts[1]
	}
	if !sel.UsePiDefault {
		if sel.Model == "" {
			// Default to Pi's own defaults when known.
			d := a.detectPiFiles()
			sel.Provider, sel.Model = d.DefaultProvider, d.DefaultModel
			if sel.Thinking == "" {
				sel.Thinking = d.DefaultThinking
			}
		}
		if sel.Model == "" {
			return fmt.Errorf("請選擇一個模型，或選「直接用 Pi 預設」")
		}
		if sel.Provider == "" {
			return fmt.Errorf("模型需要搭配 provider（Pi 的 --provider 需要 --model）。請從清單選，或用 provider/模型 格式")
		}
	}
	sel.Thinking = parseThinking(sel.Thinking)
	sel.UpdatedAt = time.Now()
	a.store.State.ExistingPi = sel
	a.store.State.AISource = "existing-pi"
	a.store.Audit("setup.existing_pi", fmt.Sprintf("provider=%s model=%s cheap=%s/%s thinking=%s use_default=%v",
		sel.Provider, sel.Model, sel.CheapProvider, sel.CheapModel, sel.Thinking, sel.UsePiDefault))
	return a.store.Save()
}

// effectiveSelection for runtime + cheap-first routing.
// Returns provider/model for main and cheap (cheap may be empty).
func (a *app) effectiveSelection() (source, provider, model, cheapProvider, cheapModel, thinking string, useDefault bool) {
	source = a.aiSource()
	switch source {
	case "existing-pi":
		s := a.store.State.ExistingPi
		if s == nil {
			return source, "", "", "", "", "", true
		}
		return source, s.Provider, s.Model, s.CheapProvider, s.CheapModel, s.Thinking, s.UsePiDefault
	case "litellm":
		cfg, _, _ := a.effectiveLiteLLM()
		return source, "litellm", cfg.Model, "litellm", cfg.CheapModel, cfg.Thinking, false
	}
	return source, "", "", "", "", "", false
}

func (d *PiDetection) summaryZh() string {
	if !d.Installed {
		return "未偵測到 Pi"
	}
	if !d.Configured {
		return "有 Pi，但還沒設定 provider/model"
	}
	parts := []string{}
	if d.DefaultProvider != "" || d.DefaultModel != "" {
		parts = append(parts, "預設 "+strings.Trim(d.DefaultProvider+"/"+d.DefaultModel, "/"))
	}
	if len(d.Models) > 0 {
		parts = append(parts, fmt.Sprintf("%d 個模型", len(d.Models)))
	}
	if len(d.AuthProviders) > 0 {
		parts = append(parts, "已登入 "+strings.Join(d.AuthProviders, "、"))
	}
	if len(parts) == 0 {
		parts = append(parts, "已設定")
	}
	return strings.Join(parts, "，")
}

func (d *PiDetection) ModelsOrNil() []PiModelInfo {
	if d == nil {
		return nil
	}
	return d.Models
}

var piIDRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func validPiID(s string) bool { return piIDRE.MatchString(s) }

var knownPiProviders = map[string]bool{
	"anthropic": true, "openai": true, "google": true, "gemini": true,
	"openrouter": true, "groq": true, "xai": true, "deepseek": true,
	"mistral": true, "litellm": true, "azure": true, "bedrock": true,
	"ollama": true, "lmstudio": true, "github-copilot": true, "copilot": true,
	"huggingface": true, "together": true, "fireworks": true, "cerebras": true,
}

func contextLike(s string) bool {
	l := strings.ToLower(s)
	if l == "yes" || l == "no" || l == "true" || l == "false" || l == "-" {
		return true
	}
	// 200k, 1m, 128000, 200,000
	l = strings.ReplaceAll(l, ",", "")
	l = strings.TrimSuffix(strings.TrimSuffix(l, "k"), "m")
	return isAllDigits(l)
}

// parseImagesToken maps one list-models images cell to yes/no/"".
// Anything unrecognized is unknown, not a guess.
func parseImagesToken(tok string) string {
	switch strings.ToLower(strings.TrimSpace(tok)) {
	case "yes", "true", "y", "✓", "✔", "image", "images", "vision", "支援":
		return "yes"
	case "no", "false", "n", "✗", "✘", "x", "-", "不支援":
		return "no"
	}
	return ""
}
