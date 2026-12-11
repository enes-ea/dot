// Package updater runs declarative toolchain and tool update commands.
package updater

import (
	"context"
	"fmt"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/runner"
)

// Manager runs updater definitions.
type Manager struct {
	Runner *runner.Runner
}

// Available reports whether an updater is applicable. An empty check means
// always available. Check must be side-effect free.
func (m *Manager) Available(ctx context.Context, cfg config.UpdaterConfig) (bool, error) {
	if cfg.Check == "" {
		return true, nil
	}
	_, err := m.Runner.OutputShell(ctx, "", cfg.Shell, cfg.Check)
	return err == nil, nil
}

// Run executes an updater.
func (m *Manager) Run(ctx context.Context, name string, cfg config.UpdaterConfig) error {
	if cfg.Run == "" {
		return fmt.Errorf("updater %q has no run command", name)
	}
	if err := m.Runner.RunShellIn(ctx, "", nil, cfg.Shell, cfg.Run); err != nil {
		return fmt.Errorf("updater %q: %w", name, err)
	}
	return nil
}
