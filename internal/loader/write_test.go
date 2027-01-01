package loader

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func writtenGraph(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "graph.json")
	if err := WriteGraph(path, &ontology.Graph{}); err != nil {
		t.Fatal(err)
	}
	return path
}

func readBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func loaded(t *testing.T, path string) *ontology.Graph {
	t.Helper()
	g, err := LoadGraph(path)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// Two writers that loaded the same graph: the second must not silently drop
// the first one's change.
func TestWriteGraph_SecondWriterOfTheSameLoadIsRefused(t *testing.T) {
	t.Parallel()
	path := writtenGraph(t)
	first, second := loaded(t, path), loaded(t, path)
	first.Stakeholders = append(first.Stakeholders, ontology.Stakeholder{ID: "first", Name: "first", Domain: "d"})
	second.Stakeholders = append(second.Stakeholders, ontology.Stakeholder{ID: "second", Name: "second", Domain: "d"})
	if err := WriteGraph(path, first); err != nil {
		t.Fatal(err)
	}
	after := readBytes(t, path)
	if err := WriteGraph(path, second); !errors.Is(err, ErrGraphChanged) {
		t.Fatalf("want ErrGraphChanged, got %v", err)
	}
	if !bytes.Equal(after, readBytes(t, path)) {
		t.Fatal("the refused write changed graph.json")
	}
	// The same graph value can be written again after its own write.
	if err := WriteGraph(path, first); err != nil {
		t.Fatalf("second write of one writer: %v", err)
	}
}

func TestWriteGraph_RefusesAHandEditedGraph(t *testing.T) {
	t.Parallel()
	path := writtenGraph(t)
	lock := readBytes(t, LockPath(path))
	edited := append(readBytes(t, path), '\n')
	if err := os.WriteFile(path, edited, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteGraph(path, loaded(t, path)); !errors.Is(err, ErrGraphLockMismatch) {
		t.Fatalf("want ErrGraphLockMismatch, got %v", err)
	}
	if !bytes.Equal(edited, readBytes(t, path)) || !bytes.Equal(lock, readBytes(t, LockPath(path))) {
		t.Fatal("the refused write changed graph.json or graph.lock")
	}
}

func TestWriteGraph_FirstWriteWithoutLock(t *testing.T) {
	t.Parallel()
	path := writtenGraph(t)
	if err := os.Remove(LockPath(path)); err != nil {
		t.Fatal(err)
	}
	if err := WriteGraph(path, loaded(t, path)); err != nil {
		t.Fatalf("bootstrap write: %v", err)
	}
}

func TestWriteGraph_LockFailureLeavesNoGraph(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "graph.json")
	if err := os.Mkdir(LockPath(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteGraph(path, &ontology.Graph{}); err == nil {
		t.Fatal("want a lock write error")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("graph.json left behind: %v", err)
	}
}

// Not parallel: it replaces writeLockFile.
func TestWriteGraph_LockFailurePutsTheGraphBack(t *testing.T) {
	path := writtenGraph(t)
	before := readBytes(t, path)
	g := loaded(t, path)
	g.Stakeholders = append(g.Stakeholders, ontology.Stakeholder{ID: "new", Name: "new", Domain: "d"})
	writeLockFile = func(string, string, []byte, *lockData, string) ([]byte, error) { return nil, errors.New("disk full") }
	defer func() { writeLockFile = writeLock }()
	if err := WriteGraph(path, g); err == nil {
		t.Fatal("want a lock write error")
	}
	if !bytes.Equal(before, readBytes(t, path)) {
		t.Fatal("graph.json was not put back")
	}
}

// A deleted graph.lock must not turn a graph with nodes into an unpinned one;
// a graph without nodes takes its first write without a lock.
func TestWriteGraph_MissingLock(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "graph.json")
	if err := os.WriteFile(path, []byte(`{"schema_version":3}`), 0o644); err != nil {
		t.Fatal(err)
	}
	g := &ontology.Graph{Stakeholders: []ontology.Stakeholder{{ID: "a", Name: "a", Domain: "d"}}}
	if err := WriteGraph(path, g); err != nil {
		t.Fatalf("first write of a graph without nodes: %v", err)
	}
	if err := os.Remove(LockPath(path)); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	g.Stakeholders[0].Name = "b"
	err = WriteGraph(path, g)
	if !errors.Is(err, ErrGraphLockMissing) || !strings.Contains(err.Error(), "git restore") {
		t.Fatalf("want ErrGraphLockMissing with advice, got %v", err)
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatal("a refused write changed graph.json")
	}
	// The advice's last resort works.
	pin := err.Error()[strings.Index(err.Error(), `{"sha256"`):]
	pin = pin[:strings.Index(pin, "}")+1]
	if err := os.WriteFile(LockPath(path), []byte(pin), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteGraph(path, g); err != nil {
		t.Fatalf("after recreating the lock: %v", err)
	}
}

// A follow-up write without a note must not erase what the write before it
// recorded.
func TestWriteGraph_KeepsTheNoteOfThePreviousWrite(t *testing.T) {
	t.Parallel()
	path := writtenGraph(t)
	if err := WriteGraphWithNote(path, &ontology.Graph{}, "sync-self: 1 changed"); err != nil {
		t.Fatal(err)
	}
	if err := WriteGraph(path, &ontology.Graph{}); err != nil {
		t.Fatal(err)
	}
	lock, err := readLockData(path)
	if err != nil {
		t.Fatal(err)
	}
	if lock.Note != "sync-self: 1 changed" {
		t.Errorf("note = %q", lock.Note)
	}
}

// The lock pins what was checked, not what an editor saved a moment later.
// Not parallel: it replaces writeLockFile.
func TestWriteGraph_LockPinsTheCheckedBytes(t *testing.T) {
	defer func() { writeLockFile = writeLock }()
	for name, fails := range map[string]bool{"the lock is written": false, "the lock fails": true} {
		writeLockFile = writeLock
		path := writtenGraph(t)
		g := loaded(t, path)
		foreign := []byte(`{"schema_version":3,"stakeholders":[]}`)
		writeLockFile = func(graphPath, note string, graph []byte, pins *lockData, manifest string) ([]byte, error) {
			if err := os.WriteFile(graphPath, foreign, 0o644); err != nil {
				t.Fatal(err)
			}
			if fails {
				return nil, errors.New("disk full")
			}
			return writeLock(graphPath, note, graph, pins, manifest)
		}
		err := WriteGraph(path, g)
		if !errors.Is(err, ErrPartialWrite) {
			t.Errorf("%s: %v", name, err)
		}
		if !bytes.Equal(readBytes(t, path), foreign) {
			t.Errorf("%s: the edit of someone else is gone", name)
		}
		if ok, err := VerifyLock(path); ok || err != nil {
			t.Errorf("%s: the lock vouches for a graph nobody checked (%v)", name, err)
		}
	}
}

// The lock is replaced only as the check read it; a pin someone else set stays.
// Not parallel: it replaces writeLockFile.
func TestWriteGraph_KeepsALockChangedMeanwhile(t *testing.T) {
	defer func() { writeLockFile = writeLock }()
	path := writtenGraph(t)
	before, g := readBytes(t, path), loaded(t, path)
	g.Stakeholders = append(g.Stakeholders, ontology.Stakeholder{ID: "new", Name: "new", Domain: "d"})
	theirs := bytes.Replace(readBytes(t, LockPath(path)), []byte("{"), []byte(`{"discipline_full_observed": true,`), 1)
	writeLockFile = func(graphPath, note string, graph []byte, pins *lockData, manifest string) ([]byte, error) {
		if err := os.WriteFile(LockPath(graphPath), theirs, 0o644); err != nil {
			t.Fatal(err)
		}
		return writeLock(graphPath, note, graph, pins, manifest)
	}
	if err := WriteGraph(path, g); !errors.Is(err, ErrGraphLockMismatch) {
		t.Errorf("want ErrGraphLockMismatch, got %v", err)
	}
	if !bytes.Equal(readBytes(t, LockPath(path)), theirs) || !bytes.Equal(readBytes(t, path), before) {
		t.Error("the lock of someone else or the graph it pins changed")
	}
	// Changed right after the write: no success either.
	writeLockFile = writeLock
	path = writtenGraph(t)
	g = loaded(t, path)
	writeLockFile = func(graphPath, note string, graph []byte, pins *lockData, manifest string) ([]byte, error) {
		lock, err := writeLock(graphPath, note, graph, pins, manifest)
		if err != nil {
			return nil, err
		}
		return lock, os.WriteFile(graphPath, []byte("{}"), 0o644)
	}
	if err := WriteGraph(path, g); !errors.Is(err, ErrGraphChanged) {
		t.Errorf("want ErrGraphChanged, got %v", err)
	}
	// A lock of the same graph with another note is not the one written either.
	writeLockFile = writeLock
	path = writtenGraph(t)
	g = loaded(t, path)
	var swapped []byte
	writeLockFile = func(graphPath, note string, graph []byte, pins *lockData, manifest string) ([]byte, error) {
		lock, err := writeLock(graphPath, "ours", graph, pins, manifest)
		if err != nil {
			return nil, err
		}
		swapped = bytes.Replace(lock, []byte("ours"), []byte("theirs"), 1)
		return lock, os.WriteFile(LockPath(graphPath), swapped, 0o644)
	}
	if err := WriteGraph(path, g); !errors.Is(err, ErrGraphLockMismatch) {
		t.Errorf("want ErrGraphLockMismatch, got %v", err)
	}
	if !bytes.Equal(readBytes(t, LockPath(path)), swapped) {
		t.Error("the lock of someone else was replaced")
	}
}

// The change was judged by the options of the manifest it was loaded with.
func TestWriteGraph_RefusesAnotherManifest(t *testing.T) {
	t.Parallel()
	const plain, code = `{"parent":null}`, `{"parent":null,"requirements_authority":"code"}`
	for name, c := range map[string]struct{ before, after string }{
		"changed": {plain, code}, "appeared": {"", code}, "gone": {plain, ""}, "the same": {plain, plain},
	} {
		path := writtenGraph(t)
		put := func(text string) {
			t.Helper()
			err := os.Remove(ManifestPath(path))
			if text != "" {
				err = os.WriteFile(ManifestPath(path), []byte(text), 0o644)
			}
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
		}
		put(c.before)
		g := loaded(t, path)
		put(c.after)
		graph, lock := readBytes(t, path), readBytes(t, LockPath(path))
		g.Stakeholders = append(g.Stakeholders, ontology.Stakeholder{ID: "new", Name: "new", Domain: "d"})
		err := WriteGraph(path, g)
		if c.before == c.after {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			g.Stakeholders = append(g.Stakeholders, ontology.Stakeholder{ID: "next", Name: "next", Domain: "d"})
			if err := WriteGraph(path, g); err != nil {
				t.Errorf("%s, again: %v", name, err)
			}
			continue
		}
		if !errors.Is(err, ErrManifestChanged) {
			t.Errorf("%s: want ErrManifestChanged, got %v", name, err)
		}
		if !bytes.Equal(readBytes(t, path), graph) || !bytes.Equal(readBytes(t, LockPath(path)), lock) {
			t.Errorf("%s: a refused write changed the pair", name)
		}
	}
}

// A pin or a manifest that cannot be read is not the same as none.
func TestWriteGraph_UnreadablePinsAreNotForgotten(t *testing.T) {
	t.Parallel()
	path := writtenGraph(t)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(LockPath(path), []byte("<<<<<<< merge"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteGraph(path, &ontology.Graph{}); !errors.Is(err, ErrGraphLockMismatch) {
		t.Errorf("a broken lock without its graph: %v", err)
	}
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteLock(path, "note"); err == nil {
		t.Error("WriteLock replaced a lock it could not read")
	}

	path = writtenGraph(t)
	g := loaded(t, path)
	before := readBytes(t, path)
	if err := os.WriteFile(ManifestPath(path), []byte(`{"discipline": `), 0o644); err != nil {
		t.Fatal(err)
	}
	g.Stakeholders = append(g.Stakeholders, ontology.Stakeholder{ID: "new", Name: "new", Domain: "d"})
	if err := WriteGraph(path, g); err == nil || !strings.Contains(err.Error(), "manifest") {
		t.Errorf("a manifest that cannot be read: %v", err)
	}
	if !bytes.Equal(before, readBytes(t, path)) {
		t.Error("the graph was not put back")
	}
}
