package fsio

import (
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
	seq     uint64
	last    map[string]journalEntry
	watches map[*Expectation]bool
}{last: map[string]journalEntry{}, watches: map[*Expectation]bool{}}

type journalEntry struct {
	seq  uint64
	left Left
}

// Left is the state a write or a removal left a path in.
type Left struct {
	Sum     [sha256.Size]byte
	Removed bool
	Dir     bool
}

// Holds reports whether the file, read as data (present or not), is still as left.
func (l Left) Holds(data []byte, present bool) bool {
	return present != l.Removed && (l.Removed || sha256.Sum256(data) == l.Sum)
}

// ErrChangedMeanwhile: a file the command was about to replace is not the one it
// started from.
var ErrChangedMeanwhile = errors.New("was changed by someone else while the command ran; it was left as it is, run the command again")

// Expectation is what a command took the files it may replace to be. Until it is
// released, this package replaces such a file only while it is still that, or what
// this package itself made of it.
type Expectation struct {
	files  map[string]Left
	covers func(journalPath string) bool
}

// Expect starts from files, by journal path. A path that covers takes and files lacks
// is not there. covers must not write.
func Expect(files map[string][]byte, covers func(journalPath string) bool) *Expectation {
	e := &Expectation{files: make(map[string]Left, len(files)), covers: covers}
	for path, data := range files {
		e.files[path] = Left{Sum: sha256.Sum256(data)}
	}
	journal.Lock()
	defer journal.Unlock()
	journal.watches[e] = true
	return e
}

func (e *Expectation) Release() {
	journal.Lock()
	defer journal.Unlock()
	delete(journal.watches, e)
}

// of is what e takes path to be; the journal is locked.
func (e *Expectation) of(path string) (Left, bool) {
	if left, known := e.files[path]; known {
		return left, true
	}
	if !e.covers(path) {
		return Left{}, false
	}
	// Where case does not count, the file may be known under another spelling.
	if info, err := os.Lstat(path); err == nil {
		for known, left := range e.files {
			if strings.EqualFold(known, path) {
				if other, err := os.Lstat(known); err == nil && os.SameFile(info, other) {
					return left, true
				}
			}
		}
	}
	return Left{Removed: true}, true
}

// CheckExpected fails when path is not what the running command takes it to be.
func CheckExpected(path string) error {
	at := JournalPath(path)
	var wants []Left
	journal.Lock()
	for e := range journal.watches {
		if want, known := e.of(at); known {
			wants = append(wants, want)
		}
	}
	journal.Unlock()
	if len(wants) == 0 {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		if info, statErr := os.Stat(path); statErr == nil && info.IsDir() {
			return nil // writing it fails by itself
		}
		return fmt.Errorf("%s cannot be compared with what the command started from: %w", path, err)
	}
	for _, want := range wants {
		if !want.Holds(data, err == nil) {
			return fmt.Errorf("%s %w", path, ErrChangedMeanwhile)
		}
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
	if left.Dir {
		return
	}
	for e := range journal.watches {
		if _, known := e.files[path]; known || e.covers(path) {
			e.files[path] = left
		}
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
	// Of a broken write only the bytes that went in are this program's.
	n, err := file.Write(data)
	err = errors.Join(err, file.Close())
	note(path, Left{Sum: sha256.Sum256(data[:n])})
	return err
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
