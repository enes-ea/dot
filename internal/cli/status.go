package cli

import (
	"context"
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

			platform := string(a.Distro)
			if a.Edition != "" {
				platform += " · " + a.Edition
			}
			u := a.UI
			u.Printf("%s  %s\n", u.Dim("platform"), u.Accent(platform))

			u.Println(u.Section("packages"))
			if len(missingOfficial) == 0 && len(missingAUR) == 0 {
				u.OKf("%d package(s) installed", len(official)+len(aur))
			}
			if len(missingOfficial) > 0 {
				u.Warnf("missing %s: %s", pm.NativeName(), strings.Join(missingOfficial, ", "))
			}
			if len(missingAUR) > 0 {
				u.Warnf("missing aur: %s", strings.Join(missingAUR, ", "))
			}

			if names := a.Config.InstallerNames(); len(names) > 0 {
				u.Heading("installers")
				im := &installer.Manager{Runner: a.Runner, Dir: a.Root}
				for _, name := range names {
					ok, err := im.Installed(ctx, name, a.Config.Installers[name])
					switch {
					case err != nil:
						u.Errf("%s: %v", name, err)
					case ok:
						u.OKf("%s: ok", name)
					default:
						u.Warnf("%s: missing", name)
					}
				}
			}

			u.Heading("repositories")
			repoNames := a.Config.RepoNames()
			if len(repoNames) == 0 {
				u.Dimf("none configured")
			}
			repoWidth := keyWidth(repoNames)
			for _, name := range repoNames {
				cfg := a.Config.Repos[name]
				dest, err := cfg.RepoDest()
				if err != nil {
					u.Errf("%s: %v", name, err)
					continue
				}
				if _, err := os.Stat(dest); err != nil {
					u.Warnf("%-*s %s", repoWidth, name, "not cloned ("+dest+")")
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
				u.Bulletf("%-*s %s", repoWidth, name, u.Dim(strings.TrimSpace(head)+dirty+stale))
			}

			u.Heading("builds")
			buildNames := a.Config.BuildNames()
			if len(buildNames) == 0 {
				u.Dimf("none configured")
			}
			buildWidth := keyWidth(buildNames)
			for _, name := range buildNames {
				cfg := a.Config.Build[name]
				dir, err := config.ExpandHome(cfg.Dir)
				if err != nil {
					u.Errf("%s: %v", name, err)
					continue
				}
				if dir == "" && cfg.Repo != "" {
					if r, ok := a.Config.Repos[cfg.Repo]; ok {
						dir, _ = r.RepoDest()
					}
				}
				head := fullSHA(ctx, a, dir)
				st := a.State.Get(nameKey(name, cfg.Repo))
				switch {
				case head == "":
					u.Warnf("%-*s %s", buildWidth, name, "no git revision")
				case st.BuiltCommit == head && st.BuildHash == buildHashFor(cfg):
					u.OKf("%-*s %s", buildWidth, name, shortSHA(head))
				default:
					u.Warnf("%-*s %s", buildWidth, name, "stale ("+shortSHA(head)+")")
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
