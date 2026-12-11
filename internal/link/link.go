// Package link deploys links.json into the home and config directories.
package link

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/enes-ea/dot/internal/ui"
)

// Link modes.
const (
	ModeAuto    = "auto"
	ModeSymlink = "symlink"
	ModeCopy    = "copy"
)

// Entry is one links.json record.
type Entry struct {
	Type string `json:"type"`
	Src  string `json:"src"`
	Dst  string `json:"dst"`
	Root string `json:"root"`
	Glob string `json:"glob"`
}

// Options controls deployment.
type Options struct {
	Root      string
	Home      string
	Config    string
	Links     string
	Inventory string
	Mode      string
	DryRun    bool
	Backup    bool
	Out       io.Writer
	UI        *ui.UI
	Hostname  string
	Profile   string
}

type action struct {
	Target   string
	LinkPath string
	Label    string
	Profile  bool
}

// Load reads a links.json file.
func Load(path string) ([]Entry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var entries []Entry
	if err := json.Unmarshal(b, &entries); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return entries, nil
}

// Deploy links every entry and the selected host profiles.
func Deploy(opts Options) error {
	if err := normalize(&opts); err != nil {
		return err
	}
	actions, err := plan(opts)
	if err != nil {
		return err
	}
	for _, act := range actions {
		if err := safeLink(opts, act); err != nil {
			return err
		}
	}
	if !opts.DryRun {
		return SaveInventory(opts.Inventory, actions)
	}
	return nil
}

// Prune removes previously deployed links that are no longer in the manifest.
func Prune(opts Options) error {
	if err := normalize(&opts); err != nil {
		return err
	}
	actions, err := plan(opts)
	if err != nil {
		return err
	}
	expected := make(map[string]struct{}, len(actions))
	for _, act := range actions {
		expected[act.LinkPath] = struct{}{}
	}
	previous, err := LoadInventory(opts.Inventory)
	if err != nil {
		return err
	}
	stale := 0
	for _, path := range previous {
		if _, ok := expected[path]; ok {
			continue
		}
		stale++
		if opts.DryRun {
			opts.UI.Bulletf("would prune %s", opts.UI.Dim(path))
			continue
		}
		target, err := os.Readlink(path)
		if err != nil {
			opts.UI.Warnf("skipping %s (not a symlink)", path)
			continue
		}
		if !within(opts.Root, target) {
			opts.UI.Warnf("skipping %s (points outside %s)", path, opts.Root)
			continue
		}
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("prune %s: %w", path, err)
		}
		opts.UI.OKf("pruned %s", path)
	}
	if !opts.DryRun {
		if err := SaveInventory(opts.Inventory, actions); err != nil {
			return err
		}
	}
	if stale == 0 {
		opts.UI.OKf("no stale links")
	}
	return nil
}

// SaveInventory records the link paths deployed by the last run.
func SaveInventory(path string, actions []action) error {
	if path == "" {
		return nil
	}
	paths := make([]string, 0, len(actions))
	for _, act := range actions {
		paths = append(paths, act.LinkPath)
	}
	b, err := json.MarshalIndent(paths, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".links-*.json")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// LoadInventory reads the paths recorded by a previous Deploy.
func LoadInventory(path string) ([]string, error) {
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var paths []string
	if err := json.Unmarshal(b, &paths); err != nil {
		return nil, fmt.Errorf("parse link inventory %s: %w", path, err)
	}
	return paths, nil
}

func normalize(opts *Options) error {
	if opts.Root == "" {
		return fmt.Errorf("dotfiles root is required")
	}
	if opts.Home == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		opts.Home = home
	}
	if opts.Config == "" {
		if dir, err := os.UserConfigDir(); err == nil {
			opts.Config = dir
		} else {
			opts.Config = filepath.Join(opts.Home, ".config")
		}
	}
	if opts.Links == "" {
		opts.Links = filepath.Join(opts.Root, "links.json")
	}
	if opts.Inventory == "" {
		opts.Inventory = filepath.Join(opts.Root, ".dot", "links.json")
	}
	if opts.Mode == "" {
		opts.Mode = ModeAuto
	}
	switch opts.Mode {
	case ModeAuto, ModeSymlink, ModeCopy:
	default:
		return fmt.Errorf("unsupported link mode %q (use auto, symlink, or copy)", opts.Mode)
	}
	if opts.Out == nil {
		opts.Out = os.Stdout
	}
	if opts.UI == nil {
		opts.UI = ui.New(opts.Out)
	}
	return nil
}

