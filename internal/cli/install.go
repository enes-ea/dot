package cli

import (
	"context"
	"fmt"

	"github.com/enes-ea/dot/internal/config"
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
				return a.installMissing(ctx, extra)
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
	official, aur, snap, err := a.Config.ResolvePackagesFor(hostForConfig(), string(a.Distro), a.Edition)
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
	var missingSnap []string
	if len(snap) > 0 {
		snapInstalled, err := pm.InstalledSnap(ctx)
		if err != nil {
			return fmt.Errorf("query snap packages: %w", err)
		}
		missingSnap = pkgmgr.Missing(snapInstalled, snap)
	}
	if len(missingOfficial) == 0 && len(missingAUR) == 0 && len(missingSnap) == 0 {
		fmt.Fprintf(a.Out, "  packages up to date (%s)\n", a.Distro)
		return nil
	}
	if len(missingOfficial) > 0 {
		fmt.Fprintf(a.Out, "  missing %s: %v\n", pm.NativeName(), missingOfficial)
	}
	if len(missingAUR) > 0 {
		fmt.Fprintf(a.Out, "  missing aur: %v\n", missingAUR)
	}
	if len(missingSnap) > 0 {
		fmt.Fprintf(a.Out, "  missing snap: %v\n", missingSnap)
	}
	if err := pm.Install(ctx, missingOfficial); err != nil {
		return err
	}
	if err := pm.InstallAUR(ctx, missingAUR); err != nil {
		return err
	}
	return pm.InstallSnap(ctx, missingSnap)
}
