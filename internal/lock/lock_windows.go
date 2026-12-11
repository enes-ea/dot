//go:build windows

package lock

import (
	"fmt"
	"os"
	"path/filepath"
)

// Acquire creates a lock file exclusively. The file is removed on Release.
func Acquire(path string) (*Handle, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if os.IsExist(err) {
			return nil, fmt.Errorf("another dot process is already running (lock: %s)", path)
		}
		return nil, fmt.Errorf("lock %s: %w", path, err)
	}
	_, _ = fmt.Fprintf(f, "%d\n", os.Getpid())
	return &Handle{f: f, path: path, cleanup: true}, nil
}

func unlock(_ *os.File) {}
