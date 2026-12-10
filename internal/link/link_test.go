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
