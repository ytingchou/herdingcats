package core

// Pi binary discovery beyond PATH (v0.18).
//
// Why: on Windows especially, Pi installed via npm/scoop/choco often is
// NOT on the PATH of a double-clicked GUI process (PATH was captured at
// logon, npm global dir missing, etc.), so HerdingCats silently fell
// back to the labeled DEMO runtime and Bots "only replied with the task
// content and stopped". Resolution order is now:
//   1. HERDINGCATS_PI_PATH env (file or directory)
//   2. saved config: state.PiPath (`setup pi-path <path>`, web setup API)
//   3. PATH lookup
//   4. common install locations per OS (npm global, scoop, choco,
//      Program Files, ~/.local/bin, nvm, volta, bun, pnpm, brew, ...)
// An explicit env/config path that is invalid is reported precisely
// (pi_path_invalid) instead of silently falling back: the user pointed
// us somewhere specific, so fixing that pointer is the honest fix.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// PiResolution is the outcome of looking for the pi binary.
type PiResolution struct {
	Installed      bool     `json:"installed"`
	Path           string   `json:"path,omitempty"`            // resolved executable
	Source         string   `json:"source,omitempty"`          // env|config|path|common
	EnvPath        string   `json:"env_path,omitempty"`        // HERDINGCATS_PI_PATH raw value
	ConfiguredPath string   `json:"configured_path,omitempty"` // state.PiPath raw value
	SearchedPaths  []string `json:"searched_paths,omitempty"`  // every candidate checked, in order
	Detail         string   `json:"detail,omitempty"`          // precise zh-TW explanation
}

// PiStatus is the degraded/ready verdict the UI banner consumes. Demo is
// true whenever a task would NOT run on real Pi right now, and ReasonCode
// says exactly why (never a vague "DEMO mode").
type PiStatus struct {
	Installed      bool     `json:"installed"`
	Path           string   `json:"path,omitempty"`
	Source         string   `json:"source,omitempty"` // env|config|path|common
	EnvPath        string   `json:"env_path,omitempty"`
	ConfiguredPath string   `json:"configured_path,omitempty"`
	SearchedPaths  []string `json:"searched_paths,omitempty"`
	AIConfigured   bool     `json:"ai_configured"`
	AISource       string   `json:"ai_source,omitempty"`
	Demo           bool     `json:"demo"`
	ReasonCode     string   `json:"reason_code,omitempty"` // pi_not_found|pi_path_invalid|pi_auth_or_model_missing|pi_rpc_failed|demo_forced
	Reason         string   `json:"reason,omitempty"`      // zh-TW, banner-ready
	Detail         string   `json:"detail,omitempty"`      // underlying error / extra facts
	FixAction      string   `json:"fix_action,omitempty"`  // set_pi_path|open_setup|check_pi_auth|retry|unset_demo_env
	FixLabel       string   `json:"fix_label,omitempty"`   // zh-TW button label
	RPCError       string   `json:"rpc_error,omitempty"`   // last Pi RPC failure, if any
	RPCErrorAt     string   `json:"rpc_error_at,omitempty"`
}

// configuredPiPathAtomic mirrors state.PiPath process-wide so the many
// existing PiCapability()/detectPiFiles() call sites (no app handle)
// still respect the saved setting. Synced by Main, refreshExternal and
// every (a).configuredPiPath() read.
var configuredPiPathAtomic atomic.Value // string

// lastPiRPCErrorAtomic mirrors state.LastPiRPCError for lock-free reads
// on health/home poll paths.
var lastPiRPCErrorAtomic atomic.Value   // string
var lastPiRPCErrorAtAtomic atomic.Value // time.Time

func setLastPiRPCError(msg string, at time.Time) {
	lastPiRPCErrorAtomic.Store(msg)
	lastPiRPCErrorAtAtomic.Store(at)
}
func lastPiRPCError() (string, time.Time) {
	msg, _ := lastPiRPCErrorAtomic.Load().(string)
	at, _ := lastPiRPCErrorAtAtomic.Load().(time.Time)
	return msg, at
}

func setConfiguredPiPath(p string) { configuredPiPathAtomic.Store(strings.TrimSpace(p)) }

