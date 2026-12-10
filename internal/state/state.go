// Package state persists per-repository build information.
package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Repo records the last successful build of a repository.
type Repo struct {
	URL         string    `json:"url,omitempty"`
	BuiltCommit string    `json:"built_commit,omitempty"`
	BuildHash   string    `json:"build_hash,omitempty"`
	BuiltAt     time.Time `json:"built_at,omitempty"`
}

// File is the on-disk state document.
type File struct {
	Repos map[string]Repo `json:"repos"`
}

// Load reads path, returning empty state when the file does not exist.
func Load(path string) (*File, error) {
	f := &File{Repos: map[string]Repo{}}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return f, nil
		}
		return nil, fmt.Errorf("read state: %w", err)
	}
	if len(b) == 0 {
		return f, nil
	}
	if err := json.Unmarshal(b, f); err != nil {
		return nil, fmt.Errorf("parse state %s: %w", path, err)
	}
	if f.Repos == nil {
		f.Repos = map[string]Repo{}
	}
	return f, nil
}

// Save writes the state atomically.
func (f *File) Save(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".state-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// Get returns the stored repo entry.
func (f *File) Get(name string) Repo {
	if f.Repos == nil {
		return Repo{}
	}
	return f.Repos[name]
}

// Set updates a repo entry.
func (f *File) Set(name string, r Repo) {
	if f.Repos == nil {
		f.Repos = map[string]Repo{}
	}
	f.Repos[name] = r
}
