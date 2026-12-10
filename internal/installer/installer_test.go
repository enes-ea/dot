package installer

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/runner"
)

func TestReconcileRunsOnce(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "installed")
	cfg := config.InstallerConfig{
		Check: "test -f " + marker,
		Run:   "touch " + marker,
	}
	m := &Manager{Runner: &runner.Runner{Out: io.Discard}, Dir: dir}

	res, err := m.Reconcile(context.Background(), "demo", cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Ran {
		t.Fatal("expected installer to run")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("marker not created")
	}

	res, err = m.Reconcile(context.Background(), "demo", cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ran || !res.Installed {
		t.Fatalf("expected installed skip, got %+v", res)
	}
}

func TestReconcileForce(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	cfg := config.InstallerConfig{
		Check: "true",
		Run:   "printf x >> " + log,
	}
	m := &Manager{Runner: &runner.Runner{Out: io.Discard}, Dir: dir}
	if res, err := m.Reconcile(context.Background(), "demo", cfg, true); err != nil || !res.Ran {
		t.Fatalf("force run: res=%+v err=%v", res, err)
	}
	data, err := os.ReadFile(log)
	if err != nil || string(data) != "x" {
		t.Fatalf("log = %q, err = %v", data, err)
	}
}

func TestReconcileDryRun(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "installed")
	cfg := config.InstallerConfig{
		Check: "test -f " + marker,
		Run:   "touch " + marker,
	}
	m := &Manager{Runner: &runner.Runner{Out: io.Discard, DryRun: true}, Dir: dir}
	res, err := m.Reconcile(context.Background(), "demo", cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Ran {
		t.Fatal("expected dry-run to report a run")
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("dry run created the marker")
	}
}

func TestValidate(t *testing.T) {
	m := &Manager{Runner: &runner.Runner{Out: io.Discard}}
	cases := []config.InstallerConfig{
		{},
		{Check: "true"},
		{Run: "true"},
	}
	for _, cfg := range cases {
		if _, err := m.Installed(context.Background(), "demo", cfg); err == nil {
			t.Fatalf("expected validation error for %+v", cfg)
		}
	}
}
