// Package config loads dot.toml and resolves host- and distro-specific
// package sets.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config is the root of dot.toml.
type Config struct {
	Packages   PackagesConfig             `toml:"packages"`
	Installers map[string]InstallerConfig `toml:"installers"`
	Updaters   map[string]UpdaterConfig   `toml:"updaters"`
	Host       map[string]HostConfig      `toml:"host"`
	Repos      map[string]RepoConfig      `toml:"repos"`
	Build      map[string]BuildConfig     `toml:"build"`
	Links      []LinkConfig               `toml:"links"`
	Update     UpdateConfig               `toml:"update"`
	Settings   SettingsConfig             `toml:"settings"`
}

// UpdaterConfig runs a toolchain or tool update command. Check is a
// side-effect-free availability test.
type UpdaterConfig struct {
	Check    string `toml:"check"`
	Run      string `toml:"run"`
	Shell    string `toml:"shell"`
	Hint     string `toml:"hint"`
	Required bool   `toml:"required"`
}

// LinkConfig is one user-facing link declaration.
type LinkConfig struct {
	Type string `toml:"type" json:"type"`
	Src  string `toml:"src" json:"src"`
	Dst  string `toml:"dst" json:"dst"`
	Root string `toml:"root" json:"root"`
	Glob string `toml:"glob" json:"glob"`
}

// InstallerConfig runs an official third-party installer once, when its check
// fails. Check must be side-effect free.
type InstallerConfig struct {
	Check string `toml:"check"`
	Run   string `toml:"run"`
	Shell string `toml:"shell"`
}

// PackagesConfig declares packages and named package groups. Generic entries
// apply to every distro; Arch and Ubuntu overlays handle name differences.
type PackagesConfig struct {
	Official  []string            `toml:"official"`
	AUR       []string            `toml:"aur"`
	Groups    map[string][]string `toml:"groups"`
	AURGroups map[string][]string `toml:"aur_groups"`
	Arch      *DistroPackages     `toml:"arch"`
	Ubuntu    *DistroPackages     `toml:"ubuntu"`
	Windows   *DistroPackages     `toml:"windows"`
}

// DistroPackages is a per-distro package overlay.
type DistroPackages struct {
	Official  []string            `toml:"official"`
	AUR       []string            `toml:"aur"`
	Groups    map[string][]string `toml:"groups"`
	AURGroups map[string][]string `toml:"aur_groups"`
}

// HostConfig is a per-machine overlay selected by DOT_PROFILE or hostname.
type HostConfig struct {
	Groups   []string `toml:"groups"`
	Official []string `toml:"official"`
	Packages []string `toml:"packages"` // alias for official
	AUR      []string `toml:"aur"`
}

// RepoConfig is a managed Git repository.
type RepoConfig struct {
	URL       string   `toml:"url"`
	Dest      string   `toml:"dest"`
	Branch    string   `toml:"branch"`
	DependsOn []string `toml:"depends_on"`
}

// BuildConfig describes how to build and install one repository.
type BuildConfig struct {
	Repo      string            `toml:"repo"`
	Dir       string            `toml:"dir"`
	Cmd       string            `toml:"cmd"`
	Install   string            `toml:"install"`
	Shell     string            `toml:"shell"`
	Env       map[string]string `toml:"env"`
	DependsOn []string          `toml:"depends_on"`
}

// UpdateConfig controls the update pipeline. Nil booleans mean enabled.
type UpdateConfig struct {
	System    *bool `toml:"system"`
	AUR       *bool `toml:"aur"`
	Bootstrap *bool `toml:"bootstrap"`
}

// SettingsConfig holds tool-wide defaults.
type SettingsConfig struct {
	Links     string `toml:"links"`
	StateDir  string `toml:"state_dir"`
	Bootstrap string `toml:"bootstrap"`
	ConfigDir string `toml:"config_dir"`
}

func (u UpdateConfig) SystemEnabled() bool    { return u.System == nil || *u.System }
func (u UpdateConfig) AUREnabled() bool       { return u.AUR == nil || *u.AUR }
func (u UpdateConfig) BootstrapEnabled() bool { return u.Bootstrap == nil || *u.Bootstrap }

// Load parses path, applying defaults for unset paths.
func Load(path string) (*Config, error) {
	var c Config
	md, err := toml.DecodeFile(path, &c)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if unknown := md.Undecoded(); len(unknown) > 0 {
		keys := make([]string, len(unknown))
		for i, k := range unknown {
			keys[i] = k.String()
		}
		return nil, fmt.Errorf("unknown keys in %s: %v", path, keys)
	}
	if c.Packages.Groups == nil {
		c.Packages.Groups = map[string][]string{}
	}
	if c.Packages.AURGroups == nil {
		c.Packages.AURGroups = map[string][]string{}
	}
	if c.Updaters == nil {
		c.Updaters = map[string]UpdaterConfig{}
	}
	for _, d := range []*DistroPackages{c.Packages.Arch, c.Packages.Ubuntu, c.Packages.Windows} {
		if d != nil && d.Groups == nil {
			d.Groups = map[string][]string{}
		}
		if d != nil && d.AURGroups == nil {
			d.AURGroups = map[string][]string{}
		}
	}
	return &c, nil
}

// SelectHost returns the hostname (or DOT_PROFILE) used for overlays.
func SelectHost() string {
	if p := os.Getenv("DOT_PROFILE"); p != "" {
		return p
	}
	h, err := os.Hostname()
	if err != nil {
		return ""
	}
	return h
}

