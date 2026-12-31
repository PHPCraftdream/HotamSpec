package selfcheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A rollback undoes the writes fsio journals: a command that writes past fsio leaves
// files behind. The exceptions write outside a domain or are undone by themselves.
func TestCommandsWriteThroughTheJournal(t *testing.T) {
	t.Parallel()
	direct := regexp.MustCompile(`\bos\.(WriteFile|Remove|RemoveAll|Rename|Create|OpenFile|Mkdir|MkdirAll)\(`)
	allowed := map[string]bool{
		"internal/fsio/journal.go": true, "internal/loader/write.go": true, "cmd/hotam/write_tx.go": true,
		"internal/gate/execution_session.go": true, "internal/gate/fixture_cache.go": true, // temporary directories
		"internal/recorder/canon/hotamspec.go": true, // runs in the consumer's tests
		"internal/writelock/lock.go":           true, "internal/writelock/lock_unix.go": true,
	}
	root := filepath.Join("..", "..")
	for _, dir := range []string{"cmd/hotam", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() && entry.Name() == "testdata" {
				return filepath.SkipDir
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if entry.IsDir() || !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") || allowed[rel] {
				return nil
			}
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if call := direct.Find(source); call != nil {
				t.Errorf("%s calls %s...): use fsio, or the rollback will not see the write", rel, call)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
