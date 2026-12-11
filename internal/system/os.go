package system

import "runtime"

// OS returns the current operating system (GOOS).
func OS() string { return runtime.GOOS }

// IsWindows reports whether dot is running on Windows.
func IsWindows() bool { return runtime.GOOS == "windows" }
