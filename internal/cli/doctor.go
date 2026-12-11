package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/link"
	"github.com/enes-ea/dot/internal/system"
	"github.com/enes-ea/dot/internal/updater"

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

			if a.Config != nil {
				if names := a.Config.UpdaterNames(); len(names) > 0 {
					u.Heading("updaters")
					um := &updater.Manager{Runner: a.Runner}
					for _, name := range names {
						cfg := a.Config.Updaters[name]
						available, _ := um.Available(cmd.Context(), cfg)
						if available {
							ok("%s found", name)
						} else {
							msg := name + ": missing"
							if cfg.Hint != "" {
								msg += " — " + cfg.Hint
							}
							if cfg.Required {
								warn("%s", msg)
							} else {
								u.Warnf("%s", msg)
							}
						}
						if a.Verbose {
							if cfg.Check != "" {
								u.Dimf("check: %s", cfg.Check)
							}
							u.Dimf("run: %s", cfg.Run)
						}
					}
				}
			}

			u.Heading("links")
			entries, err := a.linkEntries()
			if err != nil {
				warn("%v", err)
			} else {
				home, _ := os.UserHomeDir()
				configDir, err := a.configDir(home)
				if err != nil {
					configDir = filepath.Join(home, ".config")
				}
				paths, err := link.ExpectedPaths(link.Options{
					Root: a.Root, Home: home, Config: configDir,
					Entries: entries, Out: a.Out, UI: a.UI,
				})
				if err != nil {
					warn("%v", err)
				} else {
					bad := 0
					for _, path := range paths {
						target, err := os.Readlink(path)
						if err != nil || !insideRoot(a.Root, target) {
							bad++
						}
					}
					if bad == 0 {
						ok("%d link(s) deployed", len(paths))
					} else {
						warn("%d of %d link(s) missing or pointing elsewhere (run dot link)", bad, len(paths))
					}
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

func insideRoot(root, path string) bool {
	root = filepath.Clean(root)
	path = filepath.Clean(path)
	return path == root || strings.HasPrefix(path, root+string(filepath.Separator))
}
