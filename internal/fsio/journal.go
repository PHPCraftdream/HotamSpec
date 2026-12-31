package fsio

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// The journal keeps what this program last left at every path it wrote, so that
// undoing a command puts back its own files and leaves the edits of others alone.
var journal = struct {
	sync.Mutex
	seq      uint64
	last     map[string]journalEntry
	expected map[string]Left
}{last: map[string]journalEntry{}, expected: map[string]Left{}}

type journalEntry struct {
	seq  uint64
	left Left
}

// Left is the state a write or a removal left a path in.
type Left struct {
	Sum     [sha256.Size]byte
	Removed bool
	Dir     bool
	Partial []byte // the write failed: the file holds some beginning of this
}

// Holds reports whether the file, read as data (present or not), is still as left.
func (l Left) Holds(data []byte, present bool) bool {
	if l.Partial != nil {
		return present && bytes.HasPrefix(l.Partial, data)
	}
	return present != l.Removed && (l.Removed || sha256.Sum256(data) == l.Sum)
}

// ErrChangedMeanwhile: a file the command was about to replace is not the one it
// started from.
var ErrChangedMeanwhile = errors.New("was changed by someone else while the command ran; it was left as it is, run the command again")

// Expectation is what a command took the files it may replace to be. Until it is
// released, this package replaces such a file only while it is still that, or what
// this package itself made of it.
type Expectation struct{ paths []string }

// Expect starts from files, by journal path; those of absent are not there.
func Expect(files map[string][]byte, absent []string) *Expectation {
	journal.Lock()
	defer journal.Unlock()
	e := &Expectation{}
	for path, data := range files {
		journal.expected[path] = Left{Sum: sha256.Sum256(data)}
		e.paths = append(e.paths, path)
	}
	for _, path := range absent {
		journal.expected[path] = Left{Removed: true}
		e.paths = append(e.paths, path)
	}
	return e
}

func (e *Expectation) Release() {
	journal.Lock()
	defer journal.Unlock()
	for _, path := range e.paths {
		delete(journal.expected, path)
	}
	e.paths = nil
}

// CheckExpected fails when path is not what the running command takes it to be.
func CheckExpected(path string) error {
	journal.Lock()
	want, known := journal.expected[JournalPath(path)]
	journal.Unlock()
	if !known {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil // not a readable file: writing it fails by itself
	}
	if !want.Holds(data, err == nil) {
		return fmt.Errorf("%s %w", path, ErrChangedMeanwhile)
	}
	return nil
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
	path = JournalPath(path)
	journal.last[path] = journalEntry{journal.seq, left}
	if _, known := journal.expected[path]; known && !left.Dir {
		journal.expected[path] = left
	}
}

// Wrote journals a file that was put in place by other means than this package.
func Wrote(path string, data []byte) { note(path, Left{Sum: sha256.Sum256(data)}) }

// WriteFile is os.WriteFile, journaled. A file that could not be opened was not
// touched and is not journaled.
func WriteFile(path string, data []byte, perm os.FileMode) error {
	if err := CheckExpected(path); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	return fill(file, path, data)
}

func fill(file io.WriteCloser, path string, data []byte) error {
	_, err := file.Write(data)
	if err = errors.Join(err, file.Close()); err != nil {
		note(path, Left{Partial: append([]byte{}, data...)})
		return err
	}
	note(path, Left{Sum: sha256.Sum256(data)})
	return nil
}

// Remove is os.Remove, journaled.
func Remove(path string) error {
	if err := CheckExpected(path); err != nil {
		return err
	}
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
