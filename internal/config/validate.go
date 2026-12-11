package config

import (
	"fmt"
	"strings"

	"github.com/enes-ea/dot/internal/shell"
)

// Validate checks cross-references and required fields. It returns one error
// listing every problem found.
func (c *Config) Validate() error {
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	for name, r := range c.Repos {
		if r.URL == "" {
			add("repo %q has no url", name)
		}
		if r.Dest == "" {
			add("repo %q has no dest", name)
		}
	}
	if _, err := c.RepoOrder(); err != nil {
		add("%v", err)
	}

	for name, b := range c.Build {
		if b.Cmd == "" && b.Install == "" {
			add("build %q has no cmd or install", name)
		}
		if b.Repo != "" {
			if _, ok := c.Repos[b.Repo]; !ok {
				add("build %q references unknown repo %q", name, b.Repo)
			}
		}
	}
	if _, err := c.BuildOrder(); err != nil {
		add("%v", err)
	}

	for name, inst := range c.Installers {
		if inst.Check == "" {
			add("installer %q has no check", name)
		}
		if inst.Run == "" {
			add("installer %q has no run", name)
		}
		if inst.Shell != "" {
			if _, err := shell.Parse(inst.Shell); err != nil {
				add("installer %q: %v", name, err)
			}
		}
	}

	for name, up := range c.Updaters {
		if up.Run == "" {
			add("updater %q has no run", name)
		}
		if up.Shell != "" {
			if _, err := shell.Parse(up.Shell); err != nil {
				add("updater %q: %v", name, err)
			}
		}
	}

	linkTargets := map[string]string{}
	for i, l := range c.Links {
		label := fmt.Sprintf("link %d", i+1)
		if l.Src == "" {
			add("%s has no src", label)
		}
		if l.Dst == "" {
			add("%s has no dst", label)
		}
		switch l.Root {
		case "", "config", "home":
		default:
			add("%s has unknown root %q (use home, config, or omit)", label, l.Root)
		}
		switch l.Type {
		case "", "auto", "file", "dir":
		default:
			add("%s has unknown type %q (use file, dir, or auto)", label, l.Type)
		}
		if strings.Contains(l.Dst, "*") && !strings.Contains(l.Src, "*") {
			add("%s has a wildcard in dst but not in src", label)
		}
		if l.Glob == "" && l.Dst != "" && !strings.Contains(l.Dst, "*") {
			key := l.Root + "\x00" + l.Dst
			if prev, ok := linkTargets[key]; ok {
				add("%s duplicates destination %q from %s", label, l.Dst, prev)
			} else {
				linkTargets[key] = label
			}
		}
	}

	for host, h := range c.Host {
		for _, group := range h.Groups {
			found := false
			for _, distro := range []string{"", "arch", "ubuntu", "windows"} {
				if _, _, ok := c.lookupGroups(group, distro); ok {
					found = true
					break
				}
			}
			if !found {
				add("host %q references unknown package group %q", host, group)
			}
		}
	}

	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("config problems:\n  - %s", strings.Join(problems, "\n  - "))
}
