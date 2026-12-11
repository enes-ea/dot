// Package link deploys links.json into the home directory.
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
	Root     string
	Home     string
	Config   string
	Links    string
	DryRun   bool
	Backup   bool
	Out      io.Writer
	UI       *ui.UI
	Hostname string
	Profile  string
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

// Deploy links every entry and then the selected host profiles.
func Deploy(opts Options) error {
	linksPath := opts.Links
	if linksPath == "" {
		linksPath = filepath.Join(opts.Root, "links.json")
	}
	entries, err := Load(linksPath)
	if err != nil {
		return err
	}
	if opts.Home == "" {
		opts.Home, err = os.UserHomeDir()
		if err != nil {
			return err
		}
	}
	if opts.Config == "" {
		opts.Config = filepath.Join(opts.Home, ".config")
	}
	if opts.Out == nil {
		opts.Out = os.Stdout
	}
	if opts.UI == nil {
		opts.UI = ui.New(opts.Out)
	}
	for _, e := range entries {
		target := filepath.Join(opts.Root, e.Src)
		if e.Glob != "" {
			matches, err := filepath.Glob(filepath.Join(opts.Home, e.Glob))
			if err != nil {
				return fmt.Errorf("glob %q: %w", e.Glob, err)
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
				if err := safeLink(opts, target, filepath.Join(profile, e.Dst), label); err != nil {
					return err
				}
			}
			continue
		}
		base := opts.Config
		if e.Root == "home" {
			base = opts.Home
		}
		if err := safeLink(opts, target, filepath.Join(base, e.Dst), e.Src); err != nil {
			return err
		}
	}
	return deployProfiles(opts)
}

func deployProfiles(opts Options) error {
	dirs, err := filepath.Glob(filepath.Join(opts.Root, "*", "profiles"))
	if err != nil {
		return err
	}
	profile := opts.Profile
	if profile == "" {
		profile = opts.Hostname
	}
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
		dst := filepath.Join(opts.Root, app, "machine.local.conf")
		if opts.DryRun {
			opts.UI.Bulletf("would link profile: %s %s %s", rel(opts.Root, src), opts.UI.Arrow(), dst)
			continue
		}
		if err := replaceLink(opts, src, dst); err != nil {
			return err
		}
		opts.UI.OKf("%s %s %s", rel(opts.Root, src), opts.UI.Arrow(), dst)
	}
	return nil
}

func safeLink(opts Options, target, linkPath, label string) error {
	linkDir := filepath.Dir(linkPath)
	if resolvedDir, err := filepath.EvalSymlinks(linkDir); err == nil {
		resolved := filepath.Join(resolvedDir, filepath.Base(linkPath))
		if resolved == target || strings.HasPrefix(resolved, target+string(filepath.Separator)) {
			opts.UI.Errf("%s would create a recursive symlink (%s → %s), skipping", label, resolved, target)
			return nil
		}
	}
	if resolved, err := filepath.EvalSymlinks(target); err == nil {
		target = resolved
	}
	if existing, err := os.Readlink(linkPath); err == nil && existing == target {
		opts.UI.Infof("%s %s", opts.UI.Dim(label), opts.UI.Dim("(already linked)"))
		return nil
	}
	if opts.DryRun {
		opts.UI.Bulletf("%s %s %s", label, opts.UI.Arrow(), opts.UI.Dim(linkPath))
		return nil
	}
	if exists(linkPath) {
		if opts.Backup {
			backup, err := backupPath(opts, linkPath)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(backup), 0o755); err != nil {
				return err
			}
			if err := os.Rename(linkPath, backup); err != nil {
				return fmt.Errorf("backup %s: %w", linkPath, err)
			}
			opts.UI.Bulletf("%s %s", label, opts.UI.Dim("(backed up to "+rel(opts.Home, backup)+")"))
		} else if err := os.RemoveAll(linkPath); err != nil {
			return fmt.Errorf("remove %s: %w", linkPath, err)
		}
	}
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		return err
	}
	if err := os.Symlink(target, linkPath); err != nil {
		return fmt.Errorf("link %s: %w", linkPath, err)
	}
	opts.UI.OKf("%s %s %s", label, opts.UI.Arrow(), linkPath)
	return nil
}

func replaceLink(opts Options, target, linkPath string) error {
	if opts.DryRun {
		opts.UI.Bulletf("would link profile: %s %s %s", target, opts.UI.Arrow(), opts.UI.Dim(linkPath))
		return nil
	}
	if err := os.RemoveAll(linkPath); err != nil {
		return err
	}
	return os.Symlink(target, linkPath)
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

func rel(base, path string) string {
	r, err := filepath.Rel(base, path)
	if err != nil {
		return path
	}
	return r
}
