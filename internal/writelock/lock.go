// Package writelock serializes the commands that write a domain, across
// processes. The OS drops the lock when its process dies, so a crash never
// leaves it stale and nobody has to judge a lock file by its age.
package writelock

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	path := filepath.Join(dir, "write.lock")
	deadline := time.Now().Add(wait)
	for {
		file, err := tryLock(path)
		if err == nil {
			return func() { _ = file.Close() }, nil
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
