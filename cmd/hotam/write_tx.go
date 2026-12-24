package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/docbundle"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
)

// writeSnapshot holds the bytes of every file a writing command may change,
// create or delete. Restoring copies bytes back and renders nothing, so it
// works when the code no longer renders the old state.
type writeSnapshot struct {
	explicit []string
	trees    []snapshotTree
	files    map[string][]byte
	dirs     map[string]bool
}

type snapshotTree struct {
	root   string
	suffix string // "" takes every file
}

func snapshotDomain(domainDir, claudeMDPath string, extra ...snapshotTree) (*writeSnapshot, error) {
	gp := graphPathForDomain(domainDir)
	repoRoot := repoRootForDomain(domainDir)
	s := &writeSnapshot{
		explicit: []string{gp, loader.LockPath(gp)},
		trees: []snapshotTree{
			{root: filepath.Join(domainDir, "docs", "gen")},
			{root: filepath.Join(domainDir, "framework"), suffix: ".md"},
			{root: filepath.Join(repoRoot, "framework"), suffix: ".md"},
		},
	}
	crystalDirs := []string{domainDir, repoRoot}
	if claudeMDPath != "" {
		crystalDirs = append(crystalDirs, filepath.Dir(claudeMDPath))
		s.explicit = append(s.explicit, claudeMDPath)
	}
	for _, dir := range crystalDirs {
		for _, name := range []string{"CLAUDE.md", "AGENTS.md", "GEMINI.md"} {
			s.explicit = append(s.explicit, filepath.Join(dir, name))
		}
		s.explicit = append(s.explicit, docbundle.CrystalCandidates(dir)...)
	}
	s.trees = append(s.trees, extra...)
	return s.take()
}

// snapshotFiles snapshots exactly the named files and trees.
func snapshotFiles(explicit []string, trees ...snapshotTree) (*writeSnapshot, error) {
	return (&writeSnapshot{explicit: explicit, trees: trees}).take()
}

func (s *writeSnapshot) take() (*writeSnapshot, error) {
	var err error
	if s.files, s.dirs, err = s.scan(); err != nil {
		return nil, fmt.Errorf("snapshot: %w", err)
	}
	return s, nil
}

func (s *writeSnapshot) scan() (map[string][]byte, map[string]bool, error) {
	files, dirs := map[string][]byte{}, map[string]bool{}
	read := func(path string) error {
		info, err := os.Stat(path)
		if os.IsNotExist(err) || (err == nil && !info.Mode().IsRegular()) {
			return nil
		}
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.Clean(path)] = data
		return nil
	}
	for _, path := range s.explicit {
		if err := read(path); err != nil {
			return nil, nil, err
		}
	}
	for _, tree := range s.trees {
		err := filepath.WalkDir(tree.root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				if os.IsNotExist(err) {
					return nil
				}
				return err
			}
			if entry.IsDir() {
				dirs[filepath.Clean(path)] = true
				return nil
			}
			if !entry.Type().IsRegular() || !strings.HasSuffix(path, tree.suffix) {
				return nil
			}
			return read(path)
		})
		if err != nil {
			return nil, nil, err
		}
	}
	return files, dirs, nil
}

// undo restores the snapshot and returns why the command failed.
func (s *writeSnapshot) undo(cause error) error {
	return errors.Join(cause, s.restore())
}

// restore puts every snapshotted file back and removes what appeared since.
// It tries every file and reports all that failed.
func (s *writeSnapshot) restore() error {
	current, dirs, err := s.scan()
	if err != nil {
		return err
	}
	var failed []error
	for path := range current {
		if _, existed := s.files[path]; !existed {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				failed = append(failed, err)
			}
		}
	}
	for path, data := range s.files {
		if now, ok := current[path]; ok && bytes.Equal(now, data) {
			continue
		}
		write := writeFileMkdir
		if name := filepath.Base(path); name == "graph.json" || name == "graph.lock" {
			write = loader.WriteFileAtomic
		}
		if err := write(path, data); err != nil {
			failed = append(failed, err)
		}
	}
	var created []string
	for dir := range dirs {
		if !s.dirs[dir] {
			created = append(created, dir)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(created)))
	for _, dir := range created {
		// Fails only on a directory that still holds something foreign.
		_ = os.Remove(dir)
	}
	return errors.Join(failed...)
}

// rollback restores the snapshot and reports why the command failed.
func (s *writeSnapshot) rollback(stage string, cause error) error {
	return rolledBackError(stage, cause, s.restore())
}

// abort is rollback for a failure of the write itself.
func (s *writeSnapshot) abort(stage string, cause error) error {
	if err := s.restore(); err != nil {
		return fmt.Errorf("%s and restoring the previous state failed: %w; restore error: %v", stage, cause, err)
	}
	return fmt.Errorf("%s, nothing landed: %w", stage, cause)
}
