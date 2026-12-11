package updater

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/runner"
)

func fakePath(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

func TestAvailableAndRun(t *testing.T) {
	fakePath(t, "tool")
	m := &Manager{Runner: &runner.Runner{Out: io.Discard}}
	cfg := config.UpdaterConfig{Check: "command -v tool", Run: "true"}
	ok, err := m.Available(context.Background(), cfg)
	if err != nil || !ok {
		t.Fatalf("Available = %v, %v", ok, err)
	}
	if err := m.Run(context.Background(), "tool", cfg); err != nil {
		t.Fatal(err)
	}
}

func TestAvailableMissing(t *testing.T) {
	fakePath(t)
	m := &Manager{Runner: &runner.Runner{Out: io.Discard}}
	ok, err := m.Available(context.Background(), config.UpdaterConfig{Check: "command -v absent"})
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("missing tool reported available")
	}
}

func TestEmptyCheckIsAvailable(t *testing.T) {
	m := &Manager{Runner: &runner.Runner{Out: io.Discard}}
	ok, err := m.Available(context.Background(), config.UpdaterConfig{})
	if err != nil || !ok {
		t.Fatalf("Available = %v, %v", ok, err)
	}
}

func TestRunWrites(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "ran")
	m := &Manager{Runner: &runner.Runner{Out: io.Discard}}
	cfg := config.UpdaterConfig{Run: "printf done > " + out}
	if err := m.Run(context.Background(), "writer", cfg); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "done" {
		t.Fatalf("output = %q", b)
	}
}