func plan(opts Options) ([]action, error) {
	entries, err := Load(opts.Links)
	if err != nil {
		return nil, err
	}
	var actions []action
	for _, e := range entries {
		target := filepath.Join(opts.Root, e.Src)
		if e.Glob != "" {
			matches, err := filepath.Glob(filepath.Join(opts.Home, e.Glob))
			if err != nil {
				return nil, fmt.Errorf("glob %q: %w", e.Glob, err)
			}
			if len(matches) == 0 {
				opts.UI.Warnf("%s matched no paths (%s), skipping", e.Src, e.Glob)
				continue
			}
			for _, profile := range matches {
				info, err := os.Stat(profile)
				if err != nil || !info.IsDir() {
					continue
				}
				label := fmt.Sprintf("%s [%s]", e.Src, filepath.Base(profile))
				actions = append(actions, action{
					Target:   target,
					LinkPath: filepath.Join(profile, e.Dst),
					Label:    label,
				})
			}
			continue
		}
		base := opts.Config
		if e.Root == "home" {
			base = opts.Home
		}
		actions = append(actions, action{
			Target:   target,
			LinkPath: filepath.Join(base, e.Dst),
			Label:    e.Src,
		})
	}
	profileActions, err := planProfiles(opts)
	if err != nil {
		return nil, err
	}
	return append(actions, profileActions...), nil
}

func planProfiles(opts Options) ([]action, error) {
	dirs, err := filepath.Glob(filepath.Join(opts.Root, "*", "profiles"))
	if err != nil {
		return nil, err
	}
	profile := opts.Profile
	if profile == "" {
		profile = opts.Hostname
	}
	var actions []action
	for _, pdir := range dirs {
		info, err := os.Stat(pdir)
		if err != nil || !info.IsDir() {
			continue
		}
		app := filepath.Base(filepath.Dir(pdir))
		src := filepath.Join(pdir, profile+".conf")
		if profile == "" || !fileExists(src) {
			src = filepath.Join(pdir, "default.conf")
		}
		if !fileExists(src) {
			continue
		}
		actions = append(actions, action{
			Target:   src,
			LinkPath: filepath.Join(opts.Root, app, "machine.local.conf"),
			Label:    rel(opts.Root, src),
			Profile:  true,
		})
	}
	return actions, nil
}

func safeLink(opts Options, act action) error {
	linkDir := filepath.Dir(act.LinkPath)
	if resolvedDir, err := filepath.EvalSymlinks(linkDir); err == nil {
		resolved := filepath.Join(resolvedDir, filepath.Base(act.LinkPath))
		if resolved == act.Target || strings.HasPrefix(resolved, act.Target+string(filepath.Separator)) {
			opts.UI.Errf("%s would create a recursive symlink (%s → %s), skipping", act.Label, resolved, act.Target)
			return nil
		}
	}
	target := act.Target
	if resolved, err := filepath.EvalSymlinks(target); err == nil {
		target = resolved
	}
	if opts.Mode != ModeCopy {
		if existing, err := os.Readlink(act.LinkPath); err == nil && existing == target {
			opts.UI.Infof("%s %s", opts.UI.Dim(act.Label), opts.UI.Dim("(already linked)"))
			return nil
		}
	}
	verb := "link"
	if act.Profile {
		verb = "link profile"
	}
	if opts.DryRun {
		opts.UI.Bulletf("would %s: %s %s %s", verb, act.Label, opts.UI.Arrow(), opts.UI.Dim(act.LinkPath))
		return nil
	}
	if exists(act.LinkPath) {
		if opts.Backup {
			backup, err := backupPath(opts, act.LinkPath)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(backup), 0o755); err != nil {
				return err
			}
			if err := os.Rename(act.LinkPath, backup); err != nil {
				return fmt.Errorf("backup %s: %w", act.LinkPath, err)
			}
			opts.UI.Bulletf("%s %s", act.Label, opts.UI.Dim("(backed up to "+rel(opts.Home, backup)+")"))
		} else if err := os.RemoveAll(act.LinkPath); err != nil {
			return fmt.Errorf("remove %s: %w", act.LinkPath, err)
		}
	}
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		return err
	}
	if err := create(opts, target, act.LinkPath); err != nil {
		return fmt.Errorf("link %s: %w", act.LinkPath, err)
	}
	opts.UI.OKf("%s %s %s", act.Label, opts.UI.Arrow(), act.LinkPath)
	return nil
}

func create(opts Options, target, linkPath string) error {
	switch opts.Mode {
	case ModeCopy:
		return copyPath(target, linkPath)
	case ModeSymlink:
		return os.Symlink(target, linkPath)
	default:
		return autoLink(target, linkPath)
	}
}

func backupPath(opts Options, path string) (string, error) {
	relPath, err := filepath.Rel(opts.Home, path)
	if err != nil || strings.HasPrefix(relPath, "..") {
		relPath = filepath.Base(path)
	}
	stamp := time.Now().Format("2006-01-02-150405")
	return filepath.Join(opts.Root, ".backups", stamp, relPath), nil
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func rel(base, path string) string {
	r, err := filepath.Rel(base, path)
	if err != nil {
		return path
	}
	return r
}
