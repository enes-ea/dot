package cli

import (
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
			names, err := a.Config.RepoOrder()
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			rm := &repo.Manager{Runner: a.Runner, Force: a.Force, FFOnly: true}
			var c collect
			return a.withLock(func() error {
				for _, name := range names {
					cfg := a.Config.Repos[name]
					a.UI.Infof("%s %s", a.UI.Dim("repo"), a.UI.Accent(name))
					err := a.step(&c, func() error {
						info, err := rm.Sync(ctx, name, cfg)
						if err != nil {
							return err
						}
						switch {
						case info.Cloned:
							a.UI.OKf("cloned %s %s", a.UI.Arrow(), info.Path)
						case info.Updated:
							a.UI.OKf("updated %s %s", a.UI.Arrow(), shortSHA(info.Commit))
						case info.UpToDate:
							a.UI.Infof("up to date %s %s", a.UI.Arrow(), a.UI.Dim(shortSHA(info.Commit)))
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

func keyWidth(names []string) int {
	w := 0
	for _, n := range names {
		if len(n) > w {
			w = len(n)
		}
	}
	return w
}
