package cli

import (
	"context"
	"fmt"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/pacman"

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
			ctx := cmd.Context()
			extra, err := a.Config.ExpandGroups(groups)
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

func newPacman(a *App) *pacman.Manager {
	return &pacman.Manager{Runner: a.Runner, Yes: a.Yes}
}

func hostForConfig() string { return config.SelectHost() }

func (a *App) installMissing(ctx context.Context, extra []string) error {
	official, aur, err := a.Config.ResolvePackages(hostForConfig())
	if err != nil {
		return err
	}
	official = append(official, extra...)
	pm := newPacman(a)
	installed, err := pm.Installed(ctx)
	if err != nil {
		return err
	}
	missingOfficial := pacman.Missing(installed, official)
	missingAUR := pacman.Missing(installed, aur)
	if len(missingOfficial) == 0 && len(missingAUR) == 0 {
		fmt.Fprintln(a.Out, "  packages up to date")
		return nil
	}
	if len(missingOfficial) > 0 {
		fmt.Fprintf(a.Out, "  missing official: %v\n", missingOfficial)
	}
	if len(missingAUR) > 0 {
		fmt.Fprintf(a.Out, "  missing aur: %v\n", missingAUR)
	}
	return pm.Install(ctx, missingOfficial, missingAUR)
}
