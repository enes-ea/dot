package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/installer"
	"github.com/enes-ea/dot/internal/pkgmgr"

	"github.com/spf13/cobra"
)

type statusReport struct {
	Distro     string            `json:"distro"`
	Edition    string            `json:"edition,omitempty"`
	Platform   string            `json:"platform"`
	Packages   statusPackages    `json:"packages"`
	Installers []statusInstaller `json:"installers,omitempty"`
	Updaters   []string          `json:"updaters,omitempty"`
	Repos      []statusRepo      `json:"repos,omitempty"`
	Builds     []statusBuild     `json:"builds,omitempty"`
	OK         bool              `json:"ok"`
}

type statusPackages struct {
	Native        []string `json:"native"`
	AUR           []string `json:"aur,omitempty"`
	MissingNative []string `json:"missing_native,omitempty"`
	MissingAUR    []string `json:"missing_aur,omitempty"`
}

type statusInstaller struct {
	Name  string `json:"name"`
	State string `json:"state"`
	Error string `json:"error,omitempty"`
}

type statusRepo struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Head       string `json:"head,omitempty"`
	Cloned     bool   `json:"cloned"`
	Dirty      bool   `json:"dirty,omitempty"`
	BuildStale bool   `json:"build_stale,omitempty"`
}

type statusBuild struct {
	Name  string `json:"name"`
	Head  string `json:"head,omitempty"`
	State string `json:"state"`
}

