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

func TestLoadLinksAndUpdaters(t *testing.T) {
	path := writeConfig(t, `
[[links]]
type = "file"
src = "themes/*"
dst = "themes/*"

[updaters.rustup]
check = "rustup --version"
run = "rustup update"
shell = "sh"
hint = "install rustup"

[updaters.cargo]
run = "cargo install-update -a"
required = true
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Links) != 1 || cfg.Links[0].Src != "themes/*" {
		t.Fatalf("links = %+v", cfg.Links)
	}
	if got := strings.Join(cfg.UpdaterNames(), ","); got != "cargo,rustup" {
		t.Fatalf("updaters = %s", got)
	}
	if !cfg.Updaters["cargo"].Required {
		t.Fatal("required flag not parsed")
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestLoadLinksFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "links.toml")
	if err := os.WriteFile(path, []byte(`
[[links]]
type = "dir"
src = "nvim"
dst = "nvim"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	links, err := LoadLinks(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[0].Src != "nvim" {
		t.Fatalf("links = %+v", links)
	}
}

func TestValidateLinksAndUpdaters(t *testing.T) {
	cfg := &Config{
		Links: []LinkConfig{
			{Src: "a", Dst: "x"},
			{Src: "b", Dst: "x"},
			{Src: "c", Dst: "*.conf"},
			{Src: "d", Dst: "y", Root: "nope", Type: "socket"},
		},
		Updaters: map[string]UpdaterConfig{
			"broken": {Check: "true"},
			"shell":  {Run: "true", Shell: "nope"},
		},
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected validation errors")
	}
	for _, want := range []string{
		"duplicates destination",
		"wildcard in dst but not in src",
		`unknown root "nope"`,
		`unknown type "socket"`,
		`updater "broken" has no run`,
		`updater "shell"`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%s", want, err)
		}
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

func TestExamplesParse(t *testing.T) {
	tests := []struct {
		file    string
		distro  string
		edition string
	}{
		{"dot.arch.toml", "arch", "desktop"},
		{"dot.ubuntu-desktop.toml", "ubuntu", "desktop"},
		{"dot.ubuntu-server.toml", "ubuntu", "server"},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			path := filepath.Join("..", "..", "examples", tt.file)
			cfg, err := Load(path)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			official, _, err := cfg.ResolvePackagesFor("example", tt.distro, tt.edition)
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if len(official) == 0 {
				t.Fatal("no official packages resolved")
			}
		})
	}
}

func TestGroupsSplitOfficialAndAUR(t *testing.T) {
	path := writeConfig(t, `
[packages]
official = ["git"]

[packages.groups]
tools = ["bat", "fzf"]

[packages.aur_groups]
desktop = ["mango"]

[packages.arch.aur_groups]
desktop = ["mangobar"]

[packages.arch.groups]
desktop = ["fuzzel"]

[host.laptop]
groups = ["desktop", "tools"]
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	official, aur, err := cfg.ResolvePackagesFor("laptop", "arch", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"git", "bat", "fzf", "fuzzel"} {
		if !contains(official, p) {
			t.Fatalf("official missing %s: %v", p, official)
		}
	}
	for _, p := range []string{"mango", "mangobar"} {
		if !contains(aur, p) {
			t.Fatalf("aur missing %s: %v", p, aur)
		}
	}
	if contains(official, "mango") {
		t.Fatalf("AUR package leaked into official: %v", official)
	}

	onlyOfficial, onlyAUR, err := cfg.ExpandGroups([]string{"tools"}, "arch")
	if err != nil {
		t.Fatal(err)
	}
	if len(onlyOfficial) != 2 || len(onlyAUR) != 0 {
		t.Fatalf("only tools = %v / %v", onlyOfficial, onlyAUR)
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

func TestResolvePackagesForDistroAndEdition(t *testing.T) {
	path := writeConfig(t, `
[packages]
official = ["git"]
aur = ["yay"]

[packages.arch]
official = ["pacman"]
aur = ["paru"]
[packages.arch.groups]
desktop = ["mango"]

[packages.ubuntu]
official = ["apt"]
[packages.ubuntu.groups]
desktop = ["ubuntu-desktop"]
server = ["ubuntu-server"]

[host.laptop]
groups = ["dev"]

[packages.groups]
dev = ["go"]
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	official, aur, err := cfg.ResolvePackagesFor("laptop", "arch", "desktop")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"git", "pacman", "mango", "go", "yay", "paru"} {
		if !contains(append(official, aur...), p) {
			t.Fatalf("arch desktop missing %s: official=%v aur=%v", p, official, aur)
		}
	}

	official, aur, err = cfg.ResolvePackagesFor("laptop", "ubuntu", "server")
	if err != nil {
		t.Fatal(err)
	}
	if len(aur) != 0 {
		t.Fatalf("ubuntu should not have AUR packages: %v", aur)
	}
	for _, p := range []string{"git", "apt", "ubuntu-server", "go"} {
		if !contains(official, p) {
			t.Fatalf("ubuntu server missing %s: %v", p, official)
		}
	}
	if contains(official, "ubuntu-desktop") {
		t.Fatalf("server edition pulled desktop group: %v", official)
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
