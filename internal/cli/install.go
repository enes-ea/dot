package cli

import (
	"context"
	"fmt"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/installer"
	"github.com/enes-ea/dot/internal/pkgmgr"

	"github.com/spf13/cobra"
)

func newLinkCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "link",
		Short: "Link configs from links.json into ~/.config and $HOME",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.runLink(cmd.Context())
		},
	}
}

func newInstallCmd(a *App) *cobra.Command {
	var groups []string
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Install missing packages declared in dot.toml",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.loadConfig(); err != nil {
				return err
			}
			if err := a.resolvePlatform(); err != nil {
				return err
			}
			ctx := cmd.Context()
			extra, err := a.Config.ExpandGroups(groups, string(a.Distro))
			if err != nil {
				return err
			}
			return a.withLock(func() error {
				if err := a.installMissing(ctx, extra); err != nil {
					return err
				}
				return a.runInstallers(ctx)
			})
		},
	}
	cmd.Flags().StringSliceVar(&groups, "group", nil, "install additional package group(s)")
	return cmd
}

func newPkgManager(a *App) *pkgmgr.Manager {
	return pkgmgr.New(a.Distro, a.Runner, a.Yes)
}

func hostForConfig() string { return config.SelectHost() }

func (a *App) installMissing(ctx context.Context, extra []string) error {
	official, aur, err := a.Config.ResolvePackagesFor(hostForConfig(), string(a.Distro), a.Edition)
	if err != nil {
		return err
	}
	official = append(official, extra...)
	pm := newPkgManager(a)
	installed, err := pm.Installed(ctx)
	if err != nil {
		return err
	}
	missingOfficial := pkgmgr.Missing(installed, official)
	missingAUR := pkgmgr.Missing(installed, aur)
	if len(missingOfficial) == 0 && len(missingAUR) == 0 {
		fmt.Fprintf(a.Out, "  packages up to date (%s)\n", a.Distro)
		return nil
	}
	if len(missingOfficial) > 0 {
		fmt.Fprintf(a.Out, "  missing %s: %v\n", pm.NativeName(), missingOfficial)
	}
	if len(missingAUR) > 0 {
		fmt.Fprintf(a.Out, "  missing aur: %v\n", missingAUR)
	}
	if err := pm.Install(ctx, missingOfficial); err != nil {
		return err
	}
	return pm.InstallAUR(ctx, missingAUR)
}

// runInstallers reconciles declarative third-party install commands.
func (a *App) runInstallers(ctx context.Context) error {
	if len(a.Config.Installers) == 0 {
		return nil
	}
	im := &installer.Manager{Runner: a.Runner, Dir: a.Root}
	var c collect
	for _, name := range a.Config.InstallerNames() {
		cfg := a.Config.Installers[name]
		err := a.step(&c, func() error {
			res, err := im.Reconcile(ctx, name, cfg, a.Force)
			if err != nil {
				return err
			}
			if res.Installed {
				fmt.Fprintf(a.Out, "  installer %s: already installed\n", name)
			} else if a.DryRun {
				fmt.Fprintf(a.Out, "  installer %s: would run\n", name)
			} else {
				fmt.Fprintf(a.Out, "  installer %s: done\n", name)
			}
			return nil
		})
		if err != nil && !a.KeepGoing {
			return err
		}
	}
	return c.err()
}
