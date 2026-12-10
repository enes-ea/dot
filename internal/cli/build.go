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
							fmt.Fprintf(a.Out, "build %s: up to date (%s)\n", name, shortSHA(res.Commit))
						} else {
							fmt.Fprintf(a.Out, "build %s: done (%s)\n", name, shortSHA(res.Commit))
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
	if len(args) == 0 {
		return a.Config.BuildNames(), nil
	}
	for _, name := range args {
		if _, ok := a.Config.Build[name]; !ok {
			return nil, fmt.Errorf("unknown build %q", name)
		}
	}
	return args, nil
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
