//go:build !windows

package core

// Non-Windows: stdlib Go has no portable global hotkey. We do not
// fake it — the desktop environment binds `herdingcats quick`, and
// the in-page Ctrl+Shift+D always works.

func registerGlobalHotkey(spec hotkeySpec, onTrigger func()) string {
	return "⌨️ 全域熱鍵：" + hotkeyInstructions(spec.Combo)
}
