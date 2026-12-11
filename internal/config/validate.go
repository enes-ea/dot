package config

import (
	"fmt"
	"strings"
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
