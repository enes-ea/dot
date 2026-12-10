package repo

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/runner"
)

func TestSyncClonesAndUpdates(t *testing.T) {
	base := t.TempDir()
	origin := filepath.Join(base, "origin")
	initRepo(t, origin)
	commitFile(t, origin, "one")

	dest := filepath.Join(base, "work", "demo")
	m := &Manager{Runner: &runner.Runner{Out: io.Discard}, FFOnly: true}
	cfg := config.RepoConfig{URL: "file://" + origin, Dest: dest, Branch: "main"}

	info, err := m.Sync(context.Background(), "demo", cfg)
	if err != nil {
		t.Fatalf("first sync: %v", err)
	}
	if !info.Cloned {
		t.Fatal("expected clone")
	}
	if _, err := os.Stat(filepath.Join(dest, "one.txt")); err != nil {
		t.Fatal("cloned file missing")
	}

	commitFile(t, origin, "two")
	info, err = m.Sync(context.Background(), "demo", cfg)
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if !info.Updated {
		t.Fatalf("expected update, got %+v", info)
	}
}

func TestSyncRefusesDirtyRepo(t *testing.T) {
	base := t.TempDir()
	origin := filepath.Join(base, "origin")
	initRepo(t, origin)
	commitFile(t, origin, "one")

	dest := filepath.Join(base, "demo")
	m := &Manager{Runner: &runner.Runner{Out: io.Discard}, FFOnly: true}
	cfg := config.RepoConfig{URL: "file://" + origin, Dest: dest, Branch: "main"}
	if _, err := m.Sync(context.Background(), "demo", cfg); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "dirty.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Sync(context.Background(), "demo", cfg); err == nil {
		t.Fatal("expected dirty repo error")
	}
}

func initRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "init", "-q", "-b", "main")
}

func commitFile(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name+".txt"), []byte(name), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-q", "-m", name)
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
