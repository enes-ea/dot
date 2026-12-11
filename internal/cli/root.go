// Package cli defines the dot command tree.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/enes-ea/dot/internal/config"
	"github.com/enes-ea/dot/internal/link"
	"github.com/enes-ea/dot/internal/lock"
	"github.com/enes-ea/dot/internal/runner"
	"github.com/enes-ea/dot/internal/state"
	"github.com/enes-ea/dot/internal/system"
	"github.com/enes-ea/dot/internal/ui"
	"github.com/enes-ea/dot/internal/version"

	"github.com/spf13/cobra"
)

// ErrInterrupted is returned when the user cancels a run.
var ErrInterrupted = errors.New("interrupted")

// ErrDrift is returned by status --exit-code when drift is detected. It is
// silent: the command has already printed the details.
var ErrDrift = errors.New("drift detected")

// App holds shared command state.
type App struct {
	Root       string
	ConfigPath string
	LinksPath  string
	StatePath  string

	DryRun    bool
	Yes       bool
	Force     bool
	Verbose   bool
	KeepGoing bool
	Backup    bool
	NoColor   bool
	LinkMode  string

	DistroFlag  string
	EditionFlag string
	Distro      system.Distro
	Edition     string

	Out      io.Writer
	UI       *ui.UI
	Runner   *runner.Runner
	Config   *config.Config
	State    *state.File
	logFile  *os.File
	lockFile *lock.Handle
}

// Execute builds and runs the root command.
func Execute() error {
	ctx, stop := signal.NotifyContext(context.Background(), interruptSignals()...)
	defer stop()

	app := &App{Out: os.Stdout}
	root := newRoot(app)
	root.SetContext(ctx)
	err := root.ExecuteContext(ctx)
	app.cleanup()
	if ctx.Err() != nil {
		return ErrInterrupted
	}
	return err
}

func newRoot(a *App) *cobra.Command {
	root := &cobra.Command{
		Use:           "dot",
		Short:         "Bootstrap and maintain dotfiles, packages, repositories, and builds",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return a.setup(cmd)
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.runLink(cmd.Context())
		},
	}

	pf := root.PersistentFlags()
	pf.StringVar(&a.Root, "root", "", "dotfiles root (default $DOTFILES_DIR or ~/.files)")
	pf.StringVar(&a.ConfigPath, "config", "", "config file (default <root>/dot.toml)")
	pf.StringVar(&a.LinksPath, "links", "", "links manifest (default <root>/links.json)")
	pf.BoolVar(&a.DryRun, "dry-run", false, "print actions without changing anything")
	pf.BoolVarP(&a.Yes, "yes", "y", false, "assume yes for package manager prompts")
	pf.BoolVarP(&a.Force, "force", "f", false, "redo actions even when cached or dirty")
	pf.BoolVarP(&a.Verbose, "verbose", "v", false, "print every command")
	pf.BoolVar(&a.KeepGoing, "keep-going", false, "continue after a failure and report at the end")
	pf.BoolVar(&a.Backup, "backup", false, "move existing link targets into .backups/")
	pf.BoolVar(&a.NoColor, "no-color", false, "disable colored output")
	pf.StringVar(&a.LinkMode, "link-mode", "auto", "link strategy: auto, symlink, or copy")
	pf.StringVar(&a.DistroFlag, "distro", "", "override distro detection (arch, ubuntu, windows)")
	pf.StringVar(&a.EditionFlag, "edition", "", "override edition detection (desktop, server)")

	_ = root.RegisterFlagCompletionFunc("distro", cobra.FixedCompletions([]string{"arch", "ubuntu", "windows"}, cobra.ShellCompDirectiveNoFileComp))
	_ = root.RegisterFlagCompletionFunc("edition", cobra.FixedCompletions([]string{"desktop", "server"}, cobra.ShellCompDirectiveNoFileComp))

	root.AddCommand(
		newLinkCmd(a),
		newPruneCmd(a),
		newInstallCmd(a),
		newReposCmd(a),
		newBuildCmd(a),
		newUpdateCmd(a),
		newStatusCmd(a),
		newDoctorCmd(a),
		newConfigCmd(a),
		newVersionCmd(a),
	)
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(newCompletionCmd(root, a))
	return root
}

func (a *App) setup(cmd *cobra.Command) error {
	if a.Root == "" {
		a.Root = os.Getenv("DOTFILES_DIR")
	}
	if a.Root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		a.Root = filepath.Join(home, ".files")
	}
	expanded, err := expandPath(a.Root)
	if err != nil {
		return err
	}
	a.Root = expanded
	if a.ConfigPath == "" {
		a.ConfigPath = filepath.Join(a.Root, "dot.toml")
	}
	if a.LinksPath == "" {
		a.LinksPath = filepath.Join(a.Root, "links.json")
	}
	if a.StatePath == "" {
		a.StatePath = filepath.Join(a.Root, ".dot", "state.json")
	}

	a.Out = cmd.OutOrStdout()
	a.UI = ui.New(a.Out, ui.NoColor(a.NoColor))
	a.Runner = &runner.Runner{
		DryRun:  a.DryRun,
		Verbose: a.Verbose,
		Out:     a.Out,
		UI:      a.UI,
		Stdin:   cmd.InOrStdin(),
	}
	a.openLog()
	return nil
}

func (a *App) openLog() {
	dir := filepath.Join(a.Root, ".dot", "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	name := "dot-" + time.Now().Format("2006-01-02-150405") + ".log"
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		return
	}
	a.logFile = f
	a.Runner.Log = f
}

func (a *App) cleanup() {
	if a.lockFile != nil {
		a.lockFile.Release()
	}
	if a.logFile != nil {
		_ = a.logFile.Close()
	}
}

