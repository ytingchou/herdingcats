//go:build windows

package core

import "os"

// processAlive on Windows: FindProcess opens a handle and errors when
// the pid does not exist.
func processAlive(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	p.Release()
	return true
}
