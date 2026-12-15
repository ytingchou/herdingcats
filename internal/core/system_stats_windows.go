//go:build windows

package core

import (
	"syscall"
	"time"
	"unsafe"
)

// windowsSystemStats fills CPU% (GetSystemTimes delta) and physical
// memory (GlobalMemoryStatusEx) via kernel32, stdlib only.
func windowsSystemStats(out map[string]any) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	type memStatusEx struct {
		Length               uint32
		MemoryLoad           uint32
		TotalPhys            uint64
		AvailPhys            uint64
		TotalPageFile        uint64
		AvailPageFile        uint64
		TotalVirtual         uint64
		AvailVirtual         uint64
		AvailExtendedVirtual uint64
	}
	ms := memStatusEx{Length: uint32(unsafe.Sizeof(memStatusEx{}))}
	proc := kernel32.NewProc("GlobalMemoryStatusEx")
	if r, _, _ := proc.Call(uintptr(unsafe.Pointer(&ms))); r != 0 && ms.TotalPhys > 0 {
		used := ms.TotalPhys - ms.AvailPhys
		out["mem_total_mb"] = float64(ms.TotalPhys) / 1048576
		out["mem_used_mb"] = float64(used) / 1048576
		out["mem_used_pct"] = float64(ms.MemoryLoad)
		out["source"] = "Windows GlobalMemoryStatusEx + GetSystemTimes"
	}
	type fileTime struct{ Lo, Hi uint32 }
	times := func() (idle, total uint64, ok bool) {
		var idleT, kernelT, userT fileTime
		p := kernel32.NewProc("GetSystemTimes")
		r, _, _ := p.Call(uintptr(unsafe.Pointer(&idleT)),
			uintptr(unsafe.Pointer(&kernelT)), uintptr(unsafe.Pointer(&userT)))
		if r == 0 {
			return 0, 0, false
		}
		conv := func(f fileTime) uint64 { return uint64(f.Hi)<<32 | uint64(f.Lo) }
		idle = conv(idleT)
		// kernel time includes idle time.
		return idle, conv(kernelT) + conv(userT), true
	}
	idle1, total1, ok1 := times()
	if !ok1 {
		return
	}
	time.Sleep(120 * time.Millisecond)
	idle2, total2, ok2 := times()
	if !ok2 || total2 <= total1 {
		return
	}
	busy := 1 - float64(idle2-idle1)/float64(total2-total1)
	if busy < 0 {
		busy = 0
	}
	if busy > 1 {
		busy = 1
	}
	out["cpu_pct"] = busy * 100
}
