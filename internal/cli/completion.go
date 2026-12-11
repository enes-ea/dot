package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func newCompletionCmd(root *cobra.Command, a *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "completion",
		Short: "Generate or install shell completion",
		Long: `Generate completion scripts, or install them into the standard
user directory for your shell.

Examples:
  dot completion fish > ~/.config/fish/completions/dot.fish
  dot completion install fish
  dot completion install`,
	}

	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		shell := shell
		cmd.AddCommand(&cobra.Command{
			Use:   shell,
			Short: "Print the " + shell + " completion script",
			Args:  cobra.NoArgs,
			RunE: func(c *cobra.Command, _ []string) error {
				return writeCompletion(root, shell, c.OutOrStdout())
			},
		})
	}

	cmd.AddCommand(&cobra.Command{
		Use:       "install [shell]",
		Short:     "Install completion for the current or given shell",
		Args:      cobra.MaximumNArgs(1),
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		RunE: func(_ *cobra.Command, args []string) error {
			shell := detectShell()
			if len(args) > 0 {
				shell = args[0]
			}
			path, err := completionPath(shell)
			if err != nil {
				return err
			}
			if a.DryRun {
				a.UI.Infof("would write %s completion to %s", shell, prettyPath(path))
				return nil
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			f, err := os.Create(path)
			if err != nil {
				return err
			}
			defer f.Close()
			if err := writeCompletion(root, shell, f); err != nil {
				return err
			}
			a.UI.OKf("installed %s completion → %s", shell, prettyPath(path))
			return nil
		},
	})
	return cmd
}

func writeCompletion(root *cobra.Command, shell string, w io.Writer) error {
	switch shell {
	case "bash":
		return root.GenBashCompletionV2(w, true)
	case "zsh":
		return root.GenZshCompletion(w)
	case "fish":
		return root.GenFishCompletion(w, true)
	case "powershell":
		return root.GenPowerShellCompletionWithDesc(w)
	default:
		return fmt.Errorf("unsupported shell %q (use bash, zsh, fish, or powershell)", shell)
	}
}

func completionPath(shell string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch shell {
	case "fish":
		return filepath.Join(home, ".config", "fish", "completions", "dot.fish"), nil
	case "bash":
		return filepath.Join(home, ".local", "share", "bash-completion", "completions", "dot"), nil
	case "zsh":
		return filepath.Join(home, ".local", "share", "zsh", "site-functions", "_dot"), nil
	default:
		return "", fmt.Errorf("automatic install is not supported for %q; use `dot completion %s` and source it", shell, shell)
	}
}

func detectShell() string {
	shell := filepath.Base(os.Getenv("SHELL"))
	switch shell {
	case "bash", "zsh", "fish", "pwsh", "powershell":
		return shell
	default:
		return "fish"
	}
}

func prettyPath(path string) string {
	home, err := os.UserHomeDir()
	if err == nil {
		if rel, err := filepath.Rel(home, path); err == nil && rel != ".." && !filepath.IsAbs(rel) {
			return "~/" + rel
		}
	}
	return path
}