func (a *App) loadConfig() error {
	if a.Config != nil {
		return nil
	}
	cfg, err := config.Load(a.ConfigPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("config not found: %s (create dot.toml or pass --config): %w", a.ConfigPath, err)
		}
		return err
	}
	a.Config = cfg
	if cfg.Settings.Links != "" {
		p, err := a.settingPath(cfg.Settings.Links)
		if err != nil {
			return err
		}
		a.LinksPath = p
	}
	if cfg.Settings.StateDir != "" {
		p, err := a.settingPath(cfg.Settings.StateDir)
		if err != nil {
			return err
		}
		a.StatePath = filepath.Join(p, "state.json")
	}
	return nil
}

// settingPath expands a config path, resolving relative paths against the
// dotfiles root.
func (a *App) settingPath(p string) (string, error) {
	if p != "" && !filepath.IsAbs(p) && !strings.HasPrefix(p, "~") {
		p = filepath.Join(a.Root, p)
	}
	return expandPath(p)
}

func (a *App) loadState() error {
	if a.State != nil {
		return nil
	}
	st, err := state.Load(a.StatePath)
	if err != nil {
		return err
	}
	a.State = st
	return nil
}

// withLock acquires the run lock unless this is a dry run.
func (a *App) withLock(fn func() error) error {
	if a.DryRun {
		return fn()
	}
	if a.lockFile == nil {
		h, err := lock.Acquire(filepath.Join(a.Root, ".dot", "dot.lock"))
		if err != nil {
			return err
		}
		a.lockFile = h
	}
	return fn()
}

func (a *App) runLink(ctx context.Context) error {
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
		return link.Deploy(link.Options{
			Root:      a.Root,
			Home:      home,
			Config:    configDir,
			Links:     a.LinksPath,
			Inventory: a.inventoryPath(),
			Entries:   entries,
			Mode:      a.LinkMode,
			DryRun:    a.DryRun,
			Backup:    a.Backup,
			Out:       a.Out,
			UI:        a.UI,
			Hostname:  hostname(),
			Profile:   os.Getenv("DOT_PROFILE"),
		})
	})
}

// linkEntries resolves link declarations in precedence order: embedded
// [[links]] in dot.toml, [settings] links, then legacy links.json.
func (a *App) linkEntries() ([]link.Entry, error) {
	if a.Config != nil && len(a.Config.Links) > 0 {
		return toLinkEntries(a.Config.Links), nil
	}
	if a.Config != nil && a.Config.Settings.Links != "" {
		cfgs, err := config.LoadLinks(a.LinksPath)
		if err != nil {
			return nil, err
		}
		return toLinkEntries(cfgs), nil
	}
	if _, err := os.Stat(a.LinksPath); err == nil {
		return link.Load(a.LinksPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return []link.Entry{}, nil
}

func toLinkEntries(cfgs []config.LinkConfig) []link.Entry {
	entries := make([]link.Entry, 0, len(cfgs))
	for _, c := range cfgs {
		entries = append(entries, link.Entry{
			Type: c.Type,
			Src:  c.Src,
			Dst:  c.Dst,
			Root: c.Root,
			Glob: c.Glob,
		})
	}
	return entries
}

func (a *App) inventoryPath() string {
	return filepath.Join(filepath.Dir(a.StatePath), "links.json")
}

func (a *App) configDir(home string) (string, error) {
	if a.Config != nil && a.Config.Settings.ConfigDir != "" {
		return a.settingPath(a.Config.Settings.ConfigDir)
	}
	if dir, err := os.UserConfigDir(); err == nil {
		return dir, nil
	}
	return filepath.Join(home, ".config"), nil
}

func hostname() string {
	h, _ := os.Hostname()
	return h
}

// resolvePlatform detects (or validates) the distro and edition. The result is
// cached on App so every command sees the same values.
func (a *App) resolvePlatform() error {
	if a.Distro != "" {
		return nil
	}
	if a.DistroFlag != "" {
		d, err := system.ParseDistro(a.DistroFlag)
		if err != nil {
			return err
		}
		a.Distro = d
	} else {
		d, err := system.DetectDistro()
		if err != nil {
			return fmt.Errorf("detect distro: %w (use --distro arch|ubuntu)", err)
		}
		a.Distro = d
	}
	edition, err := system.ParseEdition(a.EditionFlag)
	if err != nil {
		return err
	}
	if edition == "" {
		edition = system.DetectEdition()
	}
	a.Edition = edition
	return nil
}

// collect accumulates errors for --keep-going.
type collect struct {
	errs []error
}

func (c *collect) add(err error) {
	if err != nil {
		c.errs = append(c.errs, err)
	}
}

func (c *collect) err() error {
	if len(c.errs) == 0 {
		return nil
	}
	parts := make([]string, len(c.errs))
	for i, e := range c.errs {
		parts[i] = e.Error()
	}
	return fmt.Errorf("%d failure(s):\n  - %s", len(c.errs), strings.Join(parts, "\n  - "))
}

// step runs fn, stopping unless --keep-going.
func (a *App) step(c *collect, fn func() error) error {
	err := fn()
	if err == nil {
		return nil
	}
	c.add(err)
	a.UI.Errf("%v", err)
	if !a.KeepGoing {
		return err
	}
	return nil
}

func newVersionCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			a.UI.Printf("%s %s %s\n",
				a.UI.Title("dot"),
				a.UI.Accent(version.Version),
				a.UI.Dim(fmt.Sprintf("(%s, %s)", version.Commit, version.Date)))
			return nil
		},
	}
}

func expandPath(p string) (string, error) {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		p = filepath.Join(home, strings.TrimPrefix(p, "~/"))
	}
	return filepath.Abs(os.ExpandEnv(p))
}
