// Package config loads dot.toml and resolves host-specific package sets.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/BurntSushi/toml"
)

// Config is the root of dot.toml.
type Config struct {
	Packages PackagesConfig         `toml:"packages"`
	Host     map[string]HostConfig  `toml:"host"`
	Repos    map[string]RepoConfig  `toml:"repos"`
	Build    map[string]BuildConfig `toml:"build"`
	Update   UpdateConfig           `toml:"update"`
	Settings SettingsConfig         `toml:"settings"`
}

// PackagesConfig declares packages and named package groups.
type PackagesConfig struct {
	Official []string            `toml:"official"`
	AUR      []string            `toml:"aur"`
	Groups   map[string][]string `toml:"groups"`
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
	URL    string `toml:"url"`
	Dest   string `toml:"dest"`
	Branch string `toml:"branch"`
}

// BuildConfig describes how to build and install one repository.
type BuildConfig struct {
	Repo    string            `toml:"repo"`
	Dir     string            `toml:"dir"`
	Cmd     string            `toml:"cmd"`
	Install string            `toml:"install"`
	Env     map[string]string `toml:"env"`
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

// ResolvePackages returns the official and AUR package lists, expanded with
// groups and the host overlay for host.
func (c *Config) ResolvePackages(host string) (official, aur []string, err error) {
	o := append([]string(nil), c.Packages.Official...)
	a := append([]string(nil), c.Packages.AUR...)

	if h, ok := c.Host[host]; ok {
		o = append(o, h.Official...)
		o = append(o, h.Packages...)
		a = append(a, h.AUR...)
		for _, g := range h.Groups {
			pkgs, ok := c.Packages.Groups[g]
			if !ok {
				return nil, nil, fmt.Errorf("host %q references unknown package group %q", host, g)
			}
			o = append(o, pkgs...)
		}
	}

	o = unique(o)
	a = unique(a)
	return o, a, nil
}

// ExpandGroups returns all packages belonging to the named groups.
func (c *Config) ExpandGroups(groups []string) ([]string, error) {
	var out []string
	for _, g := range groups {
		pkgs, ok := c.Packages.Groups[g]
		if !ok {
			return nil, fmt.Errorf("unknown package group %q", g)
		}
		for _, p := range pkgs {
			out = append(out, p)
		}
	}
	return unique(out), nil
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

// RepoDest returns the expanded destination for a repo.
func (r RepoConfig) RepoDest() (string, error) {
	return ExpandHome(r.Dest)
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
