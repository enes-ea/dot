// Package shell describes how to execute user-provided scripts.
package shell

import (
	"fmt"
	"runtime"
	"strings"
)

// Shell is a supported command interpreter.
type Shell struct {
	Name string
}

// Default returns the platform default shell.
func Default() Shell {
	if runtime.GOOS == "windows" {
		return Shell{Name: "powershell"}
	}
	return Shell{Name: "sh"}
}

// Parse validates a shell name. Empty means the platform default.
func Parse(name string) (Shell, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "":
		return Default(), nil
	case "sh", "bash", "zsh":
		return Shell{Name: name}, nil
	case "powershell", "pwsh":
		return Shell{Name: name}, nil
	case "cmd", "cmd.exe":
		return Shell{Name: "cmd"}, nil
	default:
		return Shell{}, fmt.Errorf("unsupported shell %q (use sh, bash, zsh, powershell, pwsh, or cmd)", name)
	}
}

// Command returns the argv used to run script with this shell.
func (s Shell) Command(script string) []string {
	name := s.Name
	if name == "" {
		name = Default().Name
	}
	switch name {
	case "cmd":
		return []string{"cmd", "/C", script}
	case "powershell", "pwsh":
		return []string{name, "-NoProfile", "-NonInteractive", "-Command", script}
	default:
		return []string{name, "-c", script}
	}
}

// String returns the shell name.
func (s Shell) String() string {
	if s.Name == "" {
		return Default().Name
	}
	return s.Name
}
