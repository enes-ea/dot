//go:build windows

package system

// IsRoot reports whether the current process is running as root. Windows has no
// Unix root user, so this is always false.
func IsRoot() bool { return false }
