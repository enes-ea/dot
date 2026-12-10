// Package lock provides a simple non-blocking advisory lock for dot runs.
package lock

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// Handle is an acquired lock.
type Handle struct {
	f *os.File
}

// Acquire takes an exclusive non-blocking lock at path. It returns an error if
// another dot process holds it.
func Acquire(path string) (*Handle, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if err == syscall.EWOULDBLOCK {
			return nil, fmt.Errorf("another dot process is already running (lock: %s)", path)
		}
		return nil, fmt.Errorf("lock %s: %w", path, err)
	}
	return &Handle{f: f}, nil
}

// Release unlocks and closes the lock.
func (h *Handle) Release() {
	if h == nil || h.f == nil {
		return
	}
	_ = syscall.Flock(int(h.f.Fd()), syscall.LOCK_UN)
	_ = h.f.Close()
	h.f = nil
}
