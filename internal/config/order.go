package config

import (
	"fmt"
	"sort"
)

// RepoOrder returns repositories ordered so that dependencies come before the
// repositories that depend on them.
func (c *Config) RepoOrder() ([]string, error) {
	deps := make(map[string][]string, len(c.Repos))
	for name, r := range c.Repos {
		deps[name] = r.DependsOn
	}
	return dependencyOrder(c.RepoNames(), deps, "repo")
}

// BuildOrder returns builds ordered so that dependencies come before the
// builds that depend on them.
func (c *Config) BuildOrder() ([]string, error) {
	deps := make(map[string][]string, len(c.Build))
	for name, b := range c.Build {
		deps[name] = b.DependsOn
	}
	return dependencyOrder(c.BuildNames(), deps, "build")
}

// dependencyOrder topologically sorts names. Ties are resolved
// alphabetically so output is stable across runs.
func dependencyOrder(names []string, deps map[string][]string, kind string) ([]string, error) {
	known := make(map[string]struct{}, len(names))
	for _, n := range names {
		known[n] = struct{}{}
	}
	remaining := make(map[string][]string, len(deps))
	for name, list := range deps {
		for _, d := range list {
			if _, ok := known[d]; !ok {
				return nil, fmt.Errorf("%s %q depends on unknown %s %q", kind, name, kind, d)
			}
		}
		remaining[name] = append([]string(nil), list...)
	}

	pending := append([]string(nil), names...)
	sort.Strings(pending)
	out := make([]string, 0, len(names))
	for len(pending) > 0 {
		pick := -1
		for i, name := range pending {
			if len(remaining[name]) == 0 {
				pick = i
				break
			}
		}
		if pick < 0 {
			cycle := append([]string(nil), pending...)
			sort.Strings(cycle)
			return nil, fmt.Errorf("dependency cycle among %ss: %v", kind, cycle)
		}
		name := pending[pick]
		pending = append(pending[:pick], pending[pick+1:]...)
		out = append(out, name)
		delete(remaining, name)
		removeDep(remaining, name)
	}
	return out, nil
}

// removeDep removes dep from every dependency list, used after a node is
// processed.
func removeDep(deps map[string][]string, dep string) {
	for name, list := range deps {
		filtered := list[:0]
		for _, d := range list {
			if d != dep {
				filtered = append(filtered, d)
			}
		}
		deps[name] = filtered
	}
}
