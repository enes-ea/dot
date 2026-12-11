package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/enes-ea/dot/internal/build"
	"github.com/enes-ea/dot/internal/repo"
	"github.com/enes-ea/dot/internal/system"
	"github.com/enes-ea/dot/internal/updater"

	"github.com/spf13/cobra"
)

func newUpdateCmd(a *App) *cobra.Command {
	var (
		noSystem     bool
		noAUR        bool
		noPackages   bool
		noInstallers bool
		noUpdaters   bool
		noRepos      bool
		noBuild      bool
		noBootstrap  bool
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
			repoNames, err := a.Config.RepoOrder()
			if err != nil {
				return err
			}
			buildNames, err := a.Config.BuildOrder()
			if err != nil {
				return err
			}
			pm := newPkgManager(a)
			rm := &repo.Manager{Runner: a.Runner, Force: a.Force, FFOnly: true}
			bm := &build.Manager{Runner: a.Runner, State: a.State, StatePath: a.StatePath, Force: a.Force}
			um := &updater.Manager{Runner: a.Runner}

			_, _, err = a.Config.ResolvePackagesFor(hostForConfig(), string(a.Distro), a.Edition)
			if err != nil {
				return err
			}
			platform := string(a.Distro)
			if a.Edition != "" {
				platform += " · " + a.Edition
			}
			a.UI.Printf("%s  %s\n", a.UI.Dim("platform"), a.UI.Accent(platform))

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
				if !noPackages {
					a.Runner.Step("declared packages")
					if err := a.step(&c, func() error { return a.installMissing(ctx, nil, nil) }); err != nil {
						return err
					}
				}
				if !noInstallers {
					a.Runner.Step("installers")
					if err := a.step(&c, func() error { return a.runInstallers(ctx) }); err != nil {
						return err
					}
				}
				if !noUpdaters {
					if names := a.Config.UpdaterNames(); len(names) > 0 {
						a.Runner.Step("updaters")
						for _, name := range names {
							cfg := a.Config.Updaters[name]
							ok, err := um.Available(ctx, cfg)
							if err != nil {
								return err
							}
							if !ok {
								hint := ""
								if cfg.Hint != "" {
									hint = " — " + cfg.Hint
								}
								if cfg.Required {
									err := fmt.Errorf("required updater %q is unavailable%s", name, hint)
									if a.step(&c, func() error { return err }) != nil {
										return err
									}
									continue
								}
								a.UI.Warnf("%s: missing%s", name, hint)
								continue
							}
							err = a.step(&c, func() error { return um.Run(ctx, name, cfg) })
							if err != nil && !a.KeepGoing {
								return err
							}
						}
					}
				}
				if !noRepos {
					a.Runner.Step("repositories")
					for _, name := range repoNames {
						cfg := a.Config.Repos[name]
						a.UI.Infof("%s %s", a.UI.Dim("repo"), a.UI.Accent(name))
						err := a.step(&c, func() error {
							info, err := rm.Sync(ctx, name, cfg)
							if err != nil {
								return err
							}
							if info.Updated {
								a.UI.OKf("updated %s %s", a.UI.Arrow(), shortSHA(info.Commit))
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
					for _, name := range buildNames {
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
								a.UI.OKf("build %s: up to date", name)
							} else {
								a.UI.OKf("build %s: done", name)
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
	f.BoolVar(&noPackages, "no-packages", false, "skip reconciling declared packages")
	f.BoolVar(&noInstallers, "no-installers", false, "skip third-party installers")
	f.BoolVar(&noUpdaters, "no-updaters", false, "skip toolchain and tool updaters")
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
		a.UI.Warnf("%s not found, skipping", expanded)
		return nil
	}
	return a.Runner.Command(ctx, expanded)
}