func configuredPiPathGlobal() string {
	if v := configuredPiPathAtomic.Load(); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// configuredPiPath reads state.PiPath and syncs the process-wide mirror.
func (a *app) configuredPiPath() string {
	p := ""
	if a != nil && a.store != nil && a.store.State != nil {
		p = strings.TrimSpace(a.store.State.PiPath)
	}
	setConfiguredPiPath(p)
	return p
}

// piCapability is PiCapability honoring this app's saved pi path.
func (a *app) piCapability() Capability { return PiCapabilityConfigured(a.configuredPiPath()) }

// resolvePiBinary resolves with the real environment/OS.
func resolvePiBinary(configured string) PiResolution {
	home, _ := os.UserHomeDir()
	return resolvePiBinaryIn(configured, runtime.GOOS, os.Getenv, home, exec.LookPath)
}

// resolvePiBinaryIn is the testable core (fake GOOS/env/home/PATH).
func resolvePiBinaryIn(configured, goos string, getenv func(string) string, home string, lookPath func(string) (string, error)) PiResolution {
	res := PiResolution{ConfiguredPath: strings.TrimSpace(configured), EnvPath: strings.TrimSpace(getenv("HERDINGCATS_PI_PATH"))}
	explicit, source := res.EnvPath, "env"
	if explicit == "" {
		explicit, source = res.ConfiguredPath, "config"
	}
	if explicit != "" {
		p, detail := validatePiPath(explicit, goos, getenv, home)
		res.SearchedPaths = []string{expandPiPath(explicit, goos, getenv, home)}
		if p == "" {
			res.Source = source
			res.Detail = detail
			return res
		}
		res.Installed, res.Path, res.Source = true, p, source
		res.SearchedPaths = []string{p}
		return res
	}
	if lookPath != nil {
		if p, err := lookPath("pi"); err == nil && p != "" {
			// On Windows LookPath may return a relative .cmd shim path;
			// keep it verbatim — exec resolves it the same way.
			res.Installed, res.Path, res.Source = true, p, "path"
			res.SearchedPaths = []string{"PATH: pi"}
			return res
		}
	}
	res.SearchedPaths = append(res.SearchedPaths, "PATH: pi")
	for _, cand := range piCandidatePaths(goos, getenv, home) {
		res.SearchedPaths = append(res.SearchedPaths, cand)
		if isExecutableFile(cand, goos) {
			res.Installed, res.Path, res.Source = true, cand, "common"
			res.Detail = "Pi 不在 PATH，已在常見安裝位置找到：" + cand
			return res
		}
	}
	res.Detail = fmt.Sprintf("找不到 Pi：已查 PATH 與 %d 個常見安裝位置（searched_paths）", len(res.SearchedPaths)-1)
	return res
}

var winEnvRe = regexp.MustCompile(`%([A-Za-z_][A-Za-z0-9_]*)%`)

// expandPiPath expands ~, %VAR% (Windows style) and $VAR, strips quotes.
func expandPiPath(raw, goos string, getenv func(string) string, home string) string {
	s := strings.Trim(strings.TrimSpace(raw), `"'`)
	s = winEnvRe.ReplaceAllStringFunc(s, func(m string) string {
		name := winEnvRe.FindStringSubmatch(m)[1]
		if v := getenv(name); v != "" {
			return v
		}
		return m
	})
	s = os.Expand(s, getenv)
	if s == "~" {
		return home
	}
	if strings.HasPrefix(s, "~/") || strings.HasPrefix(s, `~\`) {
		return filepath.Join(home, s[2:])
	}
	return s
}

// validatePiPath checks an explicit env/config value (file or directory).
// Returns ("", precise zh-TW detail) when unusable.
func validatePiPath(raw, goos string, getenv func(string) string, home string) (string, string) {
	p := expandPiPath(raw, goos, getenv, home)
	if p == "" {
		return "", "Pi 路徑是空的"
	}
	st, err := os.Stat(p)
	if err != nil {
		return "", fmt.Sprintf("指定的 Pi 路徑不存在：%s（請確認路徑，或執行 herdingcats setup pi-path clear 改回自動偵測）", p)
	}
	if st.IsDir() {
		for _, name := range piBinaryNames(goos) {
			cand := filepath.Join(p, name)
			if isExecutableFile(cand, goos) {
				return cand, ""
			}
		}
		return "", fmt.Sprintf("指定的 Pi 資料夾裡找不到 pi 執行檔：%s（裡面要有 %s）", p, strings.Join(piBinaryNames(goos), " / "))
	}
	if !isExecutableFile(p, goos) {
		if goos == "windows" {
			// Extension-less path: try the usual Windows extensions.
			for _, ext := range []string{".exe", ".cmd", ".bat", ".com"} {
				if isExecutableFile(p+ext, goos) {
					return p + ext, ""
				}
			}
		}
		return "", fmt.Sprintf("指定的 Pi 路徑不是可執行檔：%s", p)
	}
	return p, ""
}

func piBinaryNames(goos string) []string {
	if goos == "windows" {
		return []string{"pi.exe", "pi.cmd", "pi.bat", "pi.com", "pi"}
	}
	return []string{"pi"}
}

func isExecutableFile(p, goos string) bool {
	st, err := os.Stat(p)
	if err != nil || st.IsDir() {
		return false
	}
	if goos == "windows" {
		ext := strings.ToLower(filepath.Ext(p))
		return ext == ".exe" || ext == ".cmd" || ext == ".bat" || ext == ".com"
	}
	return st.Mode()&0o111 != 0
}

// piCandidatePaths lists common pi locations (files, not dirs) per OS.
func piCandidatePaths(goos string, getenv func(string) string, home string) []string {
	var dirs []string
	add := func(parts ...string) {
		for _, p := range parts {
			if p == "" {
				continue
			}
			// Skip paths built from an unset env var (relative junk).
			if strings.Contains(p, "%") {
				continue
			}
			dirs = append(dirs, p)
		}
	}
	join := func(base string, elem ...string) string {
		if base == "" {
			return ""
		}
		return filepath.Join(append([]string{base}, elem...)...)
	}
	switch goos {
	case "windows":
		local, roaming := getenv("LOCALAPPDATA"), getenv("APPDATA")
		progFiles, progData := getenv("ProgramFiles"), getenv("ProgramData")
		if progFiles == "" {
			progFiles = `C:\Program Files`
		}
		if progData == "" {
			progData = `C:\ProgramData`
		}
		add(
			join(local, "npm"),   // npm global (per-user)
			join(roaming, "npm"), // npm global (older default)
			join(home, ".local", "bin"),
			join(home, "scoop", "shims"), // scoop
			join(getenv("SCOOP"), "shims"),
			join(progData, "chocolatey", "bin"), // choco
			join(progFiles, "pi"),
			join(progFiles, "nodejs"), // npm global (machine, prefix=node dir)
			join(local, "Programs", "pi"),
			join(home, ".bun", "bin"),
			join(local, "Volta", "bin"), join(home, ".volta", "bin"),
			join(local, "pnpm"),
			join(roaming, "fnm", "aliases", "default"),
		)
		// nvm-windows: %APPDATA%\nvm\vX.Y.Z\pi.cmd
		dirs = append(dirs, globVersionDirs(join(roaming, "nvm"), "v*")...)
		dirs = append(dirs, globVersionDirs(join(getenv("NVM_HOME"), ""), "v*")...)
	default: // linux, darwin, other unix
		add(
			join(home, ".local", "bin"),
			join(home, "bin"),
			"/usr/local/bin",
			"/usr/bin",
			join(home, ".npm-global", "bin"),
			join(getenv("NPM_CONFIG_PREFIX"), "bin"),
			join(getenv("npm_config_prefix"), "bin"),
		)
		if prefix := npmrcPrefix(home); prefix != "" {
			add(join(expandPiPath(prefix, goos, getenv, home), "bin"))
		}
		// nvm: $NVM_DIR/versions/node/vX/bin, ~/.nvm/...
		nvmDir := getenv("NVM_DIR")
		if nvmDir == "" {
			nvmDir = join(home, ".nvm")
		}
		dirs = append(dirs, globVersionDirs(join(nvmDir, "versions", "node"), "v*", "bin")...)
		add(
			join(home, ".volta", "bin"),
			join(home, ".bun", "bin"),
			join(home, ".local", "share", "pnpm"),
			join(home, ".yarn", "bin"),
			join(home, ".local", "share", "fnm", "aliases", "default", "bin"),
			join(home, ".local", "share", "mise", "shims"),
			join(home, ".asdf", "shims"),
		)
		if goos == "darwin" {
			add("/opt/homebrew/bin", "/opt/local/bin", join(home, ".local", "bin"))
		} else {
			add("/snap/bin", "/home/linuxbrew/.linuxbrew/bin", "/opt/pi/bin")
		}
	}
	seen := map[string]bool{}
	var out []string
	for _, d := range dirs {
		if d == "" || seen[d] {
			continue
		}
		seen[d] = true
		for _, name := range piBinaryNames(goos) {
			out = append(out, filepath.Join(d, name))
			if goos != "windows" {
				break
			}
			// Windows: .exe and .cmd both plausible; checking both is
			// cheap, but listing 5 per dir bloats searched_paths.
			if name == "pi.cmd" {
				break
			}
		}
	}
	return out
}

// globVersionDirs returns version subdirs of base (newest first) with an
// optional trailing element (e.g. "bin"). Missing base -> nil.
func globVersionDirs(base, pattern string, tail ...string) []string {
	if base == "" {
		return nil
	}
	matches, err := filepath.Glob(filepath.Join(base, pattern))
	if err != nil || len(matches) == 0 {
		return nil
	}
	sort.Slice(matches, func(i, j int) bool {
		return versionKey(filepath.Base(matches[i])) > versionKey(filepath.Base(matches[j]))
	})
	if len(matches) > 4 {
		matches = matches[:4]
	}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, filepath.Join(append([]string{m}, tail...)...))
	}
	return out
}

func versionKey(s string) string {
	parts := strings.FieldsFunc(strings.TrimPrefix(s, "v"), func(r rune) bool { return r == '.' || r == '-' })
	var b strings.Builder
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			b.WriteString(p)
			continue
		}
		fmt.Fprintf(&b, "%08d.", n)
	}
	return b.String()
}

// npmrcPrefix reads ONLY the prefix= line from ~/.npmrc (never other
// lines: .npmrc can hold registry tokens).
func npmrcPrefix(home string) string {
	data, err := os.ReadFile(filepath.Join(home, ".npmrc"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "prefix") {
			if _, v, ok := strings.Cut(line, "="); ok {
				return strings.TrimSpace(v)
			}
		}
	}
	return ""
}

// piStatus computes the precise degraded/ready verdict. det may be nil
// (then file-based auth/model facts are probed cheaply); callers with a
// cached detection pass it to avoid re-probing.
func (a *app) piStatus(det *PiDetection) PiStatus {
	res := resolvePiBinary(a.configuredPiPath())
	var detConfigured *bool
	agentDir, summary := "", ""
	if det != nil {
		c := det.Configured
		detConfigured, agentDir, summary = &c, det.AgentDir, det.summaryZh()
	}
	return a.statusFromFacts(res, detConfigured, agentDir, summary, a.aiConfigured(), a.aiSource())
}

// piStatusCached builds the same verdict from the shared capability
// snapshot (health/home polls must never exec pi per request).
func (a *app) piStatusCached(caps capabilitySnapshot, aiConfigured bool, aiSource string) PiStatus {
	res := PiResolution{Installed: caps.pi, Path: caps.piPath, Source: caps.piSource,
		EnvPath: caps.envPath, ConfiguredPath: caps.configuredPath,
		SearchedPaths: caps.searchedPaths, Detail: caps.piDetail}
	detConfigured := caps.detConfigured
	return a.statusFromFacts(res, &detConfigured, piAgentDir(), "", aiConfigured, aiSource)
}

func (a *app) statusFromFacts(res PiResolution, detConfigured *bool, agentDir, summary string, aiConfigured bool, aiSource string) PiStatus {
	st := PiStatus{
		Installed: res.Installed, Path: res.Path, Source: res.Source,
		EnvPath: res.EnvPath, ConfiguredPath: res.ConfiguredPath,
		SearchedPaths: res.SearchedPaths,
		AIConfigured:  aiConfigured, AISource: aiSource,
	}
	// Prefer the atomic mirror (lock-free); fall back to state for
	// apps constructed without Main's sync (tests).
	rpcMsg, rpcAt := lastPiRPCError()
	if rpcMsg == "" && a.store != nil && a.store.State != nil {
		rpcMsg, rpcAt = a.store.State.LastPiRPCError, a.store.State.LastPiRPCErrorAt
	}
	if rpcMsg != "" {
		st.RPCError = rpcMsg
		if !rpcAt.IsZero() {
			st.RPCErrorAt = rpcAt.Format(time.RFC3339)
		}
	}
	explicit := res.EnvPath != "" || res.ConfiguredPath != ""
	switch {
	case os.Getenv("HERDINGCATS_DEMO") == "1":
		st.Demo, st.ReasonCode = true, "demo_forced"
		st.Reason = "練習模式（DEMO）：環境變數 HERDINGCATS_DEMO=1 強制使用 DEMO，Bot 不會真的執行。"
		st.FixAction, st.FixLabel = "unset_demo_env", "取消 HERDINGCATS_DEMO 後重新啟動"
	case !res.Installed && explicit:
		st.Demo, st.ReasonCode = true, "pi_path_invalid"
		st.Reason = "練習模式（DEMO）：指定的 Pi 路徑不能用，Bot 只會示範流程、不會真的做事。"
		st.Detail = res.Detail
		st.FixAction, st.FixLabel = "set_pi_path", "修正 Pi 路徑"
	case !res.Installed:
		st.Demo, st.ReasonCode = true, "pi_not_found"
		st.Reason = "練習模式（DEMO）：找不到 Pi（Bot 的大腦），所以 Bot 只會回覆示範內容、不會真的做事。已查 PATH 與常見安裝位置（見 searched_paths）。"
		st.Detail = res.Detail
		st.FixAction, st.FixLabel = "set_pi_path", "指定 Pi 路徑（或安裝 Pi）"
	case !st.AIConfigured:
		if detConfigured == nil {
			det := a.detectPiFiles()
			c := det.Configured
			detConfigured, agentDir, summary = &c, det.AgentDir, det.summaryZh()
		}
		if !*detConfigured {
			st.Demo, st.ReasonCode = true, "pi_auth_or_model_missing"
			st.Reason = "練習模式（DEMO）：已找到 Pi（" + res.Path + "），但還沒設定登入/模型（auth/model），Bot 還不能真的做事。"
			st.Detail = "Pi 設定資料夾 " + agentDir + " 沒有可沿用的 provider/model/auth；請到設定沿用現有 Pi 或填公司 LiteLLM。"
			st.FixAction, st.FixLabel = "open_setup", "開啟 AI 連線設定"
			return st
		}
		st.Detail = "Pi 已設定（" + summary + "），尚未在 HerdingCats 選擇 AI 來源；目前直接用 Pi 預設模型。"
		return st
	case st.RPCError != "":
		if looksAuthOrModelError(st.RPCError) {
			st.ReasonCode = "pi_auth_or_model_missing"
			st.Reason = "Pi 已找到，但上次執行因登入/模型問題失敗：" + truncate(st.RPCError, 200)
			st.FixAction, st.FixLabel = "check_pi_auth", "檢查 Pi 登入/模型設定"
		} else {
			st.ReasonCode = "pi_rpc_failed"
			st.Reason = "Pi 已找到，但上次執行失敗（RPC 錯誤）：" + truncate(st.RPCError, 200)
			st.FixAction, st.FixLabel = "retry", "重跑任務；持續失敗請看 pi doctor"
		}
		st.Detail = st.RPCError
	}
	return st
}

// looksAuthOrModelError classifies a Pi RPC failure as auth/model vs other.
func looksAuthOrModelError(msg string) bool {
	l := strings.ToLower(msg)
	for _, kw := range []string{
		"auth", "api key", "api_key", "apikey", "unauthorized", "401", "403",
		"no model", "model not found", "unknown model", "invalid model",
		"no provider", "provider not found", "not logged in", "login",
		"credential", "登入", "金鑰", "模型不存在", "找不到模型",
	} {
		if strings.Contains(l, kw) {
			return true
		}
	}
	return false
}

// setPiPath validates + saves (or clears, path=="") the configured Pi
// path. Returns the resulting status. Invalid paths are NOT saved.
func (a *app) setPiPath(path string) (PiStatus, error) {
	path = strings.TrimSpace(path)
	if path == "clear" {
		path = ""
	}
	if path != "" {
		home, _ := os.UserHomeDir()
		if _, detail := validatePiPath(path, runtime.GOOS, os.Getenv, home); detail != "" {
			return a.piStatus(nil), fmt.Errorf("%s", detail)
		}
	}
	a.mu.Lock()
	a.store.State.PiPath = path
	// A new binary invalidates the previous RPC failure verdict.
	a.store.State.LastPiRPCError = ""
	a.store.State.LastPiRPCErrorAt = time.Time{}
	a.store.State.PiDetection = nil // model list may differ per binary
	a.store.Audit("setup.pi_path", "path="+path)
	err := a.store.Save()
	a.mu.Unlock()
	if err != nil {
		return a.piStatus(nil), err
	}
	setConfiguredPiPath(path)
	setLastPiRPCError("", time.Time{})
	invalidateCapabilityCache()
	return a.piStatus(nil), nil
}

// recordPiRPCResult persists the last real Pi outcome for the banner:
// failure -> precise error; success -> cleared. Only writes on change.
func (a *app) recordPiRPCResult(runErr error) {
	if a == nil || a.store == nil {
		return
	}
	msg := ""
	if runErr != nil {
		msg = truncate(Redact(runErr.Error()), 500)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	setLastPiRPCError(msg, a.store.State.LastPiRPCErrorAt)
	if a.store.State.LastPiRPCError == msg {
		return
	}
	a.store.State.LastPiRPCError = msg
	if msg == "" {
		a.store.State.LastPiRPCErrorAt = time.Time{}
	} else {
		a.store.State.LastPiRPCErrorAt = time.Now()
	}
	setLastPiRPCError(msg, a.store.State.LastPiRPCErrorAt)
	_ = a.store.Save()
	invalidateCapabilityCache()
}
