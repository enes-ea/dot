package cli

import (
	"context"
	"fmt"
	"strings"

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
	var only []string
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
			if len(only) > 0 && len(groups) > 0 {
				return fmt.Errorf("--only and --group are mutually exclusive")
			}
			ctx := cmd.Context()
			if len(only) > 0 {
				official, aur, err := a.Config.ExpandGroups(only, string(a.Distro))
				if err != nil {
					return err
				}
				return a.withLock(func() error {
					if err := a.installPackages(ctx, official, aur); err != nil {
						return err
					}
					return a.runInstallers(ctx)
				})
			}
			extraOfficial, extraAUR, err := a.Config.ExpandGroups(groups, string(a.Distro))
			if err != nil {
				return err
			}
			return a.withLock(func() error {
				if err := a.installMissing(ctx, extraOfficial, extraAUR); err != nil {
					return err
				}
				return a.runInstallers(ctx)
			})
		},
	}
	cmd.Flags().StringSliceVar(&groups, "group", nil, "add package group(s) to the normal install set")
	cmd.Flags().StringSliceVar(&only, "only", nil, "install only these package group(s)")
	groupsCompletion := cobra.FixedCompletions([]string{"deps", "tools", "dev", "desktop", "server"}, cobra.ShellCompDirectiveNoFileComp)
	_ = cmd.RegisterFlagCompletionFunc("group", groupsCompletion)
	_ = cmd.RegisterFlagCompletionFunc("only", groupsCompletion)
	return cmd
}

func newPkgManager(a *App) *pkgmgr.Manager {
	return pkgmgr.New(a.Distro, a.Runner, a.Yes)
}

func hostForConfig() string { return config.SelectHost() }

func (a *App) installMissing(ctx context.Context, extraOfficial, extraAUR []string) error {
	official, aur, err := a.Config.ResolvePackagesFor(hostForConfig(), string(a.Distro), a.Edition)
	if err != nil {
		return err
	}
	official = append(official, extraOfficial...)
	aur = append(aur, extraAUR...)
	return a.installPackages(ctx, official, aur)
}

func (a *App) installPackages(ctx context.Context, official, aur []string) error {
	pm := newPkgManager(a)
	installed, err := pm.Installed(ctx)
	if err != nil {
		return err
	}
	missingOfficial := pkgmgr.Missing(installed, official)
	missingAUR := pkgmgr.Missing(installed, aur)
	if len(missingOfficial) == 0 && len(missingAUR) == 0 {
		a.UI.OKf("packages up to date (%s)", a.Distro)
		return nil
	}
	if len(missingOfficial) > 0 {
		a.UI.Warnf("missing %s: %s", pm.NativeName(), strings.Join(missingOfficial, ", "))
	}
	if len(missingAUR) > 0 {
		a.UI.Warnf("missing aur: %s", strings.Join(missingAUR, ", "))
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
				a.UI.Infof("installer %s %s", name, a.UI.Dim("(already installed)"))
			} else if a.DryRun {
				a.UI.Bulletf("installer %s: would run", name)
			} else {
				a.UI.OKf("installer %s: done", name)
			}
			return nil
		})
		if err != nil && !a.KeepGoing {
			return err
		}
	}
	return c.err()
}
