package core

// Windows global hotkey via user32 RegisterHotKey (stdlib syscall
// only). Runs a message loop goroutine; WM_HOTKEY opens the widget.

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	modAlt     = 0x0001
	modControl = 0x0002
	modShift   = 0x0004
	modWin     = 0x0008
	wmHotkey   = 0x0312
)

func registerGlobalHotkey(spec hotkeySpec, onTrigger func()) string {
	user32 := syscall.NewLazyDLL("user32.dll")
	register := user32.NewProc("RegisterHotKey")
	getMessage := user32.NewProc("GetMessageW")
	var mods uintptr
	if spec.Alt {
		mods |= modAlt
	}
	if spec.Ctrl {
		mods |= modControl
	}
	if spec.Shift {
		mods |= modShift
	}
	if spec.Win {
		mods |= modWin
	}
	vk := uintptr(spec.Key[0])
	if spec.Key[0] >= 'a' && spec.Key[0] <= 'z' {
		vk = uintptr(spec.Key[0] - 'a' + 'A')
	}
	type msg struct {
		Hwnd    uintptr
		Message uint32
		WParam  uintptr
		LParam  uintptr
		Time    uint32
		Pt      struct{ X, Y int32 }
	}
	done := make(chan string, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		r, _, err := register.Call(0, 1, mods, vk)
		if r == 0 {
			done <- fmt.Sprintf("熱鍵 %s 註冊失敗（可能被其他程式占用）：%v。換一組：herdingcats hotkey set ctrl+alt+h", spec.Combo, err)
			return
		}
		done <- fmt.Sprintf("⌨️ 全域熱鍵 %s 已啟用：在任何程式按它跳出快速派工小視窗", spec.Combo)
		var m msg
		for {
			r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			if m.Message == wmHotkey {
				onTrigger()
			}
		}
	}()
	return <-done
}
