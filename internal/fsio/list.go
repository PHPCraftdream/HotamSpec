package fsio

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Files lists, by name, the files directly in dir that begin with prefix and end with
// suffix. dir is a path, not a pattern: filepath.Glob would read "shop[1]" as "shop1".
// A directory that is not there has none.
func Files(dir, prefix, suffix string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range entries {
		if name := entry.Name(); !entry.IsDir() && strings.HasPrefix(name, prefix) && strings.HasSuffix(name, suffix) {
			files = append(files, filepath.Join(dir, name))
		}
	}
	return files, nil
}

// NeedFile fails unless path is a file; the error of a missing one is fs.ErrNotExist.
func NeedFile(path string) error {
	info, err := os.Stat(path)
	if err == nil && !info.Mode().IsRegular() {
		return errors.New(path + " is not a file")
	}
	return err
}
