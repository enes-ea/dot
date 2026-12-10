// Package pkgmgr provides package operations for supported distributions.
package pkgmgr

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/enes-ea/dot/internal/runner"
	"github.com/enes-ea/dot/internal/system"
)

// Manager dispatches package operations to the backend for a distro.
type Manager struct {
	Distro system.Distro
	Runner *runner.Runner
	Yes    bool
}

// New returns a manager for distro.
func New(distro system.Distro, r *runner.Runner, yes bool) *Manager {
	return &Manager{Distro: distro, Runner: r, Yes: yes}
}

// NativeName returns the native package manager for the distro.
func (m *Manager) NativeName() string {
	switch m.Distro {
	case system.Arch:
		return "pacman"
	case system.Ubuntu:
		return "apt"
	default:
		return string(m.Distro)
	}
}

// Installed returns the set of installed package names.
func (m *Manager) Installed(ctx context.Context) (map[string]struct{}, error) {
	switch m.Distro {
	case system.Arch:
		return m.pacmanInstalled(ctx)
	case system.Ubuntu:
		return m.aptInstalled(ctx)
	default:
		return nil, fmt.Errorf("unsupported distro %q", m.Distro)
	}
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

// InstalledSnap returns the set of installed snap packages.
func (m *Manager) InstalledSnap(ctx context.Context) (map[string]struct{}, error) {
	if _, err := exec.LookPath("snap"); err != nil {
		return nil, fmt.Errorf("snap is not installed")
	}
	out, err := m.Runner.Output(ctx, "", "snap", "list")
	if err != nil {
		return nil, fmt.Errorf("query snap packages: %w", err)
	}
	set := map[string]struct{}{}
	for _, line := range splitLines(out) {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] == "Name" {
			continue
		}
		set[fields[0]] = struct{}{}
	}
	return set, nil
}

// Install installs native packages.
func (m *Manager) Install(ctx context.Context, packages []string) error {
	if len(packages) == 0 {
		return nil
	}
	switch m.Distro {
	case system.Arch:
		args := []string{"-S", "--needed"}
		if m.Yes {
			args = append(args, "--noconfirm")
		}
		args = append(args, packages...)
		return m.runAsRoot(ctx, nil, "pacman", args...)
	case system.Ubuntu:
		if err := m.aptUpdate(ctx); err != nil {
			return err
		}
		args := []string{"install", "--no-install-recommends"}
		if m.Yes {
			args = append(args, "-y")
		}
		args = append(args, packages...)
		return m.runAsRoot(ctx, aptEnv(m.Yes), "apt-get", args...)
	default:
		return fmt.Errorf("unsupported distro %q", m.Distro)
	}
}

// InstallAUR installs Arch User Repository packages with paru.
func (m *Manager) InstallAUR(ctx context.Context, packages []string) error {
	if len(packages) == 0 {
		return nil
	}
	if m.Distro != system.Arch {
		return fmt.Errorf("AUR packages are only supported on Arch (requested: %v)", packages)
	}
	if _, err := exec.LookPath("paru"); err != nil {
		return fmt.Errorf("aur packages requested but paru is not installed: %v", packages)
	}
	if os.Geteuid() == 0 {
		return fmt.Errorf("paru must not run as root")
	}
	args := []string{"-S", "--needed"}
	if m.Yes {
		args = append(args, "--noconfirm")
	}
	args = append(args, packages...)
	return m.Runner.Command(ctx, "paru", args...)
}

// InstallSnap installs snap packages.
func (m *Manager) InstallSnap(ctx context.Context, packages []string) error {
	if len(packages) == 0 {
		return nil
	}
	if _, err := exec.LookPath("snap"); err != nil {
		return fmt.Errorf("snap packages requested but snap is not installed: %v", packages)
	}
	for _, p := range packages {
		if err := m.runAsRoot(ctx, nil, "snap", "install", p); err != nil {
			return err
		}
	}
	return nil
}

// UpdateSystem updates all native packages.
func (m *Manager) UpdateSystem(ctx context.Context) error {
	switch m.Distro {
	case system.Arch:
		args := []string{"-Syu"}
		if m.Yes {
			args = append(args, "--noconfirm")
		}
		return m.runAsRoot(ctx, nil, "pacman", args...)
	case system.Ubuntu:
		if err := m.aptUpdate(ctx); err != nil {
			return err
		}
		args := []string{"upgrade"}
		if m.Yes {
			args = append(args, "-y")
		}
		return m.runAsRoot(ctx, aptEnv(m.Yes), "apt-get", args...)
	default:
		return fmt.Errorf("unsupported distro %q", m.Distro)
	}
}

// UpdateAUR updates all AUR packages with paru.
func (m *Manager) UpdateAUR(ctx context.Context) error {
	if m.Distro != system.Arch {
		return fmt.Errorf("AUR updates are only supported on Arch")
	}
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

// UpdateSnap refreshes all snap packages.
func (m *Manager) UpdateSnap(ctx context.Context) error {
	if _, err := exec.LookPath("snap"); err != nil {
		return fmt.Errorf("snap is not installed")
	}
	return m.runAsRoot(ctx, nil, "snap", "refresh")
}

func (m *Manager) aptUpdate(ctx context.Context) error {
	return m.runAsRoot(ctx, aptEnv(m.Yes), "apt-get", "update")
}

func (m *Manager) pacmanInstalled(ctx context.Context) (map[string]struct{}, error) {
	out, err := m.Runner.Output(ctx, "", "pacman", "-Qq")
	if err != nil {
		return nil, fmt.Errorf("query installed packages: %w", err)
	}
	set := map[string]struct{}{}
	for _, line := range splitLines(out) {
		set[line] = struct{}{}
	}
	return set, nil
}

func (m *Manager) aptInstalled(ctx context.Context) (map[string]struct{}, error) {
	out, err := m.Runner.Output(ctx, "", "dpkg-query", "-W", "-f", "${Package}\t${Status}\n")
	if err != nil {
		return nil, fmt.Errorf("query installed packages: %w", err)
	}
	set := map[string]struct{}{}
	for _, line := range splitLines(out) {
		name, status, ok := cutTab(line)
		if !ok {
			continue
		}
		if status == "install ok installed" {
			set[name] = struct{}{}
		}
	}
	return set, nil
}

func (m *Manager) runAsRoot(ctx context.Context, env []string, name string, args ...string) error {
	if os.Geteuid() == 0 {
		return m.Runner.Run(ctx, "", env, name, args...)
	}
	if _, err := exec.LookPath("sudo"); err != nil {
		return fmt.Errorf("sudo is required to run %s as a normal user", name)
	}
	sudoArgs := make([]string, 0, len(args)+len(env)+2)
	if len(env) > 0 {
		sudoArgs = append(sudoArgs, "env")
		sudoArgs = append(sudoArgs, env...)
	}
	sudoArgs = append(sudoArgs, name)
	sudoArgs = append(sudoArgs, args...)
	return m.Runner.Run(ctx, "", nil, "sudo", sudoArgs...)
}

func aptEnv(yes bool) []string {
	if !yes {
		return nil
	}
	return []string{"DEBIAN_FRONTEND=noninteractive"}
}

func splitLines(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func cutTab(s string) (string, string, bool) {
	name, status, ok := strings.Cut(s, "\t")
	return name, status, ok
}
