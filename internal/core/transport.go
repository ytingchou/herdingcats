package core

// Agent transport detection (v0.22).
//
// The user runs original Herdr TUI only (no Herdr2/h2), so HerdingCats
// does NOT depend on h2. Default transport is our OWN ACP bridge:
// HerdingCats ACP client <-> built-in ACP server adapter (acp_bridge.go,
// also `herdingcats acp-serve`) <-> Pi RPC (pi --mode rpc). Permission
// requests flow ACP session/request_permission -> existing policy /
// needs-you. Herdr TUI remains an optional pane host/status surface via
// the existing herdr adapter; it is not in the ACP path.
//
// Detection order:
//  1. HERDINGCATS_ACP_CMD override (explicit external ACP command)
//  2. Built-in ACP bridge over Pi (default when Pi is installed)
//  3. Pi RPC direct fallback (HERDINGCATS_NO_ACP_BRIDGE=1 or no Pi)

import (
	"os"
	"strings"
)

// acpPresets kept for Settings compatibility; the built-in bridge wraps
// Pi, so only "pi" is live today. Others are recorded choices for a
// future external ACP agent, honestly labeled in the UI.
var acpPresets = []string{"pi", "claude", "codex", "opencode"}

func validACPPreset(p string) bool {
	for _, x := range acpPresets {
		if x == p {
			return true
		}
	}
	return false
}

type TransportInfo struct {
	Kind     string   `json:"kind"` // acp-override|builtin-acp-bridge|pi-rpc
	Label    string   `json:"label"`
	Reason   string   `json:"reason"`
	Binary   string   `json:"binary,omitempty"`
	Preset   string   `json:"preset"`
	Presets  []string `json:"presets"`
	Verified bool     `json:"verified"`
}

// detectTransport is pure given env + piInstalled (testable order).
func detectTransport(preset string, piInstalled bool, piPath string) TransportInfo {
	if !validACPPreset(preset) {
		preset = "pi"
	}
	info := TransportInfo{Preset: preset, Presets: acpPresets}
	if raw := strings.TrimSpace(os.Getenv("HERDINGCATS_ACP_CMD")); raw != "" {
		info.Kind = "acp-override"
		info.Label = "ACP（自訂外部指令）"
		info.Binary = strings.Fields(raw)[0]
		info.Reason = "HERDINGCATS_ACP_CMD 已設定，優先使用你指定的外部 ACP agent。"
		return info
	}
	if piInstalled && os.Getenv("HERDINGCATS_NO_ACP_BRIDGE") == "" {
		info.Kind = "builtin-acp-bridge"
		info.Label = "內建 ACP bridge（包 Pi RPC）"
		info.Binary = piPath
		info.Reason = "預設 transport：HerdingCats 自己的 ACP bridge 包 Pi RPC，不需要 Herdr2/h2；" +
			"權限請求走 ACP session/request_permission → 政策/需要你。Herdr TUI 只是可選的 pane 宿主。"
		return info
	}
	info.Kind = "pi-rpc"
	info.Label = "Pi RPC（直接）"
	if piInstalled {
		info.Reason = "HERDINGCATS_NO_ACP_BRIDGE=1 已停用內建 bridge，直接用 Pi RPC。"
	} else {
		info.Reason = "尚未偵測到 Pi；安裝/指定 Pi 路徑後會自動使用內建 ACP bridge。"
	}
	info.Binary = piPath
	return info
}

func (a *app) transport() TransportInfo {
	preset := ""
	if a.store != nil {
		preset = a.store.State.ACPPreset
	}
	if env := strings.TrimSpace(os.Getenv("HERDINGCATS_ACP_PRESET")); env != "" {
		preset = env
	}
	st := a.piStatus(nil)
	return detectTransport(preset, st.Installed, st.Path)
}

// acpCommandFor returns the external ACP command for override kind.
func acpCommandFor(info TransportInfo) (string, []string, bool) {
	if info.Kind == "acp-override" {
		return acpCommand()
	}
	return "", nil, false
}
