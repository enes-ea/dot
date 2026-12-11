//go:build !windows

package system

import "os"

// IsRoot reports whether the current process is running as root.
func IsRoot() bool { return os.Geteuid() == 0 }
