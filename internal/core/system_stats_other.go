//go:build !windows

package core

// Non-Windows: systemStats reads /proc on Linux and falls back to Go
// runtime numbers elsewhere (labeled in the payload).
func windowsSystemStats(out map[string]any) {}
