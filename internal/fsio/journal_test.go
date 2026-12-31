package fsio

import (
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
	// A write that fails may have left anything.
	if err := os.Mkdir(late, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(late, []byte("3"), 0o644); err == nil {
		t.Fatal("a directory cannot be written")
	}
	if !Since(mark)[JournalPath(late)].Holds([]byte("part"), true) {
		t.Error("the state after a failed write is unknown")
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