func newStatusCmd(a *App) *cobra.Command {
	var jsonOut bool
	var exitCode bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show packages, installers, updaters, repositories, and builds",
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
			report, err := a.buildStatus(cmd.Context())
			if err != nil {
				return err
			}
			if jsonOut {
				b, err := json.MarshalIndent(report, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintf(a.Out, "%s\n", b)
			} else {
				a.renderStatus(report)
			}
			if exitCode && !report.OK {
				return ErrDrift
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "print machine-readable JSON")
	cmd.Flags().BoolVar(&exitCode, "exit-code", false, "exit 1 when drift is detected")
	return cmd
}

func (a *App) buildStatus(ctx context.Context) (statusReport, error) {
	official, aur, err := a.Config.ResolvePackagesFor(hostForConfig(), string(a.Distro), a.Edition)
	if err != nil {
		return statusReport{}, err
	}
	pm := newPkgManager(a)
	installed, err := pm.Installed(ctx)
	if err != nil {
		return statusReport{}, err
	}
	missingOfficial := pkgmgr.Missing(installed, official)
	missingAUR := pkgmgr.Missing(installed, aur)

	report := statusReport{
		Distro:   string(a.Distro),
		Edition:  a.Edition,
		Platform: string(a.Distro),
		Packages: statusPackages{
			Native:        official,
			AUR:           aur,
			MissingNative: missingOfficial,
			MissingAUR:    missingAUR,
		},
		OK: len(missingOfficial) == 0 && len(missingAUR) == 0,
	}
	if a.Edition != "" {
		report.Platform += " · " + a.Edition
	}
	report.Updaters = a.Config.UpdaterNames()

	for _, name := range a.Config.InstallerNames() {
		item := statusInstaller{Name: name, State: "missing"}
		im := &installer.Manager{Runner: a.Runner, Dir: a.Root}
		ok, err := im.Installed(ctx, name, a.Config.Installers[name])
		switch {
		case err != nil:
			item.State = "error"
			item.Error = err.Error()
			report.OK = false
		case ok:
			item.State = "ok"
		default:
			report.OK = false
		}
		report.Installers = append(report.Installers, item)
	}

	for _, name := range a.Config.RepoNames() {
		cfg := a.Config.Repos[name]
		item := statusRepo{Name: name}
		dest, err := cfg.RepoDest()
		if err != nil {
			item.Path = cfg.Dest
			report.OK = false
			report.Repos = append(report.Repos, item)
			continue
		}
		item.Path = dest
		if _, err := os.Stat(dest); err != nil {
			report.OK = false
			report.Repos = append(report.Repos, item)
			continue
		}
		item.Cloned = true
		if out, err := a.Runner.Output(ctx, dest, "git", "status", "--porcelain"); err == nil && strings.TrimSpace(out) != "" {
			item.Dirty = true
		}
		item.Head = fullSHA(ctx, a, dest)
		if st := a.State.Get(name); st.BuiltCommit != "" && st.BuiltCommit != item.Head {
			item.BuildStale = true
		}
		report.Repos = append(report.Repos, item)
	}

	for _, name := range a.Config.BuildNames() {
		cfg := a.Config.Build[name]
		item := statusBuild{Name: name}
		dir, err := config.ExpandHome(cfg.Dir)
		if err != nil {
			item.State = "error"
			report.OK = false
			report.Builds = append(report.Builds, item)
			continue
		}
		if dir == "" && cfg.Repo != "" {
			if r, ok := a.Config.Repos[cfg.Repo]; ok {
				dir, _ = r.RepoDest()
			}
		}
		item.Head = fullSHA(ctx, a, dir)
		st := a.State.Get(nameKey(name, cfg.Repo))
		switch {
		case item.Head == "":
			item.State = "no-git-revision"
			report.OK = false
		case st.BuiltCommit == item.Head && st.BuildHash == buildHashFor(cfg):
			item.State = "ok"
		default:
			item.State = "stale"
			report.OK = false
		}
		report.Builds = append(report.Builds, item)
	}
	return report, nil
}

func (a *App) renderStatus(r statusReport) {
	u := a.UI
	u.Printf("%s  %s\n", u.Dim("platform"), u.Accent(r.Platform))

	u.Println(u.Section("packages"))
	if len(r.Packages.MissingNative) == 0 && len(r.Packages.MissingAUR) == 0 {
		u.OKf("%d package(s) installed", len(r.Packages.Native)+len(r.Packages.AUR))
	}
	if len(r.Packages.MissingNative) > 0 {
		u.Warnf("missing %s: %s", a.pkgName(), strings.Join(r.Packages.MissingNative, ", "))
	}
	if len(r.Packages.MissingAUR) > 0 {
		u.Warnf("missing aur: %s", strings.Join(r.Packages.MissingAUR, ", "))
	}

	if len(r.Installers) > 0 {
		u.Heading("installers")
		width := 0
		for _, it := range r.Installers {
			if len(it.Name) > width {
				width = len(it.Name)
			}
		}
		for _, it := range r.Installers {
			switch it.State {
			case "ok":
				u.OKf("%-*s %s", width, it.Name, "ok")
			case "error":
				u.Errf("%-*s %v", width, it.Name, it.Error)
			default:
				u.Warnf("%-*s %s", width, it.Name, "missing")
			}
		}
	}

	if len(r.Updaters) > 0 {
		u.Heading("updaters")
		updaterWidth := keyWidth(r.Updaters)
		for _, name := range r.Updaters {
			u.Bulletf("%-*s %s", updaterWidth, name, u.Dim("configured"))
		}
	}

	u.Heading("repositories")
	if len(r.Repos) == 0 {
		u.Dimf("none configured")
	}
	repoWidth := keyWidth(r.repoNames())
	for _, it := range r.Repos {
		switch {
		case !it.Cloned:
			u.Warnf("%-*s %s", repoWidth, it.Name, "not cloned ("+it.Path+")")
		default:
			extra := ""
			if it.Dirty {
				extra += ", dirty"
			}
			if it.BuildStale {
				extra += ", build stale"
			}
			u.Bulletf("%-*s %s", repoWidth, it.Name, u.Dim(shortSHA(it.Head)+extra))
		}
	}

	u.Heading("builds")
	if len(r.Builds) == 0 {
		u.Dimf("none configured")
	}
	buildWidth := keyWidth(r.buildNames())
	for _, it := range r.Builds {
		switch it.State {
		case "ok":
			u.OKf("%-*s %s", buildWidth, it.Name, shortSHA(it.Head))
		case "stale":
			u.Warnf("%-*s %s", buildWidth, it.Name, "stale ("+shortSHA(it.Head)+")")
		default:
			u.Warnf("%-*s %s", buildWidth, it.Name, strings.ReplaceAll(it.State, "-", " "))
		}
	}
}

func (a *App) pkgName() string {
	return newPkgManager(a).NativeName()
}

func (r statusReport) repoNames() []string {
	out := make([]string, len(r.Repos))
	for i, it := range r.Repos {
		out[i] = it.Name
	}
	return out
}

func (r statusReport) buildNames() []string {
	out := make([]string, len(r.Builds))
	for i, it := range r.Builds {
		out[i] = it.Name
	}
	return out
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
