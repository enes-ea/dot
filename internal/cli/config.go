package cli

import (
	"github.com/spf13/cobra"
)

func newConfigCmd(a *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect and validate dot.toml",
		Args:  cobra.NoArgs,
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "check",
		Short: "Validate dot.toml cross-references",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := a.loadConfig(); err != nil {
				return err
			}
			if err := a.Config.Validate(); err != nil {
				a.UI.Errf("%v", err)
				return err
			}
			a.UI.OKf("config ok: %s", a.ConfigPath)
			return nil
		},
	})
	return cmd
}
