// Package build runs per-repository build and install commands with caching.
package build

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/runner"
	"github.com/enes-ea/dot/internal/state"
)

// Manager runs builds.
type Manager struct {
	Runner    *runner.Runner
	State     *state.File
	StatePath string
	Force     bool
}

// Result describes one build run.
type Result struct {
	Name    string
	Commit  string
	Hash    string
	Built   bool
	Skipped bool
}

// Run builds name if the commit or build definition changed.
func (m *Manager) Run(ctx context.Context, name string, cfg config.BuildConfig, repoPath string) (Result, error) {
	dir, err := config.ExpandHome(cfg.Dir)
	if err != nil {
		return Result{}, err
	}
	if dir == "" {
		dir = repoPath
	}
	if dir == "" {
		return Result{}, fmt.Errorf("build %q has no dir or repo", name)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return Result{}, fmt.Errorf("build %q directory not found: %s", name, dir)
	}

	commit := ""
	if out, err := m.Runner.Output(ctx, dir, "git", "rev-parse", "HEAD"); err == nil {
		commit = strings.TrimSpace(out)
	}
	hash := buildHash(cfg)

	key := name
	if cfg.Repo != "" {
		key = cfg.Repo
	}
	prev := m.State.Get(key)
	if !m.Force && commit != "" && prev.BuiltCommit == commit && prev.BuildHash == hash {
		return Result{Name: name, Commit: commit, Hash: hash, Skipped: true}, nil
	}

	m.Runner.Step("build %s", name)
	if cfg.Cmd == "" && cfg.Install == "" {
		return Result{}, fmt.Errorf("build %q has no cmd or install", name)
	}
	env := runner.EnvMap(cfg.Env)
	if err := m.Runner.RunShellIn(ctx, dir, env, cfg.Shell, cfg.Cmd); err != nil {
		return Result{Name: name, Commit: commit, Hash: hash}, err
	}
	if cfg.Install != "" {
		if err := m.Runner.RunShellIn(ctx, dir, env, cfg.Shell, cfg.Install); err != nil {
			return Result{Name: name, Commit: commit, Hash: hash}, err
		}
	}
	if !m.Runner.DryRun {
		m.State.Set(key, state.Repo{
			URL:         cfg.Repo,
			BuiltCommit: commit,
			BuildHash:   hash,
			BuiltAt:     time.Now(),
		})
		if m.StatePath != "" {
			if err := m.State.Save(m.StatePath); err != nil {
				return Result{}, err
			}
		}
	}
	return Result{Name: name, Commit: commit, Hash: hash, Built: true}, nil
}

// BuildHash returns a stable hash of the build definition.
func BuildHash(cfg config.BuildConfig) string { return buildHash(cfg) }

func buildHash(cfg config.BuildConfig) string {
	keys := make([]string, 0, len(cfg.Env))
	for k := range cfg.Env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("cmd=" + cfg.Cmd + "\n")
	b.WriteString("install=" + cfg.Install + "\n")
	b.WriteString("dir=" + cfg.Dir + "\n")
	b.WriteString("shell=" + cfg.Shell + "\n")
	for _, k := range keys {
		b.WriteString("env." + k + "=" + cfg.Env[k] + "\n")
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

// RepoPath returns the configured destination for a build's repo, or "".
func RepoPath(repoName string, repos map[string]config.RepoConfig) (string, error) {
	if repoName == "" {
		return "", nil
	}
	r, ok := repos[repoName]
	if !ok {
		return "", fmt.Errorf("build references unknown repo %q", repoName)
	}
	return filepath.Abs(mustExpand(r.Dest))
}

func mustExpand(p string) string {
	e, err := config.ExpandHome(p)
	if err != nil {
		return p
	}
	return e
}
