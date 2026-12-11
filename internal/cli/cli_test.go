package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var buf bytes.Buffer
	app := &App{Out: &buf}
	root := newRoot(app)
	root.SetArgs(args)
	root.SetOut(&buf)
	root.SetErr(&buf)
	err := root.Execute()
	app.cleanup()
	return buf.String(), err
}

func setupTree(t *testing.T) (root, configDir string) {
	t.Helper()
	dir := t.TempDir()
	root = filepath.Join(dir, "files")
	configDir = filepath.Join(dir, "config")
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	for _, d := range []string{root, configDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "dot.toml"), []byte("[packages]\nofficial = [\"git\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, configDir
}

func TestLinkAndPrune(t *testing.T) {
	root, configDir := setupTree(t)
	srcDir := filepath.Join(root, "fish")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "config.fish"), []byte("set x 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	links := `[{"type":"file","src":"fish/config.fish","dst":"fish/config.fish","root":"config"}]`
	linksPath := filepath.Join(root, "links.json")
	if err := os.WriteFile(linksPath, []byte(links), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, "link", "--root", root); err != nil {
		t.Fatalf("link: %v\n%s", err, out)
	}
	dst := filepath.Join(configDir, "fish", "config.fish")
	got, err := os.Readlink(dst)
	if err != nil {
		t.Fatalf("expected symlink at %s: %v", dst, err)
	}
	if got != filepath.Join(srcDir, "config.fish") {
		t.Fatalf("link target = %s", got)
	}

	if err := os.WriteFile(linksPath, []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, "prune", "--root", root); err != nil {
		t.Fatalf("prune: %v\n%s", err, out)
	}
	if _, err := os.Lstat(dst); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be pruned, err=%v", dst, err)
	}
}

func TestConfigCheck(t *testing.T) {
	root, _ := setupTree(t)
	if out, err := runCLI(t, "config", "check", "--root", root); err != nil {
		t.Fatalf("valid config rejected: %v\n%s", err, out)
	}
	bad := "[host.x]\ngroups = [\"nope\"]\n"
	if err := os.WriteFile(filepath.Join(root, "dot.toml"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, "config", "check", "--root", root); err == nil || !strings.Contains(out, "unknown package group") {
		t.Fatalf("expected unknown group error, err=%v out=%s", err, out)
	}
}

func TestStatusJSON(t *testing.T) {
	root, _ := setupTree(t)
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\nprintf 'git\\n'\n"
	if err := os.WriteFile(filepath.Join(bin, "pacman"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := runCLI(t, "status", "--json", "--root", root, "--distro", "arch", "--edition", "server")
	if err != nil {
		t.Fatalf("status: %v\n%s", err, out)
	}
	var report statusReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out)
	}
	if !report.OK {
		t.Fatalf("expected ok report: %s", out)
	}
	if len(report.Packages.Native) != 1 || report.Packages.Native[0] != "git" {
		t.Fatalf("unexpected packages: %+v", report.Packages)
	}
}
