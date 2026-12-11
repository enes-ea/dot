package cli

import (
	"errors"
	"os"

	"github.com/enes-ea/dot/internal/link"

	"github.com/spf13/cobra"
)

func newPruneCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "prune",
		Short: "Remove deployed links that are no longer in links.json",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			if err := a.loadConfig(); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			configDir, err := a.configDir(home)
			if err != nil {
				return err
			}
			entries, err := a.linkEntries()
			if err != nil {
				return err
			}
			return a.withLock(func() error {
				return link.Prune(link.Options{
					Root:      a.Root,
					Home:      home,
					Config:    configDir,
					Links:     a.LinksPath,
					Inventory: a.inventoryPath(),
					Entries:   entries,
					Mode:      a.LinkMode,
					DryRun:    a.DryRun,
					Out:       a.Out,
					UI:        a.UI,
					Hostname:  hostname(),
					Profile:   os.Getenv("DOT_PROFILE"),
				})
			})
		},
	}
}
