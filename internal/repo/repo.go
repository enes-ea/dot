// Package repo manages cloned Git repositories.
package repo

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/runner"
)

// Manager syncs repositories.
type Manager struct {
	Runner *runner.Runner
	Force  bool
	FFOnly bool
}

// Info describes the result of a repository sync.
type Info struct {
	Name     string
	Path     string
	URL      string
	Branch   string
	Commit   string
	Cloned   bool
	Updated  bool
	UpToDate bool
}

// Sync clones the repo when missing, otherwise fetches and fast-forwards it.
func (m *Manager) Sync(ctx context.Context, name string, cfg config.RepoConfig) (Info, error) {
	dest, err := cfg.RepoDest()
	if err != nil {
		return Info{}, err
	}
	if dest == "" {
		return Info{}, fmt.Errorf("repo %q has no dest", name)
	}
	info := Info{Name: name, Path: dest, URL: cfg.URL, Branch: cfg.Branch}

	if !isGitRepo(dest) {
		if exists(dest) {
			return info, fmt.Errorf("repo %q destination exists but is not a git repository: %s", name, dest)
		}
		if cfg.URL == "" {
			return info, fmt.Errorf("repo %q has no url", name)
		}
		if m.Runner.DryRun {
			m.Runner.Printf("  would clone %s → %s\n", cfg.URL, dest)
			info.Cloned = true
			return info, nil
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return info, err
		}
		args := []string{"clone"}
		if cfg.Branch != "" {
			args = append(args, "--branch", cfg.Branch)
		}
		args = append(args, "--", cfg.URL, dest)
		if err := m.Runner.Command(ctx, "git", args...); err != nil {
			return info, err
		}
		info.Cloned = true
		info.Commit, _ = m.head(ctx, dest)
		return info, nil
	}

	if remote, err := m.Runner.Output(ctx, dest, "git", "remote", "get-url", "origin"); err == nil {
		if cfg.URL != "" && normalizeRemote(strings.TrimSpace(remote)) != normalizeRemote(cfg.URL) {
			m.Runner.Printf("  warn: %s origin is %s, expected %s\n", name, strings.TrimSpace(remote), cfg.URL)
		}
	}

	dirty, err := m.dirty(ctx, dest)
	if err != nil {
		return info, err
	}
	if dirty && !m.Force {
		return info, fmt.Errorf("repo %q has uncommitted changes (%s); commit/stash or pass --force", name, dest)
	}

	prev, _ := m.head(ctx, dest)
	if err := m.Runner.Command(ctx, "git", "-C", dest, "fetch", "--prune", "origin"); err != nil {
		return info, err
	}

	branch := cfg.Branch
	if branch == "" {
		branch, err = m.currentBranch(ctx, dest)
		if err != nil {
			return info, err
		}
	}
	if branch != "" && branch != "HEAD" {
		if err := m.Runner.Command(ctx, "git", "-C", dest, "checkout", branch); err != nil {
			return info, err
		}
		if m.hasRemoteBranch(ctx, dest, branch) {
			args := []string{"-C", dest, "merge"}
			if m.FFOnly {
				args = append(args, "--ff-only")
			}
			args = append(args, "origin/"+branch)
			if err := m.Runner.Command(ctx, "git", args...); err != nil {
				return info, err
			}
		}
	}

	cur, err := m.head(ctx, dest)
	if err != nil {
		return info, err
	}
	info.Commit = cur
	info.Updated = cur != prev
	info.UpToDate = cur == prev
	return info, nil
}

func (m *Manager) head(ctx context.Context, dir string) (string, error) {
	out, err := m.Runner.Output(ctx, dir, "git", "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func (m *Manager) currentBranch(ctx context.Context, dir string) (string, error) {
	out, err := m.Runner.Output(ctx, dir, "git", "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func (m *Manager) hasRemoteBranch(ctx context.Context, dir, branch string) bool {
	_, err := m.Runner.Output(ctx, dir, "git", "rev-parse", "--verify", "origin/"+branch)
	return err == nil
}

func (m *Manager) dirty(ctx context.Context, dir string) (bool, error) {
	out, err := m.Runner.Output(ctx, dir, "git", "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

func isGitRepo(path string) bool {
	info, err := os.Stat(filepath.Join(path, ".git"))
	return err == nil && info.IsDir()
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func normalizeRemote(s string) string {
	s = strings.TrimSuffix(strings.TrimSpace(s), "/")
	s = strings.TrimSuffix(s, ".git")
	s = strings.Replace(s, "git@github.com:", "https://github.com/", 1)
	return s
}
