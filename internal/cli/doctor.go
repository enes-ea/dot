package cli

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/link"
	"github.com/enes-ea/dot/internal/system"

	"github.com/spf13/cobra"
)

func newDoctorCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check dependencies, config, and deployed links",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			u := a.UI
			problems := 0
			ok := func(format string, args ...any) { u.OKf(format, args...) }
			warn := func(format string, args ...any) {
				problems++
				u.Warnf(format, args...)
			}

			u.Println(u.Section("environment"))
			if err := a.resolvePlatform(); err != nil {
				warn("%v", err)
			} else {
				platform := string(a.Distro)
				if a.Edition != "" {
					platform += " · " + a.Edition
				}
				u.Infof("distro: %s", u.Accent(platform))
			}

			native := "pacman"
			switch a.Distro {
			case system.Ubuntu:
				native = "apt-get"
			case system.Windows:
				native = "scoop"
			}
			for _, bin := range []string{native, "git"} {
				if _, err := exec.LookPath(bin); err != nil {
					warn("%s not found in PATH", bin)
				} else {
					ok("%s found", bin)
				}
			}
			if a.Distro == system.Ubuntu {
				if _, err := exec.LookPath("dpkg-query"); err != nil {
					warn("dpkg-query not found in PATH")
				} else {
					ok("dpkg-query found")
				}
			}
			if a.Distro != system.Windows && !system.IsRoot() {
				if _, err := exec.LookPath("sudo"); err != nil {
					warn("sudo not found (needed for package operations)")
				}
			}
			if _, err := os.Stat(a.Root); err != nil {
				warn("dotfiles root missing: %s", a.Root)
			} else {
				ok("dotfiles root: %s", a.Root)
			}

			u.Heading("config")
			if err := a.loadConfig(); err != nil {
				warn("%v", err)
			} else {
				official, aur, err := a.Config.ResolvePackagesFor(config.SelectHost(), string(a.Distro), a.Edition)
				if err != nil {
					warn("%v", err)
				} else {
					ok("%d native, %d aur package(s) for host %q", len(official), len(aur), config.SelectHost())
					if len(aur) > 0 {
						if _, err := exec.LookPath("paru"); err != nil {
							warn("paru not found but AUR packages are declared")
						} else {
							ok("paru found for AUR packages")
						}
					}
				}
				for _, name := range a.Config.InstallerNames() {
					cfg := a.Config.Installers[name]
					if cfg.Check == "" || cfg.Run == "" {
						warn("installer %q needs both check and run", name)
					} else {
						ok("installer %q configured", name)
					}
				}
			}

			u.Heading("links")
			entries, err := link.Load(a.LinksPath)
			if err != nil {
				warn("%v", err)
			} else {
				home, _ := os.UserHomeDir()
				configDir, err := a.configDir(home)
				if err != nil {
					configDir = filepath.Join(home, ".config")
				}
				bad := 0
				for _, e := range entries {
					if e.Glob != "" {
						continue
					}
					base := configDir
					if e.Root == "home" {
						base = home
					}
					target := filepath.Join(a.Root, e.Src)
					dst := filepath.Join(base, e.Dst)
					got, err := os.Readlink(dst)
					if err != nil || got != target {
						bad++
					}
				}
				if bad == 0 {
					ok("%d link(s) deployed", len(entries))
				} else {
					warn("%d of %d link(s) missing or pointing elsewhere (run dot link)", bad, len(entries))
				}
			}

			if problems == 0 {
				u.Printf("\n")
				u.Success("✓ all checks passed")
			}
			return nil
		},
	}
}
