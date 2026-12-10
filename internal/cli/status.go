package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/installer"
	"github.com/enes-ea/dot/internal/pkgmgr"

	"github.com/spf13/cobra"
)

func newStatusCmd(a *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show missing packages, repository state, and stale builds",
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
			official, aur, err := a.Config.ResolvePackagesFor(hostForConfig(), string(a.Distro), a.Edition)
			if err != nil {
				return err
			}
			pm := newPkgManager(a)
			installed, err := pm.Installed(ctx)
			if err != nil {
				return err
			}
			missingOfficial := pkgmgr.Missing(installed, official)
			missingAUR := pkgmgr.Missing(installed, aur)

			fmt.Fprintf(a.Out, "platform: %s", a.Distro)
			if a.Edition != "" {
				fmt.Fprintf(a.Out, " (%s)", a.Edition)
			}
			fmt.Fprintln(a.Out)

			fmt.Fprintln(a.Out, "packages")
			if len(missingOfficial) == 0 && len(missingAUR) == 0 {
				fmt.Fprintf(a.Out, "  ok (%d installed)\n", len(official)+len(aur))
			}
			if len(missingOfficial) > 0 {
				fmt.Fprintf(a.Out, "  missing %s: %v\n", pm.NativeName(), missingOfficial)
			}
			if len(missingAUR) > 0 {
				fmt.Fprintf(a.Out, "  missing aur: %v\n", missingAUR)
			}

			if names := a.Config.InstallerNames(); len(names) > 0 {
				fmt.Fprintln(a.Out, "installers")
				im := &installer.Manager{Runner: a.Runner, Dir: a.Root}
				for _, name := range names {
					ok, err := im.Installed(ctx, name, a.Config.Installers[name])
					switch {
					case err != nil:
						fmt.Fprintf(a.Out, "  %s: error: %v\n", name, err)
					case ok:
						fmt.Fprintf(a.Out, "  %s: ok\n", name)
					default:
						fmt.Fprintf(a.Out, "  %s: missing\n", name)
					}
				}
			}

			fmt.Fprintln(a.Out, "repositories")
			if len(a.Config.Repos) == 0 {
				fmt.Fprintln(a.Out, "  none configured")
			}
			for _, name := range a.Config.RepoNames() {
				cfg := a.Config.Repos[name]
				dest, err := cfg.RepoDest()
				if err != nil {
					fmt.Fprintf(a.Out, "  %s: error: %v\n", name, err)
					continue
				}
				if _, err := os.Stat(dest); err != nil {
					fmt.Fprintf(a.Out, "  %s: not cloned (%s)\n", name, dest)
					continue
				}
				dirty := ""
				if out, err := a.Runner.Output(ctx, dest, "git", "status", "--porcelain"); err == nil && strings.TrimSpace(out) != "" {
					dirty = ", dirty"
				}
				head, _ := a.Runner.Output(ctx, dest, "git", "rev-parse", "--short", "HEAD")
				stale := ""
				if st := a.State.Get(name); st.BuiltCommit != "" && st.BuiltCommit != fullSHA(ctx, a, dest) {
					stale = ", build stale"
				}
				fmt.Fprintf(a.Out, "  %s: %s%s%s\n", name, strings.TrimSpace(head), dirty, stale)
			}

			fmt.Fprintln(a.Out, "builds")
			if len(a.Config.Build) == 0 {
				fmt.Fprintln(a.Out, "  none configured")
			}
			for _, name := range a.Config.BuildNames() {
				cfg := a.Config.Build[name]
				dir, err := config.ExpandHome(cfg.Dir)
				if err != nil {
					fmt.Fprintf(a.Out, "  %s: error: %v\n", name, err)
					continue
				}
				if dir == "" && cfg.Repo != "" {
					if r, ok := a.Config.Repos[cfg.Repo]; ok {
						dir, _ = r.RepoDest()
					}
				}
				head := fullSHA(ctx, a, dir)
				st := a.State.Get(nameKey(name, cfg.Repo))
				if head == "" {
					fmt.Fprintf(a.Out, "  %s: no git revision\n", name)
				} else if st.BuiltCommit == head && st.BuildHash == buildHashFor(cfg) {
					fmt.Fprintf(a.Out, "  %s: ok (%s)\n", name, shortSHA(head))
				} else {
					fmt.Fprintf(a.Out, "  %s: stale (%s)\n", name, shortSHA(head))
				}
			}
			return nil
		},
	}
	return cmd
}

func fullSHA(ctx context.Context, a *App, dir string) string {
	if dir == "" {
		return ""
	}
	out, err := a.Runner.Output(ctx, dir, "git", "rev-parse", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}
