// Package pacman wraps pacman and paru for package inspection and installs.
package pacman

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/enes-ea/dot/internal/runner"
)

// Manager executes package operations.
type Manager struct {
	Runner *runner.Runner
	Yes    bool
}

// Installed returns the set of installed package names.
func (m *Manager) Installed(ctx context.Context) (map[string]struct{}, error) {
	out, err := m.Runner.Output(ctx, "", "pacman", "-Qq")
	if err != nil {
		return nil, fmt.Errorf("query installed packages: %w", err)
	}
	set := map[string]struct{}{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			set[line] = struct{}{}
		}
	}
	return set, nil
}

// Missing returns declared packages that are not installed, sorted.
func Missing(installed map[string]struct{}, declared []string) []string {
	var out []string
	for _, p := range declared {
		if _, ok := installed[p]; !ok {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// Install installs missing official and AUR packages.
func (m *Manager) Install(ctx context.Context, official, aur []string) error {
	if len(official) > 0 {
		args := []string{"-S", "--needed"}
		if m.Yes {
			args = append(args, "--noconfirm")
		}
		args = append(args, official...)
		if err := m.pacman(ctx, args...); err != nil {
			return err
		}
	}
	if len(aur) > 0 {
		if _, err := exec.LookPath("paru"); err != nil {
			return fmt.Errorf("aur packages requested but paru is not installed: %s", strings.Join(aur, " "))
		}
		if os.Geteuid() == 0 {
			return fmt.Errorf("paru must not run as root")
		}
		args := []string{"-S", "--needed"}
		if m.Yes {
			args = append(args, "--noconfirm")
		}
		args = append(args, aur...)
		if err := m.Runner.Command(ctx, "paru", args...); err != nil {
			return err
		}
	}
	return nil
}

// UpdateSystem runs a full pacman system upgrade.
func (m *Manager) UpdateSystem(ctx context.Context) error {
	args := []string{"-Syu"}
	if m.Yes {
		args = append(args, "--noconfirm")
	}
	return m.pacman(ctx, args...)
}

// UpdateAUR updates all AUR packages with paru.
func (m *Manager) UpdateAUR(ctx context.Context) error {
	if _, err := exec.LookPath("paru"); err != nil {
		return fmt.Errorf("paru is not installed")
	}
	if os.Geteuid() == 0 {
		return fmt.Errorf("paru must not run as root")
	}
	args := []string{"-Sua"}
	if m.Yes {
		args = append(args, "--noconfirm")
	}
	return m.Runner.Command(ctx, "paru", args...)
}

func (m *Manager) pacman(ctx context.Context, args ...string) error {
	if os.Geteuid() == 0 {
		return m.Runner.Command(ctx, "pacman", args...)
	}
	if _, err := exec.LookPath("sudo"); err != nil {
		return fmt.Errorf("sudo is required to run pacman as a normal user")
	}
	return m.Runner.Command(ctx, "sudo", append([]string{"pacman"}, args...)...)
}
