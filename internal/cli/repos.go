package cli

import (
	"fmt"

	"github.com/enes-ea/dot/internal/repo"

	"github.com/spf13/cobra"
)

func newReposCmd(a *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "repos",
		Short: "Clone missing repositories and fast-forward managed ones",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.loadConfig(); err != nil {
				return err
			}
			ctx := cmd.Context()
			rm := &repo.Manager{Runner: a.Runner, Force: a.Force, FFOnly: true}
			var c collect
			return a.withLock(func() error {
				for _, name := range a.Config.RepoNames() {
					cfg := a.Config.Repos[name]
					fmt.Fprintf(a.Out, "repo %s\n", name)
					err := a.step(&c, func() error {
						info, err := rm.Sync(ctx, name, cfg)
						if err != nil {
							return err
						}
						switch {
						case info.Cloned:
							fmt.Fprintf(a.Out, "  cloned → %s\n", info.Path)
						case info.Updated:
							fmt.Fprintf(a.Out, "  updated → %s\n", shortSHA(info.Commit))
						case info.UpToDate:
							fmt.Fprintf(a.Out, "  up to date → %s\n", shortSHA(info.Commit))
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

func shortSHA(s string) string {
	if len(s) > 7 {
		return s[:7]
	}
	return s
}
