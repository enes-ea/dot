// Package lock provides a simple non-blocking advisory lock for dot runs.
package lock

import (
	"os"
)

// Handle is an acquired lock.
type Handle struct {
	f       *os.File
	path    string
	cleanup bool
}

// Release unlocks and closes the lock.
func (h *Handle) Release() {
	if h == nil || h.f == nil {
		return
	}
	unlock(h.f)
	_ = h.f.Close()
	if h.cleanup {
		_ = os.Remove(h.path)
	}
	h.f = nil
}
