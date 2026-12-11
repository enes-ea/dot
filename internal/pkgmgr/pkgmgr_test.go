package pkgmgr

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/enes-ea/dot/internal/runner"
	"github.com/enes-ea/dot/internal/system"
)

func fakeBin(t *testing.T, scripts map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	return dir
}

func TestPacmanInstalled(t *testing.T) {
	fakeBin(t, map[string]string{
		"pacman": "#!/bin/sh\nprintf 'fish\\ngit\\nmango\\n'\n",
	})
	m := New(system.Arch, &runner.Runner{Out: io.Discard}, false)
	installed, err := m.Installed(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	missing := Missing(installed, []string{"fish", "kitty", "mango"})
	if strings.Join(missing, ",") != "kitty" {
		t.Fatalf("missing = %v", missing)
	}
}

func TestAptInstalledParsesStatus(t *testing.T) {
	fakeBin(t, map[string]string{
		"dpkg-query": "#!/bin/sh\nprintf 'fish\\tinstall ok installed\\nkitty\\tinstall ok installed\\nold\\tdeinstall ok config-files\\n'\n",
	})
	m := New(system.Ubuntu, &runner.Runner{Out: io.Discard}, false)
	installed, err := m.Installed(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(installed) != 2 {
		t.Fatalf("installed = %v", installed)
	}
	if _, ok := installed["old"]; ok {
		t.Fatal("removed package reported installed")
	}
	if m.NativeName() != "apt" {
		t.Fatalf("NativeName = %s", m.NativeName())
	}
}

func TestAptInstallUsesNonInteractiveSudo(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "log")
	fakeBin(t, map[string]string{
		"sudo": "#!/bin/sh\nprintf '%s\\n' \"$*\" >> " + logPath + "\n",
	})
	m := New(system.Ubuntu, &runner.Runner{Out: io.Discard}, true)
	if err := m.Install(context.Background(), []string{"fish"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	log := string(data)
	if !strings.Contains(log, "apt-get update") {
		t.Fatalf("missing apt-get update in log:\n%s", log)
	}
	if !strings.Contains(log, "env DEBIAN_FRONTEND=noninteractive apt-get install --no-install-recommends -y fish") {
		t.Fatalf("unexpected install command:\n%s", log)
	}
}

func TestScoopInstalledAndInstall(t *testing.T) {
	fakeBin(t, map[string]string{
		"scoop": "#!/bin/sh\nprintf 'Name Version Source Updated Info\\n---- ------- ------ ------- ----\\nfish 3.7.1 main 2024-01-01\\ngit 2.45.1 main 2024-01-01\\n'\n",
	})
	m := New(system.Windows, &runner.Runner{Out: io.Discard}, false)
	installed, err := m.Installed(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := installed["fish"]; !ok {
		t.Fatalf("fish not reported installed: %v", installed)
	}
	if _, ok := installed["Name"]; ok {
		t.Fatal("header parsed as a package")
	}
	if m.NativeName() != "scoop" {
		t.Fatalf("NativeName = %s", m.NativeName())
	}
}

func TestAURRejectedOnUbuntu(t *testing.T) {
	m := New(system.Ubuntu, &runner.Runner{Out: io.Discard}, false)
	if err := m.InstallAUR(context.Background(), []string{"mango"}); err == nil {
		t.Fatal("expected AUR error on Ubuntu")
	}
}
