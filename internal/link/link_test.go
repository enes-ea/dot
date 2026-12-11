package link

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestDeployLinksAndProfile(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, ".files")
	mustWrite(t, filepath.Join(root, "app", "file.conf"), "x")
	mustWrite(t, filepath.Join(root, "bashrc"), "x")
	mustWrite(t, filepath.Join(root, "app", "profiles", "default.conf"), "profile")
	links := `[
  {"type":"dir","src":"app","dst":"app"},
  {"type":"file","src":"bashrc","dst":".bashrc","root":"home"}
]`
	mustWrite(t, filepath.Join(root, "links.json"), links)

	var out bytes.Buffer
	err := Deploy(Options{
		Root: root, Home: home,
		Config: filepath.Join(home, ".config"),
		Out:    &out, Profile: "default",
	})
	if err != nil {
		t.Fatalf("Deploy: %v\n%s", err, out.String())
	}
	assertLink(t, filepath.Join(home, ".config", "app"), filepath.Join(root, "app"))
	assertLink(t, filepath.Join(home, ".bashrc"), filepath.Join(root, "bashrc"))
	assertLink(t, filepath.Join(root, "app", "machine.local.conf"), filepath.Join(root, "app", "profiles", "default.conf"))
}

func TestDeployDryRunChangesNothing(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, ".files")
	mustWrite(t, filepath.Join(root, "app", "file.conf"), "x")
	mustWrite(t, filepath.Join(root, "links.json"), `[{"src":"app","dst":"app"}]`)

	err := Deploy(Options{
		Root: root, Home: home,
		Config: filepath.Join(home, ".config"),
		Out:    &bytes.Buffer{}, DryRun: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(home, ".config", "app")); !os.IsNotExist(err) {
		t.Fatal("dry run created a link")
	}
}

func TestDeployWildcardCaptures(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, ".files")
	mustWrite(t, filepath.Join(root, "themes", "nord.toml"), "nord")
	mustWrite(t, filepath.Join(root, "themes", "solar.toml"), "solar")
	configDir := filepath.Join(home, ".config")

	err := Deploy(Options{
		Root: root, Home: home, Config: configDir,
		Entries: []Entry{{Type: "file", Src: "themes/*", Dst: "themes/*"}},
		Out:     &bytes.Buffer{},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertLink(t, filepath.Join(configDir, "themes", "nord.toml"), filepath.Join(root, "themes", "nord.toml"))
	assertLink(t, filepath.Join(configDir, "themes", "solar.toml"), filepath.Join(root, "themes", "solar.toml"))
}

func TestDeployWildcardDstDirectory(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, ".files")
	mustWrite(t, filepath.Join(root, "shell", "a.fish"), "a")
	mustWrite(t, filepath.Join(root, "shell", "b.fish"), "b")
	configDir := filepath.Join(home, ".config")

	err := Deploy(Options{
		Root: root, Home: home, Config: configDir,
		Entries: []Entry{{Type: "file", Src: "shell/*.fish", Dst: "fish/conf.d"}},
		Out:     &bytes.Buffer{},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertLink(t, filepath.Join(configDir, "fish", "conf.d", "a.fish"), filepath.Join(root, "shell", "a.fish"))
	assertLink(t, filepath.Join(configDir, "fish", "conf.d", "b.fish"), filepath.Join(root, "shell", "b.fish"))
}

func TestDeployWildcardTypeMismatchWarns(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, ".files")
	mustWrite(t, filepath.Join(root, "themes", "nord.toml"), "nord")
	configDir := filepath.Join(home, ".config")
	var out bytes.Buffer

	err := Deploy(Options{
		Root: root, Home: home, Config: configDir,
		Entries: []Entry{{Type: "dir", Src: "themes/*", Dst: "themes/*"}},
		Out:     &out,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(configDir, "themes", "nord.toml")); !os.IsNotExist(err) {
		t.Fatal("type mismatch created a link")
	}
	if !bytes.Contains(out.Bytes(), []byte("expected a directory")) {
		t.Fatalf("missing warning:\n%s", out.String())
	}
}

func TestDeployWildcardNoMatchesWarns(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, ".files")
	var out bytes.Buffer

	err := Deploy(Options{
		Root: root, Home: home, Config: filepath.Join(home, ".config"),
		Entries: []Entry{{Type: "file", Src: "missing/*", Dst: "missing/*"}},
		Out:     &out,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out.Bytes(), []byte("matched no paths")) {
		t.Fatalf("missing warning:\n%s", out.String())
	}
}

func TestSubstituteDstMultipleSegments(t *testing.T) {
	got, err := substituteDst("apps/*/conf/*.toml", "apps/*/conf/*.toml", "apps/editor/conf/keymap.toml")
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.FromSlash("apps/editor/conf/keymap.toml") {
		t.Fatalf("got %q", got)
	}
	if _, err := substituteDst("apps/*", "apps/*/conf/*.toml", "apps/editor/conf/keymap.toml"); err == nil {
		t.Fatal("expected wildcard count error")
	}
}

func mustWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertLink(t *testing.T, path, target string) {
	t.Helper()
	got, err := os.Readlink(path)
	if err != nil {
		t.Fatalf("readlink %s: %v", path, err)
	}
	if got != target {
		t.Fatalf("link %s = %s, want %s", path, got, target)
	}
}
