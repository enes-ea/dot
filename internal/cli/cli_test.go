package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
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

func TestEmbeddedLinksWinOverJSON(t *testing.T) {
	root, configDir := setupTree(t)
	if err := os.MkdirAll(filepath.Join(root, "themes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "themes", "nord.toml"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := `
[packages]
official = ["git"]

[[links]]
type = "file"
src = "themes/*"
dst = "themes/*"
`
	if err := os.WriteFile(filepath.Join(root, "dot.toml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	legacy := `[{"type":"file","src":"themes/nord.toml","dst":"legacy.toml"}]`
	if err := os.WriteFile(filepath.Join(root, "links.json"), []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, "link", "--root", root); err != nil {
		t.Fatalf("link: %v\n%s", err, out)
	}
	if _, err := os.Readlink(filepath.Join(configDir, "themes", "nord.toml")); err != nil {
		t.Fatalf("embedded link missing: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(configDir, "legacy.toml")); !os.IsNotExist(err) {
		t.Fatal("legacy links.json was used despite embedded links")
	}
}

func TestSettingsLinksTOML(t *testing.T) {
	root, configDir := setupTree(t)
	if err := os.MkdirAll(filepath.Join(root, "nvim"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "links.toml"), []byte(`
[[links]]
type = "dir"
src = "nvim"
dst = "nvim"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := "[packages]\nofficial = [\"git\"]\n[settings]\nlinks = \"links.toml\"\n"
	if err := os.WriteFile(filepath.Join(root, "dot.toml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, "link", "--root", root); err != nil {
		t.Fatalf("link: %v\n%s", err, out)
	}
	if _, err := os.Readlink(filepath.Join(configDir, "nvim")); err != nil {
		t.Fatalf("links.toml link missing: %v", err)
	}
}

func TestUpdateUpdaters(t *testing.T) {
	root, _ := setupTree(t)
	logPath := filepath.Join(root, "updaters.log")
	cfg := fmt.Sprintf(`
[packages]
official = ["git"]

[updaters.second]
run = "printf second >> %s"

[updaters.first]
run = "printf first >> %s"
`, logPath, logPath)
	if err := os.WriteFile(filepath.Join(root, "dot.toml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	args := []string{"update", "--root", root, "--distro", "arch", "--edition", "server",
		"--no-system", "--no-aur", "--no-packages", "--no-installers", "--no-repos", "--no-build", "--no-bootstrap"}
	if out, err := runCLI(t, args...); err != nil {
		t.Fatalf("update: %v\n%s", err, out)
	}
	b, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "firstsecond" {
		t.Fatalf("updater order = %q", b)
	}
}

func TestUpdateMissingUpdaterWarnsAndRequiredFails(t *testing.T) {
	root, _ := setupTree(t)
	cfg := `
[packages]
official = ["git"]

[updaters.optional]
check = "command -v absent-tool"
run = "true"
hint = "install absent-tool"

[updaters.required]
check = "command -v absent-tool"
run = "true"
required = true
`
	if err := os.WriteFile(filepath.Join(root, "dot.toml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	args := []string{"update", "--root", root, "--distro", "arch", "--edition", "server",
		"--no-system", "--no-aur", "--no-packages", "--no-installers", "--no-repos", "--no-build", "--no-bootstrap"}
	out, err := runCLI(t, args...)
	if err == nil {
		t.Fatalf("expected required updater failure\n%s", out)
	}
	if !strings.Contains(out, "optional: missing") || !strings.Contains(out, "install absent-tool") {
		t.Fatalf("missing optional warning:\n%s", out)
	}
	if !strings.Contains(out, "required updater") {
		t.Fatalf("missing required error:\n%s", out)
	}
}

func TestUpdateNoUpdaters(t *testing.T) {
	root, _ := setupTree(t)
	logPath := filepath.Join(root, "updaters.log")
	cfg := fmt.Sprintf("[packages]\nofficial = [\"git\"]\n[updaters.one]\nrun = \"printf ran >> %s\"\n", logPath)
	if err := os.WriteFile(filepath.Join(root, "dot.toml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	args := []string{"update", "--root", root, "--distro", "arch", "--edition", "server", "--no-updaters",
		"--no-system", "--no-aur", "--no-packages", "--no-installers", "--no-repos", "--no-build", "--no-bootstrap"}
	if out, err := runCLI(t, args...); err != nil {
		t.Fatalf("update: %v\n%s", err, out)
	}
	if _, err := os.Stat(logPath); !os.IsNotExist(err) {
		t.Fatal("--no-updaters ran an updater")
	}
}

func TestDoctorReportsUpdatersWithoutRunningThem(t *testing.T) {
	root, _ := setupTree(t)
	marker := filepath.Join(root, "ran")
	cfg := fmt.Sprintf(`
[packages]
official = ["git"]

[updaters.missing]
check = "command -v absent-tool"
run = "printf ran > %s"
hint = "install absent-tool"
`, marker)
	if err := os.WriteFile(filepath.Join(root, "dot.toml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, "doctor", "--root", root, "--distro", "arch", "--edition", "server")
	if err != nil {
		t.Fatalf("doctor: %v\n%s", err, out)
	}
	if !strings.Contains(out, "updaters") || !strings.Contains(out, "install absent-tool") {
		t.Fatalf("missing updater report:\n%s", out)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("doctor executed the updater run command")
	}
}

func TestStatusListsUpdaters(t *testing.T) {
	root, _ := setupTree(t)
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "pacman"), []byte("#!/bin/sh\nprintf 'git\\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	cfg := `
[packages]
official = ["git"]

[updaters.rustup]
check = "rustup --version"
run = "rustup update"

[updaters.cargo]
run = "cargo install-update -a"
`
	if err := os.WriteFile(filepath.Join(root, "dot.toml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, "status", "--root", root, "--distro", "arch", "--edition", "server", "--no-color")
	if err != nil {
		t.Fatalf("status: %v\n%s", err, out)
	}
	if !strings.Contains(out, "updaters") || !strings.Contains(out, "rustup") || !strings.Contains(out, "cargo") {
		t.Fatalf("missing updater list:\n%s", out)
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
