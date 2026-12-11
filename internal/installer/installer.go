// Package installer reconciles declarative third-party install commands.
package installer

import (
	"context"
	"fmt"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/runner"
)

// Manager runs installer checks and commands.
type Manager struct {
	Runner *runner.Runner
	Dir    string
}

// Result describes one installer reconciliation.
type Result struct {
	Name      string
	Installed bool
	Ran       bool
}

// Installed reports whether the installer's check succeeds.
func (m *Manager) Installed(ctx context.Context, name string, cfg config.InstallerConfig) (bool, error) {
	if err := validate(name, cfg); err != nil {
		return false, err
	}
	_, err := m.Runner.OutputShell(ctx, m.Dir, cfg.Shell, cfg.Check)
	return err == nil, nil
}

// Reconcile runs the installer when its check fails. With force it always
// runs. A read-only check is executed even in dry-run mode.
func (m *Manager) Reconcile(ctx context.Context, name string, cfg config.InstallerConfig, force bool) (Result, error) {
	if err := validate(name, cfg); err != nil {
		return Result{}, err
	}
	if !force {
		ok, err := m.Installed(ctx, name, cfg)
		if err != nil {
			return Result{}, err
		}
		if ok {
			return Result{Name: name, Installed: true}, nil
		}
	}
	if err := m.Runner.RunShellIn(ctx, m.Dir, nil, cfg.Shell, cfg.Run); err != nil {
		return Result{Name: name}, err
	}
	return Result{Name: name, Ran: true}, nil
}

func validate(name string, cfg config.InstallerConfig) error {
	if name == "" {
		return fmt.Errorf("installer has no name")
	}
	if cfg.Check == "" {
		return fmt.Errorf("installer %q has no check", name)
	}
	if cfg.Run == "" {
		return fmt.Errorf("installer %q has no run", name)
	}
	return nil
}
