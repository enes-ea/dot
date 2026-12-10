package build

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/runner"
	"github.com/enes-ea/dot/internal/state"
)

func TestBuildCachesByCommitAndDefinition(t *testing.T) {
	dir := t.TempDir()
	initRepo(t, dir)

	statePath := filepath.Join(t.TempDir(), "state.json")
	st := &state.File{Repos: map[string]state.Repo{}}
	r := &runner.Runner{Out: io.Discard}
	m := &Manager{Runner: r, State: st, StatePath: statePath}

	cfg := config.BuildConfig{Repo: "demo", Cmd: "printf built > out.txt"}
	res, err := m.Run(context.Background(), "demo", cfg, dir)
	if err != nil {
		t.Fatalf("first build: %v", err)
	}
	if !res.Built {
		t.Fatal("first build should run")
	}
	if _, err := os.Stat(filepath.Join(dir, "out.txt")); err != nil {
		t.Fatal("build output missing")
	}

	st2, err := state.Load(statePath)
	if err != nil {
		t.Fatal(err)
	}
	m2 := &Manager{Runner: r, State: st2, StatePath: statePath}
	res, err = m2.Run(context.Background(), "demo", cfg, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Skipped {
		t.Fatal("second build should be skipped")
	}

	cfg.Cmd = "printf rebuilt > out.txt"
	m3 := &Manager{Runner: r, State: st2, StatePath: statePath}
	res, err = m3.Run(context.Background(), "demo", cfg, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Built {
		t.Fatal("changed command should rebuild")
	}
}

func initRepo(t *testing.T, dir string) {
	t.Helper()
	run := func(args ...string) {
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
	run("init", "-q", "-b", "main")
	run("commit", "-q", "--allow-empty", "-m", "initial")
}
