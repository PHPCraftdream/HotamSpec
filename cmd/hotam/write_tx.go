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
	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
)

// writeSnapshot holds the bytes of every file a writing command may change,
// create or delete. Restoring copies bytes back and renders nothing, so it
// works when the code no longer renders the old state. Only the files the command
// wrote are put back, and only while they are as it left them: an editor does not
// take the write lock.
type writeSnapshot struct {
	explicit []string
	trees    []snapshotTree
	files    map[string][]byte
	mark     uint64 // of the journal of writes
	expected *fsio.Expectation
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
	files, err := s.scan()
	if err != nil {
		return nil, fmt.Errorf("snapshot: %w", err)
	}
	s.files, s.mark = files, fsio.Mark()
	// A file nobody wrote since is replaced only as it is now: an edit made while the
	// command runs stops the command instead of vanishing under its output.
	var absent []string
	for _, path := range s.explicit {
		if _, known := files[fsio.JournalPath(path)]; !known {
			if _, err := os.Lstat(path); os.IsNotExist(err) {
				absent = append(absent, fsio.JournalPath(path))
			}
		}
	}
	s.expected = fsio.Expect(files, absent)
	return s, nil
}

// release ends the watch over the files; every command that takes a snapshot defers it.
func (s *writeSnapshot) release() { s.expected.Release() }

func (s *writeSnapshot) scan() (map[string][]byte, error) {
	files := map[string][]byte{}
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
		files[fsio.JournalPath(path)] = data
		return nil
	}
	for _, path := range s.explicit {
		if err := read(path); err != nil {
			return nil, err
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
				return nil
			}
			if !entry.Type().IsRegular() || !strings.HasSuffix(path, tree.suffix) {
				return nil
			}
			return read(path)
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

// undo restores the snapshot and returns why the command failed.
func (s *writeSnapshot) undo(cause error) error {
	return errors.Join(cause, s.restore())
}

// changedOf counts the files of written that differ from the snapshot; one that was
// not there is a change.
func (s *writeSnapshot) changedOf(written []string) int {
	changed := 0
	for _, path := range written {
		old, existed := s.files[fsio.JournalPath(path)]
		if now, err := os.ReadFile(path); err != nil || !existed || !fsio.TextEqual(old, now) {
			changed++
		}
	}
	return changed
}

// covers reports whether path, in journal form, belongs to the snapshot.
func (s *writeSnapshot) covers(path string) bool {
	for _, file := range s.explicit {
		if fsio.JournalPath(file) == path {
			return true
		}
	}
	for _, tree := range s.trees {
		if strings.HasSuffix(path, tree.suffix) && fsio.Within(path, fsio.JournalPath(tree.root)) {
			return true
		}
	}
	return false
}

// concerns reports whether dir lies in the snapshot or on the way to it.
func (s *writeSnapshot) concerns(dir string) bool {
	for _, file := range s.explicit {
		if fsio.Within(fsio.JournalPath(file), dir) {
			return true
		}
	}
	for _, tree := range s.trees {
		if root := fsio.JournalPath(tree.root); fsio.Within(dir, root) || fsio.Within(root, dir) {
			return true
		}
	}
	return false
}

// restore undoes what the command wrote since the snapshot, the graph and its lock
// first. A file someone else changed after the command did is kept and reported. It
// tries every file and reports all that failed.
func (s *writeSnapshot) restore() error {
	s.release()
	left := fsio.Since(s.mark)
	var files, dirs []string
	for path, state := range left {
		if state.Dir {
			if s.concerns(path) {
				dirs = append(dirs, path)
			}
		} else if s.covers(path) {
			files = append(files, path)
		}
	}
	isGraph := func(path string) bool {
		name := filepath.Base(path)
		return name == "graph.json" || name == "graph.lock"
	}
	sort.Slice(files, func(i, j int) bool {
		if isGraph(files[i]) != isGraph(files[j]) {
			return isGraph(files[i])
		}
		return files[i] < files[j]
	})
	var failed []error
	for _, path := range files {
		old, existed := s.files[path]
		if info, err := os.Stat(path); err == nil && !info.Mode().IsRegular() && !existed {
			continue // it stood in the way of the write
		}
		now, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			failed = append(failed, err)
			continue
		}
		present := err == nil
		if present == existed && bytes.Equal(now, old) {
			continue
		}
		if !left[path].Holds(now, present) {
			failed = append(failed, fmt.Errorf("%s was changed by someone else after this command wrote it and was left as it is", path))
			continue
		}
		switch {
		case !existed:
			err = fsio.Remove(path)
		case isGraph(path):
			err = loader.WriteFileAtomic(path, old)
		default:
			err = writeFileMkdir(path, old)
		}
		if err != nil {
			failed = append(failed, err)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dirs)))
	for _, dir := range dirs {
		// Fails on a directory that still holds something.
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
