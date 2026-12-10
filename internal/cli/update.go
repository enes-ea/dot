package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/enes-ea/dot/internal/build"
	"github.com/enes-ea/dot/internal/repo"
	"github.com/enes-ea/dot/internal/system"

	"github.com/spf13/cobra"
)

func newUpdateCmd(a *App) *cobra.Command {
	var (
		noSystem    bool
		noAUR       bool
		noSnap      bool
		noPackages  bool
		noRepos     bool
		noBuild     bool
		noBootstrap bool
	)
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update packages, repositories, builds, and vendor files",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.loadConfig(); err != nil {
				return err
			}
			if err := a.loadState(); err != nil {
				return err
			}
			if err := a.resolvePlatform(); err != nil {
				return err
			}
			ctx := cmd.Context()
			pm := newPkgManager(a)
			rm := &repo.Manager{Runner: a.Runner, Force: a.Force, FFOnly: true}
			bm := &build.Manager{Runner: a.Runner, State: a.State, StatePath: a.StatePath, Force: a.Force}

			_, _, declaredSnap, err := a.Config.ResolvePackagesFor(hostForConfig(), string(a.Distro), a.Edition)
			if err != nil {
				return err
			}
			fmt.Fprintf(a.Out, "platform: %s", a.Distro)
			if a.Edition != "" {
				fmt.Fprintf(a.Out, " (%s)", a.Edition)
			}
			fmt.Fprintln(a.Out)

			var c collect
			return a.withLock(func() error {
				if a.Config.Update.SystemEnabled() && !noSystem {
					a.Runner.Step("system packages")
					if err := a.step(&c, func() error { return pm.UpdateSystem(ctx) }); err != nil {
						return err
					}
				}
				if a.Distro == system.Arch && a.Config.Update.AUREnabled() && !noAUR {
					a.Runner.Step("aur packages")
					if err := a.step(&c, func() error { return pm.UpdateAUR(ctx) }); err != nil {
						return err
					}
				}
				if len(declaredSnap) > 0 && a.Config.Update.SnapEnabled() && !noSnap {
					a.Runner.Step("snap packages")
					if err := a.step(&c, func() error { return pm.UpdateSnap(ctx) }); err != nil {
						return err
					}
				}
				if !noPackages {
					a.Runner.Step("declared packages")
					if err := a.step(&c, func() error { return a.installMissing(ctx, nil) }); err != nil {
						return err
					}
				}
				if !noRepos {
					a.Runner.Step("repositories")
					for _, name := range a.Config.RepoNames() {
						cfg := a.Config.Repos[name]
						fmt.Fprintf(a.Out, "repo %s\n", name)
						err := a.step(&c, func() error {
							info, err := rm.Sync(ctx, name, cfg)
							if err != nil {
								return err
							}
							if info.Updated {
								fmt.Fprintf(a.Out, "  updated → %s\n", shortSHA(info.Commit))
							}
							return nil
						})
						if err != nil && !a.KeepGoing {
							return err
						}
					}
				}
				if !noBuild {
					a.Runner.Step("builds")
					for _, name := range a.Config.BuildNames() {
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
								fmt.Fprintf(a.Out, "build %s: up to date\n", name)
							} else {
								fmt.Fprintf(a.Out, "build %s: done\n", name)
							}
							return nil
						})
						if err != nil && !a.KeepGoing {
							return err
						}
					}
				}
				if !noBootstrap && a.Config.Update.BootstrapEnabled() {
					a.Runner.Step("vendor files")
					if err := a.step(&c, func() error { return a.runBootstrap(ctx) }); err != nil {
						return err
					}
				}
				return c.err()
			})
		},
	}
	f := cmd.Flags()
	f.BoolVar(&noSystem, "no-system", false, "skip the native system update")
	f.BoolVar(&noAUR, "no-aur", false, "skip paru -Sua on Arch")
	f.BoolVar(&noSnap, "no-snap", false, "skip snap refresh on Ubuntu")
	f.BoolVar(&noPackages, "no-packages", false, "skip reconciling declared packages")
	f.BoolVar(&noRepos, "no-repos", false, "skip repository sync")
	f.BoolVar(&noBuild, "no-build", false, "skip builds")
	f.BoolVar(&noBootstrap, "no-bootstrap", false, "skip vendor file bootstrap")
	return cmd
}

func (a *App) runBootstrap(ctx context.Context) error {
	path := a.Config.Settings.Bootstrap
	if path == "" {
		path = a.Root + "/bin/dot-bootstrap"
	}
	expanded, err := expandPath(path)
	if err != nil {
		return err
	}
	if _, err := os.Stat(expanded); err != nil {
		fmt.Fprintf(a.Out, "  %s not found, skipping\n", expanded)
		return nil
	}
	return a.Runner.Command(ctx, expanded)
}
