package pacman

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/enes-ea/dot/internal/runner"
)

func TestInstalledAndMissing(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\nprintf 'fish\\ngit\\nmango\\n'\n"
	if err := os.WriteFile(filepath.Join(bin, "pacman"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)

	m := &Manager{Runner: &runner.Runner{Out: io.Discard}}
	installed, err := m.Installed(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"fish", "git", "mango"} {
		if _, ok := installed[p]; !ok {
			t.Fatalf("%s not reported installed", p)
		}
	}
	missing := Missing(installed, []string{"fish", "kitty", "mango", "yazi"})
	if len(missing) != 2 || missing[0] != "kitty" || missing[1] != "yazi" {
		t.Fatalf("Missing = %v", missing)
	}
}
