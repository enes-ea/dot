package cli

import (
	"fmt"

	"github.com/enes-ea/dot/internal/build"
	"github.com/enes-ea/dot/internal/config"

	"github.com/spf13/cobra"
)

func newBuildCmd(a *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "build [name...]",
		Short: "Build and install managed repositories",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.loadConfig(); err != nil {
				return err
			}
			if err := a.loadState(); err != nil {
				return err
			}
			ctx := cmd.Context()
			names, err := a.selectBuilds(args)
			if err != nil {
				return err
			}
			bm := &build.Manager{Runner: a.Runner, State: a.State, StatePath: a.StatePath, Force: a.Force}
			var c collect
			return a.withLock(func() error {
				for _, name := range names {
					cfg := a.Config.Build[name]
					repoPath, err := build.RepoPath(cfg.Repo, a.Config.Repos)
					if err != nil {
						if a.step(&c, func() error { return err }) != nil {
							return err
						}
						continue
					}
					err = a.step(&c, func() error {
						res, err := bm.Run(ctx, name, cfg, repoPath)
						if err != nil {
							return err
						}
						if res.Skipped {
							a.UI.OKf("build %s: up to date (%s)", name, shortSHA(res.Commit))
						} else {
							a.UI.OKf("build %s: done (%s)", name, shortSHA(res.Commit))
						}
						return nil
					})
					if err != nil && !a.KeepGoing {
						return err
					}
				}
				return c.err()
			})
		},
	}
	return cmd
}

func (a *App) selectBuilds(args []string) ([]string, error) {
	order, err := a.Config.BuildOrder()
	if err != nil {
		return nil, err
	}
	if len(args) == 0 {
		return order, nil
	}
	selected := make(map[string]struct{}, len(args))
	var add func(name string) error
	add = func(name string) error {
		cfg, ok := a.Config.Build[name]
		if !ok {
			return fmt.Errorf("unknown build %q", name)
		}
		if _, seen := selected[name]; seen {
			return nil
		}
		selected[name] = struct{}{}
		for _, dep := range cfg.DependsOn {
			if err := add(dep); err != nil {
				return err
			}
		}
		return nil
	}
	for _, name := range args {
		if err := add(name); err != nil {
			return nil, err
		}
	}
	out := make([]string, 0, len(selected))
	for _, name := range order {
		if _, ok := selected[name]; ok {
			out = append(out, name)
		}
	}
	return out, nil
}

func nameKey(name, repo string) string {
	if repo != "" {
		return repo
	}
	return name
}

func buildHashFor(cfg config.BuildConfig) string {
	return build.BuildHash(cfg)
}
