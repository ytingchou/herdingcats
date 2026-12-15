//go:build !windows

package core

import "syscall"

// processAlive reports whether pid exists (signal 0 probe). EPERM means
// the process exists but is owned by someone else — still alive.
func processAlive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}
