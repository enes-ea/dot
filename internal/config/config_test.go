package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dot.toml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadResolvePackages(t *testing.T) {
	path := writeConfig(t, `
[packages]
official = ["fish", "git", "fish"]
aur = ["mango"]

[packages.groups]
dev = ["go", "nodejs"]

[host.laptop]
groups = ["dev"]
official = ["tlp"]

[host.desktop]
packages = ["nvidia"]

[repos.mango]
url = "https://example.com/mango"
dest = "~/mango"

[build.mango]
repo = "mango"
cmd = "make"
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	official, aur, err := cfg.ResolvePackages("laptop")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	want := []string{"fish", "git", "go", "nodejs", "tlp"}
	if strings.Join(official, ",") != strings.Join(want, ",") {
		t.Fatalf("official = %v, want %v", official, want)
	}
	if strings.Join(aur, ",") != "mango" {
		t.Fatalf("aur = %v", aur)
	}

	desktop, _, err := cfg.ResolvePackages("desktop")
	if err != nil {
		t.Fatal(err)
	}
	if !contains(desktop, "nvidia") {
		t.Fatalf("desktop packages missing nvidia: %v", desktop)
	}
}

func TestUnknownHostGroup(t *testing.T) {
	path := writeConfig(t, `
[host.laptop]
groups = ["missing"]
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := cfg.ResolvePackages("laptop"); err == nil {
		t.Fatal("expected unknown group error")
	}
}

func TestUnknownKeysRejected(t *testing.T) {
	path := writeConfig(t, `
[packages]
official = ["fish"]
typo = ["oops"]
`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected unknown key error")
	}
}

func TestRepoNamesSorted(t *testing.T) {
	path := writeConfig(t, `
[repos.z]
url = "z"
[repos.a]
url = "a"
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	got := cfg.RepoNames()
	if len(got) != 2 || got[0] != "a" || got[1] != "z" {
		t.Fatalf("RepoNames = %v", got)
	}
}

func contains(hay []string, needle string) bool {
	for _, s := range hay {
		if s == needle {
			return true
		}
	}
	return false
}
