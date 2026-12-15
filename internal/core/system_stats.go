package core

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// systemStats feeds the CPU/RAM gallery mod (read:system permission).
// Linux reads /proc; Windows uses GlobalMemoryStatusEx/GetSystemTimes
// (system_stats_windows.go); elsewhere Go runtime numbers only, labeled.
func systemStats() map[string]any {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	out := map[string]any{
		"cpus":         runtime.NumCPU(),
		"goroutines":   runtime.NumGoroutine(),
		"go_heap_mb":   float64(ms.HeapAlloc) / 1048576,
		"go_sys_mb":    float64(ms.Sys) / 1048576,
		"os":           runtime.GOOS,
		"cpu_pct":      nil,
		"mem_total_mb": nil,
		"mem_used_mb":  nil,
		"mem_used_pct": nil,
		"source":       "Go runtime（此平台無系統計數器）",
	}
	if runtime.GOOS == "linux" {
		if pct, ok := linuxCPUPct(); ok {
			out["cpu_pct"] = pct
		}
		if total, avail, ok := linuxMem(); ok {
			used := total - avail
			out["mem_total_mb"] = float64(total) / 1024
			out["mem_used_mb"] = float64(used) / 1024
			if total > 0 {
				out["mem_used_pct"] = float64(used) * 100 / float64(total)
			}
			out["source"] = "/proc/stat + /proc/meminfo"
		}
	}
	if runtime.GOOS == "windows" {
		windowsSystemStats(out)
	}
	return out
}

func linuxCPUTimes() (idle, total uint64, ok bool) {
	raw, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, 0, false
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)[1:]
		for i, f := range fields {
			v, err := strconv.ParseUint(f, 10, 64)
			if err != nil {
				return 0, 0, false
			}
			total += v
			if i == 3 || i == 4 { // idle + iowait
				idle += v
			}
		}
		return idle, total, total > 0
	}
	return 0, 0, false
}

func linuxCPUPct() (float64, bool) {
	idle1, total1, ok1 := linuxCPUTimes()
	if !ok1 {
		return 0, false
	}
	time.Sleep(120 * time.Millisecond)
	idle2, total2, ok2 := linuxCPUTimes()
	if !ok2 || total2 <= total1 {
		return 0, false
	}
	busy := 1 - float64(idle2-idle1)/float64(total2-total1)
	if busy < 0 {
		busy = 0
	}
	if busy > 1 {
		busy = 1
	}
	return busy * 100, true
}

// linuxMem returns MemTotal and MemAvailable in kB.
func linuxMem() (totalKB, availKB uint64, ok bool) {
	raw, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, false
	}
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		v, _ := strconv.ParseUint(fields[1], 10, 64)
		switch fields[0] {
		case "MemTotal:":
			totalKB = v
		case "MemAvailable:":
			availKB = v
		}
	}
	return totalKB, availKB, totalKB > 0
}
