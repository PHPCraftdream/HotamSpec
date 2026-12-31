package fsio

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// The journal keeps what this program last left at every path it wrote, so that
// undoing a command puts back its own files and leaves the edits of others alone.
var journal = struct {
	sync.Mutex
	seq  uint64
	last map[string]journalEntry
}{last: map[string]journalEntry{}}

type journalEntry struct {
	seq  uint64
	left Left
}

// Left is the state a write or a removal left a path in.
type Left struct {
	Sum     [sha256.Size]byte
	Removed bool
	Dir     bool
	Unsure  bool // the write failed: the file may hold any part of the data
}

// Holds reports whether the file, read as data (present or not), is still as left.
func (l Left) Holds(data []byte, present bool) bool {
	return l.Unsure || present != l.Removed && (l.Removed || sha256.Sum256(data) == l.Sum)
}

// Mark is the present moment for Since.
func Mark() uint64 {
	journal.Lock()
	defer journal.Unlock()
	return journal.seq
}

// Since is what the program left at every path it touched after mark.
func Since(mark uint64) map[string]Left {
	journal.Lock()
	defer journal.Unlock()
	left := map[string]Left{}
	for path, entry := range journal.last {
		if entry.seq > mark {
			left[path] = entry.left
		}
	}
	return left
}

// JournalPath is the form paths have in the journal.
func JournalPath(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return filepath.Clean(path)
}

func note(path string, left Left) {
	journal.Lock()
	defer journal.Unlock()
	journal.seq++
	journal.last[JournalPath(path)] = journalEntry{journal.seq, left}
}

// Wrote journals a file that was put in place by other means than this package.
func Wrote(path string, data []byte) { note(path, Left{Sum: sha256.Sum256(data)}) }

// WriteFile is os.WriteFile, journaled.
func WriteFile(path string, data []byte, perm os.FileMode) error {
	note(path, Left{Sum: sha256.Sum256(data), Unsure: true})
	if err := os.WriteFile(path, data, perm); err != nil {
		return err
	}
	note(path, Left{Sum: sha256.Sum256(data)})
	return nil
}

// Remove is os.Remove, journaled.
func Remove(path string) error {
	err := os.Remove(path)
	if err == nil {
		note(path, Left{Removed: true})
	}
	return err
}

// MkdirAll is os.MkdirAll; the directories it makes are journaled.
func MkdirAll(dir string) error {
	var made []string
	for at := JournalPath(dir); ; at = filepath.Dir(at) {
		if _, err := os.Stat(at); !os.IsNotExist(err) || at == filepath.Dir(at) {
			break
		}
		made = append(made, at)
	}
	err := os.MkdirAll(dir, 0o755)
	for _, at := range made {
		note(at, Left{Dir: true})
	}
	return err
}

// Within reports whether path is dir or lies under it. Both in journal form.
func Within(path, dir string) bool {
	return path == dir || strings.HasPrefix(path, strings.TrimSuffix(dir, string(filepath.Separator))+string(filepath.Separator))
}
