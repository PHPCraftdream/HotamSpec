// Package writelock serializes the commands that write a domain, across
// processes. The OS drops the lock when its process dies, so a crash never
// leaves it stale and nobody has to judge a lock file by its age.
package writelock

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DirName holds the lock file. A dot directory is outside the module input
// fingerprint, and its own .gitignore keeps it out of git.
const DirName = ".hotam-lock"

// ErrBusy: another writer holds the lock.
var ErrBusy = errors.New("another hotam command is writing here")

const (
	wait  = 5 * time.Second
	retry = 50 * time.Millisecond
)

// Root is the directory locked for domainDir: the project root of a
// <root>/domains/<name> layout (its domains share framework/ and the root
// crystal), otherwise the directory itself. It depends on the path only, never
// on the working directory.
func Root(domainDir string) (string, error) {
	abs, err := filepath.Abs(domainDir)
	if err != nil {
		return "", err
	}
	if filepath.Base(filepath.Dir(abs)) == "domains" {
		return filepath.Dir(filepath.Dir(abs)), nil
	}
	return abs, nil
}

// markerName exists while a writer works; left behind, it says that writer
// died before finishing.
const markerName = "writing"

// Interrupted describes a write that was started under domainDir and never
// finished, or returns "". A live writer's marker is not one.
func Interrupted(domainDir string) string {
	root, err := Root(domainDir)
	if err != nil {
		return ""
	}
	dir := filepath.Join(root, DirName)
	if _, err := os.Stat(filepath.Join(dir, markerName)); err != nil {
		return ""
	}
	file, err := tryLock(filepath.Join(dir, "write.lock"))
	if err != nil {
		return ""
	}
	defer file.Close()
	return interruptedNotice(dir)
}

func interruptedNotice(dir string) string {
	marker := filepath.Join(dir, markerName)
	what, err := os.ReadFile(marker)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("warning: a write was interrupted and may be half done (%s). "+
		"Check what changed with `git status` and `git diff` under %s; restore with `git restore <path>` "+
		"or run the interrupted command again, then `hotam all-violations`. Delete %s once checked.",
		strings.TrimSpace(string(what)), filepath.Dir(dir), marker)
}

// Acquire takes the write lock of domainDir, waiting briefly. It is not
// reentrant: only a command's entry point takes it.
func Acquire(domainDir string) (release func(), err error) {
	root, err := Root(domainDir)
	if err != nil {
		return nil, fmt.Errorf("write lock: %w", err)
	}
	dir := filepath.Join(root, DirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("write lock: %w", err)
	}
	ignore := filepath.Join(dir, ".gitignore")
	if _, err := os.Stat(ignore); os.IsNotExist(err) {
		if err := os.WriteFile(ignore, []byte("*\n"), 0o644); err != nil {
			return nil, fmt.Errorf("write lock: %w", err)
		}
	}
	file, err := lock(filepath.Join(dir, "write.lock"))
	if err != nil {
		return nil, err
	}
	return mark(dir, domainDir, file), nil
}

// Hold takes the lock file at path for a short piece of work, waiting briefly.
func Hold(path string) (release func(), err error) {
	file, err := lock(path)
	if err != nil {
		return nil, err
	}
	return func() { _ = file.Close() }, nil
}

func lock(path string) (*os.File, error) {
	deadline := time.Now().Add(wait)
	for {
		file, err := tryLock(path)
		if err == nil {
			return file, nil
		}
		if !errors.Is(err, ErrBusy) {
			return nil, fmt.Errorf("write lock %s: %w", path, err)
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("%w: %s stayed locked for %s; run the command again when the other one finishes (the lock is released when its process exits, do not delete the file)", ErrBusy, path, wait)
		}
		time.Sleep(retry)
	}
}

// mark writes the in-progress marker and returns the release that removes it.
// An earlier writer's marker is reported and kept until someone deletes it.
func mark(dir, domainDir string, file *os.File) func() {
	if notice := interruptedNotice(dir); notice != "" {
		fmt.Fprintln(os.Stderr, notice)
		return func() { _ = file.Close() }
	}
	marker := filepath.Join(dir, markerName)
	what := fmt.Sprintf("%s, domain %s, started %s\n", strings.Join(os.Args[1:], " "), domainDir, time.Now().Format(time.RFC3339))
	// Best effort: a marker that cannot be written must not block the write.
	_ = os.WriteFile(marker, []byte(what), 0o644)
	return func() {
		_ = os.Remove(marker)
		_ = file.Close()
	}
}
