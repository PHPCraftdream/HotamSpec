package fsio

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestJournalKeepsTheLastStateOfEveryPath(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	early, late := filepath.Join(dir, "early.txt"), filepath.Join(dir, "a", "b", "late.txt")
	if err := WriteFileMkdir(early, []byte("1")); err != nil {
		t.Fatal(err)
	}
	mark := Mark()
	for _, text := range []string{"1", "2"} {
		if err := WriteFileMkdir(late, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	left := Since(mark)
	if _, seen := left[JournalPath(early)]; seen {
		t.Error("a write before the mark is not since it")
	}
	state := left[JournalPath(late)]
	if !state.Holds([]byte("2"), true) || state.Holds([]byte("1"), true) || state.Holds(nil, false) {
		t.Errorf("left %+v", state)
	}
	for _, made := range []string{filepath.Join(dir, "a"), filepath.Join(dir, "a", "b")} {
		if !left[JournalPath(made)].Dir {
			t.Errorf("%s was made since", made)
		}
	}
	if left[JournalPath(dir)].Dir {
		t.Error("the directory was there before")
	}
	if err := Remove(late); err != nil {
		t.Fatal(err)
	}
	if state := Since(mark)[JournalPath(late)]; !state.Holds(nil, false) || state.Holds([]byte("2"), true) {
		t.Errorf("after the removal: %+v", state)
	}
	// A write that never opened the file left what was there.
	if err := os.Mkdir(late, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(late, []byte("3"), 0o644); err == nil {
		t.Fatal("a directory cannot be written")
	}
	if state := Since(mark)[JournalPath(late)]; !state.Removed || state.Holds([]byte("3"), true) {
		t.Errorf("nothing was written: %+v", state)
	}
}

type brokenFile struct {
	takes    int
	closeErr error
	closed   bool
}

func (b *brokenFile) Write(data []byte) (int, error) {
	if b.takes < len(data) {
		return b.takes, errors.New("disk full")
	}
	return len(data), nil
}
func (b *brokenFile) Close() error { b.closed = true; return b.closeErr }

// A broken write owns exactly what went into the file.
func TestJournalOwnsOnlyItsPartOfABrokenWrite(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		takes    int
		closeErr error
		ours     string
	}{{0, nil, ""}, {3, nil, "who"}, {5, errors.New("lost the disk"), "whole"}} {
		path, mark, file := filepath.Join(t.TempDir(), "a.txt"), Mark(), &brokenFile{takes: c.takes, closeErr: c.closeErr}
		if err := fill(file, path, []byte("whole")); err == nil || !file.closed {
			t.Fatalf("%v, closed %v", err, file.closed)
		}
		state := Since(mark)[JournalPath(path)]
		for _, text := range []string{"", "w", "who", "whole", "whom", "edited", "whole and more"} {
			if ours := text == c.ours; state.Holds([]byte(text), true) != ours {
				t.Errorf("%d bytes written, %q: ours = %v", c.takes, text, !ours)
			}
		}
		if state.Holds(nil, false) {
			t.Error("a file that is gone was removed by someone else")
		}
	}
}

// What the command did not see is not replaced; its own output is, any number of times.
func TestExpectedFilesAreReplacedOnlyAsTheyWere(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	at := func(name string) string { return filepath.Join(dir, name) }
	edit := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(at(name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"same", "edited", "removed"} {
		edit(name, "old")
	}
	files := map[string][]byte{}
	for _, name := range []string{"same", "edited", "removed"} {
		files[JournalPath(at(name))] = []byte("old")
	}
	expected := Expect(files, func(path string) bool { return path != JournalPath(at("unwatched")) })
	edit("edited", "by hand")
	edit("appeared", "by hand")
	if err := os.Remove(at("removed")); err != nil {
		t.Fatal(err)
	}
	for name, ok := range map[string]bool{"same": true, "absent": true, "unwatched": true, "edited": false, "appeared": false, "removed": false} {
		for range 2 {
			if err := WriteFile(at(name), []byte("new"), 0o644); (err == nil) != ok || err != nil && !errors.Is(err, ErrChangedMeanwhile) {
				t.Errorf("%s: %v", name, err)
			}
		}
		if err := Remove(at(name)); (err == nil) != ok {
			t.Errorf("remove %s: %v", name, err)
		}
	}
	if text, err := os.ReadFile(at("edited")); err != nil || string(text) != "by hand" {
		t.Errorf("the edit became %q (%v)", text, err)
	}
	expected.Release()
	if err := WriteFile(at("edited"), []byte("new"), 0o644); err != nil {
		t.Errorf("after the command: %v", err)
	}
}

func TestWithin(t *testing.T) {
	t.Parallel()
	root := filepath.Join("x", "docs")
	for path, want := range map[string]bool{root: true, filepath.Join(root, "a", "b"): true, root + "2": false, "x": false} {
		if got := Within(path, root); got != want {
			t.Errorf("%s in %s: %v", path, root, got)
		}
	}
}