// ResolvePackages returns the native and AUR package lists without distro
// overlays. It is kept for callers that only understand Arch.
func (c *Config) ResolvePackages(host string) (official, aur []string, err error) {
	official, aur, err = c.ResolvePackagesFor(host, "", "")
	return
}

// ResolvePackagesFor returns official and AUR packages after applying the
// distro overlay, the edition group, and the host overlay.
func (c *Config) ResolvePackagesFor(host, distro, edition string) (official, aur []string, err error) {
	official = append(official, c.Packages.Official...)
	aur = append(aur, c.Packages.AUR...)

	if dp := c.distroPackages(distro); dp != nil {
		official = append(official, dp.Official...)
		aur = append(aur, dp.AUR...)
	}

	// A group named after the edition (desktop/server) is included
	// automatically when it exists.
	if edition != "" {
		gOfficial, gAUR := c.groupPackages(edition, distro)
		official = append(official, gOfficial...)
		aur = append(aur, gAUR...)
	}

	if h, ok := c.Host[host]; ok {
		official = append(official, h.Official...)
		official = append(official, h.Packages...)
		aur = append(aur, h.AUR...)
		for _, g := range h.Groups {
			gOfficial, gAUR, ok := c.lookupGroups(g, distro)
			if !ok {
				return nil, nil, fmt.Errorf("host %q references unknown package group %q", host, g)
			}
			official = append(official, gOfficial...)
			aur = append(aur, gAUR...)
		}
	}

	// AUR only exists on Arch. Silently drop it on Ubuntu and Windows so a
	// shared config stays valid.
	if distro == "ubuntu" || distro == "windows" {
		aur = nil
	}
	return unique(official), unique(aur), nil
}

// ExpandGroups returns official and AUR packages belonging to the named
// groups. Groups are looked up in the generic list and the distro overlay. The
// distro argument is optional for backwards compatibility.
func (c *Config) ExpandGroups(groups []string, distros ...string) (official, aur []string, err error) {
	distro := ""
	if len(distros) > 0 {
		distro = distros[0]
	}
	for _, g := range groups {
		gOfficial, gAUR, ok := c.lookupGroups(g, distro)
		if !ok {
			return nil, nil, fmt.Errorf("unknown package group %q", g)
		}
		official = append(official, gOfficial...)
		aur = append(aur, gAUR...)
	}
	if distro == "ubuntu" || distro == "windows" {
		aur = nil
	}
	return unique(official), unique(aur), nil
}

// RepoNames returns managed repository names in stable order.
func (c *Config) RepoNames() []string {
	names := make([]string, 0, len(c.Repos))
	for n := range c.Repos {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// BuildNames returns managed build names in stable order.
func (c *Config) BuildNames() []string {
	names := make([]string, 0, len(c.Build))
	for n := range c.Build {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// InstallerNames returns managed installer names in stable order.
func (c *Config) InstallerNames() []string {
	names := make([]string, 0, len(c.Installers))
	for n := range c.Installers {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// UpdaterNames returns configured updater names in stable order.
func (c *Config) UpdaterNames() []string {
	names := make([]string, 0, len(c.Updaters))
	for n := range c.Updaters {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// LoadLinks reads a standalone link manifest. TOML uses [[links]] tables;
// JSON is the legacy array format.
func LoadLinks(path string) ([]LinkConfig, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		var links []LinkConfig
		if err := json.Unmarshal(b, &links); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		return links, nil
	default:
		var file struct {
			Links []LinkConfig `toml:"links"`
		}
		md, err := toml.DecodeFile(path, &file)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		if unknown := md.Undecoded(); len(unknown) > 0 {
			keys := make([]string, len(unknown))
			for i, k := range unknown {
				keys[i] = k.String()
			}
			return nil, fmt.Errorf("unknown keys in %s: %v", path, keys)
		}
		return file.Links, nil
	}
}

// RepoDest returns the expanded destination for a repo.
func (r RepoConfig) RepoDest() (string, error) {
	return ExpandHome(r.Dest)
}

func (c *Config) distroPackages(distro string) *DistroPackages {
	switch distro {
	case "arch":
		return c.Packages.Arch
	case "ubuntu":
		return c.Packages.Ubuntu
	case "windows":
		return c.Packages.Windows
	default:
		return nil
	}
}

func (c *Config) groupPackages(group, distro string) (official, aur []string) {
	official, aur, _ = c.lookupGroups(group, distro)
	return official, aur
}

func (c *Config) lookupGroups(group, distro string) (official, aur []string, found bool) {
	if pkgs, ok := c.Packages.Groups[group]; ok {
		official = append(official, pkgs...)
		found = true
	}
	if pkgs, ok := c.Packages.AURGroups[group]; ok {
		aur = append(aur, pkgs...)
		found = true
	}
	if dp := c.distroPackages(distro); dp != nil {
		if pkgs, ok := dp.Groups[group]; ok {
			official = append(official, pkgs...)
			found = true
		}
		if pkgs, ok := dp.AURGroups[group]; ok {
			aur = append(aur, pkgs...)
			found = true
		}
	}
	return official, aur, found
}

// ExpandHome expands a leading ~ and environment variables.
func ExpandHome(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	path = os.ExpandEnv(path)
	if path == "~" || len(path) > 1 && path[0] == '~' && (path[1] == '/' || path[1] == filepath.Separator) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, path[1:])
	}
	return filepath.Clean(path), nil
}

func unique(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
